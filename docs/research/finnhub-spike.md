# M0-T02.4 · Finnhub spike

The owner ran the authenticated REST checks locally. These results apply to the tested watchlist and account. See [ADR-002](../adr/002-market-data.md) for the display rules and [provider research](market-data-providers.md#finnhub-validation) for the remaining checks.

| Phase | Command from `scripts/spikes/finnhub` | Owner-reported result |
| --- | --- | --- |
| B · Single quote | `go run .` | Received a current price, previous close and timestamp. |
| C · Watchlist | `go run . -watchlist` | Received 20/20 quotes, including all five ETFs. Both change fields agreed to two decimal places for 20/20 quotes. |

The watchlist check sends one request per symbol with a one-second pause between requests. It calculates the difference and percentage from the returned current price and previous close, then compares them with Finnhub's reported changes. Agreement establishes internal consistency for this run. The inputs and comparison values come from the same source.

The run time, session and quote ages were not reported. Exchange coverage, latency, split handling, closing-price rollover, streaming capacity and usage rights remain unverified. Keep only aggregate evidence here.
