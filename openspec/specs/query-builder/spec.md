# query-builder Specification

## Purpose
TBD - created by archiving change add-query-builder-v2. Update Purpose after archive.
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
