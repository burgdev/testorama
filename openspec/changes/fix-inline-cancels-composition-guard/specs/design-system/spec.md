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
- LAYER CLOSES vs INLINE CANCELS (openspec
  `fix-inline-cancels-composition-guard`, carrying forward
  `fix-house-picker-models-2`): the contract's "never a local Escape
  handler" rule binds every layer close (any field or control inside a
  `TorPopover`, `TorDialog`, `TorFullscreen` or `TorSheet` whose Escape
  closes that layer; `ResultsTreeSidebar`'s custom-label input inside
  its group-by `TorPopover` joins the eleven picker-batch sites struck
  under this rule). An inline cancel (an in-flow text field or inline
  editor with no layer of its own for the stack, where a real Escape is
  its only cancel, clear or blur road) SHALL keep its local Escape
  handler behind the stack's two guards: `e.isComposing` (an input
  method's Escape belongs to the input method and SHALL NOT cancel,
  clear or blur the control) and `e.defaultPrevented` (a key already
  consumed by the layer stack or an earlier consumer SHALL NOT
  double-act). Its Vue binding SHALL NOT wear `.prevent` (the modifier
  marks `defaultPrevented` before the handler reads it);
  `e.preventDefault()` SHALL run inside the handler once both guards
  pass and the handler acts, so the key does not leak to bubbling
  keymap bindings (a text-mode filter with an empty value returns
  without preventing default, preserving the filter law). The handler
  SHALL bind on `keydown`, never `keyup` (where `compositionend` can
  clear `isComposing` before `keyup` runs). The house's inline cancels
  governed by this law are: `TorFilter` (chip value-edit cancel, bar
  input blur and non-empty text-mode clear) and `TorFilterLane` (RSQL
  lane value-edit cancel), `MilestonesTable` (wide table and narrow
  card inline rename), `DefectHeader` (inline defect title rename),
  `ConsequenceStrip` (in-flow confirm strips hosting text fields such
  as `DismissSuggestionAsk` and `MuteDefectCases`),
  `CustomPatternEditor` (in-flow plugin-proposal accept editor cancel),
  `FilterGroupsEditor` (inline group rename), `LabelKindRegistry`
  (inline display-name rename) and `SpacesSection` (inline space
  rename). The key registry (`ui/keys.ts`, bubble phase on `window`
  after `ui/layers.ts`'s capture-phase `onEsc`) SHALL likewise return
  early while `ev.isComposing` is true across all its bindings
  (including `mod: true` bindings and empty-field Escape) so an
  unprevented input method's Escape from an empty inline field (which
  `escHeldByTextValue` does not hold) never bubbles into a surface or
  global binding, without blinding `ui/layers.ts`'s capture-phase layer
  close on a real Escape. Non-editable controls where no composition
  can start (`TorFilter`'s drag-grip button, `DashboardBoardView`'s
  button-only unsaved-changes leave bar, `TestRunReportView`'s
  non-field Defects-tab pane close ladder) owe no composition guard;
  `DashboardBoardView`'s leave bar sits under its own dirty
  `board-draft` layer whose capture-phase `onEsc` already marks
  `defaultPrevented`, so a `defaultPrevented` guard there is forbidden.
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

#### Scenario: A popover's inner input carries no local Escape handler

- **WHEN** `ResultsTreeSidebar`'s group-by `TorPopover` opens, "Custom
  label..." focuses `tree-custom-label`, and an input-method Escape
  (`Input.imeSetComposition` then Escape, `isComposing` true) is
  pressed; then a real Escape is pressed
- **THEN** the input-method Escape leaves the popover open with
  `tree-custom-label` mounted and its text intact (before this change
  the local `@keydown.esc.prevent` handler closed the popover), and the
  real Escape closes the popover through the layer stack's
  capture-phase listener and returns focus to `tree-group-by` even past
  `.tree-menu-label-editor`'s `@keydown.stop`; restoring any local
  Escape handler on `tree-custom-label` reds both the input-method cell
  and the source-law pin

#### Scenario: Inline cancels stand down for input-method and consumed Escape

- **WHEN** an input-method Escape (`isComposing` true) or an already
  consumed Escape (`defaultPrevented` true) fires on any of the house's
  inline cancels (`TorFilter` bar input blur, chip value-edit cancel
  and text-mode clear, `TorFilterLane` value-edit cancel,
  `MilestonesTable` wide table and narrow card rename inputs,
  `DefectHeader` rename input, `ConsequenceStrip` in
  `DismissSuggestionAsk` Note and `MuteDefectCases` Reason inputs,
  `CustomPatternEditor` accept editor fields, `FilterGroupsEditor`
  group rename input, `LabelKindRegistry` display-name rename input,
  `SpacesSection` space rename input), including when an empty inline
  field bubbles an unprevented `isComposing` Escape to `ui/keys.ts` or
  a `mod: true` key fires under `isComposing` or a layer is open on
  `ui/layers.ts`; and when a real unconsumed Escape is pressed instead
- **THEN** the input-method Escape and the consumed Escape leave every
  inline edit, filter, strip, accept editor, open layer, defect detail,
  focused widget and zen state untouched with typed text intact (before
  this change each inline cancel closed or unmounted under an
  input-method Escape, `TorFilter.onTextKeydown` cleared under a
  consumed Escape and omitted `preventDefault`, `TorFilter.onInputKeydown`
  blurred without `preventDefault`, `SpacesSection` fired on
  `keyup.esc`, and `ui/keys.ts` closed the defect detail or exited
  widget focus on an empty input's `isComposing` Escape), while a real
  unconsumed Escape closes an open layer via `layers.ts` without firing
  `ui/keys.ts` or cancels, clears or blurs the inline control and marks
  `defaultPrevented` (except an empty `TorFilter` text-mode input,
  which passes Escape unprevented per the filter law); dropping
  `e.isComposing`, dropping `e.defaultPrevented`, dropping
  `e.preventDefault()`, restoring Vue's `.prevent` modifier on the
  binding, keeping `@keyup.esc` on `SpacesSection` or dropping
  `ev.isComposing` from `ui/keys.ts` reds its pin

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
