# ADR-003 · Local storage

**Owner approved SQLite, modernc.org/sqlite and the two-table schema on 2026-12-29.** The [storage comparison](../research/storage-comparison.md) records the alternatives. The [roadmap](../ROADMAP.md) tracks remaining validation.

## Decision

The Go backend owns a local SQLite file outside the web root. The isolated T03.4 spike tested [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) v1.64.0. Start with native development. Docker remains optional for a demonstrated project need. Skip the standalone Docker exercise.

## Approved schema

The [tested schema](../../scripts/spikes/storage/schema.sql) targets a disposable empty database. Production migrations belong to M3. Persist only the watchlist and display settings. Refetch closes after restart and show an unavailable percentage whenever the comparison cannot be verified.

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

Validate the full replacement before writing. In one short transaction, delete the previous positions and insert the new list. Roll back on failure. After commit, acknowledge the save and update the polling schedule outside the transaction. Report quote failures separately from storage success. Serialize competing writes and test that a failed edit leaves the previous order intact.

## Daily references after restart

Keep credentials, live prices and connection state out of these tables. Start M3 with no price table. On restart, request fresh references and check session dates, source and adjustment basis before calculating a percentage.

The [synthetic restart scenarios](../research/finnhub-restart.md) show why the baseline matters. With only Friday's verified close, a weekend display can show Friday's price but must mark its daily percentage unavailable without Thursday's close. An eligible Friday evening trade can still show an EXT change against Friday's close. Never substitute the same close for both dates.

The owner will verify live recovery under M0-T02.4 around regular close, after restart and before the next open. Record only timing, availability and agreement. If both compatible closes can be refetched reliably, keep the two tables. If recovery fails, show an unavailable change where needed. Before adding persistence, confirm provider rights and obtain owner approval under [ADR-002](002-market-data.md) for at most two dated closes per active symbol. This dependency affects live recovery in M4. Synthetic work and configuration storage can proceed.

## Remaining checks

[T03.4 results](../testing.md#file-backed-sqlite-spike) cover synthetic recovery and contention on Windows and a Linux ARM64 cross-build. [CI run #10](https://github.com/ScooballyD/StockTic/actions/runs/51421939048) passed the file-backed tests on Ubuntu for commit `a8ba497`. Physical Pi performance and crash recovery remain untested. Reconsider PostgreSQL if multiple hosts need direct database access or measured write contention prevents reliable saves.
