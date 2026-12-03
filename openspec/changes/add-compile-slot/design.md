# Design: add-compile-slot

## 1. The readings (2026-12-03)

- Load 52 on 20 logical cores with five lanes in compile-heavy gates;
  the box reset at 14:45 and 16:18.
- The race battery already takes a machine-wide slot
  (`~/.tmp-ci/testorama-race-slot.{1,2}`, `flock -n`): the shape to copy.
- The devtool delegates to the just recipes (`cmd/devtool/delegates.go`)
  and prints `--quiet` tails or `--json` results.

## 2. Rulings

R-C1. THE SLOT. Two slot files under `$TMPDIR` (the justfile's),
`testorama-compile-slot.1` and `.2`. A wrapper `_compile-slot <cmd>`
tries slot 1 then slot 2 with `flock -n`; both taken: it waits on slot 1
with `flock` (blocking, in order) and prints one line naming the wait.
`testf`, `lint`'s script run, `build` and `_web-build` run inside it.
`TESTORAMA_COMPILE_SLOTS=0` turns it off (the quiet window's battery,
CI). The slot never nests: a recipe already inside the slot calls its
children with the variable set to 0.

R-C2. THE CAP IN THE DEVTOOL. `dev <cmd>` exports `GOFLAGS=-p=4` and
`GOMAXPROCS=4` for the delegated recipe unless the caller set them;
`--uncapped` restores the full width (the master's quiet window). `just
testf`, `just build` and the battery recipes are untouched.

R-C3. THE WRAPPERS. `dev lint` (the fresh-cache gate),
`dev sqlc [diff]`, `dev visual <what>`, `dev audit-sheets ...`: each a
delegate to its just recipe with the devtool's common flags; `dev help`
lists them under `verify` and `generate`.

R-C4. THE PIN. `cmd/devtool`'s tests: the slot wrapper holds at most two
(a scratch recipe taking the slot twice succeeds, the third waits: a
shell test in `justfile`'s test form or a Go test invoking the wrapper);
the cap's exports present and overridable; each wrapper delegates to
the right recipe (`--dry-run` names it).

## 3. Out of scope

The race battery's own arithmetic (`fix-race-battery-shape`), the
lint gate's fresh cache (`fix-lint-gate-fresh-cache`, landed).
