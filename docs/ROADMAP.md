# StockTic roadmap

The [engineering plan](PROJECT_PLAN.md) defines the gates in section 5. This roadmap is the single source of truth for milestone and task status, blockers and evidence links. Use `NOT_STARTED`, `IN_PROGRESS`, `BLOCKED` or `DONE`.

| Milestone | Status |
| --- | --- |
| M0 · Scope and technical validation | DONE |
| M1 · Reproducible foundation | IN_PROGRESS |
| M2 · Domain and synthetic streaming | NOT_STARTED |
| M3 · Persistence and configuration | NOT_STARTED |
| M4 · Live provider | BLOCKED |
| M5 · Dashboard and preview | NOT_STARTED |
| M6 · Device and physical display | NOT_STARTED |
| M7 · Reliability, security and deployment | NOT_STARTED |
| M8 · Portfolio release | NOT_STARTED |

## M0 tasks

| Task | Status | Evidence needed |
| --- | --- | --- |
| M0-T01 · Scope and stack | DONE | Owner confirmed scope and stack in [ADR-001](adr/001-scope-and-stack.md). Continuous operation preferred. Host selection deferred to the M6 test. |
| M0-T02 · Feed and rights | DONE | Owner approved provisional [REST-only polling](adr/002-market-data.md#rest-only-ingestion) after [300/300 usable quotes](research/finnhub-spike.md#regular-session-polling-results) and [streaming gaps](research/finnhub-spike.md#etf-delivery-results). Rights must be verified before M4. Remaining coverage checks moved to M4. |
| M0-T03 · Storage and SQL review | DONE | [Owner-approved schema](adr/003-storage.md#approved-schema) and [file-backed tests](testing.md#file-backed-sqlite-spike). Live close recovery moves to M4. |
| M0-T04 · Hardware | DONE | Owner closed [inventory and cost review](adr/004-hardware.md#one-panel-prototype-budget) and deferred the open cable check until before M6 assembly. |
| M0-T05 · System outline | DONE | Owner approved the [single-Pi target and private dashboard](adr/001-scope-and-stack.md#hosting-and-access), [authentication and threat model](architecture.md#authentication-and-threat-model), [REST and WebSocket flow](architecture.md#from-provider-to-display) and [outage behavior](architecture.md#failure-recovery). Verify [unattended operation](architecture.md#unattended-operation) in M6–M7. |
| M0-T06 · Gate review | DONE | Owner approved [M0 closure and deferrals](#m0-gate-review) and explained feed limitations and why scrolling must remain independent of polling. |

Record each deferred decision with its owner, resolution condition and affected milestone. Resolve safety and usage questions before starting dependent work. Synthetic development can proceed independently of live rights.

## M0 gate review

The owner approved the plan, tracker and deferrals below against the [M0 gate](PROJECT_PLAN.md#5-roadmap-and-release-gates). M1–M3 use synthetic data. M4 stays blocked until the owner verifies permitted use.

At revision `a9c55ce` on Windows, `go vet ./...` passed in both spike directories. Offline tests passed with `go test -count=1 ./...` in [Finnhub](../scripts/spikes/finnhub/) and `go test -count=1 -timeout=60s ./...` in [storage](../scripts/spikes/storage/). These checks cover neither live rights nor physical hardware.

| Gate | Evidence and result | Remaining action |
| --- | --- | --- |
| Scope and decisions | Pass for planning. [Scope](adr/001-scope-and-stack.md), [feed](adr/002-market-data.md), [storage](adr/003-storage.md) and [hardware](adr/004-hardware.md) are documented. | Owner selects the permanent host after M6 measurements. Pin dependencies during the relevant setup and hardware checks. |
| System outline | Pass. [Access, data flow and failure recovery](architecture.md) and [configuration schema](adr/003-storage.md#approved-schema) cover v1. | Verify behavior during implementation. |
| Feed and rights | Partial. [Regular-session polling](research/finnhub-spike.md#regular-session-polling-results) passed for one short window. [After-hours checks](research/finnhub-spike.md#extended-hours-rest-checks) did not establish fresh extended quotes. | Owner must verify [entitlements and permitted use](adr/002-market-data.md#finnhub-validation) before M4. Use synthetic data meanwhile. Verify sustained coverage and close recovery in M4. Keep EXT off for unverified sessions, including premarket and overnight. |
| Hardware | [Prototype budget and test plan](adr/004-hardware.md#one-panel-prototype-budget) recorded. Cable check pending. | Owner verifies ribbon and harness before M6 assembly. No hardware testing required for synthetic work. |
| Owner review | Pass. The owner reported reliable REST results during testing and uncertain extended-hours availability. The owner explained that separating quote processing from rendering lets scrolling continue when quotes stop arriving. | Verify uninterrupted scrolling during simulated outages and on the physical panel. |

## M0-T03 decision criteria

For SQL, start with Harvard's **CS50 SQL — Relating** on YouTube. The chapters on [keys](https://www.youtube.com/watch?v=_2t18Hy9Z0Y&t=815s) and [joins](https://www.youtube.com/watch?v=_2t18Hy9Z0Y&t=3347s) connect to the watchlist example, where a left join keeps symbols visible even when optional labels are missing. Follow the [learning workflow](learning.md) for new topics.

The [engine comparison](research/storage-comparison.md) informed the owner's selection of SQLite with `modernc.org/sqlite`. Use native development. Revisit Docker only if it serves a concrete project requirement.

- **T03.3** · Reviewed the [schema](../scripts/spikes/storage/schema.sql). [CS50 SQL — Designing](https://www.youtube.com/watch?v=QzRW6bfv3Fo&t=2727s) covers the constraints behind the watchlist limit and settings row.
- **T03.4** · [File-backed tests](testing.md#file-backed-sqlite-spike) passed on Windows, including failed edits, concurrent reads and saves, migration, restart, zero-speed rejection, off/on settings and backup recovery. Linux ARM64 cross-compiled. Pi execution remains unverified.
- **T03.5** · [CI run #10](https://github.com/ScooballyD/StockTic/actions/runs/51421939048) passed all checks including file-backed recovery. On 2026-12-29 the owner approved [refetching closes after restart](adr/003-storage.md#daily-references-after-restart) and showing an unavailable percentage without a verified baseline. Verify live recovery in M4.

## M1 foundation tasks

| Task | Status | Scope | Acceptance evidence |
| --- | --- | --- | --- |
| M1-T01 | IN_PROGRESS | Repository and toolchain baseline | Inventory recorded below. Validate and pin compatible versions, complete contributor templates and review branch protection. Coordinate [P2](#m1-repository-structure) separately. |
| M1-T02 | NOT_STARTED | Go bootstrap | Owner reviews startup and configuration. Verify structured logs, invalid configuration handling, database access, health and readiness. |
| M1-T03 | NOT_STARTED | Clock readiness | Exercise [startup clock checks](#clock-synchronization) with and without a time source. Preserve synthetic availability. |
| M1-T04 | NOT_STARTED | Browser and renderer skeletons | Build and launch both without credentials or physical hardware. |
| M1-T05 | NOT_STARTED | CI and clean-clone verification | Verify formatting, lint, tests, builds, secret scanning and documented local setup from a fresh clone. |

**M1-T01 inventory** · Windows at `a9c55ce` reported Go 1.26.1, Node 24.14.1, npm 11.11.0 and Python 3.14.3. Production versions still need validation.

- The [storage spike](../scripts/spikes/storage/go.mod) pins modernc.org/sqlite v1.64.0. Make and the SQLite CLI were absent from this shell's PATH. Neither is required for the existing spike tests.
- The production Go and Python manifests and PR template are empty. The web manifest sets only `private`. No GitHub issue template is tracked.
- GitHub reported `main` unprotected with no active branch rules at kickoff. Review required CI checks with the owner before changing repository settings.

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
| Before M4 · Usage rights | BLOCKED | Owner verifies [Finnhub entitlements and permitted use](adr/002-market-data.md#finnhub-validation) before live integration. |
| M4 · REST ingestion | NOT_STARTED | Verify [shared polling](architecture.md#from-provider-to-display), sustained freshness, premarket and overnight coverage, and reference recovery across restart. Test watchlist edits and confirm extra displays do not multiply requests. |
| M7 · Polling recovery | NOT_STARTED | Test timeouts, rate limits and stale indicators. Measure provider recovery and per-symbol freshness separately against the [engineering targets](PROJECT_PLAN.md). |

### Hardware

Before M6 assembly, the owner verifies the [ribbon and power harness](adr/004-hardware.md#adapter-and-power-checklist). This check remains open.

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
