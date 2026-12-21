# StockTic roadmap

The [engineering plan](PROJECT_PLAN.md) defines the gates in section 5. This tracker records progress and evidence.

| Milestone | Status |
| --- | --- |
| M0 · Scope and technical validation | IN_PROGRESS |
| M1 · Reproducible foundation | NOT_STARTED |
| M2 · Domain and synthetic streaming | NOT_STARTED |
| M3 · Persistence and configuration | NOT_STARTED |
| M4 · Live provider | NOT_STARTED |
| M5 · Dashboard and preview | NOT_STARTED |
| M6 · Device and physical display | NOT_STARTED |
| M7 · Reliability, security and deployment | NOT_STARTED |
| M8 · Portfolio release | NOT_STARTED |

## M0 tasks

| Task | Status | Evidence needed |
| --- | --- | --- |
| M0-T01 · Scope and stack | DONE | Owner confirmed scope and stack in [ADR-001](adr/001-scope-and-stack.md). Continuous operation preferred. Host selection deferred to the M6 test. |
| M0-T02 · Feed and rights | IN_PROGRESS | [Finnhub Free selected](adr/002-market-data.md) for the [M0-T02.4 technical test](research/market-data-providers.md#finnhub-validation). Account checks, private display and reference rights remain open. |
| M0-T03 · Storage and SQL review | NOT_STARTED | Evaluate SQLite first against PostgreSQL in ADR-003. Review keys, constraints and transactions using a watchlist edit. Decide reference recovery and the role of Docker Compose. |
| M0-T04 · Hardware | NOT_STARTED | ADR-004, compatible priced parts, power calculations and one-panel test plan. Purchases require approval. |
| M0-T05 · System outline | NOT_STARTED | Review use cases, data model, protocol and threat model. Compare a loopback-only Pi renderer with an authenticated LAN renderer. Document local access, browser origins and owner-only writes. |
| M0-T06 · Gate review | NOT_STARTED | Owner approval of plan and tracker, evidence links and owner explanation of coverage and backend responsibilities |

Record each deferred decision with its owner, resolution condition and affected milestone. Resolve safety and usage questions before starting dependent work. Synthetic development can proceed independently of live rights.

## M0-T03 decision criteria

Compare setup on a single Pi, resource use, Go driver and build requirements, concurrent settings updates, migration, crash recovery and backup/restore. Use one watchlist and one settings record as the baseline. Check that a failed edit leaves the previous watchlist intact. Use M0-T02.4 restart evidence to decide whether to fetch closes on demand or persist a minimal permitted set. Record the owner's choice before adopting engine-specific dependencies.

Prefer native development. Record whether Compose materially improves setup for the chosen engine. Keep a small Docker exercise in M1 without making container publishing a release gate.

## Verification across milestones

Use the M2 Go harness to establish baseline measurements, the M5 health panel to expose operational state and the M7 fault tests to check both. Preserve the [plan's performance targets](PROJECT_PLAN.md) and separate physical soak test. Record evidence as each milestone is reached.

## M1 workflow verification

The four [repository skills](../README.md#repository-skills) passed the skill-creator structural validator during M0. In a fresh session, verify discovery and test automatic selection for planning an issue, running checks, reviewing a diff and auditing milestone closure. Check that a general design question triggers none of these workflows. Record actual selections and handoff quality before closing this M1 task.
