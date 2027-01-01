# BOI CLI Handoff

This is the entry point for Kampun or any Agent continuing BOI CLI.

## Repository

- Remote: `https://github.com/wersoul-source/BOI-CLI.git`
- Primary branch: `master`
- Historical architecture baseline: `f5c0934`
- Pre-W1.7 rollback baseline: `f3db72b`
- Product version in source: `2.8.0` (tag `v2.8.0` is pushed by the owner after the release PR merges; the last tag before it is `v2.7.1`). Architecture IV targets `3.0.0`
- Language: Go `1.24.2` or later compatible toolchain
- Main interfaces: TUI (`boi`) and non-interactive CLI (`boi ask`)

Always inspect the live commit and working tree; this file records a handoff baseline, not immutable truth.

## Read in this order

Architecture IV is the design of record since 2026-11-02. Read these three first:

1. [`ADR-006-calibration.md`](docs/architecture/ADR-006-calibration.md) — the principle, the four capability statuses, decisions D1–D7, and what every PR must answer
2. [`ARCHITECTURE_IV.md`](docs/architecture/ARCHITECTURE_IV.md) — the six Blocks restated, what is locked, the two axes of model support, the four contracts
3. [`ARCHITECTURE_IV_RENOVATION.md`](docs/planning/ARCHITECTURE_IV_RENOVATION.md) — the seven phases, every task P0.1–P6.4 with its acceptance, and the status board
4. [`docs/research/2026-11-03-platform-principles.md`](docs/research/2026-11-03-platform-principles.md) — where foundation amendments F1–F9 and Experience Contract E1–E9 come from (some sources unverified; the note says which)

Then the background:

1. [`skills/boi-project-handoff/SKILL.md`](skills/boi-project-handoff/SKILL.md)
2. [`current-state.md`](skills/boi-project-handoff/references/current-state.md)
3. [`architecture-6-blocks.md`](skills/boi-project-handoff/references/architecture-6-blocks.md)
4. [`remaining-plan.md`](skills/boi-project-handoff/references/remaining-plan.md)
5. [`s25-plus.md`](skills/boi-project-handoff/references/s25-plus.md)
6. [`WORK_1_PLAN.md`](docs/planning/WORK_1_PLAN.md)
7. [`RENOVATION_PLAN.md`](docs/planning/RENOVATION_PLAN.md) — superseded by Architecture IV; kept for its evidence (drift findings, the real maxplus qualification run).

## Owner-approved direction

BOI Agent Suit has six Blocks: Service, Core, Various Equipment, Runtime, Agent Folder, and SubAgent. It has one Core Persona, `boi`; the user names their Agent instance during first TUI/GUI onboarding. Core evaluates each Provider Model and composes an environment from a bounded active registry of at most 15 Skills and 15 Tools. Since ADR-006 (2026-11-02) that evaluation calibrates: BOI adapts the environment to the model and never pretends the model can do what it cannot. BOI Agent Suit is network-capable but is not an offline-first system.

## Current continuation gate

Work 1 Phase W1.0 introduced the six package boundaries and conformance tests.
W1.1 fixes the runtime Persona to embedded `boi`, persists a separately
named Agent identity in `.boi/agent.yaml`, displays that name in TUI, and keeps
legacy Persona commands as non-destructive compatibility paths. W1.2 adds
versioned Provider probes and profiles; unqualified Provider candidates cannot
enter the Agent Router, and Tool/Skill environments compose fail-closed.
W1.3 adds versioned explicit Skill/Tool indexes, deterministic task selection,
15/15 active limits, selected Skill summaries, and Broker-enforced active Tools.
W1.4 composes the versioned Task Plan, host-observation Verifier, bounded
Recoverer/re-plan revisions, trace evidence, and lifecycle event stream into the
single shared Service/Engine path. Legacy simulated/direct execution paths were
removed. W1.5 adds the workspace-visible `agent-folder/bin` and `output` trays,
task-scoped checkpoints, versioned artifact manifests, SHA-256 references,
Provider profile references, and bin-only explicit cleanup. W1.6 provides JSON
schema v1, bounded argv/stdin input,
stdout/stderr separation, stable exit codes, signal cancellation, hashed
idempotency keys, and deterministic non-interactive mutation denial. W1.7 adds
the complete deterministic task fixture suite, migrated-workspace compatibility,
headless TUI/CLI smoke, corrected product documentation, and release/rollback
notes. Work 1 is complete on the host release path; do not enable side-effecting
Automation or SubAgent execution as an implied next step.

