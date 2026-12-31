# Design: fix-touch-floors-rest

Measured on `main` `b89e212c`: a build whose sources equal it, one seeded server, Chromium's
touch emulation, light theme, at 390 by 844, 820 by 1180, 1024 by 768, 1180 by 820 and 1440 by
900; 320, 360 and 744 read for overflow. Logs, scripts, readings and shots:
`~/.tmp-ci/tfrest-spec-logs/` (`base-*.json`, `fin-*.json`, `z-*.json`, `tools/cure.css`,
`shots/`). The rail was read expanded and collapsed by its pref: the toggle on the 32 wide
pages at each width (`toggle.log`, `toggle2.log`, `toggle4.log`, `toggle6.log`), the costs once
more (`cost.log`).

## How it was measured

The walk and the 25 points of `touch-floors.e2e.ts`: from a control's centre, 1 px at a time,
while `document.elementFromPoint` answers with it. 75 views and states. Then the cure was
injected as CSS and all was read again, and once more with the rail collapsed.

| Section | Short readings, base | After the cure |
|---|---|---|
| dashboards at 390 and 820 | 205 | 0 |
| the Test runs tab and the three controls at 390 and 820 | 255 | 0 |
| the filter chips at 390 and 820 | 179, and 67 that lose points | 0 and 0 |
| wide, 1024 to 1440, every section | 889, and the Defects table's 33 at each width | 0 |

