# Fix the test mechanics in one batch, the second: the post-law fixed waits in three journeys, the pattern spec's transient toast reads, the void awaits, the seven regex-over-text rows, the dialog exit-timer leaker by class, the popover batch's two unpinned roads, the registry settle's fixed growths and the Tier-3 two-seeds gate red (eight items, no pixel under web/src, no non-test Go file)

## Why

THE OWNER'S DIRECTIVE, verbatim (2026-12-10, carried from the first
batch's proposal; this is the second change under it):

> Yes, do the lane speed up changes. ... If possible combine issues
> into one proposal/spec. We need much better development speed with
> sinimilar quality and guard rails ..

THE BATCH LAW this change runs under (AGENTS.md's A16; the master's
statement, carried from `fix-test-mechanics-batch`, archived Dec 10):

> LIKE ITEMS BATCH INTO ONE CHANGE: one proposal, one spec with a
> section per item, one implementation lane, one code review; NO UI
> REVIEW because the batch moves no pixel under web/src (its proof at
> the landing: an empty diff under web/src unless an item names a
> product file, which then RETURNS to the queue instead).

THE QUEUE this batch empties, every line read: `openspec/FOLLOWUPS.md`
lines 27489 to 27496 (items 1 to 4: "TWENTY-TWO UNRECORDED POST-LAW
FIXED WAITS in three touched files ... QUEUED as the next
fix-journey-fixed-waits with their sites and facts in the review's
record"; "the pattern spec's queue-merge cell reads its toast after one
flush and redded under a held-back debounce"; "the void awaits at
thirty-nine sites"), line 29494 (the queue's head: "the next test batch
(the seven regex-over-text rows; the dialog wrapper leak by class; ...)"),
line 27445 with the first batch's item 5 (the registry settle poll under
load), and the popover batch's code review record
(`_work/briefs/code-review-fix-popover-engine-retake.prereview-glm54.md`,
"The master's call": O1 and O2).

EVERY ITEM IS MEASURED FIRST ON THE TIP `5eb7e29d` (the numbers in
design 2 are this lane's own, each with its log under
`~/.tmp-ci/tmb2-spec-logs/`). Where the tree moved since the ledger
wrote, the tip's number stands and the ledger's is restated beside it:
the batch absorbs what it measures, names what it returns.

## What Changes

One lane, one code review (GLM, the routine tier), no UI review, one
landing by strict pathspec. The items, in the dispatch's order:

- **1. the post-law fixed waits in three journeys** (absorbed WHOLE, at
  the tip's count): 28 sites, not the ledger's 22 — ds-defects-look
  eleven, ds-runs-narrow fifteen (the ledger's nine and the phone tier
  batch's six, whose approved spec records "at rest" and no wait by
  name), mobileDefectsComments two (its other two predate the law and
  stand grandfathered). Each converts to one auto-retrying fact wait,
  the first batch's own shape, on the fact its class names (a scroll
  reached and held; a hover's transition end; an open state at rest;
  a tap's expansion at rest). The tree's other post-law waits (116
  sites in 24 files at the landed tip) RETURN as the ledger's next sweep.
- **2. the pattern spec's transient toast reads** (absorbed WHOLE, at
  the tip's count): FOUR cells of `defectsPattern.spec.ts`, not the
  ledger's one — the queue-merge cell, the atomic-merge cell, the
  wildcard-sides cell (each reads the ACTIVE Pinia's toasts once, after
  one flush) and the clear-pattern cell's second toast (the mount's own
  store, after one flush). Each converts to the file's own landed shape
  (`waitForFact` through `toastsOf(wrapper)`); no expectation moves.
