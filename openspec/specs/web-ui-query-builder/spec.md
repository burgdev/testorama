# web-ui-query-builder Specification

## Purpose

The shared query UI: one filter component on every surface, named saved filters and favorites, and the grouping presets that follow the same pattern.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `query-builder` — 7 requirements — the chained filter builder with groups and latest-per-group
- `query-builder-v2` — 7 requirements — one filter component on every surface, saved filters, expert mode
- `grouping-presets` — 2 requirements — grouping favorites and templates — secondary: hidden-property rows live in the properties settings
## Requirements
### Requirement: Chained builder over OR-chains

The filter builder SHALL model the query as OR-chains (top-level `,`
of `;`-joined AND terms, the server grammar) with a connector pill
between consecutive terms: activating an `and` pill splits the chain at
that term (`or`), activating an `or` pill merges the following chain
back in. A trailing connector pill SHALL choose how the next added term
attaches (`and` extends the last chain, `or` starts a new one). Every
change re-serializes through ONE `update:filter` event (single
navigation per change).

#### Scenario: Toggle a connector

- **WHEN** the filter is `verdict==failed;branch==main` and the connector
  pill between the terms is activated
- **THEN** the filter becomes `verdict==failed,branch==main` (one event)

#### Scenario: Target query shape

- **WHEN** a label serial term takes two selected values and a platform
  term follows with the `and` connector
- **THEN** the serialized filter reads
  `label.serial=in=(SN0030,SN0045);label.platform==elara900`

### Requirement: Direct dropdown entry
Clicking into an empty filter input SHALL open the first (grouped) field
list immediately; the `+` button remains as the alternative entry. The
first list is grouped from the project's label-kind registry plus the
property kinds; the second level lists the chosen group's kinds,
searchable, click to pick.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Empty input opens the field list
- **WHEN** the user clicks into an empty filter input
- **THEN** the first grouped field list opens immediately (the `+` button stays as the alternative entry)

### Requirement: Context-aware comparator selection
The comparator dropdown SHALL disable scalar comparators (`=gt=` `=ge=`
`=lt=` `=le=`) for categorical kinds (label kinds, verdict/lifecycle and
other closed vocabularies, plain-text fields); numeric/date kinds and
unknown property keys keep them (per-literal numeric discovery).
Selecting a second value in the value dropdown SHALL switch the
comparator to `in` automatically. Values are always removable from the
chips.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Categorical kind loses scalar comparators
- **WHEN** a categorical kind (label kind, verdict/lifecycle or other closed vocabulary, plain text) is chosen
- **THEN** the comparator dropdown disables =gt= =ge= =lt= =le=, numeric/date kinds and unknown property keys keep them
- **AND** selecting a second value in the value dropdown switches the comparator to in automatically

### Requirement: Templates on top
The field picker SHALL lead with a Templates section listing the
project's saved filters grouped by their group (group entities in
position order, then session groups, then Ungrouped). Selecting a
template applies its filter as a whole-expression replacement in one
event. The current query SHALL be savable with a name (and optional
group) from the builder.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Template applies as a whole
- **WHEN** the field picker opens and a saved filter template is selected
- **THEN** the template's filter applies as a whole-expression replacement in one event
- **AND** the picker leads with the Templates section grouped by group entity position, then session groups, then Ungrouped

