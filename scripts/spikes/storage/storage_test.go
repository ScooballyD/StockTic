// File-backed experiments only. No production database or migrations.
package storage

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func openDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}

func exec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func replace(ctx context.Context, db *sql.DB, symbols ...string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM watchlist"); err != nil {
		return err
	}
	for i, symbol := range symbols {
		if _, err := tx.ExecContext(ctx, "INSERT INTO watchlist(position, symbol) VALUES (?, ?)", i+1, symbol); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func checkOrder(t *testing.T, db *sql.DB, want string) {
	t.Helper()
	var got string
	err := db.QueryRow("SELECT group_concat(symbol, ',' ORDER BY position) FROM watchlist").Scan(&got)
	if err != nil || got != want {
		t.Fatalf("watchlist = %q, want %q, error %v", got, want, err)
	}
}

func checkSettings(t *testing.T, db *sql.DB, enabled int) {
	t.Helper()
	var on, brightness, speed int
	err := db.QueryRow("SELECT display_enabled, brightness_percent, scroll_pixels_per_second FROM display_settings WHERE id=1").Scan(&on, &brightness, &speed)
	if err != nil || on != enabled || brightness != 45 || speed != 30 {
		t.Fatalf("display = (%d, %d, %d), want (%d, 45, 30), error %v", on, brightness, speed, enabled, err)
	}
}

func checkConstraint(t *testing.T, err error) {
	t.Helper()
	// SQLite extended result codes retain the primary code in the low byte.
	var e *sqlite.Error
	if !errors.As(err, &e) || e.Code()&255 != 19 {
		t.Fatalf("expected SQLITE_CONSTRAINT, got %v", err)
	}
}

func TestRestartAndRestore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ticker.db")
	db := openDB(t, path)
	exec(t, db, schema)
	exec(t, db, "INSERT INTO display_settings VALUES (1, 1, 45, 30)")
	if err := replace(t.Context(), db, "ZED", "ABC"); err != nil {
		t.Fatal(err)
	}
	checkConstraint(t, replace(t.Context(), db, "NEW", "NEW"))
	checkOrder(t, db, "ZED,ABC")
	var symbols []string
	for i := range 21 {
		symbols = append(symbols, fmt.Sprintf("TEST%d", i))
	}
	if err := replace(t.Context(), db, symbols[:20]...); err != nil {
		t.Fatal(err)
	}
	symbols[0] = "WRONG"
	checkConstraint(t, replace(t.Context(), db, symbols...))
	symbols[0] = "TEST0"
	checkOrder(t, db, strings.Join(symbols[:20], ","))
	exec(t, db, "UPDATE display_settings SET display_enabled=0")
	_, err := db.Exec("UPDATE display_settings SET scroll_pixels_per_second=0")
	checkConstraint(t, err)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db = openDB(t, path)
	checkOrder(t, db, strings.Join(symbols[:20], ","))
	checkSettings(t, db, 0)
	snapshot := filepath.Join(dir, "snapshot.db")
	exec(t, db, "VACUUM INTO ?", snapshot)
	exec(t, db, "UPDATE display_settings SET display_enabled=1")
	checkSettings(t, db, 1)
	if err := replace(t.Context(), db, "LATER"); err != nil {
		t.Fatal(err)
	}

	restored := filepath.Join(dir, "restored.db")
	exec(t, openDB(t, snapshot), "VACUUM INTO ?", restored)
	recovered := openDB(t, restored)
	checkOrder(t, recovered, strings.Join(symbols[:20], ","))
	checkSettings(t, recovered, 0)
}

func TestOverlappingEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared.db")
	writer, reader := openDB(t, path), openDB(t, path)
	exec(t, writer, schema)
	if err := replace(t.Context(), writer, "OLD"); err != nil {
		t.Fatal(err)
	}
	first, err := writer.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer first.Rollback()
	if _, err := first.Exec("DELETE FROM watchlist; INSERT INTO watchlist VALUES (1,'FIRST'),(2,'SECOND')"); err != nil {
		t.Fatal(err)
	}
	// Hold the sole writer connection while another save waits in the pool.
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- replace(ctx, writer, "RETRY") }()
	checkOrder(t, reader, "OLD")
	if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected save timeout, got %v", err)
	}
	if err := first.Commit(); err != nil {
		t.Fatal(err)
	}
	checkOrder(t, reader, "FIRST,SECOND")
	if err := replace(t.Context(), writer, "RETRY"); err != nil {
		t.Fatal(err)
	}
	checkOrder(t, reader, "RETRY")
}

func TestMigration(t *testing.T) {
	// Simulate an older settings table before the separate on/off switch.
	db := openDB(t, filepath.Join(t.TempDir(), "legacy.db"))
	exec(t, db, `CREATE TABLE settings(brightness INT, speed INT);
        INSERT INTO settings VALUES (45, 0); PRAGMA user_version=1;`)
	upgrade := func() error {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		_, err = tx.Exec(schema + `
            INSERT INTO display_settings SELECT 1, 1, brightness, speed FROM settings;
            DROP TABLE settings;
            PRAGMA user_version=2;`)
		if err != nil {
			return err
		}
		return tx.Commit()
	}
	checkConstraint(t, upgrade())
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 1 {
		t.Fatalf("failed upgrade left version %d, error %v", version, err)
	}
	exec(t, db, "UPDATE settings SET speed=30")
	if err := upgrade(); err != nil {
		t.Fatal(err)
	}
	checkSettings(t, db, 1)
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 2 {
		t.Fatalf("upgrade left version %d, error %v", version, err)
	}
}
