# Tasks: add-compile-slot

The zones: `scripts/compile-slot.sh` (the slot script), `justfile` (its
call sites in four recipes, the `_web-build-steps` split, the
justfile:389-390 comment), `cmd/devtool/` (the cap, the four wrappers,
`help.go`, the tests). Nothing else.

- [x] 0. THE OPUS SPEC REVIEW OF RECORD (fresh context; it rules the
      slot's semantics under contention and CI, the cap's placement in
      the devtool against the battery, the wrappers' names). The spec
      delta's MODIFIED requirement (item 4) is in the change before the
      DONE (2026-12-03): two opus rounds (`_work/briefs/spec-review-compile-slot.round1.md`
      FIX-FIRST ten, `.round2.md` FIX-FIRST two provenance lines, folded
      and grep-verified by the master: "implementation may open").
      lane opens.
- [x] 1. THE SLOT (zones: `scripts/compile-slot.sh`, `justfile`): the
      script (R-C1: the `<>` descriptor, the poll, the pid, the wait
      line, the exported `TESTORAMA_COMPILE_SLOTS=0`, the `exec "$@"`,
      the `flock`-less fallback); the call sites — testf (justfile:861):
      `bash scripts/compile-slot.sh go test -race -count=1 -run '{{ RUN }}' -timeout {{ TIMEOUT }} {{ PKG }}`;
      lint (:911 and :914): `bash scripts/compile-slot.sh bash scripts/lint-baseline.sh check`
      and `bash scripts/compile-slot.sh go vet ./...`; build (:73-76):
      each `exec just _build-X` becomes `exec bash scripts/compile-slot.sh just _build-X`;
      _web-build (:1747-1751): the body moves verbatim to
      `_web-build-steps` and `_web-build` becomes `bash scripts/compile-slot.sh just _web-build-steps`;
      the justfile:389-390 comment rewritten (the focused run takes a
      compile slot, no race slot); the opt-out. RED FIRST: the R-C4 Go
      test (three concurrent takers of the script: the third waits, on
      its wait line, and takes the slot released first) is red before
      the script exists (recorded); GREEN after.
      DONE (2026-12-03; the worker lane 8819bebb in its clone, the
      commit named in `_work/briefs/impl-compile-slot.report.md`):
      `scripts/compile-slot.sh` (the two `<>` descriptors, the
      `flock -n` poll once a second, the pid written after the take,
      ONE wait line naming both pids, the take line, the exported
      `TESTORAMA_COMPILE_SLOTS=0`, `exec "$@"`, the flock-less single
      line; a value that is neither 0 nor 1 refused, exit 2); the four
      call sites (testf :874, lint :926 and :929, build :78-81,
      _web-build :1765-1766, its body verbatim in `_web-build-steps`
      :1771-1775); the :394-399 comment. RED FIRST: the R-C4 pin
      (`cmd/devtool/compile_slot_test.go`, four tests) red before the
      script existed (`A: ended (exit status 127) without a line
      holding "compile-slot: took slot "`; `01-red-compile-slot-pin.log`
      under `$HOME/.tmp-ci/cslot-logs/`), GREEN after (`C took slot 2
      0.95 s after B's release`; four green runs). ORACLE: the slot
      held through `exec just <recipe>` for the recipe's whole life,
      its pid the just process's, the recipe's children under the
      exported 0 (`03-oracle-slot-through-just.log`); `just build`
      green through the slot (`10-gate-just-build.log`).
- [x] 2. THE CAP AND THE WRAPPERS (zone: `cmd/devtool`): the
      per-variable merge (`GOMAXPROCS=4` unless GOMAXPROCS is set;
      `-p=4` appended to the caller's GOFLAGS unless it already holds a
      `-p` entry); the env removal in execOpts for `--uncapped`; the
      scope (every delegate, `dev check` and `dev release` included);
      the env in the label (the dry run and the `dev: →` line print
      `GOFLAGS=-p=4 GOMAXPROCS=4 just testf . ./internal/db`);
      `dev lint`, `dev sqlc [diff]`, `dev visual [update]`,
      `dev audit-sheets [run] [args...]` (R-C3's mappings); the help
      lines (`lint`, `visual`, `audit-sheets` under `verify`, `sqlc`
      under `generate`); the help_test.go:30 list gains the four names;
      the tests (R-C4).
      DONE (2026-12-03; the same lane and commit): `cmd/devtool/cap.go`
      (the per-variable merge; `--uncapped`'s removal: GOMAXPROCS
      unset, every -p stripped, GOFLAGS unset when nothing remains),
      `execOpts.UnsetEnv` in `exec.go` (os/exec has no removal form),
      the cap on THE delegate path and in the label (the dry run and
      the `dev: →` line), on the native examples' `go run` generator
      too (a compile; the spec was silent on it: recorded for the
      review), `--uncapped` a common flag of every command; the four
      wrappers as pure planners (`planLint`, `planSqlc`, `planVisual`,
      `planAuditSheets`: R-C3's mappings and their refusals), the
      registry's four entries (verify x3, generate x1), the menu's flag
      line and one sentence, help_test's list. PIN (`cap_test.go`,
      `delegates_test.go`): the merge table (fourteen environments),
      the removal and the override against a real child, the cap
      present in a real child (`gomaxprocs=4 goflags=-p=4`) and gone
      under `--uncapped`, the label byte-pinned through main
      (`GOFLAGS=-p=4 GOMAXPROCS=4 just testf . ./internal/db`;
      `just testf . ./internal/db` under `--uncapped`; each wrapper's
      dry run naming its recipe), the wrappers' refusals. The package:
      56 tests green, four runs; the gate `just testf '.'
      ./cmd/devtool/...` green (`13-gate-testf-devtool.log`); the
      oracles through `just dev` in `05-devtool-oracles.log`.
- [x] 3. THE CODE REVIEW (GLM, routine infrastructure under the
      owner's ruling 1; the justfile is the gate: the reviewer reads
      DONE (2026-12-03; the GLM review under ruling 1,
      `_work/briefs/code-review-compile-slot.round1.md`): APPROVED; no
      leak, deadlock or nested take (every call site mapped; the exported
      0 load-bearing: the M1 mutant red on the never-nests pin); the pin
      deterministic with four mutants red; the cap, `--uncapped`, the
      label and the dry run verified through the built devtool; the four
      mappings exact; one VERBATIM-TRIVIAL fold (help.go's column
      `%-10s` to `%-12s`), applied by the master at the landing (A8).
      the script against every recipe it wraps for a nested take).
- [x] 4. THE MASTER LANDS (strict pathspec); the committed tree
      re-checked; the lane skills' wording updated (the wrappers now
      exist); AGENTS.md:20-22 ("`just lint`, `just sqlc`, `just visual`
      and `just audit-sheets` stay direct until the devtool wraps
      them") rewritten too, and the lane-worker skill's export line
      (SKILL.md:24-26) notes that `dev` now sets the caps itself; the
      DONE (2026-12-03, the master: 13 files by pathspec on the working
      tree; `just build`, `just vet`; `just dev test '.' ./cmd/devtool/...`
      `ok 4.7s` and the pin `ok 3.3s`, both through the new slot ("took
      slot 1 of 2"); the vocabulary gate green; the lane skills and
      AGENTS.md reworded to the wrappers; archived after).
      change archived.