### Requirement: Ad-hoc groups (session-local)
Renaming, creating, or moving template groups SHALL be session-local:
zero API calls while editing, an explicit Save changes action persists
(PATCH the group entity for renames (rename follows the filters),
POST new groups, PUT each moved filter's group).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Group edits stay session-local until saved
- **WHEN** template groups are renamed, created or moved during a session
- **THEN** zero API calls fire while editing and the explicit Save changes action persists them (PATCH renames, POST new groups, PUT each moved filter's group)

### Requirement: Result grouping with collapsible headers
With a single-key `group_by`, the results list SHALL render collapsible
group headers (group value, per-group count, aggregate counters and
pass rate); expanding a group fetches its rows through the composed
filter `(active);kind==value`, where the active filter is parenthesized
so its top-level OR chains keep their grouping. A group with no value
renders "no value" and queries `kind==''`. Multi-key group_by keeps the
aggregate table.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Single-key group_by collapses honestly
- **WHEN** a results list renders with a single-key group_by
- **THEN** collapsible group headers render (group value, per-group count, aggregate counters, pass rate) and expanding a group fetches its rows through (active);kind==value
- **AND** a group with no value renders "no value" and queries kind==''

### Requirement: Latest-per-group

`?latest_per_group=1` SHALL collapse every group to its newest row
(per-group fetch limit 1, order created:desc; the first 30 groups fetch
eagerly, the rest on activation), with a per-group affordance to show
the full list. The toggle writes/clears the URL parameter (cleared when
grouping clears) and the CSV export carries `group_by`, `top`, and
`latest_per_group`.

#### Scenario: One row per device serial

- **WHEN** grouped by `label.serial` with latest-per-group on
- **THEN** each serial shows exactly its newest test run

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

### Requirement: The one-height token law

Every inline item in the filter bar SHALL render at exactly the token
height (24px) and the bar at the control height (32px), enforced by a
component test across both themes and the composed-report scope.

#### Scenario: The and/or connector

- **WHEN** an and/or connector renders beside field and value chips
- **THEN** its height equals every other token (no line-box drift,
  app font, no italic)

### Requirement: Named saved filters

A saved filter applied to the query SHALL render as a single named
token (bookmark glyph, name, scope glyph), with the URL keeping the
full expanded RSQL and saved-filter id annotations. The topbar mount
SHALL keep the bar vertically aligned with its row, and in-bar
interactions SHALL keep the editing overlay open (only blur-outside
or Escape collapses it); the dialog's picker SHALL stay contained
within the dialog body.

#### Scenario: A shared link outliving the filter

- **WHEN** a URL carries a filter whose saved annotation names a
  deleted or changed filter
- **THEN** the expression still applies and renders as plain tokens

#### Scenario: Interacting inside the editing overlay

- **WHEN** the overlay is open and the viewer clicks a token or the
  input
- **THEN** the overlay stays open and the picker or value step shows;
  the bar does not collapse

### Requirement: Quick favorite chips

The testruns, cases, and dashboard surfaces SHALL offer quick
favorite chips outside the filter input, capped at six visible with a
searchable overflow, and two favorites referencing the same key set
SHALL combine with or.

#### Scenario: Linux and Windows

- **WHEN** the viewer presses the Linux chip and then the Windows
  chip, both filtering on the platform field
- **THEN** the query joins them with or, visible as a connector

### Requirement: The dialog expert mode

The expand dialog SHALL hide the raw RSQL lane behind an expert-mode
switch; when enabled the lane SHALL render syntax-highlighted RSQL
(key, operator, value colored), two-way synced with the tokens.

#### Scenario: Opening the dialog

- **WHEN** the viewer opens the expand dialog
- **THEN** only the token builder shows; the RSQL lane is absent until
  the expert-mode switch is on

### Requirement: Templates combine and render as names

Applying a saved template or favorite SHALL combine with the current
query via the connector rule (never replace it), and the bar SHALL
render only the named chip with a hover tooltip carrying the template's
RSQL — never the template's raw tokens inline.

#### Scenario: A template beside an active filter

- **WHEN** a filter is active and the viewer applies a template
- **THEN** the query keeps the active filter AND the template's
  expression, joined by the connector rule, and the bar shows the
  existing tokens plus ONE named chip whose tooltip shows the
  template's RSQL

### Requirement: The filter on defects and inside a testrun

The unified filter SHALL appear on the defects surface (text-mode
shell minimum) and inside a testrun (the report results filter with
context run-results: result fields, labels, message text).

#### Scenario: Filtering results inside a testrun

- **WHEN** the viewer filters the results inside an open testrun
- **THEN** the TorFilter surface offers the run-results groups (result
  status, name, labels, message text) and the tree search's parity
  behavior is preserved

### Requirement: Grouping presets — favorites and templates

The grouping dimension picker (every surface that carries it) SHALL
offer a gallery above the field list: the viewer's FAVORITES (starred
grouping presets, personal scope) and TEMPLATES (project-scope
presets plus a built-in gallery derived from the project's live
registries — e.g. "by verdict", "by environment", "by platform +
branch" when both dimensions exist). One click on a gallery row SHALL
apply the preset's grouping (writing the surface's URL state, so an
applied preset is deep-linkable exactly like a filter favorite). The
current grouping SHALL be starrable from the popover (a name is asked
once; the preset then applies in one click forever).

Presets SHALL be stored per project with scope `personal` (owner
only) or `project` (maintainer-published), carrying the context
(testruns | dashboard), the comma-joined group keys, a favorite flag
and a position; the store SHALL follow the saved-filters pattern
(portable SQL, audited mutations).

#### Scenario: A favorite applies in one click

- **WHEN** the viewer stars the "by platform" grouping and later opens
  the picker
- **THEN** the gallery lists "by platform" under Favorites and one
  click applies it — the URL carries the group keys, the widgets/list
  re-group

#### Scenario: Built-in templates reflect the registry

- **WHEN** the project carries env.* properties and a platform
  property
- **THEN** the template gallery offers "by environment" and "by
  platform" rows (derived from the live registries, marked built-in),
  and a project without env properties offers no env template

### Requirement: Hidden properties leave the pickers, never the data

The properties settings (Labels and properties section) SHALL offer a
per-row hide control for run property keys (env.*, build.*,
executor.*, every key) and for label kinds. A hidden property SHALL
NOT appear in the filter field pickers, the filter suggest key feed,
or the grouping pickers — picker visibility only: the data stays,
queries referencing hidden keys still compile and answer, and saved
URLs referencing hidden keys still filter and group (graceful, never
an error). Inference scans SHALL preserve the hidden flag.

#### Scenario: A hidden label vanishes from both pickers

- **WHEN** a label kind is marked hidden in the properties settings
- **THEN** the TorFilter field picker and the grouping picker no
  longer list it, while a saved URL filtering on it still applies

#### Scenario: A hidden env property stays queryable

- **WHEN** `env.region` is hidden and a dashboard quick filter or URL
  references `env.region==eu`
- **THEN** the filter composes and the board answers the narrowed
  population (no 400, no silent drop)

