# Fix the registry row's name: the treeitem is named by its own visible text, the controls and the clipped facts leave the name (a product fix, the name's source)

## Why

QUEUED by the ledger as this change (X-a of
`fix-grouping-control-and-defect-head`'s UI re-check, 2026-12-08 09:09;
O3 of `fix-chart-hover-after-form-switch`; the §8.1 ratchet's one
registry entry since `37f8b113`, 2026-11-22): axe's
`label-content-name-mismatch` (serious, WCAG 2.5.3) fires on the
registry's rows, "the suggestion rows" in the record's words. THE
OWNER'S DIRECTIVE for this change (the master's brief): measure on the
tip, in both themes at 1440 and 390, the row's accessible name as the
accessibility tree computes it against its visible text; which rows
and states mismatch; the rule that reads it; then RULE, a product fix
of the name's source or a stale pin, and write the change.

THE MEASUREMENT (design 2; the tables in `evidence.md`): the tip
`14bd724e`, a clone, a private build by the recipe's own steps, the
scratch port 8954, a clean seed (10 suggestions, 1 defect, 0 mutes),
stopped by the recorded pid; Chromium 156.0.8078.4, Playwright 1.64.1,
axe-core 4.14.1, vitest 4.1.12. THREE FACTS, none the record's:

| Fact | On the tip |
|---|---|
| THE NAME is not the row's `aria-label` | `RegistryRow.vue` passes `:aria-label="rowAria"` ("SUG-CW4TR42, Suggested, 1×, <title>"), but `TorListRow`'s root binds `aria-labelledby` over its PARTS, which outranks an aria-label (measured: the root carries both). The name as Chromium computes it reads "Select AssertionError: attempt one fails Suggested SUG-CW4TR42 fingerprint suggestion Suggested ·1× ·seen 14m ago AssertionError: attempt one fails SUG-CW4TR42, Suggested, 1×, AssertionError: attempt one fails" (25 words): the bulk checkbox's label first, the glyph's word, then the dead label once more through the open verb. A defect's: 35 words; a dismissed suggestion's: 45 |
| THE RULE fires on EVERY registry row, not the suggestion rows' own | every row inside the lane's box: the defect and the mute too, flat and grouped, in both themes, at 1440 (9 at 900px: the box's count; 11 of 11 with every row in view) and at 390 (9, 8 grouped, 6 in select mode; 11 of 11 in view); under grouping every group HEAD fires too ("Suggested5 defects": the label and the count glue); on an enriched registry (13 rows: 2 mutes, 4 defects in four states, 5 live and 2 dismissed suggestions) 13 of 13 at both tiers and all 7 heads |
| THE RULE's READER is partial | it reads no row scrolled out of the lane's box and reads a clipped row partly (one "pass" on the tip is a row whose chips alone are inside the box); its visible text CONCATENATES text nodes, so two adjacent parts glue ("…fingerprint suggestionSuggested1×seen…") where the name has them apart; a fact the one-line facts box clips (the seen lead at 390; a long mute reason at 1440) is in the name (name from content reads clipped text) and not in the rule's visible text |

TWO LAYERS, by `git log -S`: `a12cbf43` (2026-11-10) gave the treeitem
an `aria-label` that abbreviates the visible text (the kind chip and
the facts are not in it); `4e4773fa` (2026-12-01, RegistryRow onto
TorListRow) displaced it with the primitive's parts list, controls'
labels included. The unit pin that guards the name
(`defectsPolish.spec.ts`, M10) reads the dead attribute and is green.
The styleguide chapter's contract is false on the tip:
`web/styleguide/TorListRow.md` says "The host may pass its own
`aria-label`" (measured: a host's aria-label alone leaves the parts
list on the root).

