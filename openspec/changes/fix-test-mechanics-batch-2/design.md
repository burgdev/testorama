# Design — fix-test-mechanics-batch-2

The batch law (A16, the master's statement, carried): "LIKE ITEMS
BATCH INTO ONE CHANGE: one proposal, one spec with a section per item,
one implementation lane, one code review; NO UI REVIEW because the
batch moves no pixel under web/src (its proof at the landing: an empty
diff under web/src unless an item names a product file, which then
RETURNS to the queue instead)."

One lane, one code review (GLM, the routine tier, by mutation), one
landing by strict pathspec; the proof is an EMPTY `git diff` under
`web/src`. Every number below is a measure on the tree — the spec's
first tip `5eb7e29d` or the landed tip `c63c1f01`, named where it
matters; the logs under `~/.tmp-ci/tmb2-spec-logs/`, per item in tasks 0.

## 1. The asks, absorbed and returned

| # | the ask (the dispatch's words) | absorbed | returned |
|---|---|---|---|
| 1 | twenty-two unrecorded post-law fixed waits, each recorded per the journey law with its fact | 28 sites, three journeys | 116 sites in 24 other files |
| 2 | the pattern spec's queue-merge cell reads its toast after one flush | 4 cells, one file | nothing |
| 3 | the void awaits, an await on no promise | 72 sites in 27 files (`attachmentBack.spec.ts`'s four taken, by the master's ruling) | 19 sites in the narrow-tier batch's five files |
| 4 | the seven regex-over-text rows re-cut to the rule's parse | 7 rows | 17 rows in the same file |
| 5 | the dialog exit-timer leaker fixed by class, a pin that reds on a leak | 6 spec files, one helper | `milestones.spec.ts` (the narrow-tier batch's zone) |
| 6 | O1 the closing guard's pin; O2 the sheet's mount-open companion | 2 cells | the guard's second coding (redundant) |
| 7 | the registry settle poll: a recorded wait per the law | 1 helper | nothing |
| 8 | the Tier-3 gate's red: the two-seeds-at-once test, measured (the master's finding, A16) | the stub's route and three cells; the seed tail's honest read | the three load-class server tests (by name; the next server-red batch's) |

THE ZONES AND THE PRECONDITION. `web/tests/**` alone, with ONE named
exception for the master's ruling: item 8's
`cmd/devtool/seed_scratch_test.go`, a Go TEST file (no product code;
the no-pixel proof extends to every non-test Go file). THIS BATCH OPENS
ONLY AFTER `fix-narrow-tier-overflow` HAS CLOSED: its landing
(`376f0bda`) re-pinned `attachmentBack.spec.ts` outside its own zone,
and this batch takes that file's four void awaits (the master's ruling:
one owner at a time, by order). Item 8 touches no file of that batch
and may open ahead of it, from this spec, as the gate's red. No product
file is edited.

## 2. The measures on the tip

1. **The waits.** By blame of every `waitForTimeout` against the law's
   landing (`b3739be7`): the three journeys hold 28 post-law sites —
   ds-defects-look 11, ds-runs-narrow 15, mobileDefectsComments 2 (its
   other two predate the law). The ledger's 22 at `dfc94a2d` plus the
   phone tier batch's six (`1a6bd85e`: the touch-hover pair's cells,
   whose approved spec says "at rest" and records no wait by name).
   Tree-wide at the landed tip 159 mentions in 32 journey files: 15
   pre-law, 144 post-law in 27 files (116 in the 24 others). The cells
   are green on a clean seed (33, 26, 2 passed; the registry row-name
   journey 8): debt, not reds.
