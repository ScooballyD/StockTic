# StockTic architecture

This is the planned v1 design. The [Finnhub spike](research/finnhub-spike.md#regular-session-polling-results) tested the polling schedule. Production integration belongs to M4.

## From provider to display

One Go backend runs on the selected host and owns the provider credentials, watchlist and latest observations. The [component diagram](PROJECT_PLAN.md#component-model) shows how the same backend serves the dashboard and Pi.

1. The backend polls Finnhub over REST using [one shared schedule](adr/002-market-data.md#rest-only-ingestion). A 20-symbol watchlist generates 20 scheduled quote requests per minute, whether one or several displays are connected. The synthetic provider works offline with a deterministic clock.
2. The backend checks source time, session and eligibility. It calculates daily change only with a compatible reference close. It keeps current quotes in memory and stores configuration under [ADR-003](adr/003-storage.md).
3. Clients use the Go HTTP API for configuration and snapshots. The backend pushes revisioned price, status and configuration updates over its own WebSocket. Reconnecting clients receive a fresh snapshot from backend state. Neither reconnection nor scrolling triggers a Finnhub request.

## What happens between polls

The renderer scrolls continuously while enabled. The backend tracks quote age from the provider timestamp, independently of the last successful HTTP response. A repeated timestamp can indicate a healthy request and an aging quote at the same time. Status changes must reach clients even when the price stays the same.

After a watchlist save, update the schedule from committed state. Discard responses from obsolete requests and clear removed symbols and their references. An initial quote failure leaves the symbol visibly pending or unavailable.

On a detected outage, mark affected retained values stale. Retry transient failures within the shared request budget. When polling recovers, evaluate each symbol separately. One successful response cannot clear stale warnings across the watchlist. Check the backend clock before relying on quote age.
