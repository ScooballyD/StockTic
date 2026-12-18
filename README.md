# StockTic

A read-only US market ticker with a browser dashboard and a Raspberry Pi display.

Start with the [engineering plan](docs/PROJECT_PLAN.md) and [milestone tracker](docs/ROADMAP.md).
See [scope and stack](docs/adr/001-scope-and-stack.md) and [market-data requirements](docs/adr/002-market-data.md) for the current decisions.

This is a planning scaffold. Component instructions, build files, manifests and CI are placeholders pending M1. There is no runnable application yet.

## Repository skills

- [`$plan-issue`](.agents/skills/plan-issue/SKILL.md) drafts a bounded milestone task.
- [`$validate-change`](.agents/skills/validate-change/SKILL.md) runs applicable checks and reports evidence.
- [`$review-change`](.agents/skills/review-change/SKILL.md) reviews a diff and reports defects without editing files.
- [`$complete-milestone`](.agents/skills/complete-milestone/SKILL.md) checks release gates and proposes a roadmap update for owner approval.
