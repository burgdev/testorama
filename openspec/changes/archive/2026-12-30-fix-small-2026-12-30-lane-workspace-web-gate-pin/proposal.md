# Proposal: fix-small-2026-12-30-lane-workspace-web-gate-pin

The SMALL class (A20): one lane, the spec and the code in one record, the
code review alone (an empty diff under `web/src`; no pixel, no route and no
behaviour moves, so no UI review is owed, A18).

## Why

Main's CI is red since `c9b1b82a` (the lane-workspaces-workz lot 2 landing;
the two lines came with `1fae597f`): `cmd/devtool`'s
`TestEveryWebBuildAndCheckGoesThroughTheGate` (`web_gate_test.go`) fails on
two lines of `scripts/lane-workspace.sh`:

- `holds_type_check`: `for pkg in typescript vue-tsc; do` — the loop head.
  Its body reads each package's `package.json` for the installed version,
  the read `scripts/web-types-seed.sh` makes for the seed's key.
- `shared_install`: its refusal when `TESTORAMA_SHARED_WEB_MODULES` names
  an install that holds no type check — a message, which names the two
  packages a reader must find under it.

THE PIN's LAW (openspec improve-build-time, P14): every recipe or script
line that builds or checks the web app goes through the web gate
(`scripts/compile-slot.sh --web`). Its pattern `webCommand` counts a line
that carries the word `vue-tsc`, because a hand-run `vue-tsc` IS a type
check. Neither line runs the checker: one names the two packages a read
loops over, the other names them in prose.

Reproduced at the base `5c9d3c89`, a clean tree: `./devtool test .
./cmd/devtool` (the whole package) — one test red, three lines: the two
above, and the sites list, which counts `scripts/lane-workspace.sh` twice.
The lot's landing read ran its own `TestLaneWorkspace*` families; the
committed-tree battery caught it.

## What Changes

1. THE RULING IS (b), THE HOUSE's: the pin learns the two reads. The pin
   already exempts a READ of the installed type checker BY ITS EXACT FORM:
   `"$(version vue-tsc)"`, the seed's key, learned at improve-build-time
   (`6f1d214b`: that substitution alone runs no check) rather than by a
   rewrite of the seed script. The two new lines are the same read of the
   same two packages (`holds_type_check`'s own comment: their versions read
   as `scripts/web-types-seed.sh` reads them). So the pin's read exemption
   becomes one named list, `webReads`, each form with its reason:
   - `"$(version vue-tsc)"` — the seed script's key (as before);
   - `for pkg in typescript vue-tsc; do` — the loop head of
     `holds_type_check`: it names the two packages; its body reads each
     `package.json`;
   - `(typescript and vue-tsc under it)` — the refusal of
     `shared_install`: a message naming what the install must hold.

   A form is taken OUT of the line before `webCommand` reads it, and the
   rest of the line is read as before: a run beside a form is still a
   site. The list is an allowlist of FORMS, never of lines or of files,
   and stays this short.
2. NOTHING ELSE MOVES. `scripts/lane-workspace.sh` is untouched (its
   behaviour is lane-workspaces-workz's: a real directory holding a type
   check), and so are its pins (`TestLaneWorkspace*`), the patterns
   (`webCommand`, `webGated`) and the lawful sites (`want`): the two sites
   leave the list by no longer matching.

### Considered and declined

- (a) The version read through the devtool's own web subcommand: the
  devtool has none that reads a version (`dev web types` RUNS the check,
  under the web gate). A new subcommand is a new tooling surface, not the
  smallest lawful.
- (a) The check without the matched words: the loop head needs the two
  names to find their `package.json`, and any other spelling splits a word
  to dodge a grep. The refusal's message is the cure a reader follows
  (`ls <install>/vue-tsc`); dropping the name narrows a diagnostic to
  satisfy a source grep. Neither is "without lying".
- A `fail "` message class, beside the pin's `echo ` one: wider than the
  two sites — every script's `fail` would be the pin's, and `fail` is a
  function of each script, no builtin the pin can know.

## The cell and the mutants (A4)

- THE CELL: `./devtool test . ./cmd/devtool` — the whole devtool package,
  green (the pin lives there).
- THE MUTANT, the cure reverted: the two forms gone from `webReads` — the
  pin reds naming the two lines of `scripts/lane-workspace.sh`, and its
  sites count that script twice (the base's red).
- THE MUTANT, a run beside a read's form: a line of a script that carries
  a form AND runs the checker — the loop head made a one-liner that runs
  `vue-tsc`; a refusal made to carry `$(pnpm run check)` — the pin reds
  on that line.

## Returned

- THE LANDING-READ LESSON (the master's: the lander template, outside this
  lane's zone): a lot that touches `scripts/` or the justfile owes the
  devtool's WHOLE package at its landing read (`./devtool test .
  ./cmd/devtool`), for the tooling's source-reading pins live there and a
  lot's own families do not read them — lane-master's "every standing spec
  that pins a touched file" said it in general; lot 2's read named its
  `TestLaneWorkspace*` families alone.
