## MODIFIED Requirements

### Requirement: One filter component, every surface

The web SPA SHALL provide one filter component (TorFilter) used by
every filterable surface, with a context prop selecting which field
groups apply per surface, and SHALL NOT infer context from the route.
The component's field picker (`TorFilterPicker`) SHALL wear the grouping
picker's own laws (openspec fix-group-by-picker-body-inset): on a row's
fill (hovered, the keyboard's active row) its quiet text SHALL read the
secondary text tier, never the muted one (the muted-on-fill law, L21),
at least 4.5:1 in each theme: a field row's registry key prefix, draft
tag and kind, a saved row's filter text, the nav row's count (the
active nav row keeping its active text colour) and the dimmed nav row's
label and count under the pointer; its dimmed nav row's count SHALL NOT
be faded by opacity (L22: it reads the muted tier, as its label does).
Its list, while it holds a row, SHALL be one listbox whose options ARE the row buttons (each
named by its content, NO TAB STOP: `tabindex="-1"`, the arrows and the pointer
the road to every row, the search the panel's first tabbable control and the
nav rows its last but for the syntax help verb in the picker's foot, which
follows them where the foot shows (openspec simplify-filter-field; the walk
itself: openspec fix-house-picker-models-2: measured before it,
11 of the panel's 17 tabbables were option buttons, where the arrows and the
letters were dead), carrying its `aria-selected`, its row
id and the inset ring, and holding no focusable child), its list items and section heads presentational (no role of their own), and Enter on the search with the
keyboard's cursor on a row SHALL open that row's value step. THE LISTBOX SHALL
EXIST WHILE IT OWNS AN OPTION (openspec fix-filter-picker-empty-listbox): the
list SHALL wear `role="listbox"` exactly while it holds a row, and a search
that matches nothing SHALL leave it a plain list holding its "No matching
field." note in a bare list item (never a presentational one: a plain list's
item may take no such role); the search SHALL read `aria-expanded="true"`
exactly while the listbox exists and keep `aria-controls` on the list's id (the
house combobox law, the run switcher's: the reference stays while the list is
not shown); every nav row SHALL carry `aria-controls` naming the listbox
exactly while the listbox exists and none while it does not; and the Saved pane
SHALL own no row of the walk (the search reads collapsed there, and Enter and
the arrows act on nothing). THE SEARCH NAMES ITS CURSOR, THE CURSOR BELONGS
TO A ROW, THE VALUE STEP LANDS FOCUS AND THE PICKER SPEAKS (openspec
fix-pickers-combobox-laws): the search SHALL carry `aria-activedescendant`
naming the keyboard's cursor's row (that option's id) exactly while the cursor
rests on a row and none while it rests nowhere (the Saved pane; a search that
matches nothing: a reference to nothing reds axe's `aria-valid-attr-value`,
critical, measured); the cursor's row SHALL be the listbox's one
`aria-selected` option (the picker adds a condition and keeps no pick of its
own, so its cursor is its only selection; the pointer's hover moves the
cursor, as before); WHENEVER THE LISTED ROWS CHANGE under one group view (a
search typed or cleared, a letter at a time; a scope prefix typed or removed)
the cursor SHALL rest on the row it rested on while that row is still listed,
at its place in the new list, and on the FIRST listed row once its row has
left the list, never on a position number (the run switcher's law, openspec
fix-switcher-cursor-after-filter); a group switch (a nav row, PageDown,
PageUp) SHALL hand the cursor the group's first row, as before; with no
rows the cursor SHALL rest nowhere
and its row be remembered, so the search cleared returns the cursor to it;
THE VALUE STEP SHALL LAND FOCUS on its Back button whenever the picker opens
it (Enter on the search with the cursor on a row; a click on a row), that
button named with its visible text ("Back to the field list: <field key>"),
so that Shift+Tab and Escape from the step close the card and return focus
to the bar's input with the editing overlay open, as from any control of the
card, and Enter on it returns to the field list with the search focused and
the cursor kept; the condition popover's landing (a field chip's value step)
SHALL NOT move; and the picker SHALL speak three states through the polite
`#tor-live`, its node replaced at each word: "No matching field." when a
search matches nothing, "<group label>, <n> fields" when the keyboard
switches group, and "Values for <field name>." when the value step opens.
Under a coarse pointer every row of the picker
SHALL stand at least 44 px tall by its own box: the
options through the role's floor, the nav's and the saved rows through
the picker's own coarse rule (the box floor, never a hit inset between
stacked rows); on a fine pointer they keep the row height law.

