# Tasks: fix-micro-2026-12-13-b

THE LAWS: private self-contained clone at `~/.tmp-ci/micro-1213b` on branch
`micro-1213b` off the worktree's base tip; the worktree READ-ONLY; private
non-symlink install in `docs-site/`; logs under `~/.tmp-ci/micro-1213b-logs/`;
nothing under bare `/tmp`; heavy Go commands under `scripts/compile-slot.sh`
with `GOFLAGS=-p=4 GOMAXPROCS=4`. No design; Item 1 owes no `cli` spec delta
(`openspec/specs/cli/spec.md` already writes `testorama serve -v` lowercase;
no requirement's letter changes); Item 2 owes one `MODIFIED` delta in
`specs/ci-release/spec.md` (`Three-tier verify ladder`, opus FF-CG-1
parenthetical, assembled by `~/.tmp-ci/micro-1213b-logs/build-deltas.py`,
not committed).

## 1. Item 1 — lowercase `serve` in CLI help and starter-config strings

- [x] 1.1 Lowercase the three `Serve` string literals in `internal/commands/full.Serve` (`internal/commands/full/serve.go`: `NewFlagSet` name and both `SubUsage` strings); zero logic or flag changes.
- [x] 1.2 Lowercase the three `Serve` string literals in `internal/commands/full.starterConfig` and `internal/commands/full.Init` (`internal/commands/full/init.go`: ``restart `serve` ``, `serve prints`, `ui.Bold("testorama serve")`); zero logic changes.
- [x] 1.3 Add the regression pin in `internal/commands/full/serve_test.go` covering `Serve([]string{"-h"})`, `starterConfig()` / `Init`, and all string literals in `serve.go` and `init.go` (no capitalized `Serve` token); verify the red mutant (one string reverted to `Serve` fails the pin, then restored).
- [x] 1.4 Regenerate `docs-site/.generated/docs-cli/cli.md` via `just _docs-cli` and verify the diff against the pre-fix capture changes only the `serve` casing lines (`docs-site/.generated/` remains gitignored per `fix-repo-layout` R-RL3).

## 2. Item 2 — disable rename detection in `scripts/ci-fast-path.sh` (FF-CG-1)

- [x] 2.1 Pass `--no-renames` to `git diff` in `scripts/ci-fast-path.sh` (and update its header comment); confirm `.github/workflows/ci.yaml` calls `bash scripts/ci-fast-path.sh` by path and needs no change.
- [x] 2.2 Add `cmd/devtool/ci_fast_path_test.go` (matching the `cmd/devtool/` script-test precedent): rename-from-gated-path pin (`docs/`, `_work/`, root `*.md` -> `run=true`) plus Round-5 dry-proof cases and guards; verify the red mutant (dropping `--no-renames` fails all three rename subtests, then restored).
- [x] 2.3 Generate `openspec/changes/fix-micro-2026-12-13-b/specs/ci-release/spec.md` through the rooted assembler (`~/.tmp-ci/micro-1213b-logs/build-deltas.py`, not committed) and verify `--check --root` exits 0 with `TOTAL lost words: 0`.

## 3. The gates

- [x] 3.1 Focused usage tests green in `internal/commands/full` and `internal/commands`.
- [x] 3.2 `bash -n scripts/ci-fast-path.sh` OK and `TestCIFastPath` green in `cmd/devtool`.
- [x] 3.3 `just _docs-build` green in the private clone.
- [x] 3.4 Rooted delta check `build-deltas.py --check --root` exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0`.
- [x] 3.5 `bash scripts/check-vocabulary.sh` OK.
- [x] 3.6 `./devtool typos` at the recorded count.
- [x] 3.7 `openspec validate fix-micro-2026-12-13-b --strict` valid.
- [x] 3.8 `./devtool lint` run ONCE at the end, clean (`0 issues.`).

## 4. The clone commits and review

- [x] 4.1 Commit Item 1 on `micro-1213b` by strict pathspec (`73cf78aa`) as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`.
- [x] 4.2 Commit Item 2 as a second commit on `micro-1213b` (never amending the first) by strict pathspec (`openspec/changes/fix-micro-2026-12-13-b/`, `scripts/ci-fast-path.sh`, `cmd/devtool/ci_fast_path_test.go`; assembler kept in logs dir) as `tbxy-agent[bot] <336722940+tbxy-agent[bot]@users.noreply.github.com>`.
- [ ] 4.3 Park for the one GLM review (A13) and the master's landing.
