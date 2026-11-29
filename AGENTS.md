# AGENTS.md

Repository charter for maintaining and contributing to `splice`.

## Mission & Invariants

`splice` is a deterministic, local compaction safety net for Claude Code and
Codex. It repairs one specific failure mode: after automatic context compaction,
the host agent may forget recently completed work and repeat an expensive
command.

Non-negotiable invariants:

1. **False reuse is worse than duplicated work.** Always err on the side of
   allowing a rerun when state may have mutated.
2. **Local & deterministic.** Never call an LLM, send telemetry, or upload
   session/command data.
3. **Zero external interference.** All work stays inside this repository unless
   explicitly testing hook installation in a disposable directory.
4. **Preserve history.** Never rewrite git history or force-push shared
   branches.

## Wake-Up Protocol (Mandatory for Maintainers)

Before planning or editing any feature in a maintenance cycle, read:

1. [`docs/dev/MAINTAINER_LOOP.md`](docs/dev/MAINTAINER_LOOP.md) — the 3-stage
   Dual-Flywheel Operating Manual (Intake -> Grounded Execution -> Ship & Feed
   Back).
2. [`docs/dev/BACKLOG.md`](docs/dev/BACKLOG.md) — current baseline metrics,
   prioritized L0/L1/L2 queue, anti-scope list, and last cycle's retrospective.

## Engineering Discipline

- **Ground in host reality first.** Whenever changing Claude Code or Codex
  integration, inspect actual host CLI versions/schemas and add sanitized
  golden fixtures under `testdata/`.
- **Contract before code.** Update `docs/SCENARIO_COVERAGE.md` and add failing
  tests before or alongside behavior changes.
- **One-command pre-commit gate.** Always run before committing:
  - Windows: `pwsh -NoProfile -File .\scripts\check.ps1`
  - macOS/Linux: `./scripts/check.sh`

## Release & Privacy Hygiene

- Keep `const version` in `cmd/splice/main.go`, `README.md`, `CHANGELOG.md`,
  and the git release tag (`vX.Y.Z`) strictly aligned.
- Never commit `.splice/`, built binaries, `.db`/`.db-wal`/`.db-shm` files,
  `coverage.out`, secrets, or machine-specific user paths.
