## MODIFIED Requirements

### Requirement: Law L32, section headings are TorSection

Section headings in a migrated detail body SHALL be `TorSection`. No
`text-transform: uppercase` SHALL be declared outside
`web/src/components/ui/` in the reach, except on the licensed set the
fixture pins, by form or by file. By form: a `.tor-eyebrow` selector
(the one licensed uppercase style in `base.css`, not a section
heading), a `th` or `[role=columnheader]` selector (the tables' column
heads), the strip's More menu's group headings (`DashboardTabs.vue`),
and a label at `--tor-text-2xs` or `--tor-text-xs` with
`--tor-tracking-caps` (the `settings/GlobalSettingsSection.vue` form;
the fixture SHALL key the form on size and tracking, never on the text
colour: a secondary label and a rule declaring no colour both pass).
By file: the four compare label files (`report/compare/AttachmentPairView.vue`,
`AttachmentsSection.vue`, `ChangeList.vue`, `TextCompare.vue`: five
uppercase rules at `--tor-text-min`, the pair anatomy's own), the two
`.origin-chip` files (`analytics/MilestoneSourcesCard.vue` and
`settings/RequirementsSourcesSection.vue`: an origin badge, not a
section heading, 2xs and uppercase with no caps tracking, so the form
does not pass it) and the report's view file (`views/TestRunReportView.vue`:
its own two rules at `--tor-text-min`, `.rp-rtests-h` and the
element-less `.rp-defect-state`, the report's internals, which lane E's
four swaps leave alone). The four hand copies of the muted form pass
the scan by their form; their move onto `.tor-eyebrow` SHALL be their
lanes' task for the four the re-reviews named: `cases/CaseMembersPanel.vue` (A2),
`analytics/LastRunsStrip.vue` (C), `CompareModeView.vue` (D) and
`PreferencesView.vue`'s rail (F). The form's other copies (chips,
control and column labels) SHALL pass the scan by their form and stay; the licensed style is not
made the form's one source in this change.

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated detail view declares
  `text-transform: uppercase` on a section title class
- **THEN** the gate fails under L32 naming the selector

#### Scenario: The licensed set passes

- **WHEN** a migrated List table uppercases its `th` labels and its
  sub-nav renders its group labels through `.tor-eyebrow`
- **THEN** L32 passes

#### Scenario: The origin badges pass

- **WHEN** `MilestoneSourcesCard.vue` or `RequirementsSourcesSection.vue`
  keeps its `.origin-chip` uppercase without caps tracking
- **THEN** L32 passes for those files by name, and fails for the same
  rule in any other file of the zone until its lane moves it

#### Scenario: The hand copies pass by their form

- **WHEN** `CaseMembersPanel.vue` keeps its `.owner-label` at
  `--tor-text-xs` with `--tor-tracking-caps`
- **THEN** L32 passes it by its form (the move onto `.tor-eyebrow` is
  lane A2's task, not the law's finding)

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
- DIRTY-ONLY ESCAPE LAYERS AND CONSUMED ESCAPE ON NON-EDITABLE WIDGETS
  (openspec `fix-product-follow-ups-batch-3`, item 2): `ui/layers.ts`
  `LayerOptions` SHALL support an optional `escOnlyWhenDirty?: boolean`
  flag (default `false`). When the top layer on the stack sets
  `escOnlyWhenDirty: true` and its `dirty?.()` predicate is false,
  `onEsc` SHALL return early without calling `event.preventDefault()` or
  `top.close()`, leaving Escape unconsumed for page-level controls and
  inline cancels; when `top.dirty?.()` is true, `onEsc` SHALL consume
  Escape (`event.preventDefault()`) and invoke `onDirtyAsk` as usual.
  Every non-opt-in layer (`TorDialog`, `TorSheet`, `TorFullscreen`,
  `TorPopover`) SHALL keep its unchanged unconditional Escape close and
  dirty-ask behaviour, and any layer stacked above an `escOnlyWhenDirty`
  layer (`DashboardBoardView`'s `board-draft`) SHALL continue to consume
  Escape as the top layer. A non-editable widget handler that acts on
  Escape (`DashboardGridEditor` `onKeydown`) SHALL return early when
  `e.defaultPrevented` is true so a layer-consumed Escape never
  double-acts underneath, and SHALL mark `e.preventDefault()` when it
  deselects a selected widget.
- NO `type="search"` INPUTS UNDER IME (openspec
  `fix-product-follow-ups-batch-3`, item 3, carrying forward
  `fix-house-picker-models-2` UI-F2): browser-native `<input
  type="search">` fires a native Escape-clear even during an active IME
  composition (`isComposing: true`), wiping typed text. No Vue template
  under `web/src/` SHALL render `<input type="search">`; search fields
  (`DashboardTabs` wide More popover and 390 sheet `more-search`,
  `DefectCasesSection` `link-case-search`) SHALL render `type="text"`
  with an explicit clear verb following `RunSwitcher`'s pattern (`v-if`
  only when non-empty, `type="button"`, accessible `aria-label`,
  focus returned to the input on click, `.tor-hit` + 44px coarse floor,
  hover paint gated behind `@media (hover: hover)`).