Post-W1.7 debug hardening makes runtime discovery read-only, protects and backs
up Provider environment configuration, removes blocking endpoint probes from
the Setup TUI, rejects nil Provider contracts, stabilizes the Windows symlink
fixture, and binds checksum-verified upgrades to the canonical GitHub remote.

Work 1 finalization adds repeatable built-binary folder simulations on Windows
and Linux/WSL, Linux symlink-escape coverage, Linux/Android ARM64 build gates,
and structured Tool failure observations before Agent recovery. GitHub CI runs
the repository tests, vet, and build on both Windows and Linux. This is the
single-Agent release baseline; Work 2 remains gated.

The owner is pursuing S25+ through a separate path. Cross-build is not physical
acceptance: keep mobile TUI, Thai input/rendering, filesystem, cancellation,
Provider networking, and battery/thermal results as external evidence.

Automation with side effects remains gated until non-interactive approval,
stable machine-readable output, exit codes, and artifact manifests are defined
and tested.

## State at v2.4 (read this before the sections above)

The sections above describe Work 1 (v1.x). The roadmap that followed is done
through step 5 and recorded in `CHANGELOG.md` and `docs/architecture/ADR-001`
to `ADR-005`:

- **Composition.** `.boi/environment.json` chooses the Blocks of an Agent:
  built-in Tool packs, MCP servers (run only after `boi env trust`), Skill
  folders (`skills`, ADR-004) and the single SubAgent pack (ADR-003).
  `boi env` reports each Block as `declared`, `loaded` or `active`;
  `boi env presets|use|trust` manage presets and trust.
- **Tools.** Native tool calling with text-envelope fallback; `workspace.edit`
  changes exact text; a failure before any side effect (`port.NoEffect`) goes
  back to the model instead of ending the task.
- **Skills.** Registry Skills and Skill-pack Skills are offered with or
  without the Tools they name; keyword overlap only orders them; files load
  through `skill.LoadConfined` (symlink and path escape refused).
- **Completion evidence (ADR-005).** The host records effects (a verified,
  non-read, non-delegation Tool call, SubAgent children included) and exposes
  `Outcome`/`ChangedPaths`; an answer about a workspace file with no effect is
  challenged once and otherwise flagged with a `Notice`.
- **Measurement.** `scripts/acceptance/benchmark.sh` (read-only tasks) and
  `scripts/acceptance/codingbench.sh [MODEL...]` (four coding tasks; the host
  runs the tests and checks protected files; reports false completions).

Evidence still owed: codingbench on Qwen, Llama 3.3 and Llama 4 Scout with the
v2.4 code (earlier numbers are in `CHANGELOG.md` and the PR descriptions), a
local-model run on Windows PowerShell, and the second-Provider verification.
Locked and not started: step 6 (Agent packs, organisations, factory) and the
browser UI (`docs/planning/BOI_WEB_UI_PLAN.md`, proposal only).

## State at master `a05923f` (2026-11-03, released in v2.8.0)

Later work (audit layer S1, and S2.1, S2.2 and S2.4) is tracked in
[`STABILIZATION_PLAN.md`](STABILIZATION_PLAN.md) and `CHANGELOG.md`.

Architecture IV work merged to `master` through PRs #26–#30. It is in
`CHANGELOG.md` under v2.8.0.

**Done**

