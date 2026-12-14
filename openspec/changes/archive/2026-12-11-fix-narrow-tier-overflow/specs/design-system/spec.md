# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: The coarse-pointer floor reaches the named sites

Under `@media (pointer: coarse)` each control in this table SHALL have
a hit area of at least 44 px tall at a 390 viewport with touch on,
measured as where a tap lands: the points walked out from the control's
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
| Board (`components/dashboards/**`) | More and Filter |
| Shell crumb (`App.vue`) | the root link at the compact tier |
| Traceback viewer (`TracebackView.vue`; the block's copy, download and fullscreen sit on the error-block title, `ResultErrorBlock.vue`) | copy, download, fullscreen, syntax, Wrap |
| Filter groups editor (`FilterGroupsEditor.vue`) | the group row's three icon verbs: Move up, Move down, Delete group |
| Attachment chip (`AttachmentChip.vue`), on the sheet and on the wide plane | its island verbs: the rendered or source switch, the syntax toggle, fullscreen, download |
| Milestones table (`MilestonesTable.vue`, `MilestoneRowMenu.vue`) | the expand verb and the row menu's trigger, at 1024 with touch on (the tablet's table) |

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
the cell SHALL never be loosened to pass it.

THE ICON-ONLY RULE IS GENERAL (STYLEGUIDE "A11y floors";
fix-a11y-floors-and-popovers, design R8): on any surface, a trigger with
no visible text SHALL stand 44 px wide under `@media (pointer: coarse)`
with its height kept, whether or not it sits in the table above. The
first site outside the table is the filter bar (`filter/TorFilter.vue`):
its add-a-condition, save, expand and syntax-help actions. A surface's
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
row is not read by the 390 scenario, the narrow tier's rows keeping
their 24 by 24 triggers, returned). The attachment chip's floor stands
under `@media (pointer: coarse)` alone (on the tip it stood under the
width line `max-width: 640px`, and the chip's verbs hit 24 by 24 at 820
and 1024 with touch on); the editor's row verbs take the box floor, 44
by 44, never `.tor-hit` (three verbs 8 px apart: a later sibling's band
eats the inset); the milestones table's two triggers, the wide tier's
alone, take the house's band and a 44 wide box (the tablet's row is 54
tall: nothing paints outside the band, the row does not grow).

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

- **WHEN** the Defects registry renders at 390 with touch on
- **THEN** the filter bar's four icon-only actions each measure a hit of
  at least 44px in both directions, a tap 1px inside the help action's
  left band opens the syntax help, and the sweep of every interactive
  element in reach finds none under the floor (the coarse rule dropped
  from `TorFilter.vue` reds the sweep naming the four)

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

- **WHEN** the Settings' Filters section holds groups of one, two, three and five members at 390 with touch on, in either theme
- **THEN** each row's three verbs hit at least 44 by 44 (walked from each centre), the three stand on ONE line on every row whatever the member count, right-aligned to the row's content edge, and a tap 1 px inside a verb's edge fires it; at 1440 with a mouse each verb hits 24 by 24 on the name's line and no pixel moves; on the tip the verbs hit 24 by 24 and a one-member row with a wide chip split them across two lines (Delete alone under)

#### Scenario: The attachment chip's island verbs on a tablet

- **WHEN** an attachment chip renders in the detail sheet at 820 with touch on, or on the wide plane at 1024 with touch on, in either theme
- **THEN** every island verb hits at least 44 by 44 and the chip's main verb at least 44 tall; at 1440 with a mouse the verbs stay 24 by 24 and the row 32 tall; with a mouse at 640 and below they stand 24 by 24 as well (the width line's floor is gone: on the tip 44 by 44 there); on the tip the verbs hit 24 by 24 at both tiers (the floor stood on the width line alone)

#### Scenario: The milestones table's triggers on a tablet

- **WHEN** the Milestones page renders its table at 1024 with touch on, in either theme
- **THEN** the expand verb and the row menu's trigger each hit at least 44 by 44 (the trigger read once the wrap scrolls its Actions column into view) while the row keeps the height it has with a mouse; below 1024 with touch on the two triggers keep their 24 by 24 boxes (the narrow tier's rows are returned: a TorListRow budget ruling); with the coarse rule dropped both hit 24 by 24; at 1440 with a mouse both boxes are 24 by 24 as before

