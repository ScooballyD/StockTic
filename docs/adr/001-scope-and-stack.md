# ADR-001 · Scope and stack for v1

**Scope and stack approved** · Hosting pending validation · SQL engine reopened for M0-T03 · [M0-T01](../ROADMAP.md)

Removing the price archive reopened the original PostgreSQL decision. SQLite is the first candidate for ADR-003. The backend retains sole ownership of storage in either case.

## Context

One owner wants the browser and physical ticker to agree on prices, changes and feed status. A reviewer should be able to run the same application without an account or display.

## Decisions

1. Support one editable watchlist of up to 20 US equities and ETFs, including any reference symbols. Allow multiple read-only displays. The owner can change settings and the watchlist. Exclude trading and brokerage access.
2. Target continuous operation without requiring a development PC. Evaluate running the Go service, SQL storage, dashboard files and Python renderer on one Pi. A spare computer is available as a fallback host. Keep the existing client/server boundary in either arrangement.
3. Use one modular Go service for provider connections, price calculations, freshness and delivery. Use React and TypeScript with built-in state and browser networking for the dashboard and preview, and Python for the Pi renderer. Both clients consume the same server protocol.
4. Use structured logs, built-in diagnostics and a Go test harness for v1. Keep the performance and failure-recovery targets in section 6 of the [plan](../PROJECT_PLAN.md). Additional monitoring, state management and load-testing tools require a demonstrated gap.

## Consequences

Central processing keeps credentials on one host and prevents clients from disagreeing about how to calculate changes. The host must remain available for fresh updates. If it fails, both clients must indicate disconnection and mark retained values stale. On reconnect they need a fresh snapshot.

Separate renderers allow hardware-specific timing but require shared examples to verify consistent output. A single-Pi renderer can use loopback. Review the trust boundary in M0-T05 before changing device authentication. The spare-host arrangement still requires authenticated network access.

## Decision boundary

The owner approved the v1 feature scope and stack. The owner will choose the host after the M6 one-panel test, before M7 deployment. In ADR-004, plan to measure frame timing during database writes and dashboard use, check resource usage, and verify unattended recovery after reboot and network loss. A shared Pi adds resource contention and a single point of failure.

Keep the plan's authenticated LAN access and synthetic demo defaults. Possible devices for friends are a future use case. [ADR-002](002-market-data.md) excludes shared credentials and redistribution.

Storage policy and panel selection belong to ADR-003 and ADR-004. This record does not approve dependencies, purchases or a public API.