THE CARD RIDES THE POPOVER ENGINE. On a page surface (every mount but
the inline variant) the component's four panels (the field picker, the
value step, the save form and the named card) SHALL render through
`ui/TorPopover` (design-system's Law L38 and "The popover keyboard
contract"), in `manual` mode under the component's own open state, each
as the engine's `dialog` kind named by the words it already shows or is
opened by (the picker by the add action's name, the value step by its
token's, the save form by its title, the named card by the filter's
name), anchored `bottom-start` on the filter's root and teleported into
the popover's OWN layer container: the card SHALL NOT be a child of the
surface it sits on, so no scroll container of that surface clips it
(measured before this change on the run view's Tests tab at 1440: the
card's box from 207 to 713 clipped by its tab pane's from 220 to 586,
its left 13 px and right 127 px hidden, and a tap at a row's right end
landing on the page behind). With a panel open, the card's box SHALL lie
wholly inside the viewport at 1440 and at 820 in both themes, every
point 1 px inside its edges SHALL resolve to the card (its hit area
whole), and a real tap 1 px inside a row's right edge SHALL land on that
row; the card keeps its own narrow law (its width capped at the viewport
less the two gutters) and passes no `shiftIntoView`; the cap is the
card's alone, and every panel inside it takes the card's inner width,
never a second width read off the viewport (openspec
simplify-filter-field). THE OPEN, CLOSE AND
FOCUS LAWS under the engine: opening a panel SHALL keep its own focus
landing (the picker's search, the named card, the save form's name
field); THE NAMED CARD SHALL BE WALKABLE BY KEYBOARD: its landing
SHALL be the card's own content wrapper (the element carrying the
`filter-named-card` test id, `tabindex="-1"`, wearing the house focus
ring when keyboard-focused), and a forward Tab pressed on any part of
the card that is no tabbable control of the card (the landing itself;
the expression block where the platform makes that scrolling region
keyboard-focusable) SHALL
be left to the browser's own Tab walk and SHALL NOT close the card:
from the landing that walk SHALL rest on the expression block when the
platform makes it a stop and otherwise on the card's first control, and
every control of the card SHALL then be reached in turn to its last,
whose Tab closes the card as from any panel's end; Shift+Tab from the
landing and from any such part SHALL close the card and return focus to
the bar's input with the editing overlay open, as from the card's first
control; the popover engine's keyboard contract SHALL NOT move for it
(the component keeps the step in its own zone);
a pointerdown outside the card and the bar, Escape, a focus move
to an element outside the card, the bar and every layer (the bar's own
controls are no leave: a focus move from the card into the bar keeps the
card open, and a Tab on a bar control goes to the next bar control,
never into the card, save the last control's, which enters it, as
today), Back and every confirmed route change SHALL close the card
through the engine, and the component SHALL add no outside listener of
its own (design-system's S6b L4 waiver retires with this routing); the
card's exit SHALL be the engine's opacity fade with the panel's content
in place through it, never an emptied box; a panel opened while
another is open, or while the previous one's exit fade
runs, SHALL take its place in the same card (the engine's retake) and
SHALL NOT close when that fade ends, focus holding the new panel's
landing (the picker's search, the save form's name field); a close that
leaves focus nowhere SHALL return it
to the bar's input with the editing overlay open, as before; the
keyboard contract's clauses SHALL land as the engine states them, with
focus returning to the bar's input wherever the contract names the
trigger (the root is a container, no control); the bar's expand
shortcut SHALL work from inside the card, as before; and the inline
variant (the bar nested in the expand dialog) SHALL keep its panels in
flow under the dialog's body, each with its surface (the save form and
the named card join the picker's in-flow law), riding the dialog's own
layer, the engine unmounted (the save form and the named card, absolute over the dialog's body before this change, now in flow).

#### Scenario: Inside a testrun

- **WHEN** the filter renders in a single-testrun results context
- **THEN** only the context-appropriate groups (result fields, text,
  labels) are offered; constant-per-run groups (properties, run
  fields, status) are hidden

#### Scenario: Settings-defined fields only

- **WHEN** the field picker lists env, label, build, or executor keys
- **THEN** only keys registered in project settings (property_keys,
  label_kinds) are offered; unregistered keys typed raw render with a
  warning glyph and are never offered

#### Scenario: A filled row's quiet text reads the secondary tier

- **WHEN** the filter picker is open on Test runs in the dark theme
  with the keyboard's cursor on a registry row (its mono key, dotted
  prefix and draft tag printed: `label.platform`), with a search that
  dims nav rows and the pointer on a dimmed one, and with the Saved
  pane showing and the pointer on a saved row (a saved filter made for
  the cell); alike in the light theme at rest

- **THEN** every quiet text on the filled row (the prefix, the draft
  tag, the kind, the saved row's filter text, the nav count, the dimmed
  nav row's label and count) reads the secondary text tier on that
  fill, the active nav row's count its active text colour, and the
  dimmed count's opacity reads 1; axe's `color-contrast` over the
  picker's panel reads zero violations at every impact level (the dark
  active fill measured 3.68:1 under the muted tier and 4.57:1 under the
  secondary one; the faded count, by the formula, about 3.3:1 at rest
  in dark and 2.5:1 in light); where the fill rules stay away, the dark
  cells red, and where the opacity returns, the dimmed-row cells red
  in each theme

#### Scenario: The listbox's options are the row buttons

- **WHEN** the filter picker is open and axe scans its panel at every
  impact level (serious to minor): at rest, with a search that matches
  nothing ("No matching field."), and with a section head in the list;
  its DOM read by testid and role; and Enter pressed on the search with
  the keyboard's cursor on a row

- **THEN** `aria-allowed-role`, `nested-interactive` and
  `aria-required-children` read zero: each option is its row's own
  button (no tab stop, `tabindex="-1"`, named by its content, `aria-selected`
  on it, its row id serving the keyboard walk's scroll and its inset ring), the
  list items and section heads carry no role of their own (presentational), the
  "No matching field." note reads as no option, and the value step opens for
  the cursor's row; where an option wraps a button again or a list item takes
  `group`, the scan reds

#### Scenario: An empty search is no listbox

- **WHEN** the filter picker is open on Test runs and a search matches
  nothing ("No matching field."), at 1440 with a fine pointer and at 390
  with touch, in the light and in the dark theme; axe scans the panel at
  every impact level (serious to minor) and its incomplete channel is
  read; the DOM is read by testid and role; and Enter, ArrowDown and
  ArrowUp are pressed on the search

- **THEN** `#tfp-list` is a plain list (no `role` attribute) still named
  "Fields", its note inside a bare list item, nothing under the picker carries
  `option`, `aria-selected` or a `tfp-row-N` id, the search reads
  `aria-expanded="false"` with its `aria-controls` resolving to that list, and
  no nav row carries `aria-controls`; `aria-required-children`,
  `aria-valid-attr-value` and `list` read zero violations and zero incomplete
  nodes (an `aria-hidden` note or a childless listbox lands on the engine's
  needs-review channel: measured both); the card stays open, the search stays
  mounted and holds focus, and no value step opens; the note reads
  `--color-text-muted` at 13 px (`--tor-text-xs`, at or above the 12 px floor),
  inset 8 px (`--tor-space-2`), one line whole at both widths, with no fill and
  no glyph, at least 4.5:1 on the card's overlay fill in each theme (measured
  6.35:1 dark and 6.04:1 light); where the role stays `listbox` with no option
  the scan reds `aria-required-children`, where the note's item is
  presentational it reds `list`, and where the search stays expanded or a nav
  row keeps its reference the read reds

#### Scenario: The Saved pane owns no rows and claims no list

- **WHEN** the filter picker opens with a saved filter (the Saved pane
  showing) on Test runs and on the run view's results filter, in each
  theme; axe scans the panel at every impact level (serious to minor);
  the DOM is read by testid and role; Enter, ArrowDown and ArrowUp are
  pressed on the search, then PageDown; and a group's field list is
  showing

- **THEN** in the Saved pane `#tfp-list` is absent, the search reads
  `aria-expanded="false"` and keeps `aria-controls="tfp-list"` (the
  combobox's required attribute: the engine passes a closed combobox's
  reference), no nav row carries `aria-controls`, `aria-valid-attr-value`
  reads zero (measured on the tip: critical, the search and every nav
  row: 7 nodes on Test runs, 5 on the run view), and Enter and the
  arrows open no value step, the search keeping focus (on the tip Enter
  opened an invisible row's value step and dropped focus to the body);
  PageDown shows a group's list with the search `aria-expanded="true"`
  and exactly one `aria-selected="true"`, the cursor on the first row;
  with a group's list showing every nav row's `aria-controls` resolves
  to the listbox and the scan reads zero; where the Saved pane answers
  the walk's rows again, where `aria-expanded` stays true with no
  listbox, or where a nav row keeps its reference, the read or the scan
  reds

#### Scenario: Every row of the picker is its own target at touch

- **WHEN** the filter picker is open at 390 with touch, the Saved pane
  showing, and a measure reads every option row, nav row and saved
  row's painted box, sweeps the hit over each and taps 1 px inside the
  bottom edge of a nav row; the boxes read at 1440

- **THEN** each option paints at least 44 px tall through the role's
  floor and each nav row and saved row through the picker's own coarse
  rule, every swept point lands on THAT row, the tap on the nav row's
  bottom edge selects that group, and at 1440 the rows paint 32 px;
  where the role leaves a button or the coarse rule is dropped, the row
  it names reads 32 at touch

#### Scenario: The card lies whole on the run view's Tests tab

- **WHEN** the filter picker is open on the run view's Tests tab at
  1440 by 900 with a fine pointer and at 820 by 1100 with touch, in the
  light and in the dark theme, with the field list holding at least one
  option (its count read: a stable fact); a measure reads the card's box
  (the engine's panel, found from the picker), the viewport, the tab
  pane, and the hit at each point 1 px inside the card's four corners
  and the midpoints of its four edges; and a real tap lands 1 px inside
  the right edge of the field list's first option row

- **THEN** the card's box lies inside the viewport on every side, the
  card is no descendant of the tab pane and sits inside a layer
  container (a child of the body), every swept point resolves inside the
  card, the tap opens that row's value step in the card, and the tab
  pane's scroll position is unmoved; on the tip the 1440 cells red (the
  card from 207 to 713 under the pane, the points right of 586 on the page
  behind, the tap off the row), and with the routing dropped they red
  alike (the wrapper in flow under the pane, the tap off the row); at 820
  the routing alone reds, the geometry green (the pane spans the viewport)

#### Scenario: The unit tier reads the card in its layer

- **WHEN** the component mounts in the bar layout on a page surface and
  opens each panel in turn (the add action, a field token, the save
  action, a named token), and presses the bar's expand shortcut with
  focus in the card, where nothing lays out

- **THEN** each panel is the engine's `role="dialog"` with its own name,
  sits inside a `[data-tor-layer]` container that is a child of the
  body, is no descendant of the filter's root, exactly one such layer is
  in the stack while a panel is open, the component's root is the
  engine's trigger element and carries none of the engine's state
  attributes, and the popover the component renders passes no
  `shiftIntoView`; the shortcut opens the expand dialog; with the inline
  variant the panels render under the root in flow and no layer is
  pushed; with the routing dropped the panel is the root's absolute
  child and no layer is open; with the content wrapper's binding of the
  bar's keydown handler dropped the shortcut opens nothing

#### Scenario: The close paths under the engine

- **WHEN** a panel is open with focus inside it and the card closes by
  each path in turn: a pointerdown outside the card and the bar, Escape,
  a focus move to an element outside the card, the bar and every layer,
  a confirmed route change, and the component's own request (a value
  applied, a filter saved, the value step's back); and, kept open, a
  focus move from the card to the bar's input and a Tab on a bar
  control, the last one included, with the card open; the document is
  read at once and after the exit fade

- **THEN** in every case the layer leaves the stack when the fade ends
  and not before, the card's content is in place through the fade (the
  engine's closing panel read in the document with its content inside
  it), after the fade the card is gone, and wherever the close left
  focus nowhere the bar's input holds it and the editing overlay stays
  open; a focus move to the bar's input keeps the card open (from a
  content control and from the engine's panel itself), and a Tab on a
  bar control never enters the card (the browser's walk to the next
  bar control), save the last control's, which enters it, as today;
  with the content dropped at the close's start the card reads
  emptied through the fade; with the component's own outside listener
  put back a pointerdown inside the card closes it; with the bar's
  guard dropped the focus move to the input closes the card and every
  bar control's Tab enters it; with the guard stretched to the last
  control its Tab no longer enters the card; the card's guard bound on
  the content wrapper alone: the move from the engine's panel to the
  input closes the card

#### Scenario: A panel takes another's place

- **WHEN** the picker is open with focus in its search and a field token
  is clicked (the pointer's focus move to the bar is no leave; the
  switch's own re-assertion starts the exit the retake cancels), alike
  when the card is closing on an Escape and a field token is clicked
  inside the exit fade's span (an exit already started), and alike when
  the add action or the save action is clicked while the value step is
  open; the card is read at once, after the exit fade's span and after
  the enter motion

- **THEN** the card stays open with the new panel's content in it (the
  value step, the picker, the save form), one layer is in the stack
  throughout, the editing overlay stays open, the engine's exit never
  completes, and focus holds the new panel's landing (the picker's
  search, the save form's name field); with the reopening dropped the
  new panel closes when the fade ends; with the landing left to the
  content's mount focus reads on the engine's panel after the switch

#### Scenario: The card under the keyboard contract

- **WHEN** the picker is open in a real browser with focus in its search
  and the reader Tabs from its last control, Shift+Tabs from its first,
  and presses Escape with focus in the picker

- **THEN** Tab out of the end closes the card and lands on the first
  tabbable element after the filter's root in document order (the run
  view's tags menu among them), Shift+Tab out of the start and Escape
  close it and return focus to the bar's input, and the editing overlay
  stays open; with the engine's focus return left to the root (a
  container that takes no focus) the input reads unfocused after the
  close and the overlay collapses

#### Scenario: The named card is walked by keyboard from its landing

- **WHEN** the named card is opened by Enter on its token in a real
  browser at 1440 with a fine pointer, once with a saved filter whose
  expression overflows the card's expression block (its scroll height
  greater than its client height, read before the walk) and once with
  one whose expression fits (the token present in the bar, read before
  the walk); the reader presses Tab from the landing until the card is
  gone, ArrowDown where the walk rests on the expression block, and
  Shift+Tab and Escape from the landing; alike at 390 with a fine
  pointer with the fitting expression

