# Fix the test mechanics in one batch: the red intent-token ledger entry, the character-window re-pins, the journey fact waits, the flakes, their gates and one typing fix (eleven items, one lane, no pixel under web/src)

## Why

THE OWNER'S DIRECTIVE, verbatim (2026-12-10, the lane speed-up batch's
first change under it):

> Yes, do the lane speed up changes. ... If possible combine issues
> into one proposal/spec. We need much better development speed with
> sinimilar quality and guard rails ..

THE BATCH LAW this change runs under (the master's statement, carried
from the `speed-up-lanes` law change being written in parallel; the
ledger's queue-regroup beat of 2026-12-10 holds the same words):

> LIKE ITEMS BATCH INTO ONE CHANGE: one proposal, one spec with a
> section per item, one implementation lane, one code review; NO UI
> REVIEW because the batch moves no pixel under web/src (its proof at
> the landing: an empty diff under web/src unless an item names a
> product file, which then RETURNS to the queue instead).

The queue the ledger regrouped by class holds this batch as change (5)
of eight: "fix-test-mechanics-batch (eleven items; OPENED NOW on
GLM-5.3: the red spec first, the twenty-six character-window pins, the
journey's fixed waits, the ds-runs-narrow flake, the defectsPattern
flake and the seed's settling, the registry row-name settle poll under
load, the mobileDefectsComments gate, the entity id spec's one-word
typing fix with its ignore comment, the quick strip snap parity audit,
the named card's group scope, the earlier query deadline and
touch-hover items)". Eight changes where the queue held about
thirty-five items: the batch is the speed the owner asked for, at the
quality the guard rails already pin.

Every item is verified against `openspec/FOLLOWUPS.md`: its name, its
finding and its evidence were read there (the file, the line, the
beat). NO ITEM IS DROPPED for absence from the ledger — all eleven are
held. Two items' fixes are PRODUCT code and RETURN to the queue by the
batch law (items 9 and 10: three queue entries); the batch absorbs
their verification only.

## What Changes

One lane, one code review (GLM, the routine tier), no UI review, one
landing by strict pathspec. The items, in the dispatch's order:

- **0. the red unit spec on the tip** (absorbs the queue's
  `fix-tor-meta-line-intent-token`): `web/tests/intentTokenMigration.spec.ts`
  is red on the tip (measured: 4 passed, 1 failed) — the styleguide
  section `TorMetaLine.vue`'s demo pill `.sg-pill` (lines 113 and 114)
  reads a status hue with no ledger entry. THE RULING: the ledger
  entry (STATUS_TRUE), not a product edit — the pill is the demo of a
  ledgered status surface (the facts-line state pill), and migrating
  it to intent tokens would make the demo misrepresent the product it
  demos. The queue's old name ("intent token") is superseded by the
  ruling; no pixel moves.
- **1. fix-character-window-pins (P3)** (absorbed whole): the unit
  specs that pin source text through a character window (`slice(0, N)`
  — the ledger's count at its tip: twenty-six) are re-pinned to a rule
  parse each, per the standing window law (test-strategy, "The tiers
  and what each may depend on"). The pins return nothing; the sweep's
  own finding returns as a product fix (the Impact list below).
- **2. fix-journey-fixed-waits (P3)** (absorbed whole): the two
  journeys the ledger caught with fixed waits and no exception
  recorded (the row semantics' four, the tab trap's six) are converted
  to fact waits per the journey-battery law. The tree's other fixed
  waits stand grandfathered or on their recorded exceptions; anything
  the code review finds unrecorded beyond the ledger's list is
  queued, never absorbed. Nothing returns.
- **3. fix-ds-runs-narrow-two-line-flake (P3)** (absorbed whole): the
  two-line-rows cell's transient read (the seeded live run's empty
  title, a count null by construction) is measured and re-pinned to
  the settled fact. Nothing returns.
- **4. the defectsPattern flake and the journey seed's settling**
  (absorbed whole): the flake is attributed and converted to a
  stable-fact wait; the seed script's tail waits on the registry's
  settled suggestion count. Nothing returns.
- **5. the registry row-name journey's settle poll under load**
  (absorbed whole): the scroll-settle's fact is widened (the gap
  closed AND stable, the viewport growth progress-guarded) — the
  clock is not the fix. Nothing returns.
- **6. the mobileDefectsComments journey's own gate** (absorbed
  whole): the gate confirms a suggestion when no open defect WITH
  OCCURRENCES exists. Nothing returns.
- **7. the entity id spec's one-word typing fix** (absorbed whole):
  the local props interface becomes a type alias (the plain TS server
  reads the `.vue` import through the shim's index signature) and the
  `pi-lens-ignore: 2322` comment (98ebbd6f) is removed with it.
- **8. audit-quick-strip-snap-parity (P3)** (the AUDIT is absorbed;
  its product fix, if the audit demands one, RETURNS): the parity
  reading (both strips' snap state is landed rulings, cited), the
  unmeasured load-flip hazard on the registry rail measured, the
  ruling recorded; a product change it demands returns to the queue
  carrying this batch's measurements.
- **9. fix-named-card-group-scope (P3)** (RETURNS): the ledger holds
  the finding (the card's GROUP scope answers 400 at the wire without
  a group chosen — the right id, a server-owned rejection); the wire
  is right, the defect is the save path's UX, the fix is product code
  under web/src. The item returns to the queue by the batch law.
- **10. fix-query-deadline and fix-touch-hover-stick** (BOTH RETURN):
  the ledger holds each (the missing query deadline backstop in Go,
  past about 150k DISTINCT labelled runs; the stuck hover square after
  a tap, the `@media (hover: hover)` removal in CSS). Both fixes are
  product code (one Go, one web/src). Both return to the queue by the
  batch law.

**DELTAS**: one law's wording moves — the journey-battery requirement
"A journey waits on a stable fact" (a MODIFIED block cut from the
current main spec): the batch converts the two journeys the ledger
caught landing after the law with no exception recorded, so the
requirement's binding clause is re-cut to state the closed debt and
the recorded-reason rule for future fixed waits. The test-strategy
requirements do NOT move: the window law (landed by
fix-rl-quick-snap-spec for exactly this sweep) and the transient-state
law already bind items 1 through 6 as they stand; their journey
sub-clause is its own change's history and its class (the grandfathered
pre-law waits) is untouched by this batch. No other capability moves.

**NO UI REVIEW**, by the batch law: the batch moves no pixel under
web/src. The proof at the landing is an empty `git diff` under
`web/src` — no item names a product file (item 0's exception was
considered and ruled out: its fix is the ledger entry in the spec
file, not the section's style block).

## Impact

- Zones: `web/tests/**` only — the spec files item 1's sweep
  enumerates, the five named journey files (six if the audit's branch
  A rules: ds-defects-look's cell), the seed script, and the three
  named unit spec files (intentTokenMigration, defectsPattern,
  TorEntityId). No file outside web/tests is touched; no product file
  is named.
- The landing's proof: `git diff <base>..<landing> -- web/src` is
  EMPTY; `dev test` focused cells green; the named mutants red at
  their cells; the gates (validate strict, the vocabulary, typos at
  the recorded count 2) green.
- Specs affected: `openspec/specs/journey-battery/spec.md` (one
  MODIFIED requirement; the wording's basis in design 12).
- The items that return (9, 10, and the sweep's own finding: the base
  `.tags-below` rule of `ComposedResultDetail.vue` sits after the last
  `</style>` and never ships — the tags row renders without its flex
  and gap above 640) leave this change as ledger lines carrying their
  evidence; they open as their own changes under the queue's order.
