# Design: fix-touch-floors-settings

Measured on `main` `4e210892`: one build whose sources equal it, two seeded servers (one
without sign-in, one with), Chromium's touch emulation, 390 by 844 and 820 by 1180, light
theme. Logs, scripts, readings and shots: `~/.tmp-ci/tf-settings-spec-logs/`
(`base.json`, `cure6.json`, `t8.json`, `tic.json`, `tools/cure.css`, `shots/`). `cure6.json` still reads "visible" 38 tall at 820; `t8.json` reads Labels after the last rule, none short. Requirement sources with a hidden source open was read before the cure only: lot 1 reads it.

## How it was measured

The walk and the 25 points of `touch-floors.e2e.ts`: from a control's centre, 1 px at a
time, while `document.elementFromPoint` answers with it. 55 states: every section of both
scopes, every section of Preferences, their forms, questions and dialogs open.
Then the cure was injected as CSS, with a script standing for the markup, and all was
read again. Notifications, detectors and channels were staged by mocked answers.

After the cure no state has a short control or a lost point, but for the controls that lie
under Link types' open icon picker, which is a layer. No section scrolls sideways at 390 or
820, nor at 320 in the nine sections read there (those under "What it costs", and Connection).
A size below is the painted box, width by height; the hit equals it within 1 px unless said.
"i" marks an icon-only control.

## Rulings

These are the spec lane's, for the review and the master to confirm.