| Task | PR | What is in the code now |
|---|---|---|
| P0.1–P0.5 | #26 | ADR-006, Architecture IV, wording fixes, PR template (Gap · Composition · Evidence), Capability Gap Report v0 (`boi env` and `boi provider qualify` explain every gap) |
| P0.6 | #27 | `internal/acceptance/modelzoo`: ten simulated endpoints (native, no-stream, DSML, Hermes, Qwen XML, reasoning-replay, rejects-replay, missing-index, corrupt-token, slow-first-load, down); `modelzoo_test.go` pins each trait's baseline |
| P0.8 | #28 | ADR-006 Rule 4 and Experience acceptance; ARCHITECTURE_IV §5.5 (F1–F9) and §6 (E1–E9); the research note |
| P1.3 | #28 | `internal/service/provider/dialect`: DSML, Hermes, Qwen XML recovered into tool calls. Always `ASSISTED` (`CapabilityResult.Assisted`, `CompletionResponse.ToolCallDialect`), never `NATIVE`; the Broker and approvals are unchanged |
| P1.4, P1.5 | #29 | `reasoning_content` read and replayed per tool turn (only to an endpoint that produced it); `llm.Fallback` and `AgentResult.Fallbacks`: every route change is reported in the notice (`Route changed (native→envelope): …`) |
| P1.7 | #30 | `agent.Event` envelope, `agent.ReadEvents` (own version and N-1; unknown kinds skipped), `events.jsonl` per task in the Agent Folder bin directory, metadata only |

**Remaining: 37 tasks** after P1.7. The full list with acceptance is in the
plan; the counts are:

| Phase | Tasks | Count |
|---|---|---|
| 0 | P0.7 record and replay a real conversation | 1 (needs the owner) |
| 1 | P1.1 split the adapter, P1.2 endpoint facts, P1.6 typed content parts | 3 |
| 2 | P2.1–P2.8 Recipe, statuses, approval floor, per-endpoint Recipe, model switch, modes | 8 |
| 3 | P3.1–P3.8 recoverable runtime (P3.1 needs an owner decision first) | 8 |
| 4 | P4.1–P4.8 extensions, hooks, OS sandbox | 8 |
| 5 | P5.1–P5.5 measure and adapt | 5 |
| 6 | P6.1–P6.4 migrate, accept on the D6 set, freeze contracts, release v3.0.0 | 4 |

**Recommended next: P2.1** (`Recipe` type and `ComposeRecipe` in Core,
table-tested). Phase 2 is the heart of ADR-006 and it is where the one hazard
the zoo still shows gets fixed: the `corrupt-token` trait completes with a
wrong answer that nothing flags (P2.3). P1.1, P1.2 and P1.6 are structure and
can be done at any time.

**Waiting on the owner (do not guess these)**

1. **P0.7**: run `boi provider qualify maxplus` again and keep the output, so
   a real run can become a replay fixture. Also tells us whether the
   `OBSERVATION_public` corruption is deterministic. Never paste an API key.
2. **F9 / P3.1**: may BOI keep conversations on disk if the user turns it on,
   with secret redaction and a retention period? Today `TaskRecorder` forbids
   it; resume and fork need it. No code until answered (plan rule 6).
3. **Tags**: cloud sessions get HTTP 403 on tag push. The owner pushes
   `vX.Y.Z` tags.

**Things that bit this session (check before repeating them)**

- A fixture that is wrong makes a baseline wrong: the P0.6 DSML fixture put the
  tool name in the parameter slot, so "DSML fails" was measured against
  malformed markup. Fixed in #28. Read a fixture's output before trusting a
  row built on it.
- An `ASSISTED` pass must never read as `NATIVE`. The zoo test asserts the
  `assisted` value for every trait; keep that assertion when adding traits.
- Events are metadata. `TestEventsNeverCarryArgumentsOutputOrErrorText` and
  `TestEventLogHonoursTheContract` fail if a Tool argument, output, error
  message, file content, task text or key reaches `events.jsonl`. Do not
  weaken them to add a field.
- SubAgent runs have no task session, so their events are not recorded;
  `parent_agent_id` is wired but unexercised until P3.2.
- Merge with the real head SHA (`expectedHeadSha`), never a remembered one.
  Never push to `master`. Move a branch forward with
  `git merge --ff-only origin/master`, not force-push.
- Gates, each confirming itself: `test -z "$(gofmt -l .)"`, `go vet ./...`,
  `~/go/bin/staticcheck ./...` (it is not on `PATH` in the cloud container),
  `go test -race -count=1 ./...`, `go build ./cmd/boi`. `govulncheck` cannot
  reach its database from the sandbox.
