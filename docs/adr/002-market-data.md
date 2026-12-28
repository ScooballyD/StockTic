# ADR-002 · Market data

**Finnhub Free selected provisionally by the owner. Live validation pending.** [M0-T02](../ROADMAP.md)

## Selection criteria

- Require a free market-data plan with no recurring feed fees. Prefer real-time updates or a delay of a few minutes. Reject a feed with a nominal delay over 15 minutes.
- A future installation for a friend can require its own account. Keep credentials on each installation's backend. Exclude shared credentials and central redistribution from this design.
- Support the approved watchlist of up to 20 US equities and ETFs. Identify coverage and delay explicitly on both displays.
- Show extended-hours prices when available. Prefer providers with extended-hours coverage, but keep otherwise suitable free feeds eligible.

## Ticker display

Append `EXT` to pre-market, after-hours and overnight trades. Determine the session from the trade timestamp so a delayed regular-session trade never gains an `EXT` suffix just because it arrived after hours. Compare the latest eligible extended trade with the most recent completed regular-session close.

Use white for the symbol and price, green for positive changes, red for negative changes, gray for unchanged values and cyan for `EXT`. Include explicit plus and minus signs so direction remains readable without color.

When the market is closed or the current extended session has no eligible trade for a symbol, show the latest regular close without a suffix. Keep that day's percentage change relative to the preceding regular session's close. Show an unavailable value for a missing price or a percentage without a compatible baseline. Keep market and connection status visible separately.

For stale values, use a yellow warning triangle with a dark exclamation mark beside the retained quote. Preserve any applicable `EXT` suffix. Keep the warning visible until freshness recovers. A scheduled market close alone does not make a price stale. Verify the icon at actual viewing distance during the one-panel test.

During provider evaluation, verify which sessions the free tier covers and whether the data distinguishes extended trades from delayed regular-session trades.

## Daily references

Keep the current price in memory. During regular trading, compare it with the preceding regular close. After the session, the ticker may need both the latest close and its predecessor to preserve that day's change. For extended trades the latest completed close becomes the baseline.

Keep no more than those two closes per active symbol in memory, with session date, source and adjustment basis. Discard superseded references and remove them when a symbol leaves the watchlist. [ADR-003](003-storage.md#daily-references-after-restart) describes refetching on restart and the live evidence and permissions required before considering persistence. Never accumulate price samples or retain provider payloads.

## Finnhub validation

See the [M0-T02.2 provider comparison](../research/market-data-providers.md) for the shortlist and remaining checks.

The ticker needs current trades and compatible references. Historical chart access is unnecessary. Confirm free account eligibility, private display and any necessary reference storage rights. Verify future third-party installations separately. Keep Alpaca as a fallback for owner review only if Finnhub fails the requirements.

With an authorized account, test subscriptions, rate limits and retrieval of a compatible previous close. Compare source and receipt times during an active session. Record results without credentials or captured market payloads.

Distinguish intentional feed delay from the age of the last trade. A quiet symbol may have no new trades for more than 15 minutes. Show age, session and connection state separately. A disconnect must mark retained prices stale immediately upon detection, even within the delay budget.

If rights remain unclear, keep M4 blocked and continue with labeled synthetic data. A successful API call alone cannot establish usage rights.
