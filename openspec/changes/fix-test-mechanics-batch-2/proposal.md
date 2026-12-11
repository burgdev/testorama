# Fix the test mechanics in one batch, the second: the post-law fixed waits in three journeys, the pattern spec's transient toast reads, the void awaits, the seven regex-over-text rows, the dialog exit-timer leaker by class, the popover batch's two unpinned roads and the registry settle's fixed growths (seven items, one lane, no pixel under web/src)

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
  a tap's expansion at rest). The tree's other post-law waits (109
  sites in 23 files at the tip) RETURN as the ledger's next sweep.
- **2. the pattern spec's transient toast reads** (absorbed WHOLE, at
  the tip's count): FOUR cells of `defectsPattern.spec.ts`, not the
  ledger's one — the queue-merge cell, the atomic-merge cell, the
  wildcard-sides cell (each reads the ACTIVE Pinia's toasts once, after
  one flush) and the clear-pattern cell's second toast (the mount's own
  store, after one flush). Each converts to the file's own landed shape
  (`waitForFact` through `toastsOf(wrapper)`); no expectation moves.
- **3. the void awaits** (absorbed at the tip's count; two files
  RETURN): 85 sites in 29 files, not the ledger's 39 — 78 awaits whose
  operand's type is `void` and 7 more that await a value which is no
  promise; 13 of them sit in two of the narrow-tier batch's journey
  files and return to the queue. Every absorbed `await` goes; where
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
- **5. the dialog exit-timer leaker, by class** (seven files absorbed;
  one RETURNS): the origin is `milestoneSources.spec.ts` (a cell
  confirms the ask, never unmounts its wrapper; the afterEach wipes
  the body alone; the exit timer fires past the environment). The
  class at the tip, by a runtime probe over the whole unit suite: 29
  cells in 8 files leave a layer unpopped, 18 of them with an exit
  timer still armed. The fix by class is the earlier fix's shape
  (`1a382af1`: every wrapper tracked, every wrapper unmounted in an
  afterEach) through ONE shared helper, whose afterEach also PINS the
  leak: a layer still on the stack after the unmounts reds at its own
  cell. `milestones.spec.ts` is the narrow-tier batch's zone and
  returns.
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

**DELTAS** (three MODIFIED requirements, each cut from the current main
spec's own bytes; a change that codifies a law owes one):
`test-strategy` "The tiers and what each may depend on" (the window
law's letter names the regular expression over the file's text — the
class the first sweep missed; one scenario), `test-strategy` "A cell
restores what it stubs" (a mounted wrapper that bears a layer owner is
owed what a stub is; one scenario), `journey-battery` "A journey waits
on a stable fact" (this batch's three journeys named; a scroll the
journey brings about itself waited on the same way; one scenario).
"The tiers"' window law and "No oracle waits on a transient state"
already bind items 2 and 3 as they stand; their letter does not move.

**NO UI REVIEW**, by the batch law: the batch moves no pixel under
web/src. No item names a product file: item 5's fix is the helper and
the specs; item 6's pins are two cells in two spec files, the
primitives read and never edited; item 4's re-cut reads the seven
product files and edits none.

## Impact

- Zones: `web/tests/**` alone — four journey files (ds-defects-look,
  ds-runs-narrow, mobileDefectsComments, registry-row-name) and the ten
  further journey files item 3 names; the unit specs items 2 to 5 name
  (defectsPattern; auditFixCluster2; the seven leaker specs; the
  sixteen unit files of item 3); `ui/TorPopover.spec.ts` and
  `ui/torSheet.spec.ts` (one cell added to each, no cell moved); one
  new helper under `web/tests/helpers/`. OUTSIDE, read and never
  edited: the popover primitives (`TorPopover.vue`, `TorSheet.vue`,
  `TorDialog.vue`, `layers.ts`), and the narrow-tier batch's files
  (`fix-narrow-tier-overflow`'s zone map: `milestoneCombobox.spec.ts`,
  `milestones.spec.ts`, `filterGroupsEditor.spec.ts`,
  `attachmentChipVerbs.spec.ts`, `ui/TorEntityId.spec.ts`,
  `statusContrast.spec.ts`; the journeys `milestone-picker-keyboard-model`,
  `entityIdPrefixOnFill`, `settings-filter-group-membership`,
  `report-attachments-sheet`, `ds-milestones-list`, `detectors-id-column`).
- The landing's proof: `git diff <base>..<landing> -- web/src` is EMPTY;
  the focused cells green (each touched unit file whole; the five
  journey files on a clean seed); the named mutants red at their cells;
  the gates (validate strict, the vocabulary, typos at the recorded
  count) green.
- Specs affected: `openspec/specs/test-strategy/spec.md` (two MODIFIED
  requirements), `openspec/specs/journey-battery/spec.md` (one MODIFIED
  requirement).
- The items that return leave this change as ledger lines carrying
  their evidence (design 8): the tree's other 109 post-law waits; the
  thirteen void awaits in the narrow-tier batch's two journey files;
  the seventeen other rule-shaped regular expressions of
  `auditFixCluster2.spec.ts`; the leaker class's eighth file
  (`milestones.spec.ts`); the second coding of the closing guard
  (redundant, recorded); the teardown symptom's own reproduction under
  the battery (the battery is its only oracle).
