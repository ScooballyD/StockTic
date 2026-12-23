"""M0-T03.1: practice SQL on a temporary, synthetic watchlist."""

import sqlite3
from contextlib import closing


def watchlist(db):
    # SQL does not promise insertion order. Ask for the display order.
    return db.execute("""
        SELECT position, symbol
        FROM watchlist
        ORDER BY position
    """).fetchall()


def replace_watchlist(db, symbols):
    db.execute("BEGIN")
    try:
        db.execute("DELETE FROM watchlist")
        for position, symbol in enumerate(symbols, start=1):
            # Bind values separately from the SQL statement.
            db.execute(
                "INSERT INTO watchlist (position, symbol) VALUES (?, ?)",
                (position, symbol),
            )
        db.execute("COMMIT")
    except sqlite3.Error:
        # A failed INSERT can leave earlier changes pending.
        print("Inside the failed transaction:", watchlist(db))
        db.execute("ROLLBACK")
        raise


def migrate_to_v2(db):
    """Keep existing rows and advance the schema version together."""
    version = db.execute("PRAGMA user_version").fetchone()[0]
    if version == 2:
        return
    if version != 1:
        raise ValueError(f"Expected schema version 1, got {version}")

    db.execute("BEGIN")
    try:
        db.execute("""
            ALTER TABLE watchlist ADD COLUMN enabled INTEGER NOT NULL
            DEFAULT 1 CHECK (enabled IN (0, 1))
        """)
        db.execute("PRAGMA user_version = 2")
        db.execute("COMMIT")
    except sqlite3.Error:
        db.execute("ROLLBACK")
        raise


def relationships(db):
    # Illustrative metadata only. A symbol can have zero or one label.
    db.execute("""
        CREATE TABLE labels (
            symbol TEXT PRIMARY KEY REFERENCES watchlist(symbol) ON DELETE CASCADE,
            label TEXT NOT NULL
        ) STRICT
    """)
    db.execute("INSERT INTO labels VALUES (?, ?)", ("DEMO", "Demo Fund"))
    try:
        db.execute("INSERT INTO labels VALUES (?, ?)", ("UNKNOWN", "Bad label"))
    except sqlite3.IntegrityError as error:
        print("Orphan rejected:", error)
    else:
        raise AssertionError("Label accepted for an unknown symbol")

    inner = db.execute("""
        SELECT w.symbol, l.label FROM watchlist AS w
        INNER JOIN labels AS l ON l.symbol = w.symbol
        ORDER BY w.position
    """).fetchall()
    left = db.execute("""
        SELECT w.symbol, l.label FROM watchlist AS w
        LEFT JOIN labels AS l ON l.symbol = w.symbol
        ORDER BY w.position
    """).fetchall()
    print("INNER JOIN:", inner)
    print("LEFT JOIN:", left)
    if inner != [("DEMO", "Demo Fund")] or left != inner + [("TEST", None)]:
        raise AssertionError("Unexpected join results")


def query_plans(db):
    # Read the final detail column. The exact wording varies by SQLite version.
    for column, value in [("symbol", "DEMO"), ("enabled", 1)]:
        # Only fixed column names from the list above go into the SQL text.
        rows = db.execute(
            f"EXPLAIN QUERY PLAN SELECT position FROM watchlist WHERE {column} = ?",
            (value,),
        )
        for _, _, _, detail in rows:
            print(f"Lookup by {column}: {detail}")


def lesson(db):
    # Enable enforcement on this connection before starting any transactions.
    db.execute("PRAGMA foreign_keys = ON")
    # Twenty distinct integer positions bound the list to twenty rows.
    db.execute("""
        CREATE TABLE watchlist (
            position INTEGER PRIMARY KEY CHECK (position BETWEEN 1 AND 20),
            symbol TEXT NOT NULL UNIQUE CHECK (length(trim(symbol)) > 0)
        ) STRICT
    """)
    db.execute("PRAGMA user_version = 1")
    replace_watchlist(db, ["DEMO", "SAMPLE"])
    print("After COMMIT:", watchlist(db))

    db.execute("UPDATE watchlist SET symbol = ? WHERE position = ?", ("TEST", 2))
    before = watchlist(db)
    print("After UPDATE:", before)

    try:
        replace_watchlist(db, ["NEW", "NEW"])
    except sqlite3.IntegrityError as error:
        print("Rejected:", error)
    else:
        raise AssertionError("Duplicate symbol was accepted")

    after = watchlist(db)
    print("After ROLLBACK:", after)
    if after != before or db.in_transaction:
        raise AssertionError("Failed edit did not restore the watchlist")

    relationships(db)
    migrate_to_v2(db)
    migrate_to_v2(db)  # Reopening an updated database must skip the migration.
    rows = db.execute("SELECT position, symbol, enabled FROM watchlist ORDER BY position").fetchall()
    print("After migration to v2:", rows)
    if rows != [(pos, symbol, 1) for pos, symbol in before]:
        raise AssertionError("Migration changed existing symbols or their order")
    query_plans(db)


if __name__ == "__main__":
    # Explicit SQL controls the transaction. No database file is created.
    with closing(sqlite3.connect(":memory:", isolation_level=None)) as db:
        lesson(db)
