---
name: review-change
description: Review a StockTic diff or pull request for concrete defects, regressions and missing tests. Use for read-only review, not implementation or running a validation suite.
---

# Review a change

1. Establish the requested base and head or inspect the working tree, including staged and untracked changes in scope. Read the issue, applicable AGENTS.md files, affected ADRs, contracts and tests. State any missing context.
2. Trace changed paths from input to observable outcome. Compare with the base to distinguish introduced defects from existing limitations. Follow relevant failure paths such as stale data presented as live, revision resets, slow consumers, failed writes or secrets reaching clients.
3. For each suspected defect, identify a realistic trigger and consequence. Check surrounding guards and tests before reporting it. Prioritize correctness, data rights and recovery over style. Distinguish unverified risks from demonstrated defects.
4. Lead with findings ordered by severity. Cite the relevant file and line, describe the trigger and impact, and suggest a focused fix or regression test. If no actionable defects are found, say so and identify remaining coverage gaps.

Keep the review read-only unless edits are separately requested. Return findings locally unless authorized to post them.
