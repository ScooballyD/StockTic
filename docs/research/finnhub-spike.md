# M0-T02.4 · Finnhub spike

The owner ran the authenticated REST checks locally. These results apply to the tested watchlist and account. See [ADR-002](../adr/002-market-data.md) for the display rules and [provider research](market-data-providers.md#finnhub-validation) for the remaining checks.

| Phase | Command from `scripts/spikes/finnhub` | Owner-reported result |
| --- | --- | --- |
| B · Single quote | `go run .` | Received a current price, previous close and timestamp. |
| C · Watchlist | `go run . -watchlist` | Received 20/20 quotes, including all five ETFs. Both change fields agreed to two decimal places for 20/20 quotes. |

The watchlist check sends one request per symbol with a one-second pause between requests. It calculates the difference and percentage from the returned current price and previous close, then compares them with Finnhub's reported changes. Agreement establishes internal consistency for this run. The inputs and comparison values come from the same source.

The run time, session and quote ages were not reported. Exchange coverage, latency, split handling, closing-price rollover, streaming capacity and usage rights remain unverified. Keep only aggregate evidence here.

### Extended-hours REST checks

On 2026-12-29 the owner reported the pre-close baseline for the 2:55 PM Central checkpoint. The output did not include an exact start time. All 20 quotes returned and both change calculations matched to two decimal places for all 20.

| Checkpoint (Central) | AAPL age | NVDA age | SPY age | QQQ age |
| --- | ---: | ---: | ---: | ---: |
| Dec 29 pre-close | 13 s | 15 s | 28 s | 30 s |
| Dec 29 first after-hours check (~3:20 PM Central) | 20m57s | 21m00s | 21m14s | 21m15s |
| Dec 29 second after-hours check (~3:40 PM Central) | 40m42s | 40m44s | 40m58s | 40m59s |

Both after-hours checks returned 20/20 quotes with matching change calculations. Ages ranged from 20m57s to 21m18s, then 40m42s to 41m02s. The four tracked ages rose by 19m44s–19m45s. Reported changes stayed the same across all 20 symbols. The output omitted exact start times.

No after-hours update was evident in either sample. This is consistent with quotes held near the regular close. It does not verify an official closing price or rule out extended coverage in other sessions. Keep EXT off for these observations. Check premarket separately on Dec 30 at 8:00 and 8:15 AM Central.

Compare each later quote age with the elapsed time since the regular close, allowing for sequential requests. A timestamp after the close is evidence of an update. Verify the observation represents an eligible extended-hours trade before labeling it EXT.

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

### 2026-12-28 · Clock synchronization follow-up

| Start UTC (local clock) | Run | Elapsed | Messages | Heartbeats | Future events | Symbols accepted |
| --- | --- | --- | --- | --- | --- | --- |
| 16:19:38 | Watchlist | 1m59.999s | 202 | 2 | 496 | 0/20 |
| 16:25:02 | AAPL | 1m | 12 | 1 | 20 | 0/1 |

Both runs connected on the first attempt during regular US trading hours. Each reported zero invalid and zero older-or-tied events. Messages can contain multiple trades. All 516 trade events failed the [timestamp check](../../scripts/spikes/finnhub/events.go#L81), leaving no event-age percentiles or reliable coverage estimate.

Around 16:29 UTC, Windows reported an unsynchronized local clock. Three samples against time.windows.com showed the PC about 703 ms behind.

Windows reported a successful sync at 16:32:34 UTC. The owner repeated the watchlist at 16:32:40 UTC for 2m0.001s. One connection attempt yielded 240 messages including two heartbeats. All 520 trades were marked future, with zero invalid, older-or-tied or accepted events. At 16:35 UTC three samples each against time.windows.com and time.google.com still placed the PC 701–704 ms behind. Neither offset measurement was simultaneous with the trades.

### Clock offset and trade timestamps

On 2026-12-28 at 16:37:45 UTC, the owner ran the 20-symbol watchlist for two minutes. One connection attempt yielded 209 messages including two heartbeats. The [future timestamp summary](../../scripts/spikes/finnhub/events.go#L118) counted trades from 16 distinct requested symbols. All 441 trades were rejected as future events. No events were invalid, older or tied. No symbols had an accepted event.

| Timestamp lead over local receipt time | Minimum | Median | p95 | Maximum |
| --- | --- | --- | --- | --- |
| 441 rejected events | 367 ms | 639 ms | 670 ms | 674 ms |

The entire range fits within the 701–704 ms clock offset measured about two minutes earlier. This supports clock skew as the explanation. The measurements were not simultaneous, so they establish neither feed latency nor a safe tolerance. Coverage for the four quiet symbols remains unknown.

### Regular-session follow-up

On 2026-12-28 at 18:32:09 UTC, the owner ran the watchlist for 2m0.001s. One connection attempt yielded 245 messages including two heartbeats. The spike accepted newer trades for 19 of 20 symbols. SCHD had no usable event, so its subscription remains unconfirmed.

| Classification | Events | Timing relative to the PC clock |
| --- | ---: | --- |
| Newer | 239 | Age at receipt p50 36 ms, p95 210 ms |
| Older or tied | 300 | The combined counter cannot distinguish late arrivals from trades sharing a millisecond. |
| Future | 61 | Across 11 symbols, lead 1–10 ms, p50 4 ms, p95 9 ms |
| Invalid | 0 | None |

The future share fell from 441/441 to 61/600 (10.2%) with the same strict filter. At 18:39 UTC, about five minutes after the run ended, three samples each against time.windows.com and time.google.com placed the PC 24–26 ms behind. This supports the clock-skew explanation, but the later reading cannot correct individual event ages. The age percentiles cover only accepted trades.

At 18:41:43 UTC the owner started a five-minute watchlist run. One connection attempt yielded 504 messages including five heartbeats. Of 1,124 trades, 547 advanced the latest timestamp and 577 were older or tied. None were invalid or future. Accepted event age was 84 ms at p50 and 504 ms at p95. No simultaneous clock offset was recorded. See the [M1, M4 and M7 checks](../ROADMAP.md#clock-synchronization).

The second run observed 17/20 symbols. SPY and VOO appeared in the preceding run but were absent alongside SCHD in this one. Each symbol starts without a prior trade, so the [ordering check](../../scripts/spikes/finnhub/events.go#L90) cannot reject its first valid trade. The client received no trade for these three symbols in the decoded batches. This does not establish market inactivity or a subscription rejection.

### ETF delivery experiment

Run one command at a time from `scripts/spikes/finnhub` during regular trading with the key already set. Keep the full summary for each run. Record aggregate availability only.

1. `go run . -stream -spy -duration 5m` isolates SPY on its own connection.
2. `go run . -stream -watchlist -reverse -duration 5m` sends the same 20 subscriptions in reverse order. SPY moves from position 16 to 5. Check whether gaps follow particular symbols or subscription positions.
3. `go run . -stream -watchlist -compare -duration 5m` restores the original order. During each connection, sample SPY, VOO, SCHD and QQQ in rotation, waiting five seconds between REST requests. QQQ was observed in both prior runs. No second terminal is needed.

Each comparison row counts usable REST samples, timestamp advances after the first sample, future REST timestamps excluded from the baseline, and accepted newer WebSocket trades. Fewer than two usable REST samples are inconclusive. Polling stops on a request error and the stream continues. Counters restart per connection, while the final stream summary covers the full run.

REST advances with zero newer WebSocket trades indicate a delivery difference worth repeating. Check rejected events as well. A quote timestamp can change independently of a streamed trade. The counts need not match, and these sequential trials cannot establish a venue, entitlement or subscription-order cause on their own.

### ETF delivery results

Owner-reported regular-session runs on 2026-12-28. Each lasted five minutes with one connection attempt, five heartbeats and zero invalid or future events. Ages cover accepted newer trades only.

| UTC start | Run | Observed | Missing | Messages | Newer | Older or tied | Age p50 / p95 |
| --- | --- | --- | --- | ---: | ---: | ---: | --- |
| 19:21:07 | SPY alone | 1/1 | None | 6 | 1 | 0 | 201 / 201 ms (one sample) |
| 19:27:14 | Reversed | 18/20 | SCHD, SPY | 505 | 524 | 605 | 142 / 407 ms |
| 19:32:35 | Original order with REST comparison | 19/20 | SCHD | 468 | 492 | 598 | 125 / 306 ms |

In the last run, each ETF had 15 usable REST samples, hence 14 opportunities for its timestamp to advance. No REST samples were future-dated.

| ETF | REST timestamp advances | Newer WebSocket trades |
| --- | ---: | ---: |
| SPY | 12 | 3 |
| VOO | 11 | 4 |
| SCHD | 11 | 0 |
| QQQ | 12 | 64 |

SPY delivered a trade even in isolation, but only one. Moving SPY and SCHD earlier did not eliminate gaps. SCHD delivered no trades in either order despite advancing REST timestamps during the comparison. The results demonstrate uneven delivery on this connection. They do not identify a cause, establish actual price changes, or measure how far behind the market the quotes were.

### REST polling experiment

During regular US trading, allow at least 15 minutes before the close. From `scripts/spikes/finnhub` with `FINNHUB_API_KEY` already set, run `go run . -poll` alone. Avoid other requests on the account during the experiment. Keep the UTC start, totals and final table. No prices, credentials or provider payloads are needed.

The experiment schedules 15 one-minute passes through the original 20 symbols. Each request gets a three-second slot. There are no retries or catch-up requests. Ctrl+C prints partial results. HTTP 401, 403 or 429 stops the run early. The request total counts attempts, including failed requests.

| Column | Meaning |
| --- | --- |
| OK / Adv | Usable samples and advances beyond the highest prior quote timestamp. A complete run has at most 15 samples and 14 advances per symbol. |
| Age50/max(s) | Median and maximum age at receipt in whole seconds. Age includes quiet trading and local clock error. |
| MaxGap | Longest observed interval from a baseline or advance to the next advance, including a trailing wait through the last usable sample. A dash means insufficient data. |
| >3m / >15m | Counts over three and 15 minutes old. The three-minute target is an experimental interpretation of “a few minutes.” Both columns count samples over 15 minutes. |
| Future / Fail / Miss | Future timestamps excluded from ages, failed requests including timeouts, and expired slots skipped before a request could start. |

#### Regular-session polling results

The owner ran the experiment for 15 minutes starting 2026-12-28 at 20:20:38 UTC. All 300 requests returned usable quotes. Every symbol, including SPY, VOO and SCHD, recorded all 14 possible timestamp advances (280/280 overall). Each reported a maximum gap of one minute. No requests failed, hit HTTP 429 or missed their slot. No timestamps were future-dated.

Per-symbol median ages at receipt ranged from 16 to 26 seconds. The oldest sample was 42 seconds (DIS). No sample exceeded either freshness threshold. With on-time one-minute refreshes, that sample could reach roughly 102 seconds just before replacement. This is an estimate, not a measured display delay.

The owner approved [staggered REST-only polling](../adr/002-market-data.md#rest-only-ingestion) for v1. The WebSocket experiments above remain comparison evidence. A timestamp advance does not require a price change. This run leaves sustained reliability, venue coverage, extended hours, daily reference recovery and usage rights open.

#### Polling functions

- [runPoll · poll.go:61](../../scripts/spikes/finnhub/poll.go#L61) schedules each request relative to the original start. A deadline prevents a slow request from consuming the next symbol's time.
- [observe · poll.go:23](../../scripts/spikes/finnhub/poll.go#L23) measures age and gaps for each symbol, excluding future timestamps so they cannot inflate freshness.
- [report · poll.go:46](../../scripts/spikes/finnhub/poll.go#L46) summarizes a symbol's samples and errors without printing quotes.
- [TestPollSchedule · poll_test.go:12](../../scripts/spikes/finnhub/poll_test.go#L12) uses Go's simulated clock to verify all 300 request slots offline. [TestPollFreshness · line 36](../../scripts/spikes/finnhub/poll_test.go#L36) checks the age thresholds, ties, timestamp regressions and future rejection.
- [TestPollStops · poll_test.go:50](../../scripts/spikes/finnhub/poll_test.go#L50) checks immediate stops on authorization or quota errors. [TestPollTimeoutAndCancel · line 64](../../scripts/spikes/finnhub/poll_test.go#L64) verifies continued polling after a timeout and safe partial reporting after cancellation.

### Code references

- [selectSymbols · main.go:14](../../scripts/spikes/finnhub/main.go#L14) checks flag combinations and selects the requested list. Cloning before reversal preserves the baseline order.
- [fetchQuoteContext · quote.go:33](../../scripts/spikes/finnhub/quote.go#L33) binds an HTTP request to a cancellation signal so closing the stream interrupts an outstanding quote request.
- [record · comparison.go:23](../../scripts/spikes/finnhub/comparison.go#L23) tracks the highest usable timestamp and counts later updates. Repeated quotes cannot inflate the advance count.
- [poll · comparison.go:39](../../scripts/spikes/finnhub/comparison.go#L39) rotates through the ETFs and pauses between requests to limit traffic. It stops on errors without logging private responses.
- [start · comparison.go:64](../../scripts/spikes/finnhub/comparison.go#L64) starts polling in the background and returns a cleanup function that stops it and prints counts for that connection.
- [TestExperimentModes · comparison_test.go:14](../../scripts/spikes/finnhub/comparison_test.go#L14) verifies the symbol order and rejects conflicting flags. [TestQuoteProgress · line 40](../../scripts/spikes/finnhub/comparison_test.go#L40) checks that old, tied and future quotes cannot count as advances.
- [TestComparisonStopsOnLimit · comparison_test.go:50](../../scripts/spikes/finnhub/comparison_test.go#L50) simulates a rate limit to check that polling stops safely. [TestComparisonWindow · line 74](../../scripts/spikes/finnhub/comparison_test.go#L74) cancels an in-flight request and checks that earlier connections do not contribute to the current trade count.