After the cure no control loses a point with the rail expanded. Three readings stay short, each
cured in its lot: at 390 the Filter and Time range chips answer 42, their own sheet taking the
lowest 2 px; the run's id answers 43 in two states at 390. Left out of the last column, each read
by hand: controls under an open layer (the first widget's menu, 6 px under the open Filter
sheet, free when it closes); `.s-link`, a link inside a sentence; the misreadings of the
measure itself that K2 corrects (a row covered by its own controls, the ref link of a table
row, a card's stretched link).
A size below is the painted box, width by height. "i" marks a control that shows an icon alone.

## Rulings

These are the spec lane's, for the review and the master to confirm.

**R1. The floor, as it stands.** The rulings of `fix-touch-floors` hold unchanged. Cures: **B**
the band (`tor-hit`), **S** the square, **W** 44 wide by its box with the band, **G** more room,
then B, **X** a 44 px box, for a row that is itself the control. A clipping box lets a band
through. The layout follows the width, the floor the pointer.

**R2. The Test runs tab follows its pane.** The tab lies in a sheet at 390 and in a split pane at
1024, so the window's width says nothing: the pane is 326 px wide at 390, 756 at 820, 394 at 1024,
550 at 1180, 650 at 1280, 732 at 1366, 784 at 1440. `RunsSurface` becomes a container, and its
layout changes where the pane is 767 px or less, with a mouse as with a finger:
- the tool line wraps: the grouping switch, then the two verbs, the summary at the right;
- a row: compare, caret, status, then the test's name, whole, on as many lines as it needs;
  under it, inside the same link, the message, "changed" and the match chip; at the right the
  retry count over the duration; under By test name the branch and the properties on a last line;
- a run's head: caret, id, title, count and time; then the branch; then the properties. Under
  By test name the name takes the first line whole, and the count stands under it;
- the head is no longer sticky there: at 320 it stands 181 px tall and covered its own rows.

767 and not 640: at 744 the pane is 680, where a row on one line leaves the name 11 px.
Rejected: hiding the message or the marks on a phone; both answer why the row is there.

**R3. The caret and the retry count** do the same thing today and still do. Each keeps its own
target: the caret 44 wide, the count the band. The count stands 13 px under the row's top there,
so its band ends inside its own row.

**R4. A tile in the editor shows one verb under a finger.** Three verbs need 132 px. A tile of
the smallest kind is 95 wide at 1024, its bar is the drag handle, and a bar full of verbs leaves
nothing to take hold of. Under a coarse pointer the bar draws one icon verb, 44 by 44, named
"Actions for" and the widget's title, at the right end; its menu holds Configure, Duplicate and
Remove, with the words and the effects they have today. The bar stands 44 tall instead of 32,
and the tile keeps its size. Both forms are in the markup; the pointer picks one, and the other
is `display: none`, so no reader hears both. The bar's title keeps its narrow-tile law (`EDIT_BAR_MIN`), as today. The top resize handle stops short of the verb: it covered 3 px of it.
Rejected: 44 px verbs only on wide tiles, which gives two ways to do one thing on one board.

**R5. A dropdown menu's rows stand 44.** Naive's rows (`.n-dropdown-option`) are 34 tall and
carry no role, so neither the floor's selector nor the sweep saw them. One coarse rule in
`base.css` for every menu, and the class joins the sweep's `CONTROLS`.

**R6. A condition under a finger.** Under a coarse pointer:
- the name opens the condition's card, and a value does what it does today: a known list opens
  the card, free text is edited in place. Each wears the band; a value's button fills its chip;
- the crosses in a condition's chips and in a named filter's are not drawn. The card gains "Remove
  condition", drawn under a coarse pointer alone; a single value is unticked in the card, as
  today. The named filter's card holds "Remove from query" already. An unparsed condition has no
  card and a group none either: their crosses stay, 44 wide, and so does "Ungroup";
- the grips are not drawn in the bar. In the dialog and the other block fields they are, without a
  hover, 44 wide, with `touch-action: none`: today the browser cancels a finger's drag after
  one move (measured: 1 move and a cancel; with the rule 12 moves and a release);
- a group's block puts its verbs on a first line and its conditions under them.

Why not a 44 px cross: measured, the bar at rest then shows at 390 no condition and "+2" where it
shows one today, and at 820 one where it shows two. **The cost: removing takes two taps instead of
one.** RULED (Q1), the owner, Dec 30: "Do the changes u recommend." No fallback is built. Moving a
condition is left to the dialog. A keyboard on a tablet moves a condition in the dialog too.

**R7. The edited field gets its room.** Its lines stand 20 px apart, and a field with conditions
stands 46 at one line, 7 of it above the resting field and 7 below, so the first line does not
move. Three lines stand 134 tall (88 today, scrolling at 390) and no longer scroll. An EMPTY
field stays 32 at rest and focused: it has nothing to scroll, so it does not clip. What lies
under the bar does not move, as today.

**R8. The rows of a wide table stand 45 under a finger.** `TorListRow` as a table row takes the 45 its
other forms take, and a head that sorts 46. A link whose whole row opens the same page stays
exempt, and the row it stands in must now be 44 or more. In Defects the row itself takes no
tap, so its title carries the band. That table's Status cell is a flex box and hangs from
the row's top; in a 45 px row this shows, so under a coarse pointer it is a plain cell.

**R9. The collapse toggle takes the square, and the mini rail gives it room.** Expanded, the
paint of 28 straddles the divider. A centred 44 square (`tor-hit-square`, no rule of its own)
takes no point from any control on the 32 wide pages at 1024, 1180 and 1440. It reaches 21 px
over the topbar's left end, where the first control, the root crumb, has its box 4 px further.
In the mini rail (the `nav_collapsed` pref) the paint steps off the line and a centred square
takes 5 of the brand's 25 points; a band reaching left takes 10, a box below takes from the
brand, the list and the defect's Overview, one right and down from a control on 21 pages.
RULED (Q8), the owner, Dec 30: "Do the changes u recommend." The road: **A, the trail gives room**:
under a coarse pointer from 1024 up the mini toggle's paint steps 3 px further right, its box hangs
from x 50 to 94 and y 4 to 48, and the topbar's left padding grows 14 px in the mini rail; no glyph
of the rail moves. The brand beside it then answers 44 wide (41 today). Lot 5 builds both forms of
the toggle. Not taken: **B, a second row in the head**: the paint under the brand, the list 44
lower; it moves the list on every flip, against `web-ui-shell`'s "opening or closing the rail moves
no glyph" and the owner's "Icons move up a bit in mini view", and needs that requirement MODIFIED.
Not taken: **C, returned**: the mini toggle stays 28 and goes to the queue with these numbers, and
with it the brand, which answers 41 wide there today: the toggle's paint lies over its band.

A IS MEASURED AND HOLDS (`specfix/toggle8.log`, `specfix/fix2.log`: injected, a coarse pointer,
the 32 pages at 1024, 1180 and 1440, 96 reads): the paint x 50 to 78, y 16 to 44; the target
x 50 to 94, y 4 to 48, whole, 44 by 44; a tap 1 px inside each of its four edges expands the
rail. The brand's square ends at 50 and the root crumb begins at 94 (80 today). Of 5268
readings of the pages' controls two differ from the mini rail of today: the toggle, 28 by 28 to
44 by 44, and the brand, 41 to 44 wide. No control loses a point; the topbar stays 48 tall and
does not overflow; the rail's nine glyphs stand where the mini rail has them today.

**R10. The list's keyboard help is not drawn under a finger.** The head of the Defects list
is 340 px wide at 1024 and its verbs already touch the live dot. Two icons 44 wide do not fit
beside them. The help lists keys; `?` still opens it for a reader with a keyboard.

**R11. A pointer is the primary pointer.** `(pointer: coarse)` is a tablet; a laptop with a touch
screen answers `fine` and keeps today's forms. The change adds no `any-pointer` rule.

**R12. A menu's own trigger while its menu is open** is a control under an open layer (as "How it was measured" sets them aside): menus open as the engine places them; with the menu open Auto-refresh
answers 42, a Manage row's menu 41, a tab's ⋯ 29 (its menu is the tab's context menu, set at the tap point by openMenu); at rest 44. "Opens clear" is a sheet's alone.

## The measured table
### Lot 1, the boards (390 and 820; the same from 1024 up)

| Control | Box today | Cure and target |
|---|---|---|
| `DashboardTabs`: a tab's menu; Fullscreen | 24x24 i, 28x28 i | W |
| Auto-refresh, Edit | 58x28, 51 to 61 x 28 | B |
| the More sheet and menu: a board's row; its pin; Manage dashboards | 31 to 32 tall, 24x24 i, 22 tall | X; W; B, 11 px over and under |
| `DashboardsManage`: a row's menu | 26x26 i | W |
| the templates | 85 to 127 x 26 | B, 18 px between lines |
| the delete question's Delete, Keep | 61x24, 52x24 | B |
| `DashboardNewPopover`: Cancel, Create | 30 tall | B, 7 px round the line |
| `DashboardFilterBar`: Filter, Time range, Reset, a variable | 58 to 104 x 28; at 390 Filter answers 42 and Time range 28: the open sheet takes 2 px | B, 18 px between lines; at 390 the 2 px come from the sheet (Q9) |
| Apply; a time preset | 62x28; 289x30 | B; X |
| `BoardBareHeader`: its icons | 26x26 i | W |
| `DashboardRuntime`: Show all widgets | 121x26 | B |
| `DashboardBoardView`: an empty board's verb | 78x21 | B |
| `base.css`: the rows of every dropdown menu | 34 tall | X |
### Lot 2, the Test runs tab and the three controls

| Control | Box today | Cure and target |
|---|---|---|
| `RunsSurface`: the grouping switch | 86 to 104 x 30, hit 31 | B; no clip under a coarse pointer, its end segments carry the corners |
| Expand all, Collapse all | 85 to 91 x 25 | B, 20 px between lines, 18 over the field |
| Retry, Clear filter | 53 to 84 x 25 | B, 10 px round the line |
| `RunsGroupHeader`: the caret | 26x36 i | W, the line 45 |
| the run's id | 88x36, hit 54 wide at 390: the branch lies over it | X, R2; its line 1 px taller there: it answered 43 in two states |
| the properties' "+N" | 28x18 | B, 13 px over and under |
| `RunsRow`: the caret | 26x21 i, loses 5 of 25 points | W |
| compare | 24x24 i, whole | its cell 44 wide |
| the row's link | 47 to 591 x 36 | X |
| the retry count | 38x18 | B, R3 |
| an attempt | 341 to 714 x 28, cut at 390 (341 in 284) | X, wraps |
| `SignatureTab`: the split strip's cross | 16x16 i | W, 22 px between lines |
| `DefectHeader`: the confidence link | 539x22 at 820; at 390 two lines, 358x45, already whole | B, 11 px over and under |
| `MuteOverview`: the driving defect's link | 265x20 | B |

### Lot 3, the filter chips (390 and 820)

| Control | Box today | Cure and target |
|---|---|---|
| a condition's name; a value | 51 to 84 x 24; 21 to 47 x 19 | B; B, the button fills the chip |
| a value's cross; a named filter's | 20x20 i, 14 wide in a group | not drawn, R6 |
| a grip | 20x20 i | not drawn in the bar; W in block fields |
| a group's Ungroup and cross; an unparsed condition's cross | 14 to 20 x 20 i | W |
| and, or, the next connector | 26 to 37 x 24 | B |
| "+N" | 32 to 34 x 24 | B, let through |
| a named filter | 159x24 | B |
| the + and the input while editing | 44x24, hit 21 to 31 | let through, R7 |
| the card's Back; a value's row | 83x25; 27 to 31 tall, the next takes 5 points | B, 9 px round it; X |
| `TorFilterPicker`: its commit verb | 28 tall (from the source) | B |
| `TorGroupByPicker`: "Save this grouping as a favorite" | 203x26 | B |
| the save form: the scope pair, the folder, Save filter | 64 to 73 x 24, 180x28, 93x28 | B, the lines 52 |
| the dialog's Help, Cancel, Apply | 50 to 62 x 24 | B |
| the text search's clear | 24x24 i | W |

### Lot 4, the editor (820 and up; at 640 and below a board cannot be edited)

| Control | Box today | Cure and target |
|---|---|---|
| `DashboardBuilder`: Refresh data, Cancel, Save, Dashboard settings | 52 to 171 x 30 | B, 14 px between lines |
| `WidgetPalette`: Add widget | 117x30 | B |
| `DashboardGridEditor`: Configure, Duplicate, Remove | 24x24 i, 2 px apart | one verb, 44x44, R4 |
| `DashboardSettingsPanel`: a quick filter's cross | 22x22 i | W |
| Add quick filter; Delete; Delete for good; Set as project default | 131x26; 28 tall | B, 9 px round Add |
| `WidgetConfigPanel`: a checkbox's line | 698x34, hit 38 | X |
| the pinned filter's + and input | hit 30 to 31 | lot 3 |

### Lot 5, the shell and the lists, from 1024 up

| Control | Box today | Cure and target |
|---|---|---|
| `App`: the collapse toggle, on every page | 28x28 i, hit 28; expanded and mini alike | expanded: S, 44x44 (R9); mini: road A, 44x44 (R9) |
| `TestRunTable`: the heads that sort | 43 to 78 x 20 | B, the head 46 (36.5) |
| `TorListRow` as a table row: Test runs, Projects, Storage, Defects; and the Milestones census, by the primitive (34 to 45 from 1024 up; 45 already below) | 34 to 52 tall | 45 at least |
| `DashboardView`: the two view icons; a card's trend link | 34x26 i; 250 to 338 x 32 | W, no clip; X |
| `CasesView`: the quick filters | 26 tall, hit 39; from 1024 up the field answers 41, losing 3 to 5 points to Muted; at 390 and 820 none | G from 1024 up: 3 px more above, 5 below; the bar 8 taller |
| `CaseOverview`: a row of Needs attention | 36 tall | X |
| `MilestonesTable`: a count's link | 8x19 | B |
| `ResultsTreeSidebar`: the level verbs | 24 tall, hit 35 | their line 48 |
| `CompareFilterBar`: its chips at 1180 | 24 tall, hit 41 | 4 px more under them and 4 over them |

### Lot 6, the defects, from 1024 up

| Control | Box today | Cure and target |
|---|---|---|
| `detail-chrome.css`: the right bar's icons | 30x30 i, hit 31 tall on the defect page and Test cases; 44x30, hit 42 on the report | W, the bar 46 (40) |
| `DefectHeader`: the way back; the compare caret; Change state | 54x23; 25x44 i; 125x44, hit 43 | B; W; 4 px more under the line |
| `DefectHeader`: the rename pencil, the rail collapsed at 1024 | loses 1 of 25 points to the "2×" link | 4 px more between the title row and the facts line (2 left the point taken) |
| `DefectComparePicker`: the cross; the dots; the three verbs; All occurrences | 24x24 i; 22x22 i; 28 tall; 21 tall | W; W, wrapping, 22 px between lines; B, 8 px; B, 12 px |
| `OverviewTab`: the test's link in Created from and Last found (Provenance) | 18 to 39 tall, loses 3 points | X, as its neighbour |
| `DefectsOverview`: Show the table | 94x24 | B |
| `RegistryLane`: Zen; the keyboard help | 32x32 i | W; not drawn, R10 |
| `RegistryLane`: the table's heads and its select-all | 39 to 79 x 20; 20x19 i | B; X, 44 wide |
| `RegistryRow` in the table: the checkbox; the title; Confirm, Demute | 20x19 i; 255 to 360 x 19; 65x24 | X, 44 wide; B; B |
| `DefectView.vue`: the detail tabs | 44x44 by their role, answering 43 once the quiet "updated" line is gone: the strip's scroller (43 tall) clips the tab's 44th row, the lower half of its 2 px underline; with the line present the strip sits on a half pixel and the walk read 44 by rounding | the scroller 1 px of bottom padding given back as margin, under `(pointer: coarse)`; 44. Cost: under a finger the active tab's underline is its own 2 px accent (the clip cut it to 1 over the strip's grey); a mouse sees nothing |

## What it costs

| | Before to after, px |
|---|---|
| Test runs tab at 390: tool line; a run's head; a row | 32 to 77; 105 to 183 to 202, the run's title whole under its id; 45 to 67 to 124 |
| the same by test name: a head; a row | 45 to 78; 45 to 146 to 203 |
| the same at 820: a run's head; a row | 61 to 120; 45 to 48 to 50, by test name 78 to 80 |
| the same at 1024: tool line; a run's head; a row | 32 to 76; 83 to 142; 45 to 67 to 87 |
| the same at 1440 with a finger: a run's head | 61 to 90, rows as before |
| the split strip at 390, six occurrences | two to a line before and after, each chip 20 px wider by its 44 px cross: 28 px taller (234 to 262) |
| the same with a mouse at 1280 and 1366, and at 1440 with the divider dragged 17 px (pane 650, 732, 764): a run's head; a row; the head | 61 to 89; 37 to 37 to 48; no longer sticky |
| the same with a mouse at 1180 (pane 550): tool line; a run's head; by test name a head | 32 to 60; 83 to 111; 37 to 69; the rows as at 1280 |
| the same by test name: a head; a row | 37 to 69; 37 to 67 to 96; at 1366 the name 61 to 123 wide and cut, now whole |
| the test's name at 390, 1024, and 820 | 0 to 38, 0 to 106, 191 to 254 wide and cut; now whole |
| a board, any width: its filter row, and all under it | 32 to 44; 12 lower (the page 1697 to 1709 at 390) |
| the Test cases bar from 1024 up, and its first row | 156 to 164; 8 lower |
| the mini rail under a finger (road A, R9) | the toggle 3 px and the topbar's trail 14 px further right, so the trail starts at 94 and the page's title at 80 (both 80 today); the rail's glyphs do not move |
| the same on road B (not taken) | its list 44 lower; 17 px left to the tail at 1024 by 768 (61 today) |
| a project's card from 1024 up | 12 taller (159 to 171 at 1440) |
| the right bar of the defect page, the report and Test cases | 40 to 46 |
| Provenance's test links (Created from, Last found). The rules are gated on the pointer alone, so below 1024 the defect's sheet takes them too, with the header's 4 px rooms and the tab's whole underline; the compare picker's boxes are not reached there (nothing opens it: the sheet draws no caret, and Shift+C yields under the sheet's modal layer) | 18 to 39 tall, to 44 |
| Manage | as before |
| the editor's bar at 820 and 1024; a tile's bar | 86 to 92; 32 to 44, the preview 12 shorter |
| the edited filter at 390 with three conditions | 88, scrolling, to 134; a board's Filter sheet at 390, one condition: the field 60 to 90, the name and the value on one line (the sheet's cap 70vw to 80vw), the + under them |
| Test runs' table at 1024 and up: the head; a row | 36.5 to 46; 34 to 45 |
| the Defects table: the head; a row | 35 to 46; 34 to 37 to 45 |