- Many Provider hosts (OpenAI, DeepSeek, Hugging Face, maxplus) are blocked
  from the cloud sandbox. Everything above was measured on simulated
  endpoints, not on a real Provider; the plan says so wherever it matters.

## State at v2.7.1

v2.7.1 (tag `v2.7.1`, `master` `eab3452`) fixes the eight findings of
[`docs/audit/2026-11-01-full-audit.md`](docs/audit/2026-11-01-full-audit.md):
Provider keys no longer reach `process.run` commands (`internal/platform/childenv`
is the one filter for every child process), `workspace.write` and `edit` refuse
credential files including through a link, streaming falls back when an
endpoint does not stream, streamed tool calls without `index` stay separate,
`/allow` obeys the policy file's rules, and CI checks gofmt.

On 2026-11-02 the owner approved Architecture IV, ADR-006 and D1–D7. For the
state after that, read the section above and the status board in
[`ARCHITECTURE_IV_RENOVATION.md`](docs/planning/ARCHITECTURE_IV_RENOVATION.md).
The maxplus Provider still has every Tool withheld by today's gate; Phase 2 is
where that changes.

## State at v2.7.0

v2.7.0 (tag `v2.7.0`, `master` `301bfc1`) is runtime hardening found by running
v2.6 against a real hosted provider. Root-cause analysis:
[`docs/rca/v2.6.1-runtime-hardening.md`](docs/rca/v2.6.1-runtime-hardening.md).

- Native tool calling and the text envelope are qualified independently; either
  enables Tool Calling. Probe suite is `boi-provider-v3`, so every Provider must
  be re-qualified with `boi provider qualify <name>`.
- A task that needed a Tool and got none is recorded as outcome `blocked`.
- Replies stream for real (`CompletionRequest.OnText`; `Provider.Stream` was
  removed). The v2.6.2 known issue below about streaming is obsolete.
- TUI width and wrapping work on grapheme clusters; resize redraws.
- Workspace access policy: `.boi/workspace-policy.json` and `/allow PATH`.

Open: a real `maxplus` run still fails the `tool_observation` probe, which
withholds every Tool (Appendix A of the renovation plan). The owner's direction
is that qualification should **calibrate the environment to the model, not
exclude it**; the plan turns that into tasks.

**Next work: [`docs/planning/RENOVATION_PLAN.md`](docs/planning/RENOVATION_PLAN.md).**
The roadmap below stays valid; its Tier 1 items do not touch qualification and
can proceed in parallel.

## State at v2.6.2

v2.5–v2.6 delivered the guided setup wizard (`boi quickstart`), live model
lists, and new providers (OpenCode Zen, Maxplus.ai). v2.6.2 (tag `v2.6.2`,
commits `e05d5c2` + `64191fb`) is runtime hardening on top of ADR-005:

- **`boi ask` without `--json` prints the evidence**: `Notice` under the
  answer, `Outcome` and `ChangedPaths` on stderr. A completed task with no
  effect is now visible on every transport.
- **The unevidenced-answer challenge also fires when the task asks for a
  file that does not exist yet** (`namesNewWorkspaceFile` in
  `internal/runtime/agent/grounding.go`; version-like tokens such as `1.2.3`
  are excluded). Non-interactive runs stay unchallenged by design (ADR-005).
- TUI splash logo redrawn; the unused 8x7 font was deleted.

Known issues to carry forward:

- `TestEditChangesOnlyTheMatchedText` (`internal/equipment/tools/filesystem`)
  fails on Windows only: the test asserts a Unix file mode and the platform
  reports 0666. Test-sensitivity fix, not a logic bug.
- No `workspace.delete` Tool exists yet; see the roadmap.
- The `llm.Provider.Stream` interface has no caller: streaming is not
  implemented anywhere in the live paths.

**Next work: read [`docs/planning/V2_6_PLUS_ROADMAP.md`](docs/planning/V2_6_PLUS_ROADMAP.md).**
It maps the owner's eight capability asks to tiers and a concrete attack
order, starting with `workspace.delete`, then the skill-authoring flow,
`boi env add-mcp`, session persistence, and the Web UI ADR. Nothing there
changes the Tool or automation contracts; every step needs its own tests
and release.
