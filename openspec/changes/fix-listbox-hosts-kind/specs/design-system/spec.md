# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: The popover keyboard contract

Every popover SHALL render through `ui/TorPopover` (law L38; Naive's
own dropdown and select menus are outside that law), and the primitive
SHALL hold this contract for every kind (`dialog`, `menu`, `listbox`)
while a popover is pinned open:

- Escape SHALL close it and return focus to its trigger, through the
  layer stack's one capture-phase listener (never a local Escape
  handler).
- Opening by keyboard (Enter, Space, the slot's `pin`) SHALL move focus
  into the panel.
- Tab from the panel's last tabbable control, or from a panel that holds
  none, SHALL close the popover and move focus to the first tabbable
  element after the trigger in document order, inside the trigger's own
  layer, skipping inert and hidden elements; when there is none, focus
  SHALL return to the trigger.
- Shift+Tab from the panel's first tabbable control, or from a panel
  that holds none, SHALL close the popover and return focus to the
  trigger.
- While a popover of kind `dialog` or `menu` is pinned open and its
  trigger holds focus, Tab SHALL move focus to the panel's first
  tabbable control (the panel when it holds none). A `listbox` popover's
  trigger SHALL NOT be intercepted.
- When focus moves from the panel or from the trigger to an element that
  is neither the trigger, nor inside the panel, nor inside a descendant
  layer's container, the popover SHALL close and focus SHALL stay where
  it went. Focus moving to nothing SHALL NOT close it.
- A popover panel SHALL NOT carry `aria-modal`. The dialog element of
  TorDialog, TorFullscreen and TorSheet SHALL carry `aria-modal="true"`.

The primitive SHALL add no `window` or `document` keydown listener. A
host trigger that binds its own keydown listener beside the slot props
SHALL keep the contract and SHALL NOT raise the merged-listener warning.
A hover preview (a popover that is open but not pinned) SHALL keep the
preview focus law: it takes and gives no focus.

A popover's `kind` names what its panel is. A `listbox` kind SHALL be
mounted only by a panel that IS the listbox, its options and nothing
else; a panel that holds a field, a list or any control SHALL mount
`dialog` and carry the `listbox` role on its inner list, under its own
name.

#### Scenario: Escape closes and returns focus

- **WHEN** a pinned popover's panel holds focus and Escape is pressed
- **THEN** the popover closes and its trigger holds focus

#### Scenario: Tab out of the panel continues after the trigger

- **WHEN** focus is on a pinned popover's last tabbable control and Tab
  is pressed
- **THEN** the popover closes and focus lands on the first tabbable
  control after the trigger, not at the end of the document; when the
  trigger is the last tabbable control of its layer, focus returns to
  the trigger

#### Scenario: Shift+Tab out of the panel returns to the trigger

- **WHEN** focus is on a pinned popover's first tabbable control, or on
  a panel that holds none, and Shift+Tab is pressed
- **THEN** the popover closes and its trigger holds focus

#### Scenario: Tab from the trigger enters an open panel

- **WHEN** a popover of kind `dialog` or `menu` is pinned open, its
  trigger holds focus and Tab is pressed
- **THEN** focus moves to the panel's first tabbable control (the panel
  when it holds none); Shift+Tab from the trigger is not intercepted

#### Scenario: A listbox keeps its trigger's Tab

- **WHEN** a `listbox` popover is open, its trigger holds focus and Tab
  is pressed
- **THEN** the browser's own Tab runs: focus leaves the trigger and the
  listbox closes

#### Scenario: Focus leaving closes, a child keeps it, nothing keeps it

- **WHEN** focus moves from a pinned popover's panel to a control
  outside it that is not its trigger
- **THEN** the popover closes and focus stays on that control; a focus
  move into a nested popover's panel keeps both open; focus falling to
  nothing (a removed control, the window losing focus) closes nothing

#### Scenario: aria-modal belongs to the modal engines only

- **WHEN** the popover panel, TorDialog, TorFullscreen and TorSheet
  render
- **THEN** no popover panel carries `aria-modal`, and the three modal
  engines' dialog elements each carry `aria-modal="true"`

#### Scenario: A host's own keydown listener composes

- **WHEN** a host trigger binds its own `@keydown` beside the slot
  props (the Milestones row menu's ArrowUp and ArrowDown)
- **THEN** the contract holds for that popover and the development
  build's merged-listener warning stays silent

#### Scenario: A panel that holds more than its options mounts dialog

- **WHEN** a host's popover panel holds anything but a listbox's options
  (a search or filter field, notes, alerts, a list of its own, a confirm
  strip) and its panel and trigger are read after open, with axe scanning
  the panel at every impact level

- **THEN** the panel's role is `dialog` under its `label`, the trigger's
  `aria-haspopup` reads `dialog`, the panel holds at most one `listbox`
  and, when its options are shown, that listbox carries its own name and
  owns every option with no element between them but presentational
  wrappers (a list item takes no role of its own), and
  `aria-required-children`, `aria-required-parent` and
  `aria-allowed-role` read zero; with the `listbox` kind mounted on that
  panel the role and the attribute read `listbox` and the scan reads
  `aria-required-children` critical on the panel

## ADDED Requirements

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