### Requirement: The milestone picker's panel is a dialog over its list

The milestone picker's panel SHALL be a dialog over its list
(`MilestoneCombobox.vue`: the run page's report head in its compact
form, and the unassigned runs lane): the popover engine's `dialog` kind,
a panel whose role is `dialog`, named "Milestone", holding the filter
field ("Filter milestones or create one"), the loading, error and empty
notes, the list and the action error line. The list SHALL be one listbox
named "Milestones" whose options ARE the row buttons (each carrying its
`aria-selected`), reached through list items that take no role of their
own (presentational). The trigger's `aria-haspopup` SHALL read `dialog`,
and by the keyboard contract a Tab from the trigger of the open panel
SHALL enter the panel's first tabbable control, the filter field.
Measured before this change on the report head at 1440 and at 390 in both
themes: the panel wore the listbox role over the field and the notes,
the list carried no role, the options reached it through plain list
items, axe read `aria-required-children` critical on the panel and
`aria-required-parent` critical on every option, and a Tab from the
trigger left the trigger and closed the panel.

THE KEYBOARD MODEL: THE FIELD HOLDS FOCUS, THE ARROWS WALK THE OPTIONS AND
THE FIELD NAMES ITS CURSOR. Measured before this change on the tip
(`d048ecb4`), in Chromium alone (the only engine installed here), on the
report head at 1440 with a fine pointer and at 390 with touch, in both
themes (the cursor's cells in the light theme), and on the unassigned runs
lane: every open (a click, a tap at 390, Enter and Space on the trigger)
called focus on the filter field first and on
the engine's panel after it, so focus rested on the panel, where no key of
the picker acted (two ArrowDowns and an Enter moved nothing and wrote
nothing); by Tab alone the reader reached the field and then stood on EVERY
option in turn (eleven Tabs to leave a ten-row list, twelve with the clear
row), where the arrows and the letters were dead and Enter committed the row
it stood on; the field named no cursor (no combobox role, no
`aria-activedescendant`) while `aria-selected` named the run's assignment and
the highlighted row was the one Enter committed; the cursor was an index:
after a search it fell off the list in three of four measured cells (no row
highlighted, Enter quiet) and in the fourth rested on whichever row had taken
its index; and an assigned run's FIRST open (the list still to load) put the
cursor on the clear row, so an Enter on the field, reached by Tab, CLEARED
the assignment, where its second open put the cursor on the current row. The
model:

- THE OPEN SHALL LAND ON THE FILTER FIELD, by a pointer press, by Enter and
  by Space. The engine's own landing (`TorPopover`'s `openNow` queues it in
  the open) runs first; the picker's own landing SHALL be queued after it,
  from a watcher on the open (the shape the grouping picker, the filter
  picker and the run switcher land by). A focus call awaited inside the
  `update:open` handler runs BEFORE the engine's and is undone by it. A
  re-click on the trigger inside the exit fade of a close the engine
  began (the host's `open` still true through the fade) takes the
  engine's retake branch, which emits no `update:open`: no host's landing
  runs there and focus rests on the panel, in every search-first host
  alike; that path is the engine's owner's, outside this law.
- THE OPTIONS SHALL BE NO TAB STOPS. Each option SHALL stay its row button
  and carry `tabindex="-1"` and an id; the field SHALL be the panel's one
  tabbable control. By the keyboard contract Tab from the field SHALL close the panel
  and land on the first tabbable control after the trigger, Shift+Tab from
  the field SHALL close it on the trigger, and Tab from the trigger SHALL
  enter the field. The list SHALL carry no `tabindex`.
- THE FIELD SHALL BE THE COMBOBOX THAT NAMES ITS CURSOR: `role="combobox"`,
  `aria-autocomplete="list"`, `aria-controls` naming the listbox,
  `aria-expanded` true exactly while the listbox exists and false while the
  list loads, on its error and on its empty note, and `aria-activedescendant`
  naming the cursor's option's id exactly while the cursor rests on an
  option and none while it rests nowhere (a reference to nothing reds axe's
  `aria-valid-attr-value`, critical, measured). The cursor's option SHALL be
  the listbox's one `aria-selected` option and none other: the pick is told
  by the trigger's name and the current row's own style.
- THE CURSOR SHALL BELONG TO AN OPTION, NEVER TO A POSITION: the picker's
  state SHALL be the option under the cursor, or nowhere, and its index
  derived. The open SHALL hand the cursor the run's own row: the option of
  the run's current assignment where the run shows one and that option is
  listed (at once when the rows are cached, once the lazy list answers); a
  run that shows no assignment, or one whose milestone is not listed, SHALL
  rest the cursor nowhere. On every change of the listed options (a letter
  typed or removed, the list's answer landing) the cursor SHALL rest on the
  option it rested on while that option is still listed, at its new place;
  else, while a search is typed, on the first milestone option matched and,
  with none matched, on the create option; else, at rest, on the run's own
  row and, where the run has none, nowhere: a search never rests the cursor
  on the clear option by its own hand. ArrowDown and ArrowUp SHALL move the
  cursor to the next and the previous listed option, wrapping from the last
  to the first and from the first to the last (the clear and the create
  options are reached by this walk alone), and from nowhere ArrowDown SHALL
  rest it on the first listed option and ArrowUp on the last; the cursor's
  row SHALL be scrolled into view. An option SHALL be listed exactly while
  its row is rendered under the listbox: while no listbox is under the panel
  (the list loading, its error shown) the clear option and the create option
  the picker holds take no cursor, the cursor rests nowhere, the arrows and
  Enter are quiet, and the settle runs when the listbox appears (the create
  row of a name typed on the empty note). The pointer's hover SHALL move the
  cursor to the option under it.
- Enter SHALL commit the option under the cursor and close the picker: a
  milestone's option assigns it (every pick writes the manual source, the
  current assignment's option alike: the road by which a derived assignment
  becomes manual), the create option creates the milestone and assigns it,
  the clear option clears; with the cursor nowhere Enter SHALL be quiet
  (nothing written, the picker open). A repeated Enter keydown (Enter held
  from the trigger's own activation; the arrows keep their repeat) SHALL
  commit nothing. Escape stays the
  engine's.
- A pointer press on any part of the picker's content under the panel but
  the field (the list, the notes, the space between and around them) SHALL
  NOT move focus off the field; a press on a row SHALL commit it as Enter
  does. The engine panel's own padding around the content is the engine's:
  a press there rests focus on the panel, and one Tab returns to the field.

#### Scenario: The milestone picker's panel under the scan and the Tab

- **WHEN** the milestone picker opens on the run page's report head at
  390 with touch in each theme, its panel and trigger are read by role
  and attribute, a Tab is pressed on the trigger while the panel is
  open, and axe scans the panel at every impact level

- **THEN** the panel's role is `dialog` under its name, the trigger's
  `aria-haspopup` is `dialog`, exactly one listbox sits under the panel
  and it is every option's own (each option's nearest listbox), no
  element under the panel reads as a list item, the Tab lands on the
  filter field with the panel still open, and `aria-required-children`,
  `aria-required-parent` and `aria-allowed-role` read zero; with the
  `listbox` kind mounted again the scan reads `aria-required-children`
  critical on the panel and `aria-required-parent` critical on every
  option and the Tab leaves the trigger; with the list's role alone the
  scan reads `aria-required-children` critical on the list and
  `listitem` serious on every row's wrapper

#### Scenario: The open lands on the filter field

- **WHEN** the milestone picker opens on the run page's report head at 1440
  with a fine pointer and at 390 with touch, in both themes, by a click on
  the trigger (a tap at 390), by Enter and by Space on the focused trigger,
  and by a click on the unassigned runs lane's picker

- **THEN** focus rests on the filter field with the panel open, and the field
  wears the house ring after the keyboard's open (the landing call moved
  back inside the `update:open` handler: focus rests on the engine's panel)

#### Scenario: The options are no tab stops

- **WHEN** the panel is open with its list overflowing and the reader presses
  Tab on the field, Shift+Tab on the field, and Tab on the trigger while the
  panel is open

- **THEN** Tab from the field closes the panel and lands on the first
  tabbable control after the trigger, read as a fact while the panel is
  open, with no layer left; Shift+Tab from the field closes it on the
  trigger; Tab from the trigger enters the field; the engine's own reader
  finds one tabbable control in the panel (an option's `tabindex` dropped:
  Tab from the field rests on that row)

#### Scenario: The field is the combobox and names its cursor

- **WHEN** the panel is open with its cursor on an option, the arrows move
  the cursor and the pointer's hover rests it on another row, and axe scans
  the panel at every impact level with the cursor on a row and with it
  nowhere

- **THEN** the field reads `role="combobox"`, `aria-autocomplete="list"`,
  `aria-controls` naming the listbox and `aria-expanded="true"`; its
  `aria-activedescendant` equals the id of the ONE option reading
  `aria-selected="true"`, and the two move together with the cursor; with
  the cursor nowhere the attribute is absent and no option is selected; the
  scan reads zero violations in each state (the descendant dropped: nothing
  names the cursor; the descendant left naming a row that left the list:
  `aria-valid-attr-value` critical; `aria-selected` back on the pick's row:
  a reader is told what Enter does not do)

#### Scenario: The open hands the cursor the run's own row

- **WHEN** a run assigned a milestone opens the picker for the first time
  (its list still to load) and, on another run that shows no assignment,
  the picker opens with its rows cached, and Enter is pressed on the field
  in each

- **THEN** on the assigned run the lazy answer lands and the cursor rests on
  the current assignment's option, named and selected, and Enter writes
  that same milestone and closes the picker; on the unassigned run nothing
  is named, no option is selected, Enter is quiet and the run stays
  unassigned (the cursor's home dropped to the first row: on the assigned
  run the first open rests the cursor on the clear option and Enter CLEARS
  the assignment; on the unassigned run Enter assigns the first milestone;
  the home bound to the open alone: the lazy answer lands and nothing is
  named, Enter quiet)

#### Scenario: The cursor belongs to an option across a search

- **WHEN** a search is typed a letter at a time and cleared a letter at a
  time with the cursor on an option, on a run that shows an assignment

- **THEN** while its option is matched the cursor stays on it at its new
  place; once its option has left the list the cursor rests on the first
  milestone option matched; a name matching no milestone rests it on the
  create option and Enter creates that milestone and assigns it; the search
  cleared never rests the cursor on the clear option (the settle dropped,
  the cursor an index: after a search no row is highlighted and Enter is
  quiet, or another row is under the cursor)

#### Scenario: The arrows walk every option; a held Enter is quiet

- **WHEN** the cursor rests nowhere and ArrowDown, then ArrowUp, are pressed;
  when the cursor walks past the last option and back before the first; and
  when a keydown Enter whose `repeat` is set is dispatched on the field

- **THEN** ArrowDown from nowhere rests the cursor on the first listed
  option and ArrowUp on the last; the walk wraps, the clear and the create
  options reached by the walk alone, and in an overflowing list the
  cursor's row is scrolled into view; the repeated Enter commits nothing
  (the wrap dropped: the walk stops at the ends; the repeat guard dropped:
  the held key commits the row under the cursor; the scroll dropped: the
  cursor's row stays under the fold)

#### Scenario: A pointer press keeps the field's focus

- **WHEN** the panel is open with focus on the field and the pointer presses
  the list's own box between two rows, the content's own padding beside the
  list, and then a row

- **THEN** focus stays on the field after the first two presses and the
  picker stays open; the row's press commits it and closes the picker (the
  press's default focus move restored: focus falls to the engine's panel,
  where no key of the picker acts)

#### Scenario: The list absent reads expanded false

- **WHEN** the picker opens while its list is loading, on a failed load, and
  on a project without an assignable milestone, on a run that shows no
  assignment; ArrowDown is pressed on the field during an assigned run's
  first load and after its failed one, a name is typed during the load and
  after a failed one, and a name is typed on the empty note

- **THEN** while no listbox is under the panel the field reads
  `aria-expanded="false"`, names no descendant, no option is selected, and
  Enter and the arrows are quiet: the cursor rests nowhere though the picker
  hold the clear option or the create option; the name typed on the empty
  note raises the listbox with the create option alone, and the field then
  reads `aria-expanded="true"`, names the create option, which is the one
  selected option, and Enter creates that milestone and assigns it
  (`aria-expanded` pinned true and the settle dropped; the cursor bound to
  the options alone: ArrowDown during
  an assigned run's first load rests it on the unrendered clear option and
  Enter CLEARS the assignment; a letter typed during the load names a row
  that is not under the panel: `aria-valid-attr-value` critical)

#### Scenario: A long milestone name carries its whole text in the row's title

- **WHEN** the panel lists a milestone whose name is longer than the row's name span shows (a 97-character name at 1440 and at 390: 236 px shown of 614)
- **THEN** that row carries `title` with the milestone's whole name while the name span stays ellipsized on one line and the row keeps a short name's height; the create row and the clear row carry no `title`; with the title dropped the row carries none (on the tip no milestone row carried one: the name was read nowhere in the panel)

## ADDED Requirements

### Requirement: A List table's wide wrap is the containing block of its rows' positioned parts

A List table's wide wrap SHALL be the containing block of its rows'
positioned parts: a table rendered from 1024 inside a horizontal
scroll guard (`MilestonesTable.vue`'s `.tbl-wrap`, `overflow-x: auto`)
takes `position: relative` on the guard when the table holds an
absolutely positioned part (today the Milestones table's Actions head
alone: `TestRunTable.vue`'s `.tablewrap` is the other guarded List
table and holds none), so such a part (the Actions head's
screen-reader text) is clipped by the guard with the table and never
extends the document's scrollable area.
`document.documentElement.scrollWidth` SHALL equal the viewport's width
at 1024 and at every wider width, whatever the table's content (on the
tip it read 1080 in 1024 with two short-named milestones and 1228 with
a 97-character one: the screen-reader span's static position rode the
overflowing table while its containing block was the document's).

#### Scenario: The Milestones page at 1024 with a long name

- **WHEN** the Milestones page lists three milestones, one named with 97 characters, at 1024, with a mouse and with touch on
- **THEN** the document's width is the viewport's (1024), the guard alone scrolls its table, and on the touch viewport the layout width stays 1024 (on the tip the document read 1228 and the touch layout viewport widened to it); with `position: relative` dropped from the guard the document reads 1080 with the short names and 1228 with the long one

### Requirement: A ghost verb's hover keeps the family's margin on any ground

A `.tor-btn.ghost` under the pointer SHALL keep its label at the
family's margin, at least 7:1, on every ground the house paints, a
hovered row's wash under the verb included (on the tip the defect
picker's Attach verb read 4.50:1 in the dark theme on a doubled hover
wash). In the dark theme the family's hover rule SHALL paint its wash
over `--color-bg-overlay` (a `background-color` under a flat
`background-image` layer of `--color-control-bg-hover`, the entity-id
chip's shape), so the hovered verb's ground is its own wherever it
sits: on the planes that paint `--color-bg-overlay` (popovers,
dialogs, menus) the box is the one the tip painted, and off them in the
dark theme it is that same ground instead of the surface's wash: a
sheet's frame (`TorSheet.vue`'s `.tor-sheet-frame`) and a fullscreen's
(`TorFullscreen.vue`'s `.tor-fs`) paint `--color-bg-primary`, so a
hovered ghost there reads that ground too (by token: `#3b4242` to
`#465050`, its pair 8.71 to 7.08). The light theme's rule is unchanged
(its doubled pair read 10.23:1).

#### Scenario: The verb's own hover on the cursor row

- **WHEN** a ghost verb sits on a row that paints a hover wash and the pointer rests on the verb's own box, in either theme at 1440
- **THEN** the label measures at least 7:1 in the dark theme (about 7.08: the family's hovered pair on the overlay, the doubled wash hidden under the verb's ground) and in the light theme (about 10.23); with the dark rule dropped the dark pair reads about 4.50 again

#### Scenario: The hovered ghost keeps its ground off the overlay planes

- **WHEN** a ghost verb on a page's canvas, a card or a sheet's frame is under the pointer in the dark theme
- **THEN** its box reads the overlay's hovered ground (about `#465050`: on the tip the canvas's verb read `#373d3c`, a card's `#3b4242`); in the light theme the same verb's box is the surface's wash as before (the canvas's `#ced4d5`), and with the rule's dark scope dropped the light box moves
