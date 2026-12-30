# Market Ticker Platform — Engineering Plan

**Version:** 1.0 — revised engineering baseline  
**Date:** 2026-12-17  
**Status:** Revised baseline; technical spikes and workflow details pending  
**Owner:** ScooballyD  
**Canonical location:** `docs/PROJECT_PLAN.md`  

## 1. Project charter

Build a read-only financial market-data platform that polls for equity and ETF quotes, distributes updates to web and embedded clients, and renders a scrolling ticker on a long RGB LED display. It does not place trades, connect to brokerage balances or give investment advice.

The project serves two purposes: a useful personal market display and demonstrable professional software-engineering experience. Prioritize engineering depth, reliability, traceability, and the ability to explain decisions over the number of frameworks used. AI is a development tool, not an application requirement or a substitute for the owner's technical judgment.

### Success at release

- A reproducible local installation works with synthetic market data.
- A private installation ingests a licensed market feed, displays a configurable watchlist, and handles outages without misrepresenting old data as current.
- A physical ticker and browser-based simulator consume the same documented server protocol.
- The watchlist and settings survive restarts. Recover daily reference closes or show change as unavailable.
- Automated tests, CI, architecture decisions, failure-recovery demonstrations, and measured performance support a credible public portfolio.

### Initial scope and assumptions

