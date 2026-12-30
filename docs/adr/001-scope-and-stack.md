# ADR-001 · Scope and stack for v1

**Scope, stack and access model approved** · Single-Pi target pending M6 validation · [M0 tasks](../ROADMAP.md#m0-tasks)

After removing the price archive, the owner selected SQLite with `modernc.org/sqlite` in [ADR-003](003-storage.md). The backend retains sole ownership of storage.

## Context

One owner wants the browser and physical ticker to agree on prices, changes and feed status. A reviewer should be able to run the same application without an account or display.

## Decisions

1. Support one editable watchlist of up to 20 US equities and ETFs, including any reference symbols. Allow multiple read-only displays. The owner can change settings and the watchlist. Exclude trading and brokerage access.
2. Target continuous operation on a standalone Raspberry Pi 4. Run Go, SQLite and the Python renderer there and serve the React files to the owner's browser. Keep a spare computer as a fallback backend host if the M6 test fails. Retain the same client protocol in either arrangement.
3. Use one modular Go service for provider connections, price calculations, freshness and delivery. Use React and TypeScript with built-in state and browser networking for the dashboard and preview, and Python for the Pi renderer. Both clients consume the same server protocol.
4. Use structured logs, built-in diagnostics and a Go test harness for v1. Keep the performance and failure-recovery targets in section 6 of the [plan](../PROJECT_PLAN.md). Additional monitoring, state management and load-testing tools require a demonstrated gap.

## Consequences

Central processing keeps credentials on one host and prevents clients from disagreeing about how to calculate changes. The host must remain available for fresh updates. If it fails, both clients must indicate disconnection and mark retained values stale. On reconnect they need a fresh snapshot.

## Hosting and access

The owner approved private LAN access for v1. One local password account per installation controls both viewing and editing the live dashboard. Use locally trusted HTTPS and secure WebSockets. No internet-facing dashboard or guest access. The ticker runs unattended without an active browser session.

Prefer a read-only renderer connection over loopback on the Pi. This keeps display traffic independent of the LAN. If the backend moves to a separate host, use an authenticated read-only LAN connection and handle network interruptions. Automatically provision a persistent, scoped credential per renderer in both arrangements. See the [authentication and threat model](../architecture.md#authentication-and-threat-model).

## Decision boundary

The owner approved the v1 feature scope and stack. The owner will choose the host after the M6 one-panel test, before M7 deployment. In ADR-004, plan to measure frame timing during database writes and dashboard use, check resource usage, and verify unattended recovery after reboot and network loss. A shared Pi adds resource contention and a single point of failure.

Keep the plan's authenticated LAN access and synthetic demo defaults. Possible devices for friends are a future use case. [ADR-002](002-market-data.md) excludes shared credentials and redistribution.

Storage policy and panel selection belong to ADR-003 and ADR-004. This record does not approve dependencies, purchases or a public API.
