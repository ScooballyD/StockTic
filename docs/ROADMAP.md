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
| M0-T03 · Storage and SQL review | IN_PROGRESS | [ADR-003](adr/003-storage.md) records the approved SQLite and Go driver choice. [T03.4 tests](testing.md#file-backed-sqlite-spike) passed locally. Schema sign-off and reference recovery remain open. |
| M0-T04 · Hardware | NOT_STARTED | ADR-004, compatible priced parts, power calculations and one-panel test plan. Purchases require approval. |
| M0-T05 · System outline | NOT_STARTED | Review use cases, data model, protocol and threat model. Compare a loopback-only Pi renderer with an authenticated LAN renderer. Document local access, browser origins and owner-only writes. |
| M0-T06 · Gate review | NOT_STARTED | Owner approval of plan and tracker, evidence links and owner explanation of coverage and backend responsibilities |

Record each deferred decision with its owner, resolution condition and affected milestone. Resolve safety and usage questions before starting dependent work. Synthetic development can proceed independently of live rights.

## M0-T03 decision criteria

For SQL, start with Harvard's **CS50 SQL — Relating** on YouTube. The chapters on [keys](https://www.youtube.com/watch?v=_2t18Hy9Z0Y&t=815s) and [joins](https://www.youtube.com/watch?v=_2t18Hy9Z0Y&t=3347s) connect to the watchlist example, where a left join keeps symbols visible even when optional labels are missing. Follow the [learning workflow](PROJECT_PLAN.md#learning-workflow) for new topics.

The [engine comparison](research/storage-comparison.md) informed the owner's selection of SQLite with `modernc.org/sqlite`. Use native development. Revisit Docker only if it serves a concrete project requirement.

- **T03.3** · Review the [draft schema](../scripts/spikes/storage/schema.sql). [CS50 SQL — Designing](https://www.youtube.com/watch?v=QzRW6bfv3Fo&t=2727s) covers the constraints behind the watchlist limit and settings row.
- **T03.4** · [File-backed tests](testing.md#file-backed-sqlite-spike) passed on Windows, including failed edits, concurrent reads and saves, migration, restart, zero-speed rejection, off/on settings and backup recovery. Linux ARM64 cross-compiled. Pi execution remains unverified.
- **T03.5** · Record results and schema approval. Resolve daily reference recovery from M0-T02.4 evidence or document the remaining dependency.

## Verification across milestones

Use the M2 Go harness to establish baseline measurements, the M5 health panel to expose operational state and the M7 fault tests to check both. Preserve the [plan's performance targets](PROJECT_PLAN.md) and separate physical soak test. Record evidence as each milestone is reached.

## M1 workflow verification

The four [repository skills](../README.md#repository-skills) passed the skill-creator structural validator during M0. In a fresh session, verify discovery and test automatic selection for planning an issue, running checks, reviewing a diff and auditing milestone closure. Check that a general design question triggers none of these workflows. Record actual selections and handoff quality before closing this M1 task.
