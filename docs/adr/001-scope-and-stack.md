# ADR-001 · Scope and stack for v1

**Scope and stack approved** · Hosting pending validation · [M0-T01](../ROADMAP.md)

## Context

One owner wants the browser and physical ticker to agree on prices, changes and feed status. A reviewer should be able to run the same application without an account or display.

## Decisions

1. Support one editable watchlist of up to 20 US equities and ETFs, including any reference symbols. Allow multiple read-only displays. The owner can change settings and the watchlist. Exclude trading and brokerage access.
2. Target continuous operation without requiring a development PC. Evaluate running the Go service, PostgreSQL, dashboard files and Python renderer on one Pi. A spare computer is available as a fallback host. Keep the existing client/server boundary in either arrangement.
3. Use one modular Go service for provider connections, price calculations, freshness and delivery. Use PostgreSQL for durable state. Use React and TypeScript for the dashboard and preview, and Python for the Pi renderer. Both clients consume the same server protocol.

## Consequences

Central processing keeps credentials on one host and prevents clients from disagreeing about how to calculate changes. The host must remain available for fresh updates. If it fails, both clients must indicate disconnection and mark retained values stale. On reconnect they need a fresh snapshot.

Separate renderers allow hardware-specific timing but require shared examples to verify consistent output. PostgreSQL adds a local service to operate and test.

## Decision boundary

The owner approved the v1 feature scope and stack. The owner will choose the host after the M6 one-panel test, before M7 deployment. In ADR-004, plan to measure frame timing during database writes and dashboard use, check resource usage, and verify unattended recovery after reboot and network loss. A shared Pi adds resource contention and a single point of failure.

Keep the plan's authenticated LAN access and synthetic demo defaults. Possible devices for friends are a future use case. ADR-002 should distinguish independent installations with their own credentials from redistribution of a shared feed. Neither is approved for third-party use here.

Storage policy and panel selection belong to ADR-003 and ADR-004. This record does not approve dependencies, purchases or a public API.
