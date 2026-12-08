# Tasks: fix-seed-scripts-private-tmp

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev check`; `dev lint` ONCE, at the end). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Four zones (design 6). No shared file; the two open changes touch none of the four; no parked lane touches them. No behaviour change otherwise: the same requests, the same lines, the same exit codes.

## 1. Z1: the demo seed (`web/scripts/demo-seed.sh`)

- [ ] 1.1 The run directory (design 2): after `set -euo pipefail`, the parent `${TMPDIR:-$HOME/.tmp-ci}` created when absent, `SEED_TMP=$(mktemp -d "$SEED_PARENT/demo-seed.XXXXXX")`, then `trap 'rm -rf "$SEED_TMP"' EXIT`. A comment above it names the finding (two lanes, one machine-wide file, the other lane's id) and the law.
- [ ] 1.2 By symbol (design 3): `post()` captures into `$SEED_TMP/resp.json`; `create_testrun` reads it and writes `$SEED_TMP/id`; `seed_lane` and the error-panel block read `$SEED_TMP/id`; the error-panel body is `$SEED_TMP/err-lane.json`; `attach_screenshot` makes its upload directory under the run directory (`mktemp -d "$SEED_TMP/shot.XXXXXX"`), captures into `$SEED_TMP/resp.json`, keeps its `rm -rf`; `M_OPEN` and `M_REL` read `$SEED_TMP/resp.json`.
- [ ] 1.3 Nothing else: the request order, the say lines, the idempotence, the guard, `create_testrun`'s file contract and the exit codes untouched. No `/tmp/` literal remains (`grep -n '/tmp/' web/scripts/demo-seed.sh` is empty).

## 2. Z2: the journey seed (`web/tests/journey/seed-journey.sh`)

- [ ] 2.1 The run directory (design 2): right after the variable block — before the health check, so L3's closed port meets an armed trap — and BEFORE `scale_seed` can run (`--scale` dispatches first), the same three lines with the template `journey-seed.XXXXXX`, and the comment.
- [ ] 2.2 By symbol (design 3): `create_testrun` captures into `$SEED_TMP/resp.json`; `scale_seed`'s list is `mktemp "$SEED_TMP/missing.XXXXXX"`; the charts, html, hide, v3, v3l3, v3h, xss#1 and xss#2 blocks make their upload directory under the run directory (`mktemp -d "$SEED_TMP/fixture.XXXXXX"`) and keep their `rm -rf`; the multipart curls, the settings PUT and the defect POST capture into `$SEED_TMP/resp.json`.
- [ ] 2.3 Nothing else: the refs, the bodies, the say lines, the `--scale` contract and the exit codes untouched. No `/tmp/` literal remains.

## 3. Z3: the triage repair (`scripts/demo-triage-repair.sh`)

- [ ] 3.1 The run directory (design 2, the template `demo-triage-repair.XXXXXX`) and the pattern file under it (`$SEED_TMP/pattern.json`), written and read in the same two commands as before. The comment. No `/tmp/` literal remains.

## 4. Z4: the pin (`cmd/devtool/seed_scratch_test.go`)

- [ ] 4.1 The vehicle (design 5): the two seeds run DIRECTLY through `bash` (the triage repair is read as text, L4), each with a `t.TempDir()` as its `TMPDIR` (ONE for the two runs of an L1 pair, task 4.3), a scratch SQLite file as `DEMO_DB` (the `testruns` table the repair step updates), a scratch working directory (no `.demo`), `DEMO_BASE` on the stub for the demo seed and the stub's URL as the journey seed's argument (it reads no `DEMO_BASE`); skips naming a missing `bash`, `curl` or `python3`. Bounds generous against a loaded box, never a timing assertion of their own, and each carrying its margin comment — the quiet time it is a multiple of and what it proves (`test-strategy`, "Every timing bound states its margin and what it proves"). The tests are named for the focus 5.1 runs (the suggested `TestSeedScratch...`).
- [ ] 4.2 The stub: two `httptest` servers with a tag each; the create mints `run-<tag>-<n>` and records it; every path naming an id is recorded as addressed; the remaining routes answer what the seeds read; multipart bodies drained.
- [ ] 4.3 L1: two runs of each seed at once against the two servers with ONE `TMPDIR` for the pair, each create answered to both together (the rendezvous per create index, bounded); the assertions of design 5's table.
- [ ] 4.4 L2: one run of each seed, a results upload held by the stub, TERM to the process group; the run ends within a bound; no `demo-seed.*` / `journey-seed.*` directory remains under its `TMPDIR`.
- [ ] 4.5 L3: one run of each seed against a closed port (the explicit `exit 1`), and one run of each seed dead on a failed command under `set -e` (design 5's two shapes); each exits non-zero; no directory remains.
- [ ] 4.6 L4: the three scripts as text; no line contains `/tmp/`, the file and line named on red; it rides no tool skip (it needs none), and a script it cannot read is a red, never an empty walk (`test-strategy`: an oracle that can skip, or walk nothing, refuses to pass silently).
- [ ] 4.7 The mutants, logged (A9): design 5's table, each restored, red; the log names the record (the foreign or empty id on a server, the directory that stayed, the line).

## 5. The gates

- [ ] 5.1 `dev test SeedScratch ./cmd/devtool` green (the focused run; its log under `$TMPDIR`).
- [ ] 5.2 The seeds by hand against a scratch server: `bash web/scripts/demo-seed.sh` and `bash web/tests/journey/seed-journey.sh <base>` say the same lines as at HEAD and leave no `demo-seed.*` or `journey-seed.*` directory under `$TMPDIR` (the same for `scripts/demo-triage-repair.sh`).
- [ ] 5.3 `dev build` and `dev check` (the lane gate) as the devtool allows them without installing; anything not run is returned to the master, not side-fixed.
- [ ] 5.4 `openspec validate fix-seed-scripts-private-tmp --strict` green.
- [ ] 5.5 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [ ] 5.6 `dev typos` green.
- [ ] 5.7 THE WEB GATES AT EVERY LANDING: `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`) named in the handoff for the master's committed-tree check (no web surface; the rule's letter).
- [ ] 5.8 `dev lint`, once, at the end.

## 6. The landing (the master's)

- [ ] 6.1 The spec review (opus) before implementation; the code review (GLM, fresh context) after; no UI review (no web surface).
- [ ] 6.2 The handoff: the files-touched list complete (Z1 to Z4 and the change's own files); the mutants' log, its lines carried into task 4.7's tick at the landing (`test-strategy`: the red run is recorded in the change that adds the oracle); the pre-existing failings attributed by HEAD-archive A/B.
- [ ] 6.3 The ledger line (A12): the hazard "fix-seed-scripts-private-tmp" closed by the commit; the Deferred items (`sso-setup.sh`'s `/tmp/api.out`; the justfile's fixed names under the shared `$TMPDIR`; the guard above the shebang; `create_testrun`'s file contract) carried with this change's wording, never dropped.
- [ ] 6.4 Archive the change.
