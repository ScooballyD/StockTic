# ADR-002 · Market data

**Owner requirements confirmed. Provider selection pending.** [M0-T02](../ROADMAP.md)

## Selection criteria

- Require a free market-data plan with no recurring feed fees. Prefer real-time updates or a delay of a few minutes. Reject a feed with a nominal delay over 15 minutes.
- A future installation for a friend can require its own account. Keep credentials on each installation's backend. Exclude shared credentials and central redistribution from this design.
- Support the approved watchlist of up to 20 US equities and ETFs. Identify coverage and delay explicitly on both displays.

## How to evaluate a candidate

Start with Alpaca Basic as proposed in the [plan](../PROJECT_PLAN.md). Check current terms, individual account eligibility, private display, historical access and sampled retention. Record dated sources and unresolved restrictions. Verify any future third-party installation separately.

With an authorized account, test subscriptions, rate limits and retrieval of a compatible previous close. Compare source and receipt times during an active session. Record results without credentials or captured market payloads.

Distinguish intentional feed delay from the age of the last trade. A quiet symbol may have no new trades for more than 15 minutes. Show age, session and connection state separately. A disconnect must mark retained prices stale immediately upon detection, even within the delay budget.

If rights remain unclear, keep M4 blocked and continue with labeled synthetic data. A successful API call alone cannot establish usage rights.
