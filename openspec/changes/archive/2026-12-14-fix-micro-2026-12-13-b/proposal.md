# Proposal: fix-micro-2026-12-13-b

<change type="fix-micro" scope="cli, ci, docs">The second daily micro of 2026-12-13: lowercase `serve` CLI strings and fail-closed `--no-renames` in `scripts/ci-fast-path.sh`</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): daily micro-change (`fix-micro-<date>`,
one spec-as-list, one lane, one GLM review, one landing), and the owner's
order `Fix the open issues first`.

During `fix-docs-alpha-image-tags` (Item 1c), the CLI help and init
audit confirmed that capitalized `Serve` in two Go files is mechanical
refactor drift from commit `04fc927b` (the thin-client split exported
`func serve` to `internal/commands/full.Serve`, and a rename hit six
user-facing string literals) — NOT house style and NOT a hidden alias:

- `cmd/testorama.main` dispatches lowercase `serve` only (`testorama Serve`
  exits 2 with `unknown subcommand "Serve"`).
- `openspec/specs/cli/spec.md` (`Structured logging with format control`),
  `DEVELOPMENT.md`, `cmd/testorama.usageText`, `cmd/testorama-srv.serve`,
  and 36 of 37 `SubUsage` strings across `internal/commands/` are lowercase.
- `cmd/gendocs-cli` captures `testorama serve -h` into the generated CLI
  reference (`docs-site/.generated/docs-cli/cli.md`), propagating the
  non-executable `testorama Serve ...` usage and example lines into the
  built documentation site.

During opus's batched train confirmation (`_work/briefs/train-confirmation-opus-1213.md`,
finding **FF-CG-1**, reproduced in `~/.tmp-ci/train-conf-opus-logs/fastpath-repro/`),
a second pre-merge issue surfaced in `scripts/ci-fast-path.sh`: the script
classified changed files with `git diff --name-only "$before_full" "$after_full"`.
Porcelain `git diff` detects renames by default and `--name-only` prints ONLY
the destination path. A PR push that moves a gated Go test or source file into
`docs/`, `_work/`, or root `*.md` therefore lists only the destination path;
every path classifies as fast-path, and with a green prior head `plan` emits
`run=false`, skipping the Go and web test matrices while code or tests left
the tree (exposure: the PR merge gate only; pushes to `main` and tags never
fast-path).

**Spec deltas:**
- Item 1 (`cli`): none owed — reading `openspec/specs/cli/spec.md`, the CLI
  capability spec already spells the subcommand lowercase (`testorama serve -v`
  in `Structured logging with format control`), so no requirement's letter
  changes.