- **THEN** the landing is the card's content wrapper with the house
  focus ring painted; with the overflowing expression the first Tab
  rests on the expression block with the card open and ArrowDown
  scrolls it, and the next Tab on Edit expression; with the fitting
  expression the first Tab rests on Edit expression; the walk then
  rests on Rename, on each scope button that is not disabled, on the
  quick-filter checkbox and on Remove from query, and the next Tab
  closes the card and lands on the first tabbable element after the
  filter's root in document order; Shift+Tab and Escape from the
  landing close the card and return focus to the bar's input with the
  editing overlay open; the 390 walk reads the same; on the tip the
  first Tab closes the card at once and lands after the root; with the
  card's step rule dropped the same; with the rule covering the landing
  alone the overflowing walk closes at the expression block

#### Scenario: A click on the card's words, then Tab

- **WHEN** the named card is open and the reader clicks the card's
  words (its name, its scope words: no control), then presses Tab

- **THEN** focus rests on the card's content wrapper and Tab walks on
  exactly as from the landing (the expression block when the platform
  makes it a stop, else Edit expression), the card open; with the card's
  step rule dropped that Tab closes the card

#### Scenario: The card's step is the named card's and the forward key's alone

- **WHEN** the named card is open with focus on its landing and, where
  nothing lays out, a Tab keydown is dispatched on the landing and on
  the expression block, the card read at once and after the exit fade's
  span; then a Shift+Tab keydown on the landing, a Tab keydown on the
  card's last control (Remove from query) and a Tab keydown on the field
  picker's own content wrapper (no control), each with its panel open

