# Design: fix-phone-tier-report-and-picker-defects

## 0. The record, and what binds

THE TIP `57c0528d`; its `web/src` byte-identical to the worktree's tip
`a191f51e` (the first batch landed there in `web/tests` alone). THE
BUILD, THE SERVER and THE SEEDS are the proposal's record (the binary
sha256 `442f39b910d08a9c`, a clean seed on 8978). THE RECORD:
`~/.tmp-ci/phn-spec-logs/`: the lane's sixteen logs and shots at the
root, the continuation's under `cont/` (one directory per item);
`cont/README.md` names every file. Every number below is the
continuation's own read at 390 touch,
820, 1024 and 1440 in both themes unless a tier is named.

## 1. Item 1: the Attachments tab's preview below wide

FINDING (the archived `fix-defects-tab-390-no-detail`, design 7,
RETURNED: "the Attachments tab's preview is the same class"). MEASURED
(`cont/item1-attachments-preview/`, the run `phn-globals#1`, the tab's
three rows: the file and the two captures): 1440 and 1024, 6 of 6
inputs each theme (a click, Enter on each row) open the
right plane; 820 and 390 touch, 9 of 9 each theme (a click, Enter, a real
tap) open NOTHING: the row bands (`sel`, `aria-pressed="true"`), the hash
stays `#tab=attachments`, no request follows, no sheet mounts. The tab
opens unbanded; at 1440 a second click drops the preview (the standing
toggle). CAUSE:
`selectAttachment` writes `selectedAttachmentId` (view state); its one
reader is the wide plane's `run-attachment-preview` block; no below-wide
posture exists since the compact posture `c1ead7b4` (2026-11-14).
THE RULING: the Defects tab's landed shape on the sibling (the sheet
below wide where the test details are; the pick as URL state at every
tier). Below 1024 a picked row opens the report's ONE `TorSheet` with the
wide plane's payload whole: the `AttachmentChip` expanded (its own verbs
ride), `label="Attachment preview"`, `back-name="Attachments"`, NO
title (M11: the chip's summary row is the one heading). The list stays
mounted under the overlay. From 1024 the plane, as before. NO auto-pick
at any tier. THE PAYLOAD's ORACLE: the same chip in the test detail
sheet at 390: its controls' boxes 44 by 44 and 96 by 44, the page 390.
THE URL LAW: ONE `pick` segment; THE KIND IS THE ID's OWN GRAMMAR (Z2):
`dfc_`/`sug_` is the Defects tab's pick, any other decodable non-empty
value the Attachments tab's (an unknown bare id is cleared by the
reader; an undecodable one reads absent). THE KIND
RULE: every reader judges the kind, and a tab reads its own kind's pick
alone. A pick write carries its OWN tab and drops the summary segment; a
pick with no tab segment reads on its kind's tab, folding by a replace
to the canonical form.

| The write | Mode | The pick |
|---|---|---|
| a row picked, no test open | push | written (`tab=attachments`), the summary dropped |
| a row picked while a test is open | replace | written beside the rid |
| the picked row clicked again (the toggle) | replace | dropped |
| the sheet's Back, Escape and backdrop; the header back's rung; the Overview verb at wide | replace | dropped |
| the Overview verb below wide over an unshown pick | push | dropped with the summary push |
| a selection (open, step, dismiss), the fold, a tab click | their own law | KEPT (unshown under another tab; its preview returns with the tab) |
| the row left the landed globals | replace | cleared, the other segments kept |
| the other kind's pick written | its own mode | replaced (one segment) |

No step exists. THE READER (Z1): on every hash change the URL's
Attachments-kind pick is applied to
`selectedAttachmentId` once the run's detail envelope (which carries the
globals) has landed for THIS run and its rows name it; before that
landing the pick waits; a pick the landed rows do not name clears by a
replace; a dropped pick clears the image. The Defects tab's hand-off,
auto-pick and `onDefectOpenDefect`'s rewrite read the Defects kind alone
(the auto-pick fires when the URL carries no pick of that kind; its
dismissal clears the image alone; the hand-off never hands on a bare
id); `dismissPick` drops the URL's pick of either kind.

