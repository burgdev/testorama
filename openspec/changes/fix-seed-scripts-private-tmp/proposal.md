# Fix the seed scripts' bare /tmp scratch: one private directory per run, removed on every exit path

## Why

THE MASTER'S BRIEF, verbatim: "SPEC ONLY for an infrastructure fix
(routine; Testorama; load the `lane-worker` skill; the worktree
`/home/tobias/.paseo/worktrees/1wyrlnju/hapless-chipmunk` READ-ONLY).
YOUR OWN CLONE: `git clone
/home/tobias/.paseo/worktrees/1wyrlnju/hapless-chipmunk
$HOME/.tmp-ci/seed-spec && cd $HOME/.tmp-ci/seed-spec && git checkout -B
seed-spec`. No install, build or tests: write
`openspec/changes/fix-seed-scripts-private-tmp/` ONLY (proposal, design
of 400 lines or fewer, tasks, the spec delta: an ADDED requirement in the
capability that governs the journey seed and the demo seed (find it in
`openspec/specs/`: test strategy, developer experience or the shell; if
none fits say so and pick the nearest); MODIFIED blocks only if cut from
the CURRENT main spec); `openspec validate
fix-seed-scripts-private-tmp --strict` 0; the vocabulary gate 0; typos;
commit as the bot. THE FINDING (the picker a11y lane, 2026-12-08,
ledgered): `web/scripts/demo-seed.sh` and
`web/tests/journey/seed-journey.sh` write fixed, machine-wide files
`/tmp/seed-resp.json` and `/tmp/journey-resp.json`; two lanes seeding at
once can read each other's ids (observed: a lane's seeds at 19:37 and
20:32 while the files changed at 20:26 from another lane; the lane
worked around it over a private tmpfs with `unshare -Urm`); the likely
cause of the visual cells' seed drift. THE FIX: each run uses its own
private temporary directory (`mktemp -d` under `${TMPDIR:-$HOME/.tmp-ci}`,
removed on exit incl. traps); audit EVERY fixed /tmp path in
`web/scripts/`, `web/tests/journey/`, the justfile's journey recipes and
`scripts/` (`grep -rn '/tmp/'`): each named with its fix or its reason
to stay; no behaviour change otherwise. Pins: a unit or shell test that
runs two seeds concurrently with distinct servers and asserts each
response file holds only its own server's ids (red on the fixed paths,
green after); symbols, not line numbers; A4."

