# M0-T02.4 · Finnhub spike

The owner ran the authenticated REST checks locally. These results apply to the tested watchlist and account. See [ADR-002](../adr/002-market-data.md) for the display rules and [provider research](market-data-providers.md#finnhub-validation) for the remaining checks.

| Phase | Command from `scripts/spikes/finnhub` | Owner-reported result |
| --- | --- | --- |
| B · Single quote | `go run .` | Received a current price, previous close and timestamp. |
| C · Watchlist | `go run . -watchlist` | Received 20/20 quotes, including all five ETFs. Both change fields agreed to two decimal places for 20/20 quotes. |

The watchlist check sends one request per symbol with a one-second pause between requests. It calculates the difference and percentage from the returned current price and previous close, then compares them with Finnhub's reported changes. Agreement establishes internal consistency for this run. The inputs and comparison values come from the same source.

The run time, session and quote ages were not reported. Exchange coverage, latency, split handling, closing-price rollover, streaming capacity and usage rights remain unverified. Keep only aggregate evidence here.

## Phase D · WebSocket experiment

Run from `scripts/spikes/finnhub` with the key already set locally. Run one command at a time. [Finnhub's protocol](https://finnhub.io/docs/api) allows one connection per key. The upstream handshake uses a token in the URL, so keep request tracing off and never share raw connection diagnostics.

1. Run `go run . -stream` for a one-minute AAPL check during active trading. Ctrl+C ends observation early.
2. Run `go run . -stream -watchlist -duration 2m` for the same 20 symbols as Phase C. Check for a successful connection and observations separately. A quiet symbol alone cannot confirm rejection. HTTP rejections and provider errors stop the experiment.
3. The local test `go test -run TestReconnectAndResubscribe -v` drops a synthetic connection, verifies all 20 subscription requests on the replacement and sends a newer trade. The experiment retries transport failures up to three times after 1, 2 and 4 seconds.

The reader counts JSON heartbeats separately from WebSocket control frames. A concurrent ping checks connectivity during quiet periods. Each symbol's in-memory observation advances only for a newer millisecond timestamp. Tied timestamps may represent different trades. These are experimental observations without verified sale-condition or session filtering.

Record UTC start, duration, session, number of symbols observed, reconnects, invalid and future counts, and p50/p95 ages. The first 10,000 accepted events contribute to the age summary. It measures the difference between the provider timestamp and local receipt time, including clock skew and upstream delay. It cannot measure backend-to-display latency. No raw messages or prices belong in the evidence.

### Owner-reported live observations

| Run | Symbols observed | Messages | Heartbeats | Newer events | Age p50 / p95 |
| --- | --- | --- | --- | --- | --- |
| AAPL | 0/1 | 1 | 1 | 0 | Unavailable |
| Watchlist | 2/20 (TSLA and QQQ) | 4 | 2 | 2 | 602 / 624 ms |

Both runs reported zero invalid, future or older/tied events. The report arrived after regular hours, but the run timestamps and durations were omitted. The session and extended-hours coverage remain unconfirmed. Two events cannot establish typical latency. Repeat during regular hours with `go run . -stream -watchlist -duration 5m` and retain the aggregate start and elapsed time.