2. **The toast reads.** `defectsPattern.spec.ts` reads a toast once
   and unwaited in FOUR cells: three through the ACTIVE Pinia after one
   flush (the describe `merge affordances`' queue cell, the atomic
   merge cell, the wildcard cell), one through the mount's own store
   after one flush (the save-and-clear cell's second toast). A 500 ms
   held-back publication reds all four (4 failed, 16 passed); a 0 or
   5 ms hold reds two (the queue cell's worker is busy 240 ms past the
   push, so a short hold lands inside its one flush).
3. **The void awaits.** By the checker over `web/tests` at the landed
   tip (every `await` whose operand's type is `void`, of about 16,900
   awaits): 84 in 28 files — 53 on the journey fixture `clean` (a
   synchronous assertion), 14 on `router.back`/`forward`/`go`, 10 on
   `$emit`, 4 on `a.click()`, one on a `forEach` over un-awaited
   updates, one on `setDetailTab`, one further in a unit spec. Seven
   more await a value that is no promise in four files (five sync mount
   helpers, one `dispatchEvent`, and `ds-nav-zen.e2e.ts`'s `await
   appReady` — the readiness function awaited, never called). Total
   91 in 32 files (85 in 29 at the first tip: the narrow-tier landing
   added six); 19 sit in five files of the narrow-tier batch and RETURN
   with their owner (design 8). The absorbed 72 in 27 files stand,
   `attachmentBack.spec.ts`'s four among them.
4. **The regex rows.** `STEPS_TO_SECONDARY` holds seven
   `[file, RegExp]` rows, each `expect(src(file)).toMatch(re)` over the
   whole SFC. The rule `.badge` of `LinkTypesEditor.vue` moved under
   `@media (pointer: coarse)`: the row stays GREEN (29 passed) while
   the fine-pointer site loses its step; the token swapped: RED (1
   failed, 28 passed). The pin is honest to the token, blind to the
   rule's place. The file carries 17 more rule-shaped regular
   expressions beside the seven (the micro's 24).
5. **The leaker.** AT THE CELL (`milestoneSources.spec.ts`, the cell
   "toggles enabled, edits, deletes with a consequence-first confirm"):
   after the confirm and one flush, one layer on the stack, the dialog
   carrying `.tor-dlg-closing`, the wrapper mounted; the cell never
   unmounts; the afterEach wipes the body; at `afterAll` the layer is
   still there. THE TEARDOWN SYMPTOM (`document is not defined` in
   `popInternal`) did not reproduce on the quiet box (19 isolated runs
   and a ten-point tail sweep): the fork is ended before a pending
   timer fires unless it falls due in the exit window. THE CLASS, by a
   runtime probe over the whole unit suite (323 files, 5,220 cells,
   green), RE-READ BY THE REVIEW: 24 CELLS IN 7 FILES leave a layer
   their cell never popped, 13 with an exit timer still armed; 84
   cells in 7 files start on an inherited layer. The lane's first count
   (29, 8, 18) was ITS PROBE's ARTIFACT: it read in `afterEach`, which
   runs BEFORE `onTestFinished`, and so counted `reportV3List.spec.ts`'s
   five cells, whose fifteen mounts unmount there (no layer reaches
   that file's next cell). The six absorbed files: 20 cells, 10 timers
   (per file in tasks 0.5); `milestones.spec.ts`: 4 cells, 3 timers
   (returned).
6. **O1 and O2.** The reviewer's O1 cell (after P8) is GREEN on the
   tip. The guard dropped from `reReadShift`: O1 ALONE reds ("expected
   '-92px 0' to be ''"; 65 passed). The guard dropped from
   `watchShiftAgain`: 66 passed — redundant on every road the cells
   reach. O2's cell (S1's body, mounted open; the leave's end a fact)
   is GREEN; the open watcher's `immediate` dropped: O2 ALONE reds (the
   mount-open road pushed no layer; 6 passed); the landing dropped:
   S1, S2 and O2 red.
7. **The settle.** On a clean server the growth sequences read
   [216, 0] (flat, 1440), [273, 35, 0] (grouped by status, 1440), [233,
   0] and [479, 0] at 390. THE HOLD POINT, in the reviewer's replay
   shape (a 400 px batch injected SYNCHRONOUSLY inside the poll, at its
   first closed read: event-driven, no clock race): the tip's settle
   reds at the poll at 8.0 s (gaps 164, 0); the growth inside the poll
   is green in about 1.9 s, gaps 164, 0, 320, 0, 0 (flat) and 163, 0,
   320, 0, 0 (grouped), two growths; a world no growth closes (the
   list's box pinned at 200 px) reds at the bound (8.0 s, ten growths,
   the gap 571 throughout). THE LANE'S OWN REPLAY OF THE CONVERTED
   SETTLE WAS A FALSE GREEN (its batch never fired on that road); its
   0.5 s and 1.1 s are retired.
8. **The gate's red** (`cmd/devtool`'s
   `TestSeedScratchTwoRunsAtOnceShareNoFile`, reproduced through the
   devtool at the landed tip: FAIL in 36.8 s; both journey-seed legs
   exit 1 at 34.9 s). ITS TWO SERVERS ARE HTTP STUBS (`startSeedStub`):
   no triage matcher, no registry and no load of the product runs in
   it. The stub has no route for the triage queue: each stub met 24
   unknown reads of `GET .../triage/queue` (eight rounds of three) and
   answered 200 `{"data":{}}` — the test's own law: "the stub met a
   request it has no route for: extend seedStub". THE TAIL, verbatim,
   against a stand-in per world: a stable total green in 4.1 s (three
   reads); the quiet waves (3, 9, 10) green in 8.1 s; a moving total
   red at 32.6 s (24 reads, "never settled"); THE STUB'S OWN ANSWER red
   at 33.3 s with the SAME message (24 empty reads: no `page.total`,
   printed as nothing, `|| true` swallowing it); two tails at once,
   33.3 s each — the doubling adds nothing. The margin was never
   reached by a readable total; the matcher never ran. The test landed
   Dec 09, the tail Dec 10 (the first batch's item 4b); no battery ran
   between.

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
moved), and the "holds" assertions follow it; in mobileDefectsComments the `clear` boxes
are read INSIDE that poll (on the tip they are captured at the instant
of the scroll, before the sleep that was meant to serve them), and a
sheet with no scroller skips the wait. (b) A HOVER'S TRANSITION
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
same file makes at its other site. The 19 sites of the narrow-tier
batch's five files RETURN, their owner named in design 8.

### 3.4 Item 4 — the rule's parse

The seven rows re-cut through the reader the day's micro landed in the
same file (`styleRules`, `commaMembers`, `declarations`): exactly one
rule AT THE BASE (`under === ''`) whose comma members include the
selector, declaring `color: var(--color-text-secondary)` (and, for
`.quiet-toggle`, `background: var(--color-control-bg)`). Each cell
keeps its title and its S-C3 citation; the table's rows carry a
selector and the declarations, never a regular expression. The
seventeen other rows of the class RETURN (design 8).

### 3.5 Item 5 — the class, the helper, the pin, two traps

THE FIX BY CLASS is `1a382af1`'s shape through ONE shared helper under
`web/tests/helpers/` (its name the implementer's): a mount that
records every wrapper it returns, and an afterEach that unmounts them
all. The SIX measured leaker files adopt it (`torFilter`,
`torFilterPicker`, `settingsImport`, `defectCompareGroups`,
`overlayFocus`, `milestoneSources`), each keeping its own body wipe.
`reportV3List.spec.ts` is NO leaker (its fifteen mounts unmount in
`onTestFinished`) and is not adopted. THE PIN lives in the same
afterEach: once the tracked wrappers are unmounted, `openLayers()` is
EMPTY — a wrapper a cell left untracked with a layer open or closing
reds THERE, at its own cell, naming it. TWO TRAPS, RULED: (i) the
helper SKIPS a wrapper already unmounted (five of the six files unmount
some in their cells; Vue 3.5 warns on a second unmount); (ii) it DRAINS
the stack in a `finally` after its red, so a leak reds at its own cell
ALONE and the cells after it are judged on their own (an un-drained
layer cascades false reds into every later cell). The helper's unmount
is itself pinned: an open tracked layer reds the assertion when the
unmount is dropped. `milestones.spec.ts` (four cells, three timers) is
the narrow-tier batch's Z7 and RETURNS.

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

### 3.8 Item 8 — the stub's route, the tail's honest read

By the measure (design 2.8) this is a TEST question, in two seats —
not the product's matcher, which never runs in that test, and not the
margin law, which no readable total ever reached. (a) THE STUB:
`seedStub` gains the triage queue's route (`GET .../triage/queue`),
answering `page.total` from a count the STUB controls; the pair test's
journey legs then settle, and the test's own law ("extend seedStub")
is met. (b) THE TAIL (`seed-journey.sh`): a read that yields no total
is its own fact, never "not settled yet". The tail names what it read
(the HTTP status, or an answer with no `page.total`) and reds AT ONCE
on the first unreadable read — by the tail the server has answered
dozens of the seed's own calls, so a queue it cannot answer is no boot
race — while a total that MOVES keeps the margin the first batch ruled
and its message names the totals it read. THE PINS live in the Go
test, the integration test of the seed scripts, which already runs
them against stubs: P8-a the stable route (the pair test green:
today's red gone, its legs about 5 s); P8-b a never-settling route
(the count rises on every read): the tail exhausts its margin and
reds naming the totals — the pin the master named (it costs the
margin, about 33 s, unless the implementer paces it through a knob
whose default is the ruled margin); P8-c an unreadable route (the
stub's answer today): the tail reds at once, naming the route. No
product file moves; the Tier-3 gate's red closes with the landing.

## 4. The deltas' basis (three letters move)

- `test-strategy` "The tiers and what each may depend on": the window
  law names the regular expression over the file's text as the same
  class (item 4's false green is its proof); one scenario ("The text
  still carries the rule").
- `test-strategy` "A cell restores what it stubs": a mounted wrapper
  that bears a layer owner is owed what a stub is, its registered
  cleanups run (item 5); one scenario ("A wrapper outlives its cell
  with a close in flight"), corrected in the fix round: the leak reds
  at its cell ALONE (the layer drained once named) and a wrapper the
  cell already unmounted is no leak.
- `journey-battery` "A journey waits on a stable fact": this batch's
  three journeys named beside the first batch's two, the remainder
  ledgered with its count in the change's record (never a number in
  the law's letter); a scroll the journey brings about itself waited
  on the same way (item 7); one scenario ("The journey brings the
  scroll about itself").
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
| 3c | the 70 plain drops: the `await` gone, each file whole green | the checker's count under the touched files: 91 less the 19 returned, to zero (a measure in the lane's log, no cell owed) |
| 4 | the seven rows: one base rule, its comma members, its declaration | the rule moved under a media prelude: the OLD row green (measured), the new reds "at the base"; the token swapped: both red (measured); the text left in a comment, the live rule changed: the old green, the new red; a compound qualifier added to the selector: the old green, the new red |
| 5 | the helper's afterEach: `openLayers()` empty after the unmounts, in six files | an untracked wrapper with the ask confirmed at the cell's end: red at THAT cell alone (the layer drained after it); the helper's unmount dropped: an open tracked layer reds it; the assertion dropped: silent again (the tip); the skip of an already-unmounted wrapper dropped: Vue's warning in the file's output |
| 6a | O1: no re-read under the exit fade (the translate stays, no rect read) | the guard dropped from `reReadShift`: O1 alone reds, "expected '-92px 0' to be ''" (measured) |
| 6b | O2: the mount-open road's layer, frame, focus; the close and the leave | the watcher's `immediate` dropped: O2 ALONE reds (measured); the landing dropped: S1, S2 and O2 red (measured) |
| 7 | the settle: the gap closed across two reads, grown inside the poll | a world no growth closes (the list's box pinned at 200 px): red at the bound naming the gap and the growths (measured: 8.0 s, ten growths); the 400 px batch injected synchronously at the poll's first closed read: the OLD settle reds at 8.0 s (measured), the new green in about 1.9 s with the gap 320 read and a second growth (measured); the growth removed from the poll: red in every world |
| 8 | the stub's route (P8-a: the pair test green); the tail (P8-b: a moving total reds at the margin, naming the totals; P8-c: an unreadable total reds at once, naming the route) | the route dropped from the stub: P8-a reds as today (24 unknown reads, both legs "never settled"); the tail's early red dropped: P8-c reds only at the margin's end, the false "never settled"; the tail's poll deleted: P8-b passes a moving total (red at the pin) |

## 6. Hazards

- **The counts moved since the ledger wrote** (items 1, 3): the spec
  absorbs what it measured at the landed tip; the implementer
  re-measures at its base and RETURNS any further site (A16).
- **A conversion can hide a wait** (items 1, 3, 7): a dropped sleep or
  tick that carried a fact becomes that fact's wait; a conversion that
  makes a cell pass where the tip's could not is a finding, never a
  fold. The hold points above are the law's own oracle.
- **The leak pin's order** (item 5): `afterEach` runs BEFORE
  `onTestFinished` (the runner's own order) — a spec that unmounts
  there is no leaker and is not adopted; the base re-probe (task 5.0)
  registers its OWN `onTestFinished` in a `beforeEach`, which the stack
  order runs after the cell's own. The teardown symptom is load-shaped
  (not reproduced here; the pin reds before any teardown, so its proof
  needs no battery). The whole-suite probe was this lane's accidental
  whole-suite run (a path error in its own script): one run, green.
- **The poll that grows** (item 7): a world that grows forever is
  bounded by the clock alone (8 s), as the first batch ruled.
- **Item 8's zone** (a Go test file outside the brief's zone letter):
  the master's ruling at the review; refused, the item returns WHOLE
  to its own change with this measure (the tail's half alone cannot
  green the gate). The Tier-3 gate is red by this test, and the item
  stands on no narrow-tier file: it may open ahead of the batch.
- **O1's helper set** (item 6): the cell uses the P6/P7/P8 describe's
  local `fakeResizeObserver` and `stubBounded`; it lands inside that
  describe, never in a new file. No code line number is cited anywhere
  (A4): the measure's numbers are the lane's logs', named in tasks 0.

## 7. The lane's gates and proofs

- **The precondition**: the lane opens only after the narrow-tier
  batch has closed (design 1); item 8 may open ahead, alone.
- **The no-pixel proof (A18)**: `git diff <base>..<tip> -- web/src` is
  empty and no non-test Go file moves; the UI review is owed none.
- **Focused cells**: every touched unit file whole (vitest by hand,
  `--maxWorkers` passed); the FOURTEEN touched journey files on a
  clean seed, one worker, against a server started in the background,
  its pid recorded, stopped by `scripts/stop-recorded-pid.sh`; item
  8's Go test through the devtool (`dev test
  TestSeedScratchTwoRunsAtOnceShareNoFile ./cmd/devtool`).
- **The named mutants**: each red at its cell's message, applied in
  the lane's clone and restored; item 7's replay records the 320 gap
  and the extra growth observed.
- **The gates**: `openspec validate fix-test-mechanics-batch-2
  --strict`; the vocabulary; `dev typos` at the recorded count 2;
  `dev lint` once, at the end.

## 8. The returned items (the master's queue; none absorbed)

1. The tree's other post-law fixed waits: 116 sites in 24 journey
   files at the landed tip (recorded or not unverified) — the ledger's
   next `fix-journey-fixed-waits` sweep.
2. The 19 void awaits of the narrow-tier batch's five files
   (`milestone-picker-keyboard-model` 10, `entityIdPrefixOnFill` 6,
   `detectors-id-column` 1, `report-attachments-sheet` 1,
   `filterGroupsEditor.spec.ts` 1). OWNER, BY NAME: the narrow-tier
   batch's fix round — the lane holding the five files until that
   change closes; this return is the ledger line it reads. What it
   leaves returns to the next void-awaits micro (A13); this batch's
   base re-measure (task 3.1) catches any further site.
3. The 17 other rule-shaped regular expressions of
   `auditFixCluster2.spec.ts` (the micro's 24 with the seven): that
   file's second sweep, with item 4's false-green shape as its
   before-red.
4. The leaker class's seventh file, `milestones.spec.ts` (four cells,
   three with an exit timer armed): the narrow-tier batch's zone; its
   owner, that batch's fix round, or the helper's adoption once that
   change closes.
5. The closing guard's second coding (`watchShiftAgain`'s): redundant
   on every measured road; a product file decides whether it stays.
6. The teardown symptom under the battery (item 5): the battery is its
   only oracle; the pin makes it red at its cell before any teardown.
7. The three load-class server tests, BY NAME, to the next server-red
   batch (each green alone, red under the battery's parallel shards;
   the ledger's 17:09 and 18:08 beats):
   `TestRemoteImportIdentityExecutorDerived` (the remote import's
   fixed minute; green alone in 0.87 s),
   `TestTriageMuteExpiryAutoLifts` (the mute's visibility wait; 0.60
   s), `TestTrackerWebhookFloodGuardE2E` (the flood guard's window;
   1.37 s) — their waits per the load contract; Go server tests, a
   load class, not a test mechanic of the web tree.
8. The lens's TS 80007 hints on files this change does not touch (the
   narrow-tier batch's among them) and the checker's wider net (seven
   awaits on a union holding a promise: real waits): not this class or
   not this zone.
