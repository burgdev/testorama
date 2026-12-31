## MODIFIED Requirements

### Requirement: The coarse-pointer floor reaches the named sites

Under `@media (pointer: coarse)` each control in this table SHALL have
a hit area of at least 44 px tall at 390 and at 820 with touch on (the wide
tier's rows from 1024 up with touch on), measured as where a tap lands: the points
walked out from the control's
centre, 1 px at a time, while `document.elementFromPoint` resolves
inside the control (its `::before` band included), never as a
pseudo-element's computed size:

| Surface | Controls |
|---|---|
| Milestones (`MilestonesView.vue`) | Re-derive, Show archived, New milestone |
| Report head (`TestRunReportView.vue`) | Zen, Report menu, the milestone control, the back and Overview verbs |
| Run switcher (`RunSwitcher.vue`) | its trigger |
| Report and Cases status chips (`.rp-sbtn`) | every count chip |
| Report tree (`TreeNodeRow.vue`) | every row (the row's own box) |
| Board (`components/dashboards/**`, `DashboardsManage.vue`) | More and Filter; and every other control, at rest and with its sheets, menus, popovers and questions open (openspec fix-touch-floors-rest): a tab's menu, the pin, Auto-refresh, Fullscreen, Edit, the More sheet and menu, Manage's rows and the templates, the new popover, the delete question, the filter bar and its sheets, the editor's bar, palette and panels |
| Shell crumb (`App.vue`) | the root link at the compact tier |
| Traceback viewer (`TracebackView.vue`; the block's copy, download and fullscreen sit on the error-block title, `ResultErrorBlock.vue`) | copy, download, fullscreen, syntax, Wrap |
| Filter groups editor (`FilterGroupsEditor.vue`) | the group row's three icon verbs: Move up, Move down, Delete group |
| Attachment chip (`AttachmentChip.vue`), on the sheet and on the wide plane | its island verbs: the rendered or source switch, the syntax toggle, fullscreen, download |
| Milestones table (`MilestonesTable.vue`, `MilestoneRowMenu.vue`) | the expand verb and the row menu's trigger, at 1024 with touch on (the tablet's table) |
| Settings, every section of both scopes (`components/settings/**`, `components/detectors/**`, `MilestoneSourcesCard.vue`) | every live control, at rest, with its forms, questions and dialogs open, at 390 and 820 |
| Preferences, every section (`components/preferences/**`) | every live control, at rest, with its forms, questions and dialogs open, at 390 and 820 |
| The defect's Test runs tab (`components/defects/runs/**`) and three controls of its page (`DefectHeader.vue`, `tabs/SignatureTab.vue`, `tabs/MuteOverview.vue`) | the grouping switch, Expand all and Collapse all, Retry, Clear filter, the carets, the run's id, the properties' verb, the row's link, the retry count, each attempt; the split strip's cross, the confidence link, the driving defect's link (openspec fix-touch-floors-rest) |
| The filter bar's conditions (`filter/TorFilter.vue`, `TorFilterLane.vue`, `TorFilterValueStep.vue`, `TorFilterPicker.vue`, `TorGroupByPicker.vue`) | under a finger: a condition's name, each of its values, the connectors, "+N", a named filter, the card's verbs and rows, the picker's commit verb, the grips where they are drawn (openspec fix-touch-floors-rest) |
| The wide tier, 1024 and up with touch on (`App.vue`, `TestRunTable.vue`, `ui/TorListRow.vue`, `defects/compare/DefectComparePicker.vue`, `defects/RegistryLane.vue`, `defects/RegistryRow.vue`, `styles/detail-chrome.css`) | the rail's collapse toggle, the rail expanded and collapsed; the heads that sort; every row of the wide tables; the compare picker's cross, dots and verbs; the defect head's verbs and links; the list's heads and select-all; the right bar's icons (openspec fix-touch-floors-rest) |

An icon-only trigger among them (no visible text) SHALL also stand
44 px wide; a text control SHALL keep its own width. The traceback
viewer's vendored buttons SHALL draw their own extension (the parity
components' button element, never a pseudo-element on the island's
wrapper). On fine pointers no visual geometry SHALL change: the desktop
baselines of these surfaces SHALL stay byte-identical, except each
Defects baseline that shows the badge chip on the active band (light
and dark), re-taken once with the chip's ground as its only difference.

The measure SHALL see what the computed reading cannot: an ancestor's
clip (`overflow: hidden`) or a later sibling's band over the extension
cuts the hit and leaves the computed style unchanged, and the measure
reads the shorter area. The coarse-floor cell SHALL prove its own measure
in the same run: one measured control clipped at runtime (its parent set
to `overflow: hidden` at the control's own height) reads below the floor,
and reads the floor again once restored. A control the measure finds
below the floor is a finding with its numbers, returned to the master;
the cell SHALL never be loosened to pass it. THE ROWS OF A DROPDOWN MENU ARE
CONTROLS TOO (openspec fix-touch-floors-rest, R5): they carry no role, so one
rule in `base.css` SHALL stand every menu's row 44 px tall under a coarse
pointer, and the sweep SHALL read the row by its class.

THE ICON-ONLY RULE IS GENERAL (STYLEGUIDE "A11y floors";
fix-a11y-floors-and-popovers, design R8): on any surface, a trigger with
no visible text SHALL have a hit area 44 px wide under `@media (pointer: coarse)`
with its painted height kept, whether or not it sits in the table above: by
the house's square band (`tor-hit-square`, openspec fix-touch-floors) where
nothing to press stands beside it, else by standing 44 px wide itself. The
first site outside the table is the filter bar (`filter/TorFilter.vue`):
its add-a-condition action, and its save and expand actions where a
filter is present (openspec simplify-filter-field: the two are not
rendered without one, and the syntax help verb is a text control in the
picker's foot, 44 px tall by its own box). A surface's
journey sweep (the audit's S-C5 cell) SHALL read every interactive
element in reach by this requirement's measure, each given room first,
clear of the sticky bars: tall for all, wide too where it is icon-only;
a text control keeps its own width.
Under a fine pointer an icon-only square trigger's hit area SHALL stand
at least 24 by 24, its painted geometry unchanged (the house's first
fine-pointer hit rule: the filter groups editor's chip remove,
fix-filter-group-membership-persist).
THE TIERS OF THE THREE ROWS fix-narrow-tier-overflow ADDS ARE THEIR OWN
(the floor is the pointer's, never the width's): the filter groups
editor's row verbs and the attachment chip's island verbs are measured
at 390, 820 and 1024 with touch on (the chip's on both its mounts: the
sheet below 1024, the wide plane from 1024), and the milestones table's
two triggers at 1024 with touch on (the wide tier's table alone: its
row is not read by the 390 scenario; the narrow tier's two triggers hold
the floor by "Every control answers a finger over 44 px", measured at 390
and 820). The attachment chip's floor stands
under `@media (pointer: coarse)` alone (on the tip it stood under the
width line `max-width: 640px`, and the chip's verbs hit 24 by 24 at 820
and 1024 with touch on); the editor's row verbs take the box floor, 44
by 44, never `.tor-hit` (three verbs 8 px apart: a later sibling's band
eats the inset); the milestones table's two triggers, the wide tier's
alone, take the house's band and a 44 wide box (the tablet's row is 54
tall: nothing paints outside the band, the row does not grow).

A SETTINGS TABLE THAT DOES NOT FIT BECOMES ROWS (openspec
fix-touch-floors-settings): the tables of Settings and Preferences SHALL
NOT scroll sideways and SHALL NOT be cut. Runtime settings, Label kinds,
My notifications and My tokens below 1024, and the property keys of Value types,
Milestone sources, Requirement sources, Template variables and the import preview's changes at 640 and below, SHALL render each entry as a row: the name first, with
a single verb or a status at its right; then a line for each other
column, the column's word before its whole value; several verbs on a last
line of their own; a confirm question on a full line. The head row SHALL
be hidden from the eye alone: the table, its rows, cells and column
heads keep their roles, written in the markup. The column's word SHALL be drawn and not spoken: a cell's accessible name is its value alone. One shared rule SHALL carry the layout. Above
those widths they stay tables while their room holds them ("A Settings
table follows its own room"), their rows at least 45 px tall under a
coarse pointer. The layout follows the width, the floor the pointer.

TOUCH HOVER STICK IS PREVENTED BY POINTER MEDIA (openspec
fix-product-follow-ups-batch-3, item 6, extending
`fix-phone-tier-report-and-picker-defects` item 6 on
`TestRunGroupedList`): on touch devices (`(hover: hover)` false), the
browser retains `:hover` on a tapped control until a tap elsewhere.
Hover-only paint rules on measured touch-stick sites (`StyleguideView`
`.sg-rail-btn:hover`, `base.css` `.tor-row-on.tor-row-on.tor-row-on:hover`,
and `TorGroupLevels` `.tgl-pick:hover`, `.tgl-x:hover`,
`.tgl-add:hover`, `.tgl-quick:hover`, joining `TestRunGroupedList`
`.ghead-toggle:hover` and `.gnarrow:hover`) SHALL be gated behind
`@media (hover: hover)`. Every base rule and every `:focus-visible`
rule SHALL remain outside `@media (hover: hover)` so desktop pointer
hover stays byte-identical, touch taps retain resting paint, and
keyboard focus indicators stay intact on every device.

#### Scenario: The floor holds at 390 with touch

- **WHEN** each surface of the table renders at 390 with touch on
- **THEN** every listed control's hit area, walked out from its centre,
  spans at least 44 px tall (44 px wide where it is icon-only), a real
  tap 1 px inside the swept edge of one control per surface activates
  it, and the runtime-clipped control reads below the floor

#### Scenario: A row is its own target

- **WHEN** the report tree renders on a coarse pointer
- **THEN** every row's box is at least 44 px tall; on a fine pointer the
  rows keep today's height

#### Scenario: Desktop is untouched

- **WHEN** the same surfaces render at 1440 with a fine pointer
- **THEN** no control's box changes and the visual baselines pass
  byte-identical; the Defects baselines that show the badge chip on the
  active band are the named exception (re-taken once, their only
  difference the chip's ground)

#### Scenario: A clipped hit extension is seen as too small

- **WHEN** a control keeps a 44 px hit extension only as a pseudo-element
  that an ancestor clips (a title part with `overflow: hidden`), or the
  cell clips one measured control at runtime
- **THEN** the measure reads the smaller hit area and a tap at the edge of
  the 44 px square misses the control; the computed reading restored (the pseudo-element's computed size) reads 44 there and fails the cell's self-check

#### Scenario: The filter bar's actions at 390

- **WHEN** the Defects registry renders at 390 with touch on, once with
  a filter and once without, and the field picker is opened
- **THEN** with a filter the filter bar's three icon-only actions (add,
  save, expand) each measure a hit of at least 44px in both directions
  and a tap 1px inside the save action's left band opens the save form;
  without one the add action alone stands there and measures the same;
  the picker's syntax help verb measures at least 44px tall by its own
  box and a tap 1px inside its top edge opens the syntax help; and the
  sweep of every interactive element in reach finds none under the floor
  (the coarse rule dropped from `TorFilter.vue` reds the sweep naming
  the three)

#### Scenario: A fine pointer gives an icon-only square trigger a 24 by 24 hit area

- **WHEN** the pointer is fine and an icon-only square trigger narrower
  than 24 sits in a chip or a row (the first site: the filter groups
  editor's chip remove, `FilterGroupsEditor.vue`'s `.member-x`)
- **THEN** the component's own rule under `@media (pointer: fine)`
  centres a transparent `::before` inset of 24 by 24 on the control
  (`position: relative` on the control, `inset: calc(50% - 12px)` on
  its pseudo), the painted box unchanged; the F-unit cell of
  `web/tests/filterGroupsEditor.spec.ts` reads both rules and no
  `::before` of the remove outside a media query (the fine rule dropped
  reds it at "the remove hosts its inset"; the rule bare outside its
  media block reds it at that line or at "no ::before of the remove
  outside a media query")

#### Scenario: The filter groups editor's row verbs at the phone tier

- **WHEN** the Settings' Filter groups section holds groups of one, two, three and five members at 390 with touch on, in either theme
- **THEN** each row's three verbs hit at least 44 by 44 (walked from each centre), the three stand on ONE line on every row whatever the member count, right-aligned to the row's content edge, and a tap 1 px inside a verb's edge fires it; at 1440 with a mouse each verb hits 24 by 24 on the name's line and no pixel moves; on the tip the verbs hit 24 by 24 and a one-member row with a wide chip split them across two lines (Delete alone under)

#### Scenario: The attachment chip's island verbs on a tablet

- **WHEN** an attachment chip renders in the detail sheet at 820 with touch on, or on the wide plane at 1024 with touch on, in either theme
- **THEN** every island verb hits at least 44 by 44 and the chip's main verb at least 44 tall; at 1440 with a mouse the verbs stay 24 by 24 and the row 32 tall; with a mouse at 640 and below they stand 24 by 24 as well (the width line's floor is gone: on the tip 44 by 44 there); on the tip the verbs hit 24 by 24 at both tiers (the floor stood on the width line alone)

#### Scenario: The milestones table's triggers on a tablet

- **WHEN** the Milestones page renders its table at 1024 with touch on, in either theme
- **THEN** the expand verb and the row menu's trigger each hit at least 44 by 44 (the trigger read once the wrap scrolls its Actions column into view) while the row keeps the height it has with a mouse; below 1024 with touch on the narrow rows' two triggers hold 44 by 44 by "Every control answers a finger over 44 px"; with the coarse rule dropped both hit 24 by 24; at 1440 with a mouse both boxes are 24 by 24 as before

#### Scenario: Tapped controls keep resting paint on touch while keeping hover on fine pointers

- **WHEN** a user taps `.sg-rail-btn` on `/_styleguide` or `.tgl-pick` / `.tgl-add` on a grouped list at 390 with touch on (`(hover: hover)` false) in either theme, and when a mouse hovers and leaves those same controls at 1440 (`(hover: hover)` true)
- **THEN** on touch after the tap, `.sg-rail-btn` paints its resting `.tor-row-on` background and secondary ink (not the stuck hover tint or primary ink: light `0.10` not `0.13`, dark `0.12` not `0.17`), and `.tgl-pick` / `.tgl-add` keep transparent resting backgrounds (not `--color-control-bg-hover`); on a mouse at 1440, hover paints the same wash and ink and leaving clears them; and `:focus-visible` remains outside `@media (hover: hover)` on every `TorGroupLevels` control; dropping `@media (hover: hover)` from any site restores the stuck touch paint and reds both its source pin and journey cell, while wrapping a base or `:focus-visible` rule inside `@media (hover: hover)` reds the source pin

#### Scenario: Settings and Preferences under a finger

- **WHEN** a section of Settings, at either scope, or of Preferences renders at 390 and at 820 with touch on, at rest and with its forms, questions and dialogs open
- **THEN** every live control hits at least 44 px tall (44 wide where it is icon-only) and every point of its own paint answers to it; on the tip 150 of the 213 controls of Labels and properties were short, Link types' order pair the smallest at 22 by 14

#### Scenario: Server's table on a phone and on a tablet

- **WHEN** Settings, Global, Server renders at 320, 390 and 820 with touch on
- **THEN** neither the document nor the main region scrolls sideways; each runtime setting shows its name with Delete at its right, then "Value" and "Updated" each before its whole value; a tap 1 px inside the edge of Delete's hit area asks the question; on the tip the table stood 746 px wide in 366, and in 732 at 820; the shared rule dropped reds the cell at every one of the three widths

#### Scenario: The other tables on a phone

- **WHEN** Label kinds, the property keys of Value types, Milestone sources, Requirement sources, Template variables, My notifications, My tokens and the import preview's changes render at 320 and 390
- **THEN** none scrolls sideways, each value has its column's word in view before it, and the column heads are still found by their role

#### Scenario: A table that fits stays a table

- **WHEN** the property keys of Value types, Milestone sources, Requirement sources and Template variables render at 820 with touch on
- **THEN** the head row is in view, nothing scrolls sideways, and the Delete of a requirement source hits 44 by 44, every row at least 45 px tall; a row set to 44 px reds the cell

#### Scenario: Each picker in Spaces says what it assigns

- **WHEN** Settings, Global, Spaces renders with projects outside a space, whether or not there is a space to pick
- **THEN** each picker's field that takes focus is named by its own words and its project or space ("Assign to: checkout-service", "Assign a project: Payments platform"), no two alike, and axe finds no `label` violation; the name dropped from the field reds the cell

#### Scenario: The API key field stays in its pane

- **WHEN** Preferences, Connection & data renders at 390 and at 820
- **THEN** the key field ends inside its pane; on the tip it ended 24 px past it at 820

#### Scenario: The boards, the runs tab and the conditions under a finger

- **WHEN** a board with its sheets, menus and questions open, Manage, the editor, the
  defect's Test runs tab and its page, and the filter bar on each list that carries it
  render at 390 and at 820 with touch on
- **THEN** every listed control's hit area spans at least 44 px tall (44 wide where it is
  icon-only) and no point of any control's paint answers another control; on the tip 205
  readings of the boards' controls, 255 of the runs tab's and 179 of the conditions' were
  short, and 67 of the conditions' lost points to their neighbours

#### Scenario: The wide tier under a finger, both states of the rail

- **WHEN** every wide page renders at 1024, 1180 and 1440 with touch on, the rail expanded
  and collapsed by its preference
- **THEN** every listed control meets the floor in both states, the collapse toggle answers
  44 by 44 in both, and none of the 25 points of the brand, the root crumb, the list's items or the page's first verb answers to it in either; on the tip the toggle answered 28 by 28,
  and 889 readings of the wide pages' controls were short

### Requirement: Every control answers a finger over 44 px

Every live control of the views below SHALL answer a tap over at least 44 px of
height under `(pointer: coarse)` at 390 and at 820 px wide, and one without visible text over at
least 44 px of width too, measured where the tap lands: from its centre, 1 px at a
time, while `document.elementFromPoint` answers with the control. Its painted box
SHALL NOT change: the hit area grows, not the control; a row that is itself the control
and an icon that stands 44 px wide among neighbours are the two exceptions, and in Settings
four places where controls stand in a grid or in a row of small fields: the icon picker's
icons, a report tab's chip, Link types' order pair, and its open or closed label and remove verb;
and under openspec fix-touch-floors-rest a tile's bar in the board's editor, which stands taller
under a finger, the wide tables' rows and heads (45 and 46 under a finger), a project card's trend
link and the test's links in a defect's Provenance (Created from, Last found; 44 tall), and the Test runs tab's rows and
heads in a pane of 767 px or less, with a mouse as with a finger. In Settings and Preferences a text field MAY give or take width where its line is laid out anew, and a switch's segment MAY widen, or below 360 give up side padding, to keep its label on one line. Three things are exempt: a
disabled control, a link inside a sentence, and a link whose whole row opens the same
page and stands 44 px tall or more. A row that is itself the control SHALL stand at least 44 px tall by its own box,
its stretched link's share included where the row wears a hairline.

THE MEASURE READS FOUR THINGS MORE (openspec fix-touch-floors-rest, K2): the row of a
dropdown menu is a control; a row wholly covered by its own controls is left to them; a
card's or a row's link is walked from a point no other control holds; and a link is exempt
by its row only where a tap on the row opens the same page and the row is 44 px tall or
more.

The shared controls SHALL carry the floor themselves, so a new use needs nothing: the
button family (`.tor-btn`, `.tor-verb`), the copy button, the failed states' Retry, the
dialog's close, the page head's description button, the zen pill, a toast's close,
`TorListRow`.

| Lot | Views |
|---|---|
| 1 | the shared controls wherever they stand; the shell; the sign-in form; the Projects, space, boards, Test runs, Test cases, Milestones' narrow and storage rows; Detach; History's run toggle; both sort menus |
| 2 | the report, the result view, the external result, the compare views |
| 3 | Milestones, the test case page, the defect page and sheet (its Test runs tab, the split strip's cross, the confidence link and the driving defect's link are `fix-touch-floors-rest`'s), the list heads, the section strips of Settings and Preferences |
| `fix-touch-floors-settings` | every section of Settings, at both scopes, and of Preferences |
| `fix-touch-floors-rest` | the boards, Manage and the editor, at 390, 820 and 1024; the defect's Test runs tab and its page's three controls, at 390 and 820; the filter bar's conditions wherever it renders, at 390 and 820; every wide page at 1024, 1180 and 1440 with touch on, the rail expanded and collapsed |

A control still owed by a later lot or a named change SHALL stand on the cell's own
list with its owner, and a listed control that meets the floor SHALL red the cell, so
the list only shrinks.

#### Scenario: The sweep of a view
- **WHEN** a view of a landed lot renders at 390 and at 820 with touch on, at rest and
  with its menus and dialogs open
- **THEN** every live control meets the floor or stands on the list with its owner; the
  family's selector removed from the band's rule reds the cell naming the dialogs' verbs

#### Scenario: The look is kept
- **WHEN** the same controls are read on a coarse pointer before and after
- **THEN** each painted box is equal, but for the exceptions named above; Detach given a
  44 px box reds the cell

#### Scenario: A row under a hairline
- **WHEN** the Projects list renders on a coarse pointer
- **THEN** each row's link answers over 44 px; a row 44 px tall with the hairline counted
  in it leaves the link 43 and reds the cell

#### Scenario: A tap in the band
- **WHEN** a finger lands 1 px inside the band's edge, outside the paint, of Detach, the
  theme switch, Retry, History's run toggle, Sign in and a dialog's Cancel
- **THEN** each does what a tap at its centre does

#### Scenario: A mouse sees no difference
- **WHEN** the same views render at 1440 with a fine pointer
- **THEN** no control's box differs, no band is drawn, and the visual baselines pass
  unchanged; the Test runs tab in a pane of 767 px or less is the one exception, its layout
  following the pane with a mouse as with a finger (openspec fix-touch-floors-rest)

#### Scenario: The measure's four readings

- **WHEN** the sweep reads a page with a dropdown open, a list row and a table row that
  carry their own controls, and a card whose link covers it, at 390 and at 820 with touch on
- **THEN** each menu row is read as a control and answers 44 px tall; the row covered by
  its controls is left to them and is no finding; the card's link is walked from a point
  no other control holds; and a link whose row opens the same page is exempt only while
  that row stands 44 px tall or more

### Requirement: TorPaneHeader

`ui/TorPaneHeader.vue` SHALL render a pane's title as a `TorPaneHeader`
at `--tor-text-md`/600 by default on both levels: level 1 renders the
page h1, level 2 an h2 of the same size, never larger. It SHALL take a
`size` prop (`'md'` the default, `'xl'`): at level 1 `'xl'` SHALL read
the List master's own page-title rule (`TorPageHeader.vue`:
`--tor-text-xl`/600/`--tor-tracking-tight`, one line with an ellipsis);
level 2 SHALL ignore it (never larger than level 1), and every host
that passes none SHALL keep `md` (the report's parity-pinned 15, Cases'
15 until its own change, the compare views). An empty `title` SHALL
render no title element; the count line and the top row SHALL render as
they do (a host whose tab is the title: the registry in the report's
Defects tab) (openspec unify-defects-runs-look). It SHALL take props
`title`, `level`, `count`, `back` (`{ label, to }`, a `RouterLink`
reading "‹ label") and `live` (the one `TorLiveDot`), a slot `nav` and
a slot `actions` holding at most one `TorToolbarMore`. From 1024 up at
level 1 it SHALL render TWO rows, the master's form: the top row (`back`
and `nav` at the left, a spacer, the `TorLiveDot` and `actions` at the
right) and the title row beneath (the h1 with its count); an empty
`nav` SHALL render nothing, so a pane with no back link and no verb
leads with nothing. At level 2 it SHALL render the one title row.
Cases' Group by control is the `TorGroupLevels` primitive, so it SHALL
leave the pane head for the `TorFilterBar`'s `quick` slot at every tier
(reading "Group by: None" flat, "Group by: Package" in the package
tree; openspec unify-defects-runs-look, Q2, RULED by the owner's word of 2026-12-07),
and its "Show hidden" toggle SHALL stay on the top row in `actions`
(at the wide tiers beside the live dot; the one item of the top row's
`TorToolbarMore` at the compact tier). Defects' top row SHALL carry its
live dot, its refresh verb, zen, the keyboard help (not drawn under a coarse pointer, where `?` still opens it) and the one
`TorToolbarMore`, and SHALL lead with its Overview and Select verbs in
`nav` (openspec unify-defects-runs-anatomy; the report's Defects tab's
top row leads with its Select verb alone, openspec
unify-defects-runs-look); the h1 with its count
stays on the title row, at `size="xl"` (openspec unify-defects-runs-look,
Q1 (a), RULED by the owner's word of 2026-12-07). Below 1024 a level-1 header SHALL
render ONE wrapping row instead (openspec unify-defects-runs-anatomy,
Q3, PENDING THE OWNER'S WORD): the h1 first, then the top row's parts at
its right in their order (`back`, `nav`, the live dot, `actions`); a
part that does not fit wraps under the title right-aligned, as
`TorPageHeader`'s actions do; the count line renders under that row and
spans its width; the separate top row renders from 1024 up only. Level
2 is unchanged, and the report, Cases, Defects and the three compare
views move together through this one rule. The Settings family's topic
headings SHALL use level 2 (an h2 above the `TorSection` sub-sections).
The header SHALL take `meta` (the rows' text and task 2.B read count
and meta) and its `level` SHALL be required (a pane header has no
natural level); at level 2 a set live dot SHALL sit in the title row,
one row staying one (ruled at the first landing).

#### Scenario: The two rows across the Workspaces

- **WHEN** the report, Cases and Defects render their level-1 headers
  side by side after their lanes

- **THEN** each h1 sits at the same y under a top row holding the live
  dot and the controls; Cases' Group by control reads in its
  `TorFilterBar`'s `quick` slot and its "Show hidden" toggle on the top
  row; Defects' top row leads with its Overview and Select verbs and its
  count sits with the h1

#### Scenario: The size is the host's

- **WHEN** Defects passes `size="xl"` and a level-2 header passes it too

- **THEN** Defects' h1 computes `--tor-text-xl`/600 with the tight
  tracking on one line, the level-2 h2 still computes `--tor-text-md`,
  and a host passing no size renders as before

#### Scenario: An empty title

- **WHEN** a host passes `title=""` with a count

- **THEN** no h1 or h2 renders, the top row and the count line do, and
  the header's accessible tree holds no empty heading

#### Scenario: The back slot

- **WHEN** a compare mode renders its header with `back="{ label: 'Run
  report', to: … }"`

- **THEN** a link reading "‹ Run report" leads the header, and
  activating it lands on the run's report

#### Scenario: Level 2 is never larger

- **WHEN** a split renders a level-1 and a level-2 `TorPaneHeader`

- **THEN** both titles compute the same font size and weight unless
  level 1 passes `size="xl"` (then level 2 keeps the default and is the
  smaller), the level-2 element is an `h2`, and the level-2 header
  holds no `TorLiveDot` unless `live` is set

#### Scenario: A Settings topic

- **WHEN** Preferences renders its Appearance topic after lane F

- **THEN** the topic's heading is a level-2 `TorPaneHeader` (an h2 at
  md/600) above its `TorSection` row groups

#### Scenario: One row below 1024

- **WHEN** Defects, Cases, the report and the three compare views render
  their level-1 headers at 390

- **THEN** each header is one wrapping row: the h1 with the top row's
  verbs and controls at its right (wrapping under the title when they
  do not fit) and the count line under it spanning the row; no separate
  icon-only row renders above the title

## ADDED Requirements

### Requirement: A dropdown menu's rows stand 44 under a finger

Under `@media (pointer: coarse)` every row of every dropdown menu SHALL stand 44 px tall by
its own box, by one rule in `base.css` over the menu library's option class, and SHALL be
read as a control by the floors' sweep. With a fine pointer a row SHALL keep today's height
and the desktop baselines SHALL stay byte-identical. A menu whose rows grow taller than its
room SHALL scroll inside the popover engine, never clip a row.

#### Scenario: A menu's rows under a finger

- **WHEN** a dashboard tab's menu, the refresh menu, Manage's row menu and a widget's menu
  open at 390, 820 and 1024 with touch on
- **THEN** every row's box is at least 44 px tall and a tap 1 px inside a row's top edge
  chooses it; on the tip the rows were 34 px tall; at 1440 with a mouse they are 34 and the
  shot is unchanged

### Requirement: The wide tables' rows stand 45 under a finger

From 1024 up, under `@media (pointer: coarse)`, a `TorListRow` SHALL stand at least 45 px
tall as a table row and a head that sorts 46, on Test runs, Projects, Storage and Defects. A
link whose whole row opens the same page SHALL be exempt only where that row stands 44 px
tall or more. In Defects the row itself SHALL take no tap, so its title SHALL
carry the band, its checkbox SHALL stand 44 wide, and its Status cell SHALL be a plain cell,
level with the title. A link or a row that opens another page than its row SHALL NOT be
exempt. With a fine pointer every row and head SHALL keep today's height.

#### Scenario: The tables at 1024 with touch

- **WHEN** Test runs, Projects (as a list), Storage and Defects render at 1024, 1180 and
  1440 with touch on
- **THEN** every body row is at least 45 px tall and every sorting head 46; in Defects the
  Status words stand level with the title and the checkbox answers 44 wide; on the tip the
  heads were 36.5 and the rows 34 to 40; at 1440 with a mouse the rows are as today

#### Scenario: The list's keyboard help under a finger

- **WHEN** the Defects list renders at 1024 with touch on
- **THEN** its head's verbs do not lie over each other or the live dot and its keyboard
  help is not drawn, while `?` still opens it from a keyboard; with a mouse the help is
  drawn as today

### Requirement: The rail's collapse toggle under a finger

From 1024 up, under `@media (pointer: coarse)`, the rail's collapse toggle SHALL answer over 44 by
44 with the rail expanded and collapsed, and no point of another control SHALL answer to it. While
the rail is expanded its paint of 28 SHALL keep its place on the divider and wear the house square
(`tor-hit-square`). While the rail is collapsed its paint SHALL stand 3 px further right than with a
fine pointer, its target SHALL reach from x 50 to 94 and y 4 to 48, the topbar's left padding SHALL
grow 14 px, no glyph of the rail SHALL move, and the brand beside the toggle SHALL answer over 44 px
of width (openspec fix-touch-floors-rest, Q8, ruled by the owner's word of 2026-12-30:
"Do the changes u recommend."). Below 1024 the toggle stays hidden, as today. With a fine pointer
the rail, expanded and collapsed, SHALL be as today, byte-identical.

#### Scenario: The toggle of the expanded rail

- **WHEN** any wide page renders at 1024, 1180 and 1440 with touch on, the rail expanded
- **THEN** the toggle answers 44 by 44, a tap 1 px inside the edge of its target collapses the
  rail, and all 25 points of the brand, the root crumb and the first item of the list answer to
  their own controls; on the tip the toggle answered 28 by 28; with a mouse the rail is as
  today and the G1 cell holds

#### Scenario: The toggle of the collapsed rail

- **WHEN** any wide page renders at 1024, 1180 and 1440 with touch on, the rail collapsed
- **THEN** the toggle answers 44 by 44, a tap 1 px inside each of the four edges of its target
  expands the rail, all 25 points of the brand and the root crumb answer to their own controls,
  the brand answers 44 wide, the breadcrumb starts at 94 and the page's title at 80, and the
  rail's glyphs stand where they stand with a fine pointer; on the tip the toggle answered 28 by
  28 and the brand 41 wide
