# AGENTS.md — Market Ticker Platform

## Purpose

Build a reliable, read-only financial market-data platform with a web dashboard and Raspberry Pi LED ticker. Prioritize maintainability, correctness, reproducibility, and the owner's technical understanding over feature count or development speed.

The human developer is the technical owner and final decision-maker. Agents may implement bounded tasks autonomously within approved scope.

## Repository map and context

- `docs/PROJECT_PLAN.md` — project scope, technology stack, architecture, and release gates.
- `docs/ROADMAP.md` — active milestone, tasks, blockers, and completion evidence.
- `docs/architecture.md`, `docs/adr/`, `docs/contracts/` — design decisions and shared interfaces.
- `docs/testing.md`, `docs/runbook.md` — validation and operations.
- `backend/` — Go service, market-data ingestion, PostgreSQL persistence, and APIs.
- `web/` — React and TypeScript dashboard and ticker simulator.
- `device/` — Python display client and hardware integration.
- `.agents/skills/` — reusable development workflows.

Read the relevant documents and applicable nested AGENTS.md files before editing. Nested instructions supplement these repository-wide rules. During bootstrap, distinguish planned files and commands from those that actually exist; report gaps instead of inventing them.

## Development workflow

1. Identify the requested outcome, active milestone, dependencies, and acceptance criteria. Do not advance unrelated milestones.
2. Inspect existing code, contracts, tests, and conventions. For complex tasks, propose a bounded plan before implementation; ask the owner about material ambiguities or decisions.
3. Implement the smallest coherent change. Preserve existing work, prefer established patterns, and avoid unrelated refactoring.
4. Validate the change with relevant automated checks and failure cases.
5. Review the diff, update affected documentation, and report results, limitations, and remaining work.

Use the existing skills when relevant: `plan-issue`, `validate-change`, `review-change`, and `complete-milestone`. Do not assume a skill exists until it is available. Use one primary agent by default; reserve subagents or fresh sessions for independent review, isolated investigation, or genuinely independent work. Obtain approval before parallel write delegation and isolate overlapping changes.

## Engineering rules

- Preserve the modular monolith and provider abstraction. Add complexity only to address a demonstrated requirement.
- The backend owns authoritative market-data processing; browser and device clients consume documented contracts rather than accessing market providers or the database directly.
- Keep synthetic mode deterministic, clearly labeled, and usable without credentials or hardware. Preserve source, freshness, and session status; never present stale or simulated data as live.
- Keep secrets server-side and out of source control, logs, fixtures, and agent prompts. Do not commit restricted market data or enable unauthorized redistribution.
- Follow pinned dependencies, existing conventions, and documented interfaces. Consult official documentation for unfamiliar or version-sensitive behavior.

## Validation and completion

Use the repository's documented commands (normally `make test`, `make lint`, `make build`, and relevant integration checks once implemented). Inspect the actual scripts and CI configuration before running unfamiliar commands.

Add or update tests for changed behavior, including meaningful failure paths. Never weaken tests merely to obtain a passing result. Report exact checks run, outcomes, and skipped or blocked checks honestly. Do not claim live-feed or physical-hardware validation from simulation alone.

A milestone is complete only when its functional, verification, documentation, and owner-learning gates pass, evidence is recorded, and the owner approves the roadmap update.

## Human ownership and approval

Explain significant tradeoffs, unfamiliar mechanisms, and failure modes. For core learning objectives, involve the owner in design, selected implementation, debugging, or independent verification. Do not substitute generated explanations for demonstrated understanding.

Obtain explicit owner approval before changing architecture or public contracts, adding dependencies, performing destructive database changes, modifying governing instructions or skills, expanding scope, purchasing hardware, deploying publicly, or merging/releasing code.

For consequential changes, seek an independent review where practical. The owner retains final approval. Preserve existing user changes; never discard work or bypass safeguards to finish a task.

## Handoff

Report the outcome, changed files, validation evidence, material decisions, and blockers. Identify the next unblocked task when appropriate. Keep AGENTS.md concise; move component rules to nested files, reusable procedures to skills, and detailed knowledge to the authoritative documentation.