- **3. the void awaits** (absorbed at the landed tip's count; five
  narrow-tier files RETURN): 91 sites in 32 files, not the ledger's 39
  — 84 awaits whose operand's type is `void` and 7 more that await a
  value which is no promise; 19 of them sit in five files of the
  narrow-tier batch and return to its owner by name (design 8). The
  four sites of `attachmentBack.spec.ts`, which that batch's landing
  re-pinned outside its own zone, are TAKEN by this batch (the
  master's ruling) — and THIS BATCH OPENS ONLY AFTER THE NARROW-TIER
  BATCH HAS CLOSED (one owner at a time, by order). Every absorbed
  `await` goes; where
  the dropped tick carried a wait, the site converts to the fact it
  leaned on; one site is a missing call (a readiness function awaited,
  never called) and one a `forEach` over un-awaited updates.
- **4. the seven regex-over-text rows** (the seven absorbed; seventeen
  RETURN): `STEPS_TO_SECONDARY` in `auditFixCluster2.spec.ts` pins
  seven rules by a regular expression over each file's WHOLE text.
  Each re-cuts to the rule's parse through the reader the day's micro
  landed in the same file. The file's seventeen other rule-shaped
  regular expressions (the micro's 24 with these seven) return as that
  file's second sweep, carrying this change's false-green measure.
- **5. the dialog exit-timer leaker, by class** (six files absorbed;
  one RETURNS): the origin is `milestoneSources.spec.ts` (a cell
  confirms the ask, never unmounts its wrapper; the afterEach wipes
  the body alone; the exit timer fires past the environment). The
  class at the tip, RE-MEASURED by the review: 24 cells in 7 files
  leave a layer unpopped, 13 of them with an exit timer still armed
  (20 cells and 10 timers in the six files absorbed) — the lane's
  first count (29, 8, 18) was its probe's artifact (design 2.5). The
  fix by class is the earlier fix's shape (`1a382af1`: every wrapper
  tracked, every wrapper unmounted in an afterEach) through ONE shared
  helper, whose afterEach also PINS the leak: a layer still on the
  stack after the unmounts reds at its own cell ALONE (the helper
  skips a wrapper already unmounted, and drains the layer it names).
  `milestones.spec.ts` is the narrow-tier batch's zone and returns.
- **6. the popover batch's O1 and O2** (absorbed): O1, the closing
  guard ("no re-read while closing": ruled by that change's design 4
  and hazard 4, coded twice in `TorPopover.vue`, pinned by no cell) —
  the reviewer's cell lands after P8 and its mutant reds; O2, the
  sheet's mount-open road (the `immediate: true` watcher's), S1's
  companion cell, whose own mutant reds that cell alone.
- **7. the registry settle's fixed growths** (absorbed): the first
  batch widened the fact and its review deleted the progress guard;
  what stands is EIGHT growths and then one poll that cannot grow.
  A page that grows after the loop's last read leaves the poll
  reading an open gap until its clock ends (the ledger's red, the
  ledger's number). The growth moves INSIDE the poll: the wait is one
  recorded fact wait, the clock bounding the whole.
- **8. the Tier-3 gate's red: the two-seeds-at-once test** (absorbed,
  MEASURED; the master's finding of Dec 11, by A16):
  `TestSeedScratchTwoRunsAtOnceShareNoFile` (`cmd/devtool`) fails
  alone, twice, identically — and NOT the triage matcher under load:
  its two servers are HTTP stubs, and the stub has no route for the
  triage queue the journey seed's settled tail reads (the test's own
  law says "extend seedStub"); the tail's swallowed read is the second
  half. The item stands on two files, including `cmd/devtool/seed_scratch_test.go`
  (a Go TEST file, GRANTED into this batch's zones by the master's
  ruling), and on no narrow-tier file: it opens ahead, alone. The
  three load-class server tests the battery redded under its parallel
  shards RETURN by name to the next server-red batch.

**DELTAS** (three MODIFIED requirements, each cut from the current main
spec's own bytes; a change that codifies a law owes one):
`test-strategy` "The tiers and what each may depend on" (the window
law's letter names the regular expression over the file's text — the
class the first sweep missed; one scenario), `test-strategy` "A cell
restores what it stubs" (a mounted wrapper that bears a layer owner is
owed what a stub is, its registered cleanups run; a leak reds at its
cell alone; one scenario), `journey-battery` "A journey waits
on a stable fact" (this batch's three journeys named; a scroll the
journey brings about itself waited on the same way; one scenario).
"The tiers"' window law and "No oracle waits on a transient state"
already bind items 2 and 3 as they stand; their letter does not move.

