# Design — fix-test-mechanics-batch-2

The batch law (A16, the master's statement, carried): "LIKE ITEMS
BATCH INTO ONE CHANGE: one proposal, one spec with a section per item,
one implementation lane, one code review; NO UI REVIEW because the
batch moves no pixel under web/src (its proof at the landing: an empty
diff under web/src unless an item names a product file, which then
RETURNS to the queue instead)."

One lane, one code review (GLM, the routine tier, by mutation), one
landing by strict pathspec over `web/tests/**`; the proof is an EMPTY
`git diff` under `web/src`. Every number below is this lane's own
measure on the tip `5eb7e29d` (the logs under
`~/.tmp-ci/tmb2-spec-logs/`, named per item in tasks 0).

## 1. The asks, absorbed and returned

| # | the ask (the dispatch's words) | absorbed | returned |
|---|---|---|---|
| 1 | twenty-two unrecorded post-law fixed waits, each recorded per the journey law with its fact | 28 sites, three journeys | 109 sites in 23 other files |
| 2 | the pattern spec's queue-merge cell reads its toast after one flush | 4 cells, one file | nothing |
| 3 | the void awaits, an await on no promise | 72 sites in 27 files | 13 sites in the narrow-tier batch's two journey files |
| 4 | the seven regex-over-text rows re-cut to the rule's parse | 7 rows | 17 rows in the same file |
| 5 | the dialog exit-timer leaker fixed by class, a pin that reds on a leak | 7 spec files, one helper | `milestones.spec.ts` (the narrow-tier batch's zone) |
| 6 | O1 the closing guard's pin; O2 the sheet's mount-open companion | 2 cells | the guard's second coding (redundant) |
| 7 | the registry settle poll: a recorded wait per the law | 1 helper | nothing |

No file outside `web/tests/` moves; no product file is edited.

## 2. The measures on the tip

1. **The waits.** By blame of every `waitForTimeout` against the law's
   landing (`b3739be7`): the three journeys hold 28 post-law sites —
   ds-defects-look 11, ds-runs-narrow 15, mobileDefectsComments 2 (its
   other two predate the law). The ledger's 22 at `dfc94a2d` plus the
   phone tier batch's six (`1a6bd85e`: the touch-hover pair's cells,
   whose approved spec says "at rest" and records no wait by name).
   Tree-wide 152 mentions in 31 journey files: 15 pre-law, 137 post-law
   in 26 files. The cells are green on a clean seed (33, 26 and 2
   passed; the registry row-name journey 8): debt, not reds.
2. **The toast reads.** `defectsPattern.spec.ts` reads a toast once
   and unwaited in FOUR cells: three through the ACTIVE Pinia after one
   flush (the describe `merge affordances`' queue cell, the atomic
   merge cell, the wildcard cell), one through the mount's own store
   after one flush (the save-and-clear cell's second toast). A 500 ms
   held-back publication reds all four (4 failed, 16 passed); a 0 or
   5 ms hold reds two (the queue cell's worker is busy 240 ms past the
   push, so a short hold lands inside its one flush).
3. **The void awaits.** By the checker over `web/tests` (every `await`
   whose operand's type is `void`, of about 16,700 awaits): 78 in 25
   files —
   48 on the journey fixture `clean` (a synchronous assertion), 14 on
   `router.back`/`forward`/`go`, 10 on `$emit`, 4 on `a.click()`, one
   on a `forEach` over un-awaited updates, one on `setDetailTab`. Seven
   more await a value that is no promise in four files: five sync
   mount helpers, one `dispatchEvent`, and `ds-nav-zen.e2e.ts`'s
   `await appReady` — the readiness function awaited, never called.
   Total 85 in 29 files.
4. **The regex rows.** `STEPS_TO_SECONDARY` holds seven
   `[file, RegExp]` rows, each `expect(src(file)).toMatch(re)` over the
   whole SFC. The rule `.badge` of `LinkTypesEditor.vue` moved under
   `@media (pointer: coarse)`: the row stays GREEN (29 passed) while
   the fine-pointer site loses its step; the token swapped: RED (1
   failed, 28 passed). The pin is honest to the token, blind to the
   rule's place. The file carries 17 more rule-shaped regular
   expressions beside the seven (the micro's 24).
5. **The leaker.** AT THE CELL (`milestoneSources.spec.ts`, the
   describe's cell "toggles enabled, edits, deletes with a
   consequence-first confirm"): after the confirm and one flush, one
   layer on the stack, the dialog carrying `.tor-dlg-closing`, the
   wrapper mounted; the cell never unmounts; the afterEach wipes the
   body; at `afterAll` the layer is still there. THE TEARDOWN SYMPTOM
   (`document is not defined` in `popInternal`) did not reproduce on
   the quiet box: 19 isolated runs and a ten-point tail sweep (60 to
   160 ms) — the fork is ended before a pending timer fires unless it
   falls due in the exit window. THE CLASS, by a runtime probe (the
   stack's growth and the live exit timers per cell) over the whole
   unit suite (323 files, 5,220 cells; the suite green, 5,225 passed,
   1 skipped): 29 cells in 8 files end with a layer their cell never
   popped; 18 of them, in the same 8 files, end with an exit timer
   still armed; 84 cells in 7 files start on an inherited layer.
6. **O1 and O2.** The reviewer's O1 cell (after P8) is GREEN on the
   tip. The guard dropped from `reReadShift`: O1 ALONE reds ("expected
   '-92px 0' to be ''"; 65 passed). The guard dropped from
   `watchShiftAgain`: 66 passed — redundant on every road the cells
   reach. O2's cell (S1's body, mounted open; the leave's end a fact)
   is GREEN; the open watcher's `immediate` dropped: O2 ALONE reds (the
   mount-open road pushed no layer; 6 passed); the landing dropped:
   S1, S2 and O2 red.
7. **The settle.** On a clean server the growth sequences read
   [216, 0] (flat, 1440), [273, 35, 0] (grouped by status, 1440: the
   page grew 115 px after the first growth), [233, 0] and [479, 0] at
   390. THE HOLD POINT (the first batch's review probe: a 400 px batch
   landed after the loop): the tip's settle reds at the poll after
   7.4 s reading gap 320 (flat and grouped alike; the ledger's "polled
   for eight seconds and read a gap of 35"). The growth moved inside
   the poll: green in 0.5 s and 1.1 s under the same batch.

## 3. The rulings

### 3.1 Item 1 — each wait becomes its fact

Each of the 28 sites converts to ONE auto-retrying fact wait, the
first batch's own shape (item 2: a poll naming the fact, two reads
alike, the clock bounding the fact at the config's 8 s): no assertion
message moves, no timeout widened. The fact is the review's, by class:
(a) A SCROLL REACHED AND HELD (12: the eleven wheel sites of
ds-defects-look and the scroller's site of mobileDefectsComments): the
poll reads the scroll state until it differs from the pre-wheel read
and two consecutive reads are alike; where the assertion is that
something HOLDS (the page never moves, the strip never over-scrolls),
the fact waited on is its positive twin (the receiver under the pointer
moved), and the "holds" assertions follow it. (b) A HOVER'S TRANSITION
END (7: `cellNavRow`, `cellGalleryRow`, the saved row, the dimmed nav
row, the row at rest once the pointer leaves, and the mouse pair's
enter and leave): the poll reads the `:hover` state and the computed
colour the cell asserts, two reads alike. (c) AN OPEN STATE AT REST (5:
the live rows' parts present, the picker's rows after its presets land,
the option list after its re-query, the field list's rows after the
nav click, the sheet after its enter transition). (d) A TAP'S
EXPANSION AT REST (4: the touch pair's three holds and the mouse
pair's rest before the hover): the rows settled before, the
`aria-expanded` flip and the expansion's finished animations after.
A negative assertion never gets a sleep for its window.

### 3.2 Item 2 — the file's own landed shape

The four reads convert to the shape the save cell already uses:
`waitForFact` naming the toast, read through `toastsOf(wrapper)` (the
mount's OWN Pinia, never the active one). The expectations (kind,
text, action) do not move. The class is four cells because the measure
found four; a fifth would have returned.

### 3.3 Item 3 — an await on no promise is not a wait

Each absorbed `await` is dropped; no assertion moves. Where the
dropped tick was load-bearing (the cell reds without it), the site
converts to the fact it leaned on, never to another sleep. The
`forEach` over `setValue` callbacks becomes a real wait (each update
awaited). `ds-nav-zen.e2e.ts`'s `await appReady` becomes the call the
same file makes at its other site. The 13 `clean` sites of
`milestone-picker-keyboard-model.e2e.ts` and
`entityIdPrefixOnFill.e2e.ts` RETURN: both files are the narrow-tier
batch's journey zone.

### 3.4 Item 4 — the rule's parse

The seven rows re-cut through the reader the day's micro landed in the
same file (`styleRules`, `commaMembers`, `declarations`): exactly one
rule AT THE BASE (`under === ''`) whose comma members include the
selector, declaring `color: var(--color-text-secondary)` (and, for
`.quiet-toggle`, `background: var(--color-control-bg)`). Each cell
keeps its title and its S-C3 citation; the table's rows carry a
selector and the declarations, never a regular expression. The
seventeen other rows of the class RETURN (design 8).

### 3.5 Item 5 — the class, the helper, the pin

THE FIX BY CLASS is `1a382af1`'s shape through ONE shared helper under
`web/tests/helpers/` (its name the implementer's): a mount that
records every wrapper it returns, and an afterEach that unmounts them
all. The seven measured files adopt it (`torFilter`,
`torFilterPicker`, `settingsImport`, `reportV3List`,
`defectCompareGroups`, `overlayFocus`, `milestoneSources`); each keeps
its own body wipe. THE PIN lives in the same afterEach: once the
tracked wrappers are unmounted, `openLayers()` is EMPTY — a wrapper a
cell left untracked with a layer open or closing reds THERE, at its
own cell, naming it (never the next file after the teardown). The
helper's unmount is itself pinned: an open tracked layer reds the same
assertion when the unmount is dropped. `milestones.spec.ts` (four
leaking cells, three with a timer) is the narrow-tier batch's Z7 and
RETURNS.

### 3.6 Item 6 — the two roads, pinned

O1 lands after P8 in the describe "P6/P7/P8 (fix-popover-engine-retake,
item 4)", the reviewer's text as written (its helpers are the
describe's and the module's already); the law it pins is
design-system's own: "a close SHALL keep the shift through the exit
fade (the card fades where it stands)". The second coding of the guard
(`watchShiftAgain`'s) is REDUNDANT on every road the cells reach (its
mutant: 66 passed): recorded here, not pinned, not removed (a product
file). O2 lands after S3 in the landing describe: S1's body with the
host mounted `open` true (the `immediate` watcher's road — a
route-bound sheet), the layer pushed at the mount, the frame holding
focus, the root not, the close popping the layer at once and the leave
ended as a FACT (the frame gone, waited through `waitForFact`, never
the reviewer's 450 ms sleep).

### 3.7 Item 7 — the growth inside the poll

`everyRowInView` becomes ONE recorded fact wait: the poll reads the
gap; open, it grows the viewport by the gap plus the 80 px slack and
answers "not yet"; closed, it counts the closed read; it passes when
the gap is closed across two consecutive reads. The clock stays at the
config's 8 s and bounds the whole (the growths and the proof); a gap
that never closes reds AT THE POLL, its message naming the gap read
and the growths made. No assertion after it moves. The wait is
recorded here with its reason: a page may grow after any read (a late
batch, the layout's own response to the viewport), so no fixed number
of growths can precede the poll.

## 4. The deltas' basis (three letters move)

- `test-strategy` "The tiers and what each may depend on": the window
  law names the regular expression over the file's text as the same
  class (item 4's false green is its proof); one scenario ("The text
  still carries the rule").
- `test-strategy` "A cell restores what it stubs": a mounted wrapper
  that bears a layer owner is owed what a stub is (item 5); one
  scenario ("A wrapper outlives its cell with a close in flight").
- `journey-battery` "A journey waits on a stable fact": this batch's
  three journeys named beside the first batch's two, the remainder
  ledgered; a scroll the journey brings about itself waited on the
  same way (item 7); one scenario ("The journey brings the scroll
  about itself").
- "No oracle waits on a transient state" binds items 1 to 3 and 7 as
  it stands (a fixed number of flushes and an await on no promise are
  fixed delays by its own words): its letter does not move.

## 5. Every pin with its mutant

| # | the pin | reds under |
|---|---|---|
| 1a | the 12 scroll cells: the poll names the scroll that moved and held | a hold point defers the scroll past the old sleep: the OLD cell reds, the new is green; the poll deleted, red under the same hold; the scroll never published, red at the poll's message |
| 1b | the 7 hover cells: the hover state and the asserted colour, two reads alike | the transition held past the old 250 ms (a long transition through an init script): the OLD cell reds at its colour read, the new is green; the poll deleted, red likewise |
| 1c | the 5 open-at-rest cells: the rows, the presets, the list, the sheet at rest | the fact held back (the list's data delayed by a route): the OLD cell reds, the new green; the poll deleted, red |
| 1d | the 4 tap-at-rest cells: the rows settled, `aria-expanded`, the finished animations | the expansion's data held back: the OLD cell reds at `aria-expanded`, the new green; the poll deleted, red |
| 2 | the four cells: `waitForFact` names each toast through `toastsOf` | the publication removed: each reds naming its toast (the tip: 4 failed); held back 500 ms: the tip's four red (measured), the converted green; the wait deleted, red under the hold |
| 3a | the `forEach` cell: each update awaited | one checkbox's update held back: the OLD cell reds at "2 defects", the new green; the wait deleted, red |
| 3b | `ds-nav-zen.e2e.ts`: `appReady(page)` called | the dashboard grid's data held back: the tip's line reads early; if the preceding retrying expects already carry the wait and the tip cannot red, the lane RECORDS it: the call lands as a lie removed, the file green, the checker's count zero at the line |
| 3c | the 70 plain drops: the `await` gone, each file whole green | the checker's count under the touched files: 85 less the 13 returned, to zero (a measure in the lane's log, no cell owed) |
| 4 | the seven rows: one base rule, its comma members, its declaration | the rule moved under a media prelude: the OLD row green (measured), the new reds "at the base"; the token swapped: both red (measured); the text left in a comment, the live rule changed: the old green, the new red; a compound qualifier added to the selector: the old green, the new red |
| 5 | the helper's afterEach: `openLayers()` empty after the unmounts, in seven files | an untracked wrapper with the ask confirmed at the cell's end: red at THAT cell; the helper's unmount dropped: an open tracked layer reds it; the assertion dropped: silent again (the tip) |
| 6a | O1: no re-read under the exit fade (the translate stays, no rect read) | the guard dropped from `reReadShift`: O1 alone reds, "expected '-92px 0' to be ''" (measured) |
| 6b | O2: the mount-open road's layer, frame, focus; the close and the leave | the watcher's `immediate` dropped: O2 ALONE reds (measured); the landing dropped: S1, S2 and O2 red (measured) |
| 7 | the settle: the gap closed across two reads, grown inside the poll | a world no growth closes (the list's box pinned by an init script): red at the poll naming the gap and the growths; the 400 px batch after the first closed read: the OLD settle reds at 7.4 s (measured), the new green (measured); the growth removed from the poll: red in every world |

## 6. Hazards

- **The counts moved since the ledger wrote** (items 1, 2, 3): the
  spec absorbs what it measured; the implementer re-measures at the
  lane's base and RETURNS any further site (A16: never swell).
- **The conversions can hide a wait** (items 1, 3): a dropped sleep or
  tick that carried a fact becomes that fact's wait; a conversion that
  makes a cell pass where the tip's could not is a finding, never a
  fold. The hold points above are the law's own oracle.
- **The teardown symptom is load-shaped** (item 5): not reproduced
  here; the pin reds on the leak itself, before any teardown, so its
  proof needs no battery. The whole-suite probe was this lane's
  accidental whole-suite run (a path error in its own script): one
  run, green, its numbers used; no second.
- **The seven files' own afterEach order** (item 5): vitest runs after
  hooks in stack order; the helper's unmount works on a body the
  spec's own hook already wiped (a detached tree unmounts), and a
  wrapper the cell unmounted itself is unmounted again without an
  error (the implementer proves the files' output clean).
- **The poll that grows** (item 7): a world that grows forever is
  bounded by the clock alone (8 s), as the first batch ruled; no
  second bound is added.
- **O1's helper set** (item 6): the cell uses the P6/P7/P8 describe's
  local `fakeResizeObserver` and `stubBounded`; it lands inside that
  describe, never in a new file.
- **Line numbers**: none are cited for code; the measure's numbers are
  the lane's logs', named in tasks 0.

## 7. The lane's gates and proofs

- **The no-pixel proof**: `git diff <base>..<tip> -- web/src` is empty.
- **Focused cells**: every touched unit file whole (vitest by hand,
  `--maxWorkers` passed); the five journey files on a clean seed, one
  worker, against a server started in the background with its pid
  recorded and stopped by `scripts/stop-recorded-pid.sh`.
- **The named mutants**: each red at its cell's message, each applied
  in the lane's clone and restored (the review replays them).
- **The gates**: `openspec validate fix-test-mechanics-batch-2
  --strict`; the vocabulary; `dev typos` at the recorded count 2;
  `dev lint` once, at the end.
- **A18**: no pixel moves; the UI review is owed none (an empty diff
  under `web/src`).

## 8. The returned items (the master's queue; none absorbed)

1. The tree's other post-law fixed waits: 109 sites in 23 journey
   files at the tip (recorded or not unverified) — the ledger's next
   `fix-journey-fixed-waits` sweep.
2. The 13 void awaits of the narrow-tier batch's two journey files
   (`milestone-picker-keyboard-model` 9, `entityIdPrefixOnFill` 4).
3. The 17 other rule-shaped regular expressions of
   `auditFixCluster2.spec.ts` (the micro's 24 with the seven): that
   file's second sweep, with item 4's false-green shape as its before-red.
4. The leaker class's eighth file, `milestones.spec.ts` (four cells,
   three with an exit timer armed): the narrow-tier batch's zone; it
   adopts the helper after that change lands.
5. The closing guard's second coding (`watchShiftAgain`'s): redundant
   on every measured road; a product file decides whether it stays.
6. The teardown symptom under the battery (item 5): the battery is its
   only oracle; the pin makes it red at its cell before any teardown.
7. The lens's TS 80007 hints on files this change does not touch
   (`filterGroupsEditor.spec.ts`, `report-attachments-sheet.e2e.ts`,
   `entityIdPrefixOnFill.e2e.ts`: the narrow-tier batch's zone), and
   the checker's wider net (seven awaits on a union that holds a
   promise: real waits): not this class or not this zone; recorded,
   untouched.