- **THEN** neither forward keydown on the named card's non-control
  parts is `defaultPrevented` and neither reaches the popover engine's
  panel, and the card stays up with its layer in the stack; each of the
  three others reaches the engine's panel and closes its card as the
  keyboard contract states (Shift+Tab out of the start, Tab out of the
  end, a non-tabbable child of a panel that is not the named card);
  with the rule stretched to Shift+Tab the landing's Shift+Tab leaves
  the card open; with the rule stretched to the card's controls the
  last control's Tab leaves it open; with the rule stretched to every
  panel the picker's content wrapper no longer closes on its Tab
  keydown

#### Scenario: The landing keeps the ring and the expand shortcut

- **WHEN** the named card is opened by keyboard (Enter on its token) in
  a real browser in each theme, and the bar's expand shortcut
  (Ctrl+Shift+F) is pressed on the landing

- **THEN** the landing paints the house focus ring (the global
  `:focus-visible` rule: a 1 px ring 2 px outside the wrapper, light
  `rgb(4, 108, 115)`, dark `rgb(39, 202, 133)`), and the shortcut opens
  the expand dialog, the card closing with it, as before the card rode
  the popover engine; with the landing moved off the wrapper the ring
  is not painted on it and the shortcut opens nothing

#### Scenario: The search names its cursor

