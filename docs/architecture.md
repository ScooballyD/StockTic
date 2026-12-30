# StockTic architecture

This is the planned v1 design. The [Finnhub spike](research/finnhub-spike.md#regular-session-polling-results) tested the polling schedule. Production integration belongs to M4.

## Access boundaries

The [approved target](adr/001-scope-and-stack.md#hosting-and-access) is one Pi 4 running Go, SQLite and the Python renderer. Go serves the dashboard files. React runs in the owner's phone or computer browser on the private LAN. Closing the browser or signing out leaves polling and scrolling running. M6 will test this arrangement under load before the owner confirms the host.

| Caller | Allowed | Reject |
| --- | --- | --- |
| Signed-in owner | View live data and preview, change watchlist and settings | Browser requests from disallowed origins, including WebSocket upgrades |
| Python renderer | Read display data and settings with a scoped device credential | Configuration writes or owner access |
| Signed-out browser or other local process without credentials | Sign-in only on the private dashboard | Live snapshots, streams and configuration access |

Check browser origins against the configured dashboard origins and enforce authentication separately. Keep the renderer on loopback when colocated. Other processes on the Pi can reach loopback, so retain device authentication. If Go and SQLite move to the spare host, explicitly enable the read-only renderer connection over the LAN. That connection now depends on network availability. The credential-free synthetic demo stays isolated from live data and owner configuration.

## Authentication and threat model

The owner approved these v1 requirements for the private installation. The credential-free synthetic demo remains separate.

| Threat | Planned control |
| --- | --- |
| Unauthorized setup or password guessing | Set one local owner password during trusted initial setup. No public registration or default password. Store only a salted password hash in a protected file outside the web root and SQLite. Apply progressive delays after five failed attempts. Provide a local administrator reset that revokes owner sessions. |
| Stolen or abandoned browser session | Use an opaque session ID in a Secure, HttpOnly, SameSite cookie. Keep session state in Go memory. Expire after 24 hours without owner activity or seven days from login, whichever happens first. Background updates and heartbeats do not count as activity. |
| Forged browser requests | Require CSRF protection for cookie-authenticated changes. Check allowed browser origins on WebSocket upgrades and authorize every operation. |
| Network interception | Use locally trusted HTTPS and WSS for the deployed dashboard and any LAN renderer. Establish trust on each client during setup. Permit plain HTTP for loopback-only development. Document certificate renewal before deployment. |
| Compromised renderer | Generate a unique, persistent read-only token automatically for each renderer. Restrict file access, support revocation and rotation, and reject configuration writes. Never send the provider key to a client. |
| Leaked secrets or stolen hardware | Restrict access to credentials, keep them out of URLs and logs, and rotate exposed secrets. Physical access to storage remains a risk because unattended boot requires access to runtime credentials. |

### Unattended operation

Logout and expiry invalidate the affected session and close its dashboard streams. Backend restart clears all browser sessions. On authentication failure, stop dashboard retries and show sign-in. Owner session loss must never stop polling, change the saved display state or disconnect the independently authenticated renderer.

Start the backend and renderer at boot and restart failed services automatically. After restart the renderer reuses its own credential without owner login. A revoked credential requires reprovisioning. Keep automatic retries for transient outages separate from authentication failures.

**Planned verification:** With synthetic updates running, simulate both session deadlines, logout and backend restart. Confirm old sessions cannot fetch snapshots or reopen streams. Verify polling and display updates continue through browser expiry and resume after restart without login. Reject disallowed browser origins, forged writes, revoked tokens and renderer writes. Test certificate renewal and a cold boot with the display saved off.

## From provider to display

One Go backend runs on the selected host and owns the provider credentials, watchlist and latest observations. The [component diagram](PROJECT_PLAN.md#component-model) shows how the same backend serves the dashboard and Pi.

1. The backend polls Finnhub over REST using [one shared schedule](adr/002-market-data.md#rest-only-ingestion). A 20-symbol watchlist generates 20 scheduled quote requests per minute, whether one or several displays are connected. The synthetic provider works offline with a deterministic clock.
2. The backend checks source time, session and eligibility. It calculates daily change only with a compatible reference close. It keeps current quotes in memory and stores configuration under [ADR-003](adr/003-storage.md).
3. The dashboard uses REST for configuration reads and writes. Both clients can read snapshots over REST. Each backend WebSocket starts with a complete snapshot followed by revisioned price, status and configuration updates. Neither reconnection nor scrolling triggers a Finnhub request.

## What happens between polls

The renderer scrolls continuously while enabled. The backend tracks quote age from the provider timestamp, independently of the last successful HTTP response. A repeated timestamp can indicate a healthy request and an aging quote at the same time. Status changes must reach clients even when the price stays the same.

After a watchlist save, update the schedule from committed state. Discard responses from obsolete requests and clear removed symbols and their references. Show a newly added symbol as pending on the dashboard and explain any initial retrieval failure there. Omit it from the ticker and preview until its first valid quote.

## Failure recovery

While enabled, keep scrolling retained quotes for the entire outage. Attach the [yellow warning triangle](adr/002-market-data.md) to each affected quote on every pass. Never replace available prices with a timeout message. When disconnected or awaiting recovery with no retained quotes, scroll a short connection status instead. An off display stays blank in all cases.

| Failure | Detection and recovery |
| --- | --- |
| Finnhub polling fails | Flag affected retained quotes immediately on detection. Back off transient retries within the shared request budget. Check clock health and clear warnings individually as eligible data recovers. A scheduled close alone is normal. |
| Client loses its backend connection | Send a backend heartbeat every 10 seconds even in quiet markets. Treat a closed connection immediately or 30 seconds without a heartbeat as a disconnect. The affected client marks retained quotes stale locally. Retry after 1 second with increasing delays capped at 30 seconds. |
| Client reconnects | Apply the complete snapshot before incremental updates. Respect its watchlist, settings and per-symbol freshness. A heartbeat alone cannot clear a stale warning. |
| Pi restarts | Start services automatically, restore settings and watchlist from SQLite and fetch new quotes and reference closes. No prices survive a full power cycle. Show unavailable change when the reference cannot be verified. |

Verify with synthetic failures. Interrupt polling while heartbeats continue, then silence the stream while polling succeeds. Check the warning on successive passes, restore just one symbol and verify the others stay flagged. Repeat with the display off and after a cold start with no quotes.
