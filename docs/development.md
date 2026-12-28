# StockTic development workflow

## Standard task lifecycle

1. **Select** the next unblocked task from the active milestone in the [roadmap](ROADMAP.md). Identify the outcome, dependencies and applicable [gate](PROJECT_PLAN.md#5-roadmap-and-release-gates).
2. **Specify** the work with the [issue template](templates/issue.md). Draft locally or publish a GitHub issue when authorized. For an architecture change, the owner writes or approves a proposed [decision record](templates/adr.md) before implementation.
3. **Reason** through the decision, invariants and failure cases with the owner. Follow the [learning workflow](learning.md) for new topics. Check pinned versions and current official documentation for external libraries.
4. **Implement** a small vertical slice on a dedicated branch or worktree. Use applicable [skills](../README.md#repository-skills) and follow the [repository rules](../AGENTS.md). Keep commits small and reviewable.
5. **Verify** the requirements with relevant unit, integration and contract tests, static checks and failure cases. Inspect actual outputs and explain skipped checks. See the [testing guide](testing.md) and [CI workflow](../.github/workflows/ci.yml).
6. **Review** the diff, key paths, security and failure handling with the owner. Include the [function notes](learning.md). The owner controls commits, pushes and merges. Agents cannot approve or merge changes independently.
7. **Record** the approved change and update affected documentation. Link the PR, commit, test results and applicable benchmark or hardware evidence in the roadmap. After all gates pass and the owner approves the roadmap update, mark the milestone done and select the next unblocked milestone.

## Ownership

Use **human-governed agentic development**. The owner remains accountable for requirements, architecture, correctness, security, releases, and maintainability. A primary coding agent can execute complete bounded issues, including code, tests and documentation. Assess understanding through decisions and verification. Manual typing is optional.

| Responsibility | Owner | AI |
|---|---|---|
| Requirements, architecture, contracts, threat model | Lead and approve | Propose, research, challenge |
| Planning and task decomposition | Approve scope and criteria | Draft plans and issues |
| Core algorithms, market semantics, concurrency | Design, review and work on selected core paths | Implement approved changes, review and connect new functions to the topic |
| Routine features and boilerplate | Review and approve | Implement bounded issues |
| Schema, migrations and transactions | Design and approve invariants | Draft and implement approved changes |
| Testing strategy and benchmarks | Set expectations, interpret results | Expand cases, implement tests and harnesses |
| Debugging | Investigate and explain root causes | Co-investigate, suggest hypotheses |
| Security, deployment and release | Final approval and accountability | Scan, automate and document |
| Documentation | Validate | Draft and maintain |

## Repository instructions and skills

Use one primary agent by default. Use skills for recurring procedures. Keep repository rules, reusable procedures, deterministic verification and temporary independent reasoning distinct.

| Mechanism | Responsibility |
|---|---|
| Root `AGENTS.md` | Concise repository map, universal rules, essential commands, approval boundaries and links to authoritative docs |
| Nested `AGENTS.md` | Component-specific invariants, allowed boundaries, test commands and conventions that differ from root |
| Skills (`SKILL.md` plus optional resources/scripts) | On-demand reusable multi-step procedures with a short, precise trigger description and measurable outputs |
| Scripts and CI | Deterministic checks with verifiable command output |
| Subagents | Exceptional independent review, isolated investigation or parallel tasks with disjoint ownership |
| `docs/` | Architecture, contracts, ADRs, roadmap, testing and operational references to consult as needed |

Keep root instructions concise. Add local instructions only for rules specific to that directory. Check applicable nested instructions before editing. During [M1](ROADMAP.md#m1-workflow-verification), verify that the installed client discovers nested instructions and [repository skills](../README.md#repository-skills) from the relevant working directories. For Claude Code, use native discovery or link to the canonical rules.

Add contract-change, provider-integration or hardware-validation skills only after repeated need is established. Prefer improving an existing skill, test or script to adding a new one. Skill descriptions should be precise and short. Keep bulky reference material out of the core instructions. Test both activation and non-activation with representative tasks. Avoid procedures that merely restate local conventions.

## Delegation and independent review

Do not spawn subagents for routine implementation, short sequential steps, simple tests, documentation edits or tasks sharing mutable files. Use a separate read-only review agent or fresh session for consequential changes (concurrency, security, schema, protocols), or independent investigations where context isolation has value. Parallel implementation is optional only after interfaces are settled, file ownership is disjoint, and integration cost is justified. Use separate worktrees, explicit deliverables, and one primary integrator. No default recursive delegation, standing hierarchy, or agent-count quota. Require owner approval for parallel write delegation. All agents obey the same scope and approval rules. Independently verify claims in agent summaries. The owner remains final reviewer.

## Where records belong

Use the [plan](PROJECT_PLAN.md) for requirements and gates, the [roadmap](ROADMAP.md) for status and evidence links, [ADRs](adr/) for decisions and [research](research/) for experiments. Keep setup in the [README](../README.md). Follow the [learning workflow](learning.md#evidence-of-understanding) for private notes.

As implementation progresses, document the current design in `docs/architecture.md`, interfaces in `docs/contracts/`, operations in `docs/runbook.md` and measurements in `docs/benchmarks/`.
