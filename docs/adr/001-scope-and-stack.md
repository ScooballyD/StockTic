# ADR-001 · Scope and stack for v1

**Proposed** · Owner approval pending · [M0-T01](../ROADMAP.md)

## Context

One owner wants the browser and physical ticker to agree on prices, changes and feed status. A reviewer should be able to run the same application without an account or display.

## Proposed decisions

1. Support one editable watchlist of up to 20 US equities and ETFs, including any reference symbols. Allow multiple read-only displays. The owner can change settings and the watchlist. Exclude trading and brokerage access.
2. Start on the local machine. Enable private LAN access explicitly for authenticated clients. Use deterministic, clearly labeled synthetic data for the public demo and tests. Keep any authorized live feed private.
3. Use one modular Go service for provider connections, price calculations, freshness and delivery. Use PostgreSQL for durable state. Use React and TypeScript for the dashboard and preview, and Python for the Pi renderer. Both clients consume the same server protocol.

## Consequences

Central processing keeps credentials on one host and prevents clients from disagreeing about how to calculate changes. The host must remain available for fresh updates. If it fails, both clients must indicate disconnection and mark retained values stale. On reconnect they need a fresh snapshot.

Separate renderers allow hardware-specific timing but require shared examples to verify consistent output. PostgreSQL adds a local service to operate and test.

## Decision boundary

Record the owner's disposition for each numbered proposal before acceptance. Feed rights, storage policy and panel selection belong to ADR-002 through ADR-004. This proposal does not approve dependencies, purchases or a public API.
