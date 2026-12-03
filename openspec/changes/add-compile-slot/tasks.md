# Tasks: add-compile-slot

The zones: `justfile` (the `_compile-slot` wrapper and its four call
sites), `cmd/devtool/` (the cap, the four wrappers, `help.go`, the
tests). Nothing else.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD (fresh context; it rules the
      slot's semantics under contention and CI, the cap's placement in
      the devtool against the battery, the wrappers' names).
- [ ] 1. THE SLOT (zone: `justfile`): `_compile-slot`, the four call
      sites, the opt-out. RED FIRST: three concurrent takers of a
      scratch recipe show the third waiting (recorded); GREEN after.
- [ ] 2. THE CAP AND THE WRAPPERS (zone: `cmd/devtool`): the exports
      with `--uncapped`; `dev lint`, `dev sqlc`, `dev visual`, `dev
      audit-sheets`; the help lines; the tests (R-C4).
- [ ] 3. THE CODE REVIEW (GLM, routine infrastructure under the
      owner's ruling 1; the justfile is the gate: the reviewer reads
      the wrapper against every recipe it wraps for a nested take).
- [ ] 4. THE MASTER LANDS (strict pathspec); the committed tree
      re-checked; the lane skills' wording updated (the wrappers now
      exist); the change archived.