- **WHEN** the filter picker is open on Test runs with a group's list showing,
  at 1440 with a fine pointer and at 390 with touch, in the light and in the
  dark theme; the DOM is read by testid and role after PageDown, after
  ArrowDown twice, after the pointer hovers a fourth row (the fine pointer
  alone), after a search is typed that matches nothing, and after that search
  is cleared; and axe scans the panel at every impact level in each state

- **THEN** while the cursor rests on a row the search's `aria-activedescendant`
  is the id of the one option reading `aria-selected="true"`, the arrows and
  the hover move the two together, and Chromium's tree carries the combobox's
  active descendant on that option (read once on the built tree and
  reported); with the search that matches nothing the attribute is absent and
  no option reads selected, and `aria-valid-attr-value` reads zero; the
  search cleared, the two agree on a row again; where the attribute is not
  bound the arrows move nothing at the focus; where it is bound to one row the
  arrows disagree with it; where it is left on with no row the scan reds
  `aria-valid-attr-value` critical (measured)

#### Scenario: The cursor belongs to a row across a search

- **WHEN** the cursor rests on a row that is not the first of its list (its
  text read as a fact before each search) and a search is typed that keeps
  that row listed, then cleared; a search that leaves the row out, then
  Enter; a search that matches nothing from its first letter (no prefix of it lists a row), then cleared; each search typed a
  letter at a time; and, a search listing more than one group's rows, the cursor on a row that is not the first field of its group's unsearched list, that group's nav row clicked

