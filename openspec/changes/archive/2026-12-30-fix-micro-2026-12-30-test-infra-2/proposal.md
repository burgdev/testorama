# Proposal: fix-micro-2026-12-30-test-infra-2

A SMALL change (A20) of Dec 30 in the micro's form (A13's spec-as-list),
the test-infrastructure class: tests and one workflow comment, no pixel moves
(the diff under `web/src` is empty). One spec-as-list, one lane that also
implements, one fresh-context review (the spec verdict, then the code), one
landing. Base: `main` at `05ae312c`.

Sources: QUEUE's TEST lines of Dec 29 and 30 (the list-keys J7 review's
correction; the settings floors' archive ledger), the fix-touch-floors-settings
lot 3 re-check's queue lines and lot 2's re-check (the pair's stamp), and
`fix-small-2026-12-30-ci-shard-and-hit`'s queued line: split the touch-floors
file before it grows.

## The spec-as-list

### 1. The touch floors run in two files

`touch-floors.e2e.ts` grew to 538 cells (about 35 minutes on one worker, the
floor of every shard count). It is split by section, the cells moved by line
range, never retyped:

- `touch-floors.e2e.ts`: the app's screens outside Settings and Preferences
  (213 cells: the J1 J2 sweep, the rail's space button, J4 to J7, the History
  row, D1 at 1440);
- `touch-floors-settings.e2e.ts`: the Settings and Preferences floors, lots 1
  to 5 (325 cells: the sweep over their views, K*, D1, E);
- `touchFloors.ts`: the shared half, exported: the fixture (`seedFixture`,
  seeding the whole world idempotently in each file's own `beforeAll`, so
  either file stands alone on a shard), the measure (`readControls`), the owed
  lists (`OWED`, `OWED_SIDEWAYS`), `PINS`'s type, the views' type, `keep`,
  `sweepCell` (the sweep cell's body, declared by both files).

**The pin:** no cell is lost. Playwright's own listing of the base file and of
the two files after the split names the same 538 cells, title for title
(`playwright test --list`; the base listed through a copy of the file at
`05ae312c`). `grep -c "test("` per file: the base 84 lines; after 30 and 53,
plus 2 in the helper that are `RegExp.test`, not cells; the one declaration
the sum gains is the sweep's `test(`J1 J2 @pair …`)`, which each file now
writes for its own views where the base wrote it once for all.

**The shard deal, re-read.** CI's `journeys` matrix stays at seven, whole
files each (`ci-release`, unchanged): at seven, `touch-floors-settings.e2e.ts`
(325 cells) stands alone on shard 6 and `touch-floors.e2e.ts` (213) shares
shard 7 with five small files (260 cells); at six each shares a shard with
five other files. The two files ran 17.7 and 26.1 minutes side by side on one
box (`just journey-shards 2`). `scripts/journey-shards.sh` deals whole files
largest first by bytes and changes nothing: its header names no file. The
matrix comment in `ci.yaml` says the deal as it now stands.

**The pin:** the two files green on two shards, 325 + 213 = 538 passed; the
deal read with `playwright test --list --shard=i/7` under CI's own file
filter; `actionlint` on the workflow.

### 2. The sweep reads a filterable picker

The lot 3 re-check's queue line: `readControls` read no filterable picker. The
Spaces pickers' own field lies over their whole selection, so the picker was
dropped as "covered" by a child, and a point the field answered was not the
picker's. Now the picker's own field is a part of it: no cover, and its points
are the picker's.

**The pin:** three PINS entries in `touch-floors-settings.e2e.ts`, read by the
J1 J2 cells (`sweepCell`) at 390 and 820: a space card's picker, the
Ungrouped bucket's picker (`set-spaces`) and the move area's picker
(`set-spaces-move`), each painted 28 tall; a pin that reads nothing reds J3.

**The mutants, each red on the four cells `J1 J2 @pair set-spaces` and
`set-spaces-move` at 390 and 820 (light):**
- M1: `part` dropped from the cover test: the three pins read nothing, J3 red;
- M2: `part` dropped from the walk's `own`: each picker answers 16x17 of its
  box, J1 red ("under the floor and on nobody's list").

### 3. The E1 offers shots mask the build stamp

The lot 2 re-check's queue line: the four E1 offers shots (`offers-*`, 1024 and
1180, light and dark) carry the rail's build stamp unmasked, so a pair's sums
differ by the stamp alone. The recipe masks it as lot 3's D1 does: the stamp
text is written over before the shot (`maskStamp`, the same selectors as the
D1 cells: About's version line and the rail's foot).

**The pin:** the four cells green under `TOR_TF_PAIRS`, the manifest holding
the four shots with their sha256; the rail's foot reads the mask's word in
the kept shots.

### 4. The refused-filter cell waits for the letters

The list-keys J7 review's TEST line: `ds-defects-look.e2e.ts`'s P9 cell presses
`j` then `x` after a blur with no wait; dropped letters would pass it (the
refusal leaves no rows, so live letters select nothing either). The cell now
waits for the bar to rest first (`filterAtRest`, moved from `list-keys.e2e.ts`
into `helpers.ts`, shared). `journey-battery`'s requirement is MODIFIED: the
wait is owed after a blur as after a Tab walk.

**The pin:** P9 at 1440 (light and dark) and 390 (light), and list-keys J7's
four cells that use the helper, green. No mutant reds P9 alone: its
assertion holds whether the letters are dropped or live (the refusal
leaves no row to select); the wait is the requirement's, read in the cell
(`filterAtRest` before the two presses), and J7's cells are the ones that
red without it.

## What does not change

No product file, no pixel, no route, no migration, no shard count, no
standing `ci-release` or `journey-battery` shards wording. The diff under
`web/src` is empty, so no UI review is owed (A18).
