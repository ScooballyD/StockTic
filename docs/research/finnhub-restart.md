# M0-T02.4 · Phase E session and restart experiment

Run `go test -count=1 -run TestSessionRestart -v` from `scripts/spikes/finnhub`. The test uses the Phase C calculation with a synthetic calendar, known price bases and simulated restart inputs. It does not contact Finnhub or write prices to disk.

| Synthetic scenario | Result |
| --- | --- |
| Friday closes at 105 after Thursday's 100 | 105, +5.00% through the weekend |
| Extended trade at 106 | 106, +0.95% EXT relative to Friday |
| Friday recovered without Thursday | 105, change unavailable. The extended trade still has a usable baseline. |
| Friday repeated as its own predecessor | Change unavailable, avoiding a false 0.00% |
| Two compatible closes restored with dates, sources and adjustment bases | Same daily change as uninterrupted operation |

**T03 implication.** Prefer refetching references if the account can recover both compatible closes. Otherwise evaluate a permitted rolling pair per active symbol. A missing or incompatible baseline must remain visible as unavailable.

**Live evidence still needed.** Compare the same symbol around regular close, after restarting, and before the next open. Check whether the quote timestamp advances, when the previous close rolls forward, and whether both reference dates and adjustment bases can be verified. Record only timing, availability and agreement. A new REST request alone cannot establish which session a price represents. The [stream observations](finnhub-spike.md) also leave venue coverage and trade eligibility open.
