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
| M0-T01 · Scope and stack | IN_PROGRESS | Owner review of [ADR-001](adr/001-scope-and-stack.md) and recorded decision |
| M0-T02 · Feed and rights | NOT_STARTED | ADR-002, account and REST/stream checks, private display and retention terms. Unclear rights block live integration. |
| M0-T03 · Storage | NOT_STARTED | ADR-003 covering durable state, sampling, source separation and retention subject to rights |
| M0-T04 · Hardware | NOT_STARTED | ADR-004, compatible priced parts, power calculations and one-panel test plan. Purchases require approval. |
| M0-T05 · System outline | NOT_STARTED | Use cases, data model, protocol outline and threat model reviewed against the decisions |
| M0-T06 · Gate review | NOT_STARTED | Owner approval of plan and tracker, evidence links and owner explanation of coverage and backend responsibilities |

Record each deferred decision with its owner, resolution condition and affected milestone. Resolve safety and usage questions before starting dependent work. Synthetic development can proceed independently of live rights.
