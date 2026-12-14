## MODIFIED Requirements

### Requirement: A filled primary button never wears the inset ring

A filled `tor-btn primary` SHALL NOT also carry `tor-ring-inset`: the
inset ring paints `--color-focus-ring` inside the border box, the
primary fill is that same token, and the focused verb shows nothing at
all. The global halo SHALL be a filled primary verb's focus indicator.

Law L37 (`web/tests/designSystemLaw.spec.ts`) SHALL flag the pairing:
a static `class` or `v-bind:class` attribute whose tokens hold
`tor-btn`, `primary` and `tor-ring-inset`, any order, a multi-line
attribute included, in any `.vue` or `.ts` file under `web/src`. A
`ghost` or `danger` verb SHALL keep its inset ring and pass the law.
L37 SHALL sit in the ratchet loop (`LAW_IDS`: L1 to L25 and every law
numbered after the anatomy's, L37 and L38 today) with EMPTY known lists
on every slice and no waiver: the ratchet lists stay empty (a law, not
an entry).

The eight verbs SHALL drop the class and render the halo when focused:
`DetectorsSection.vue` (New detector), `DetectorActivateDialog.vue`
(Activate detector), `DetectorEditor.vue` (Save),
`DetectionPolicyChain.vue` (Add plugin), `DetectionPolicyForm.vue`
(Rewrite, Stop overriding, the rewrite confirm) and
`DetectionPolicyActiveTypes.vue` (Add plugin).

#### Scenario: A new pairing is caught

- **WHEN** a component ships `class="tor-btn primary tor-ring-inset"`
- **THEN** the law gate fails naming the file and the attribute, and
  no known list may take it

#### Scenario: A ghost verb keeps its inset ring

- **WHEN** a row's verb is `class="tor-btn ghost small tor-ring-inset"`
- **THEN** L37 passes it

#### Scenario: The eight verbs show their ring

- **WHEN** each of the eight verbs is focused by the keyboard at 1440,
  820 and 390 in both themes: the five policy verbs live, and the three
  detector verbs (they need an authorable tier) by their exact class
  lists on the app's own CSS
- **THEN** the 1px halo sits at its 2px offset outside the fill after
  this change, and no ring shows before it

#### Scenario: The registry

- **THEN** `LAW_IDS` is L1 to L25, L37 and L38 (each later law's own
  requirement adds its number), L37 reads the corpus with no violation,
  and its known lists and waivers are empty

## ADDED Requirements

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

### Requirement: The coarse-pointer floor reaches the named sites

Under `@media (pointer: coarse)` each control in this table SHALL have
a hit area of at least 44 px tall, measured as its box together with
its `::before` inset at a 390 viewport with touch on:

| Surface | Controls |
|---|---|
| Milestones (`MilestonesView.vue`) | Re-derive, Show archived, New milestone |
| Report head (`TestRunReportView.vue`) | Zen, Report menu, the milestone control |
| Run switcher (`RunSwitcher.vue`) | its trigger |
| Report and Cases status chips (`.rp-sbtn`) | every count chip |
| Report tree (`TreeNodeRow.vue`) | every row (the row's own box) |
| Board (`components/dashboards/**`) | More and Filter |
| Shell crumb (`App.vue`) | the root link at the compact tier |
| Traceback viewer (`TracebackView.vue`; the block's copy, download and fullscreen sit on the error-block title, `ResultErrorBlock.vue`) | copy, download, fullscreen, syntax, Wrap |

An icon-only trigger among them (no visible text) SHALL also stand
44 px wide; a text control SHALL keep its own width. The traceback
viewer's vendored buttons SHALL draw their own extension (the parity
components' button element, never a pseudo-element on the island's
wrapper). On fine pointers no visual geometry SHALL change: the desktop
baselines of these surfaces SHALL stay byte-identical, except each
Defects baseline that shows the badge chip on the active band (light
and dark), re-taken once with the chip's ground as its only difference.

#### Scenario: The floor holds at 390 with touch

- **WHEN** each surface of the table renders at 390 with touch on
- **THEN** every listed control measures a hit area of at least 44 px
  tall (44 px wide where it is icon-only), and a tap on one control's
  extended area per surface activates it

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