- **THEN** while its row is listed the cursor rests on it at its new place
  (the selected option's text is the row's, the search naming it); once its
  row has left the list the cursor rests on the first listed row and Enter
  opens that row's value step; with no rows nothing reads selected and the
  search names nothing; after each clearing the cursor rests on the row it
  rested on before the search; a group switch hands the cursor the group's
  first row, never the searched row; on the tip the cursor keeps its position
  number (measured: three searches of three, sixteen and thirteen rows left
  the third row under a cursor that rested on "known fails", and Enter opened
  "new fails", "passed" and "new fails"); with the tip's clamp the kept-row
  cells red; with every change resting the cursor on the first row the
  kept-row cells red; with the remembered row dropped when the list empties
  the return cells red; with the hand dropped the searched row stays selected

#### Scenario: The value step lands focus and speaks its field

- **WHEN** the filter picker is open with a group's list showing and Enter is
  pressed on the search with the cursor on a row; alike when a row is
  clicked; from the landing Tab, Shift+Tab, Escape and Enter are pressed,
  each from a fresh value step; alike in the expand dialog's inline picker;
  and a field chip's condition popover is opened

- **THEN** focus lands on the value step's Back button, named "Back to the
  field list: <field key>" (its visible text in its name: axe's
  `label-content-name-mismatch`, serious on the tip, reads zero), the house
  ring painted after the keyboard's entry, the card open, and `#tor-live`
  reads "Values for <field name>."; Tab rests on the operator select and the
  walk reaches "Add filter"; Shift+Tab and Escape close the card and return
  focus to the bar's input with the editing overlay open; Enter on the
  landing returns to the field list with the search focused and the cursor on
  the row it rested on; the inline picker lands alike; the condition
  popover's landing is unmoved (the engine's panel, as before); on the tip
  focus falls to the body in every cell and on both surfaces (measured: Tab
  then rests on the Back button by the platform's starting point alone,
  Shift+Tab lands on the page behind the card with the card still open, and
  Escape closes the card and leaves focus on the body with the overlay
  collapsed); with the landing not called each of those reads as on the tip;
  with the landing moved to the step's search the Back button is skipped and
  the landing's Enter adds the typed text as a value; with the key dropped
  from the landing's name the scan reds

#### Scenario: The picker speaks its empty search and its group switches

- **WHEN** a search is typed that matches nothing, then cleared; and the
  groups are switched from the search by PageDown and PageUp, the shown
  group's label and its nav row's count read as facts

- **THEN** `#tor-live` (polite, `role="status"`) reads "No matching field."
  while the search matches nothing and "<group label>, <n> fields" (singular
  "field" at one) after each group switch, its node replaced at each word;
  on the tip the region stays empty through every state (measured); with a
  word dropped its cell reads the previous word or nothing

#### Scenario: The laws in the unit tier

- **WHEN** the component mounts in the bar layout on a page surface and the
  picker is opened, a group's list shown, the cursor moved by the keys and by
  a row's mouse event, searches typed letter by letter and cleared, Enter
  pressed on the search and a row clicked; the search's attributes, the
  selected options and `document.activeElement` are read after each;
  `#tor-live` is read after each; and Escape is dispatched on the landing

- **THEN** the search's `aria-activedescendant` equals the selected option's
  id while a row is listed and is absent with none; the cursor is kept,
  parked on the first row and returned as the scenarios above state;
  `document.activeElement` is the value step's Back button after Enter and
  after the click, the field list's search after the landing's own back, and
  the bar's input after the Escape; the live region reads the three words at
  their moments; with the cursor's state a position the kept-row cell reds;
  with the landing not called the landing cell reads the body (jsdom: the
  search unmounted, nothing focused); with a word dropped its read reds

