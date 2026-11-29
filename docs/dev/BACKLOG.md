# splice Maintainer Backlog & Cycle Log

Last updated: `2026-11-30` (post `v0.5.3` release)

## Baseline Snapshot

- **Latest release**: `v0.5.3` (`2026-11-29`)
- **Repo metrics**: 1 star, 0 forks, 0 open issues, 0 open PRs
- **Release downloads** (cumulative across assets):
  - `v0.5.3`: 1 per asset (just published)
  - `v0.5.2`: 1–2 per asset (`splice-linux-amd64.tar.gz`: 2, others: 1)
  - `v0.5.1`: 1 per asset
  - `v0.5.0`: 1 per asset
- **Observed local host baselines**:
  - Claude Code: `2.1.330`
  - Codex CLI: `0.137.0`
  - Codex VS Code / Desktop rollout logs observed up to `cli_version: 0.171.0-alpha.13.2`

---

## Prioritized Queue

### L0 — Survival & Host Protocol Fidelity

1. **Codex Hook Protocol & Rollout Live E2E Audit (`v0.5.4` candidate)**
   - Verify whether Codex `0.137.0+` reads `hooks.json` vs `config.toml`, what
     `PreToolUse` response schema it expects (`permissionDecision` vs nested
     `decision`, and how `ask` is handled), and capture sanitized `custom_tool_call`
     (`exec`) rollout fixtures in `testdata/`.
   - Audit Windows background `codex-watch` spawn detachment (`CreationFlags` /
     process lifecycle) so parent hook exits cleanly without holding handles.

### L1 — Flywheel Leverage (Hit Rate, Observability, Adoption)

1. **Safe Bash Pipeline & Compound Command Classifier (`v0.5.4` candidate)**
   - Safely classify common read-only forms blocked by `hasShellControlSyntax`:
     - `2>&1` stderr-to-stdout merging
     - `cd <dir> && <readonly_cmd>`
     - Pipelines whose downstream stages are pure read-only filters
       (`head`, `tail`, `grep`, `rg`, `wc`, `sort`, `uniq`, `sed -n`, `cut`)
   - Keep strict fences on file redirects (`>`, `>>`), subshells `$(...)`,
     backticks, and unknown right-hand segments.
   - Build a 100+ command real-world corpus test in `internal/classify` with a
     hard gate of `0` false-allows.
2. **Observability & Self-Service CLI (`v0.6.0` candidate)**
   - `splice doctor`: verify hook registration, watcher liveness, and simulate
     a local pre/post/compact/hit round-trip in seconds (`--report` for
     redacted GitHub issue paste).
   - `splice explain <command>`: show exact classification (`ReadOnly` /
     `VolatileReadOnly` / `SideEffect`) and matching rule/reason.
   - `splice stats`: summarize saved reruns and top intercepted commands from
     local session stores.
   - `splice gc`: prune stale `~/.splice/sessions/*.db` and orphan markers.
3. **Low-Friction Installation & Onboarding (`v0.6.0` candidate)**
   - One-line `curl | sh` and PowerShell `irm | iex` installers with
     `checksums.txt` SHA-256 verification.
   - Explore Homebrew tap and Claude Code Plugin packaging.
   - Add a 15-second terminal Before/After demo GIF to `README.md`.

### L2 — Incremental Polish

1. **Optional Git Workspace State Fingerprint**
   - Record lightweight `HEAD` + `git status --porcelain` hash to detect
     external IDE/terminal edits between compaction and repeat, making
     `ask_on_intercept: false` / bypass modes safer.

---

## Anti-Scope (Explicitly Out of Bounds)

- No LLM calls inside `splice` (decisions stay 100% local and deterministic).
- No remote telemetry or analytics uploads.
- No general conversation summarizer, RAG memory, or vector store.
- No ungrounded architecture rewrites without a concrete failure or corpus gap.

---

## Cycle Log

### Cycle 0 — `v0.5.3` (`2026-11-29`)

- **Delivered**: Claude Code subagent hook isolation + Issue #91910 recent
  subagent-transcript mtime guard; Codex `type: compacted` + `event_msg:
  context_compacted` parsing, `FreezePreCompactIfNonEmpty` duplicate guard,
  paginated rollout continuity (`rollout_last_path`), and `shell_command` /
  `exec_command` aliases; configurable `language` (`en` default, `zh` optional);
  prebuilt release docs + 6 repo topics + `v0.5.3` release.
- **Validated**: All 10 Go packages passed (`go test -count=1 -cover ./...`),
  CI passed across Linux/macOS/Windows + cross-build, and 6 release assets
  published.
- **Signals surfaced**: Real Codex rollouts (`0.169`–`0.171`) emit
  `custom_tool_call` (`name: "exec"`), Codex `PreToolUse` hook config/schema
  needs live E2E confirmation against `0.137.0+`, and `hasShellControlSyntax`
  currently rejects `2>&1 | tail` style commands.

### Next Cycle (`v0.5.4`) Entry Trigger

- **Trigger**: Start right after maintainer workflow infrastructure is merged.
- **Planned Primary Goal**: Execute Stage 2 real-host probe on `codex 0.137.0`
  and `claude 2.1.330` to lock down Codex hook/rollout fidelity (L0), alongside
  upgrading `internal/classify` for safe `2>&1` / `cd &&` / read-only filter
  pipelines backed by a sanitized real-command corpus (L1).