What a phone loses: one tap when a condition is removed (R6), the crosses in the bar, and a sticky
run head; a laptop at 1280 or 1366 loses the sticky head too. By test name a row grows to four
times its height at 390, for four lines that could not be read before. At 1440 with a finger, by
test name, a run's title loses 16 to 26 px to the two wider icons. At 390 a condition still shows
at rest as it does today; at 820 the Test cases bar shows two for one. Nothing scrolls sideways
that did not before: read at 320, 360, 390, 744, 820 and from 1024 up.

A head whose properties have no "+N" grows 8 under a finger: 4 over, 4 under.

## Acceptance

Cells in `touch-floors.e2e.ts`, each seen red first. J1, J2, J3 and D1 are that file's own cells.

| | Pins | Lot |
|---|---|---|
| K1 | J1 (the floor) and J2 (25 points) on every view of the lot, at rest and with its menus, cards and questions open: lots 1 to 3 at 390 and 820, lot 4 at 820 and 1024, lots 5 and 6 at 1024, 1180 and 1440 with touch, the rail expanded and collapsed (the mini toggle and the brand beside it from lot 5; in lot 6 both stand on the owed list) | all |
| K2 | The measure itself: a dropdown's row is a control; a row wholly covered by its own controls is left to them; a card's link is walked from a point no other control holds; a link is exempt by its row only where a tap on the row opens the same page and the row is 44 or more | 1, 2, 5 |
| K3 | The owed list: lots 1 and 2 delete the standing entries. What a later lot still owes on a view a lot reads goes on the list by class, with that lot's name: the conditions, their + and their input on the board's filter sheets (lot 1, owed by 3); the collapse toggle, the brand beside it in the mini rail, the report tree's level verbs at 1024 and 1180 and the compare bar's chips at 1180 (lot 6, owed by 5); the collapse toggle (lot 4, owed by 5). Each lot deletes its own; at lot 5 the list is empty | all |
| K4 | With the pane at 767 or less (390, 820, 1024, 1180, and 1366 with a mouse) no test name and no run title in a row is cut, no line of the tab is wider than its pane, the head is not sticky; at 1440 the row is on one line and the head sticks | 2 |
| K5 | A tap 1 px inside the band's edge, outside the paint: the caret opens its own row; the retry count its own; "+N" the properties; the expanded toggle collapses the rail and the mini one expands it; a table's checkbox selects | 2, 5, 6 |
| K6 | At 390 and 820 under touch no cross and no grip is drawn in the bar; the card's Remove condition takes the condition out of the address and the list reads again; focus lands on the filter's input; with a mouse the crosses are drawn and the card shows no such verb | 3 |
| K7 | At 390 the bar at rest shows one condition and "+1" for the cell's two; no condition is a red | 3 |
| K8 | In the dialog at 390 a finger drags the first condition's grip behind the second: the order in the address changes | 3 |
| K9 | The empty field reads 32 at rest and focused; with three conditions at 390 the field is 134 or less, does not scroll, its first line stands where it stood, and the list under it has not moved | 3 |
| K10 | At 820 and 1024 under touch each tile's bar shows one verb with its title in the name; the menu's three rows do what the three verbs do; a drag that starts on the bar beside the verb moves the tile; with a mouse the three verbs are there and the one is not | 4 |
| K11 | With touch at 1024 every row of the wide tables on Test runs, Projects, Storage and Defects is 45 or more | 5 |
| K12 | With touch at 1024 the Defects head's verbs do not lie over each other or the live dot; `?` opens the help; in the table the Status words stand level with the title | 6 |
| D1 | At 1440 with a mouse no box differs and no band is drawn, on the lot's views | all |