**R1. A table that does not fit becomes rows.** Three lines of behaviour:
- the first line holds the name and, at its right, a single verb (or Label kinds' status);
  several verbs stand on a last line of their own, from the left;
- then a line for each other column: the column's word, muted, in an 88 px lane, and the
  value beside it, whole. An input takes the lane's full width; a confirm question takes a
  full line;
- the head row is hidden from the eye only. The table stays a table to a screen reader:
  its rows, cells and column heads keep their roles, WRITTEN in the markup (role table, rowgroup, row, columnheader, cell), since a changed display can drop them in an engine we did not read. The column's word is drawn with an empty spoken alternative (content: attr(...) / ""): a cell's name is its value alone, and the word comes from the column head. The word wears the interface's sans face and the muted text in every row, also where the cell's value is mono.

One rule in `base.css`, worn by the nine tables; no table writes its own. It is keyed on a marker class of its own, never on `.tbl`. The prototype won by `#main`; the components' scoped rules (`td`, `.namecell`, `.upd`, `.rm`, `.acts`: padding, border, nowrap, width) beat a plain class rule, so the marker repeats itself as `.tor-row-on` does, or the scoped rule stands above the table's tier alone. No id, no `!important`.
Rejected: `TorListRow`. These rows hold inputs, switches and questions, not a link to a
page, and a second markup beside the table would double every form.

**R2. Where the rows begin.** At 640 and below for five tables; below 1024 for four:

| Table | In 366 (390) | In 732 (820) | Rows from |
|---|---|---|---|
| Runtime settings | 746 | 746 | 1023 down |
| My notifications | 601, in 334 | 601, in 428 | 1023 down |
| Label kinds | 587 | 732, fits | 1023 down |
| Milestone sources, project | 498 | 690 | 640 down |
| Template variables | 475 | 475 | 640 down |
| Value types' property keys | 472 | 732 | 640 down |
| Requirement sources, project and Global | 422 and 446 | 690 | 640 down |
| My tokens | 781, in 334 | 781, in 428 (read by lot 4 with a name of five words, three scopes, two projects, three dates) | 1023 down |
| Import preview, the changes | about 50 px left for "Before → after" | fits | 640 down; the key is the name, the op stands at its right |

Milestone sources at Global fits at 390 (355) by breaking its words: a row stands 405 to 425
tall in columns three letters wide. It takes the rows with its project form.
Label kinds fits at 820 today, but its four chips wrap in a narrow column: with the
floor a row is 134 tall as a table and 126 as rows, on one line of chips.
The others stay tables at 820, where rows would make Requirement sources and
Milestone sources one and a half to two times as tall for nothing. They get 45 px rows there (44 and the
hairline, as `TorListRow` stands).
The style guide's List body (rows below 1024) is about list pages; a table inside a
Settings topic follows this ruling, and the guide says so.
Not changed: Metrics' columns and a label's value types, which fit at 390, and My sessions.
My sessions stays a table; in a section under 320 px wide its time columns wrap (lot 4's
review: it stood 298 px in 264 at 320 once its times took their wide words).
At 320 Metrics' select narrows from 220 to 168 px, and a label value type's to its cell.

**R3. The floor, as it stands.** The rulings of `fix-touch-floors` hold unchanged: 44 px of
height, and of width for an icon; the exempt three; a band never takes a neighbour's tap,
and the cure is room. Cures: **B** the band (`tor-hit`), **S** the square, **W** 44 wide by
its box with the band, **G** more room, then B, **X** a 44 px box. Several verbs of a row
(`tor-cell-verbs`) carry their room themselves: 10 px above and under each, set by the shared
rule for a verb 24 px tall, so two lines of them stand 20 px apart; a verb of another height
sets its own.

**R4. Where a box may grow (X).** Four places only: the icon picker's icons (a grid without room), a report tab's chip (it holds a line with controls), Link types' order pair, and its open or closed label and remove verb (rows of small fields). A detection type's row is the standing "row that is itself the control". Two widths move with the layout and are no floor: a text field gives or takes width on its line (Link types' label 229 to 127 at 820), and a segment of Defaults takes its label's one line (88 to 128 at 820), and at 320 the grouping switch gives up side padding to keep its labels on one line. Link
types' order pair changes from two stacked arrows of 22 by 14 to two side by side, 44 by 28:
stacked, two floors would need 88 px of row.

**R5. The "agent guide" link** (`MyTokens`) stands in a sentence but is laid out as a block of its
own, so the walk reads it as a control. It takes the band and 12 px under its
paragraph, rather than a new exemption.

**R6. Absorbed**, since the lots open the same files: the API key field at 820; the Value
column at 820 (R2 cures it); the three disabled pickers in Spaces without a name (axe
`label`, critical), each named by its own words and its project ("Assign to", the project's name): the bucket's title would give every picker the same name. The name stands on the field that takes focus, enabled or disabled. The allowance `SPACES_PICKER` and the
constant `SERVER_WIDTH_AT_390` of `settings-sections.e2e.ts` go with their causes. Detection policy's h4 heads under an h2 become h3 (`DetectionPolicyForm`, `DetectionPolicyActiveTypes`): their classes set the look, no pixel moves, and axe's `heading-order` is gone from the lot's evidence, which asserts it. The export card at 320 (lot 4's review, F3): `.what`'s 260 px least width stood 17 px past a 264 px topic on Connection & data and into the card's own padding on General and Server; it takes `min(260px, 100%)`, and lot 4's two `fixme` cells (K7 on Connection & data at 320) run again.

**R7. Kept apart.** `fix-filter-chip-touch`: its chips stand in the filter bar of the lists,
never in Settings, and one target for a chip changes what a tap does. The Detach micro:
its floor landed; what is left is a question off the screen, in `ResultDefectLinks`.

## The measured table

Same box at 390 and 820 unless said.

### Lot 1

| Control | Box today | Cure and target |
|---|---|---|
| Runtime settings, Template variables, Requirement sources: Delete | 24x24 i | W, 44x44 |
| their Add and Save (disabled at rest; read enabled by paint) | 28 tall | B |
| Requirement sources: Add source | 117x28 | B |
| Requirement sources: On, Hide | 38x24, 49x24 | B, G |
| Requirement sources: a hidden source's "show" (`.unhide`) | 38x18 | B, 12 px of block margin on its chip |
| Milestone sources: Add rule, Close, the form's Cancel | 99x28, 82x28, 28 tall | B |
| Milestone sources: On, Hide, Edit, Delete | 24 tall | B, G |
| Milestone sources: move earlier, move later | 34x24 i | W |
| Milestone sources: "Pin auto explicitly" | 126x24 | B |
| Milestone sources: the delete dialog's Cancel, Delete | 62x24, 69x28 | B |

### Lot 2

| Control | Box today | Cure and target |
|---|---|---|
| `InheritableSetting`: Inherit, Manual | 63 to 78 x 24 | B; the row's gap 20 |
| `InheritableSetting`: "all layers", "hide layers" | 57 to 67 x 20 | B |
| `CaseVersionLabelForm`: the three kinds of key | 41 to 100 x 24 | B |
| `ResolutionPolicyForm`: the modes | 67 to 103 x 24 | B |
| `LabelKindRegistry`: Move up, Move down, Rename, Reset | 24x24 i | W; the name's line 44 |
| `LabelKindRegistry`: a named kind's name (it renames) | 37 to 84 x 23 | B |
| `LabelKindRegistry`: the offers and "visible" | 42 to 75 x 22 | B; 22 px between two lines of chips |
| `LabelKindRegistry`: Reload | 36x24 i, hit 36x45 | W |
| `PropertyTypeRegistry` at 820: Cancel takes 2 of 25 points of the type select | | G, 22 between the editor's lines |
| `DetectionPolicyForm`: the help link | 178x20 | B |
| `DetectionPolicyActiveTypes`: a type's label | 20 tall in a 28 row, hit 29 at 820, 5 of 25 points lost | X, the row 44 |

Its chips wrap at 390: the fourth ("case label") must start under the first, not under the
column's word. The prototype did not do that; it needs one wrapper in the cell.

### Lot 3

| Control | Box today | Cure and target |
|---|---|---|
| `ReportDefaultsForm`: a tab's move and remove | 20x20 i | W in a chip 44 tall |
| `ReportDefaultsForm`: add a tab; add a level; add a grouping | 91x25, 61x26, 116x26 | B; 20 to 22 px between lines |
| `ReportDefaultsForm`: remove a level | 22x31 i | W |
| `MetricsSettingsForm`: remove, Add column | 24x24 i, 133x30 | W, B |
| `FilterGroupsEditor`: the group's name | 55 to 61 x 23 | B, 12 px over the row |
| `FilterGroupsEditor`: Add | 71x28 | B |
| `LinkTypesEditor`: the error's dismiss | 24x23 i | S |
| `LinkTypesEditor`: the order pair | 22x14 i | side by side, 44x28, B |
| `LinkTypesEditor`: icon, remove | 30x28 i, 22x20 i | W; X |
| `LinkTypesEditor`: the picker's 30 icons | 26x26 i | X, 44x44, five in a row at 390, ten from 641 |
| `LinkTypesEditor`: the open or closed label; Add type | 104x21, 101x28 | X; B |
| `LinkTypesEditor`: the row, under a finger | with those boxes, wider than its card at 744, 768, 1024 and 1180 | wraps at every width (the remove verb at the right above 640); at 640 and below the key gives width, 108 to 150 |
| `SpacesSection`: Rename, Delete, Save, Cancel | 56 to 78 x 35 | B; 22 px between the card's lines |
| `SpacesSection`: a member's Move, Ungroup, Keep | 24 tall | B, G: 20 px between lines |
| `SpacesSection`: the bucket's pickers; Keep under the move picker | 8 from the name, 6 from the next; 8 | 8 from the name, 20 from the next; 12 |
| `SpaceIconEditor`: Set icon | whole at `bde9e1d4` (hit 45) | none: untouched |
| `VirtualProjectsSection`: New, Edit, Delete, Cancel, Save | 51 to 149 x 35 | B; 22 px between lines |

### Lot 4

| Control | Box today | Cure and target |
|---|---|---|
| `DefaultsSection`: the three switches (Table, Cards, List, ...) | 56 to 170 x 32 | B. As `AppearanceSection`: no clip under a coarse pointer, the end segments carry the corners, a label keeps one line; the label stands over its control at every width (at 1024 the control column is 228 and the grouping switch 300) |
| `NotificationsSection`: Subscribe; Mute, Unmute; Delete | 109x28; 24 tall; 24x24 i | B; B, G; W |
| `MyTokens`: Mint token; Revoke; the dialogs' three verbs (Cancel, Mint, Done) | 118x30; 24x24 i; 30 tall | B; W; B |
| `MyTokens`: "agent guide" | 68x20 | B, G (R5) |
| `MySessions`: Revoke | 24x24 i | W, rows 45 |
| `ConnectionDataSection` at 820: the key field ends at 828, its pane at 804 | 260 wide | it takes its slot's width, 260 at most: ends at 772 |

### Lot 5

Measured by lot 5 at `bde9e1d4` on its 14 views at 390 and 820 (538 live controls, 160 short; 320 by the pair), `base-short-controls.txt`. The hit is where a tap lands.

| Control | Box today | Cure and target |
|---|---|---|
| `DetectorsSection`: the tier picker (All, Space, Project) | 58 to 86 x 33, hit 34 (31 at 320) | B, 45 |
| `DetectorsSection`: New detector | 120 x 24, hit 43 at 320 | G: the bar's two lines 16 apart, 45 |
| `DetectorsSection`: Preview, Activate | 68 and 70 x 24, hit 39 and 40 at 390 | B; G: under 640 the verbs are the row's last line, so the row takes 20 of block padding (40 between a verb and the next row's chip) and its wrapped verbs 22; 45 |
| `DetectorsSection`: Reload | 36 x 24 i | W, 44 x 24, hit 44 x 44 |
| `DetectorEditor`: the tier buttons (Space, Project) | 68 and 76 x 33, hit 34 | B, 45 |
| `DetectorEditor`: the fold's head, "Description and config schema" | 366 (770) x 34, hit 34, 35 | B, drawn from the editor's scope until `TorCollapsible` carries it; 44, 45 |
| `DetectorEditor`: "2 problems" | 107 x 24, hit 40 | B; G: 8 under the label row; 44, 45 |
| `DetectorEditor`: a refused global's mark (two at 390, 41.7 tall; one line at 820, 22.8) | 366 (539, 590) x 22.8 to 41.7, hit 23, 24 (42, 43) | B; G: 24 between the marks, 8 over them; 44, 45 |
| `DetectorEditor`: the last trail row's View; at 320 "Back to the draft" | 50 (120) x 24, hit 37 (28) | G: 16 over "Show N more versions"; 22 between wrapped verbs; 45 |
| `DetectorPreviewPanel`: "Go to the problems", "Go to line 3, column 17" | 258 to 505 x 22.8, hit 24 | B; G: 6 over it under the quoted error; 44, 45 |
| `DetectorPreviewPanel`: a result link (80 x 12 at 320 and the mismatch's) | 80 x 18, hit 19 (16) | B where they stand, until `TorEntityId`'s link mode carries it; 45 |
| `DetectorActivateDialog`: Close, Cancel, Activate detector; answered: Close | 28 x 28, 69 x 28, 136 x 28; 62 x 28, hit 44 | whole at the base: nothing |
| the id chip (`TorEntityId`) in a detector's row | 107 x 18, hit 43 | its coarse inset 14 instead of 13 (the padding box is 16: 16 + 2 x 14); 45; its hit moves on the Detectors views alone |
| `ExportImportCard`: Export, Import | 88 x 30, 102 x 30, hit 31 | B, 45 |
| `ExportImportCard` at 320: `.what`'s 260 px least width | 17 past a 264 px topic on Connection & data, into the card's padding on General and Server | `min(260px, 100%)`: the card 191 to 212; nothing moves at 390 and up (R6) |
| `ImportPreviewDialog`: Cancel, "Apply 2 changes" | 73 x 30, 134 x 30, hit 30 | B, 45 |
| `ImportPreviewDialog`: the list of changes (R1 and R2's ninth table) | a table squeezed into 390: the dialog's body 1,184 tall | rows at 640 and below (the body 413; 1,205 to 461 at 320); above the tier a real cell under a finger, 45 at the least and growing with its lines, the pair's wrapper drawing no box in the table |

Already whole: Appearance, Profile, the sections' strips, the scope switch, every `.tor-btn`,
the filter groups' row verbs, the confirm strips, Server's health link.

### What it costs

Height of the section, in px. The rows' own heights are in brackets.

| Section | 390, before to after | 820, before to after |
|---|---|---|
| Labels and properties | 5,044 to 6,884 (a kind 121 to 213, a key 173 to 244) | 3,274 to 4,399 (65 to 126) |
| Milestone sources | 2,491 to 1,791 (410 to 243) | 900 to 900 |
| Requirement sources | 489 to 766 (83 to 227) | 317 to 349 (39 to 45) |
| Server | 1,323 to 1,280 (115 to 110, 131 where a value wraps) | 1,178 to 1,114 (115 to 110) |
| Reports, Report defaults | 1,216 to 1,370 | 978 to 1,051 |
| Link types | 636 to 704 | 310 to 310 |
| Detection policy | 1,760 to 1,820 | 1,215 to 1,355 |
| Spaces | 928 to 1,012 | 727 to 811 |
| Preferences, Defaults | 965 to 965 | 814 to 965 (the label over its control) |
| Preferences, My notifications | 329 to 627 (74 and 57 to 230 each) | 308 to 606 (the same) |
| Preferences, My tokens | 458 to 616 (57 and 120 to 157 and 197) | 422 to 559 (to 157 and 176) |
| Preferences, My sessions | 272 to 272 | 198 to 208 (40 to 45) |
| JS detectors | 586 to 658 (24 more a row) | 328 to 400 (a row 66 to 90) |
| The detector editor's form (as Edit; New +12, a version viewed +22, two problems +52, the preview +34) | 990 to 1,012 | 883 to 905 |
| The import preview's body (two changes) | 1,184 to 413 | 284 with a mouse; with a finger its rows stand at 45 at the least |

Link types between those two widths (lot 3's fix round): 310 to 466 at 744, 362 at 768, 350 to 506 at 1024 (the base overflows there), 310 to 362 at 1180.

Axe at 390 finds the same before and after on the sections read (the eight above and
Connection). Lot 5: at 320 the registry is 664 to 744, the import preview's body 1,205 to 461 and the export card 191 to 212 on General, Server and Connection & data (R6); axe reads the same before and after on every lot 5 shot, with one gain: the import preview at 320 is no longer a sideways scroller.

## Acceptance

The cells live in `web/tests/journey/touch-floors.e2e.ts`, on its own mechanics (its views,
its list of owed controls, its pinned boxes), at 390 and 820 with `hasTouch`.

| Pin | What it holds | Lots |
|---|---|---|
| K1 | J1 and J2 on each view of the lot: every live control meets the floor and keeps its 25 points. The lot takes its own entries off the owed list; what a later lot owes on the same view goes on it, by name. Lot 2 also narrows a key's last line at runtime, so Confirm and Hide wrap | all |
| K2 | J3: the painted box of each control in the lot's table equals the base's, except R4's (its two widths too), the 44 px width of an icon, and what the row layout moves | all |
| K3 | Rows: at 320 and 390, and at 820 for the four early tables, neither the document NOR `#main` is wider than itself; every value has its column's word in view before it; the table's rows and column heads are still found by role, the roles stand in the markup, and each value cell's accessible name is its value without the column's word | 1, 2, 4, 5 |
| K4 | At 820 (and at 1024 with touch, lot 5) the four other tables, My sessions and the import preview's changes keep their head row in view and do not scroll; each of their rows stands at least 45 px tall and grows with its lines: a value of two lines keeps 5 px over its hairline, of three stays inside its row | 1, 2, 4, 5 |
| K5 | A real tap 1 px inside the band's edge, outside the paint, acts: Delete on a runtime setting asks, a milestone rule's On turns off (1); an offer toggles, "all layers" opens (2); Link types' second arrow moves its row, Rename opens a space's field (3); a segment of Defaults is chosen, a token's Revoke asks (4); Export downloads, the preview's Cancel closes (5) | all |
| K6 | The key field's right edge lies inside its pane at 390 and 820 | 4 |
| K7 | At 320 no section of the lot scrolls sideways, `#main` read too. Link types also with touch at 744, 768, 1024 and 1180, its picker open or not, and at 820 with a Label cleared: no row reaches past its card, each remove verb stands at its row's right edge; J1 and J2 on the rows at 768 and 1024 (3) | all |
| K8 | `settings-sections.e2e.ts`: Server held to the width of every other section (1); axe finds no unnamed picker on Spaces, with the allowance deleted (3); in `touch-floors.e2e.ts`, each card, bucket and move picker's field that takes focus says its words and is live (3) | 1, 3 |
| K9 | At 320 a milestone rule's verbs, their cell narrowed at runtime until they stand on two lines: each verb, and the "On" above them, answers over 44 px and keeps its 25 points | 1 |
| K10 | At 320 and 390 a kind's offers on two lines: the fourth starts under the first, each answers over 44 px and keeps its 25 points | 2 |
| K11 | At 390 a key's Confirm and Hide, their cell narrowed at runtime until they wrap: both answer over 44 px and keep their 25 points | 2 |
| K12 | At 320 and 390 the rename field, on a default kind and on the draft: all of it answers the field, it is 120 wide or more, nothing of a name cell runs past it | 2 |
| K13 | At 320 and 390 no label value type is cut, closed or in the open menu, with every kind text, the long types and a long kind | 2 |
| K14 | With touch at 1024, 1180 and 1366: each offer is painted 22 tall inside its own row, and J1 and J2 hold on Label kinds | 2 |
| K15 | At 320 and 390 "Offered as" stands on the first line of its chips | 2 |
| K16 | At 320, 390 and 820 a display name stands 8 from its kind, and at the cell's edge when it wraps | 2 |
| K17 | With touch at 360 and 390 a link type's key field stands beside its icon and its row is at most 170 tall; at 320, 360 and 390 no key is cut | 3 |
| K18 | With touch at 390 a bucket picker stands nearer its own project's name than the next one's | 3 |
| K19 | With touch at 320, the move area open, the picker answers 1 px inside its lower edge, over Keep | 3 |
| D1 | At 1440 with a mouse no box differs and no band is drawn, on the lot's views; at 820 with a mouse the four early tables are rows, no band is drawn and no room of the floor is added (the offers stand 6 px apart) | all |

`#main` is read because the document hides it: Labels at 390 reads 391 on the document
while `#main` holds 599.
The view with the open icon picker is read inside the picker alone.
`coarseFloor.vis.ts` stays as it is.

### Mutants, each red in its cell

| | Mutant | Red |
|---|---|---|
| M1 | the row layout's rule removed | K3 at 320 and 390 |
| M2 | Runtime settings moved to the 640 tier | K3 at 820 |
| M3 | Requirement sources moved to the 1023 tier | K4 |
| M4 | a cell's word dropped | K3 |
| M5 | the head row taken out with `display: none` | K3 (the column heads by role) |
| M6 | the 22 px between Label kinds' lines of chips dropped | K1 (J2), K10 |
| M7 | a table's 45 px row at 820 set to 44 | K4, the rows' height (under Chromium's collapsed hairline Delete still answers over 44) |
| M8 | the order pair stacked again with its bands | K1 (J2) |
| M9 | the switch's clip back in Defaults | K1, K5 |
| M10 | Hide in Requirement sources given a 44 px box | K2 |
| M11 | the key field's fixed width back | K6 at 820 |
| M12 | the chip's inset back to 13 | K1, Detectors |
| M13 | a picker's name dropped | K8 |
| M14 | a rule of the lot moved out of `(pointer: coarse)` | D1 |
| M15 | the empty spoken alternative dropped from the column's word | K3 (the cell's name) |
| M16 | the shared rule's marker no longer repeated, so a scoped cell rule wins | K3 on Runtime settings |
| M17 | a floor's room (22 px, 44 px) left in the width rule, outside `(pointer: coarse)` | D1 at 820 |
| M18 | the band dropped from the detector editor's tier buttons | K1, Detectors |
| M19 | the hidden chip's coarse block back above its base rule (Requirement sources), or its margin dropped (Milestone sources) | K1, three hidden entries on two lines or more |
| M20 | the room above and under each wrapped verb dropped | K9, K11 |
| M21 | the wrapped chip's `margin-left: 0` dropped | K3 at 320 |
| M22 | the band dropped from the failed rules list's Retry | K1, both reads failed |
| M23 | the band dropped from the failed auto-create setting's Retry | K1, both reads failed |
| M24 | the Defaults' phone form held to 1023 and below again (`f1-tier`) | J1 at 1024 |
| M25 | the smaller padding on every Defaults segment (`f1-all-segments`) | J1 at 320 and 390 |
| M26 | the grouping switch's padding rule dropped (`f1-no-rule`) | J1 at 320 |
| M27 | My sessions' times kept on one line at 320 (`f2-nowrap`) | K7 and K4 at 320 |
| M28 | My sessions' last column keeps its trailing padding at 320 (`f2-padding`) | K7 and K4 at 320, by the topic alone |
| M29 | the name lane's 160 under the open field dropped | K12 |
| M30 | the name lane's 96 dropped | K3 at 320, K12 |
| M31 | the wrapped status's `margin-left: auto` dropped | K3 at 320 |
| M32 | the wrapper round Confidence's two parts dropped | K3 |
| M33 | the empty fact line drawn again | K3 |
| M34 | the label value types' select given `min-width: 0` | K13 |
| M35 | the offers cell a flex box again from 1024 under touch | K14 |
| M36 | the chips' room stopping at 1023 | K14 |
| M37 | the column word's baseline beside the chips dropped | K15 |
| M38 | the kind's `margin-right: 0` dropped | K16 |
| M39 | the display name's -5 px dropped | K16 |
| M40 | a long kind's `overflow-wrap` dropped | K13 |
| M41 | the coarse wrap of Link types' row dropped | K7 at 744, 768, 1024, 1180 and at 820 cleared; J1 at 1024 |
| M42 | the key field's basis back at 150 | K17 at 360 and 390 |
| M43 | the card picker's `input-props` dropped | K8 |
| M44 | the move picker's `input-props` dropped | K8 |
| M45 | the bucket's line gap dropped | K18 |
| M46 | the move area's line gap dropped | K19 |
| M47 | the wrapped remove verb's `margin-left: auto` dropped | K7 at 744 to 1180 and at 820 cleared |
| M48 | the import preview's value cell a flex box again under a finger above the tier (its 45 a hard height) | K4: the two-line row's last line on its hairline, the three-line row over its neighbour |

## The tests that move

`TorEntityId.spec.ts` pins the chip's inset twice (lot 5). `detectionPolicyTouchTargets.spec.ts`
pins the policy's classes and stays green (lot 2). `settings-filters-floors.e2e.ts` holds the
Filter groups selects at 390 and stays green (lot 3). The unit specs that mount these forms
read words, roles and test ids, which do not move; a lot that must re-pin one counts it.
No visual baseline shows Settings.

## Evidence (A18, the full form)

One recipe, the `@pair` cells: shot before the assertions, light and dark, 390 and 820.
Before: built at the lot's base on `main`. After: the tip. Each side's log names its commit
and every shot's sha256. With the shots: the floors' readings before and after (painted box,
hit, lost points), axe, and the 1440 shots, equal by their sums but for the build stamp.
THE UI REVIEW is the full form in each lot, since markup and styles move; it reads the
evidence and opens every shot that differs. Beyond the floors it judges: the rows read as
one list (lot 1), Label kinds' length on a phone (lot 2), Link types' arrows side by
side (lot 3), the switches (lot 4), the import preview's rows and the editor's room (lot 5).
A SHOT THAT DIFFERS UNDER A MOUSE IS READ TWICE ON THE BASE'S OWN BINARY before it is called
the lot's (lot 5: the editor's trail text is drawn in one of two phases from run to run, and
a shot of the base equalled the tip's byte for byte), and its boxes with their decimals: equal
boxes and a differing shot are the capture's, never the layout's.

## Colours and fonts

None moves. The column's word wears the muted text the head row wears today.

## Zone and lots

Not the small class: 31 components and `base.css`. No migration, route, field, permission or new
screen. Every file a lot owns:

| Lot | Files | Count |
|---|---|---|
| 1 | `styles/base.css`, `web/STYLEGUIDE.md`, `settings/GlobalSettingsSection.vue`, `TemplateVarsEditor.vue`, `GlobalRequirementsSources.vue`, `RequirementsSourcesSection.vue`, `analytics/MilestoneSourcesCard.vue`; `touch-floors.e2e.ts`, `settings-sections.e2e.ts` | 9 |
| 2 | `settings/InheritableSetting.vue`, `CaseVersionLabelForm.vue`, `LabelKindRegistry.vue`, `PropertyTypeRegistry.vue`, `ResolutionPolicyForm.vue`, `DetectionPolicyForm.vue`, `DetectionPolicyActiveTypes.vue`; `touch-floors.e2e.ts`; `styles/base.css` only for the chips' wrapper | 9 |
| 3 | `settings/ReportDefaultsForm.vue`, `MetricsSettingsForm.vue`, `LinkTypesEditor.vue`, `FilterGroupsEditor.vue`, `SpacesSection.vue`, `SpaceIconEditor.vue`, `VirtualProjectsSection.vue`; `touch-floors.e2e.ts`, `settings-sections.e2e.ts` | 9 |
| 4 | `preferences/DefaultsSection.vue`, `ConnectionDataSection.vue`, `NotificationsSection.vue`, `MyTokens.vue`, `MySessions.vue`; `touch-floors.e2e.ts` | 6 |
| 5 | `detectors/DetectorsSection.vue`, `DetectorEditor.vue`, `DetectorPreviewPanel.vue`, `DetectorActivateDialog.vue`; `settings/ExportImportCard.vue`, `ImportPreviewDialog.vue`; `ui/TorEntityId.vue`; `TorEntityId.spec.ts`, `touch-floors.e2e.ts` | 9 |

Order: 1; then 2 and 4 side by side; then 3 and 5 side by side. A pair shares `touch-floors.e2e.ts` alone. Lots 2 and 3 own it; lots 4 and 5 only ADD to it (their views, owed entries and cells, no shared mechanic), land second, merge the newest `main` and run the whole file again. 3 waits for 2 (`InheritableSetting` draws in Reports), 5 for 4 (`ExportImportCard` draws in Connection). Lot 4 puts Export and Import on the owed list for Connection. The id chip on Detection policy is no control (a plain span): nothing is owed there. They may land as
one train (A15). `InheritableSetting` also draws in Reports and Defect verification, so lot 2
moves those pages a little: their pairs are shot in lot 2.
`TorEntityId` draws on many pages: lot 5 names each view of the cell whose chip moves by its
hit, and no paint may differ (lot 5: the hit moves on the two Detectors views alone; History's two views answer 45 before and after).
`SettingsView.vue`, `PreferencesView.vue` and `SpaceView.vue` are not touched.
`refine-shell-and-tables` writes `STYLEGUIDE.md` (a list is one tab stop); lot 1 writes "A11y
floors" and the note on tables (R2). Whoever lands second merges.

## Returned

| To | What | Why |
|---|---|---|
| a micro | `SpaceView`'s title of a space not found shows the first letters of the raw `spc_` id | the display law for ids, not a floor |
| a micro | the rename field squeezed to 18 px at 390, its badge over it | the record names no page; its lot worked on Milestones' rename field. Not seen in Settings or Preferences |

## Unsure of

- **Q1. Label kinds' length.** 213 px for each kind on a phone. Folding the four offers behind
  one control would halve it, but changes what a tap does.
- **Q2. A word read twice**: closed. The prototype's tree read "Value configured · never echoed"; R1 forbids it and K3 holds it.
- **Q3. Not measured**: dark theme; 320 beyond
  the nine sections named above (K7 reads the rest).
- **Q4. The prototype is CSS and a script**, not the components: a lot begins by reading its
  own views and reports a size that differs before it goes on (lot 5: 160 short on 14 views the sweep had never opened).
- **Q5. A real finger** was not tried: Chromium's emulation, as in the change before.
