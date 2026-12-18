---
name: validate-change
description: Run relevant checks on a StockTic change before handoff or review and report reproducible evidence. Use for verification, not a read-only critique or milestone sign-off.
---

# Verify a change

1. Identify the target diff and acceptance criteria from the request or roadmap. Inspect staged, unstaged and relevant untracked files. Separate unrelated work. Read applicable AGENTS.md files and check docs/testing.md, scripts, manifests and CI for actual commands. Empty placeholders provide no checks.
2. Map each changed behavior to a success case and a failure case. Select the smallest sufficient checks, expanding across affected contracts. For example, exercise out-of-order input and reconnects for a stream change, race checks for concurrency, or a fake framebuffer for rendering. For docs, resolve links and check consistency with decisions.
3. Run available checks with deterministic synthetic inputs and isolated state. Avoid private feeds and physical devices unless specifically in scope. Check the diff for whitespace issues and inspect new files separately. Investigate failures without weakening assertions.
4. Report each criterion, exact command and working directory, observed outcome and remaining gaps. Separate failed, blocked and skipped checks. Redact secrets and private data. Distinguish simulated results from device or provider evidence.

Give a readiness assessment limited to the verified scope. Leave milestone approval to the owner.