### Mutants, each red in its cell

| | Mutant | Red |
|---|---|---|
| M1 | the band dropped from a tab's menu | K1 |
| M2 | the dropdown rule removed | K1, only with K2's new control: without it green, which is the point of K2 |
| M3 | the container's limit set to 640 | K4 at 820 |
| M4 | the layout keyed on the window instead of the pane | K4 at 1024 |
| M5 | the head sticky again in a narrow pane | K4 |
| M6 | the retry count's 13 px dropped | K1 (J1) at 390: it answers 31 tall, the head lies over its band |
| M7 | the grouping switch's clip back | K1 |
| M8 | the crosses drawn again, 44 wide | K6, K7 |
| M9 | Remove condition drawn for every pointer | K6 with a mouse |
| M10 | `touch-action` dropped from the grip | K8 |
| M11 | the 20 px between the edited field's lines dropped | K1 (J2) |
| M12 | the empty field given the room of a full one | K9 |
| M13 | the three tile verbs drawn beside the one | K10 |
| M14 | the top resize handle back over the verb | K1 at 820 |
| M15 | the expanded toggle's square dropped; also: the mini form dropped for the square centred on today's paint | K1 at 1024, the rail expanded: 28 by 28; K1 (J2), the rail collapsed: the brand loses 5 of 25 |
| M16 | the table row's 45 dropped | K11 |
| M17 | the Status cell a flex box again under a finger | K12 |
| M18 | the keyboard help drawn under a finger | K12 |
| M19 | a rule of the lot moved out of `(pointer: coarse)` | D1 |

