# web-ui-query-builder Specification (delta)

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
Its list SHALL be one listbox whose options ARE the row buttons (each
focusable, named by its content, carrying its `aria-selected`, its row
id and the inset ring, and holding no focusable child), its list items,
section heads and the no-match note's list item presentational (no role
of their own), and Enter on the search with the keyboard's cursor on a
row SHALL open that row's value step. Under a coarse pointer every row
of the picker SHALL stand at least 44 px tall by its own box: the
options through the role's floor, the nav's and the saved rows through
the picker's own coarse rule (the box floor, never a hit inset between
stacked rows); on a fine pointer they keep the row height law.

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
  button (focusable, named by its content, `aria-selected` on it, its
  row id serving the keyboard walk's scroll and its inset ring), the
  list items, section heads and the note's list item carry no role of
  their own (presentational), the "No matching field." note reads as no
  option, and the value step opens for the cursor's row; where an
  option wraps a button again or a list item takes `group`, the scan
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
