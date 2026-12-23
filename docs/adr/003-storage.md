# ADR-003 · Local storage

**Owner approved SQLite and modernc.org/sqlite. Schema proposed for M0-T03.3.** The [storage comparison](../research/storage-comparison.md) records the alternatives. The [roadmap](../ROADMAP.md) tracks remaining validation.

## Decision

The Go backend owns a local SQLite file outside the web root. Use the [modernc.org/sqlite driver](https://pkg.go.dev/modernc.org/sqlite) and test its pinned version in the isolated T03.4 spike. Start with native development. Docker remains optional for a demonstrated project need. Skip the standalone Docker exercise.

## Proposed schema

The [SQL draft](../../scripts/spikes/storage/schema.sql) targets a disposable empty database. Production migrations belong to M3.

| Table | Invariant | Backend responsibility |
| --- | --- | --- |
| `watchlist` | Up to 20 rows with distinct positions and symbols | Validate supported instruments, normalize symbols and assign consecutive positions starting at 1. Read with `ORDER BY position`. |
| `display_settings` | At most one row, with ID 1 | Initialize one row, update it in place and report a missing row as a configuration error. |

The watchlist starts empty. Positions define display order and can change on replacement. Both tables use [SQLite strict typing](https://www.sqlite.org/stricttables.html). `INT PRIMARY KEY` requires an explicit value. The symbol check accepts uppercase printable ASCII without spaces or embedded NULs. It preserves punctuation in symbols such as `BRK.B`. Provider eligibility remains a separate validation step.

The owner chose a separate on/off setting and continuous scrolling. The backend supplies all three settings on initialization. Both clients share one configuration, independent of individual symbols.

- Set `display_enabled` to 0 to blank the ticker or 1 to show it. Toggling updates only this field. The dashboard controls remain available while the ticker is off.
- Preserve `brightness_percent` (1–100) and `scroll_pixels_per_second` (positive whole numbers) in both states. When enabled, scroll continuously at the saved speed even between market updates.
- Choose initial values and a practical speed ceiling during display testing. The toggle controls rendering only. Hardware power switching is outside this design.

## Changes and recovery

Validate the full replacement before writing. In one short transaction, delete the previous positions and insert the new list. Roll back on failure. Only acknowledge a successful commit, then reconcile provider subscriptions outside the transaction. A rejected subscription must remain visible as a separate failure. Serialize competing writes and test that a failed edit leaves the previous order intact.

Keep credentials, live prices and connection state out of these tables. Start without a price table. If the [Finnhub restart test](../research/finnhub-restart.md) proves that refetching is insufficient, confirm storage rights and review a bounded reference design under [ADR-002](002-market-data.md) before adding it. Missing or incompatible baselines yield an unavailable change.

## Remaining checks

[T03.4 results](../testing.md#file-backed-sqlite-spike) cover synthetic recovery and contention on Windows and a Linux ARM64 cross-build. Physical Pi performance and crash recovery remain untested. T03.5 records schema disposition and the daily reference decision. Reconsider PostgreSQL if multiple hosts need direct database access or measured write contention prevents reliable saves.
