# Design: fix-touch-floors-settings

Measured on `main` `4e210892`: one build whose sources equal it, two seeded servers (one
without sign-in, one with), Chromium's touch emulation, 390 by 844 and 820 by 1180, light
theme. Logs, scripts, readings and shots: `~/.tmp-ci/tf-settings-spec-logs/`
(`base.json`, `cure6.json`, `tools/cure.css`, `shots/`).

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
  its rows, cells and column heads keep their roles (read in Chromium's tree).

One rule in `base.css`, worn by the eight tables; no table writes its own.
Rejected: `TorListRow`. These rows hold inputs, switches and questions, not a link to a
page, and a second markup beside the table would double every form.

**R2. Where the rows begin.** At 640 and below for five tables; below 1024 for three:

| Table | In 366 (390) | In 732 (820) | Rows from |
|---|---|---|---|
| Runtime settings | 746 | 746 | 1023 down |
| My notifications | 601, in 334 | 601, in 428 | 1023 down |
| Label kinds | 587 | 732, fits | 1023 down |
| Milestone sources, project | 498 | 690 | 640 down |
| Template variables | 475 | 475 | 640 down |
| Value types' property keys | 472 | 732 | 640 down |
| Requirement sources, project and Global | 422 and 446 | 690 | 640 down |
| My tokens | 356, in 334 | 428, in 428 | 640 down |

Milestone sources at Global fits at 390 (355) by breaking its words: a row stands 405 to 425
tall in columns three letters wide. It takes the rows with its project form.
Label kinds fits at 820 today, but its four chips wrap in a narrow column: with the
floor a row is 134 tall as a table and 126 as rows, on one line of chips.
The others stay tables at 820, where rows would make Requirement sources and
Milestone sources one and a half to two times as tall for nothing. They get 45 px rows there (44 and the
hairline: a verb in a 44 px row answers over 43).
The style guide's List body (rows below 1024) is about list pages; a table inside a
Settings topic follows this ruling, and the guide says so.
Not changed: Metrics' columns and a label's value types, which fit at 390, and My sessions.
At 320 Metrics' select narrows from 220 to 168 px, and a label value type's to its cell.

**R3. The floor, as it stands.** The rulings of `fix-touch-floors` hold unchanged: 44 px of
height, and of width for an icon; the exempt three; a band never takes a neighbour's tap,
and the cure is room. Cures: **B** the band (`tor-hit`), **S** the square, **W** 44 wide by
its box with the band, **G** more room, then B, **X** a 44 px box.

**R4. Where a box may grow (X).** Four places only: the icon picker's icons (a grid without
room), a report tab's chip and a detection type's row (they hold a line with controls or are
the control), Link types' open or closed label and remove verb (rows of small fields). Link
types' order pair changes from two stacked arrows of 22 by 14 to two side by side, 44 by 28:
stacked, two floors would need 88 px of row.

**R5. The "agent guide" link** (`MyTokens`) stands in a sentence but is laid out as a block of its
own, so the walk reads it as a control. It takes the band and 12 px under its
paragraph, rather than a new exemption.

**R6. Absorbed**, since the lots open the same files: the API key field at 820; the Value
column at 820 (R2 cures it); the three disabled pickers in Spaces without a name (axe
`label`, critical), each named by its bucket's title. The allowance `SPACES_PICKER` and the
constant `SERVER_WIDTH_AT_390` of `settings-sections.e2e.ts` go with their causes.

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
| `LinkTypesEditor`: the order pair | 22x14 i | side by side, 44x28, B |
| `LinkTypesEditor`: icon, remove | 30x28 i, 22x20 i | W; X |
| `LinkTypesEditor`: the picker's 30 icons | 26x26 i | X, 44x44, five in a row at 390, ten from 641 |
| `LinkTypesEditor`: the open or closed label; Add type | 104x21, 101x28 | X; B |
| `SpacesSection`: Rename, Delete, Save, Cancel | 56 to 78 x 35 | B; 22 px between the card's lines |
| `SpaceIconEditor`: Set icon | 69x24, hit 36 at 390 | B, 12 px over it |
| `VirtualProjectsSection`: New, Edit, Delete, Cancel, Save | 51 to 149 x 35 | B; 22 px between lines |

### Lot 4