## The tests that move

- `filter-field.e2e.ts`: its cell of three conditions at 390 and 360 holds 88 at most under touch;
  lot 3 re-pins it. Its 32 px readings are of an empty field and hold.
- `torFilterBlocks.spec.ts` holds the grips in the accessibility tree by opacity alone; lot 3
  re-pins it: under a fine pointer as today, under a coarse one the bar's grips leave the tree and
  the dialog's stay.
- `dashboardKeyboardUndo.spec.ts` and `product-follow-ups-batch-3.e2e.ts` press the tile's Configure
  by its test id, with a mouse: the verb keeps the id, and they hold.
- `nav.e2e.ts`'s G1 cell reads the toggle's centre on the divider with a mouse, where nothing
  moves; its touch context is 800 wide, where the rail has no toggle. It holds.
- `defectsParity.spec.ts` reads the help verb in the markup, where it stays.
- `touchFloors.spec.ts` stays green: no `.tor-btn` or `.tor-verb` gets a `::before` of its own.
- The unit specs of the runs tab read words, roles and test ids, which do not move.
A lot that must re-pin another file counts it and tells the master.

## Evidence (A18, the full form)

One recipe, the `@pair` cells: shot before the assertions, light and dark, at the lot's widths and
at 1440 with a mouse; lot 2 also at 820, 1180 and 1366 with a mouse, where its layout moves.
Before: built at the lot's base on `main`. After: the tip. Each side's log names its commit and
every shot's sha256. Lots 5 and 6 shoot the rail expanded and collapsed. With the shots: the
floors' readings (box, hit, lost points), axe, and which shots are equal by their sums. THE UI
REVIEW is the full form in each lot; it opens every shot that differs. Beyond the floors it judges:
a board's strip (lot 1), the rows and heads of the runs tab as one list (lot 2), a group's block
and the card (lot 3), the tile's bar and its menu (lot 4), the tables' new pitch (lots 5 and 6).

