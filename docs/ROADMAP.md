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
| M0-T02 · Feed and rights | IN_PROGRESS | [ADR-002](adr/002-market-data.md) records owner requirements. Provider choice, account checks, display and retention rights remain open. |
| M0-T03 · Storage | NOT_STARTED | ADR-003 covering durable state, sampling, source separation and retention subject to rights |
| M0-T04 · Hardware | NOT_STARTED | ADR-004, compatible priced parts, power calculations and one-panel test plan. Purchases require approval. |
| M0-T05 · System outline | NOT_STARTED | Use cases, data model, protocol outline and threat model reviewed against the decisions |
| M0-T06 · Gate review | NOT_STARTED | Owner approval of plan and tracker, evidence links and owner explanation of coverage and backend responsibilities |

Record each deferred decision with its owner, resolution condition and affected milestone. Resolve safety and usage questions before starting dependent work. Synthetic development can proceed independently of live rights.

## M1 workflow verification

The four [repository skills](../README.md#repository-skills) passed the skill-creator structural validator during M0. In a fresh session, verify discovery and test automatic selection for planning an issue, running checks, reviewing a diff and auditing milestone closure. Check that a general design question triggers none of these workflows. Record actual selections and handoff quality before closing this M1 task.