#### Scenario: The options are no tab stops

- **WHEN** the filter picker opens on Test runs by Enter on the add verb, on a
  page surface and once inline in the expand dialog at 1440, at 390 with
  touch alike, in each theme, a group's list showing; and the reader presses
  Tab from the search until the panel closes, Shift+Tab from the search, and
  Tab from the add verb while the panel is open

- **THEN** every option carries `tabindex="-1"` and none is among the panel's
  tabbable controls (the search and the nav's rows, the saved rows where the
  Saved pane shows, and on a page surface the syntax help verb in the foot,
  alone); Tab from the search rests on each nav row, then on the help verb,
  and the next Tab closes the panel on the first tabbable control after the
  filter's root, never on an option; Shift+Tab from the search closes it on the bar's
  input; Tab from the add verb walks the bar's controls, enters the search and
  goes on as from it; inline, where the picker has no foot, the walk leaves the picker for the
  dialog's next control after the nav's rows; the arrows on the search walk every row and
  Enter opens the cursor's value step, and a row's press opens it as before;
  axe over the panel reads zero violations in each state (on the tip before
  this change: seventeen tabbables, eleven of them option buttons, sixteen
  stops before the closing Tab; an option's `tabindex` dropped: the walk
  stands on that row; the nav's rows made untabbable too: a group can no
  longer be reached by Tab and the walk's count reds)

## ADDED Requirements

### Requirement: The picker stays inside its card

The field picker (`TorFilterPicker`) SHALL take the inner width of the
card that holds it and SHALL paint nothing outside the card's frame at any
width. The card alone reads the viewport. At 640 and below the group pane
SHALL take the width of its content, up to
`--tor-filter-picker-nav-w`, so the field list gets the rest. In the field
list the mono key, like the field's name, SHALL shorten with an ellipsis
rather than push the type column out, and the list SHALL NOT scroll
sideways. The two panes and the picker's token widths above 640 stand.

#### Scenario: The picker's edges on a phone
- **WHEN** the field picker is open on Test runs, Test cases, Defects and a
  test run's Tests tab at 390 and 360 with touch, and at 1440, each group's
  list shown in turn
- **THEN** the picker's box, its search, its list and every row's key, name
  and type column end at or before the card's inner right edge, that edge
  ends at or before the viewport's less the gutter, and the list's
  `scrollWidth` equals its `clientWidth`; with the picker's own viewport
  width restored the box stands 26 px past at both phone widths, and with
  the key kept rigid the list scrolls sideways

#### Scenario: The field list gets the room
- **WHEN** the picker is open on Test runs at 390
- **THEN** the group pane is as wide as its longest label and count, no key
  is cut, and the list is at least 200 px wide; with the group pane at its
  token width on a phone the list reads 156 px

### Requirement: Focus does not grow the filter field

Focusing the filter field SHALL NOT change its height by itself: an empty
field SHALL be `--tor-control-h` tall at rest and focused, in the bar and in
the block layout, at every width. A field with no conditions SHALL reserve no
row for them. While the field is edited, its conditions and its text input
SHALL share the last line, and the field SHALL grow only when they do not fit
one line, by `--tor-filter-line` a line, to three lines at most in the bar
layout (`--tor-filter-max-h`) and to the block layout's five as before, then
scroll. In the bar layout that growth SHALL
happen in place, over what stands below, and SHALL NOT move the content under
the bar, except while the filter's own error line stands under it (the
requirement on the inline refusal).

#### Scenario: An empty field is focused
- **WHEN** the empty filter field on Test runs, Test cases, Defects, a test
  run's Tests tab and a board's Filter popover takes focus at 1440, 390 and
  360
- **THEN** its height reads 32 before and after, and the top of the content
  under it is the same number before and after; with the empty conditions row
  put back the height reads 60

#### Scenario: Conditions share the line with the input
- **WHEN** a Test runs field holding `verdict==failed` takes focus at 1440 and
  one holding three conditions takes focus at 390
- **THEN** the first stays 32 tall with the input beside the condition, the
  second is at most 88 tall and scrolls beyond that, and the list under the
  bar has not moved in either case; with the conditions given a full row of
  their own the first reads 60

### Requirement: The filter's actions appear when they can act