- INLINE ENTER COMPOSITION GUARD (openspec
  `fix-product-follow-ups-batch-3`, item 4): an input method's Enter
  confirms the active composition and belongs to the input method, never
  to the host's commit handler. Both browser roads SHALL be guarded on
  Enter: `e.isComposing` (W3C UI Events / Chromium / Firefox while
  composition is active) AND `e.keyCode === 229` (Safari/WebKit and
  legacy CJK IMEs where `compositionend` fires before the confirming
  Enter `keydown`, leaving `e.isComposing` false while Vue 3's
  `withKeys` still matches `e.key === 'Enter'`). Every text-input Enter
  commit handler outside the excluded picker zone (`MilestonesTable`
  wide and narrow rename, `DefectHeader` rename, `FilterGroupsEditor`
  rename and create, `LabelKindRegistry` display-name rename,
  `SpacesSection` space rename, `GlobalSettingsSection` name and value
  upsert, `TemplateVarsEditor` name, value and note add,
  `ResultsTreeSidebar` `tree-custom-label`, `LoginView` login, password
  and device-label submit, `TorFilter` raw input commit, chip
  value-edit, save-filter name and named-filter rename, and
  `TorFilterLane` chip value-edit) SHALL bind on `keydown` (never
  `keyup`, moving `SpacesSection` off `@keyup.enter`), SHALL NOT wear
  Vue's `.prevent` modifier on the Enter binding (`.prevent` blocks IME
  confirmation before the handler runs), SHALL return early when
  `e.isComposing || e.keyCode === 229 || e.defaultPrevented`, and SHALL
  call `e.preventDefault()` inside once the guard passes and the handler
  commits. Where a guarded input sits inside a `<form>` (`LoginView`),
  because Chromium still fires the native `<form>` `submit` event after
  microtasks on an unprevented composing Enter, standing down in
  `onInputEnter` SHALL arm a macrotask-scoped `imeSubmitGuard` cleared
  in `setTimeout(..., 0)` (never `queueMicrotask`, cleaned up on
  unmount) that `<form @submit.prevent="onFormSubmit">` honours so the
  native submit is dropped while `keydown` stays unprevented for the OS
  IME, real Enter submits once, and the submit button submits once.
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

- **WHEN** a document that can scroll (Settings, Labels and
  properties: 2,562px of range at 390) is open at 390 with touch, at 820 and at 1024,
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

#### Scenario: A dirty-only Escape layer stands down while clean and consumes when dirty

- **WHEN** a layer pushed with `escOnlyWhenDirty: true` (such as
  `DashboardBoardView`'s `board-draft`) is the top layer on
  `ui/layers.ts` and receives a cancelable Escape while clean, while
  dirty, and while a standard popover or dialog is stacked above it
- **THEN** while clean, `onEsc` leaves `event.defaultPrevented` false
  and calls neither `close` nor `onDirtyAsk` (allowing page controls
  such as `DashboardGridEditor` to handle Escape); while dirty, `onEsc`
  marks `event.defaultPrevented` true and calls `onDirtyAsk`; while a
  standard layer (`TorPopover`, `TorDialog`, `TorFullscreen`,
  `TorSheet`) sits above it, that top layer consumes Escape and closes
  unchanged; dropping the `escOnlyWhenDirty` check in `onEsc` consumes
  clean Escape and reds `web/tests/ui/layers.spec.ts`

#### Scenario: Search inputs preserve text under IME Escape and clear through an explicit verb

- **WHEN** a user types into `DashboardTabs` `more-search` (wide More
  popover or 390 sheet) or `DefectCasesSection` `link-case-search`,
  starts an IME composition (`Input.imeSetComposition`), and presses
  Escape; and when the user clicks the explicit clear verb while
  non-empty
- **THEN** no `<input type="search">` exists in `web/src/**/*.vue`, the
  IME Escape leaves the typed text intact (before this change Chromium's
  native `type="search"` cleared `"Extraka"` and `"loginka"` to `""`),
  and clicking the clear verb empties the query and returns focus to the
  input (absent at rest when empty, wearing `.tor-hit`, `@media (pointer:
  coarse)` 44px width, and `@media (hover: hover)` hover paint);
  restoring `type="search"` on any of the three inputs or dropping a
  clear verb's coarse-floor or hover-media rule reds the unit and CDP
  journey pins

#### Scenario: Inline Enter commits stand down during IME composition

- **WHEN** an active composition (`Input.imeSetComposition` with
  `isComposing: true`), a Safari/WebKit confirming-Enter `keyCode ===
  229` keydown, or a `defaultPrevented` Enter fires on any governed
  house text-input Enter handler (`MilestonesTable` wide and narrow,
  `DefectHeader`, `FilterGroupsEditor` rename and create,
  `LabelKindRegistry`, `SpacesSection`, `GlobalSettingsSection`,
  `TemplateVarsEditor`, `ResultsTreeSidebar` `tree-custom-label`,
  `LoginView` including its `<form>` native submit after microtasks,
  `TorFilter` four inputs, `TorFilterLane` value-edit); and when a real
  uncomposed Enter (or `LoginView`'s submit button) fires instead
- **THEN** the composing, `keyCode === 229`, and consumed Enter events
  leave every input mounted with its draft intact, emit zero network
  writes or navigations (on `LoginView`, `imeSubmitGuard` drops the
  trailing native `<form>` submit while keeping `keydown` unprevented),
  and leave `defaultPrevented` false (and `SpacesSection` ignores
  `keyup` Enter), while a real uncomposed Enter commits once and marks
  `defaultPrevented`; dropping `e.isComposing`, dropping `e.keyCode ===
  229`, dropping `e.defaultPrevented`, dropping `e.preventDefault()`,
  dropping `imeSubmitGuard` or narrowing it to `queueMicrotask`,
  restoring `.prevent` on the Vue binding, or restoring `@keyup.enter`
  on `SpacesSection` reds its pin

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