## Colours and fonts

None moves. Remove condition wears the card's quiet verb; the tile's verb the bar's icon grammar.

## Zone and lots

Not the small class. Under `web/src` unless said; the count is of files outside `openspec/`.

| Lot | Files | Count |
|---|---|---|
| 1 | `styles/base.css`; `components/dashboards/`: `DashboardTabs.vue`, `DashboardNewPopover.vue`, `DashboardFilterBar.vue`, `BoardBareHeader.vue`, `DashboardRuntime.vue`; `views/`: `DashboardsManage.vue`, `DashboardBoardView.vue`; `web/STYLEGUIDE.md`; `touch-floors.e2e.ts` | 10 |
| 2 | `components/defects/runs/`: `RunsSurface.vue`, `RunsRow.vue`, `RunsGroupHeader.vue`; `components/defects/`: `DefectHeader.vue`, `tabs/SignatureTab.vue`, `tabs/MuteOverview.vue`; `touch-floors.e2e.ts` | 7 |
| 3 | `components/filter/`: `TorFilter.vue`, `TorFilterLane.vue`, `TorFilterValueStep.vue`, `TorFilterPicker.vue`, `TorGroupByPicker.vue`; `web/STYLEGUIDE.md`; `torFilter.spec.ts`, `torFilterBlocks.spec.ts`; `filter-field.e2e.ts`, `touch-floors.e2e.ts` | 10 |
| 4 | `components/dashboards/`: `DashboardBuilder.vue`, `DashboardGridEditor.vue`, `WidgetPalette.vue`, `DashboardSettingsPanel.vue`, `WidgetConfigPanel.vue`; `web/STYLEGUIDE.md`, `web/styleguide/TorListRow.md`; `touch-floors.e2e.ts` | 8 |
| 5 | `App.vue`; `components/`: `TestRunTable.vue`, `ui/TorListRow.vue`, `case/CaseOverview.vue`, `milestones/MilestonesTable.vue`, `report/ResultsTreeSidebar.vue`, `defects/compare/CompareFilterBar.vue`; `views/`: `CasesView.vue`, `DashboardView.vue`; `touch-floors.e2e.ts` | 10 |
| 6 | `styles/detail-chrome.css`; `components/defects/`: `DefectHeader.vue`, `RegistryLane.vue`, `RegistryRow.vue`, `overview/DefectsOverview.vue`, `compare/DefectComparePicker.vue`, `tabs/OverviewTab.vue`; `DefectView.vue` there if its own right bar needs the height; `touch-floors.e2e.ts` | 9 |

