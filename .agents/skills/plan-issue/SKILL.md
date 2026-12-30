---
name: plan-issue
description: Turn a nontrivial StockTic milestone task into a bounded issue with acceptance tests and an owner learning objective. Use for issue planning, not general design questions.
---

# Plan one StockTic issue

1. Read AGENTS.md, docs/ROADMAP.md and the relevant gate in docs/PROJECT_PLAN.md section 5. Check applicable component instructions and ADRs. If no task was named, pick the next unblocked task in the active milestone.
2. Identify the smallest outcome that can be verified independently. Separate approved decisions from assumptions. Flag unresolved dependencies, risk and any owner approval needed before implementation. Split work that crosses unrelated gates.
3. Use the [issue template](../../../docs/templates/issue.md). Preserve existing IDs. Include allowed files, exclusions, observable success and a meaningful failure case. For research, specify what evidence would disqualify a candidate. Check that verification commands exist or label them as proposed.
4. Choose one concrete owner exercise tied to the milestone and the [learning workflow](../../../docs/learning.md). Identify delegated work and whether independent review is warranted.

Return a draft with open decisions and evidence still needed. Planning alone does not authorize implementation, publishing an issue or changing roadmap status.
