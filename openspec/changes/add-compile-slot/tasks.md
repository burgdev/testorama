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
- [ ] 1. THE SLOT (zones: `scripts/compile-slot.sh`, `justfile`): the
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
- [ ] 2. THE CAP AND THE WRAPPERS (zone: `cmd/devtool`): the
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
- [ ] 3. THE CODE REVIEW (GLM, routine infrastructure under the
      owner's ruling 1; the justfile is the gate: the reviewer reads
      the script against every recipe it wraps for a nested take).
- [ ] 4. THE MASTER LANDS (strict pathspec); the committed tree
      re-checked; the lane skills' wording updated (the wrappers now
      exist); AGENTS.md:20-22 ("`just lint`, `just sqlc`, `just visual`
      and `just audit-sheets` stay direct until the devtool wraps
      them") rewritten too, and the lane-worker skill's export line
      (SKILL.md:24-26) notes that `dev` now sets the caps itself; the
      change archived.
