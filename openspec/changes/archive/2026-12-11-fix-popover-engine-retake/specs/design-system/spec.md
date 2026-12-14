# design-system Specification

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
- The engine's own focus on its panel SHALL never scroll the document:
  it SHALL carry `preventScroll`, at the open, at a pin and at a retake
  alike (the follower places the panel one task after it mounts, and a
  plain focus on the unplaced panel scrolls a document that can scroll
  to the end of the body: measured before this change on the Settings
  General section, 467px at 390 with the panel off-screen above, at
  every width up to 1024). Tab from the trigger into a placed panel
  keeps the browser's own focus.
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

#### Scenario: An open never scrolls the document

- **WHEN** a document that can scroll (the Settings General section:
  644px of range at 390) is open at 390 with touch, at 820 and at 1024,
  in either theme, and a popover on it is opened by a pointer press and
  by the keyboard
- **THEN** the document's scroll is the same before and after the open,
  the panel lies inside the viewport with focus on it, and Escape
  returns focus to the trigger with the scroll unmoved (a plain focus on
  the unplaced panel: measured before this change, the document
  scrolled 467, 296 and 322px and the panel sat off-screen above)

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

### Requirement: Law L38, one popover engine

Law L38 (`web/tests/designSystemLaw.spec.ts`) SHALL flag every
`<NPopover` or `<n-popover` tag in a `.vue` file under `web/src`
outside `web/src/components/ui/`: one violation per tag, named by file
and line. L38 SHALL sit in the ratchet loop (`LAW_IDS`: L1 to L25, L37,
L38) with EMPTY known lists on every slice and no waiver. The six raw
sites in `components/dashboards/**` (the board's More, a variable's
values, the ad hoc filter, the time range, the widget palette, New
dashboard) SHALL render through `TorPopover`. `NDropdown` SHALL stay
outside L38.

THE ENGINE OWNS ITS ROOM. A popover's panel SHALL render inside the
positioning wrapper its follower places (the `.v-binder-follower-content`
element, placed by vueuc through its own `transform` at every placement),
and the WRAPPER's box, not the panel's paint alone, SHALL stay inside the
viewport: the document's width follows the wrapper's box, so a wrapper left
at its trigger's edge while its panel shifts away overhangs the page (a
390px viewport reading 470 wide, the bottom tab bar lifted off the bottom).
Where a panel carries `shiftIntoView`, the shift `measureShift` reads SHALL
land on THE WRAPPER, as the individual `translate` property (never
`transform`, which the follower rewrites at every placement), in the frame
the first placed box is read, and the panel SHALL carry no translate of its
own; the wrapper outlives the panel (the follower keeps it mounted once
shown), so the shift SHALL be cleared from the wrapper when the panel
unmounts and only then (`A shifted card paints in place` times it and
keeps it through the exit fade). THE READ IS NEVER SINGLE: while the
panel is open the shift SHALL be read again whenever the card's box
changes (the card's own size, or the follower's re-placement of the
wrapper), and the engine's own writes SHALL never re-trigger the read.
With a panel open, the page SHALL NOT
grow wider than its viewport:
`document.documentElement.scrollWidth` SHALL equal the viewport's width on
a page clean at rest, read from the context, never from `window.innerWidth`,
which grows with the page.
THE FLIP IS THE FOLLOWER's; THE ROOM IS THE ENGINE's. The follower's own
`flip` mirrors a placement whose room falls short and leaves the mirrored
panel where it lands (a `bottom-start` trigger right of the viewport's
centre becomes `bottom-end`: the panel's right edge on the trigger's, its
left edge past the viewport), and vueuc's `internalShift`, the one slide
it offers, is wired by no Naive popover: the flip SHALL never be read as
room-keeping. The shift `measureShift` reads SHALL bring BOTH edges to the
gutter, the right first and then the left, whichever the follower left
outside; the prop is the host's to pass (`web/styleguide/TorPopover.md`'s
`shiftIntoView` row), and the scenario below reads every host that passes
it.