- Item 2 (`ci-release`): ONE `MODIFIED` delta owed in
  `specs/ci-release/spec.md` (`Three-tier verify ladder`, scenario
  `Ledger-only PR push fast-paths only after a proven previous head`), adding
  opus's exact parenthetical `(the diff read with rename detection off, so a
  rename counts its source path as well as its destination)` via a rooted
  assembler (`~/.tmp-ci/micro-1213b-logs/build-deltas.py`, not committed),
  verified with `--check --root` (exit 0, 0 lost words; disjoint from open
  changes `fix-guards-complete-legible` and `fix-test-mechanics-batch-5`).

## What Changes

THE LIST.

### Section 1: Lowercase `serve` in CLI help, starter config, and generated CLI reference

Six message-string sites across two Go files; zero logic or flag changes;
generated reference rebuilt; regression pin + red mutant:

1. **`internal/commands/full.Serve` (`internal/commands/full/serve.go`) — three strings to lowercase `serve`**:
   - Flag-set name: `pflag.NewFlagSet("Serve", pflag.ContinueOnError)` -> `pflag.NewFlagSet("serve", pflag.ContinueOnError)`.
   - Usage line passed to `commands.SubUsage`: `"testorama Serve [--addr ADDR] [--insecure] [--no-migrate] [flags]"` -> `"testorama serve [--addr ADDR] [--insecure] [--no-migrate] [flags]"`.
   - Example line passed to `commands.SubUsage`: `"testorama Serve --addr 0.0.0.0:8080 --insecure"` -> `"testorama serve --addr 0.0.0.0:8080 --insecure"`.
   - Zero logic changes; flags and dispatch unchanged.

2. **`internal/commands/full.starterConfig` and `internal/commands/full.Init` (`internal/commands/full/init.go`) — three strings to lowercase `serve`**:
   - Starter-config header comment in `starterConfig`: ``restart `Serve` to apply edits.`` -> ``restart `serve` to apply edits.``.
   - Starter-config `[server]` comment in `starterConfig`: `Serve prints the bound URL at boot.` -> `serve prints the bound URL at boot.`.
   - Post-write `next:` banner in `Init`: `ui.Bold("testorama Serve")` -> `ui.Bold("testorama serve")`.
   - Zero logic changes; starter-config active keys and flags unchanged.

3. **Regenerated CLI reference (`docs-site/.generated/docs-cli/cli.md`)**:
   - Regenerated via `just _docs-cli` (`cmd/gendocs-cli` capturing the freshly built `testorama serve -h`).
   - Diff against the pre-fix generated `cli.md` is strictly the `testorama serve` usage and example lines' casing (two lines in `cli.md`; `init.go`'s starter config and post-write banner do not appear in `testorama init -h`, and `NewFlagSet`'s name is shadowed by `fs.Usage`).
   - Note on tracking: `docs-site/.generated/` is gitignored by `docs-site/.gitignore` (`fix-repo-layout` R-RL3), so the regenerated file is verified on disk and compiled into the docs site by `just _docs-build`, not force-committed into git.

4. **Regression pin (`internal/commands/full/serve_test.go`) and red mutant**:
   - `TestServeUsageLowercase` pins that `Serve([]string{"-h"})` prints lowercase `usage: testorama serve` and `testorama serve --addr`, `starterConfig()` and `Init([]string{})` output lowercase `serve` guidance, and every string literal in `serve.go` and `init.go` (parsed via `go/parser` + `go/ast`, covering `pflag.NewFlagSet("serve", ...)` as well as the five rendered strings) contains no standalone `Serve` token.
   - **Mutant**: reverting any one of the six strings back to `Serve` turns the pin red.

### Section 2: Disable rename detection in `scripts/ci-fast-path.sh` (FF-CG-1) and add its first test

5. **`scripts/ci-fast-path.sh` — pass `--no-renames` to `git diff`**:
   - Change `git diff --name-only "$before_full" "$after_full"` (and its header comment) to `git diff --no-renames --name-only "$before_full" "$after_full"`, so every rename lists both its source path and its destination path and any move out of a gated path fails closed to `run=true`.
   - `.github/workflows/ci.yaml` stays untouched: `jobs.plan` already invokes `bash scripts/ci-fast-path.sh` by path with `fetch-depth: 0` and all required environment variables.

6. **First test of `scripts/ci-fast-path.sh` (`cmd/devtool/ci_fast_path_test.go`) and red mutant**:
   - Placed in `cmd/devtool/` following the repository's standing precedent for direct script tests (`compile_slot_test.go`, `web_workers_test.go`, `typos_count_test.go`, `seed_scratch_test.go`), so Tier 1 (`just test`), Tier 2 (`just check`), and CI (`go-sweep`) execute it automatically with zero `justfile` or workflow edits, using throwaway `t.TempDir()` git repos and a loopback `httptest.NewServer` stub for `GITHUB_API_URL`.
   - `TestCIFastPathRenameFromGatedPathFailsClosed` verifies that moving `internal/server/auth_test.go` into `docs/`, `_work/`, or root `*.md` (after asserting plain `git diff --name-only` hides the source path) returns `run=true` without querying the green API stub.
   - `TestCIFastPathDryProofCases` pins all Round-5 dry-proof API verdicts (`completed/success` -> `run=false`; `cancelled`, `failure`, `in_progress`, `timed_out`, `startup_failure`, absent, missing `GH_TOKEN`, HTTP `403` -> `run=true`) plus event/action/path/SHA/empty-diff guards (`push`, `pull_request/opened`, gated Go edit, `docs-site/` markdown, empty diff, unreachable SHA -> `run=true`).
   - **Mutant**: dropping `--no-renames` from `scripts/ci-fast-path.sh` makes all three rename subtests in `TestCIFastPathRenameFromGatedPathFailsClosed` fail red (`got "run=false", want "run=true"`).

7. **Spec delta (`specs/ci-release/spec.md`)**:
   - Derived via rooted assembler `~/.tmp-ci/micro-1213b-logs/build-deltas.py` (kept in logs dir, not committed) modifying `Three-tier verify ladder` with opus's exact parenthetical on the WHEN line of `Ledger-only PR push fast-paths only after a proven previous head`; verified by `--check --root` with exit code 0 and `TOTAL lost words: 0`.

## The Gates

- Focused commands usage tests (`internal/commands/full` and `internal/commands`) and `scripts/ci-fast-path.sh` Go test (`cmd/devtool`, `TestCIFastPath`), plus both red mutants.
- `bash -n scripts/ci-fast-path.sh` clean; `.github/workflows/ci.yaml` untouched.
- `just _docs-build` green in the private clone (private `docs-site/node_modules`, regenerated `docs-site/.generated/docs-cli/cli.md`).
- Rooted delta check `build-deltas.py --check --root` exit 0, zero `CHECK FAILED`, `TOTAL lost words: 0`.
- `bash scripts/check-vocabulary.sh` OK.
- `./devtool typos` at the recorded count.
- `openspec validate fix-micro-2026-12-13-b --strict` valid.
- `./devtool lint` run once at the end, clean.
