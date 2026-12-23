# M0-T03.2 · SQLite or PostgreSQL for StockTic

Reviewed 2026-12-22. **SQLite selected for local storage.** [ADR-003](../adr/003-storage.md) records the owner's engine and driver decision and the proposed schema.

[Video · When SQLite Beats Postgres](https://www.youtube.com/watch?v=t20KyfjtUs4&t=52s) covers the architecture at 0:52, [write concurrency at 2:53](https://www.youtube.com/watch?v=t20KyfjtUs4&t=173s) and [selection criteria at 6:47](https://www.youtube.com/watch?v=t20KyfjtUs4&t=407s).

## What writes to disk?

The [Go backend](../adr/001-scope-and-stack.md) owns one ordered watchlist of up to 20 symbols and one settings record. Trades update memory. Adding a second display adds a stream subscriber without creating another database client. The same design works on the Pi or a spare host if the file stays on the backend's local disk.

Daily closes remain conditional. The [restart experiment](finnhub-restart.md) shows why a completed session may need two compatible closes per symbol. Prefer refetching them. If that fails and rights permit, consider at most 40 references with dates, source and adjustment basis. Never use a stale or incompatible reference to invent a percentage.

## Decision criteria

The weights are planning priorities. No Pi measurements or comparative benchmarks are available to justify numeric scores.

| Criterion | SQLite | PostgreSQL | StockTic implication |
| --- | --- | --- | --- |
| Reliability and crash recovery · 25% | [Atomic commit](https://www.sqlite.org/atomiccommit.html) | [Write-ahead recovery](https://www.postgresql.org/docs/current/wal-intro.html) | Both are candidates. Verify an interrupted edit and restore into a clean destination. A process kill cannot establish resilience to power loss. |
| Setup · 20% | [Embedded engine](https://www.sqlite.org/whentouse.html) with local file permissions | [Server](https://www.postgresql.org/docs/current/tutorial-arch.html) with separate startup, access and upgrade procedures | SQLite removes one service from each installation. Keep the database outside the web root. |
| Pi resources · 15% | Shares the Go process | Additional server processes | Expect less operational overhead with SQLite. Check actual memory and frame timing on hardware in M6. |
| Go integration · 15% | [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) lists Windows amd64 and Linux arm64 without cgo | [pgx](https://github.com/jackc/pgx) is a pure Go PostgreSQL driver | Either fits the current no-cgo build direction. Verify pinned versions, build size and target builds before adopting a driver. |
| Concurrent edits · 10% | [One writer per file](https://www.sqlite.org/whentouse.html) | [MVCC](https://www.postgresql.org/docs/current/mvcc-intro.html) supports concurrent transactions | Short, serialized writes should suffice. Test overlapping edits and ensure a blocked save cannot stall ticker delivery. |
| Backup and restore · 10% | [Online backup API](https://www.sqlite.org/backup.html) | [Logical dump and restore](https://www.postgresql.org/docs/current/backup-dump.html) | Use an engine-supported snapshot and verify recovery into a clean destination. |
| Learning · 5% | Constraints, transactions, indexes and recovery | Same fundamentals plus server administration | Use the watchlist replacement to practice transactional SQL with either engine. |

## Development and verification

Use native development for the SQLite trial. Compose adds no database service to manage in that configuration. Revisit Docker only if a project requirement justifies it.

The Windows host has Go 1.26.1 with cgo disabled, Python SQLite 3.50.4, psql 18.6 and Compose 5.6.0. These checks establish tool availability only. No Go database driver was installed or tested.

[SQLite](https://www.sqlite.org/lang_altertable.html) requires table rebuilds for some changes that [PostgreSQL](https://www.postgresql.org/docs/current/ddl-alter.html) supports directly. Test a migration with existing settings and verify a failed upgrade leaves the prior version usable.

For T03.3, outline the watchlist and settings constraints. For T03.4, test a temporary on-disk database with synthetic inputs. Confirm that a valid edit survives reopening, a duplicate or 21st symbol rolls back the entire edit, and concurrent edits either commit completely or return a controlled error. Restore a consistent backup and compare content and order.

Reconsider PostgreSQL if independent backend hosts need a shared database, or if representative concurrent writes repeatedly fail or stall delivery despite short transactions. Do not place a shared SQLite file on a network drive. Reject any configuration that loses a committed edit in the recovery test, cannot restore a backup or cannot run on the selected target.