Save and Expand SHALL be in the filter bar only while a filter is present
(the applied filter is not blank; words typed and not yet applied are none), and the bar SHALL reserve no room for them
otherwise: an empty field takes the bar's whole width up to
`--tor-filter-max-w`. A bar nested in the expand dialog SHALL keep offering
Save under the same rule and no Expand. The expand shortcut SHALL work with
and without a filter, as before. When a dialog closes and the control that
opened it is gone, focus SHALL land on the bar's text input once the dialog's
layer has left, never on the page's body.

#### Scenario: An empty filter
- **WHEN** Test runs opens with no filter, and a condition is then added and
  removed again
- **THEN** neither Save nor Expand is in the document at first, both are while
  the condition stands, and neither is afterwards; Ctrl+Shift+F in the empty
  field opens the expand dialog

#### Scenario: The filter is emptied inside the dialog
- **WHEN** the reader opens the expand dialog from its button, removes the
  only condition and applies
- **THEN** the dialog closes, the button is gone and focus is on the bar's
  text input; with the landing dropped focus reads on the body

#### Scenario: A resting field with conditions
- **WHEN** a field holding a condition is not focused
- **THEN** no placeholder is shown beside the condition, and the input keeps
  one accessible name, at rest, focused, empty and filled

### Requirement: Syntax help stands in the picker's foot

The syntax help SHALL open from a text verb, "Filter syntax", in the foot of
the field picker, on every surface that shows the picker outside the expand
dialog (the dialog's own footer keeps its Help). The foot SHALL show with the
field list, with the Saved pane and with a search that matches nothing, and
SHALL NOT show in the value step. The verb SHALL be the picker's last tab stop.
Under a coarse pointer it SHALL stand at least 44 px tall by its own box. The
foot SHALL take its height out of the list's cap, so a full card is no taller
than one without a foot. Choosing the verb SHALL close the picker and open the
help dialog; closing that dialog SHALL return focus to the bar's text input.

#### Scenario: Help from the picker
- **WHEN** the reader opens the picker from an empty field, walks by Tab from
  the search past the group rows, presses Enter on "Filter syntax", then
  Escape
- **THEN** the walk's last stop is the verb, the picker closes and the help
  dialog holds focus, and Escape leaves focus on the bar's text input; with
  the dialog opened straight from the verb focus reads on the body

#### Scenario: Where the foot does not show
- **WHEN** a field's value step is open, and when the picker is shown inside
  the expand dialog
- **THEN** no "Filter syntax" verb is in the picker

#### Scenario: A full card keeps its height
- **WHEN** the picker shows a group whose fields fill the list's cap, at 1440
  and at 390 with touch
- **THEN** the card is no taller than `--tor-filter-picker-max-h` plus its
  search row, gaps and padding, the height it had before the foot; with the
  cap left whole it is taller by the foot

### Requirement: The inline refusal line carries its verbs and covers nothing

The bar's inline refusal line SHALL read "This filter cannot be read." and the
server's reason, by the same words as the lists' state, wherever a surface
keeps the refusal inline (the defects registry, a test run's Defects tab). It
SHALL carry Edit filter, which focuses the field, and Clear filter, which
removes the filter. A press on either verb SHALL act the first time from the
resting field: the press SHALL NOT move focus, so the field does not grow and
the line does not move under it. After a Clear by keyboard, focus SHALL land
on the field's text input; a Clear by pointer SHALL NOT focus it. The line
SHALL stand in the page's flow under the field.
While it stands, the field being edited SHALL stand in the flow as well, so
the field never covers the reason and the line never covers the rows below.
An error that is no filter refusal SHALL keep its own words and carry no
verbs.

#### Scenario: A refused filter on Defects
- **WHEN** Defects opens with `?filter=status==nope` at 1440, 390 and 360, and
  the field then takes focus
- **THEN** the line reads the title, the reason and both verbs, its top is at
  or below the field's bottom before and after the focus, and the quick row's
  top is at or below the line's bottom; Clear filter removes the line and the
  condition; with the field laid over the page while it is edited its
  second line covers the start of the reason

#### Scenario: The verbs act on the first press
- **WHEN** Defects opens with `?filter=status==nope` at 1440 and at 390 and,
  with the field at rest, Edit filter is pressed (button down, a pause, button
  up; at 390 a tap too), and on a fresh load Clear filter; then Clear filter
  by Enter
- **THEN** Edit lands on the field's text input, Clear removes the filter and
  the line, the verb's top reads the same number while the button is held, and
  Clear by Enter leaves focus on the input; with the press left to move focus
  the line drops 28 px under the pointer and neither verb does anything
