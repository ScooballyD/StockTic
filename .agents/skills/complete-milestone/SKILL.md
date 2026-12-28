---
name: complete-milestone
description: Audit StockTic milestone readiness and propose a roadmap update when closure is requested or all tasks appear complete. Exclude individual task completion and routine progress summaries.
---

# Audit milestone closure

1. Match the target in docs/ROADMAP.md to its gate in docs/PROJECT_PLAN.md section 5 and applicable section 6 targets. Reconcile every task with the actual deliverables, linked decisions, tests, documentation and owner evidence in docs/learning-log.md or the owner's demonstration.
2. Build a table with one row per gate, evidence location, result and missing action. Check that evidence applies to the current revision and environment. Distinguish missing evidence from failed checks. A simulator cannot prove a physical soak, and a fake feed cannot prove authorized live access.
3. Check the milestone-specific owner exercise, tradeoff and independent verification against the [learning workflow](../../../docs/learning.md#evidence-of-understanding), including the independent exercise before M8. If unproven, suggest a focused demonstration. Never fabricate an owner explanation or infer understanding from code alone.
4. For unmet gates, identify blockers and the next unblocked task. Respect explicitly permitted deferrals, including synthetic work while live rights remain unresolved. Do not close a milestone with unmet gates.
5. If all gates pass, present the proposed docs/ROADMAP.md change with evidence links and the next milestone. Apply it only with explicit owner approval for that update. Closure grants no authority to merge, tag or release.
