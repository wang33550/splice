# splice Dual-Flywheel Maintainer Operating Loop

This document defines the repeatable operating loop for maintaining `splice` as a
sustainable open-source tool where **maintainer execution** and **user adoption**
reinforce each other.

## Dual-Flywheel Architecture

```mermaid
flowchart LR
  subgraph DEV["Maintainer Loop (This Repo)"]
    D1["1. Intake Signals<br/>GitHub / Host Drift / Dogfood / Backlog"]
    D2["2. Triage & Select<br/>L0 Survival -> L1 Leverage (1 Goal)"]
    D3["3. Grounded Execution<br/>Fixtures -> Contract -> Diff -> Gate -> Smoke"]
    D4["4. Ship, Upgrade, Retrospect<br/>Release -> Dogfood -> Update BACKLOG.md"]
    D1 --> D2 --> D3 --> D4 --> D1
  end

  subgraph USR["User Loop (Community)"]
    U1["Low-friction install & instant self-check"]
    U2["Reliable post-compaction catch on real commands"]
    U3["Visible saved reruns & trust"]
    U4["Submit real command/bug reports & share"]
    U1 --> U2 --> U3 --> U4 --> U1
  end

  D4 -- "Higher hit rate, observability, easy setup" --> U1
  U4 -- "Real command corpus, host bugs, downloads" --> D1
```

Three coupling interfaces keep both loops spinning:

1. **Signal Capture (User -> Maintainer)**: Issue templates, `splice stats` /
   diagnostics, and GitHub Release download trends turn silent friction into
   actionable backlog items.
2. **Value Delivery (Maintainer -> User)**: Every cycle prioritizes changes that
   increase real-world catch rate, host reliability, or setup clarity.
3. **Compounding Assets (Cycle N -> Cycle N+1)**: Every resolved host drift or
   user command report becomes a sanitized `testdata/` fixture or `classify`
   corpus test so regressions cannot return.

---

## Stage 1: What To Do (Wake-Up Intake & Triage)

At the start of every maintenance cycle, collect signals from all 4 sources
before choosing work:

1. **Repository & Community Signals**:
   - `gh issue list -R wang33550/splice --state open`
   - `gh pr list -R wang33550/splice --state open`
   - `gh api repos/wang33550/splice/releases` (compare download counts per
     platform asset to spot active OS adoption and release trends)
2. **Host Drift Signals**:
   - Check installed host versions (`claude --version`, `codex --version`).
   - Inspect read-only schema/config expectations in local host directories or
     upstream release notes (`anthropics/claude-code`, `openai/codex`) for any
     changes in hook payloads, config files, or rollout JSONL shapes.
3. **Local Dogfooding Signals**:
   - Review real-world interception hits, misses, false fences, and watcher logs
     (`~/.splice/codex-watch.log`, and `splice stats` once implemented).
4. **Living Backlog**:
   - Read `docs/dev/BACKLOG.md` to review open items, previous assumptions, and
     the trigger conditions left by the last cycle.

### Triage Rubric (Strict WIP Limit: 1 Primary Goal + at most 1 Small Side Fix)

- **L0 — Survival & Correctness (Always First)**:
  - Any safety flaw risking false cache reuse (violating the core invariant).
  - Host protocol drift that breaks real-world interception, hook parsing, or
    watcher compaction detection.
- **L1 — Flywheel Leverage (Core Investment)**:
  - Improvements that materially raise real-world hit rate on common commands.
  - Observability & self-service tools (`doctor`, `explain`, `stats`, `gc`).
  - Adoption friction reducers (one-line installers, before/after demo, package
    manager distribution).
- **L2 — Incremental Polish**:
  - Quality-of-life refinements once L0/L1 are healthy.

**Anti-Scope**: Do not add LLM calls, general semantic memory/RAG, remote
telemetry, or speculative rewrites without evidence.

---

## Stage 2: How To Do It (Grounded Execution)

1. **Ground in Reality**:
   - For host integrations, capture real sanitized payloads/rollouts under
     `testdata/` before writing adapter code.
   - For classifier changes, add real-world commands to the test corpus first
     and verify `false_allows == 0`.
2. **Contract First**:
   - Update `docs/SCENARIO_COVERAGE.md` with explicit positive and negative
     scenarios, then write failing tests.
3. **Minimal Diff**:
   - Keep changes tightly scoped, clean, and backward-compatible.
4. **One-Command Local Gate**:
   - Run `pwsh -NoProfile -File .\scripts\check.ps1` (Windows) or
     `./scripts/check.sh` (macOS/Linux):
     - `go vet ./...`
     - `go test -count=1 -cover ./...` (plus `-race` on Unix/CI)
     - 5-platform cross-compilation smoke build
     - Privacy/artifact hygiene scan
5. **Real-Host Smoke Test**:
   - Whenever hooks, installers, or `codex-watch` change, run a live or
     disposable-directory verification against the real local `claude` / `codex`
     installations.

---

## Stage 3: What To Do After (Ship, Observe, Feed Back)

`git push` is the midpoint of the cycle, not the end:

1. **Clean Release & Verification**:
   - Align `cmd/splice/main.go` `version`, `README.md`, `CHANGELOG.md`, and docs.
   - Push `main`, confirm all CI jobs (`ubuntu-latest` `-race`, `macos-latest`
     `-race`, `windows-latest`, `cross-build`) are green, tag `vX.Y.Z`, and
     confirm all 5 platform archives + `checksums.txt` publish cleanly.
2. **Upgrade Local Dogfood Binary**:
   - Build/install the newly released binary locally so daily real-world usage
     immediately generates signal for the next cycle.
3. **Communicate Value When Worth Sharing**:
   - For releases with user-visible leaps (higher hit rate, diagnostics, easy
     installers), draft crisp release highlights and optional community notes.
4. **Update `docs/dev/BACKLOG.md`**:
   - Re-baseline metrics (stars, issues, download counts, host versions).
   - Log what hypothesis the cycle tested, what evidence was observed, and the
     concrete trigger for the next cycle.
