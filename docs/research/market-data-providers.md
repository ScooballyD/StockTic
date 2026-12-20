# M0-T02.2 · Free US market-data feeds

Reviewed 2026-12-20 UTC against [ADR-002](../adr/002-market-data.md). This is a documentation review. No account, live connection or storage permission has been verified.

**The owner selected Finnhub Free for M0-T02.4.** Alpaca Basic remains a fallback. Historical candles are unnecessary because v1 displays prices and changes without charts. Both candidates must supply compatible closing prices. For example, after a $100 close followed by a $105 close, the ticker must retain +5% overnight even if the provider rolls its previous-close field forward to $105. Verify that behavior on a cold start as well as across a running session.

## Free-tier comparison

| Candidate | Capacity and delay | Decision |
| --- | --- | --- |
| [Alpaca Basic](https://docs.alpaca.markets/us/docs/about-market-data-api) | Real-time IEX for US equities and ETFs. 30 streaming symbols, 200 historical requests/minute. History listed from 2016 with a recent-data restriction. | Fallback. Verify reference prices, session coverage and rights. |
| [Finnhub Free](https://finnhub.io/pricing) | 50 streaming symbols and 60 requests/minute. [API docs](https://finnhub.io/docs/api) describe real-time US trades and a quote with previous close. | Selected for testing. Verify venues, ETF coverage, extended hours, close rollover and rights. Consolidated coverage is unconfirmed. |
| [Twelve Data Basic](https://twelvedata.com/pricing) | Real-time US equities and ETFs, 8 trial streaming credits, 8 API credits/minute and 800/day. Basic specifies non-display use. [Extended hours](https://support.twelvedata.com/en/articles/5195429-pre-post-market-data) require a paid plan. | Exclude. Insufficient streaming capacity and no suitable free display entitlement identified. |
| [Massive Stocks Basic](https://massive.com/pricing) | 5 requests/minute, two years of history, end-of-day delivery. The 15-minute delayed plan costs money. | Exclude. Even minute bars delivered after the close miss the intraday deadline. |
| [Alpha Vantage](https://www.alphavantage.co/support/) | Standard free keys allow 25 requests/day. Both real-time and 15-minute delayed US stock data are premium offerings. | Exclude. Higher request quotas alone would not resolve the delay restriction. |

## Capacity for 20 symbols

Use a single backend subscription for both displays. Alpaca leaves 10 symbol slots and Finnhub leaves 30. For a conservative illustration, 20 separate daily reference requests would consume 10% of one minute's Alpaca historical budget. Finnhub could handle 20 individual quote requests in a minute, but recommends streaming for continuous updates.

At one Twelve Data credit per symbol, a 20-symbol refresh needs at least three minute windows at 8 credits/minute. A five-minute cadence over 390 regular-session minutes costs 20 × 78 = 1,560 credits per day. A 15-minute cadence costs 520, but leaves little room for delivery delays and cannot resolve display restrictions.

## Finnhub validation

1. Check the terms at signup for individual eligibility, personal display on the Pi and browser, and use of the minimum reference closes. Record dated evidence. Do not enable live integration with unresolved rights.
2. Test the authorized free account with 20 symbols including ETFs. Check actual venue coverage, trade eligibility and extended sessions. Record subscription failures and aggregate timing measurements without credentials or raw payloads.
3. Check the previous close against the last completed session, including a weekend and split scenario using synthetic inputs where needed. Compare an uninterrupted session with a cold start. If the reference is incompatible, show an unavailable change.
4. Confirm delayed regular trades never gain an EXT label. Exercise invalid subscriptions, quiet symbols and disconnects with synthetic inputs. Record any missing capabilities for M0-T02.5 and M0-T03.

If Finnhub fails, continue synthetic development and review Alpaca with the owner. Do not add a second integration. Alpaca documents [IEX-only paper accounts](https://docs.alpaca.markets/us/docs/paper-trading). Verify actual eligibility for [delayed SIP](https://docs.alpaca.markets/us/docs/real-time-stock-pricing-data) before relying on broader coverage.
