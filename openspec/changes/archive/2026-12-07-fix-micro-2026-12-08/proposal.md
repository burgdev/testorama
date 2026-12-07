# Proposal: fix-micro-2026-12-08

<change type="fix-micro" scope="web, specs">The daily micro of 2026-12-08</change>

## Why

THE OWNER'S STANDING RULING A13 (2026-12-03): "A daily micro-change:
comment, doc, citation and config fixes queue into one
`fix-micro-<date>` change: one spec-as-list, one lane, one GLM review,
one landing." Three items were queued on 2026-12-07 by
two records and routed here by the ledger: the opus re-confirmation of
fix-styleguide-390-frame (`_work/briefs/recheck-fix-styleguide-390-frame.round2b-opus.md`,
findings F1 and F2) and the UI review of fix-a11y-floors-and-popovers,
round 2 (`_work/briefs/ui-review-fix-a11y-floors-and-popovers.round2.md`,
finding R2-F3). No design. ONE DELTA, M-c's, RULED KEPT by the master
(2026-12-07): openspec 1.2.0 validates no change without a delta
("Change must have at least one delta", strict and plain alike), and the
delta is the base spec's own class (this suite's build-stamp masks,
`design-system`, "The visual baselines mask the build stamp"); the other
two items state no behaviour and carry none. THE LIST IS THE SPEC.

## What changes (the list)