| Control | Box today | Cure and target |
|---|---|---|
| `DefaultsSection`: the three switches (Table, Cards, List, ...) | 56 to 170 x 32 | B. As `AppearanceSection`: no clip under a coarse pointer, the end segments carry the corners, a label keeps one line |
| `NotificationsSection`: Subscribe; Mute, Unmute; Delete | 109x28; 24 tall; 24x24 i | B; B, G; W |
| `MyTokens`: Mint token; Revoke; the dialog's two verbs | 118x30; 24x24 i; 30 tall | B; W; B |
| `MyTokens`: "agent guide" | 68x20 | B, G (R5) |
| `MySessions`: Revoke | 24x24 i | W, rows 45 |
| `ConnectionDataSection` at 820: the key field ends at 828, its pane at 804 | 260 wide | it takes its slot's width, 260 at most: ends at 772 |

### Lot 5

| Control | Box today | Cure and target |
|---|---|---|
| `DetectorsSection`: the tier picker; Preview, Activate | 58 to 86 x 33; 24 tall, hit 39 at 390 | B; 22 px between the verbs' lines, the row 20 of padding |
| `DetectorsSection`: Reload | 36x24 i | W |
| the id chip (`TorEntityId`) in a detector's row | 107x18, hit 43 | its coarse inset 14 instead of 13 |
| `ExportImportCard`: Export, Import | 88x30, 102x30 | B |
| `ImportPreviewDialog`: Cancel, "Apply 2 changes" | 73x30, 134x30 | B |

Already whole: Appearance, Profile, the sections' strips, the scope switch, every `.tor-btn`,
the filter groups' row verbs, the confirm strips, Server's health link.

### What it costs

Height of the section, in px. The rows' own heights are in brackets.

| Section | 390, before to after | 820, before to after |
|---|---|---|
| Labels and properties | 5,044 to 6,884 (a kind 121 to 213, a key 173 to 244) | 3,274 to 4,399 (65 to 126) |
| Milestone sources | 2,491 to 1,791 (410 to 243) | 900 to 900 |
| Requirement sources | 489 to 766 (83 to 227) | 317 to 349 (39 to 45) |
| Server | 1,323 to 1,280 (115 to 113) | 1,178 to 1,114 (115 to 110) |
| Reports | 1,158 to 1,322 | 862 to 963 |
| Link types | 636 to 848 | 310 to 310 |
| Detection policy | 1,760 to 1,820 | 1,215 to 1,355 |
| Spaces | 712 to 790 | 663 to 741 |

Axe at 390 finds the same before and after on the sections read (the eight above and
Connection).

## Acceptance

The cells live in `web/tests/journey/touch-floors.e2e.ts`, on its own mechanics (its views,
its list of owed controls, its pinned boxes), at 390 and 820 with `hasTouch`.

| Pin | What it holds | Lots |
|---|---|---|
| K1 | J1 and J2 on each view of the lot: every live control meets the floor and keeps its 25 points. The lot takes its own entries off the owed list; what a later lot owes on the same view goes on it, by name | all |
| K2 | J3: the painted box of each control in the lot's table equals the base's, except R4's, the 44 px width of an icon, and what the row layout moves | all |
| K3 | Rows: at 320 and 390, and at 820 for the three tables, neither the document NOR `#main` is wider than itself; every value has its column's word in view before it; the table's rows and column heads are still found by role | 1, 2, 4 |
| K4 | At 820 the five other tables keep their head row in view and do not scroll | 1, 2, 4 |
| K5 | A real tap 1 px inside the band's edge, outside the paint, acts: Delete on a runtime setting asks, a milestone rule's On turns off (1); an offer toggles, "all layers" opens (2); Link types' second arrow moves its row, Rename opens a space's field (3); a segment of Defaults is chosen, a token's Revoke asks (4); Export downloads, the preview's Cancel closes (5) | all |
| K6 | The key field's right edge lies inside its pane at 390 and 820 | 4 |
| K7 | At 320 no section of the lot scrolls sideways, `#main` read too | all |
| K8 | `settings-sections.e2e.ts`: Server held to the width of every other section (1); axe finds no unnamed picker on Spaces, with the allowance deleted (3) | 1, 3 |
| D1 | At 1440 with a mouse no box differs and no band is drawn, on the lot's views | all |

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
| M6 | the 22 px between Label kinds' lines of chips dropped | K1 (J2) |
| M7 | a table's 45 px row at 820 set to 44 | K1, Requirement sources' Delete |
| M8 | the order pair stacked again with its bands | K1 (J2) |
| M9 | the switch's clip back in Defaults | K1, K5 |
| M10 | Hide in Requirement sources given a 44 px box | K2 |
| M11 | the key field's fixed width back | K6 at 820 |
| M12 | the chip's inset back to 13 | K1, Detectors |
| M13 | a picker's name dropped | K8 |
| M14 | a rule of the lot moved out of `(pointer: coarse)` | D1 |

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
side (lot 3), the switches (lot 4).