THE RULING (design 3): A PRODUCT FIX, THE NAME'S SOURCE. The treeitem
is named by the row's own visible text, through `aria-labelledby` over
its text parts in DOM order (the id chip, the kind chip, the facts, the
title, the override chip), which replaces the primitive's parts list
on the root (measured: Vue's fallthrough merge); no `aria-label`. The
status part stays out of the name (the checkbox and the glyph); the
open verb keeps its compact name. The visible text tokenizes as the
name reads (a whitespace text node between adjacent parts; the nav
badge's precedent). A fact the facts box clips is `aria-hidden`,
MEASURED (useNameFit's lesson), on resize and on a facts change. A
group head's label and count carry the same whitespace. The ratchet's
registry entry is deleted by the change that fixed it.

THE PROTOTYPE (design 4, `evidence.md`): the fix and the pins were
PROTOTYPED in the working tree, measured and RESTORED (the checksums
read before and after, equal). Unit: on the tip the new file reads 11
of 13 red (the 2 greens: the unchanged law and the no-observer cell)
and the two re-cut cells red; 34 green after. The journey
cell on a real build: 8 red on the tip binary (12 violations flat, 16
grouped, all four theme × tier cells), 8 green after. ELEVEN unit
mutants red at their cells and FOUR computed mutants: the labelledby
dropped reds the name pin while the rule stays GREEN (the rule reads
containment, never pollution); the clipped measure removed reds at both
tiers; the group whitespace removed reds the grouped cells alone; the
dead `aria-label` restored leaves the computed tier green (the unit pin
alone sees it).

## What Changes

- **THE NAME'S SOURCE** (design 3, R1; `RegistryRow.vue`): the list
  row passes `aria-labelledby` over its own text parts (ids from
  `useId`), in DOM order, each part that renders; the treeitem's
  `aria-label` is removed; `rowAria` stays the open verb's name.
- **THE SEPARATORS** (R2; the same file's template): a whitespace text
  node after each name part (after the id chip, the kind chip, the
  facts, the title). Whitespace inside a flex container renders
  nothing: no pixel moves.
- **THE CLIPPED FACTS** (R3; the same file): a ResizeObserver on the
  facts box and its children (useNameFit's idiom) marks every fact
  whose box lies below the one-line box `aria-hidden`; a facts change
  re-measures; a fact back inside loses the mark.
- **THE GROUP HEAD** (R4; `RegistryLane.vue`, one text node in the
  group row's template; its style block untouched): a whitespace text
  node after the toggle.
- **THE PINS** (design 4): a new unit file `registryRowName.spec.ts`
  (six pins: the source, the tokens, no control in the name, the open
  verb, the clipped facts ×2, the no-observer cell); the M10 cell in
  `defectsPolish.spec.ts` RE-PINNED to the name's source plus one
  group-head cell; a new journey `registry-row-name.e2e.ts` (eight
  cells: the rule, the Chromium name, the open verb; both themes ×
  1440/390 × flat/grouped; every row in view; its own world created
  and removed through the API).
- **THE RATCHET** (`web/tests/designLaw/a11y-known.json`): the
  `key-defects-dark` registry entry deleted (the shrink-only cell reds
  a stale entry).
- **Docs:** `web/styleguide/TorListRow.md`: the false sentence
  corrected (a host names the row with its own `aria-labelledby`; an
  `aria-label` cannot win against the parts list).
- **The delta** (`specs/web-ui-defects/spec.md`): ONE requirement
  ADDED ("The registry row's name is its visible text") and ONE
  MODIFIED ("Registry polish": M10's name sentence and its scenario,
  cut from the main spec at `14bd724e`).
- **Not breaking.** No token, no wire, no grammar, no migration, no
  primitive, no engine. No pixel moves (the UI verification is the
  pair evidence: before and after pixel-equal).

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-defects`: ONE requirement ADDED, ONE MODIFIED.
  - ADDED "The registry row's name is its visible text": the source
    (labelledby over the row's text parts in DOM order), no aria-label,
    the status part out, the whitespace separators, the clipped facts
    measured out of the name, the open verb's compact name, the group
    head apart; six scenarios (the name at 1440; the clipped fact at
    390; the open verb; a group head; the rule reads every row and the
    name pin sees what it cannot; the ratchet entry retires).
  - MODIFIED "Registry polish (the Opus sweep's M10 + m1-m11 wave)":
    M10's last sentence ("The list row's treeitem accessible name IS
    its visible text, its parts separated…") and its scenario's names
    ("SUG-… fingerprint suggestion Suggested · 9× · … <title>" vs
    "DFC-… New · 2× · … <title>"); every other word of the block as the
    main spec reads it.
- NOT MODIFIED, and why: `design-system` L30 (names no name law; the
  primitive's contract lives in its docblock and the chapter, and
  `openspec/specs/design-system/spec.md` is the combobox laws' zone
  while that change is in flight); `web-ui-defects` "The registry tree
  ARIA structure" (the role, the level and the group head's count stay
  as written); `journey-battery` (its three laws are applied, none
  moved); `web-ui-shell`'s badge requirement (the precedent cited, not
  moved).

## Impact

- **Code (by symbol; seven zones, design 6):** Z1
  `web/src/components/defects/RegistryRow.vue` (`rowLabelledby`,
  `partId`, `measureClipped`, the template's ids, separators and
  `aria-hidden`); Z2 `web/src/components/defects/RegistryLane.vue`
  (the group row's title slot: one text node); Z3
  `web/tests/registryRowName.spec.ts` (new); Z4
  `web/tests/defectsPolish.spec.ts` (the M10 cell re-pinned, one group
  cell, the route mock's query made per-cell); Z5
  `web/tests/journey/registry-row-name.e2e.ts` (new); Z6
  `web/tests/designLaw/a11y-known.json` (one entry deleted); Z7
  `web/styleguide/TorListRow.md` (one sentence). UNTOUCHED:
  `ui/TorListRow.vue`, `web/tests/visual/a11y.vis.ts`,
  `web/STYLEGUIDE.md`, `RegistryLane.vue`'s style block.
- **No shared file with the changes in flight (design 6), at `14bd724e`
  and at the tree's tip `dd248d44`** (the board moved during the run:
  the quick rail and the L21 sites landed, `d4cb512a` and `83fbf1b1`;
  the L21 scanner is in implementation): the L21 sites held eight style
  blocks (`MilestoneSourcesCard`, `DashboardTabs`, `ResultDefectLinks`,
  `MilestoneCombobox`, `ResultDefectsTab`, `ParamVariantTable`,
  `CompareModeView`, `TestRunReportView`) and their spec files:
  `RegistryRow.vue` was not among them (checked against both designs);
  the L21 scanner holds `designLaw/scan.ts`,
  `designSystemLaw.fixtures.spec.ts`, `statusContrast.spec.ts`,
  `web/STYLEGUIDE.md`, `web/styleguide/audit.md` and, at its landing,
  `openspec/specs/design-system/spec.md`; the quick rail's landed cell
  (`mobileReportCompact.spec.ts`) READS `RegistryLane.vue`'s style
  block: this change touches its template alone (the style block's
  bytes identical, that cell green).
- **Pins and mutants (design 4):** fifteen run (eleven unit, four
  computed): fourteen red at their cells and cM2 green by ruling (a
  dead attribute the unit pin alone sees), each restored by checksum.
- **Docs:** one sentence in one chapter; nothing else falsified.
- **The order:** lands alone, before or after the scanner; no change
  in flight names a file of this one.
- **Review tiers:** the spec's review at opus (round 1; re-checks on
  sonnet, A6); the code review at sonnet (product code; by mutation,
  A9); the UI verification at the flash tier (the before/after pairs
  pixel-equal in both themes at 1440 and 390, flat and grouped: the
  change paints nothing) and the opus UI review if a pair differs.

## Deferred

- **Nothing of this change is deferred.** Found on the way, returned to
  the master and NOT absorbed (design 9): F-1 the primitive's contract
  (a host's `aria-label` is dead under the parts list: the chapter is
  corrected here; making the primitive honour a host's name is a `ui/`
  change with its own pin); F-2 the pollution class outside this rule
  (a `TorListRow` row named by content whose first part holds a
  control: the Milestones row at 390 reads "Readiness census for Release
  1.3 Release 1.3 …"; not this rule's, measured zero violations on Test
  runs, Cases and Milestones); F-3 the table anatomy (≥1024 with the
  Table view: no treeitem, the rule does not read it; its title button
  has no name of its own); F-4 the two empty-message suggestions'
  titles ("… · CASE-…"): fine under the fix; F-5 the override chip
  (matchSource `override`/`fallback`) is pinned at the unit tier alone:
  the journey seed ships none.
- **Rejected, not deferred (design 3):** name from content with the
  labelledby and the label removed (measured: the name is unchanged
  and the rule goes silent: the checkbox's and the verb's labels are
  the content); the primitive's parts list minus the status part (the
  open verb's label stays in the title part, and the junctions glue);
  an `aria-label` recomputed to the visible text (no width-robust order
  exists once facts drop or clip between the visible ones and the
  title); a container query for the clipped facts (which facts fit
  depends on the content, useNameFit's lesson); widening the lane or
  unclipping the facts at 390 (a landed anatomy, a visual ruling).