THE ENGINE TELLS ITS HOST EVERY STATE IT REACHES. A popover's open
state SHALL be the engine's while its layer exists and the host SHALL
be told each change: the open reports `update:open` true when the
layer is pushed and false when the exit fade ends, and a RETAKE (a
trigger click inside the exit fade, which cancels the close) after a
close the HOST began SHALL report `update:open` true once, for the
host's `open` reads false through that fade and an unreported retake
leaves a live layer under a hidden panel whose trigger answers nothing
until an outside press or an Escape (measured before this change: five
of five on the runs list's grouping picker after a pick). A retake
after a close the ENGINE began (Escape, Back, a route change, the
trigger's own second click) SHALL report nothing: the host's `open`
still reads true. The report is read from the host's own `open` at the
retake, whichever way it came to read true: a host that sets it true
itself inside the fade is told nothing.

#### Scenario: A raw popover outside ui/ is caught

- **WHEN** a component outside `components/ui/` ships an `<NPopover`
  or `<n-popover` tag
- **THEN** the law gate fails naming the file and the line, and no
  known list may take it

#### Scenario: The engine itself passes

- **WHEN** the gate runs after this change
- **THEN** `TorPopover.vue` is the only file under `web/src` with an
  `<NPopover` tag, L38 reads the corpus with no violation, its known
  lists and waivers are empty, and `LAW_IDS` is L1 to L25, L37 and L38

#### Scenario: An open panel never widens the page

- **WHEN** a 390px viewport with a coarse pointer opens, from its
  right-hand trigger, each of these panels that carry `shiftIntoView` in
  turn (today `TorGroupByPicker`: a chip's picker on the board's filter bar
  and on the Test runs list, the add-level picker on the Cases list and on
  the Defects registry; and `RunSwitcher`, the report trail's switcher,
  whose flipped placement overhangs the LEFT edge where the others
  overhang the right) and a frame sampler reads the document, the wrapper,
  the panel and `BottomBar` from before each open through the panel's own
  Esc, then alike at 360 on the board's filter bar, the Cases list and the
  report trail

- **THEN** in every frame with a width `document.documentElement.scrollWidth`
  equals the viewport's width, the wrapper's box lies wholly inside the
  viewport at the 8px gutter with the panel's box inside it, the wrapper
  carries the shift and the panel none of its own, every closing frame
  keeps it, and `BottomBar` reads its rest box (its bottom edge at the
  viewport's bottom); a page scroll while the panel is open (the follower
  re-places the wrapper) keeps it inside; where the shift is left on the
  panel alone or written as `transform`, the document reads wider and the
  bar leaves its box

#### Scenario: A retake after a host's own close keeps the panel

- **WHEN** a v-model host closes its popover itself (a pick) and the
  trigger is clicked again inside the exit fade
- **THEN** the popover is open again: its panel shown, one layer in the
  stack, focus inside the panel, the host told `update:open` true once
  more, and the trigger's next click closes it (the report dropped:
  measured before this change, the panel hidden with its layer
  retaken and the trigger dead to its next click); the same click after
  an Escape-begun close reports nothing, the host's `open` never having
  left true, and a host that sets its own `open` true inside the fade is
  told nothing new

#### Scenario: A card that changes after the open is read again

- **WHEN** a content-sized panel that carries `shiftIntoView` (the page
  header's description popover) is open at 1440 and its content grows
  wider after the first placed frame, and alike at 390 with touch where
  the growth runs past the left edge and stays within the room (the card
  no wider than the viewport less both gutters)
- **THEN** within two frames of the change the shift is read again: the
  card lies inside the viewport at the 8px gutter on both sides and
  `document.documentElement.scrollWidth` equals the viewport's width
  (the read left single: measured before this change, the card at
  [824, 1550] with the document 1550 wide at 1440, and at 390 a 14px
  growth leaving the left edge 2.8px past the gutter); the engine's own
  writes never re-trigger the read. A card wider than the room, less both
  gutters, is its host's content to bound: there the shift's last word is
  the left edge
