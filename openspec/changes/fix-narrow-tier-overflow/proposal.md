# Fix seven narrow-tier overflow and floor sites in one batch: the group row's wrap and verbs' floor, the milestone panel's title, the Attachments sheet's chip verbs, the milestones table at 1024, the interactive entity ids' face, the registry's chip column, the Attach verb's own hover (seven items, one lane, one code review, one UI review)

## Why

THE BATCH LAW (AGENTS.md, A16 to A19): like items batch into ONE
change — one proposal, one spec with a section per item, one
implementation lane, one code review, ONE UI review where pixels move;
the batch names every item it absorbs and every item it returns. THE
CLASS: the phone and tablet tiers' overflow and floor sites the three
landed batches' reviews returned (the ledger's beats of Dec 10 and 11:
Dec 10: the contrast batch's spec
landing and its close; the phone batch's UI review that night and its close
the next morning; Dec 11: the server defect's UI review beat, which queues
the group row; the records
`_work/briefs/ui-review-fix-phone-tier-report-and-picker-defects.*.md`
and `ui-review-fix-contrast-sites-3.prereview-glm54.md`). Seven items,
EACH MEASURED FIRST on a build of the tip `22754d2c` (the dispatch's
tip `31582a27`, one ledger beat earlier: `FOLLOWUPS.md` alone between
them), both themes, by this lane: the hit areas by `elementFromPoint`
walked from each centre (never a computed height), the faces and boxes
computed, the pairs by the lane's own sRGB compositing of the painted
chain, axe; the evidence under `~/.tmp-ci/nto-spec-logs/` (design 0).

THE SEVEN MEASURES ON THE TIP (the numbers, design 0):

| # | Site | On the tip |
|---|---|---|
| 1 | Filter groups editor's group row, 390 touch | the three verbs hit 24 by 24 on every row; a one-member row with a wide chip splits them (Move up and Move down on the chips' line, Delete alone under) |
| 2 | The milestone panel's long name | a 97-character name shows 236 of 614 px; no `title` on the row or the span |
| 3 | The Attachments chip's island verbs | no accessible name on any verb (axe `button-name` critical: 2 for a text file, 3 for CSV or HTML) on the sheet and the wide plane; 44 by 44 at 390 touch, 24 by 24 at 820 touch (the sheet) and 1024 touch (the plane) |
| 4 | The milestones table at 1024 | the document 1080 in 1024 (56 over) with the demo's two names, 1228 (204) with a 97-character name; the touch layout viewport widens to it; the expand verb and the row menu's trigger 24 by 24, the run link 8 by 20 at 1024 touch |
| 5 | Interactive entity ids | the History chip IBM Plex Sans 13 px / 19.5 px; the styleguide's copy chip and text-mode copy 15 px / 22.5 px; the span and link modes JetBrains Mono 12 px |
| 6 | The Detectors registry's chip | 121 and 120 px in the 128 px id track on the real rows (7 and 8 px spare), 125 on the scratch mount (3 px) |
| 7 | The Attach verb's own hover on the cursor row | 4.5028 dark on `#646d6d` (the single layer under the same label 7.0801); 10.2345 light |

## What Changes

One lane, one code review, one UI review, one landing by strict
pathspec. The items, in the dispatch's order:

- **1. THE GROUP ROW AT THE PHONE TIER** (`FilterGroupsEditor.vue`):
  the three icon verbs (Move up, Move down, Delete group) move into ONE
  container carrying the row's right alignment by its own auto margin
  (the spacer span goes), so they wrap as a unit or stand together,
  never split; under `(pointer: coarse)` each stands 44 by 44 by its
  own box, never `.tor-hit` (three verbs 8 px apart: a later sibling's
  band eats the inset). Measured emulated at 390 touch: every row one
  line, right-aligned, each verb 44 by 44; the rows grow by the verbs'
  line alone (148 to 168 for five and three members, 72 to 124 for two,
  73 to 92 for one); at 1440 with a mouse nothing moves (24 by 24, on
  the name's line).
- **2. THE MILESTONE PANEL's LONG NAME** (`MilestoneCombobox.vue`): each
  milestone row carries its whole name in `title` (the house's pattern
  for an ellipsis: the trigger's own title, the table's name cell); the
  create and clear rows carry none.
- **3. THE ATTACHMENTS SHEET's CHIP VERBS** (`AttachmentChip.vue`): every
  island verb takes `title` and `'aria-label'` through `island-props`
  (the text its wrapper span carried; the wrapper's own title goes, one
  tooltip), and the chip's floor rules move from the width line
  (`max-width: 640px`) to `(pointer: coarse)`; the compact tier's
  `max-width` on the mime stays on the width line. Measured emulated:
  axe `button-name` zero on every mount; 44 by 44 at 390, 820 and 1024
  touch; at 1440 with a mouse the verbs stay 24 by 24 and the row 32.
- **4. THE MILESTONES TABLE AT 1024** (`MilestonesTable.vue`,
  `MilestoneRowMenu.vue`): (a) the wrap takes `position: relative`, so
  the Actions head's screen-reader text (absolutely positioned, its
  containing block the document's on the tip) is clipped by the wrap's
  own scroll guard with the table: the document reads 1024 (measured
  emulated, both names); (b) under `(pointer: coarse)` the expand verb
  and the row menu's trigger take the house's band (`tor-hit`) and a 44
  wide box: 44 by 44 on the tablet's table with the row unchanged at
  54 (measured emulated).
- **5. THE INTERACTIVE ENTITY ID's FACE** (`TorEntityId.vue`): the
  interactive reset's `font: inherit` (which outranked the root's size
  and line-height by order and the `.tor-mono` family by specificity)
  is replaced by `font-weight: inherit` alone; the family returns by
  `.tor-mono`, the size and line-height by the root rule. Measured
  emulated: the History chip 117 by 18 to 107 by 18, the styleguide's
  copy chip 142 to 122, its text-mode copy 114 by 22.5 to 95 by 12.
