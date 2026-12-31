# Design: fix-tables-rest

Basis: `refine-shell-and-tables` R6 (one form for a column head: a rule, not a
component; the padding, the band and the sort control stay each host's);
`design-system`, "A column head has one form"; `web/STYLEGUIDE.md`, the same section;
the house method for a cell that needs a flex layout (`TestRunGroupedList.vue`, P1-A:
"EVERY CELL IS A TABLE CELL: the flex layout lives on the INNER wrapper; a td styled
display: flex is no cell"); the flat table's `num` heads (`TestRunTable.vue`). Baselines
are evidence, not files (D1).

## How it was measured

One build of `main` `05ae312c` (`just web bundle`), one seeded server (the journey
recipe's two seeds), Chromium at 390, 820, 1024 and 1440, a fine and a coarse pointer
(`hasTouch`). Every `th` and every cell of the first row: its box, its ink (the text
nodes' range rects), the computed `display`, `text-align`, size, weight and colour. Then
each cure was injected on the running page (CSS, and a script standing for the markup)
and all was read again. Logs, probes and readings: `~/.tmp-ci/tables-rest-spec-logs/`
(`measure-fine.json`, `measure-coarse.json`, `cure-*.json`, `align.json`, `sides.json`,
`measure/`). A size is the painted box in CSS px, x and width, or y and height; "ink"
is the words' box. Fine and coarse read the same unless said.

## The measured table

### 1. The wide Defects table (`RegistryLane.vue`, `RegistryRow.vue`)

Offered from 1024 up (D19); at 820 and 390 the list stands. Every head: 13 px, 500,
`rgb(89, 100, 99)` (Milestones' head), `text-align: left`, the band 35 tall.

| 1440 | box x, w | ink | the cell under it: box x to r, side |
|---|---|---|---|
| (the checkbox) | 228, 42.41 | none | 228 to 270.41, left |
| Title | 270.41, 443 | 278.41 to 305.41, control to 321.41 | 270.41 to 713.41, left |
| Category | 713.41, 100.14 | 721.41 to 774.41 | 713.41 to 813.55, left |
| Age | 813.55, 64.80 | 821.55 to 844.55 | 813.55 to 878.34, left ("3m") |
| Count | 878.34, 80.11 | 886.34 to 922.34, control to 938.34 | 878.34 to 958.45, RIGHT ("1×": 934.45 to 950.45) |
| Cases | 958.45, 77.75 | 966.45 to 1000.45, control to 1016.45 | 958.45 to 1036.20, RIGHT ("-": 1022.20 to 1028.20) |
| Last found | 1036.20, 111.92 | 1044.20 to 1107.20 | 1036.20 to 1148.12, left |
| Updated | 1148.13, 98.95 | 1156.13 to 1208.13 | 1148.13 to 1247.08, left |
| Status | 1247.08, 104.92 | 1255.08 to 1294.08 | 1247.08 to 1352: see the cell |
| Action | 1352, 80 | 1359 to 1398 | 1352 to 1432, left (the verb) |

- THE ROW stands 332.19 to 369.19 (37). Its cells, in order, each 332.19 to
  369.19 and 37 tall: the checkbox cell 228 to 270.41 (its label 339.73 to 358.73); the
  title 270.41 to 713.41 (its button 340.73 to 359.63); category 713.41 to 813.55; age
  813.55 to 878.34; count 878.34 to 958.45; cases 958.45 to 1036.20; last found 1036.20
  to 1148.12; updated 1148.13 to 1247.08; status 1247.08 to 1352, BUT 332.19 to 357.19
  and 25 tall; action 1352 to 1432 (its verb 338.19 to 362.19). Every one is a
  `table-cell` and draws its 1 px hairline at 369.19 but the Status cell: `.reg .dstate`
  computes `display: flex` and its hairline stands 12 px above the row's.
- THE STATUS GLYPH (`DefectStatusGlyph`, 12 tall) stands 338.19 to 350.19, centre
  344.19. The title's line (`.dname`'s box) stands 340.73 to 359.63 (centre 350.18), the
  verb 338.19 to 362.19 (350.19): the glyph 6 px above its row's line. The second row
  and the third read the same (25, 12, 6).
- THE HEADS' SIDE: Count's word starts at the column's left (886.34) while its values
  end at its right (950.45); Cases' the same (966.45 against 1028.20): 28 px apart.
- At 1024 (the table 228 to 1262): Title 264, 376; Category 640, 85; Age 725, 55;
  Count 780, 68 (the control 788 to 840: the column's whole content box); Cases 848, 66
  (the control 856 to 906); Last found 914, 95; Updated 1009, 84; Status 1093, 89;
  Action 1182, 80. The row and the Status cell read as at 1440 (25, 12, 6).
- At 820 and 390: no table (0 visible heads); the list's first row 748 by 52 at 820,
  386 by 47.69 at 390; neither `main` nor the document scrolls.

### 2. The dashboards' table widget (`WidgetRenderer.vue`, `.wtable`)

A scratch board of one `verdict-trend` widget, `display.form: table`, 24 columns wide.
The table fills its body; the head band is 23.5 tall (2 by 12 padding, line 19.5).

| Width | Table | Run (keep, left, sticky) | failed | broken | passed | skipped | unknown | Total (keep) | Pass rate (keep) |
|---|---|---|---|---|---|---|---|---|---|
| 1440 | 245 to 1415 | 270.28 | 111.52 | 124.73 | 124.73 | 136.08 | 153.09 | 102.06 | 147.50 |
| 1024 | 245 to 999 | 174.17 | 71.86 | 80.39 | 80.39 | 87.69 | 98.66 | 65.77 | 95.08 |
| 820 | 73 to 803 | 168.64 | 69.58 | 77.83 | 77.83 | 84.91 | 95.52 | 63.67 | 92.03 |
| 390 | 13 to 377 | 189.27 | hidden | hidden | hidden | hidden | hidden | 71.47 | 103.27 |

- Every head: 13 px (`--tor-text-xs`), weight 600, `rgb(89, 100, 99)`
  (`--color-text-muted`), sentence case, no tracking, `text-align: right` but the first,
  `position: sticky`. Its ink is 17 tall at every width (one line): at 390 "Total" and
  "Pass rate" wrap not. The rows stand 23.5 (the first 335.50 to 359 at 1440, 362.50 to
  386 at 1024, 354.50 to 378 at 820, 324.50 to 348 at 390); the cells take their
  column's width, the number cells `tor-nums`, right.
- So the widget differs from the form in one declaration: the weight. Its number heads
  already end with their values.
- Below 640 the five status columns are `display: none` (`WidgetRenderer.vue`'s own
  tier rule: the key, the total and the rate stay) and stay so.

### 3. Test runs grouped (`TestRunGroupedList.vue`, the wide tier from 1024)

Every head: 13 px, 500, muted, 36.5 tall.

| 1440 | box x, w (`col-*`) | ink | the cells under it |
|---|---|---|---|
| (the expander) | 245, 50 | none to the eye | 245 to 295 |
| Test run | 295, 266.95 | 307 to 356 | left |
| Triage | 561.95, 235.33 | 573.95 to 609.95 | left |
| Started | 797.28, 96 | 809.28 to 854.28 | left ("3y ago") |
| Duration | 893.28, 76 | 905.28 to 957.28, LEFT | run rows 893.28 to 969.28, RIGHT ("1.0s": 925.28 to 957.28); the GROUP HEAD's dash left, at 905.28 |
| Run totals | 969.28, 389.72 | 981.28 to 1043.28 | left (the counter bar) |
| Pass | 1359, 56 | 1376 to 1403, right | right ("0%": 1382 to 1403) |

- THE COLUMN is as wide as its head's word (76 = 52 + 24 padding): the word spans it,
  so today it meets the values' edge by accident. With the widest value the column can
  hold ("12m 04s", seven characters, `humanDuration`'s widest form under an hour) the
  column grows to 80, the value ends at 959.03 and the word at 955.03: 4 px short. An
  hour form ("12h 4m", unpadded) reads six.
- THE GROUP HEAD (264.50 to 305.50, 41 tall) prints `EMPTY_VALUE` in its Duration
  cell with no class: left, at the column's left edge, while every run row under it ends
  at its right. Its seven cells are the head's columns; its rate cell (`grate`) right.
- THE RUN ROW under it stands 305.50 to 350.94 (45.44): its seven cells are the head's
  columns (245 to 295; 295 to 561.95; 561.95 to 797.28; 797.28 to 893.28; 893.28 to
  969.28; 969.28 to 1359; 1359 to 1415); the Duration cell's line 318.27 to 336.27.
- At 1024: Test run 295, 211; Triage 506, 140; Started 646, 77; Duration 723, 76 (the
  word 735 to 787); Run totals 799, 308; Pass 1107, 53. The same two findings.
- At 820 and 390: no table (0 visible heads), two-line rows.

### 4. The flat table's `groups` branch (`TestRunTable.vue`)

No pixel: `TestRunsView.vue` renders `TestRunGroupedList` under `v-else-if="groups"`
and `TestRunTable` under the `v-else`, so the table mounts with `groups` null. Dead
since `b4a617ca` (2026-12-06). In the file: the props `groups` and `groupKeys`; the
helpers `keyValue`, `groupTitle`, `groupRate`; the `groups` arm of `keys`, `showLoadMore`,
the two windows' counts and `windowed`; the head row `<tr v-else>` printing `{{ k }}`
(raw keys); `<tbody v-if="groups">` with `tr.grow`; the narrow `<template v-if="groups">`;
the `grouped` class binding; the rules `.groupkey`, `.group-title`, `.grow-rate`; the
imports `TestRunGroup`, `ratioPct`, `pluralize`, `statusLabel`; the doc comment's line
"Grouped mode renders one aggregate row per group". `passRate.spec.ts`, "a group row
from the server's ratio", mounts it: the one test that mounts the dead branch; `listsScrollTables.spec.ts` reads the narrow group meta's `pluralize(` at source: the one source read of it (found by the code review, folded at the landing). The journeys'
`tr.grow[data-testrun]` and `.grow` are `TestRunGroupedList`'s rows and do not move.

### Under a coarse pointer

The registry's row stands 20 px lower (352.19; what grows above it under a coarse
pointer is not this change's) with the same boxes (25, 12, 6); the grouped list's
expander column is 68 wide (the toggle's floor), its other columns 18 px to the right,
`col-dur` 76 with the same two findings; the widget is identical at the four widths. The
cures are read under both pointers: the same.

## Rulings

**R1. A cell of a table stays a table cell.** The registry's Status cell takes back the
row's line: the three flex declarations of `.reg .dstate` (`display: flex`,
`align-items: center`, `gap: var(--tor-space-2)`) move to a wrapper inside the cell
(`span.dstate-in`) round the glyph; the `td` declares no display. The house method.
*Measured after:* the cell 332.19 to 369.19 (37), its hairline on the row's; the glyph
344.19 to 356.19, centre 350.19, the verb's 350.19 and the title line's 350.18. *Not
taken:* dropping the declarations with no wrapper: the bare glyph, a block in the cell,
then stands 342.73 to 354.73, its centre 1.45 px above the line's. No shared class and
no law: one host (Returned).

**R2. A number head stands on its cells' side.** A head over right-aligned cells is
right-aligned: it takes the cells' class (`num`), and the host's `th.num` rule says so.
A sortable head's control is one inline box and goes whole: word and mark end at the
values' edge, as the flat table's Pass head does today (its mark ends at 1403, the
values' edge). In the registry: Count and Cases take `class="num"` and `RegistryLane.vue`
gains `.reg th.num { text-align: right; }` (the row's `.reg .num` is scoped to the row).
In the grouped list: Duration takes `class="num"` (the file's own `th.num` rule), and the
group head's Duration cell takes `num` with its column's run cells. The other heads of
the six tables already stand on their cells' side (read: `sides.json`; Milestones'
"Actions" shows no word; Storage's first cell is a row header, read in order).

**R3. The widget's heads take the form's weight.** `.wtable th`: `font-weight: 600`
becomes `500`. Nothing else of the rule or the table moves (`refine-shell-and-tables`
R6: the padding, the band and the sort control are the host's). *Measured after:* the
band 23.5, the ink 17, the words 500; the columns shift by up to 3 px as the words slim
(1440: failed 111.52 to 108.44, Run 270.28 to 272.05; 1024: failed 71.86 to 69.88); the
table's width is the same at the four widths; at 390 "Total" and "Pass rate" keep one
line.

**R4. The flat table's `groups` branch is removed, not kept.** Item 4's inventory
leaves `TestRunTable.vue`; `TestRunsView.vue` passes neither `groups` nor `group-keys`;
the `v-if="!groups"` guards become unconditional; `passRate.spec.ts`'s group-row test
goes. *Why removed:* unreachable through its one caller since 2026-12-06; no standing
requirement names it; its heads print raw keys; nothing plans a route to it.

**R5. J4 reads six tables, their sides and the Status cell.** `journey/table-heads.e2e.ts`:
- a sixth host, the widget: the cell makes a scratch board (one `verdict-trend` widget,
  `display.form: table`), opens it and reads `[data-testid="widget-table-<id>"] thead`;
  the board is deleted by name before the create, in the body's `finally` and in an
  `afterEach` (`web/tests/visual/dashboardsTooltip.vis.ts`'s law); the head's height pinned at 23.5;
- over every host, THE SIDES: each head that shows a word computes the `text-align` of
  the cells under it (the row's cells read in order, row headers included; the grouped
  list read on a run row and on the group head; a column with no cell in the row read
  is passed over; `start` reads as `left`, `end` as `right`, under `ltr`);
- on the Defects host, THE CELL: the Status cell computes `display: table-cell`, its
  bottom edge stands within 0.5 px of the row's other cells', and its glyph's centre
  within 0.5 px of the row's line (the title's or the verb's).

**R6. The pair gains 1024.** The narrowest tier where the registry's and the runs'
heads stand (Count 68 wide there); lot 2a's code review named the tier's absence.

## Pins and mutants

Each cell is written first and seen red at the base. J4 is the journey cell of R5; U1 a
unit cell.

| Item | Cell | Asserts | Mutant that reds it |
|---|---|---|---|
| 1 | J4, the sides | the Count and Cases heads compute `right`, as their cells | `class="num"` dropped from Count (or Cases); the `.reg th.num` rule dropped |
| 1 | J4, the cell | the Status cell is a `table-cell` ending on the row's line, its glyph centred on the row's line (the title's or the verb's) | `display: flex` back on the `td` (the wrapper's declarations moved up) |
| 2 | J4, the form | the widget's heads compute the Milestones head's size, weight, colour, case and tracking; the band 23.5 | `.wtable th` at 600 again |
| 3 | J4, the sides | the Duration head computes `right`, as the run rows' cells and the group head's | `num` dropped from the Duration head; `num` dropped from the group head's cell |
| 4 | U1 | `TestRunTable.vue` declares no `groups` or `groupKeys` prop and imports no `TestRunGroup`; `TestRunsView.vue` passes neither | the prop and its branch back |

J4 at the base: red on the widget's weight, on Count, Cases and Duration's side, and on
the Status cell's three reads; the other hosts' sides green (read before the code: a
red outside this count goes back to the master). U1 lives in `passRate.spec.ts`, where
the dead branch's test stood.

## What it costs

- Item 1: at 1440 the Count and Cases words move 12 px right (886 to 898, 966 to 978),
  their marks ending at the values' edge (950.45, 1028.20); at 1024 nothing moves (the
  control already spans the column). A 12 px stretch of hairline appears under every
  row's Status cell, and its glyph moves down 6 px (338.19 to 344.19). No row grows.
- Item 2: the widget's head words slim; the columns shift by up to 3 px; no height.
- Item 3: with the seed's values no pixel moves in the head (the word is the column's
  widest content); with the widest value the word ends with it (4 px). The group head's
  dash moves from the column's left edge to its right (41 px at 1440).
- Item 4: no pixel; about 110 lines leave `TestRunTable.vue`.
- Nothing scrolls sideways that did not; no control, word or colour moves.

## Evidence (A18, the full form)

Pixels move in three tables: the UI review is owed in its full form over a pair. The
committed recipe is the pair cell of `journey/table-heads.e2e.ts`: the six hosts and
Milestones, at 1440, 1024 (R6), 820 and 390, light and dark, shot before any assertion.
The before at `05ae312c` on `main`, the after at the tip, one binary each; each side's
log names its commit and every shot's sha256. The reviewer opens every shot that differs
and reads the heads' computed form, the sides and the cell. NO BASELINE IS RETAKEN:
`defects` shows the list anatomy, `runs` the flat table, `board` a board without a
table-form widget, `coarseFloor` the grouped list at 390 where no head stands.

## Zone

One lot, one lane. Tests and documents counted (D1); no baseline.

| Item | Files |
|---|---|
| 1 | `web/src/components/defects/RegistryLane.vue`, `web/src/components/defects/RegistryRow.vue` |
| 2 | `web/src/components/dashboards/WidgetRenderer.vue` |
| 3 | `web/src/components/runs/TestRunGroupedList.vue` |
| 4 | `web/src/components/TestRunTable.vue`, `web/src/views/TestRunsView.vue`, `web/tests/passRate.spec.ts`, `web/tests/listsScrollTables.spec.ts` (the code review's fold) |
| 1, 2, 3 | `web/tests/journey/table-heads.e2e.ts` (J4, the pair) |
| 2 | `web/STYLEGUIDE.md` ("A column head has one form": the widget leaves "Not yet on it"; the sides; the journey's six hosts) |

Ten files. No active change holds any of them. The `web/src` diff is CSS and
markup: no handler, `tabindex`, route or store.

## Returned to the queue

- A law that no `td` declares a flex display (a scan like L32): `.reg .dstate` is the
  one wide-table host, cured here; the Settings rows set `display: block` on their cells
  by ruling (`fix-touch-floors-settings` R1), so the law would carry an exemption for
  one finding. It returns when a second host appears.
- `RegistryLane.vue`'s five `vue/require-default-prop` warnings (lot 2a's code review,
  Q3): not a table item.
- Compare's column heads (`.pvt-h`, `.cmv-pdelta-table th`): the report's type scale, a
  form of their own to rule.

## Unsure of

- Q1. The group head's Duration dash is ruled into item 3 (one column, one class). If
  the master reads it as a fifth item, its pin is the same J4 cell.
- Q2. The pair's 1024 (R6) widens the committed recipe's shot list from 36 (six slugs, three widths, two themes) to 56 (seven slugs, four widths).
- Q3. U1's home: `passRate.spec.ts` keeps the count at nine; a file of its own makes ten.