| Decision | Proposed baseline | Status |
|---|---|---|
| Asset coverage | US-listed equities and ETFs; up to 20 active symbols initially | Proposed |
| Data source | Finnhub Free via REST-only polling and deterministic synthetic mode | Polling approved, live coverage and rights pending |
| Display | Indoor, horizontal, full-color HUB75 LED matrix; 32 pixels high; scalable width | Target: 24–36 in, $150–$300 total hardware; verify BOM in M0 |
| Users | One owner; one watchlist to start; one or more read-only display clients | Proposed |
| Hosting | Standalone Pi 4 target, private owner-only LAN dashboard, isolated credential-free synthetic demo. Remote access deferred. | [Approved target](adr/001-scope-and-stack.md#hosting-and-access), validate in M6 |
| Primary engineering language | Go; TypeScript for web; Python for native panel renderer | Proposed |
| Runtime AI | None | Proposed |
| Source repository | Public source code; no keys, private data, or unlicensed market datasets | Proposed |

**Out of scope for v1:** brokerage integration, order execution, trading signals, news aggregation, options, cryptocurrencies, mobile apps, multi-tenant SaaS, historical charts and price archives, Kubernetes, and paid consolidated exchange feeds unless specifically approved. Do not introduce these before the core release is complete.

## 2. Technology stack and integrations

### Core stack

| Layer | Preferred technology | Reason / integration boundary |
|---|---|---|
| Backend | Go, current supported stable release | Strong typing, concurrency, cancellation, networking, single binary; diversify portfolio beyond Python and Java |
| HTTP API | Go `net/http`, middleware; add a small router only if justified | Minimal dependencies, standard-library fundamentals |
| Client streaming | `github.com/coder/websocket` (validate and pin at setup) | Go gateway to browser and display clients, with reconnect and bounded buffering |
| Market adapter | Finnhub REST only behind the provider interface | Staggered quotes and compatible daily references |
| Storage | SQLite with `modernc.org/sqlite` ([ADR-003](adr/003-storage.md)) | Local watchlist and display settings only. Refetch daily references on restart. |
| Web dashboard | React + TypeScript + Vite, built-in state, browser `fetch` and WebSocket | Watchlist, settings, diagnostics and ticker preview |
| Display application | Python 3, Pillow, compatible HUB75 library (prefer `rpi-rgb-led-matrix` Python bindings after hardware spike) | Native matrix rendering separated from business logic; reusable rendering interface |
| Hardware | Raspberry Pi 4 preferred, Pi 5 only if justified by compatibility spike; compatible level-shifting matrix adapter, HUB75 panels | Pi model selected only after compatibility and cost checks |
| Development environment | Windows + WSL2 (Linux), Git, editor/Codex | Native development by default. Docker is optional only for an actual project need. |
| API contracts | OpenAPI 3.x for REST; JSON Schema plus examples for WebSocket protocol | Clear integration boundaries and agent-readable contracts |
| Backend testing | Go `testing`, `httptest`, race detector, integration tests with the selected SQL engine | Unit, protocol, database and concurrency validation |
| Frontend testing | Vitest, React Testing Library; Playwright smoke test | User behavior and end-to-end checks |
| Device testing | pytest, fake framebuffer, deterministic clock | Test rendering without physical GPIO |
| CI/CD | GitHub Actions and versioned release artifacts | Validate every PR and reproduce releases without requiring a container image |
| Runtime operations | Go `slog`, health endpoints and built-in counters | Diagnose connection failures, rejected updates and delivery delays |

Pin stable, tested versions in dependency manifests, lockfiles and CI configuration. Pin image versions and digests where containers are used. Prefer standard-library facilities when they meet the requirements.

### Tooling and future considerations

Use the Go integration harness for load and failure tests. Evaluate golangci-lint, govulncheck, Gitleaks, ESLint/Prettier and Ruff alongside the component test tools. Pin approved tools and avoid redundant wrappers.

Defer TanStack Query until repeated caching or synchronization problems justify it. Revisit Prometheus and Grafana if the built-in diagnostics cannot answer operational questions. Consider k6 only if the Go harness cannot reproduce a required workload.

Keep v1 local and single-provider. Revisit remote hosting, alerts, extra providers or fleet infrastructure only for a demonstrated use case after v1.

### Market-data provider decision

The owner approved [REST-only polling](adr/002-market-data.md#rest-only-ingestion) for v1. During active trading, schedule one quote per symbol per minute, evenly spaced across the watchlist (one request every three seconds at 20 symbols). Use one schedule for all clients. Verify account coverage, delay, private display rights and use of daily references before integration. See the [provider comparison](research/market-data-providers.md).

- Set a configurable active-symbol cap of 20, including any reference symbols. Enforce the provider limit centrally; clients do not open individual provider connections.
- Display the latest eligible quote, source, age and verified coverage. Never imply consolidated coverage without evidence.
- Retrieve previous regular-session close using an authorized, consistent provider/feed basis; compute change only when the baseline and current observation are compatible. Document adjustment and corporate-action handling; if an adjusted baseline is not reliable, display change as unavailable. Do not invent missing values.
- Default to synthetic mode when running the public demo or automated tests. Synthetic data must be unmistakably labeled and deterministically generated. Do not commit captured live payloads, even as fixtures, without explicit permission.
- No live feed is required to develop, test, install, or review the repository. Provider credentials stay server-side. Disable unnecessary trading access where possible; do not implement order endpoints.

## 3. System architecture

### Component model

```mermaid
flowchart TD
    A[Finnhub REST quotes] --> B[Go polling adapter]
    S[Synthetic market provider] --> C
    B --> C[Normalize / validate / track feed state]
    C --> D[Latest-price state and bounded fan-out]
    C <--> F[(SQLite watchlist and display settings)]
    F --> G[Go HTTP API and client WebSocket gateway]
    D --> G
    G --> H[React dashboard and simulator]
    G --> I[Python display client]
    I --> J[HUB75 renderer]
    I --> K[Fake framebuffer / PNG renderer]
    G --> L[Health and metrics]
```

Start with a **modular monolith**. One Go service owns market processing and database access. The browser and Python renderer use the same protocol whether the service runs on the Pi or a separate host. Validate single-Pi operation before selecting a permanent host. See the [polling and delivery design](architecture.md).

### Data ownership and processing

- The market adapter owns authentication, polling schedules, request deadlines, shared rate limits, retry backoff, REST baseline retrieval and provider translation. Client connections never trigger extra upstream requests.
- Domain layer owns normalized market observations, decimal arithmetic, ordering, change calculation, feed status, and market-session interpretation. Use exact decimal arithmetic or explicitly scaled integers; publish prices as decimal strings in JSON. Preserve UTC source timestamps separately from receipt time; use America/New_York only for US trading calendar rules.
- Latest-price state owns one latest eligible observation per symbol; ignore duplicate or older updates for state replacement and count them. Do not claim exactly-once delivery. A bounded, latest-value-per-symbol fan-out coalesces updates for slow clients, avoiding unlimited queues. Clients receive an authoritative snapshot on connection/reconnection and apply revisioned updates thereafter.
- Persist the watchlist and settings. Keep latest observations in memory. Recover only the reference closes needed under [ADR-002](adr/002-market-data.md). Do not write per-poll samples or build a price archive.
- Client apps own presentation only. They do not possess upstream API credentials or independently calculate authoritative changes. The hardware scroll loop runs independently of feed updates; renderer updates must not block network IO.
- Track polling health, market session, source and per-symbol freshness separately. A successful response with an unchanged timestamp cannot refresh the observation age. Show age for old observations during trading and flag retained values as stale on detected outages. Use an exchange calendar for holidays and early closes.

### Initial public contracts

| REST endpoint | Behavior |
|---|---|
| `GET /api/v1/market/snapshot` | Latest observations, provider/coverage, server time, feed status and revision |
| `GET /api/v1/watchlist` | Current active watchlist |
| `PUT /api/v1/watchlist` | Validate symbols and cap, commit configuration and update the polling schedule |
| `GET /api/v1/settings` | Display configuration |
| `PUT /api/v1/settings` | Validate and persist display preferences |
| `GET /healthz`, `GET /readyz`, `GET /metrics` | Process liveness, dependency readiness, and internal operational metrics |
| `GET /api/v1/stream` (WebSocket upgrade) | Initial snapshot, followed by revisioned quote/status/config updates |

A watchlist write commits to storage before acknowledgment. Expose pending or failed quote retrieval separately from a successful save. Ignore late responses for removed symbols. Reconnecting clients receive a complete snapshot with the latest revision. Define revision scope per stream epoch or persistent sequence so a server restart cannot cause clients to discard valid updates.

Example normalized observation (synthetic values):

```json
{
  "schema_version": 1,
  "symbol": "DEMO",
  "last_price": "123.45",
  "previous_close": "120.00",
  "change_pct": "2.875",
  "currency": "USD",
  "source": "synthetic",
  "coverage": "simulated",
  "market_session": "regular",
  "observed_at": "2026-12-16T15:30:00Z",
  "received_at": "2026-12-16T15:30:00.100Z"
}
```

Use a message envelope with `type`, `schema_version`, `stream_epoch`, `revision`, and `payload`. Specify snapshot/update/status/settings message schemas, unknown-field handling, malformed-message behavior, and reconnect rules before implementing the clients. Add compatibility fixtures with synthetic values. Prices and change percentages are rounded only for display.

### Security and deployment

- Bind development services to loopback by default. Explicitly enable private LAN access for the live dashboard. Require the installation's single local owner account for live dashboard reads, streams and changes. Use locally trusted HTTPS and WSS for deployed dashboard and LAN device traffic. Follow the [authentication and threat model](architecture.md#authentication-and-threat-model). Keep the database, metrics and administrative interfaces private.
- Prefer loopback for the local renderer. Use authenticated LAN access for a separate host. In both cases use separate read-only device credentials and keep rendering independent of browser sessions. Protect cookie-based mutations against CSRF, keep tokens out of URLs, redact sensitive headers and document credential rotation. See [access boundaries](architecture.md#access-boundaries).
- Validate all user input, limit request sizes, enforce WebSocket origin and connection limits, and keep provider secrets in environment or protected runtime secret storage. `.env.example` contains placeholders only; `.gitignore` excludes local secrets. Do not send keys or private payloads to coding agents.
- Document one native development path based on ADR-003. Use `systemd` for Pi autostart and recovery, isolate GPIO permissions and keep the backend unprivileged. Document log inspection and database backup/restore. Any public demo uses synthetic data only.

## 4. Hardware and visual behavior

Prototype a single indoor 64x32 RGB HUB75 panel (P3 or P4 candidate) before purchasing the complete chain. Multiple matching panels form a longer display. For illustration, three 64x32 P4 panels provide 192x32 pixels and 768 mm (30.2 in) of lit width; four P3 panels provide 256x32 pixels and the same approximate lit width. Final enclosure size differs; verify actual dimensions and price before ordering. P3 is smaller at the same pixel count. Actual panel scan type, connector, voltage/current, adapter, Pi model and driver compatibility must be verified together. Raspberry Pi 5 support varies by driver version and backend; perform a one-panel proof before committing.

Use a correctly rated, certified enclosed low-voltage supply or external adapter, suitable wiring/connectors, strain relief, ventilation and an enclosure. Calculate worst-case current from the exact panel datasheet, leave appropriate headroom, and follow manufacturer power-distribution guidance. Avoid mains wiring unless qualified. Do not feed the LED chain through Pi GPIO or assume one panel's power connection can safely carry the whole chain.

While enabled, scroll the symbol, price and percentage change continuously at a positive speed, independent of market updates. Use green/red and explicit +/− signs, with neutral styling when unchanged. Periodically show source and market/connection status and mark stale values. A separate on/off control blanks the ticker while preserving brightness and speed. Support headless simulated frames and screenshot output for tests. Verify the actual matrix driver separately.

**Purchasing gate:** settle display length, mounting location, power/noise constraints, and hardware budget; confirm availability and compatibility. Buy one panel and adapter first; approve remaining purchases after spike passes.

## 5. Roadmap and release gates

Each milestone defines an ordered set of issue-sized tasks. Track milestone and task status only in the [roadmap](ROADMAP.md). Completion requires passing all acceptance gates and recording the evidence. Every gate requires functional completion, automated validation where applicable, and demonstrated owner understanding. Work advances to the next incomplete milestone, subject to explicitly documented dependencies. M0 hardware research can overlap M1–M4, but full hardware purchasing waits for its spike.

| ID | Milestone | Objective marker / dependency |
|---|---|---|
| M0 | Scope and technical validation | Approved scope, contracts outline, provider and hardware spike plan |
| M1 | Repository and reproducible foundation | Clone-to-running synthetic-ready skeleton, green CI |
| M2 | Domain and synthetic streaming | Deterministic feed reaches API and two clients; fault tests pass |
| M3 | Persistence and configuration | Watchlist and settings survive restart; migration and DB tests pass |
| M4 | Live provider integration | Private authorized Finnhub data flows; simulated provider failures handled |
| M5 | Web control panel and ticker preview | Owner controls watchlist and settings; preview recovers after reconnect |
| M6 | Device client and physical display | Same protocol renders on simulator and Pi; hardware soak and restart pass |
| M7 | Reliability, security and deployment | Load/fault/security checklist and measurable targets pass |
| M8 | Portfolio release | Reproducible public synthetic demo, documentation, tagged release, interview rehearsal |

### M0 — Approve scope and remove uncertainty

- Resolve open decisions (section 9); record architecture decisions ADR-001 through ADR-004 for scope/stack, feed, storage and hardware.
- Establish initial use cases, data model outline, protocol outline and threat model.
- Validate market API account, REST quote freshness, entitlement and permitted usage. Keep aggregate evidence only. If rights are unclear, block M4 and continue in synthetic mode.
- Research panel/Pi/adapter compatibility and create provisional bill of materials with power calculations. Schedule one-panel spike, no full-chain purchase.
- Create initial milestone tracker and approve the plan.

**Gate:** decisions approved or recorded with owner, resolution condition and affected milestone; no unresolved safety/data-rights issues for the tasks being started. Owner explains feed coverage and why the backend is separate from the device.

### M1 — Build the foundation

- Create monorepo, concise root and necessary component AGENTS.md files, initial skills, contribution rules, PR/issue templates and ADR directory; establish branch protection where available.
- Pin Go, Node, Python and SQLite tooling. Define one set of native task commands.
- Implement Go service bootstrap, config parsing, structured logging, health/readiness endpoints; React and Python skeletons.
- Configure automatic network time synchronization (NTP) on the backend host, including a standalone Pi. At startup check both synchronization status and estimated clock error. Document the accuracy requirement. Keep live readiness false while time is unverified or outside that limit, retry automatically and keep health checks and synthetic mode available. Test cold boot with and without a time source.
- Create CI running formatting, linting, unit tests, builds, and secret scanning; no live API credentials.
- Document local setup and execute it from a clean clone.

**Gate:** a fresh clone with documented prerequisites launches the service with working database access, health responds, CI is green, and all commands work without paid services. Owner writes or reviews bootstrap and config loading and can trace process startup.

### M2 — Implement the market-domain pipeline

- Define normalized observations, exact price representation, source status, freshness, stream revision and change calculation; write tests first.
- Implement provider interface and deterministic synthetic provider; include quiet sessions, duplicates, out-of-order updates and failures.
- Implement in-memory latest state, bounded fan-out, REST snapshot and versioned WebSocket gateway; publish schemas and example messages.
- Build a reusable Go integration harness with deterministic input. Exercise two clients, reconnect, cancellation and a slow consumer. Record baseline throughput and delivery latency for M7.

**Gate:** same seed yields repeatable data; snapshot/update ordering works; two clients receive updates; old messages do not replace newer observations; cancellation and race tests pass. Owner personally implements core ordering/change logic and one concurrency path, then explains synchronization and backpressure.

### M3 — Add durable state

- Implement migrations and constraints for the [approved two-table schema](adr/003-storage.md#approved-schema). Keep closing prices in memory and refetch them after restart. Price persistence requires separate owner approval and confirmed rights.
- Implement repositories, validated configuration endpoints, transactional watchlist update and desired-state reconciliation boundary.
- Recover daily references at startup and session rollover. Discard obsolete references and isolate synthetic and live data.
- Test migrations, restart, invalid writes, database failure, missing or incompatible closes and symbol removal.

**Gate:** configuration survives restart and restore. Duplicate writes are handled correctly and synthetic references never affect live prices. Reference recovery preserves the correct change or shows it as unavailable. No archive accumulates. Database integration tests pass. Owner designs the schema and a transaction, inspects a query plan and explains index choices.

### M4 — Integrate a real market feed

- Confirm M0 rights/account gate; implement Finnhub adapter behind provider interface. Choose SDK or direct protocol via ADR after inspecting actual protocol.
- Authenticate and implement the shared one-minute REST schedule in [ADR-002](adr/002-market-data.md#rest-only-ingestion). Normalize eligible quotes and fetch compatible daily references. Apply timeouts, bounded backoff with jitter and a shared request budget.
- Implement calendar and session handling, explicit source labels, per-symbol age and stale/offline recovery. Verify that REST supports each claimed session before using EXT.
- Require M1 clock readiness before accepting live events. Compare source and receipt timestamps alongside simultaneous clock-offset measurements. Use [the Finnhub experiment](research/finnhub-spike.md#clock-offset-and-trade-timestamps) to guide testing. Keep rejecting future timestamps unless synchronized measurements justify a bounded tolerance. Document the chosen limit and test timestamps at and beyond it. Preserve source time and ordering, and exclude negative ages from latency metrics.
- Use a local fake HTTP server and test clock to exercise cadence, watchlist changes mid-request, unchanged timestamps, invalid quotes, timeouts, authorization failures, rate limits and recovery without request bursts. Keep real integration tests opt-in.

**Gate:** Demonstrate authorized private REST polling across 20 symbols and enforce the cap. Verify cadence, freshness, source labels and automatic recovery after transient failures. Synthetic CI remains independent and credentials stay out of logs and source control. The owner debugs one failure and explains quote age versus polling frequency. If live rights cannot be verified, mark M4 BLOCKED.

### M5 — Implement web dashboard and simulator

- Build watchlist and settings controls, current prices and a compact health panel. Show source, session, scheduled symbols, last successful poll, per-symbol quote age, failed requests, rate limits, client reconnects, invalid updates, uptime and delivery lag. Handle loading and error states.
- Use React state and `fetch` for configuration. Apply the stream snapshot and subsequent updates, including reconnect and settings changes, without duplicating market calculations.
- Implement a scalable scrolling ticker preview with explicit up/down signs, stale labels and source watermark in synthetic mode.
- Add accessibility basics, frontend unit tests and Playwright flow covering watchlist change and preview.

**Gate:** The owner can change the watchlist, brightness, speed and display state through the UI. Verify that an off preview stays blank across restart and resumes continuous scrolling at the saved brightness and speed when enabled. Settings persist and propagate, the browser bundle contains no provider keys and the synthetic end-to-end flow passes.

### M6 — Implement device client and hardware

- Implement Python network client and renderer interface; fake framebuffer produces deterministic test output.
- Run one-panel hardware spike; verify driver, panel scan, power and rendering. Approve final chain configuration and enclosure before scaling.
- Implement text layout, continuous scrolling, independent refresh cadence, brightness and state indicators through the versioned server protocol. Test blanking and restoring the panel without losing settings.
- Configure systemd, persistent renderer credential loading, reconnect/backoff and graceful stop. Test missing backend, power cycle, service crashes and network interruption. Verify recovery without an owner login and preserve the saved display state.
- Assemble full display if approved; record actual dimensions, power specification and demo video.

**Gate:** device consumes same synthetic/live server contract as browser, renders legibly, recovers automatically, and passes at least a two-hour supervised hardware soak without crashes or concerning temperature/power behavior. If hardware is unavailable, complete simulator subtask but mark physical gate BLOCKED. Owner understands refresh vs feed cadence and demonstrates driver/config diagnosis.

### M7 — Harden, measure and deploy

- Check the dashboard, internal metrics and structured logs against injected failures. Verify ingest counts, rejected or older observations, reconnects, coalescing, delivery lag and storage failures. Check credential redaction.
- Conduct fault injection: upstream loss, slow client, malformed message, database unavailable, restart, stale feed, session transition and invalid auth.
- Monitor clock accuracy during operation. Inject drift in both directions, clock jumps and loss of network time using a test clock. When time becomes unreliable, pause live updates, flag retained quotes as stale and expose the clock fault in health diagnostics. Verify automatic recovery after synchronization and fresh eligible data return. Record detection and recovery times in the runbook.
- Reuse the M2 Go harness for the load and soak tests in section 6. Record the environment and results, address measured bottlenecks and exercise backup/restore and deployment rollback.
- Verify [unattended operation](architecture.md#unattended-operation), session expiry, device revocation and certificate renewal. Review threat model, dependency and secret scan findings, LAN access, device permissions and public synthetic isolation. Document remaining limitations.
- Build versioned release artifacts and deploy to selected private host.

**Gate:** targets in section 6 are met or explicitly revised with evidence before release, recovery runbook validated, no unresolved critical/high security findings without documented mitigation, all automated checks pass. Owner reviews the load-test methodology and fixes at least one real bottleneck or reliability defect.

### M8 — Publish portfolio release

- Write README with problem statement, feature list, architecture diagram, quickstart, screenshots, limitations and links to ADRs and benchmark results.
- Provide synthetic-mode demo that starts with documented commands; include screenshots/video of actual hardware if completed; remove secrets and restricted datasets.
- Tag v1.0.0 only after release gates pass; document known issues and future roadmap. If physical/live gate is blocked, publish an honestly labeled pre-release rather than claiming full completion.
- Write truthful resume bullets with measured results and rehearse an architecture walkthrough and debugging exercise without AI assistance.
- Mark M8 complete and the roadmap release status only after owner sign-off and evidence links are recorded.

**Gate:** another developer can run the demo from README; owner can explain system, tradeoffs, failures and test design without an agent; release and portfolio evidence are reproducible.

## 6. Quality targets and validation evidence

These are proposed engineering targets, not claims of achieved performance. Use a documented reference machine, software versions, load generator, run duration, and repeatable commands. Establish a baseline at M2 and revise targets only with an ADR and recorded evidence. Upstream market-data latency is outside the platform's control and must not be conflated with internal delivery latency.

| Measure | Initial acceptance target |
|---|---|
| Synthetic ingest | 100 normalized observations/s across 20 symbols for 10 minutes, without unbounded memory growth |
| Internal delivery latency | p95 under 250 ms from backend receipt to client receipt on a local test network; exclude upstream exchange latency |
| Fan-out | 5 simultaneous clients; one deliberately slow consumer does not block others; coalescing/drop behavior observable |
| Recovery | In a controlled outage test, restore provider access within 30 seconds after the upstream accepts requests again. Measure each symbol’s return to fresh data separately and document backoff. |
| Data integrity | Duplicate/out-of-order, missing baseline, invalid prices, day change, split and session cases covered by deterministic tests |
| Stale status | Follow [failure recovery](architecture.md#failure-recovery). Send heartbeats every 10 seconds and detect 30 seconds of silence. While enabled, scroll retained quotes with per-symbol warnings throughout outages. Identify closed-market data and show age for old observations. |
| Persistence | Restore watchlist and settings, then verify daily change recovery with and without a valid reference |
| Code quality | Formatting, static checks, all tests, race detector, frontend build and dependency/secret scans pass; aim for at least 80% line coverage in core Go domain packages, without treating coverage as proof of correctness |
| Hardware reliability | Two-hour supervised full-device soak; measured frame rate and documented power/temperature behavior; target at least 30 fps if the selected hardware supports it |
| Developer experience | Clean-clone synthetic demo starts with one documented command after prerequisites are installed |

For each metric record the procedure, result, environmental limits and pass/fail. Use synthetic data and test clocks for deterministic CI. Hardware validation is a separate explicitly recorded manual gate; ordinary CI must never require a Pi or private market-data account.

## 7. AI-assisted professional engineering workflow

- Follow the [repository rules and approval boundaries](../AGENTS.md) and the [development workflow](development.md) for bounded changes.
- Use the [learning workflow](learning.md) for new topics, function notes and the owner's independent exercise before M8.
- Start with the [issue template](templates/issue.md) for tasks and the [ADR template](templates/adr.md) for architecture decisions.

## 8. Proposed repository layout and development commands

```text
market-ticker/
  AGENTS.md
  README.md
  Makefile
  compose.yaml          # placeholder, use only if justified in ADR-003
  .env.example
  .github/
    workflows/ci.yml
    ISSUE_TEMPLATE/
    pull_request_template.md
  .agents/
    skills/
      plan-issue/SKILL.md
      validate-change/SKILL.md
      review-change/SKILL.md
      complete-milestone/SKILL.md
  backend/
    AGENTS.md
    go.mod
    cmd/server/
    internal/
      domain/
      market/          # provider interface + synthetic + Finnhub adapters
      state/           # latest observations + fan-out
      storage/         # watchlist and display settings
      transport/       # HTTP + WebSocket
      config/
    migrations/
  web/
    AGENTS.md
    package.json
    src/
    tests/
  device/
    AGENTS.md
    pyproject.toml
    src/
    tests/
    deploy/systemd/
  docs/
    PROJECT_PLAN.md
    ROADMAP.md
    development.md
    learning.md
    templates/
      issue.md
      adr.md
    architecture.md
    adr/
    contracts/
    testing.md
    runbook.md
    benchmarks/
    learning-log.md
  scripts/
```

Establish these task aliases in M1 rather than assuming they already exist: `make setup`, `make dev`, `make test`, `make lint`, `make build`, `make demo`, `make integration`, and `make benchmark`. Backend checks include `go test ./...`, `go test -race ./...`, `go vet ./...`; frontend checks use locked package installation, tests, lint and build; device tests use locked Python environment and pytest. Record the exact commands in README/AGENTS.md once validated. Use WSL2 for Linux-oriented commands if developing on Windows. Do not add a task runner and duplicate scripts without need.

## 9. Confirmed direction and remaining validation

The planning baseline targets backend engineering experience, a Go backend, US stock and ETF prices and percentage changes, a free feed, local installation with public source and synthetic demo, and a 24–36 inch display with a $150–$300 hardware budget. Historical charts are out of scope. Retain only the reference prices needed for daily changes. Hardware purchases require approval. Use milestones instead of fixed deadlines.

| Decision still to validate | Default / resolution condition | Affects |
|---|---|---|
| Exact display BOM, viewing distance, existing parts, power and enclosure | Pi 4 candidate, one-panel spike and priced BOM within budget before full purchase | M0, M6 |
| Data rights and account entitlements | Verify Finnhub coverage, private display and necessary reference use. Continue synthetic development if unresolved. | M0, M4 |
| Live reference recovery | [SQLite tests](testing.md#file-backed-sqlite-spike) passed. Verify Finnhub can supply compatible closes after restart. Follow [ADR-003](adr/003-storage.md#daily-references-after-restart) before considering any price storage. | M0, M3, M4 |
| Dependency versions and driver compatibility | Pin after smoke tests; do not guess versions | M0, M1, M6 |
| Host and device access | Owner confirms Pi or fallback host after M6 measurements. Verify the [approved access model](adr/001-scope-and-stack.md#hosting-and-access) in M7. | M0, M6, M7 |
| Exact agent workflow and skill triggers | Skills-first baseline; trial a real issue and test discovery, activation and handoff before expanding | M1 |

Follow the [roadmap](ROADMAP.md) for the next unblocked task. Begin M1 after the M0 gate is met.

## 10. Reference material

Checked 2026-12-16; prices, limits, supported versions, and usage terms can change. Verify again before committing to paid services or hardware. The references below support the technology choices; benchmark targets and architectural decisions are project proposals.

- Finnhub [pricing](https://finnhub.io/pricing) and [API reference](https://finnhub.io/docs/api). See the dated [provider comparison](research/market-data-providers.md).
- RGB matrix driver, panel compatibility and Python bindings: https://github.com/hzeller/rpi-rgb-led-matrix
- Alternate Raspberry Pi 5 matrix approach and hardware compatibility guidance: https://learn.adafruit.com/rgb-matrix-panels-with-raspberry-pi-5/overview
- Go race detector: https://go.dev/doc/articles/race_detector
- GitHub Actions Go setup: https://github.com/actions/setup-go
- GitHub repository and agent custom instructions: https://docs.github.com/en/copilot/concepts/prompting-and-context/custom-instructions

AI workflow references (checked 2026-12-17):

- https://developers.openai.com/blog/rethinking-skills-and-prompts-for-gpt-6-astra
- https://developers.openai.com/blog/skills-agents-sdk
- https://developers.openai.com/cookbook/examples/codex/iterating-development-workflows-with-codex
- https://developers.openai.com/blog/eval-skills
- https://code.claude.com/docs/en/how-claude-code-works
