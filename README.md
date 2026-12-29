# StockTic

A read-only US market ticker with a browser dashboard and a Raspberry Pi display. The [planned architecture](docs/architecture.md) uses one Go backend to poll Finnhub over REST once per minute per symbol and push updates to both clients over WebSockets.

Start with the [engineering plan](docs/PROJECT_PLAN.md) and [milestone tracker](docs/ROADMAP.md).
See [scope and stack](docs/adr/001-scope-and-stack.md), [market-data requirements](docs/adr/002-market-data.md) and [local storage](docs/adr/003-storage.md) for the current decisions.

The application is still in development. [CI](.github/workflows/ci.yml) runs offline Finnhub and SQLite checks for the [technical spikes](scripts/spikes/). The [testing guide](docs/testing.md) explains how to run the file-backed SQLite tests locally. The first runnable application skeleton is planned for M1.

## Repository skills

- [`$plan-issue`](.agents/skills/plan-issue/SKILL.md) drafts a bounded milestone task.
- [`$validate-change`](.agents/skills/validate-change/SKILL.md) runs applicable checks and reports evidence.
- [`$review-change`](.agents/skills/review-change/SKILL.md) reviews a diff and reports defects without editing files.
- [`$complete-milestone`](.agents/skills/complete-milestone/SKILL.md) checks release gates and proposes a roadmap update for owner approval.