## Colours and fonts

None moves. The column's word wears the muted text the head row wears today.

## Zone and lots

Not the small class: 28 components and `base.css`. No migration, route, field, permission or new
screen. Every file a lot owns:

| Lot | Files | Count |
|---|---|---|
| 1 | `styles/base.css`, `web/STYLEGUIDE.md`, `settings/GlobalSettingsSection.vue`, `TemplateVarsEditor.vue`, `GlobalRequirementsSources.vue`, `RequirementsSourcesSection.vue`, `MilestoneSourcesCard.vue`; `touch-floors.e2e.ts`, `settings-sections.e2e.ts` | 9 |
| 2 | `settings/InheritableSetting.vue`, `CaseVersionLabelForm.vue`, `LabelKindRegistry.vue`, `PropertyTypeRegistry.vue`, `ResolutionPolicyForm.vue`, `DetectionPolicyForm.vue`, `DetectionPolicyActiveTypes.vue`; `touch-floors.e2e.ts`; `styles/base.css` only for the chips' wrapper | 9 |
| 3 | `settings/ReportDefaultsForm.vue`, `MetricsSettingsForm.vue`, `LinkTypesEditor.vue`, `FilterGroupsEditor.vue`, `SpacesSection.vue`, `SpaceIconEditor.vue`, `VirtualProjectsSection.vue`; `touch-floors.e2e.ts`, `settings-sections.e2e.ts` | 9 |
| 4 | `preferences/DefaultsSection.vue`, `ConnectionDataSection.vue`, `NotificationsSection.vue`, `MyTokens.vue`, `MySessions.vue`; `touch-floors.e2e.ts` | 6 |
| 5 | `settings/DetectorsSection.vue`, `ExportImportCard.vue`, `ImportPreviewDialog.vue`, `ui/TorEntityId.vue`; `TorEntityId.spec.ts`, `touch-floors.e2e.ts` | 6 |

Order: 1, then 2, 3, 4, 5. Only 1 must come first; none runs beside another. They may land as
one train (A15). `InheritableSetting` also draws in Reports and Defect verification, so lot 2
moves those pages a little: their pairs are shot in lot 2.
`TorEntityId` draws on many pages: lot 5 names each view of the cell whose chip moves by its
hit, and no paint may differ.
`SettingsView.vue`, `PreferencesView.vue` and `SpaceView.vue` are not touched.
`refine-shell-and-tables` writes `STYLEGUIDE.md` (a list is one tab stop); lot 1 writes "A11y
floors" and the note on tables (R2). Whoever lands second merges.

## Returned

| To | What | Why |
|---|---|---|
| a micro | `SpaceView`'s title of a space not found shows the first letters of the raw `spc_` id | the display law for ids, not a floor |
| a micro | the rename field squeezed to 18 px at 390, its badge over it | the record names no page; its lot worked on Milestones' rename field. Not seen in Settings or Preferences |
| a micro | the import preview's "Before → after" column is about 50 px at 390: its values break every two or three letters | a dialog's table that does not scroll sideways; not measured with rows |
| a micro | Detection policy skips a heading level (axe `heading-order`), before and after | headings, not a floor |

## Unsure of

- **Q1. Label kinds' length.** 213 px for each kind on a phone. Folding the four offers behind
  one control would halve it, but changes what a tap does.
- **Q2. A word read twice.** The column's word is drawn from the stylesheet, so a screen reader
  may say it beside the column head. The alternative, a hidden head row for all, loses the
  table's roles.
- **Q3. Not measured**: dark theme; the heights of Preferences after the cure; 320 beyond
  the nine sections named above (K7 reads the rest).
- **Q4. The prototype is CSS and a script**, not the components: a lot begins by reading its
  own views and reports a size that differs before it goes on.
- **Q5. A real finger** was not tried: Chromium's emulation, as in the change before.
