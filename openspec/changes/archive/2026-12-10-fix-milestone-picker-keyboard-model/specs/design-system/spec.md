# design-system Specification (delta)

## MODIFIED Requirements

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
