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


A SCROLLER THE PLATFORM FOCUSES IS A STEP. The HTML Standard counts the
scrollable regions of rendered, non-inert elements among its focusable
areas and leaves it to the user agent whether one is in the Tab order;
Chromium (since 132) puts a scroll container there when it carries no
`tabindex` and holds no keyboard-focusable descendant, Firefox has
made scroll containers focusable since version 4 and Safari makes none. The engine's control selector cannot
see such a stop. Read as an ordinary child that is no tabbable control, it closed the panel (measured before this change on the run switcher: with its
list overflowing, Tab from the quick filter rested on the list, the
next Tab closed the panel past the scope toggle and Load more, and
Shift+Tab from the toggle closed the panel at the list). So while a
popover is pinned: when the target of a Tab or Shift+Tab keydown inside
the panel is a child that carries no `tabindex`, is a scroll container
with scrollable overflow, and is not one of the panel's tabbable
controls, that child SHALL be a STEP of the panel's Tab order, and the
key SHALL NOT be intercepted while a tabbable control of the panel
follows it (Tab) or precedes it (Shift+Tab) in document order; where no
control lies on that side, the two edge clauses above SHALL apply as
from the panel's last or first tabbable control. The step SHALL wear the
house focus ring (the global `:focus-visible` rule) and nothing of its
own. An explicit `tabindex` SHALL keep the author's word: `-1` is never
a step, `0` makes the element a tabbable control. Any other child that
is no tabbable control (a roving menu's item) SHALL keep the ARIA menu
pattern: Tab and Shift+Tab leave. This clause SHALL speak only while a
scroller holds focus: the two edges, the entry (Tab from the trigger)
and the landing after the trigger SHALL be read among the panel's
tabbable controls and the tabbable controls after the trigger, as
before, so a scroller that trails the last control or leads the first
is reached only as the platform's own walk reaches it.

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

#### Scenario: Tab from an overflowing list reaches the controls after it

- **WHEN** the run switcher's list overflows (its scroll height exceeds
  its client height, read before the walk), at 1440, and at 390 with
  touch where it overflows too, and the reader Tabs from the quick
  filter onto the list
- **THEN** the popover stays open at the list, the next Tab rests on
  the scope toggle, the next on Load more where the list has a next
  page, and the next closes the popover on the first tabbable control
  after the trigger (the step rule dropped: the popover closes at the
  list and the toggle is never reached: the measure before this change)

#### Scenario: Shift+Tab from a control after the list walks back over it

- **WHEN** the list overflows, focus is on the scope toggle and the
  reader presses Shift+Tab
- **THEN** focus rests on the list, the popover stays open, the next
  Shift+Tab rests on the quick filter and the next closes the popover
  on the trigger (the step rule dropped: the first Shift+Tab rests on
  the list and the second closes the popover: the measure before this
  change)

#### Scenario: The step is read from the keydown's target, on the platform's terms

- **WHEN** a pinned `dialog` holds an input, a scroll container with
  scrollable overflow and no `tabindex`, and two buttons after it, and
  a Tab keydown is dispatched on the scroll container
- **THEN** the key is not intercepted and the popover stays open, a
  Shift+Tab on it is not intercepted either, Tab from the first button
  is not intercepted, and Tab from the second closes the popover; with
  no control after the container Tab on it closes the popover on the
  control after the trigger, with no control before it Shift+Tab on it
  closes the popover on the trigger (the step rule dropped: Tab on the
  container closes the popover with both buttons unreached)

#### Scenario: The author's tabindex, a fitting scroller and a menu's item

- **WHEN** the scroll container carries `tabindex="-1"`, or overflows
  not (its scroll height equals its client height), or the child that
  holds focus is a roving menu's item
- **THEN** Tab on it closes the popover as from a child that is no
  tabbable control; with `tabindex="0"` the container is a tabbable
  control and Tab on it is not intercepted (the `tabindex` or the
  overflow clause dropped from the step rule: the first two red)

#### Scenario: The entry and the landing count controls alone

- **WHEN** a scroll container with scrollable overflow precedes the
  panel's first tabbable control, Tab is pressed on the open popover's
  trigger, and the last tabbable control is Tabbed off
- **THEN** focus enters at the first tabbable control, not at the
  container, and the landing after the trigger is the first tabbable
  control in document order, a scroll container outside the panel
  skipped (the step rule applied to the entry or the landing: red)