One lane, in this order: 1, 2, 3, 6, 4, 5. Where a second lane is free, the pairs that share
`touch-floors.e2e.ts` alone are 1 with 2, 3 with 6, 4 with 5; the second of a pair to land merges
`main` and runs the whole file again. 4 waits for 1 (the menu's rows) and for 3 (the pinned
filter's field); 6 for 2 (`DefectHeader`). Lot 6's table rows stand 45 only once lot 5 lands, so
K11 on Defects is lot 5's, and K12 and the Status cell lot 6's.
K1 with the rail collapsed is lot 5's (`App.vue`), read on every wide page; lot 6 reads its own
views there too, the rename pencil among them.
`detail-chrome.css` also draws the report's and the Test cases' right bar: lot 6 shoots both.
`TorListRow` draws on many pages: lot 5 names each view whose rows move. Lot 4 writes the guide's
words for lots 4, 5 and 6: lot 5 is full.

## Returned

| To | What | Why |
|---|---|---|
| the queue, with the wide Defects table | its Status column hangs from the row's top with a mouse; at 1024 the table is 970 px in a pane of 804 (978 with this change's checkboxes); at 1180, the rail expanded, the end of "Suggested" stands past the pane's edge under a finger (whole before this change) | pixels at rest for a mouse, and a layout of its own; R8 keeps the first from showing under a finger |
| the queue, with the table widget | the alignment of its heads | they hold no control, so no floor is owed |
| a micro | `TestRunTable`'s `groups` branch | no view draws it: remove it, or say who will |
| the queue | Settings, Labels and properties at 1024: 915 px in a region of 804, all its controls whole | sideways overflow, not a floor; seen by this sweep |

