# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: TorPaneHeader

`ui/TorPaneHeader.vue` SHALL render a pane's title as a `TorPaneHeader`
at `--tor-text-md`/600 on both levels: level 1 renders the page h1,
level 2 an h2 of the same size, never larger. It SHALL take props
`title`, `level`, `count`, `back` (`{ label, to }`, a `RouterLink`
reading "‹ label") and `live` (the one `TorLiveDot`), a slot `nav` and
a slot `actions` holding at most one `TorToolbarMore`. From 1024 up at level 1 it SHALL render TWO rows, the master's form: the top row (`back` and `nav`
at the left, a spacer, the `TorLiveDot` and `actions` at the right)
and the title row beneath (the h1 with its count); an empty `nav`
SHALL render nothing, so a pane with no back link and no verb leads
with nothing. At level 2 it SHALL render the one title row. Cases'
"Flat" control is the Group by control, so it SHALL leave the pane
head for the `TorFilterBar`'s `quick` slot at every tier (reading
"Group by: Flat" or "Group by: By package"), and its "Show hidden"
toggle SHALL stay on the top row in `actions` (at the wide tiers
beside the live dot; the one item of the top row's `TorToolbarMore` at
the compact tier). Defects' top row SHALL carry its live dot, its refresh verb, zen, the
keyboard help and the one `TorToolbarMore`, and SHALL lead with its
Overview and Select verbs in `nav` (openspec unify-defects-runs-anatomy);
the h1 with its count stays on the title row. Below 1024 a level-1 header SHALL render ONE wrapping row instead
(openspec unify-defects-runs-anatomy, Q3, PENDING THE OWNER'S WORD):
the h1 first, then the top row's parts at its right in their order
(`back`, `nav`, the live dot, `actions`); a part that does not fit
wraps under the title right-aligned, as `TorPageHeader`'s actions do;
the count line renders under that row and spans its width; the
separate top row renders from 1024 up only. Level 2 is unchanged, and
the report, Cases, Defects and the three compare views move together
through this one rule.
The Settings
family's topic headings SHALL use level 2 (an h2 above the `TorSection`
sub-sections).
The header SHALL take `meta` (the rows' text and task 2.B read count and meta) and its `level` SHALL be required (a pane header has no natural level); at level 2 a set live dot SHALL sit in the title row, one row staying one (ruled at the first landing).

#### Scenario: The two rows across the Workspaces

- **WHEN** the report, Cases and Defects render their level-1 headers
  side by side after their lanes
- **THEN** each h1 sits at the same y under a top row holding the live
  dot and the controls; Cases' Group by control reads in its
  `TorFilterBar`'s `quick` slot and its "Show hidden" toggle on the
  top row; Defects' top row leads with its Overview and Select verbs and its
  count sits with the h1

#### Scenario: The back slot

- **WHEN** a compare mode renders its header with `back="{ label: 'Run
  report', to: … }"`
- **THEN** a link reading "‹ Run report" leads the header, and
  activating it lands on the run's report

#### Scenario: Level 2 is never larger

- **WHEN** a split renders a level-1 and a level-2 `TorPaneHeader`
- **THEN** both titles compute the same font size and weight, the
  level-2 element is an `h2`, and the level-2 header holds no
  `TorLiveDot` unless `live` is set

#### Scenario: A Settings topic

- **WHEN** Preferences renders its Appearance topic after lane F
- **THEN** the topic's heading is a level-2 `TorPaneHeader` (an h2 at
  md/600) above its `TorSection` row groups

#### Scenario: One row below 1024

- **WHEN** Defects, Cases, the report and the three compare views render
  their level-1 headers at 390
- **THEN** each header is one wrapping row: the h1 with the top row's
  verbs and controls at its right (wrapping under the title when they
  do not fit) and the count line under it spanning the row; no separate
  icon-only row renders above the title

### Requirement: Law L30, list rows are TorListRow