PINS: the journey at 390 touch, both themes: a row tapped opens the
sheet ("Attachment preview", Back "Attachments", no title) over the
mounted list, the preview inside it, the row banded,
`#tab=attachments&pick=<id>`; Back and Forward; Enter, Escape with the
focus return; the tab opens unbanded; the share link re-opens at every
tier (a reload at 1440 opens the plane); a pick kept under another tab
stands unshown; the second tap drops the pick by a replace. Unit: the
grammar, the writers' modes (history lengths read), the kind rule (each
Defects reader against an attachments pick, and the reverse), the tier
branches, the clear; the standing pins re-pinned only where they name
the old view-state law.

MUTANTS: the payload unmounted below wide (the tip: 9 of 9); the pick
written to the ref alone (the hash unmoved); a push for a dismissal; the
kind read from the active tab (a bare pick under `tab=defects` handed on
by the Defects hand-off; a `dfc_` pick banding an attachment row); the
Defects auto-pick suppressed by an attachments pick; the auto-pick's
dismissal dropping an attachments pick; the clear, the fold or the tab
click's keep dropped.

## 2. Item 2: the attach picker's panel at 390

FINDING (the ledger's instance of `audit-popover-hosts-shift`: "at 390
the attach panel hangs 25 px off the left edge"). MEASURED
(`cont/item2-attach-picker-panel/`, the report detail's Defects tab,
both themes, at open and with a search answered): 1440 [967, 1387]; 1024
[551, 971]; 820 [347, 767]; 640 [179, 599]; 390 [-25, 349], 374 wide,
25 px past the left edge. The host's SECOND mount (the case view's Test
runs tab) at 390: [-9, 365]. The A/B on the same report: the run
switcher's panel [8, 382], its wrapper carrying the engine's translate.
THE SOURCE: `TorPopover`'s `shiftIntoView` defaults false;
its doc: "Hosts pass the prop, never reach for the card or the wrapper";
this host passes `placement="bottom-end" :width="420"` and no shift;
`RunSwitcher` and `TorGroupByPicker` pass it.
THE RULING: THE HOST's; the engine is untouched and nothing returns to
the popover-engine batch. The fix: `shift-into-view` on the host's
`TorPopover`, both mounts by the one edit. AFTER, emulated with the
engine's own arithmetic on the wrapper (shift 33): [8, 382], the page
390. PINS: a journey cell at 390 touch, both themes, both mounts: the
panel's box wholly inside the viewport at the 8 px gutter and the page
no wider (the journey's standing helpers), at open and with a search
answered; the unit cell: the popover reads `shiftIntoView` true.
MUTANTS: the prop dropped (the panel reads -25 and -9 again); the shift
on the card instead of the wrapper (L38's shape: the page grows).

## 3. Item 3: the filter bar's plus verb by pointer

FINDING (the milestone picker's UI review, 2026-12-10: "pre-existing
TorFilter behaviour"). MEASURED
(`cont/item3-filter-plus-verb/`, the runs list's filter bar, four tiers,
both themes): the POINTER input's click target is `DIV.torf-bar`
(editing), the picker never mounts, 0 panels, focus on the bar's input:
8 of 8; Enter opens (the target `BUTTON[filter-add]`, the search
mounted): 8 of 8; a typed query then the plus opens: 8 of 8. CAUSE
(`TorFilter.vue`): the root's `@focusin` sets `inputFocused`, so the
pointerdown's focus move on the verb flips `editing`; the bar re-renders
into its ABSOLUTE editing overlay under the cursor mid-click; the click
lands on the bar, which focuses the input. The +N overflow counter
carries the landed guard for this
class: `@pointerdown.prevent`. THE RULING: the `filter-add` verb gains
the same one modifier. VERIFIED by an in-page patch at all four tiers,
both themes: the click's target is the verb, the picker mounts, its
search focused: 8 of 8. No law moves
(web-ui-query-builder's scenarios already click the add action). PINS:
a journey cell at 390 touch and 1440, both themes: a pointer click (a
tap at 390) mounts the picker with its search focused; unit cells in the
filter's family: a pointer click lands on the verb (the bar unflipped at
the mouse-up), Enter still opens, the typed-then-plus road still opens.
MUTANTS: the guard dropped (the tip: 8 of 8 dead); the guard MOVED to the
click (`click.prevent`, the press flips the bar: the verb dead; a `.prevent`
ADDED beside the guard is no mutant); the +N verb's guard dropped reds NO cell.

## 4. Item 4: the wide pane's titled keys, and the sheet's step

FINDING (the archived Defects tab change, design 7, RETURNED).
MEASURED (`cont/item4-pane-keys/`): at 1440 and 1024, both themes, the
bar's titles read "Previous row (←)", "Next row (→)", "Close the detail
(Esc)", "Full size: the whole content area (Shift+F)"; 80 presses (the
four keys in two postures: focus on the picked row; on the pane's close
verb), none acts (hash, position, detail and full width unmoved). Below
wide (820, 390 touch): Escape closes
the sheet from wherever focus rests, focus returning to the opener (4
of 4); after a POINTER open focus rests on the LAYER ROOT and the arrows
are dead (4 of 4); after a tap into the body → steps (1 / 2 to 2 / 2,
replaced), and the step POPS AND RE-PUSHES the sheet's layer: two layer
roots, the drawer's transform runs 19 values, focus falls to the new
root, so the ← that follows is dead until another tap into the body.
The registry's own sheet at 820 shares the first posture. CAUSE: the
pane's one keydown guards
`if (!selected.value) return`; DefectView owns no pane keydown in this
mount. The blink: the step applies the ref image before its replace;
`pickSheetOpen` (image and URL must agree) is false between them; the
registry gates on the selection alone.
THE RULING: (A) while the defect detail owns the wide plane, the pane's
keydown answers the keys its bar's titles promise FROM THE PANE (the
registry's posture): ← and → step the pick, replacing, under the
registry's guard (never in a field or a tab strip); Escape runs the
close ladder the close verb runs (full width first, then the
dismissal), never a press a layer consumed; Shift+F toggles the detail's
full width (found on the way, absorbed: the same bar, the same class);
from the picked row the list keeps its keys (the registry's posture).
(B) A STEP NEVER
CLOSES THE SHEET: the image and the URL agree at every render (the
write leads and the watcher applies the image, or a pending pick holds
the gate: the implementer's), so the layer stays (one root across a
step), the motion never re-runs and focus stays where the step found
it. RETURNED: the focus landing on the layer root (`layers.ts`: "on
open the layer's container receives focus"), one level above the frame
carrying the arrows: an engine question, not this batch's.
PINS: a journey cell at 1440, both themes, focus on the pane's bar:
→ steps to 2 / 2 (replaced), ← back, Escape through the ladder, Shift+F
toggling full width; the guard's cell (an arrow in the detail's own
field moves nothing). At 390 touch: after a tap into the body, ← → each
step, ONE layer root across them, focus kept; the pager's Next likewise.
Unit: the keydown's dispatch per state; the open gate true across a
step. MUTANTS: the
`selected` guard restored over the whole handler (the tip: 80 dead);
the Escape ladder collapsed to the dismissal alone; the arrows' guard
dropped; Shift+F dropped; the eager image restored before the write
(two roots, the second arrow dead: the tip).

## 5. Item 5: the phone panel widths sweep (audit-phone-panel-widths)

THE SWEEP (`cont/item5-audit-panels/`): every visible `aria-haspopup`
trigger plus the known test ids, each opened, the engine panel of
record (`.tor-pop`) read for its box, bottom, the document's width and
its interactive rows (icon-only or text): 24 surface runs at 390 in
both themes (the runs list, the registry, the dashboards landing, the
Milestones, Settings, the report's three tabs, the report detail and
its own tabs, the compare page, the Test cases list, the styleguide),
plus a created board's view, the defect detail page, the case detail
page and the landing again once a board exists: 124 engine panels.
VERDICTS: PAST AN EDGE,
two hosts besides item 2's: the report head's milestone combobox,
[72, 422] (350 wide): 32 px past the RIGHT edge and the document
widened to 422 (the report's Tests tab, its Defects tab, its detail;
both themes); the page header's description popover, [-12, 378] (390
wide: as wide as the viewport): 12 px past the LEFT edge (the
Milestones page, both themes). CLIPPED: none. THE FLOOR: none where the law reaches; 44 sub-44 reads,
every one outside the table: text controls (the sort menus' direction
items 35 and 31 tall, the run switcher's "Only ref" chip 20, the board's
ad-hoc filter's add verb 24 and Apply 28) and icon-only actions 44 wide
with their height kept (that filter's save, expand and help, 24 tall);
the New-dashboard pass adds its 30-tall Cancel and Create. AT EVERY
TIER: the milestone panel [292, 642] at 1440 and 1024, [128, 478] at
820, [72, 422] at 640 (inside): the 390 tier's defect; the description
popover has no trigger from 640 up. THE RULING: the milestone combobox
passes `shift-into-view` and the engine's fixed `width` 350 (its settled
width; the engine measures once, at 306: the shift alone read [72, 422]). The
description popover CANNOT take the shift alone: as wide as the
viewport, the shift moves the overhang to the other edge (emulated:
[8, 398], past the RIGHT edge, the document widened to 398). Its host
caps the panel's content to the CARD GRAMMAR at the phone tier (the
landed 92vw less the card's chrome, 26 px: `min(60ch, calc(92vw - 26px))`
under the 640 line, the New-dashboard form's own tier rule) and passes
the shift (AFTER, emulated: [19, 378], 358.8 wide = 92vw, no shift
needed, the page 390). THE STANDING PIN: the
sweep becomes a journey cell and its law a clause of the mobile panel
widths law (the delta); a trigger under an open layer is no trigger of the
surface (the sweep's own run skipped `report-menu` on the report detail:
`#app` inert under its sheet; re-measured, no defect), and a live trigger
that opens no panel fails the cell naming it, never a skip. MUTANTS: tasks
5.3's three. RETURNED with their numbers: the sub-44 controls
(the floor's widening is the owner's ruling).

## 6. Item 6: the stuck hover on touch (fix-touch-hover-stick)

FINDING (the no-value groups lane's O1: "the stuck hover square after a
tap (the smallest removal `@media (hover: hover)`)", returned from the
test batch). MEASURED (`cont/item6-touch-hover/`, the runs list grouped
by verdict): the source carries four `:hover` rules and no
`(hover: hover)` guard: `.ghead-toggle:hover` and `.gnarrow:hover` paint
`--color-control-bg-hover`; `.grow:hover` and `.grow .ref:hover` the
row's. At 390 and 820 touch (`(hover: hover)` false, `(pointer: coarse)`
true), both themes: a real tap on a group head's toggle paints the
hover fill (`oklab(0.232684 -0.0155035 -0.00249584 / 0.121)` light,
`oklab(0.94428 -0.00646612 -0.000581384 / 0.186)` dark) and it STICKS
until a tap elsewhere; the group expands: 23 of 24 fresh contexts (the
miss: the head's node is re-keyed after the expansion and the state
dies with the old node). At 1024 and 1440 with a mouse: hover paints
the same fill, leaving clears it (the baseline).
THE RULING: the head controls' two hover rules gain the
`@media (hover: hover)` guard: a tap keeps the resting paint (the two controls
carry no `:active` rule of their own; none is added), the desktop byte-identical. The row's rules
stay (a tapped row navigates); no other surface is swept (the class
grows only by measurement). PINS: a journey cell at 390
touch, both themes: a real tap expands the group and the toggle's
computed background reads transparent at rest; the 1440 mouse pair
(hover paints, leaving clears); a unit cell reading the SOURCE through
the house's rule reader: both hover rules stand inside a
`(hover: hover)` media block and the two base rules outside it. MUTANTS:
the guard dropped (the tip: the fill sticks, 23 of 24); the guard wrapped
around the whole control block (the two base rules lost below the hover
line: the source cell reds naming them).

## 7. Item 7: the dead rules after the last `</style>`, and the scan

FINDING (the master, verified by a code review). MEASURED
(`cont/item7-tags-row/`): `ComposedResultDetail.vue` ends its last
`</style>` at line 3924; the base rule `.tags-below { display: flex;
flex-wrap: wrap; gap: 8px; padding: 0 24px; min-height: 22px }` stands
after it (line 3927). The built chunk carries ONE `.tags-below` rule
(the phone tier's `padding: 0 12px`): the base rule never shipped, dead
since `9628e6c6` (2026-11-04); `f9ce2e2d` (2026-11-05) set the 8 px gap
for the owner's pass on the dead rule. LIVE, the run `phn-tags#1`, four
tag chips: at 1440 the row computes `display: block`, `gap: normal`, no
padding; at 390 the same with `padding: 0 12px`; the chips stand EDGE TO
EDGE (0 px between neighbours), both themes. web-ui-reports' standing
law ("Severity and tags treatment": "tag chips render with 8px gaps")
has been unmet since. FOUND BY THE SCAN ON THE TIP:
`FilterGroupsEditor.vue` carries NINE rules after its `</style>` (the
member chips' four, the ungrouped section's five), dead since `20e93fa8`
(2026-11-04). The Settings' Filters section at 1440 and 390 (both
themes) shows the ungrouped rows unstyled (51 px tall: the name above
the picker, 15 px primary ink, no rule above); with the nine rules
emulated as written the rows read 34 px (the name beside the picker, 14
px secondary ink), the hint 13 px muted, a 1 px dashed rule above. The
member chips CANNOT render on the tip: a membership never persists
(RETURNED, below).
THE RULING: both files' dead rules MOVE inside their style blocks, as
written (no value change: the measure shows the authored layout whole,
tokens only); the second file's pair is the UI review's. THE GUARD
RAIL: a law of its own in the ratchet loop (the next free id, the L37
and L38 precedent), its grammar line named G8 (G7 is the queued
cross-file arm's letter): NO RULE OUTSIDE A STYLE BLOCK. The scan reads
each `.vue` file's top level: a block opens at a top-level `<template`,
`<script`, `<style` or custom block and closes at its matching closing
tag; a comment is not text (HTML `<!-- -->` or block `/* */`: three files
under `web/src` open with one before their first block); any other
non-whitespace text outside every block reds, naming the file and the
text's first line; a stray `</style>`, a `<style` opened inside an open
style block and an unclosed style block red each. Its known lists are EMPTY
(the remedy is the move); its fixtures are the pair and the near shapes
(a rule after the last `</style>`, one between two blocks, a stray
closer, a nested opener, an unclosed block: each red; a custom block, a
comment (HTML, or a block comment as a file header) or a `<script>`
after the styles: pass). THE BEFORE-RED
on the tip: the tree pin reds naming `ComposedResultDetail.vue:3927`
and `FilterGroupsEditor.vue:582`. PINS: the scan's fixture pairs; the
tree pin (every `.vue` under `web/src` passes; a self-check leg runs the
scan over the offending fixture in the same test); the computed-style
cell: the component's style blocks injected into a document, a
`.tags-below` element computing `display: flex`,
`flex-wrap: wrap`, `gap: 8px`, `padding: 0 24px`, `min-height: 22px`
(jsdom reads each; on the tip it reads `block`, `normal`, none); the
journey cell: the tags row at 1440 and 390 in both themes on a
journey-owned run with tags, the chips 8 px apart. MUTANTS: the rule
left outside (the tree pin and the computed-style cell red); the scan's
arm dropped (the fixture pairs and the self-check leg red); a value
changed in the move (the gap at 4: the computed-style cell reds: the
owner's pass); the second file left as it is (the tree pin reds naming
it). RETURNED (`cont/seed-fgroups.log`, `item7b-run.out`): the filter
groups membership never persists (`UpdateFilter` clears `FilterGroupID`
outside `scope=group`, since `7a334dd6`: the proposal's return).

## 8. The pins table, and the hazards

| # | Item | The RED oracle on the tip | The cells |
|---|---|---|---|
| 1 | Attachments preview | the payload unmounted below wide (9 of 9) | journey 390 touch both themes + the unit grammar, writers, kind rule, tiers |
| 2 | Attach picker panel | the panel at -25 (and -9) | journey 390 touch both themes, both mounts + the unit prop |
| 3 | Filter plus verb | the click's target the bar, no panel (8 of 8) | journey 390 touch and 1440 + the unit pointer, Enter, typed |
| 4 | Pane's keys, the step | 80 presses dead; two roots across a step | journey 1440 (the keys) and 390 touch (the step) + the unit dispatch, the gate |
| 5 | The sweep | the milestone panel 422; the desc panel -12 | the sweep cell 390 both themes + the two unit props |
| 6 | Stuck hover | the fill painted after the tap (23 of 24) | the journey 390 touch pair, the 1440 mouse pair + the source cell |
| 7 | Dead rules, the scan | the chips edge to edge; the tree reds naming two files | the fixtures, the tree pin, the computed-style cell, the journey tags row |

A9: the mutants run on the shared caches, each restored. A4: the test
mechanics are the implementer's. HAZARDS: (1) the attachments world is
the lane's own run with globals (never a seeded run whose badges other
journeys count); (2) both themes by the H1 recipe; (3) the sweep cell
seeds its own board, group and saved filters (idempotent); (4) the
touch-hover cell reads a REAL tap and the computed background at rest
(a synthetic pointer paints no `:hover`; the tip reds 23 of 24: a miss
is the node's re-key, re-run, never a loosened cell); (5) the pane-keys
journey places focus on the pane's bar; the step cell taps into the
sheet's body first (the engine's open law: RETURNED); (6) the tags-row
journey seeds a run with tags; (7) the computed-style cell injects the
style BLOCKS alone, never a slice from `<style` to the end of the file
(that slice would read the dead rule as shipped).

## 9. Zones, the deltas, the risks

Z1 `web/src/views/TestRunReportView.vue` (items 1, 4); Z2
`web/src/lib/reportHash.ts` (item 1); Z3
`web/src/components/defects/ResultDefectLinks.vue` (item 2); Z4
`web/src/components/filter/TorFilter.vue` (item 3); Z5
`web/src/components/milestones/MilestoneCombobox.vue` (item 5); Z6
`web/src/components/ui/TorPageHeader.vue` (item 5); Z7
`web/src/components/runs/TestRunGroupedList.vue` (item 6); Z8 the cells
(tasks 1 to 6): three new files (`reportAttachmentsSheet.spec.ts`,
`journey/report-attachments-sheet.e2e.ts`,
`journey/audit-phone-panels.e2e.ts`), the pane-keys, filter-plus,
attach-panel and touch-hover cells in their families, and the standing
pins re-pinned where they name the old law. Z9
`web/src/components/report/ComposedResultDetail.vue` and Z10
`web/src/components/settings/FilterGroupsEditor.vue` (item 7: the
moves). Z11 THE LAW (item 7): `web/tests/designLaw/laws.ts`,
`web/tests/designLaw/scan.ts`, `web/tests/designSystemLaw.fixtures.spec.ts`,
`web/tests/designSystemLaw.spec.ts`; Z12 its cells (the computed-style
unit cell, the journey tags-row cell, `composedResultDetail.spec.ts`'s
item 8 cell); Z13 its docs (`DESIGN.md`'s law list, `web/STYLEGUIDE.md`'s law paragraph).
NOT touched: the engine (`ui/TorPopover.vue`, `ui/TorSheet.vue`),
`AttachmentChip.vue`, `DefectView.vue`, the registry's views, every
`known/*.json`, every token, the journeys' `helpers.ts`, the seeds.
THE DELTAS (the first batch's precedent: a delta only for an item that
MOVES LAW): web-ui-reports, THREE MODIFIED (items 1 and 4: the
Attachments tab requirement, the hash grammar, the back law);
design-system, TWO MODIFIED (item 5: the edge clause and the sweep's
standing scenario; item 7: G8 and its scenarios, MODIFIED and not ADDED
because the ratchet/grammar requirement is the home of the scanner's
lines and of the ratchet's empty lists (the L21 precedent), while
web-ui-reports' tags law stands unmet, not moved). None for items 2, 3
and 6: L38's "the prop is the host's to pass" stands; the filter's law
already clicks the add action; a one-site CSS removal has no law to
state.
SHARED FILES: Z1 is the tree's hottest file; the first batch landed on
the worktree's tip (`dfc94a2d`, `web/tests` only) after this clone's
base: the implementer works on that tip and names any re-pin in a file
it touched (Z12's: `composedResultDetail.spec.ts`, item 7's tripwire).
Z3 IS ALSO the contrast batch's Z2 (`fix-contrast-sites-3`, items 3 and
6: style rules; this edit is one template attribute): ONE OWNER AT A
TIME, by OPENING: the lane that opens first owns the file; the other
rebases after that landing (no textual conflict). RISKS: the URL law
moves at the wide tier too (one entry per attachments pick; no segment
renamed); Z1 and Z11 are shared by every report and law change in
flight; the sweep's census grows by existing;
jsdom paints no `:hover` and reads no media query (items 6 and 7's tier
pins are the journey's alone); the revived rules change the Settings'
Filters pixels (the pair is the UI review's); the G8 scan reds any
future stray text with no list to land on (the remedy is the move).