## Unsure of

- **Q1. Two taps to remove a condition** (R6): RULED by the owner, "Do the changes u recommend."
  (Dec 30): yes. Not taken: a 44 px cross and a bar that shows "+2" on a phone.
- **Q2. The run's head at 820** grows from 61 to 115 px, since the branch and the properties take a
  line each. On one line together it would be about 32 less, but they are two slots of the row. Lot
  2's UI review rules it.
- **Q3. K8's drop is not proven.** The prototype showed the finger's moves arriving, not a condition
  landing. If the drop fails on touch for a second reason, lot 3 stops and says so.
- **Q4. The split strip** was read by its markup set into the tab, not by a real hand-off from the
  compare view. Lot 2 stages the real one.
- **Q5. Two things not staged:** the filter picker's commit verb (its size is from the source) and
  the Group by card at 390.
- **Q6. The prototype is CSS**, not the components, and the tile's menu, Remove condition and the
  unticked road to an empty condition were not built. A lot begins by reading its own views.
- **Q7. Not measured:** the dark theme (no colour moves), a real finger, WebKit.
- **Q8. The mini rail's toggle** (R9): RULED by the owner, "Do the changes u recommend." (Dec 30):
  road A, whose reading holds; it goes further the way of the owner's "small offset from the line,
  so it is not as close to the logo". Not taken: C, and B, which undoes two of the owner's words and
  the G1 sketch, and it needs "The rail centers and holds one grid" MODIFIED too.
- **Q9. The Filter sheet at 390**: RULED by the review, lot 1 picks the form: it takes the 2 px
  inside the sheet or by its offset, and K1 reads 44 either way.