List rows in the reach of a migrated view SHALL be `TorListRow` (any
`as`). A hand row root is the violation, structurally: a native `<tr>`,
`<li>`, `<a>` or `<RouterLink>` carrying `v-for`, or a TREE ROW repeated
by an ancestor `<template v-for>` (a native row tag that carries
`role="treeitem"`, the arm openspec
unify-defects-runs-anatomy adds, so a group row under a template is
read; a plain note or auxiliary item under the same template passes:
none is a tree row), in one of the row
files the view's `MIGRATED_VIEWS` entry names (`rows`), whose nearest
list container is a `tbody`, `ul`, `ol` or an element with `role=list`,
`tree`, `treegrid` or `table`, not inside a `TorListRow` (today's hand
rows share no class: `crow`, `member`, `pcard`, bare `row`, a classless
`<tr v-for>`). The structural arm SHALL read only those files, never
the whole reach: the same element in the reach is also a combobox
option, a tab, a palette tile, a chip, a form row or a sub-nav item
(about seventy non-row sites in the zones to migrate). The row files SHALL be the ones the
entries name: `TestRunTable.vue` and
`runs/TestRunGroupedList.vue` (Test runs), `MilestonesTable.vue`
(Milestones), `RegistryLane.vue`, `RegistryRow.vue`,
`runs/RunsRow.vue` and `runs/RunsGroupHeader.vue` (Defects: the group
rows, the table rows and the detail's Test runs tab, named by openspec
unify-defects-runs-anatomy), and the view files
`CasesView.vue`, `DashboardView.vue`, `DashboardsManage.vue`,
`StorageView.vue` and `SpaceView.vue`; the thirteen native row tags in
them today (the group rows and the nested case rows among them) are
the design's inventory, each under a named task (design 3, row L30). A `<thead>`'s `<tr>` and the
virtual window's spacer `<tbody>`s are not rows. Nor are a row's
disclosure lists exempt by the law's letter: `runs/RunsRow.vue`'s
attempts render `TorListRow as="li"` inside `ul.r-attempts`, their
test id kept. No file outside
`ui/` in the reach SHALL redeclare `--tor-row-height` or
declare `.tor-row-on` (the CSS arm stays reach-wide).
`report/TreeNodeRow.vue` is the exempt parity oracle (a kept file).

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated zone keeps a hand `<li v-for
  class="member">` in a `<ul>`, or a classless `<tr v-for>` in a
  `<tbody>`, with its own `border-bottom`
- **THEN** the gate fails under L30 naming the file

#### Scenario: A non-row list passes

- **WHEN** a listed zone's combobox renders `<li v-for>` options, the
  tab strip its own `<li>`s and a settings section its member list,
  none in the entry's `rows`
- **THEN** L30 passes for them, while the same element in a named row
  file fails

#### Scenario: A table passes

- **WHEN** a migrated List table renders `<TorListRow as="tr">` per
  row over a virtual window with spacer `<tbody>`s
- **THEN** L30 passes, and neither the `<thead>` nor the spacers are a
  violation

#### Scenario: The parity row passes

- **WHEN** the report is listed and `report/TreeNodeRow.vue` renders its
  tree rows
- **THEN** L30 does not flag it (the file is kept, with its reason)

#### Scenario: A group row under a template fails red

- **WHEN** a scratch copy of a rows file repeats a hand
  `<li class="group" role="treeitem">` through a `<template v-for>` inside
  a `role="tree"` list
- **THEN** L30 fails naming the file, while the same `<li>` under a
  `<template v-for>` outside a list container (a menu's items) passes,
  and a note `<li>` carrying no `role="treeitem"` under a template
  inside the list passes

### Requirement: TorFilterBar

`ui/TorFilterBar.vue` SHALL render the filter rows in the order
search, quick, status: the `search` slot (exactly one `TorFilter`) on
a 32px row (`--tor-control-h`) with `--tor-filter-gap`, then the
`quick` slot, then the `status` slot (`TorStatusCounts`). An empty slot
SHALL render no row. Below 1024 the rows SHALL wrap per the filter
geometry.
The bar SHALL take `label`, the `role="search"` landmark's name, and in development SHALL echo L29 by counting the filter roots in its search slot and warning naming the law (ruled at the first landing).
Under a coarse pointer the gap between the rows SHALL read
`--tor-space-3` (12px), so two neighbouring rows' 44px hit bands over
32px controls do not overlap (openspec unify-defects-runs-anatomy, M3).

#### Scenario: The report's order

- **WHEN** a Workspace renders its `TorFilterBar` with all three slots
- **THEN** the search field is the first row under the pane head, the
  quick chips the second, the counts the third

#### Scenario: An empty status slot

- **WHEN** a List renders a `TorFilterBar` with no `status` slot
- **THEN** no counts row renders and the body follows the search row

#### Scenario: Two hit bands on a touch screen

- **WHEN** the bar renders its `quick` and `status` rows with `.tor-hit`
  controls under a coarse pointer
- **THEN** the rows sit 12px apart and no row's control has its hit
  band covered by the next row's

## ADDED Requirements

### Requirement: TorSheet's title is the host's to give

`ui/TorSheet.vue`'s `title` SHALL be optional: given, it renders the
bar's title as today; withheld, no `.tor-sheet-title` renders and the
bar carries the back and the actions slot only, the actions keeping
their place at the bar's right (the title's spacer becomes
`margin-left: auto` on `.tor-sheet-actions`), the `label` prop naming
the dialog (openspec unify-defects-runs-anatomy, so the defect sheet
never says its title twice).

#### Scenario: A sheet without a title

- **WHEN** a host renders `TorSheet` with `back-name="Defects"`, a
  `label` and no `title`
- **THEN** the bar reads "‹ Defects" and the slotted actions, no title
  text renders in the bar, and the dialog's accessible name is the
  label