- **6. THE REGISTRY's CHIP IN ITS COLUMN** (`DetectorsSection.vue`):
  ABSORBED BY ITEM 5 (the face is the cause: a fixed track is cut for a
  constant-width chip, and only the mono face is constant): with the
  grammar's face the chip stands 107 px on both real rows (21 px spare
  in 128); the track stays `8rem`; its comment, stale a third time, is
  re-taken with the dependence and the numbers (A13's class, folded
  here by A16); a journey cell reads the real component's rows over a
  mocked listing (the registry lists nothing on an anonymous server).
- **7. THE ATTACH VERB's OWN HOVER** (`base.css`, the button family): in
  the dark theme the ghost family's hover paints its wash over
  `--color-bg-overlay` (a `background-color` under a flat
  `background-image` layer, the entity-id chip's shape; the danger
  family's dark-only rule is the precedent): the hovered verb's ground
  is its own, so the doubled wash is hidden under it. Measured: dark
  7.0801 on the cursor row (the family's own hovered pair on the
  overlay: the single layer), the planes that paint the overlay
  (popovers, dialogs, menus) pixel-identical, off them in dark the box
  lighter (the canvas `#373d3c` to `#465050`); the
  light theme untouched (10.2345 on the cursor row). THE FAMILY's
  MARGIN, ruled: at least 7:1 wherever a ghost verb sits.

**RETURNED, never absorbed (design 8):** the phone tier's own
milestones rows (the expand verb and the trigger 24 by 24 at 390 and
820 touch: the band eaten by the row's own lines, the box floor growing
every row 44 to 64: a TorListRow budget ruling, both shapes measured);
the milestones run link (8 by 20 at 1024 touch, 28 by 18 at 390: a text
link in a dense row); the registry chip's coarse hit (42 of 44 at
390); a long milestone name on a touch device (no `title` is reachable
there: the panel, the table and the trigger all carry one); an id at
11 px in the Defects tab (a host's `.rdt-idc` override below the
content floor); the danger family's doubled wash (unread, a hypothesis).

## What does NOT change

- No token: `tokens.css` and `brand.css` are untouched (item 7 names
  two standing tokens; no colour is invented). No grammar line, no
  list, no waiver. The vocabulary gate is green.
- On a fine pointer no pixel moves at items 3, 4 and 7's light theme, nor at item 1's 1440
  tier (measured; at 1024 item 1 heals the five-member row's split, its letter's own scope); items 5 and 6 move every interactive id's box on
  every pointer by their own ruling (the grammar's face and size); item
  2 adds an attribute no pixel shows; item 7 moves the dark theme's
  hovered ghost box off the planes that paint the overlay: the canvas,
  cards, sheets and fullscreens (listed for the UI review).
- The picker files are not touched (`TorGroupByPicker.vue`,
  `TorFilterPicker.vue`, `TorFilter.vue`, `ResultDefectLinks.vue`,
  `TorFilterLane.vue`), nor `ui/TorPopover.vue`, `ui/layers.ts`,
  `ui/TorDialog.vue`, `ui/TorSheet.vue`: the picker batch's fix round
  owns them. Two of this change's files stand in that batch's zone map
  still (`MilestoneCombobox.vue`: its Z4; `milestoneCombobox.spec.ts`:
  its Z7; the fix round landed without touching either): one owner at a
  time, the master's order before this lane opens. That batch closed at
  `6ae1ba59` while this round ran: the order is met.

## Impact

- **Zones (design 7):** `settings/FilterGroupsEditor.vue` (item 1);
  `milestones/MilestoneCombobox.vue` (item 2; the picker batch's fix
  round, landed since the measured tip, left it untouched);
  `report/AttachmentChip.vue` (item 3); `milestones/MilestonesTable.vue`
  and `milestones/MilestoneRowMenu.vue` (item 4; the second a named
  extension: the table's own row control); `ui/TorEntityId.vue` (item
  5) and `detectors/DetectorsSection.vue` (item 6: its comment);
  `styles/base.css` (item 7: one rule); their unit cells, seven journey
  files (one new), the docs and the styleguide's eight entity-id
  baselines and every baseline that shows an interactive id (design 7,
  Z9).
- **Specs affected:** `design-system` (MODIFIED "The coarse-pointer
  floor reaches the named sites" and "The milestone picker's panel is a
  dialog over its list"; ADDED "A List table's wide wrap is the
  containing block of its rows' positioned parts" and "A ghost verb's
  hover keeps the family's margin on any ground"); `web-ui-settings`
  (MODIFIED "Grouped saved filters"; ADDED "The Detectors registry's id
  column keeps the chip room"); `web-ui-reports` (MODIFIED "The
  Attachments tab is the globals master-detail"); `web-ui-shell`
  (MODIFIED "One entity id rendering"); `web-ui-defects` (MODIFIED "The
  defect picker's Attach verb reads the hover tier on the cursor's
  row"). Every MODIFIED block is cut from its main spec's own bytes by
  the lane's script (`build-deltas.py`, `--check` the proof), each a
  pure addition: zero words lost.
- **The landing's proof:** the focused cells green; the named mutants
  red at their cells (design 5); `openspec validate
  fix-narrow-tier-overflow --strict`; the vocabulary; the UI review
  reads the pairs (both themes; 390, 820, 1024 and 1440; touch and
  mouse where an item names them).