THE MECHANISM (design 1). `demo-seed.sh` captures EVERY response of its
`post()` in `/tmp/seed-resp.json`; `create_testrun` reads the created
testrun's id back from that file and stores it in `/tmp/seed-id`;
`seed_lane` and the error-panel block read the id from there and address
their server with it. `seed-journey.sh` does the same in
`/tmp/journey-resp.json` (`create_testrun`, every multipart upload, the
settings PUT, the defect POST). The names are fixed and machine-wide:
two lanes seeding two scratch servers at once truncate and rewrite each
other's capture, and the python read that follows a create can return
the OTHER lane's id, which is then addressed on the wrong server (a
results upload to a foreign id, a finish, a milestone assignment: each
answers 404 or lands on a run of the other server, and the seed
discards the status: `post`'s callers, and `-sf` on the milestone
assignment). The ledgered observation (`openspec/FOLLOWUPS.md`, the
picker a11y lane's record): the lane's seeds ran at 19:37 and 20:32
while the two files changed at 20:26 from another lane; the lane ran its
seeds over a private tmpfs (`unshare -Urm`) to escape it. The earlier
ledger line ("Two smaller leaks in the journey's own scripts") had
already filed `seed-journey.sh`'s bare `/tmp/journey-resp.json` under
"the bare `/tmp` names the lane hygiene law forbids". The visual cells'
seed drift is the likely consequence: a cell captured against a scratch
server whose error panel, screenshot or milestone step was silently
posted to a foreign id.

THE CAPABILITY (the brief's question, answered). No capability is named
developer experience or the shell. `test-strategy` governs the tiers and
their oracles; `test-harness` governs the Go fixtures' own directories
("A fixture's build directory is removed on every exit path");
`journey-battery` governs the recipe's scratch ("The journey recipe owns
its scratch state" is the requirement that already rules the journey
seed and the demo seed's guard, and "The scale family states its
precondition" rules its seeding). THE NEAREST, PICKED: `journey-battery`,
one requirement ADDED beside them. No MODIFIED block: nothing in the
current main spec moves.

## What Changes

- **One run directory per run.** `demo-seed.sh`,
  `seed-journey.sh` and `scripts/demo-triage-repair.sh` (the audit's one
  addition beyond the two seeds: the same class, design 4) make one
  directory with `mktemp -d` under `${TMPDIR:-$HOME/.tmp-ci}` (the
  parent created when absent) and remove it in an EXIT trap: a normal
  end, a failed command, an explicit `exit` and an interrupt (INT, TERM,
  HUP) all remove it (design 2).
- **Every scratch file lives under it, by symbol** (design 3). In
  `demo-seed.sh`: `post()`'s capture, `create_testrun`'s id, the
  error-panel block's body, `attach_screenshot`'s upload files. In
  `seed-journey.sh`: `create_testrun`'s and the uploads' capture,
  `scale_seed`'s list, the eight fixture blocks' upload files. In
  `demo-triage-repair.sh`: the pattern file. The `mktemp` directories
  that were already unique are anchored under the run directory so one
  trap covers them.
- **The audit** (design 4): every `/tmp/` literal in `web/scripts/`,
  `web/tests/journey/`, the justfile's journey recipes and `scripts/`
  is named with its fix or its reason to stay. Four fixed names move
  (three in `demo-seed.sh`, one in `seed-journey.sh`); a fifth outside
  the two seeds moves by the same ruling (`demo-triage-repair.sh`);
  the unique-by-`mktemp` sites stay, private already (the compile
  slot's files are shared by design); the justfile's journey recipes
  carry none.
- **The pins** (design 5): one Go test in `cmd/devtool` (the house
  pattern: `compile_slot_test.go` and `web_workers_test.go` run shell
  scripts directly) with four legs: two runs of each seed at once against
  two stub servers that answer each create to both together, the servers'
  records the oracle; an interrupted run and a failed run leave no
  directory under the `TMPDIR` they were given; a source pin reds on a
  `/tmp/` literal in the three scripts. Each leg's mutant is named.
- **No behaviour change otherwise.** The same requests in the same order,
  the same lines said, the same exit codes, the same idempotence; the
  justfile, the recipes and the journey specs are untouched. Not
  breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `journey-battery`: ADDED requirement "The seed scripts keep their
  scratch private to the run" (three scenarios: two seeds at once; an
  interrupted or failed run; a fixed path restored). ADDED, not MODIFIED:
  the main spec's "The journey recipe owns its scratch state" rules the
  recipe's `.journey/` directory and the seed's guard; the scripts' own
  temporary files were never specified, and the ledger's finding is the
  gap. No existing block changes.

## Impact

- **Code (by symbol; four zones, design 6):** Z1 `web/scripts/demo-seed.sh`
  (`post`, `create_testrun`, `seed_lane`, `attach_screenshot`, the
  error-panel block, the milestone block's `M_OPEN`/`M_REL`); Z2
  `web/tests/journey/seed-journey.sh` (`create_testrun`, `scale_seed`'s
  list, the charts, html, hide, v3, v3l3, v3h and xss fixture blocks, the
  settings PUT, the defect POST); Z3 `scripts/demo-triage-repair.sh`
  (the pattern file); Z4 the pin, `cmd/devtool/seed_scratch_test.go`
  (the implementer may name it otherwise inside the package).
- **Pins and mutants (design 5):** four legs; the mutants that red them
  named per leg (the fixed names back; the trap dropped; a `/tmp/`
  literal back).
- **Callers:** `_web-demo-seed`, `_docs-screenshots`, `_journey-serve`
  and `scale` call the seeds through `bash` and read only their exit
  code and their lines; both stay as they are.
- **Docs:** the three scripts' header comments gain one paragraph each
  (the run directory and the why). `DEVELOPMENT.md` needs no line:
  nothing a developer does changes, and the `TMPDIR` law is already the
  justfile's first lines.
- **Web surfaces:** none. `web/` is touched by two shell scripts alone;
  the token lint and the LAW specs run at the landing by the letter of
  the rule and read nothing new.
- **The order:** none. At HEAD `a62b6323` two changes are open
  (`fix-counts-bar-raw-key`, `fix-live-label-contrast`; the latter reads
  the demo seed's live lanes and edits no script), and no file of Z1 to
  Z4 is touched by them or by a parked lane.

## Deferred

- **`examples/compose/zitadel-postgres/sso-setup.sh` writes a bare
  `/tmp/api.out`** (three sites: the capture of a status answer, read
  back as the body). The same class, outside the brief's audited
  directories: a one-operator setup script against one Zitadel, where two
  runs at once are not a lane's shape. Named for the ledger, not fixed
  here; the fix is this change's shape in three lines when it is taken.
- **The justfile's other recipes carry fixed names under the shared
  `$TMPDIR`** (`srv-overlay.json`, `cover-rest.out`, `cover-total.out`,
  `osv-npm.json`, `pnpm-licenses.json`, the `gendocs/` and
  `security-logs/` directories, the last `rm -rf`'d at the start of
  `just security`): the same class under the file's one `export TMPDIR`,
  every lane's `$HOME/.tmp-ci`; outside the brief's audited trees (the
  journey recipes). Some sit behind a machine-wide slot or lock already;
  each to be ruled when taken. Named for the ledger, not fixed here.
- **`demo-seed.sh`'s guard sits above its shebang.** The owner-data guard
  (its comment and the `GUARD_DIR` block, landed `cb63b51d`, 2026-11-20)
  precedes `#!/usr/bin/env bash`: executed directly the file has no shebang
  on its first line, and every caller runs it through `bash
  web/scripts/...` (the justfile's three sites), which is why nothing
  broke. Not this change's ("no behaviour change otherwise"): a micro item
  (A13) that moves the guard below `set -euo pipefail`, or rules it
  deliberate.
- **`create_testrun` in `demo-seed.sh` hands the id over through a file**
  (`/tmp/seed-id`, after this change the run directory's `id`) where
  `seed-journey.sh`'s echoes it. A refactor of the function's contract,
  not a leak once the file is private; left as it is, named so the next
  seed work finds it.