**NO UI REVIEW**, by the batch law: the batch moves no pixel under
web/src. No item names a product file: item 5's fix is the helper and
the specs; item 6's pins are two cells in two spec files, the
primitives read and never edited; item 4's re-cut reads the seven
product files and edits none; item 8's Go file is a `_test.go` file
(test code: the proof extends to an empty diff under every non-test
Go file).

## Impact

- Zones: `web/tests/**` — FOURTEEN journey files (ds-defects-look,
  ds-runs-narrow, mobileDefectsComments, registry-row-name and item 3's
  ten: compare-matrix-contrast, ds-nav-zen, listbox-hosts-kind,
  markdownEditorDragFill, named-card-keyboard-walk, pluginRules,
  popover-engine, run-switcher-cursor-after-filter,
  run-switcher-row-semantics, saved-deep-link-annotation); the seed
  script `journey/seed-journey.sh` (item 8: its settled tail); the unit
  specs items 2 to 5 name (defectsPattern; auditFixCluster2; the six
  leaker specs; the sixteen unit files of item 3,
  `attachmentBack.spec.ts` among them by the master's ruling);
  `ui/TorPopover.spec.ts` and `ui/torSheet.spec.ts` (one cell added to
  each, no cell moved); one new helper under `web/tests/helpers/`; and,
  by item 8 alone, `cmd/devtool/seed_scratch_test.go` (the stub's
  triage route and its cells: a Go TEST file, no product code —
  GRANTED into this batch's zones by the master's ruling).
  OUTSIDE, read and never edited: every product file (the popover
  primitives `TorPopover.vue`, `TorSheet.vue`, `TorDialog.vue`,
  `layers.ts` among them), and the narrow-tier batch's files
  (`fix-narrow-tier-overflow`'s zone map: `milestoneCombobox.spec.ts`,
  `milestones.spec.ts`, `filterGroupsEditor.spec.ts`,
  `attachmentChipVerbs.spec.ts`, `ui/TorEntityId.spec.ts`,
  `statusContrast.spec.ts`; the journeys `milestone-picker-keyboard-model`,
  `entityIdPrefixOnFill`, `settings-filter-group-membership`,
  `report-attachments-sheet`, `ds-milestones-list`, `detectors-id-column`).
  THE PRECONDITION: this batch's lane opens only after
  `fix-narrow-tier-overflow` has closed (its landing `376f0bda`
  re-pinned `attachmentBack.spec.ts`; one owner at a time, by order);
  item 8 touches no file of that batch and may open ahead of it.
- The landing's proof: `git diff <base>..<landing> -- web/src` is EMPTY
  and no non-test Go file moves; the focused cells green (each touched
  unit file whole; the FOURTEEN journey files on a clean seed, one
  worker; item 8's Go test through the devtool); the named mutants red
  at their cells; the gates (validate strict, the vocabulary, typos at
  the recorded count) green.
- Specs affected: `openspec/specs/test-strategy/spec.md` (two MODIFIED
  requirements), `openspec/specs/journey-battery/spec.md` (one MODIFIED
  requirement).
- The items that return leave this change as ledger lines carrying
  their evidence and their owner (design 8): the tree's other 116
  post-law waits; the nineteen void awaits in the narrow-tier batch's
  five files (its fix round's); the seventeen other rule-shaped
  regular expressions of `auditFixCluster2.spec.ts`; the leaker class's
  seventh file (`milestones.spec.ts`: that batch's zone; the helper
  after it closes); the second coding of the closing guard (redundant,
  recorded); the teardown symptom's own reproduction under the
  battery; the three load-class server tests (the next server-red
  batch's, by name).