THE LIST IS PROSE, NOT REQUIREMENTS: no assertion changes; the one
delta (M-c's) states the masks the suite owes, the way the base spec
states the build stamp's. Each item names its class (A13: comment, doc,
citation, message string, test config), its source record, its exact
text or selector and its oracle. An item that turns out to need logic
STOPS and RETURNS to the master, named (the lane-worker's law); two did
(M-c's re-take, the third em dash) and were ruled on.

1. M-a (doc; VERBATIM-TRIVIAL, A8; opus's F1). The archived design
   `openspec/changes/archive/2026-12-07-fix-styleguide-390-frame/design.md`,
   the D4 table, the row P2's mutant cell, still says that at desktop
   "TorSection, TorDetailHeader, TorListRow and TorPaneHeader red in both
   themes" when the fit step is dropped; the measurement (round 1's code
   review, F2, `_work/briefs/code-review-fix-styleguide-390-frame.round1.md`,
   which the same record's F1 restates) says all thirteen sections red,
   because the desktop overflow is the rail column's. The cell's parenthetical becomes, word
   for word as the record gives it: "(every section taller than the pane
   reds; TorDetailHeader and TorListRow do so in both themes; at desktop
   all 13 sections red in both themes — the overflow is the 1320px rail
   column's, so the section's own height never drives the desktop fit;
   the first section, TorCopyButton, reds by 555 px)". ORACLE: `git grep
   "1320px rail column" -- openspec/` names that cell (it found nothing
   under `openspec/` before), and the old clause is gone.

2. M-b (message string; opus's F2). The styleguide section
   `web/src/views/styleguide/sections/TorEntityId.vue` carries an em dash
   in two of its captions: the h3 "Inside a navigating row (action none —
   the row navigates)" and the h3 "Passthrough (foreign ids — never a
   fake badge)". `web/STYLEGUIDE.md`'s copy law: no em dash in UI copy
   (one exception, `EMPTY_VALUE`). Both are reworded with punctuation
   only, the words kept, the way the micro of 2026-12-07 fixed the
   sibling note in `TorEntityIdCard.vue` (commit `4aef9d5b`, its item
   44): "Inside a navigating row (action none: the row navigates)" and
   "Passthrough (foreign ids, never a fake badge)". A THIRD instance,
   found at the item and RULED IN by the master (the same law, the same
   four images): the section's own note, "One action per id — never
   two.", becomes "One action per id, never two.". The four baselines
   `styleguide-TorEntityId-{light,dark}-{desktop,390}-linux.png` under
   `web/tests/visual/__screenshots__/styleguide.vis.ts-snapshots/` are
   re-taken ONCE by the recipe (the web build first, then the binary, a
   private port), and read by eye against their predecessors. ORACLE: the
   file's template holds no em dash; in each of the four pairs only the
   note's and the two captions' pixels differ (the change bands named per
   image in the lane's record); no other baseline moves (the twelve the
   update rewrote by sub-threshold drift, 8 to 62 px, restored to their
   committed bytes and listed).

3. M-c (test config; the UI review's R2-F3), RULED IN by the master
   (2026-12-07): the two masks PLUS ONE re-take of the two Defects
   key-view cells, taken WITH the masks. The defects view in
   `web/tests/visual/keyViews.vis.ts` compared its two committed
   baselines with no mask over the registry rows' ULID id chips and
   their "seen" stamps, so the image depended on the seed. MEASURED at
   Playwright's strict threshold (its own comparator at threshold 0)
   against the 0.001 budget (1,296 of 1,296,000 px), light and dark, on
   three fresh seeds. BEFORE (the shared masks alone, the committed
   images): 1,887 and 1,856 px (ratio 0.00146 and 0.00143), 1,818 and
   1,789 (0.00140 and 0.00138), 1,878 and 1,826 (0.00145 and 0.00141):
   over the budget every time, absorbed only by the suite's default
   pixel threshold. THE MASKS ALONE, against the old images: 22,569 and
   22,622 px (0.01741 and 0.01746), RED twelvefold, because a mask is
   painted into the captured image alone and the old image carries the
   text under it (the build-stamp mask's own law in the base spec).
   AFTER (the masks and the two images re-taken once with them): 0 and
   0 px on all three seeds. The two masks, the recipe's own idiom (a
   selector string per mask, `page.locator(s)`, no `.first()`, beside
   the `.rp-meta` and `.kpi-sub` masks of the report and board views;
   the requirement in `specs/design-system/`, the base spec's
   build-stamp class): the id chip of every registry row
   (`.reg-row .idc`, the list row's chip, seed-minted `SUG-` ids) and
   the fact that carries the seen stamp (`.reg-row .fact:has-text("seen")`,
   the "seen …" and "last seen …" facts). The re-taken pair holds twenty
   pink boxes (the two HEAD already carried, nine chips and nine stamps
   a theme) and differs from HEAD by 0 px outside them. C1
   (`unify-defects-runs-look`) re-takes these two cells once more after
   this micro lands (the master tells its lane). ORACLE: both cells pass
   against the re-taken images under 0.001 on a fresh seed, no snapshot
   written; the strict ratios above, per theme, in the lane's record.

ROUTED, NOT HERE: the em dash in `TorEntityId.vue`'s script comment
is code, not UI copy, and stays. THE SAME LAW IS WIDE: after this fix
the styleguide sections' templates still carry 34 em dashes in 20 files
(TorSheet 7, TorFullscreen 4, TorCollapsible, TorDialog, TorIcon,
TorNewItemsPill and TorZenPill 2 each, thirteen more with one; the
section notes mostly) and the app's own templates 16 (a count by a
grep over `<template>` blocks, comments removed). A sweep touches
dozens of files and their baselines and opens as its own change, never
a micro item (queued in the ledger as `fix-em-dash-sweep`). The runs
baselines' restore-and-red note in the report is the master's
quiet-window concern, not a UI defect (R2-F3's words).

## Impact

Affected: `openspec/changes/archive/2026-12-07-fix-styleguide-390-frame/design.md`
(one cell); `web/src/views/styleguide/sections/TorEntityId.vue` (two h3
captions and the note) and the four TorEntityId baselines named above;
`web/tests/visual/keyViews.vis.ts` (the defects view's masks) and its
two defects baselines, re-taken once with them; this change's directory.
Specs: one delta, `design-system` (ADDED: the defects cells' masks,
M-c, the base spec's build-stamp class); none for M-a (the archived
design's cell is a citation of a measurement) and M-b (copy under
`web/STYLEGUIDE.md`'s law). The master lands by strict pathspec: the
change's directory, the archived design, the section, the four PNGs,
the visual spec and the two defects PNGs.
