# StockTic roadmap

The [engineering plan](PROJECT_PLAN.md) defines the gates in section 5. This roadmap is the single source of truth for milestone and task status, blockers and evidence links. Use `NOT_STARTED`, `IN_PROGRESS`, `BLOCKED` or `DONE`.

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
| M0-T02 · Feed and rights | IN_PROGRESS | Owner approved [REST-only polling](adr/002-market-data.md#rest-only-ingestion) after [300/300 usable quotes](research/finnhub-spike.md#regular-session-polling-results) and [streaming gaps](research/finnhub-spike.md#etf-delivery-results). [Two after-hours checks](research/finnhub-spike.md#extended-hours-rest-checks) showed no fresh updates. Premarket, overnight, sustained coverage, close recovery and usage rights remain open. |
| M0-T03 · Storage and SQL review | DONE | [Owner-approved schema](adr/003-storage.md#approved-schema) and [file-backed tests](testing.md#file-backed-sqlite-spike). Live close recovery remains with M0-T02.4. |
| M0-T04 · Hardware | IN_PROGRESS | Owner reports all [one-panel prototype hardware](adr/004-hardware.md#one-panel-prototype-budget) acquired. Confirm actual parts, included cables and delivered cost. Physical compatibility awaits the M6 test. |
| M0-T05 · System outline | DONE | Owner approved the [single-Pi target and private dashboard](adr/001-scope-and-stack.md#hosting-and-access), [authentication and threat model](architecture.md#authentication-and-threat-model), [REST and WebSocket flow](architecture.md#from-provider-to-display) and [outage behavior](architecture.md#failure-recovery). Verify [unattended operation](architecture.md#unattended-operation) in M6–M7. |
| M0-T06 · Gate review | NOT_STARTED | Owner approval of plan and tracker, evidence links and owner explanation of coverage and backend responsibilities |

Record each deferred decision with its owner, resolution condition and affected milestone. Resolve safety and usage questions before starting dependent work. Synthetic development can proceed independently of live rights.

## M0-T03 decision criteria

For SQL, start with Harvard's **CS50 SQL — Relating** on YouTube. The chapters on [keys](https://www.youtube.com/watch?v=_2t18Hy9Z0Y&t=815s) and [joins](https://www.youtube.com/watch?v=_2t18Hy9Z0Y&t=3347s) connect to the watchlist example, where a left join keeps symbols visible even when optional labels are missing. Follow the [learning workflow](learning.md) for new topics.

The [engine comparison](research/storage-comparison.md) informed the owner's selection of SQLite with `modernc.org/sqlite`. Use native development. Revisit Docker only if it serves a concrete project requirement.

- **T03.3** · Reviewed the [schema](../scripts/spikes/storage/schema.sql). [CS50 SQL — Designing](https://www.youtube.com/watch?v=QzRW6bfv3Fo&t=2727s) covers the constraints behind the watchlist limit and settings row.
- **T03.4** · [File-backed tests](testing.md#file-backed-sqlite-spike) passed on Windows, including failed edits, concurrent reads and saves, migration, restart, zero-speed rejection, off/on settings and backup recovery. Linux ARM64 cross-compiled. Pi execution remains unverified.
- **T03.5** · [CI run #10](https://github.com/ScooballyD/StockTic/actions/runs/51421939048) passed all checks including file-backed recovery. On 2026-12-29 the owner approved [refetching closes after restart](adr/003-storage.md#daily-references-after-restart) and showing an unavailable percentage without a verified baseline. Verify live recovery under M0-T02.4 before relying on it in M4.

## Verification across milestones

Use the M2 Go harness to establish baseline measurements, the M5 health panel to expose operational state and the M7 fault tests to check both. Preserve the [plan's performance targets](PROJECT_PLAN.md) and separate physical soak test. Record evidence as each milestone is reached.

### Clock synchronization

The [Finnhub clock experiment](research/finnhub-spike.md#clock-offset-and-trade-timestamps) motivates these checks on whichever host runs the backend.

| Milestone | Status | Evidence required |
| --- | --- | --- |
| M1 · Startup | NOT_STARTED | Demonstrate automatic NTP synchronization and measured clock accuracy at startup. Test an offline boot, continued synthetic operation and automatic live readiness once time is verified. |
| M4 · Live timestamps | NOT_STARTED | Record clock offset during live REST polling. Justify the future timestamp limit, including zero if appropriate, and test acceptance and rejection at the boundary. |
| M7 · Drift and recovery | NOT_STARTED | Inject drift, clock jumps and loss of synchronization. Verify stale indicators, health reporting and automatic recovery with fresh data. Link measured recovery times and runbook steps. |

### Market data delivery

| Milestone | Status | Evidence required |
| --- | --- | --- |
| M2 · Client updates | NOT_STARTED | Use synthetic data to verify that the backend pushes snapshots and updates to both clients over WebSockets independently of the provider. |
| M4 · REST ingestion | NOT_STARTED | After the rights gate, verify the [shared polling schedule](architecture.md#from-provider-to-display) with up to 20 symbols. Measure per-symbol freshness, test watchlist edits, and verify that additional displays do not multiply requests. |
| M7 · Polling recovery | NOT_STARTED | Test timeouts, rate limits and stale indicators. Measure provider recovery and per-symbol freshness separately against the [engineering targets](PROJECT_PLAN.md). |

## M1 repository structure

**P2 · Architect agent only.** The architect agent will confirm the remaining scope with the owner at M1 kickoff, implement P2.1–P2.6 and record verification evidence. The builder agent must skip these tasks. If other M1 work depends on P2, flag the dependency for the architect agent and continue with independent work.

| Task | Status | Evidence required |
| --- | --- | --- |
| P2.1 · Component instructions | NOT_STARTED | Add component-specific rules to backend, web and device `AGENTS.md` files as each component becomes active. Verify discovery from the repository root and component directories. |
| P2.2 · Skill discovery | NOT_STARTED | Record the [fresh-session checks](#m1-workflow-verification) for all four skills and the general design question. |
| P2.3 · Documentation validation | NOT_STARTED | Automate checks for broken links and stale references. Demonstrate detection of a missing file and a renamed heading, then verify the repository passes. |
| P2.4 · Tool discovery | NOT_STARTED | Implement `make help` and verify that its descriptions match the available development commands. |
| P2.5 · Command conventions | NOT_STARTED | Document consistent help, output and exit codes. Demonstrate a successful invocation and a clear failure for invalid input. |
| P2.6 · Local and CI verification | NOT_STARTED | Share verification commands between local development and [CI](../.github/workflows/ci.yml) where practical. Compare results and document environment-specific differences. |

## M1 workflow verification

**P2.2 · Architect agent only.** The four [repository skills](../README.md#repository-skills) passed the skill-creator structural validator during M0. In a fresh session, verify discovery and test automatic selection for planning an issue, running checks, reviewing a diff and auditing milestone closure. Check that a general design question triggers none of these workflows. Record actual selections and handoff quality before closing this M1 task.
