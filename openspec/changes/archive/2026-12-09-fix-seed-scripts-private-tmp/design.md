# Design: fix-seed-scripts-private-tmp

Basis: the master's brief (quoted whole in the proposal), read against
HEAD `e040ccaf`: `web/scripts/demo-seed.sh` (`post`, `create_testrun`,
`seed_lane`, `attach_screenshot`, the error-panel block, the milestone
block), `web/tests/journey/seed-journey.sh` (`create_testrun`,
`scale_seed`, the eight fixture blocks, the settings PUT, the defect
POST), `scripts/demo-triage-repair.sh`; the justfile (`export TMPDIR`,
the journey recipes, the seeds' call sites); `scripts/` as a whole (the
`grep -rn '/tmp/'` the brief names, widened to every `mktemp`); the main
spec's `journey-battery` ("The journey recipe owns its scratch state",
"The scale family states its precondition") and `test-harness` ("A
fixture's build directory is removed on every exit path"); the house
pattern for script pins (`cmd/devtool/compile_slot_test.go`,
`web_workers_test.go`); the ledger (`openspec/FOLLOWUPS.md`: "Two
smaller leaks in the journey's own scripts"; the picker a11y lane's
"HAZARD FOUND, QUEUED AS `fix-seed-scripts-private-tmp`").

## 1. The finding, read in the code

THE CHANNEL. A seed learns a created testrun's id from ONE place: the
response capture. In `demo-seed.sh`, `post()` runs curl with `-o
/tmp/seed-resp.json`; `create_testrun` reads the id back with python and
writes it to `/tmp/seed-id`; `seed_lane` cats it and addresses
`.../testruns/$lid/results` and `/finish`; the error-panel block does
the same with `ERR_ID`; the milestone block reads `M_OPEN` and `M_REL`
from the same capture. In `seed-journey.sh`, `create_testrun` reads the
id from `/tmp/journey-resp.json` and echoes it; the charts, html, v3h
and xss uploads, the settings PUT and the defect POST capture into the
same file for their status and their failure head.

THE COLLISION. The names are fixed and machine-wide: every lane on the
box writes the same inode. Two lanes seeding two scratch servers at
once: each curl truncates and rewrites the file; the python read that
follows a create returns whichever curl wrote last. The id then travels
to the WRONG server: a results upload, a finish or a milestone
assignment to a foreign id (a 404 at best, a run of the other server at
worst), and `post` discards every status, so the seed says "seeded"
over a step that did not land. The ledger's timeline: the lane's seeds
at 19:37 and 20:32, the files changed at 20:26 from another lane; the
lane escaped over a private tmpfs (`unshare -Urm`). A visual cell
captured against such a scratch server shows the drift: an error panel
without its trace, a milestone column unassigned, a screenshot chip
missing.

THE CLASS IS THREE NAMES WIDE, NOT TWO. The same audit finds
`scripts/demo-triage-repair.sh` writing `/tmp/triage-repair-pattern.json`
and reading it back in the very next command (`curl -d @file`): two
lanes repairing two demo servers at once can PUT the other's generated
pattern. The window is two commands, not a python start-up; the fix is
three lines of the same shape (section 4, row 10).

## 2. The ruling: one run directory, removed on every exit path

THE DIRECTORY. Each script makes ONE directory for the run, right after
its `set -euo pipefail` and its variable block (in `seed-journey.sh`,
before `scale_seed` can run: `--scale` is the first thing the script
dispatches):

    SEED_PARENT="${TMPDIR:-$HOME/.tmp-ci}"
    mkdir -p "$SEED_PARENT"
    SEED_TMP=$(mktemp -d "$SEED_PARENT/<script-name>.XXXXXX")
    trap 'rm -rf "$SEED_TMP"' EXIT

The parent is the brief's: `${TMPDIR:-$HOME/.tmp-ci}`. Under just the
file's `export TMPDIR` is `$HOME/.tmp-ci` for every recipe (the /home
law: the root fs sits under a ~90% disk cap and go test's default /tmp
usage trips it); by hand, TMPDIR is often unset and a bare `mktemp -d`
would go to `/tmp` anyway. The fallback keeps a by-hand run on /home
too. `mkdir -p` because `mktemp -d` fails on an absent parent (the
justfile's recipes do the same before their own). The template carries
the script's own name (`demo-seed.XXXXXX`, `journey-seed.XXXXXX`,
`demo-triage-repair.XXXXXX`): a directory that somehow stays names its
origin, the `stress-run.XXXXXX` precedent.

THE TRAP. `trap ... EXIT` is the one trap: bash runs the EXIT trap on a
normal end, on the exit `set -e` takes after a failed command, on an
explicit `exit N` (from a function included: `scale_seed`'s exits), and
before it dies of an untrapped fatal signal (INT, TERM, HUP: bash's
`termsig_handler` runs the exit trap, then re-raises the signal; QUIT is
not one of them — bash IGNORES SIGQUIT in every mode, and a QUIT to the
group ends the run as a failed command instead, through the curl that
died of it; both probed, 5.1.16).
SIGKILL excepted: nothing can trap it, and the named template is what
a swept directory then says. Traps are reset in subshells, so the
command substitutions `post` and the uploads run in never remove the
directory early; the top-level shell removes it once. A TERM or a HUP
that arrives while a foreground child (a curl, or the subshell a command
substitution runs it in) runs is taken AT ONCE: the exit trap runs, the
shell dies, and the child is ORPHANED (bash 5.1.16 probed). An INT is
DEFERRED to that child's end, trapped or not (a terminal's Ctrl-C reaches
the group, so the curl dies of it and the shell acts at once;
`stress-run.sh`'s TRAPPED shape defers the same way). An INT to the
script's pid ALONE does not reach the curl: through a plain foreground
command the shell discards it once that command ends well, and through a
command substitution — `post`, the uploads — the shell ends the run after
the substitution's child ends, trap run, exit 130 (bash 5.1.16,
the code review's probe). An orphan's
write lands nowhere — its file is unlinked or its
directory gone — but the orphan is the hazard: the pin sends TERM to
the process GROUP (section 5), which ends the curl with the shell.

THE RULING ON A FAILED REMOVAL. `rm -rf` in the trap prints its own
error, and under the scripts' `set -e` a failing command in the EXIT trap
fails the seed: exit 1 on every exit path (a normal end, `exit N`, a
failed command, a function's exit); only a death by signal keeps its
128+sig (bash 5.1.16, the code review's probe; without `set -e`, or with
`|| true` in the trap, the code stays the run's). A directory that stays
is said and fails the seed, never masked — the Go fixtures' law ("a
failed removal SHALL fail the run") holds for a seed in effect. The run
cannot bring it about by itself: every file is the run's own, under the
run's own directories; it takes an outside cause, and then the lane sees
it.

## 3. The files, by symbol

In `demo-seed.sh` (Z1): `post()` captures into `$SEED_TMP/resp.json`;
`create_testrun` reads it and writes `$SEED_TMP/id`; `seed_lane` and
the error-panel block read `$SEED_TMP/id`; the error-panel body is
`$SEED_TMP/err-lane.json`; `attach_screenshot` makes its upload
directory with `mktemp -d "$SEED_TMP/shot.XXXXXX"`, captures into
`$SEED_TMP/resp.json` and keeps its `rm -rf` after the upload; the
milestone block reads `M_OPEN` and `M_REL` from `$SEED_TMP/resp.json`.

In `seed-journey.sh` (Z2): `create_testrun` captures into
`$SEED_TMP/resp.json`; `scale_seed`'s list is `mktemp
"$SEED_TMP/missing.XXXXXX"` (it was `mktemp "${TMPDIR:-/tmp}/scale-seed.XXXXXX"`,
already unique); the charts, html, hide, v3, v3l3, v3h, xss#1 and xss#2
blocks make their upload directory with `mktemp -d
"$SEED_TMP/fixture.XXXXXX"` and keep their `rm -rf`; the multipart
curls, the settings PUT and the defect POST capture into
`$SEED_TMP/resp.json`.

In `scripts/demo-triage-repair.sh` (Z3): the run directory after
`set -euo pipefail`; the pattern file is `$SEED_TMP/pattern.json`.

NOTHING ELSE MOVES. `create_testrun` in `demo-seed.sh` keeps its file
contract (the proposal's Deferred names it); the say lines, the request
order, the idempotence and the exit codes stay; `mktemp -d` stays
`mktemp -d` at the sites that already had it (anchored, so the one trap
covers an interrupt between a directory's creation and its `rm -rf`).

## 4. The audit: every `/tmp/` site, its verdict

The brief's `grep -rn '/tmp/'` over the four trees, widened to every
`mktemp` (a bare template is a `/tmp` site under another spelling).
Rows 1 to 7 and 10 change; 8 and 9 have nothing to change; 11 to 17
stay, each with its reason.

| # | Site | Verdict |
|---|------|---------|
| 1 | `/tmp/seed-resp.json` — `demo-seed.sh`: `post()`, `create_testrun`, `attach_screenshot`, `M_OPEN`, `M_REL` | FIX: `$SEED_TMP/resp.json` |
| 2 | `/tmp/seed-id` — `demo-seed.sh`: `create_testrun` writes; `seed_lane`, the error-panel block read | FIX: `$SEED_TMP/id` |
| 3 | `/tmp/err-lane.json` — `demo-seed.sh`: the error-panel block | FIX: `$SEED_TMP/err-lane.json` |
| 4 | `mktemp -d` — `demo-seed.sh`: `attach_screenshot` | unique by `mktemp`, never shared; ANCHORED under the run directory (the trap covers it) |
| 5 | `/tmp/journey-resp.json` — `seed-journey.sh`: `create_testrun`, the charts/html/v3h/xss uploads, the settings PUT, the defect POST | FIX: `$SEED_TMP/resp.json` |
| 6 | `mktemp "${TMPDIR:-/tmp}/scale-seed.XXXXXX"` — `seed-journey.sh`: `scale_seed`'s list | unique; ANCHORED under the run directory |
| 7 | `mktemp -d`, eight sites — `seed-journey.sh`: the fixture blocks | unique; ANCHORED under the run directory |
| 8 | none — `web/tests/journey/*.ts`, `*.mjs`, `helpers.ts`, `playwright.config.ts` | nothing: no `/tmp` literal, no `mktemp`; Playwright's output directory is the config's own, under `web/` |
| 9 | none — the justfile's journey recipes (`_journey-serve`, `journey`, `_journey-stop`, `journey-clean`, `scale`) | nothing: their scratch is `.journey/`, the recipe's own (`journey-battery`'s "owns its scratch state"); the file's one `/tmp` is the comment stating the law; `export TMPDIR` is what the seeds inherit |
| 10 | `/tmp/triage-repair-pattern.json` — `scripts/demo-triage-repair.sh` | FIX: the same shape, `$SEED_TMP/pattern.json` (the audit's one addition beyond the two seeds) |
| 11 | `mktemp "$tmp/$name.XXXXXX"`, `tmp="${TMPDIR:-/tmp}"` — `scripts/stress-run.sh` | STAYS: unique by `mktemp` under TMPDIR (`ci-release`'s own words for the rig) |
| 12 | `${TESTORAMA_COMPILE_SLOT_DIR:-${TMPDIR:-/tmp}}` — `scripts/compile-slot.sh` | STAYS BY DESIGN: the slot files are shared, one directory for every worktree of the machine IS the cap (`add-compile-slot`, R-C1); the file is never removed by design (a deleted file gives the next opener a new inode) |
| 13 | `mktemp -d` + `trap 'rm -rf "$TMP"' EXIT` — `scripts/check-design-zones.sh` | STAYS: unique, removed by its own EXIT trap — already this change's shape |
| 14 | `mktemp "$tmp/lint-directives.XXXXXX"` — `scripts/lint-directives.sh` | STAYS: unique by `mktemp` under TMPDIR |
| 15 | `mktemp --suffix=.zip` (a RETURN trap), `mktemp` (an EXIT trap) — `scripts/testo.sh` | STAYS: unique, trapped |
| 16 | `tmp=$(mktemp); trap 'rm -f "$tmp"' EXIT` — the justfile's release recipe | STAYS: unique, trapped (outside the journey recipes; listed for completeness) |
| 17 | `export TMPDIR="$HOME/.tmp-ci"` — the justfile's `dogfood-test`, `dogfood-loop` | not a path: the law |

Outside the audited trees (named, not fixed): `Dockerfile.srv`'s
`/tmp/srv-overlay.json` (inside the build container's own filesystem:
private by construction); `/tmp/` strings in test data and tests
(`srv_test.go`, the `tui` opener tests, `importfmt` testdata: data, not
scratch); `examples/compose/zitadel-postgres/sso-setup.sh`'s
`/tmp/api.out` (the proposal's Deferred).

## 5. The pin, and the mutants that red it

THE VEHICLE. One Go test in `cmd/devtool` (Z4, `seed_scratch_test.go`),
the house pattern: `compile_slot_test.go` and `web_workers_test.go` run
their shell scripts DIRECTLY, never through just (the justfile exports
TMPDIR, and the real `~/.tmp-ci` belongs to real lanes). The pin runs
each seed through `bash` with a `t.TempDir()` as its `TMPDIR`: ONE for
the two runs of an L1 pair — the production shape, every lane's
`$HOME/.tmp-ci` under the justfile's one `export TMPDIR` — so that a
fixed name under `$TMPDIR` collides under the test as it does on the
box; one per run in L2 and L3, so "nothing remains" is exact (the
triage repair is read as text alone, L4: it runs the built `DEMO_BIN`).
A scratch SQLite file as `DEMO_DB` (the repair step's `UPDATE testruns`
needs the table), the working directory another temp dir (no `.demo`
exists: the guard passes), and two stub servers (`net/http/httptest`):
the demo seed's `DEMO_BASE` on one, the journey seed's base as its
ARGUMENT — it reads no `DEMO_BASE`, and its default (`TOR_JOURNEY_BASE`,
else `http://127.0.0.1:8891`) is a lane's journey server, never left to
it. Without `bash`, `curl` or `python3` it skips, naming the missing one.
Bounds are generous against a loaded box and never a timing assertion
of their own: the facts are the servers' records and the directories.

THE STUB. One handler per server with a tag (`a`, `b`): `POST
.../testruns` mints `run-<tag>-<n>` (201, the raw view), records it as
minted, and records every later path that names an id
(`.../testruns/<id>/results`, `/finish`, `/milestone`) as addressed;
`.../milestones` mints `ms-<tag>-<n>`; the remaining routes answer what
the seeds read (healthz, the empty lists, the settings PUT, the defect
POST, a results body carrying the uploaded `*-result.json` name).
Multipart bodies are drained.

THE RENDEZVOUS (the two-at-once leg). Both stubs share a rendezvous per
create index: a create is answered only once BOTH runs' create of that
index has arrived (or a generous bound passed, so a run that died does
not hang its twin). On the fixed paths this makes the collision
certain up to a python start-up: both curls write the one file within
milliseconds and both reads follow, so the file's final content is one
server's id for both seeds; with nine paired creates per script the
odds of every pair escaping are nil, and under the fix no file is
shared at all.

| Leg | Pins | The mutant that reds it |
|-----|------|-------------------------|
| L1 | two runs of each seed at once, distinct servers, ONE `TMPDIR` for the pair, every create answered to both together: each run exits 0; every testrun id a server is addressed with is one it minted, and none is empty; no id is addressed on both servers; the journey seed's `seeded (<id>)` lines name only its own server's ids; no `demo-seed.*` / `journey-seed.*` directory remains under the pair's `TMPDIR` (the normal end's removal) | the fixed capture name back (`/tmp/seed-resp.json`, `/tmp/journey-resp.json`), or a fixed name under `$TMPDIR` (`$TMPDIR/resp.json`: the justfile's lanes share one, and L4's `/tmp/` literal cannot see it): a foreign or empty id on a server's record, or a seed's early exit on a foreign or mixed file (the milestone block's read meets the other lane's upload body) |
| L2 | a run sent TERM to its process group while a results upload is held by the stub: the run ends within a bound and no `<script-name>.*` directory remains under its `TMPDIR` | the EXIT trap dropped: the directory stays, named |
| L3 | a run against an unreachable server (the demo seed's `DEMO_BASE`, the journey seed's base argument, on a closed port: the health check's explicit `exit 1`), and a run dead on a failed command under `set -e` (`demo-seed.sh`: a `DEMO_DB` without the `testruns` table, the repair step's python; `seed-journey.sh`: a 500 on `journey-hide#1`'s results upload — the first through `post_results` and its `curl -sf`; the two multipart uploads before it check their status and say FAILED, they do not die): each exits non-zero, no directory remains | a fallible step placed between the `mktemp` and the trap, or the trap dropped: the directory stays, named |
| L4 | the three scripts read as text: no line contains `/tmp/` | a `/tmp/` literal written back: the line is named |

L1's oracle is the brief's "each response file holds only its own
server's ids": the capture is the one channel an id reaches a seed
through, and the id a seed addresses IS the id it read. L1 is run per
script (two `demo-seed.sh` runs against servers a and b; two
`seed-journey.sh` runs likewise) since a lane collides with its own
script's twin. `demo-triage-repair.sh` is pinned by L4 alone: its
window is two adjacent commands, and the brief's finding never
involved it; its fix rides the ruling.

THE RECORD. The lane logs each mutant restored and red (A9): L1's two
captures back; one fixed name under `$TMPDIR` back; the trap dropped;
one `/tmp/` literal back. A reviewer re-runs them on the shared caches.

## 6. Zones, the landing order, docs

Z1 `web/scripts/demo-seed.sh`; Z2 `web/tests/journey/seed-journey.sh`;
Z3 `scripts/demo-triage-repair.sh`; Z4 `cmd/devtool/seed_scratch_test.go`.
No shared file: the justfile is read, not edited; no spec block moves.
Two changes open at HEAD (`fix-counts-bar-raw-key`,
`fix-live-label-contrast`), neither in Z1 to Z4; no parked lane touches
them. The landing order is free; one commit.

DOCS. Each script's header gains one paragraph naming its run directory
and the why (the finding in one sentence, the law in one;
the finding named without a `/tmp/` literal — L4 reads the comments too). No
`DEVELOPMENT.md` line: nothing a developer does changes.

## 7. The review tiers and the gates

Routine infrastructure (the pipeline law): the spec reviewed by opus
before implementation; a fresh-context code review by GLM after; no UI
review (no web surface). The web gates at the landing run by the letter
of the rule (`web/` is touched by two shell scripts) and read nothing
new. The lane's gates: `dev test SeedScratch ./cmd/devtool` (focused),
`dev build`, `dev check` as the devtool allows it without installing,
`openspec validate fix-seed-scripts-private-tmp --strict`, the
vocabulary gate, `dev typos`, `dev lint` once at the end.
