# design-system Specification

## Purpose
TBD - created by archiving change fix-tordialog-mask. Update Purpose after archive.
## Requirements
### Requirement: TorDialog mask taps close closable dialogs

A TorDialog without `mask-closable=false` SHALL close on a genuine
mask tap; a dirty-guarded dialog SHALL interpose its inline ask; an
opted-out dialog SHALL stay open. The mask-click guard SHALL test
the event target against the mask node, never layer membership.

#### Scenario: The mask closes a closable dialog

- **WHEN** a closable TorDialog is open and the mask is clicked
- **THEN** the dialog closes through the layer stack's pop (focus
  returns to the opener)

### Requirement: The page anatomy has four archetypes and the Settings family

The page anatomy SHALL define four archetypes (List, Workspace,
Detail, Board) plus the Settings family. Test runs, Milestones,
Projects, Dashboards-manage, the dashboards landing when a project has
no board (`DashboardsLanding.vue`), Storage and Space SHALL be Lists.
The report, Cases, Defects and every compare mode SHALL be Workspaces.
Case detail, defect detail and case metrics SHALL be Details. The
dashboard board and its edit route SHALL be the Board. Settings and
Preferences SHALL be the Settings family. The anatomy SHALL be written
in DESIGN.md as its "Page anatomy" section (one paragraph per
archetype, the primitives named in their order, the member table).

#### Scenario: A List renders in the List order

- **WHEN** Test runs renders after its lane
- **THEN** the page shows `TorPageHeader`, then `TorFilterBar`, then
  the body (a table at 1024 and up, `TorListRow` rows below 1024),
  and the states (`TorSkeleton`, `TorEmptyState`, `TorErrorState`)
  come from the page state ladder

#### Scenario: The Board keeps its tabs above the title

- **WHEN** the dashboard board renders after its lane
- **THEN** the tab strip sits above the `TorPageHeader`, which sits
  above the `TorFilterBar`, which sits above the widget grid; the
  title is never rendered by the shell above a persistent strip

#### Scenario: DESIGN.md carries the anatomy

- **WHEN** the change lands its first lane
- **THEN** `DESIGN.md` has a "Page anatomy" section naming the four
  archetypes, the Settings family, the primitives in order and the
  member table, with no token value retyped

### Requirement: The Workspace right pane never outranks the page h1

A Workspace's page h1 SHALL be a `TorPaneHeader` level 1 (the left
pane's title in the report, Cases and Defects; the header leading the
split in the compare modes). In the list-selection Workspaces (Cases,
Defects) and in the report's overview the right pane's title SHALL be a `TorPaneHeader` level 2
that is never larger than the h1 and never repeats the h1's title or
count. One kept parity site is named and SHALL NOT be swapped: the
compare modes' pair header (`report/compare/PairHeader.vue`, the pair's
own anatomy).

#### Scenario: The Cases overview after its lane

- **WHEN** Cases renders with nothing selected
- **THEN** the left pane's "Test cases" is the page h1 at the level-1
  rule, the right pane's heading is a level-2 header at the same or a
  smaller size, and no "Test cases" title or "42 test cases" count
  renders in the right pane

#### Scenario: The Defects overview after its lane

- **WHEN** Defects renders with a defect selected after its lane
- **THEN** the overview's title is a level-2 header at the same or a
  smaller size than the page h1 "Defects", and no "Defects" title or
  count repeats in the right pane

#### Scenario: The report's panes

- **WHEN** the report renders (bare or under the shell)
- **THEN** the left pane's run title is the page h1, and the overview's
  own title is a level-2 header reading "Overview": neither the run's
  title nor its verdict renders a second time in the right pane

### Requirement: The Workspace right pane is a sheet below 1024, never a stack

A Workspace's right pane SHALL open as a `TorSheet` over the list
below 1024 (the compact and narrow tiers: L8's 640 and 1023 lines)
and SHALL NOT stack under the list in the same scroll. A fresh selection
SHALL open the sheet; closing it SHALL return to the list with its
scroll position. From 1024 the split stands as today.

#### Scenario: Defects at 390 after its lane

- **WHEN** the registry renders at 390 and a row is selected
- **THEN** the detail opens as the sheet over the list; the list and
  the overview never render stacked in one scroll, and closing the
  sheet shows the list where it was

#### Scenario: Cases at 820

- **WHEN** Cases renders at 820 and a case is selected
- **THEN** the detail is the sheet, as it is today

### Requirement: Members of one archetype share the slot primitives and keep their row orders

Members of one archetype SHALL use the same header, filter-bar,
row-slot and count primitives. Each surface's row order SHALL stay its
recorded ruling: `TorListRow` is a slot container with no fixed order,
and the defect row keeps its id-first, title-second order
(`RegistryRow.vue`, "OWNER RULING 2").

#### Scenario: Two Workspaces side by side

- **WHEN** Cases and Defects render side by side in one sheet after
  their lanes
- **THEN** both pane heads are `TorPaneHeader`, both filter bars are
  `TorFilterBar` with one `TorFilter`, both row lists are
  `TorListRow`, and the defect rows still read id first and title on
  the second line while the case rows read status, index, title

### Requirement: TorPageHeader

`ui/TorPageHeader.vue` SHALL render a page header with exactly one h1
at `--tor-text-xl`/600/`--tor-tracking-tight`. It SHALL take props
`title`, `count` (`{ n, noun }`, rendered "n noun" through one
pluralize helper), `meta` (a `TorMetaLine` pass-through), `level`
(1 by default) and `oneRow` (false by default), and slots `nav` (above the title), `actions` (the
primary action first, then `TorToolbarMore`; right-aligned; wrapping
under the title below 1024) and `description` (one line). With `oneRow`,
which Test runs alone passes (openspec simplify-phone-lists), the header
SHALL below 1024 be ONE wrapping row in `TorPaneHeader`'s compact form: the h1
first, the actions at its right, the count line under both at the header's
width, then the description. Actions that do not fit beside the title SHALL
wrap under it, right-aligned, and the count line SHALL NOT decide whether
they fit. It SHALL own
the page-title rule and the spacing below the header; no other file
SHALL copy the rule. The count SHALL read `--tor-text-sm` on the
secondary text color with `.tor-nums`.

#### Scenario: The count pluralizes

- **WHEN** a List renders `count="{ n: 7, noun: 'test run' }"` and
  another `count="{ n: 0, noun: 'test run' }"`
- **THEN** the headers read "7 test runs" and "0 test runs" in the
  count line under the title

#### Scenario: The actions wrap on a phone

- **WHEN** the header renders at 390 without `oneRow`, with a primary action
  and a `TorToolbarMore`
- **THEN** the actions sit under the title, right-aligned, and the
  title stays on one line or ellipsizes, never beside them

#### Scenario: The actions stand beside the title on Test runs

- **WHEN** Test runs renders at 390 and at 360
- **THEN** the actions share the title's row, right-aligned, the title reads
  whole and the count line stands under both; with the column form back the
  actions sit under the title and red the cell

#### Scenario: Actions that do not fit wrap

- **WHEN** the header renders with `oneRow` at 390 and its actions are wider
  than the room beside the title
- **THEN** they sit under the title, right-aligned, the title stays on one
  line and nothing passes the page's edge

#### Scenario: A count that changes moves nothing

- **WHEN** the count line at 390 changes from "18 test runs" to "18 test runs"
  with "loading 1,000 of 4,000" while the list loads
- **THEN** the title and the actions keep their places

#### Scenario: The wide header is unchanged

- **WHEN** the header renders at 1024 and at 1440
- **THEN** the actions hang from the count line's row as before

#### Scenario: The styleguide shows it

- **WHEN** `/_styleguide?s=TorPageHeader` opens in either theme
- **THEN** the section renders the header with a count, a primary
  action, a description and a more menu, and L9 finds its chapter

### Requirement: TorPaneHeader

`ui/TorPaneHeader.vue` SHALL render a pane's title as a `TorPaneHeader`
at `--tor-text-md`/600 by default on both levels: level 1 renders the
page h1, level 2 an h2 of the same size, never larger. It SHALL take a
`size` prop (`'md'` the default, `'xl'`): at level 1 `'xl'` SHALL read
the List master's own page-title rule (`TorPageHeader.vue`:
`--tor-text-xl`/600/`--tor-tracking-tight`, one line with an ellipsis);
level 2 SHALL ignore it (never larger than level 1), and every host
that passes none SHALL keep `md` (the report's parity-pinned 15, Cases'
15 until its own change, the compare views). An empty `title` SHALL
render no title element; the count line and the top row SHALL render as
they do (a host whose tab is the title: the registry in the report's
Defects tab) (openspec unify-defects-runs-look). It SHALL take props
`title`, `level`, `count`, `back` (`{ label, to }`, a `RouterLink`
reading "‹ label") and `live` (the one `TorLiveDot`), a slot `nav` and
a slot `actions` holding at most one `TorToolbarMore`. From 1024 up at
level 1 it SHALL render TWO rows, the master's form: the top row (`back`
and `nav` at the left, a spacer, the `TorLiveDot` and `actions` at the
right) and the title row beneath (the h1 with its count); an empty
`nav` SHALL render nothing, so a pane with no back link and no verb
leads with nothing. At level 2 it SHALL render the one title row.
Cases' Group by control is the `TorGroupLevels` primitive, so it SHALL
leave the pane head for the `TorFilterBar`'s `quick` slot at every tier
(reading "Group by: None" flat, "Group by: Package" in the package
tree; openspec unify-defects-runs-look, Q2, RULED by the owner's word of 2026-12-07),
and its "Show hidden" toggle SHALL stay on the top row in `actions`
(at the wide tiers beside the live dot; the one item of the top row's
`TorToolbarMore` at the compact tier). Defects' top row SHALL carry its
live dot, its refresh verb, zen, the keyboard help (not drawn under a coarse pointer, where `?` still opens it) and the one
`TorToolbarMore`, and SHALL lead with its Overview and Select verbs in
`nav` (openspec unify-defects-runs-anatomy; the report's Defects tab's
top row leads with its Select verb alone, openspec
unify-defects-runs-look); the h1 with its count
stays on the title row, at `size="xl"` (openspec unify-defects-runs-look,
Q1 (a), RULED by the owner's word of 2026-12-07). Below 1024 a level-1 header SHALL
render ONE wrapping row instead (openspec unify-defects-runs-anatomy,
Q3, PENDING THE OWNER'S WORD): the h1 first, then the top row's parts at
its right in their order (`back`, `nav`, the live dot, `actions`); a
part that does not fit wraps under the title right-aligned, as
`TorPageHeader`'s actions do; the count line renders under that row and
spans its width; the separate top row renders from 1024 up only. Level
2 is unchanged, and the report, Cases, Defects and the three compare
views move together through this one rule. The Settings family's topic
headings SHALL use level 2 (an h2 above the `TorSection` sub-sections).
The header SHALL take `meta` (the rows' text and task 2.B read count
and meta) and its `level` SHALL be required (a pane header has no
natural level); at level 2 a set live dot SHALL sit in the title row,
one row staying one (ruled at the first landing).

#### Scenario: The two rows across the Workspaces

- **WHEN** the report, Cases and Defects render their level-1 headers
  side by side after their lanes

- **THEN** each h1 sits at the same y under a top row holding the live
  dot and the controls; Cases' Group by control reads in its
  `TorFilterBar`'s `quick` slot and its "Show hidden" toggle on the top
  row; Defects' top row leads with its Overview and Select verbs and its
  count sits with the h1

#### Scenario: The size is the host's

- **WHEN** Defects passes `size="xl"` and a level-2 header passes it too

- **THEN** Defects' h1 computes `--tor-text-xl`/600 with the tight
  tracking on one line, the level-2 h2 still computes `--tor-text-md`,
  and a host passing no size renders as before

#### Scenario: An empty title

- **WHEN** a host passes `title=""` with a count

- **THEN** no h1 or h2 renders, the top row and the count line do, and
  the header's accessible tree holds no empty heading

#### Scenario: The back slot

- **WHEN** a compare mode renders its header with `back="{ label: 'Run
  report', to: … }"`

- **THEN** a link reading "‹ Run report" leads the header, and
  activating it lands on the run's report

#### Scenario: Level 2 is never larger

- **WHEN** a split renders a level-1 and a level-2 `TorPaneHeader`

- **THEN** both titles compute the same font size and weight unless
  level 1 passes `size="xl"` (then level 2 keeps the default and is the
  smaller), the level-2 element is an `h2`, and the level-2 header
  holds no `TorLiveDot` unless `live` is set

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

### Requirement: TorDetailHeader

`ui/TorDetailHeader.vue` SHALL render a detail's header: the back link
("‹ `<Parent page name>`", the plural for an entity list: "‹ Test cases",
"‹ Defects"), the title (h1 at the level-1 rule, h2 at
`--tor-text-md`/600 when `level` is 2), the entity id through
`TorEntityId` (`variant="chip"`, the full id in `title`) when `id`
and `kind` are given, a compact `TorStatusChip` inline after the title
when `status` is given (the lowercase palette word), and slots `meta`
(a `TorMetaLine`), `actions` (one primary, then `TorToolbarMore`) and
`tabs`.

#### Scenario: Case detail shows its id

- **WHEN** case detail renders with `kind="case"` and the case's id
- **THEN** the header shows `CASE-` plus the last 7 characters of the
  id in a chip whose `title` carries the full id, and no raw `fn:`
  hash or full name renders as the id line

#### Scenario: The chip is inline and lowercase

- **WHEN** a detail header renders `status="{ key: 'failed' }"`
- **THEN** a compact chip reading "failed" sits inline after the title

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

### Requirement: TorListRow

`ui/TorListRow.vue` SHALL be a slot container (`status`, `id`,
`title`, `meta`, `counts`, `actions`) with no fixed order and no fixed
line form: the host decides the order AND assigns each slot to a line
(one line or two, at every tier; the chapter names the binding). It
SHALL take props `selected` (the shared `.tor-row-on` band and the 2px
inset accent in `--tor-row-accent`), `href` (the row is the link; ids
inside are `action="none"`), `dense`, and `as` (`li` by default; `tr`
renders the slots as `td` cells). A List table's `as="tr"` row SHALL
read `--tor-row-height` on one line at 1024 and up, and below 1024 the
List table's body SHALL render as the two-line form (status, title and
meta on the first line; counts and chips on the second; hairline
separators; no horizontal scroll): this tier switch is the List
tables' only. A Workspace row (`as="li"`, the default) SHALL keep its
host's line form at every tier and SHALL NOT switch. No host file
SHALL set its rows' height by a rule of its own: L30's CSS arm
forbids redeclaring `--tor-row-height` and declaring `.tor-row-on`
outside `ui/`, anywhere in the reach (the arm is reach-wide; only the
structural arm reads the row files), and the two-line height is the primitive's, carried
as the chapter names (a floor of 36px, the Cases row's; a taller
two-line row through a primitive-owned variant named in the chapter,
the defect row's 52px and its 44px at 640 and below, the owner's ask
9, `RegistryRow.vue:577`, `:880`, never a `min-height` in the host
file, task 2.B's grep its gate). Its `meta` and `id` slots SHALL read
`--tor-text-min`. It SHALL state BOTH heights in its chapter so a
virtualized host passes the tier's value as `useVirtualList`'s
`estimate`: the one-line height (`--tor-row-height`: 34px at the root,
32px inside `.tor-type-v1`) and the two-line heights read from the
Workspace rows today (the Cases row, `min-height` 36px with a measured
pitch of 38px; the defect row, 52px above 640 and 44px at 640
and below).
The line mark SHALL be the `lines` recipe, one or two arrays of slot names in visual order, a slot left out following on line 1; the row SHALL carry `variant="tall"` (the defect row's 52px and its 44px at 640 and below, the chapter's variant), `separated` (the narrow List hairline), and under `as="tr"` a default slot for a table whose columns exceed the six names (ruled at the first landing).

#### Scenario: A defect row keeps its order

- **WHEN** `RegistryRow.vue` renders on `TorListRow` at 1440 and again
  at 390
- **THEN** the row reads the id chip first, then the state word, count
  and age, with the title on the second line, as its recorded ruling,
  on two lines at both widths (its line form is its host's)

#### Scenario: The narrow form

- **WHEN** a List body renders at 820 after its lane
- **THEN** the table has become two-line rows: each reads status, title
  and meta on the first line and the counts on the next, with a
  hairline between rows and no horizontal scrollbar on the table's
  container; the same table at 1440 reads one line at `--tor-row-height`

#### Scenario: A Workspace row never switches

- **WHEN** the Cases list and the registry render at 1440, 820 and 390
  after their lanes
- **THEN** their rows read two lines at every width (the name over the
  `fn:` line; the id line over the title), and no tier changes their
  line form

#### Scenario: A table keeps its rows

- **WHEN** a List renders its table at 1440 with `TorListRow as="tr"`
- **THEN** the table keeps its `<tr>` semantics (arrow-key
  navigation, the sortable headers) and its cells are the slot
  components

#### Scenario: A virtualized table keeps its window

- **WHEN** Test runs' virtualized table renders below 1024 after its
  lane
- **THEN** the same `useVirtualList` window drives a `<ul>` of
  two-line `TorListRow` rows at the narrow tier's `estimate`, the tier's
  body mounted alone, and the mounted row count stays near the
  viewport's (the list is never un-virtualized)

### Requirement: TorSection

`ui/TorSection.vue` SHALL render a section with one heading case: an
h3 at `--tor-text-sm`/600, sentence case, never uppercased in the
source. It SHALL take props `title`, `count` (a muted `.tor-nums`
badge after the label; `0` renders nothing) and `card` (false by
default: a card frame only where the section is a unit), and slots
`aside` (the action) and the body.

#### Scenario: The stray count retires

- **WHEN** `ResultDefectLinks.vue` renders its section through
  `TorSection` with no linked defects
- **THEN** the heading reads "Latest failure in ci-nightly#1" with no
  "0" after it

#### Scenario: No uppercase section heading

- **WHEN** case detail renders its sections after its lane
- **THEN** "Description" and "Runs" render as sentence-case `TorSection`
  headings, and no section heading carries `text-transform: uppercase`
  (the strip's "Last 3 runs" is a label inside Runs, in the licensed
  `.tor-eyebrow` form of L32)

### Requirement: Every filter renders inside its surface's TorFilterBar

Every filter SHALL render inside its surface's `TorFilterBar`. The app
top bar SHALL render no `TorFilter`, and the route meta key
`filterable` SHALL be retired. The removal and the Test runs
`TorFilterBar` SHALL land in one commit, so no commit shows two
filters or none.

#### Scenario: Test runs at 390

- **WHEN** Test runs renders at 390 after lane P
- **THEN** the top bar is one row on every page, and the filter is the
  first row under the Test runs header, bound to `?filter=` and
  `?saved=` as before

#### Scenario: No commit in between

- **WHEN** the history of lane P is read
- **THEN** one commit removes `App.vue`'s `TorFilter` and
  `meta.filterable` and mounts the `TorFilterBar` in
  `TestRunsView.vue`; its parent shows the top bar's filter and its
  child the page's, never both and never neither

### Requirement: List tables below 1024 render as TorListRow rows

Below 1024 the body of a List SHALL render as `TorListRow` rows
(status, title and meta on the first line; counts and chips on the
second; hairline separators; no horizontal scroll). A table with a
pinned identity column SHALL NOT render below 1024; `useStickyColumns`
and the edge fade SHALL be removed if no table keeps them. From 1024
the `testruns_view` preference SHALL choose table or cards as today. A
virtualized table SHALL keep its window below 1024 (the tier's row
height as `useVirtualList`'s `estimate`, never un-virtualized).

#### Scenario: Test runs at 390 after its lane

- **WHEN** Test runs renders at 390
- **THEN** the runs read as two-line rows with the verdict, the run
  name, the started time, the totals and the triage chips all visible
  without a sideways scroll, and no column is clipped at the edge

#### Scenario: The preference keeps applying from 1024

- **WHEN** the owner picked Cards and renders Test runs at 1440
- **THEN** the runs render as `TestRunCard` tiles as today, and at
  820 they render as `TorListRow` rows whatever the preference

#### Scenario: The sticky columns retire

- **WHEN** no List table keeps a pinned identity column
- **THEN** `web/src/composables/useStickyColumns.ts` and its edge fade
  are deleted, and `grep -r useStickyColumns web/src` finds nothing

### Requirement: The anatomy laws are scoped to migrated views

The laws L26 to L36 SHALL be registered in `web/tests/designLaw/laws.ts`
as `ANATOMY_LAW_IDS`, exported beside `LAW_IDS`; `LAW_IDS` SHALL stay
L1 to L25, so the shrink-only ratchet loop never iterates the anatomy
laws and the gate's SEED mode writes nothing for them. A separate
block SHALL scan them over the files listed in
`web/tests/designLaw/migratedViews.ts`: `MIGRATED_VIEWS` (the routed
view files on the anatomy, each entry with its `rows`, the files that
render its list rows, read by L30's structural arm only), `ANATOMY_EXEMPT` (the deliberate non-pages,
each with its reason) and `KEPT_FILES` (the files inside a zone that no
anatomy law reads, each with its reason: the Allure parity internals of
`report/**` by name, `report/ResultDefectsTab.vue`,
`report/RunOverviewView.vue`, and
`defects/compare/CompareFilterBar.vue`). `MIGRATED_VIEWS` SHALL only
grow: a lane SHALL add its views in the same commit that puts them on
the anatomy, and the gate SHALL fail when a path leaves the list. The
base SHALL be the branch the lanes land on (`@{u}` when set, else the
constant `origin/design-testorama-allure-architecture`, its reason
recorded beside it: `origin/main` sits at the Initial commit, where
the list does not exist), read by one `git show <base>:<path>` and
compared by a pure exported function, `missingSince(baseText,
workingText)`, unit-tested with injected lists. Where the base cannot
be read or the list is absent at it, the check SHALL print that it was
skipped, never green, and the closeout equality SHALL still hold. The
violator lists (`known/<slice>.json`) SHALL
carry no entry for L26 to L36, and the anatomy block SHALL assert zero
waivers (`waivedCountOf(law, reach) === 0`): a `design-law-ok L2x`
comment SHALL fail by construction. The reach of a law SHALL be the
migrated view's own file plus every `web/src/components/**` file its
zone's block in `zones.md` names, `ui/` excepted, minus `KEPT_FILES`.
Every law SHALL have a two-sided fixture test that pins its licensed
set. At closeout the gate SHALL assert that the `MIGRATED_VIEWS` paths
plus the `ANATOMY_EXEMPT` paths equal the set of page views (every
`web/src/views/*.vue` file plus every routed component outside
`views/`, derived from `web/src/router/routes.ts`'s imports rather
than named: today `components/dashboards/BoardWidgetView.vue`), each in
exactly one list; until then it SHALL print the missing views as the
change's open tasks.

#### Scenario: A view joins the list

- **WHEN** lane A1 lands Test runs on the anatomy and lane A1b lands
  Milestones
- **THEN** the same commits add `web/src/views/TestRunsView.vue` and
  `web/src/views/MilestonesView.vue` to `MIGRATED_VIEWS`, and the gate
  scans their zones' files under L26 to L36

#### Scenario: The list never shrinks

- **WHEN** a commit removes a path from `MIGRATED_VIEWS` without
  adding it back
- **THEN** the growth check, reading the base's list (`@{u}` where it
  holds the list: the first lane where it does is A1, whose gate runs
  this oracle first), fails naming the path (a rename is a removal and
  an addition in one commit, its reason in the message); where the
  list is absent at the base the check prints skipped, never green

#### Scenario: The comparison is pure

- **WHEN** P's unit test passes `missingSince` a base list and, in
  turn, a working list lacking one of its paths, one grown by a path,
  one equal to it and one renamed (a path gone, a path added)
- **THEN** the first names the path and the other three return
  nothing, with no git read involved

#### Scenario: The violator lists stay empty

- **WHEN** a migrated view violates L28
- **THEN** the gate fails naming the file and the law, no
  `known/<slice>.json` may list it, and a `design-law-ok L28` comment
  turns the zero-waiver assertion red

#### Scenario: The ratchet loop skips them

- **WHEN** the gate runs with every view still unmigrated and SEED
  mode is on
- **THEN** the L1 to L25 ratchet run is unaffected, the anatomy block
  scans only the listed views' reach, and no `known/<slice>.json`
  gains an L26 to L36 entry

#### Scenario: A kept file is never scanned

- **WHEN** DefectsView is listed and `components/defects/compare/CompareFilterBar.vue`
  renders a `TorFilter` outside a `TorFilterBar`
- **THEN** L28 does not flag it (the file is in `KEPT_FILES` with its
  reason), while `RegistryLane.vue` in the same zone is scanned

#### Scenario: The closeout

- **WHEN** task 5 asserts the list
- **THEN** `MIGRATED_VIEWS` plus `ANATOMY_EXEMPT` equals every file
  under `web/src/views/` plus every routed component `routes.ts`
  imports from outside `views/` (`BoardWidgetView.vue` today), each in
  exactly one list, the growth check is green against the base (`@{u}`
  when set, else the constant), and the gate's missing list is empty

### Requirement: Law L26, one header per migrated routed view

Every migrated routed view SHALL render exactly one of `TorPageHeader`,
`TorPaneHeader` level 1, `TorDetailHeader` level 1 or
`TorResourceState` as its page header. The scan SHALL count the header
tags at level 1 over the view's whole reach (the view file and its
zone's components), never the view file alone: the page h1 of a
Workspace may live in a zone component (`RegistryLane.vue`,
`CompareShell.vue`), and a level-2 header (`level="2"`) SHALL NOT
count.

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated view's reach renders a
  `TorPageHeader` and a second `TorDetailHeader` at level 1 (in the
  view or in a zone component)
- **THEN** `designSystemLaw.spec.ts` fails under L26 naming the file,
  and the unmodified tree passes

#### Scenario: A resource-state page passes

- **WHEN** `NotFoundView.vue` renders `TorResourceState` alone and is
  listed in `MIGRATED_VIEWS`
- **THEN** L26 passes

#### Scenario: A zone component's h1 counts

- **WHEN** `DefectsView.vue` is listed and its `RegistryLane.vue`
  renders the one `TorPaneHeader` level 1 while the overview renders a
  level-2 header
- **THEN** L26 counts exactly one and passes

### Requirement: Law L27, no hand page-title rule outside ui/

A page-title rule SHALL NOT be declared outside `web/src/components/ui/`
in the reach of a migrated view on an `h1` selector or a title-named
class (`.title*`, and any class ending in `-title`: `.ov-title`,
`.rl-title`, `.csh-title`, `.cv-title`): `font-size:
var(--tor-text-(xl|md))` together with `font-weight: 600` is the rule.
The bare `h2` SHALL NOT be in the grammar: Preferences' row-group
headings are `h2` at md/600 and are not page titles. The `.*-title`
arm matches three non-page titles, each named: `PreferencesView.vue`'s
`.rail-title` (the rail's copy of the page name, retired by lane F:
the h1 names the page), `MetricHistoryPanel.vue`'s `.plot-title` (an
h3, moved onto `TorSection` by lane C) and
`components/dashboards/DashboardRuntime.vue`'s `.focus-title` (the
single-widget focus mode's own title, a widget's name: licensed by
file in the fixture, since the rule is right for it and it is no
page's title). Five more rules the arm catches at `--tor-text-md`/600
SHALL each be retired by a named header swap, named in the design's
inventory (design 3, row L27): `RegistryLane.vue`'s `.rl-title` (lane
B), `CasesView.vue`'s `.title` and `CaseMetricsView.vue`'s `.cm-title`
(lane A2), `CompareShell.vue`'s `.csh-title` and
`TestRunCompareView.vue`'s `.cv-title` (lane D). Every lane with an
L27 finding SHALL carry a red-first oracle for it in its task (B, C,
D and E each gained one).

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated view keeps a `.title` rule at
  `--tor-text-xl`/600, or `CaseOverview.vue` keeps its `.ov-title` at
  `--tor-text-xl`/600
- **THEN** the gate fails under L27 naming the selector, and the
  primitive's own rule is never flagged

#### Scenario: A look-alike passes

- **WHEN** a migrated view declares `.title-note { font-size:
  var(--tor-text-sm); font-weight: 600 }`, and a Preferences section
  declares `h2 { font-size: var(--tor-text-md); font-weight: 600 }`
- **THEN** L27 passes

#### Scenario: A named non-page title passes

- **WHEN** `DashboardBoardView.vue` is listed and
  `DashboardRuntime.vue` keeps its `.focus-title` at md/600
- **THEN** L27 passes for that file by name, while
  `MetricHistoryPanel.vue`'s `.plot-title` fails until lane C moves it

### Requirement: Law L28, a TorFilter sits inside TorFilterBar

A `TorFilter` in the reach of a migrated view SHALL sit inside a
`TorFilterBar`. The licensed sites, by file, are the dashboards edit
surface's own pickers (`components/dashboards/DashboardSettingsPanel.vue`
and `WidgetConfigPanel.vue`: a panel's search and a widget picker on
`board-edit`, not a page's filter); the board's own filter
(`DashboardFilterBar.vue`) SHALL sit inside a `TorFilterBar` in both
view and edit mode. Kept files (`KEPT_FILES`) are outside the reach.

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated view mounts a `TorFilter`
  directly in its header row
- **THEN** the gate fails under L28 naming the file and line

#### Scenario: The edit surface's pickers pass

- **WHEN** `DashboardBoardView.vue` is listed and
  `DashboardSettingsPanel.vue` renders its `TorFilter` with no
  `TorFilterBar` ancestor
- **THEN** L28 passes for that file by name, and fails for
  `DashboardFilterBar.vue` the day its wrapper is removed

#### Scenario: The top bar is no exception

- **WHEN** `App.vue` is read after lane P
- **THEN** it renders no `TorFilter` and reads no `filterable` meta (a
  grep over the file finds neither), and L28's grammar carries no
  top-bar exception (the reach rule covers views and their zones'
  components; the shell's own removal is proven by the grep and by
  the Test runs cells)

### Requirement: Law L29, at most one TorFilter per TorFilterBar

A `TorFilterBar` in the reach of a migrated view SHALL hold at most one
`TorFilter`.

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated view fills a `TorFilterBar`'s
  `search` slot with two `TorFilter` elements
- **THEN** the gate fails under L29 naming the bar

#### Scenario: The one bar passes

- **WHEN** Defects renders one `TorFilter` with words and tokens in
  its `TorFilterBar`
- **THEN** L29 passes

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

### Requirement: Law L31, a TorDetailHeader passes its entity id

A `TorDetailHeader` whose subject has an entity id SHALL pass `id`
(and `kind`), in the reach of a migrated view, so `TorEntityId`
renders the short form with the full id in `title`.

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of case detail renders a `TorDetailHeader`
  with a title but no `id`
- **THEN** the gate fails under L31 naming the file

#### Scenario: The id renders

- **WHEN** case detail passes `id` and `kind="case"`
- **THEN** the header shows `CASE-887F608` with the full id in
  `title`, and L31 passes

### Requirement: Law L32, section headings are TorSection

Section headings in a migrated detail body SHALL be `TorSection`. No
`text-transform: uppercase` SHALL be declared outside
`web/src/components/ui/` in the reach, except on the licensed set the
fixture pins, by form or by file. By form: a `.tor-eyebrow` selector
(the one licensed uppercase style in `base.css`, not a section
heading), the strip's More menu's group headings (`DashboardTabs.vue`),
and a label at `--tor-text-2xs` or `--tor-text-xs` with
`--tor-tracking-caps` (the `settings/GlobalSettingsSection.vue` form;
the fixture SHALL key the form on size and tracking, never on the text
colour: a secondary label and a rule declaring no colour both pass).
A `th` or `[role=columnheader]` selector is licensed by NO form: in
capitals it SHALL fail, at that size and tracking too (a column head is
sentence case, openspec refine-shell-and-tables).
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

- **WHEN** a migrated view renders its sub-nav's group labels through
  `.tor-eyebrow`
- **THEN** L32 passes

#### Scenario: A capital column head fails

- **WHEN** a table declares `text-transform: uppercase` on its `th` or on
  `[role=columnheader]`, with or without `--tor-text-xs` and
  `--tor-tracking-caps`
- **THEN** the gate fails under L32 naming the selector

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

### Requirement: Law L33, at most one TorToolbarMore per header

A header SHALL hold at most one `TorToolbarMore`: `TorPageHeader`,
`TorPaneHeader` and `TorDetailHeader` in the reach of a migrated
view. No `TorToolbarMore` SHALL render as a sibling of a header in the
same title row (a second page menu).

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated view renders a
  `TorToolbarMore` beside its `TorPageHeader` in the header row
- **THEN** the gate fails under L33 naming the file

#### Scenario: The board after its lane

- **WHEN** the board renders its `TorPageHeader` with the title, the
  meta and the count, no `actions` slot (the one Edit is the strip's)
  and no `TorToolbarMore`
- **THEN** L33 passes, and the active tab's own menu (inside the
  strip) is not flagged

### Requirement: Law L34, the count line comes from the header's count prop

The count line of a migrated view SHALL come from its header's `count`
prop. A hand count line in the VIEW file's style blocks (a `.subtitle`,
`.page-subtitle` or `.page-count` class) SHALL be the violation. A
badge count (any `-count` class: `.tab-count`, `.rl-count`,
`.retry-count`) and a row's meta line are not count lines and SHALL
pass.

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated List's VIEW file keeps a
  `.subtitle` rule in its style block (the hand count line's rule,
  planted as a rule because the grammar reads style blocks)
- **THEN** the gate fails under L34 naming the selector

#### Scenario: A badge count passes

- **WHEN** a migrated view's zone declares `.tab-count { ... }` for its
  tabs' badges
- **THEN** L34 passes

#### Scenario: The count renders through the prop

- **WHEN** Milestones renders `count="{ n: 2, noun: 'milestone' }"`
  on its `TorPageHeader`
- **THEN** "2 milestones" renders under the title and L34 passes

### Requirement: Law L35, one TorEmptyState per pane root and no prose empty paragraph

At most one `TorEmptyState` SHALL RENDER per PANE ROOT in the reach of
a migrated view (the nearest ancestor carrying the pane's
`role="region"` or `role="group"`, or its `data-testid`, else the
file's root template; never counted per file: a split's two panes may
each hold one). The count SHALL be of rendered states: `TorEmptyState`
tags in mutually exclusive `v-if`, `v-else-if` or `v-else` branches
SHALL count once, so a pane whose states alternate on one root holds
one (`MetricHistoryPanel.vue`'s empty and no-points states under one
`data-testid` root pass, as `DualReport.vue`'s two panes do under four).
No prose empty paragraph SHALL stand as a pane's empty state: a `<p>`
that carries a `class` attribute naming empty, none or nothing (read
by its tag and its `class` attribute, wherever the attribute sits; a
`<p>` with no `class` attribute at all is not read) SHALL be the
violation in two readings and no others. By file: in the row files the
view's `MIGRATED_VIEWS` entry names (`rows`; the five Lists name their
own view file). By sole content: anywhere in the reach, when the `<p>`
is the pane root's only child element in the template source (a
sibling `<template v-if>` or `<section v-for>` that renders nothing
counts as a child element: `ChangeList.vue`'s empty paragraph beside
its list is no sole content). A view file that is not a row file is
read by the second reading only. The scan SHALL NOT read a `<p>` that
carries `aria-busy` (a loading line) or that sits inside a popover, a
sheet or a dialog. The sites each lane retires, and the sites that
stay out of the arm (thirty-one in the reach today, eight of them the
report's own `.rp-none` notes), are named in the design (design 3,
row L35).

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated registry keeps its "Nothing
  here yet" paragraph in `RegistryLane.vue` (a named row file), or
  `defects/tabs/LinksTab.vue` keeps its "No links yet" paragraph as
  the `links-empty` root's only child
- **THEN** the gate fails under L35 naming the file

#### Scenario: A look-alike passes

- **WHEN** a listed zone keeps `UnassignedRunsLane.vue`'s "No
  unassigned runs" paragraph beside the lane's hint, skeleton and
  error state, `DefectComparePicker.vue`'s loading paragraph carrying
  `aria-busy`, `DashboardTabs.vue`'s paragraph inside the More popover,
  `ChangeList.vue`'s empty paragraph beside the `<section v-for>` that
  renders nothing when the list is empty, and the report's eight
  `.rp-none` section notes beside their siblings
- **THEN** L35 passes for all of them (no named row file, never a pane
  root's only child element in the source, `aria-busy`, or inside a
  popover), while the same paragraph in a named row file fails
  
#### Scenario: The registry's empty state after its lane

- **WHEN** the registry list renders empty with nothing selected
- **THEN** the list pane shows one `TorEmptyState` ("No defects yet")
  and the overview pane its own, and L35 passes

#### Scenario: Two panes pass

- **WHEN** `report/compare/DualReport.vue` in a listed zone renders one
  `TorEmptyState` per side
- **THEN** L35 counts one per pane root and passes

#### Scenario: A pane's alternating states pass

- **WHEN** `MetricHistoryPanel.vue` in a listed zone renders a
  `TorEmptyState` on its root's own `v-if` chain (`:336`) and another
  inside the root's `v-else` branch (`:435`), the two states never
  rendered together
- **THEN** L35 counts the exclusive branches once, reads one state per
  pane root and passes, and a planted second `TorEmptyState` in the
  same branch (both rendered at once) fails naming the file

### Requirement: Law L36, the status word's case

A status word SHALL follow its anatomy. Allure's capitalized word
SHALL be used in a counts row or stats label (`TorStatusCounts`,
`TorStatusCount`) and in the report's result-status line. The
lowercase word from the one status palette SHALL be used in any other
chip, label or row, including the report overview's verdict pill and
the compare views' status chips; `TorStatusChip` owns it (it maps
whatever it receives to the palette's word, pinned by one component
test). A quick filter is a button label, sentence case, and is not a
status word. A status SHALL be capitalized only at the two named
parity sites (`web/src/components/ui/TorStatusCount.vue` and the
TrStatus label of `web/src/components/report/ComposedResultDetail.vue`),
enforced as a law: any `text-transform: capitalize` in the reach of a
migrated view, outside the two named files and outside
`web/src/components/ui/`, SHALL be the violation (the scan cannot tell
a status selector, so its grammar is the property alone), except the
one licensed non-status site by file:
`settings/ImportPreviewDialog.vue`'s `.plane-chip` (a plane's name).
The scan SHALL have no JavaScript arm (a capitalizing call cannot tell
a status from a category label, a sentence-case title or an id).

#### Scenario: A planted violation fails red

- **WHEN** a scratch copy of a migrated view declares
  `.ov-verdict { text-transform: capitalize }`
- **THEN** the gate fails under L36 naming the file and selector

#### Scenario: The capsules keep Allure's word

- **WHEN** a migrated List renders its `TorStatusCounts`
- **THEN** the capsules read "Failed 4", "Passed 16" and L36 passes

#### Scenario: The chips read lowercase

- **WHEN** the report overview's verdict pill and the compare views'
  status chips render after their lanes, and `TorStatusChip` receives
  `status="Failed"`
- **THEN** they read "failed", "passed" and "broken" in the palette's
  lowercase word, and the chip's one component test passes

### Requirement: The UI copy of the anatomy

UI copy SHALL write "test run(s)" and "test case(s)" in two words in
sentence case; `testrun` and `testcase` SHALL stay the code and URL
vocabulary. The count line SHALL read the total first, then the
breakdown ("4 defects · 2 open · 2 suggested"), except the registry's
count line, which reads its total and the reference's facts alone
("4 defects", "4 defects · in 2 groups"): its lane breakdown reads in
its status chips, which are it (openspec unify-defects-runs-look).
"Show hidden" and "Show archived" SHALL be sentence case and one toggle
shape (`aria-pressed`). The grouping control SHALL read "Group
by: None".
Quick filters SHALL be button labels in sentence case ("Flaky",
"Muted"; the report's words where the concept is shared: "Failures"),
never lowercase status words. The back link SHALL read "‹ `<Parent page
name>`" (the plural for an entity list: "‹ Test runs", "‹ Test cases";
the page's own name otherwise). The more menu SHALL be the one "⋮"
through `TorToolbarMore`. The compare page's title SHALL be "Compare"
with the mode as a tab. The five em dashes (the audit's three:
`CaseDetailView`'s "Unhide" note, the Storage subtitle, the Preferences
topic sentence; and the two StorageView sites the spec review found,
the refresh error template at `:129` and the as-of stamp's `:title` at
`:157`) SHALL become a colon or a full stop.

#### Scenario: The empty titles

- **WHEN** Test runs, Cases and Defects render their empty states after
  their lanes
- **THEN** the titles read "No test runs yet", "No test cases yet" and
  "No defects yet"

#### Scenario: The hidden toggle

- **WHEN** Test runs and Milestones render their hidden toggles after
  their lanes
- **THEN** both read "Show hidden" and "Show archived" in sentence
  case as `aria-pressed` toggles

#### Scenario: No em dash in the touched copy

- **WHEN** the three files are read after their lanes
- **THEN** a grep for the em dash (U+2014) over the `<template>` blocks
  and the string literals of `CaseDetailView.vue`, `StorageView.vue`
  and `PreferencesView.vue`, with the comment lines removed, finds
  nothing (the whole-file counts are about 35, 10 and 6 today, all but
  the five in comments)

### Requirement: The route name dashboard stays, with its comment

The route name `dashboard` and the file `DashboardView.vue` SHALL stay
unchanged in this change. A comment at `web/src/router/routes.ts:92`
SHALL state that the route is the Projects overview (an internal name
kept for history's sake, invisible to users).

#### Scenario: The comment

- **WHEN** `routes.ts` is read after lane P
- **THEN** the record at line 92 carries a comment naming the Projects
  overview, and no other file changed for the name

### Requirement: The deliberately not unified surfaces

The report's internals SHALL NOT be brought onto the anatomy in this
change (the tree rows, the status letters, the `.tor-type-v1` sizes,
`ComposedResultDetail`); neither SHALL the `CompareFilterBar`,
`report-compare`, `login`, `not-found`'s `TorResourceState` grammar,
the styleguide, the bare mounts, the resolvers (`landing`,
`project-home`, `project-space-redirect`, `report-legacy`: a redirect
and nothing else), the dashboards shell,
`board-widget`, the compare modes' `PairHeader` nor the dashboards edit
surface's two pickers (`DashboardSettingsPanel.vue`, `WidgetConfigPanel.vue`,
L28's licensed sites). Each SHALL be listed in `ANATOMY_EXEMPT`, in
`KEPT_FILES`, or among a law's named licensed sites, each with its
reason, never silently. The dashboards shell's `''` child
(`DashboardsLanding.vue`, route `dashboards`) is NOT a resolver and
SHALL be on the anatomy: it replaces onto the board only when the
project has one; with none and with test runs in the project it is the
read-only default board under `TorPageHeader` (web-ui-dashboards, "A
project with test runs and no board opens on a read-only default
board"), and with neither it is the zero-row List, which lane C
SHALL migrate (`TorPageHeader` with the title and the count "0
dashboards", the template picker as the body: design 9).

#### Scenario: The exemption list names every non-page

- **WHEN** the closeout reads `ANATOMY_EXEMPT`
- **THEN** every entry carries a reason, and no product page is in it
  (if lane E dropped out, `TestRunReportView.vue` is there with the
  pixel-gate reason, recorded in the archive notes)

#### Scenario: The zero-board landing is a page

- **WHEN** a project has no board and no test run and route `dashboards` renders
  after lane C
- **THEN** the page shows `TorPageHeader` ("Dashboards", "0
dashboards"), the template picker as the body under one
  `TorEmptyState`, and no hand page-title rule; `DashboardsLanding.vue`
  is in `MIGRATED_VIEWS` and in no exemption list

### Requirement: The report head carries the run id on its sub row at an unchanged height

The report view (`TestRunReportView.vue`) SHALL render the run's id on
the head's sub row (the row under the h1 holding the verdict chip, the
lifecycle item and the milestone control), as the row's LAST item,
through `TorEntityId` with `kind="run"` in its text form: the prefix
`RUN-` plus the last seven characters of the run id, the full id in
its `title`, on ONE line. The id SHALL NOT be shortened, front-cut or
stripped of its prefix, and the h1 SHALL stay the run's name. The
owner's words of 2026-12-04, verbatim, in order: "58px", then
"Then use 88".

The sub row's lifecycle item SHALL render "live now" with its live dot
for a live run, "closed" for a closed run and NOTHING for a finished
run; "finished by <reason>" for a non-explicit finish and the hidden
tag SHALL render as before. Dropping the resting word "finished" is
the measured source of the id's room (52 px freed at every width
against the 30 px missing at 1440 and the 6 at 390); the type size and
the id's form SHALL NOT be the source.

The id SHALL add no height: the head of the parity run `ci-nightly#1`
SHALL be no taller than 125 px at 1440 and 1024, 110 at 820 and 132 at
390 (openspec improve-run-view: the fact line on one line). The id SHALL
NOT push the sub row onto a second line: the milestone control's name in
its compact form SHALL yield width, ellipsized, its full name in the
control's title, before the row wraps. Only a row whose name cannot
yield enough (a non-explicit finish reason or the hidden tag beside a
short name) MAY carry the id, whole, on the row's second line.

#### Scenario: The parity run's sub row at 1440

- **WHEN** the report of `ci-nightly#1` (failed, finished explicitly,
  milestone "Release 1.3" assigned manually) renders at 1440
- **THEN** the sub row reads the "failed" chip, the milestone control
  and `RUN-` plus the last seven characters of the run id on one line,
  with no "finished" word; the id's `title` is the full run id; and
  the head is at most 125 px tall

#### Scenario: The parity run's sub row at 390

- **WHEN** the same report renders at 390
- **THEN** the sub row holds the same three items on one line and the
  head is at most 132 px tall

#### Scenario: The id never breaks

- **WHEN** any report renders its sub row at 1440, 820 or 390
- **THEN** the id's prefix and tail share one line box, and the id is
  never split across lines

#### Scenario: The lifecycle words that stay

- **WHEN** the report renders a live run, a closed run and a run
  finished by timeout
- **THEN** the sub row reads "live now" with its dot, "closed", and
  "finished by timeout" once, respectively, and a hidden run under
  `?show=hidden` reads its hidden tag as before

#### Scenario: The head does not grow

- **WHEN** the parity run's report renders in both themes at 1440, 1024,
  820 and 390
- **THEN** the head is no taller than 125, 125, 110 and 132 px

#### Scenario: A medium milestone name does not cost a line

- **WHEN** a finished run with a manual milestone whose name renders
  about 100 px at 1440 (about 130 px at 390) renders its report
- **THEN** the sub row holds the chip, the control with its name
  ellipsized and its full name in the title, and the id on one line,
  and the head's height equals its height before this change

#### Scenario: The prefix is not optional

- **WHEN** the id renders as the seven-character tail alone, or as a
  hand-built `RUN-` string outside `lib/entityId`
- **THEN** the report's id pin fails, and a hand-built string fails
  law L1

### Requirement: The report is a migrated view under the anatomy laws

`TestRunReportView.vue` SHALL leave `ANATOMY_EXEMPT` and be listed in
`MIGRATED_VIEWS` (with no row files) in the same commit that puts it
on the anatomy: its pane head on `TorPaneHeader` level 1 in two rows
(the top row: the back verb and, where it renders, the Overview verb in
`nav`; the live dot where it renders, the fullscreen control and the more menu in `actions`; the title
row: the run's h1, followed by the sub row and the fact line as the
one block the scroll fold returns), its filter bar on `TorFilterBar`,
and the verdict pill and the defect chips reading their status word
in lowercase. The laws L26 to L36 SHALL read it with zero waivers;
`KEPT_FILES` SHALL stay as it is. The host copies of rules the
primitives lack SHALL each name zone P as their removal owner.

#### Scenario: Listed once

- **WHEN** the anatomy block of `designSystemLaw.spec.ts` runs after
  this change
- **THEN** `TestRunReportView.vue` is in `MIGRATED_VIEWS`, not in
  `ANATOMY_EXEMPT`, and L26 to L36 pass on it

#### Scenario: The exemption cannot come back silently

- **WHEN** the report is moved back into `ANATOMY_EXEMPT`
- **THEN** the gate fails: `MIGRATED_VIEWS` shrank against its base

#### Scenario: The overview carries no second title

- **WHEN** the report's overview pane renders
- **THEN** it holds neither the run's name nor a verdict pill (openspec
  improve-run-view: the vendored report carries one title, and so does
  ours)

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

### Requirement: The visual baselines mask the build stamp

`SHARED_MASKS` (`web/tests/visual/helpers.ts`) SHALL carry the nav's
build line (`[data-testid="nav-info-text"]`) and Settings' UI build
stamp (`[data-testid="about-ui-build"]`): both read the build's sha
and time, which change with every build, so a baseline that shows them
differs on every rebuild (on the tree before this change the runs cells
were 1,857 and 1,863 pixels red by the stamp alone, over the suite's
1,296-pixel threshold). The mask SHALL name the testids the source
renders (`NavInfoItem.vue`, `SettingsView.vue`). The mask is Playwright's
pink box: it differs from the stamp text a baseline carries, so every
keyViews cell that shows the rail SHALL be refreshed with this change.

#### Scenario: The cells refresh with the mask, by the measured recipe

- **WHEN** the visual suite's keyViews cells run on the tree before
  this change without the masks, then with the masks alone
- **THEN** every cell's differing pixel count grows by one constant, the
  stamp's masked box (about 7,500 pixels), and the cells already red
  before the masks (eight of twelve, the report cells among them) stay
  red by their own drift

#### Scenario: The twelve baselines refresh and read green

- **WHEN** the twelve keyViews baselines are refreshed on the tree with
  this change and the cells run again
- **THEN** the twelve pass, and the cells differ from the tree before
  this change by the mask alone (the same counts with the masks on
  either tree)

#### Scenario: The masks name what the source renders

- **WHEN** either testid leaves the source or the shared list
- **THEN** the masks pin fails

### Requirement: The compact milestone frame is a token

The milestone control's compact form SHALL take its flex basis from
design-system tokens, never from a measured pixel literal declared in
the component (`MilestoneCombobox.vue` under `compact`, the report
head's sub row). Two Layer-3 component tokens SHALL be declared in
`styles/tokens.css` beside the filter geometry and named in
DESIGN.md's layer-3 chapter: `--tor-milestone-badge-w`, the source
badge's fixed inline size (border-box; the wider of the words "manual"
and "source" measured in both themes and on both type scales the
control renders at, the report's parity scale and the app scale, rounded
UP to a whole pixel),
and `--tor-milestone-compact-frame`, the frame around the name,
composed with `calc()` from the ladders alone: two 1 px borders, two
`--tor-space-2` paddings, two `--tor-icon-xs` glyphs (the tag and the
caret) and three `--tor-space-1-5` gaps, plus the badge token. The
badge element SHALL be exactly the badge token's width (centred), the
trigger's gap and inline padding SHALL read those same tokens, and the
name floor (`--mst-compact-floor`) SHALL stay the component's own. The
row-fit law SHALL hold for every verdict word: at 1440 the widest
verdict chip (78 px), the sub row's gaps (16), the run id (80), the
frame and the floor SHALL fit the sub row's 342 px.

#### Scenario: The frame resolves from the tokens

- **WHEN** the compact frame's pin reads the component's CSS and
  `tokens.css`
- **THEN** it resolves the frame through the token's `calc()` terms
  from their own declarations, and the component declares no pixel
  literal for the frame

#### Scenario: The badge is the token's width

- **WHEN** the compact form, or the unassigned lane's control, renders
  a manual and a source badge in either theme
- **THEN** the badge's box is `--tor-milestone-badge-w` wide and its
  word is centred, and the component's badge rule reads that token

#### Scenario: The row fits for every verdict word

- **WHEN** the frame token and the floor are read together with the
  widest chip, the gaps and the id
- **THEN** their sum is at or under 342, and the run id stays on one
  line at 1440 and at 390 for every verdict word

#### Scenario: A wider badge token reds the fit

- **WHEN** the badge token is widened beyond its row's room
- **THEN** the row-fit pin fails

### Requirement: The ratchet's known lists are empty and the audit-cluster-2 debt is closed

Every known list of every slice SHALL be empty
(`web/tests/designLaw/known/*.json`), and the design-law gate's
closeout block SHALL pin that emptiness with NO recorded-debt
allowance: the audit-cluster-2 record (`AUDIT_CLUSTER2_DEBT`, the 17
L21/L22 entries of S4, S5, S6 and S6b) SHALL be deleted with its
comment and its exactness test. No new waiver SHALL be added for any
of the 17 entries, and no waiver SHALL stand: S6b's L4 waiver (the
filter bar's anchored overlays keeping a local outside-pointerdown
listener while their panels stayed in-root) SHALL be retired, its
record gone from the slice file and the closeout block pinning an empty
waiver list on every slice (it retired with `fix-run-view-filter-card-clipped`,
whose routing of the filter card through `ui/TorPopover` gave the panels
the engine's one outside listener).

The 17 entries' dispositions SHALL be these. THIRTEEN are real
findings (muted text on a fill) and are fixed at their sites by
stepping the text to `--color-text-secondary`:
`ResultDefectLinks.vue` (`.rdl-meta`, on the active candidate's
fill), `SignatureTab.vue` (`.split-sub`), `CaseDescriptionCard.vue`
(`.lkind` inside `.lchip`), `TestRunsView.vue` (`.live-pill.paused`),
`ComposedResultDetail.vue` (`.tag-chip.more-chip`), `RunSwitcher.vue`
(`.rs-search`), `StepRows.vue` (`.shared-note`),
`BoardBareHeader.vue` (`.bchip.pinned`), `DashboardFilterBar.vue`
(`.chip.pinned`), `DashboardTabs.vue` (`.dsheet-note` and
`.more-trigger .tor-nums`), `TorFilter.vue` and `TorFilterLane.vue`
(`.tok.value.emptyword` and `.tok-op` in each), and
`TorFilterPicker.vue` (`.tfp-navchip.dim`). FOUR are misreads of the
scanner, each resolved without a waiver: `CustomRuleControls.vue`'s
`.crc-segbtn.na` is a disabled state (every `.na` button is disabled)
whose selector SHALL spell `:disabled`, the grammar's own exemption;
`CaseDescriptionCard.vue`'s `.dstate` is a misread SITE inside a real
entry (the pinned state's rule sets its own colour and wins on the
filled element); `torMarkdown.css`'s `.tor-md-imagelink::before` draws
a decorative glyph, not text; and the two `.tok-xbtn` rules' `font:
inherit` is a dead reset on an icon-only button and SHALL drop.

The law's grammar SHALL carry two narrow lines, each with its fixture
pair in `designSystemLaw.fixtures.spec.ts` (the exempt shape clean,
the near shape flagged):

- G1 (L21, the template arm): a muted rule's element is not "inside
  a fill" through a fill rule that sits ON that same element, carries
  the muted rule's primary class plus at least one more class in its
  last compound, and declares its own non-muted `color`; the exemption
  SHALL NOT apply when any other rule of the file declares muted text
  on that same compound (a later or more specific rule would win), nor
  through a fill rule with no colour of its own, nor through a fill
  rule on an ancestor; it SHALL hold only when EVERY placement of the
  muted class under a fill comes through such a same-element rule (one
  placement under an ancestor's fill, or under a same-element rule with
  no colour, keeps the hit).
- G2 (L22): a `::before` or `::after` block whose `content` is a
  quoted string carrying no letter and no digit (any script's letters
  and numbers count) draws a glyph, not text, and is outside the text
  law; a pseudo-element whose content carries a letter or a digit
  still flags.

The law's grammar SHALL ALSO carry the four narrow lines of the template
arm's reading (fix-l21-scanner-class-fills), each with its fixture pair
in `designSystemLaw.fixtures.spec.ts` (the exempt shape clean, the near
shape flagged):

- G3 (L21, the template arm reads bound classes): an element's classes
  are its static `class` tokens UNION the tokens its `:class` or
  `v-bind:class` binding states literally: an object literal's keys
  (bare, quoted or shorthand) and the plain string literals standing as
  an array's elements, a conditional's branches or a concatenation's
  operands. A computed key, a bare name, a member or call expression and
  a template literal that interpolates SHALL each state nothing, and a
  literal inside an object literal's value SHALL never be a class. A
  bound token is a class the element carries at times, and the arm SHALL
  read it as present.
- G4 (L21, the fill rules): a conditional pseudo-class (`:hover`,
  `:focus`, `:focus-within`, `:active`, `:visited`) SHALL exclude the
  comma part it sits in alone; the other parts of the same rule stay fill
  rules at rest.
- G5 (L21, the template arm's step-up line): a muted rule whose every
  comma part is compounds of classes alone SHALL NOT be "inside a fill"
  through an ancestor's fill rule when, for every part, the file
  declares a step-up rule (at rest in the part read, declaring a colour
  of its own that is neither the muted token nor `inherit`, on a comma
  part of exactly two class-only compounds: the first the class set of
  the fill rule's last compound, the second the class set of the muted
  part's last compound, counting more classes than the muted part); and
  no other muted rule of the file SHALL hold a contender's part (a comma
  part whose non-last compounds carry every class of the fill rule's
  last compound and whose last compound carries every class of the
  muted part's last compound) and no muted rule of the file an id. The
  exemption SHALL need every placement (a second filled state or another
  filled ancestor without its step-up keeps the hit), and anything the
  line cannot read SHALL keep the hit.
- G6 (the reader): a style comment SHALL be blanked, never cut, and a
  rule's line SHALL be its selector's first character, for L21 and L22
  alike: a violation names the file's own line, and a waiver is read at
  the rule's line or the one above it.

The law's transient list is the grammar's conditional pseudo-classes
(`:hover`, `:focus`, `:focus-within`, `:active`, `:visited`): a fill they
toggle is not a fill at rest, and the arm does not read it. The hover and
the keyboard-focus parts of the stepped sites were RULED IN beside the
arm (the master, 2026-12-09), each step-up rule carrying its own comma
parts for them. DRAG-OVER JOINS THAT LIST as hover's sibling (a pointer
state a reader passes through; the master's ruling, 2026-12-10,
fix-markdown-editor-drag-fill-words), and its words are stepped the same
way. Where a CLASS toggles it (`TorMarkdownEditor.vue`'s `.dragging` on
the markdown editor's root, set on `dragover`, cleared on `dragleave`
and `drop`), the arm reads the fill as one at rest (a bound token is a
class the element carries at times), and the arm's own list SHALL stay
the pseudo-classes' (no class joins it); the four muted words on that
fill (`.tme-preview-empty`,
`.tme-bytes`, `.tme-hint`, `.tme-note`) SHALL read
`--color-text-secondary` through the step-up's shape (the fill's
compound, then the word's: `.tme.dragging .tme-note` and its three
fellows) and `--color-text-muted` at rest. THE ACTIVE MODE PILL's LABEL
on that same fill (`.tme-mode-btn.on`: the nav active ink over its
band, over the segment control's wash, over the drag wash) SHALL read
`--color-text-primary` through the same step-up shape
(`.tme.dragging .tme-mode-btn.on`; fix-contrast-sites-3: the nav
active ink read 4.49:1 light and 4.47:1 dark on the painted drag
stack, under AA; the primary tier reads 8.91:1 light and 6.87:1 dark)
and the nav active ink at rest (5.55:1 light, 5.14:1 dark).

THE LAW's GRAMMAR SHALL ALSO CARRY ONE LINE OF THE FILE's OWN SHAPE (G7
being the queued cross-file arm's letter):
- G8 (the style blocks; a law of its own in the ratchet loop, the next
  free id, its known lists empty by construction): every rule of a `.vue`
  file under `web/src` SHALL stand inside a `<style>` block. The scan SHALL
  read each file's top level: a block opens at a top-level `<template`,
  `<script`, `<style` or custom block and closes at its matching closing
  tag; a comment is not text (HTML `<!-- -->` or block `/* */`: three
  files under `web/src` open with a block comment before their first
  block); any other non-whitespace text outside
  every block is a violation (a selector, a declaration or a stray brace),
  named by the file and the text's first line; a `</style>` with no style
  block open, a `<style` opened inside an open style block and a style block left
  open at the end of the file are violations each. The remedy is the move
  (the rule inside a style block, its values unchanged): the SFC compiler
  drops top-level text in silence, so a rule outside a block never reaches
  the built CSS and no style reader that reads the blocks sees it.

THE LAW's GRAMMAR SHALL ALSO CARRY TWO LINES OF THE TEMPLATE ARM'S OWN
READING (fix-contrast-gate-mechanics; G7, the letter once queued behind
G8's, lands here):
- G7 (L21, the cross-file arm): a component mounted in a `.vue`'s
  template SHALL carry, on the root its template renders, that
  component's own muted root rule. A mount's tag SHALL resolve to a
  component's file by the parent's own import of that name (a default
  or a named import; PascalCase and kebab-case are one comparison key);
  a tag the parent does not import states nothing. A component's ROOT
  BRANCHES are its template's first top-level element and every
  top-level element continuing its conditional chain (`v-else-if`,
  `v-else`); a branch's root is the branch's element when it carries a
  static class and else the first element along its first-child chain
  that does, the chain running only through a built-in wrapper
  (`template`, `Transition`, `TransitionGroup`, `Teleport`, `Suspense`,
  `KeepAlive`, `component`, `slot`) or another component's mount, never
  through a plain element; its ROOT CLASSES are the static classes
  every root branch carries. A MUTED ROOT RULE is a rule of the
  component's style declaring `--color-text-muted` whose every comma
  part is one class-only compound of its root classes, not waived, not
  disabled, declaring no `background` of its own, and carried by a root
  branch that bears words (the per-file words test on the child's
  template: text or a mustache; an icon-only root states nothing). The
  arm SHALL read the rule under the mount's placements as the per-file
  arm reads them; a placement on the mount's own element is withdrawn
  by G1 as it stands, one under an ancestor's fill by G5's line, read
  per comma part of the rule in the PARENT's file (that part's last
  compound the step-up's second), with no contender among the parent's
  muted rules, no muted rule of the parent an id, and no other muted
  rule of the child that can sit on that root (every comma part a
  class-only compound of its root or branch classes) carrying at least
  as many classes as the step-up's two compounds. A violation SHALL name the parent's file
  and the mount's line, its remedy the step-up in the fill's own file
  or the child's root carrying its ink: never a list and never a
  waiver. The arm reads fills at rest alone (the transient list): a
  hover-only fill yields no placement and needs no step-up. NOT READ,
  each a limit: a muted rule on a class only some root branches carry;
  the child's muted rules on descendants and icon-only roots; a rule
  declaring its own background; a component whose root branches share
  no class; a fill of a grandparent.
- THE MUTED RULE's KEY (L21): a muted rule whose every comma part is
  class-only compounds joined by the descendant combinator SHALL read
  the placements of the words-bearing elements carrying every class of
  a part's last compound, their ancestors carrying in order the classes
  of that part's earlier compounds, every part read; and each placement
  SHALL be withdrawn only by the line read against the part that found
  it: G1 as it stands for a placement on the element's own fill rule
  (the fill rule's last compound carrying the part's last compound's
  first class plus at least one more, and painting its own colour),
  G5's for one under an ancestor's fill (never the rule's last part
  alone, never every part at once). A rule with a part that is not
  class-only keeps the landed reading: the first class token of the
  rule's last part's last compound.
- THE OWN BACKGROUND (L21, fix-compare-shell-contrast; the cut item 7a
  lifted after `.cmv-setbase` steps): a muted block's own `background`
  or `background-color` (the last such declaration in the block, ending
  on a semicolon or on the block's close) SHALL withdraw a placement
  under a fill ancestor — in the compound-descendant arm (arm 2) and
  the template arm (arm 3) alike — ONLY when the declared value is a
  surface: one `var(--color-bg-…)` token, or an opaque colour literal
  (a 3- or 6-digit hex, or a named CSS colour that is no keyword: never
  `none`, `transparent`, `inherit`, `initial`, `unset`, `revert`,
  `revert-layer`, `currentcolor`). `none`, `transparent`, the keywords,
  an alpha literal (a 4- or 8-digit hex), a function (a gradient,
  `color-mix()`, `rgb()`, `oklch()`), a multi-token shorthand and any
  other token SHALL keep the ancestor placement: the ancestor's fill is
  the ground, whatever the wash, and only a G5 step-up withdraws it. A
  placement on the muted element's OWN element through its own fill
  rule is withdrawn by any own `background` or `background-color` as
  before (the same-element order stays a limit; G7's child-root
  own-background check keeps its pinned limit).

#### Scenario: Every known list is empty

- **WHEN** the closeout block runs over the twelve slice files
- **THEN** each known list is empty, no waiver stands on any slice
  (S6b's L4 retired with the filter card's routing), and no allowance
  names a recorded debt

#### Scenario: The filter bar's outside listener stays retired

- **WHEN** the L4 scan reads `TorFilter.vue` after the filter card rides
  the popover engine, and the closeout block reads the S6b slice file

- **THEN** the file adds no document or window `click`, `pointerdown`,
  `mousedown` or `touchstart` listener and the S6b slice carries no
  waiver; with the component's own outside listener put back the L4
  ratchet fails naming the file, and with its waiver record put back
  the closeout block fails on the waiver list

#### Scenario: A real site put back to muted reds the gate

- **WHEN** any of the sixteen real rules declares `--color-text-muted`
  again
- **THEN** the L21 scan fails naming that file, with no list to land
  on

#### Scenario: The disabled segment button passes

- **WHEN** `CustomRuleControls.vue` spells its not-applicable segment
  button `.crc-segbtn.na:disabled`
- **THEN** L21 passes the file, and the same elements render the same
  pixels

#### Scenario: A state chip with its own colour passes, a child under it still flags

- **WHEN** a file declares a muted base rule and, on the same element,
  a state rule that paints a fill and sets its own colour (the
  `.dstate` and `.dstate.pinned` pair)
- **THEN** L21 passes the base rule; the fixture's near shape, a muted
  child rule under the same filled element, still flags, and so does
  a second muted rule on the state rule's own compound, and so does
  the muted class itself when the same template also renders it bare
  under another filled element (the third near shape)

#### Scenario: A decorative pseudo-element glyph passes, a word still flags

- **WHEN** a stylesheet's `::before` block sets `content` to a
  letterless, digitless quoted string with a font size and an opacity
- **THEN** L22 passes it, and a pseudo-element whose content carries a
  word still flags

#### Scenario: An icon-only button passes once its dead font reset drops

- **WHEN** the `.tok-xbtn` rules of `TorFilter.vue` and
  `TorFilterLane.vue` no longer declare `font: inherit`
- **THEN** L22 passes both files, and a `font: inherit` put back on
  either reds the gate naming it

#### Scenario: The drag-over fill steps its four words

- **WHEN** a file is dragged over the markdown editor's root with the
  pointer, in either theme, and the root carries the `dragging` class
- **THEN** the preview's empty word, the held-bytes line, the markdown
  hint and the over-cap notice read `--color-text-secondary`
  (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)` light), and
  `--color-text-muted` again on `dragleave` and on `drop` (at rest
  7.72:1 dark and 5.75:1 light on the editor's primary surface); the
  three on the fill measure at least 4.5:1 in both themes on the painted
  drag composite (8.37:1 dark and 6.01:1 light, where the muted tier
  read 6.74:1 and 4.47:1), and the preview's empty word on its pane's
  own surface (10.21:1 and 6.97:1)
- **AND** the editor's spec reads each step-up naming the token and
  each plain rule keeping the muted one; with a step-up part dropped,
  its token swapped for a literal, a plain rule stepped wholesale or a
  step-up respelled with an intermediate compound, its pin fails naming
  the word, and with the step-up rule removed the widened L21 scan reads
  the file's four again

#### Scenario: The active mode pill on the drag fill

- **WHEN** a file is dragged over the markdown editor's root, in either
  theme, and the root carries the `dragging` class
- **THEN** the active mode pill's label reads `--color-text-primary`
  and measures at least 4.5:1 on the painted drag stack (8.91:1 light
  and 6.87:1 dark, where the nav active ink read 4.49:1 and 4.47:1),
  its band, its weight and `aria-pressed` carrying the active state;
  at rest it reads the nav active ink, unchanged
- **AND** the contrast gate's two sites measure the primary tier on the
  three stacked washes (the drag wash, the segment control's, the
  pill's band) over each surface the editor stands on in the drag
  state — the drag wash REPLACES the editor's rest ground, so the
  stack stands on the host's: the comments composer's canvas (the
  primary tier 8.91:1 light and 6.87:1 dark) and the description
  card's card surface (9.69:1 light and 6.42:1 dark) — and read the
  source law; with the step-up dropped the canvas site reads about
  4.49:1 light and 4.47:1 dark as the page paints (4.5047:1 light by
  the gate's blend: a hair over AA there, where its pinned number and
  the source law fail it) and the card site about 4.90:1 light and
  4.18:1 dark (under AA in dark), and the journey's axe cell on the
  real paint stands beside them

#### Scenario: A fill arriving through a class binding is read

- **WHEN** a `.vue` element carries a static class and a `:class` binding
  whose stated token completes a fill rule at rest (`.row` with
  `{ active: … }` under `.row.active`), and a muted rule's class sits on
  that element's child, which bears words
- **THEN** L21 fails naming the file, the muted rule and its line; the
  same template with the child's rule on `--color-text-secondary` passes,
  and with the static-only reading restored the violating shape passes
  (the blind spot this change closes, by example: `RunSwitcher.vue`'s
  option row, which the landed scan reads as unfilled; its three words
  sat muted on the active row's fill until
  `fix-run-switcher-row-semantics` stepped them up by eye)

#### Scenario: The binding reader reads what is written and nothing else

- **WHEN** the arm reads each binding shape the tree holds: a bare, a
  quoted and a shorthand object key; an array's string elements; a
  conditional's string branches; a concatenation's string operands; a
  bare name, a member expression, a call, a computed key and an
  interpolating template literal; and an object whose value compares to a
  string (`{ on: view === 'table' }`)
- **THEN** every stated token completes a fill rule and flags a muted
  child, every opaque shape states nothing and passes, the value's
  literal never completes a fill (`.row.table` passes, `.row.on` flags),
  and the reader ends on every binding of the tree (the gate's own run
  over the corpus); with a value's literal read as a class the
  `.row.table` fixture flags

#### Scenario: A conditional part excludes its part alone

- **WHEN** a fill rule's selector lists a hover part and a state part
  (`.row:hover, .row.on`) and an element carries the state class
- **THEN** the state part is a fill at rest and a muted child under it
  flags, while a muted child under a hover-only fill rule passes as
  before; with the whole-list test restored the violating shape passes

#### Scenario: The three landed step-ups pass

- **WHEN** the widened scan reads `RunSwitcher.vue` (`.rs-when`,
  `.rs-mark-base`, `.rs-mark-hidden` under `.rs-opt.active`),
  `TorGroupByPicker.vue` and `TorFilterPicker.vue` (each its `-navcount`,
  `-prefix`, `-type` and `-tag` under its active rows and, in the
  group-by picker, the picked row), each stepped up by hand under
  `fix-run-switcher-row-semantics`, `fix-group-by-picker-a11y` and
  `fix-group-by-picker-body-inset`
- **THEN** L21 passes all nine rules (each placement carries its
  step-up: the fill's compound, then the muted compound, more classes, a
  colour of its own); with the step-up line removed the scan reads nine
  false reds on these files

#### Scenario: A step-up on another state, a contender, a hover-only step-up and an inherit keep the hit

- **WHEN** a muted class under a bound fill carries a step-up on another
  state alone (`.row.picked .when` under `.row.active`); or a contender
  (`.row.active .when.is-x` muted); or a hover-only step-up
  (`.row.active:hover .when`); or a step-up whose first compound wears the state
  attribute (`.row[aria-selected='true'] .when`); or a step-up reading `color: inherit`; or
  a step-up with an intermediate compound or an extra class
  (`.row.active .mid .when`); or the muted rule itself wears a
  pseudo-class (`.when:first-child`) or as many classes as the step-up
  (`.list .row .when`); or a second filled state of the same row with no
  step-up
- **THEN** each shape fails naming the muted rule: the exemption needs
  its step-up on every placement, and what the line cannot read keeps
  the hit; while `.row .when` under the step-up `.row.active .when`
  passes (the step-up reaches every word the plain rule reaches under
  the fill, and out-ranks it)

#### Scenario: A violation names the file's line and its waiver is honoured

- **WHEN** L21 or L22 reads a violating rule that stands behind style
  comments and blank lines
- **THEN** the violation's line is the rule's own in the file, and a
  reasoned `design-law-ok` marker for that law on the rule's line or the
  one above it waives it (not listed, the waived count one); with the
  comments cut again the line reads lower and the waiver is missed (the
  measure at the tip: 4,532 of 5,694 style rules named on a wrong line)

#### Scenario: The widened scan reads zero on the landing tree

- **WHEN** this change's committed-tree check runs `designSystemLaw.spec.ts`
  after the twelve sites it found (design 0's table: `MilestoneSourcesCard`,
  `DashboardTabs`, `ResultDefectLinks`, `MilestoneCombobox`,
  `ResultDefectsTab`, `ParamVariantTable`, `CompareModeView`,
  `TestRunReportView`) are stepped up by their own change
- **THEN** L21's ratchet reads no unlisted violator and the known lists
  stay empty; each of the twelve reverted (its step-up dropped) reds the
  scan naming its file

#### Scenario: A rule outside a style block reds the gate naming its file and line

- **WHEN** a `.vue` file under `web/src` carries a rule after its last
  `</style>` (the measure at the tip of
  fix-phone-tier-report-and-picker-defects: `ComposedResultDetail.vue`'s
  `.tags-below` base rule, dead since 2026-11-04, and
  `FilterGroupsEditor.vue`'s nine rules), or any non-whitespace text
  outside every block, a stray `</style>`, a nested `<style` or an
  unclosed style block
- **THEN** the law fails naming the file and the text's first line, with
  no list to land on; the same rules inside a style block pass, a custom
  block, a comment (HTML, or a block comment opening the file) or a
  `<script>` after the last `</style>` passes, and
  with the line removed from the scan the violating fixture passes

#### Scenario: The tags row's base rule reaches the built page

- **WHEN** a testrun's result detail with two or more tags renders at 1440
  and at 390 in either theme, and the component's style blocks are read
  into a document
- **THEN** the tags row computes `display: flex`, `flex-wrap: wrap`, an
  8px gap and `min-height: 22px`, its side padding 24px at 1440 and 12px
  at 390, and neighbouring chips stand 8px apart (the measure at the tip:
  `display: block`, the gap `normal`, no padding at 1440, the chips edge
  to edge); with the rule left outside the last `</style>` the cell reads
  the tip's values and the law reds naming the file

#### Scenario: A mounted component's muted root under a parent's fill is read

- **WHEN** a component whose single root bears words and carries a class with a muted rule on it is mounted, by the parent's own import, inside an element carrying a law fill at rest, and the parent's file declares no step-up
- **THEN** L21 fails naming the parent's file and the mount's line; with a step-up of the fill's compound then the child's root class, declaring a colour of its own, declared in the parent's file, it passes; with the arm removed the violating shape passes, and a hover-only step-up, one carrying an intermediate compound or an extra class, a contender in the parent, an id in a parent's muted rule, a second filled ancestor without its step-up, a step-up declared in the child's file, and a child's other muted rule on the root with at least as many classes as the step-up's two compounds each keep the hit
- **AND** a muted rule on a class only some root branches carry, a muted descendant rule, an icon-only root, a root rule declaring its own background, a mount under a hover-only fill, a mount under no fill, a tag the parent does not import, root branches sharing no class, and a classless plain root's descendant class pass (the limits, pinned as choices)

#### Scenario: The cross-file arm reads zero on the landing tree

- **WHEN** the widened scan reads the tree after fix-contrast-gate-mechanics
- **THEN** L21 reads no unlisted violator, and the mounts of `TorEntityId` under a fill at rest are four (`ResultDefectLinks.vue`'s option row and match row, `ResultDefectsTab.vue`'s two selected rows), each withdrawn through the step-ups fix-entity-id-prefix-on-fill landed
- **AND** with the match row's or the option row's at-rest part dropped the scan reads one naming the file and the mount's line, with the Defects tab's at-rest part dropped two; with the id's root back to the secondary tier the arm reads nothing of the id and the violation count stays at zero, so only the arm's placement count (the four gone) and the fixture red

#### Scenario: A muted rule reads the placements of the elements its own parts match

- **WHEN** a muted rule's comma part names classes that other elements carry in part (a connector `.tok.conn` beside filled `.tok.sel` chips; the evidence rows' `.chiprow .kind` beside the match row's `.kind`), or its parts name words under different fills (`.row .x, .row2 .y`)
- **THEN** the arm reads the connector no placement and the evidence rows' badge none under the match row's fill, reads BOTH parts' words (a step-up missing on the first flags it; a clean pair passes), and withdraws a placement only by the line read against the part that found it
- **AND** with the first-class key restored the evidence rows' badge flags, with the last part alone read the unstepped first part passes, with the landed check across every part restored the clean pair flags, and a two-class muted part under its own element's fill keeps G1's standing reading (`.navrow.dim` beside `.navrow.active`)

#### Scenario: An own background withdraws an ancestor's placement only when it paints a surface

- **WHEN** a muted rule declares its own `background` or `background-color` and sits under a fill ancestor in the template arm (arm 3) or the compound-descendant arm (arm 2)
- **THEN** `none`, `transparent`, the CSS keywords (`inherit`, `initial`, `unset`, `revert`, `revert-layer`, `currentcolor`), a 4- or 8-digit alpha hex literal, a function (`linear-gradient()`, `color-mix()`, `rgb()`, `oklch()`), a multi-token shorthand and a non-surface token (`--tor-diff-bg-subtle`) keep the hit in both arms (the shape that hid `ParamVariantTable.vue`'s `.pvt-setbase` and `CompareModeView.vue`'s `.cmv-setbase`), while one `var(--color-bg-…)` token or an opaque 3- or 6-digit hex or named colour withdraws it; the last `background` or `background-color` declaration in the block decides, with or without a trailing semicolon; a placement on the muted element's own element through its own fill rule is withdrawn as before, without hiding a companion ancestor placement
- **AND** on the landing tree L21 reads zero with all twelve known lists empty; dropping `.cmv-hist-row.target .cmv-setbase` reds naming `CompareModeView.vue` and `.cmv-setbase`, and dropping `.pvt-row.target .pvt-setbase` reds naming `ParamVariantTable.vue` and `.pvt-setbase`; with the blanket exemption restored both `none` fixtures and both tree self-checks pass, with the surface test widened to any value other than `none` and `transparent` the gradient, alpha-hex, keyword and non-surface-token fixtures pass, and with the own-background skip left ahead of arm 2 the compound-descendant `none` fixture passes

### Requirement: TorPopover warns in development on a merged trigger listener

`TorPopover` SHALL warn, in development builds only
(`import.meta.env.DEV`, read when the check runs, never at module
load), when the trigger slot's rendered trigger carries an event
handler the primitive binds (`onClick` in click mode;
`onPointerenter`, `onPointerleave` and `onClick` in hover-click mode)
merged with a host listener of the same event (an array, which
naive-ui calls as a function): it SHALL emit ONE `console.warn` per
instance naming the event, the cause (the merged handler is called as
a function and throws before either runs) and the fix (drop the host
listener; watch the open state). A trigger that binds the slot props
alone SHALL NOT warn; a disabled popover binds no handler and SHALL
NOT warn; a production build SHALL carry no check; the primitive
SHALL NOT repair the merge. The styleguide's TorPopover chapter SHALL
name the warning beside its "bind the trigger slot props verbatim"
line.

#### Scenario: A host listener beside the bound props warns once

- **WHEN** a host trigger carries `v-bind="props"` and its own
  `@click` on a click-mode popover
- **THEN** exactly one warning naming `click` is logged for that
  instance, and re-renders of the host add none

#### Scenario: The bound props alone stay silent

- **WHEN** a host trigger carries `v-bind="props"` and no listener of
  its own
- **THEN** no warning is logged

#### Scenario: Production stays silent

- **WHEN** the same doubled trigger renders with the development flag
  off
- **THEN** no warning is logged

#### Scenario: A hover-click trigger's second pointerenter warns

- **WHEN** a host trigger of a hover-click popover carries
  `v-bind="props"` and its own `@pointerenter`
- **THEN** exactly one warning naming `pointerenter` is logged

#### Scenario: A disabled popover stays silent

- **WHEN** a disabled popover's trigger carries the bound props and a
  listener of its own
- **THEN** no warning is logged

### Requirement: Grouping levels are one primitive

Every surface that groups its rows by a dimension SHALL render its
grouping through ONE `TorGroupLevels` primitive placed in its
`TorFilterBar` quick slot (the board's filter bar, the Test runs list,
the Defects registry and the Cases list): the "Group by" label, one chip per level
(at most three, or the surface's ceiling) joined by a muted `›`, an
add-level button (at three levels it opens the gallery and the star
alone, no dimension), and a remove button beside every chip's pick
button as its sibling (never nested). Each chip SHALL re-pick its own
level through `TorGroupByPicker`, whose row SHALL keep its name whole
where the row is narrow (its note and key yield before the name: clipped
with an ellipsis INSIDE the row, which never overflows its own box, the
option's accessible name keeping the note's whole words). The picker's
body SHALL fill its card's padding box (the content that eats the card's
padding under the house grammar: its width the card's less its two
borders, its two side gaps equal, one border's width inside each; never
a percentage width under the negative margin, which pins it to the
content box, 24 px narrow and hugging the left border), its nav column
`--tor-filter-picker-nav-w` and its rows `--tor-filter-picker-row-h` on
a fine pointer unmoved. On a row's
fill (hovered, the keyboard's active row, the picked row) the picker's
quiet text SHALL read the secondary text tier, never the muted one (the
muted-on-fill law, L21), at least 4.5:1 in each theme: the field row's
note, registry key prefix and draft tag, the gallery row's key and
template tag, the nav row's count (the active nav row keeping its
active text colour) and the dimmed nav row's label under the pointer.
A picked gallery row under the pointer or in its keyboard focus SHALL
read the field row's picked pair (the accent fill and the active text
colour, at least 4.5:1 in each theme), never its name's colour on the
hover fill.
The list SHALL be one listbox
whose options ARE the row buttons (each named by its content, NO TAB STOP:
`tabindex="-1"`, the arrows and the pointer the road to every row and the
search the panel's first tabbable control, the gallery's rows and the nav's
its other stops (openspec fix-house-picker-models-2: measured before it, 4 of
the panel's 10 tabbables at rest and 24 of 29 under a search were option
buttons, where the arrows and the letters were dead), carrying its
`aria-selected`, its row id and the inset ring, and holding
no focusable child; under a coarse pointer the option's painted box
stands at least 44 px tall through the role's floor, 32 px on a fine
pointer, every tap on a row lands on that row, and the rows do not
overlap), its list items, section heads and the note's list item
presentational (no role of their own), and its "No matching field."
note reading as no option. THE SEARCH NAMES ITS CURSOR, THE CURSOR BELONGS
TO A ROW AND A SEARCH RESTS IT ON NO NONE ROW (openspec
fix-grouping-picker-combobox-laws): the search SHALL carry
`aria-activedescendant` naming the keyboard's cursor's row (that option's
id) exactly while the cursor rests on a row and none while it rests
nowhere (a reference to nothing reds axe's `aria-valid-attr-value`,
critical, measured); the cursor's row SHALL be the listbox's one
`aria-selected` option and none other (the pick is told by the control's
name, the chips and the picked fill: a reader told the pick's row is
selected while the cursor rests elsewhere is told what Enter does not
do, measured); the cursor's state SHALL be its row (the none row, or a
field's id), never a position: "No grouping" SHALL be its HOME at rest (at
open and on a group switch, as before, the row staying the pinned first
row of every view of the list); WHILE A SEARCH IS TYPED, on every change
of the matched rows (a letter typed or removed, a scope prefix) the
cursor SHALL rest on the field row it rested on while that row is still
matched, at its place in the new list, and ELSE on the first field row
matched (from home, from a walk to the none row, once its field row has
left the list, and from nowhere once a field row is matched: a search
never rests the cursor on the none row by its own hand); with no field
row matched the cursor SHALL rest nowhere and its row be remembered,
Enter SHALL be quiet (no level applied, removed or replaced, the picker
staying open), and an arrow from nowhere SHALL rest the cursor on the
list's first row; the arrows and the pointer's hover SHALL move the
cursor to any listed row, the none row included, until the search
changes again; the search cleared, the cursor SHALL rest on its row
where the shown group's list holds it and else on the none row; and the
picker SHALL speak two states through the polite `#tor-live`, its node
replaced at each word: "No matching field." when a search comes to match
nothing, and "<group label>, <n> fields" (singular "field" at one) when
the keyboard switches group. Under a coarse pointer every other row of
the picker SHALL stand at least 44 px tall by its own box alike: the
gallery's and the nav's rows (buttons that take no list-row role)
through the picker's own coarse rule, the box floor the grouping chip
takes, never a hit inset between stacked rows (a later sibling's band
eats it); on a fine pointer they keep the row height law. A
chip's picker SHALL list dimensions
only (its "No grouping" row removes the level); the add-level picker
alone SHALL carry the gallery and the star, and a gallery pick SHALL
replace the whole level list. The add-level picker's "No grouping" row
SHALL clear every level (the control reads "Group by: None"), and the
picked state of its rows SHALL read the active grouping: the none row
picked at zero levels alone, a gallery row picked when its grouping
equals the whole level list. The chips SHALL wear the filter geometry
(`--tor-filter-token-h` 24, radius 6) and the starred quick chips
`--tor-filter-quick-h` 28. A focused chip SHALL move with Alt+Left and
Alt+Right (the tab strip's reorder grammar); chips SHALL NOT drag. Under
a coarse pointer the pick, remove and add-level buttons SHALL wear the
shared `.tor-hit` extension and stand in boxes of at least 44 by 44 px
on EVERY host, by the primitive's own rule (never a host's copy): the
44px coarse floor (on a `band` host, one whose row already gives a 44 px band, the chip takes the floor too by filling that band; only the add-level button's box keeps the host's height and its `.tor-hit` band gives the 44 by 44 reach). The chip's own box SHALL take the floor with them on
every host whose row gives no band, so nothing a chip contains paints
outside it; a host whose row already gives a 44 px band round a
control-height line SHALL pass `band`, and there the chip SHALL fill
that band (the floor) while only the add-level button keeps the host's
height (its `.tor-hit` band gives the 44 by 44 reach; the pick and
remove boxes add none), so the host's row keeps its own; on a band host the pick and
remove buttons SHALL carry the inset ring (`.tor-ring-inset`), their
keyboard ring drawn inside the strip that clips (law L14). The URL state
SHALL stay `?group_by=` with the levels comma-joined in order, or the
surface's own law where it has one. At zero levels the control SHALL
read "Group by: None" in the anatomy's copy law, its accessible name
alike. A DIMENSION'S NAME SHALL BE SENTENCE CASE everywhere it renders (the
chip, the picker's row, the "grouped by" mark, the table's level
column): the built-in run dimensions read "Verdict", "Lifecycle" and
"Run ref"; a registry's display name stays its own. A picker row SHALL
print the name once, then its key in mono only for a registry field (a
property path a viewer may type), then its kind; a built-in's row SHALL
NOT print its key. A surface whose dimensions are not run dimensions
SHALL pass them as the primitive's `groups` (a `PickerGroup[]`) and MAY
pass its ceiling as `maxLevels` (openspec unify-defects-runs-look, Q2,
RULED by the owner's word of 2026-12-07); on a host vocabulary the
control SHALL read no run registry: its pickers SHALL list the host's
dimensions and "No grouping" alone (no Favorites, Recent or Templates),
the add button SHALL render only under the ceiling, no grouping preset
SHALL be fetched and no Recent value SHALL be written. Under `compact`
on a host vocabulary the control SHALL keep its None chip and drop the
add button's word alone (the Defects pane at 360px reads "Group by:
None" with its add glyph at zero levels); Test runs' and the dashboards'
compact form is unchanged (openspec unify-defects-runs-look). The picker
SHALL open under its trigger (`bottom-start`: its start edge at the
trigger's), flipping at the viewport's edge — at a right-hand trigger
and a viewport too narrow for the panel, the panel SHALL shift left
until its right edge sits inside the viewport with an 8px gutter (the
flipped twin's geometry; every row reads whole) — never over the side
navigation.
A chip's re-pick SHALL return the focus to the re-picked chip's pick
button once the levels change (after its "No grouping" row removes the
level, to the chip before it or else the add-level button). The remove
button SHALL return the focus the same way: to the chip now at the
removed slot, else the chip before it, else the add-level button. An add
that reaches a host vocabulary's ceiling (its add button leaves) SHALL
return the focus to the new chip's pick button. The control SHALL arm each
return only when the write changes the levels, and SHALL disarm it once
it fires.

#### Scenario: Adding a second level

- **WHEN** the viewer presses the add-level button and picks `env.os`
  while the grouping is `verdict`

- **THEN** the chips read `verdict › env.os`, the URL carries
  `group_by=verdict,env.os`, and every grouped surface re-buckets

#### Scenario: A repeated dimension moves

- **WHEN** the viewer adds `verdict` as a level while `verdict` is
  already level 1

- **THEN** `verdict` moves to the new position and appears once

#### Scenario: A chip re-picks its own level

- **WHEN** the viewer picks `lifecycle` on the chip of level 1 while
  the grouping is `verdict › env.os`

- **THEN** the chips read `lifecycle › env.os`: the slot is replaced
  and the count unchanged, at one, two and three levels alike; a
  dimension already at another level moves instead

#### Scenario: The fourth level is not offered

- **WHEN** three levels are set on the Test runs list

- **THEN** the add-level button, labelled "Grouping gallery", opens the
  gallery and the star with no dimension row, and the three-level list
  can be starred

#### Scenario: The levels reorder by keyboard

- **WHEN** the grouping is `verdict,env.os`, focus sits on the second
  chip and the viewer presses Alt+Left

- **THEN** the chips read `env.os › verdict` and the URL carries
  `group_by=env.os,verdict`

#### Scenario: Clearing in one click

- **WHEN** the viewer presses the remove button of the only level's
  chip on the Test runs list

- **THEN** the control reads "Group by: None" (the anatomy's copy law)
  and the URL carries no `group_by`

#### Scenario: The add picker's "No grouping" clears every level

- **WHEN** the grouping is `verdict › PLATFORM` and the viewer opens the
  add-level picker and picks "No grouping, One flat list, no groups"

- **THEN** the control emits no levels, the chips read "Group by:
  None", and the URL carries no `group_by` (or an empty one where the
  surface's write law says so)

#### Scenario: The add picker's rows read the active grouping

- **WHEN** the grouping is `verdict › PLATFORM` and the viewer opens
  the add-level picker

- **THEN** "No grouping" does not read picked, and a Favorites or Recent
  row whose grouping is `verdict,PLATFORM` does; at zero levels "No
  grouping" reads picked

#### Scenario: A host vocabulary

- **WHEN** Defects passes Status, Category and Test case as `groups`
  and the viewer opens its add picker

- **THEN** the picker lists the three dimensions and "No grouping"
  alone, no Favorites, Recent or Templates section renders, and no
  preset request or Recent write happens

#### Scenario: A surface's ceiling

- **WHEN** Cases passes Package as `groups` with `maxLevels` of one

- **THEN** the control reads "Group by: None" flat and "Group by:
  Package" in the tree, and no add button renders at one level

#### Scenario: The compact tier on a host vocabulary

- **WHEN** Defects renders its Group by control under `compact` at
  zero levels

- **THEN** it reads "Group by: None" with its add glyph and no add
  word, and at one level the level's chip with its remove button

#### Scenario: A dimension reads its name
- **WHEN** the grouping is `verdict` on the Test runs list and the viewer opens a chip's picker
- **THEN** the chip reads "Verdict", the picker's Verdict row prints its name and its kind and no key, the Run ref row prints "Run ref" with no key, and a registry row prints its name beside its mono key

#### Scenario: The picker opens under its trigger
- **WHEN** the viewer opens the add-level picker from the quick row at 1440px
- **THEN** the panel's left edge sits at the trigger's left edge (or its flipped twin at the viewport's right edge), and the side navigation is not covered

#### Scenario: The panel stays inside a narrow viewport
- **WHEN** a 390px viewport opens the picker from a right-hand trigger (the Test runs list's chips or the board bar)
- **THEN** the panel's box lies wholly inside the viewport, its right edge at most 8px from the viewport's edge, and every row reads whole

#### Scenario: A re-pick of the same level arms no focus return

- **WHEN** the viewer picks `verdict` on the chip of level 1 while
  the grouping is `verdict`, moves the focus to another control, and the
  host then changes the grouping to `lifecycle › env.os` without the
  control (a Back navigation)

- **THEN** the focus stays on that other control: no chip and no
  add-level button takes it, where a re-pick that changes the levels
  still returns it to the re-picked chip's pick button

#### Scenario: The 44 px floor on every host

- **WHEN** Cases renders flat at 390 with touch, and the viewer taps
  the edges of a centred 44 px square on its add button, then (after
  the add) on its chip's pick and remove buttons; Test runs, a board's
  filter bar and the board's settings row under one level, and the
  registry under one level, alike

- **THEN** every tap lands on that control: each measures 44 by 44 on
  every host, the chip stands 44 tall on every host (the registry's
  filling its row), and the registry's quick row still measures 44 px
  tall, where the primitive's coarse block emptied reds every host,
  the band rule dropped reads the registry's add 44 (its row still
  44: the strip's padding is gone at coarse), the chip's floor removed
  reads its row 32 (the registry's copy is gone)

#### Scenario: The remove button returns the focus

- **WHEN** the viewer presses the remove button of level 1 while the
  grouping is `verdict › env.os`

- **THEN** the focus lands on the pick button of the chip now at level
  1 (`env.os`); at one level, on the add-level button; never on the
  body

#### Scenario: An add at a host's ceiling returns the focus

- **WHEN** Cases reads "Group by: None" and the viewer picks Package
  from the add picker (the registry's third level alike)

- **THEN** the focus lands on the new chip's pick button, the add
  button being gone; never on the body

#### Scenario: The narrow picker keeps the row's name

- **WHEN** the add-level picker opens at 390 on Test runs, and alike at
  360, a measure reading the card's box, the body's, the row's boxes and
  its text, and at 1440

- **THEN** the body fills the card's padding box: its width the card's
  less its two borders, its side gaps equal (one border's width a side),
  the list the body less the nav column and the gap, so the none row's
  note keeps at least 88 px at 390 and 58 px at 360 (the yield reads
  past its first word; the content box gave it 68 and 38, "One …" at
  360); "No grouping" reads whole and its note yields (clipped with
  an ellipsis), never "N…"; at 390 and 360 the yield is the designed
  one: the clipped note stays inside the row (the row button's scroll box
  equals its client box, and the list's alike: nothing paints under the
  nav column) and the option's accessible name carries the note's whole
  words ("No grouping" then "One flat list, no groups", joined by a
  space in Chromium, never a comma), the clip being paint alone; at
  1440 the note reads whole; where the note stops shrinking,
  "N…" returns, and where its clip is let paint, the row's scroll box
  grows past its client box; where the percentage width returns under
  the negative margin, the body reads 24 px narrow with a 25 px gap at
  its right and 1 px at its left, and where the margin alone is
  dropped, 24 px narrow and centred

#### Scenario: A filled row's quiet text reads the secondary tier

- **WHEN** the add-level picker is open in the dark theme with a
  grouping set and "No grouping" the keyboard's active row (where the
  picker opens), then with the keyboard's cursor on a registry row (its
  mono key and prefix printed), the pointer on a gallery row, on a
  gallery row that is picked, on a field-group row of the nav that is
  not the active one, and on a nav row a search has dimmed; alike in
  the light theme at rest

- **THEN** every quiet text on the filled row (the note, the key's
  prefix, the draft and template tags, the gallery key, the nav count,
  the dimmed nav row's label) reads the secondary text tier on that
  fill, the active nav row's count its active text colour and a picked
  gallery row under the pointer its picked pair, and axe's
  `color-contrast` over the panel reads zero violations (the dark active
  fill measured 3.68:1 under the muted tier and 4.57:1 under the
  secondary one); where the muted tier stays on a fill or a picked
  gallery row keeps its name's colour on the hover fill, the dark cells
  red

#### Scenario: The listbox's options are the row buttons

- **WHEN** the add-level picker is open and axe scans the panel at every
  impact level (serious to minor): at rest, with a search that matches
  nothing ("No matching field."), and with a registry section's head in the list; the option's box and hit read at 390 with touch and its box at 1440

- **THEN** `aria-allowed-role`, `nested-interactive` and
  `aria-required-children` read zero: each option is its row's own
  button (no tab stop, `tabindex="-1"`, named by its content,
  `aria-selected` on it, its row id serving the keyboard walk's scroll
  and its inset ring), the
  list items, section heads and the note's list item carry no role of
  their own (presentational), and the "No matching field." note reads
  as no option; the arrows on the search reach every row and Enter picks
  the cursor's row, a row's press picking it (the scenario "The options
  are no tab stops"); under a coarse pointer each option's painted box stands at
  least 44 px tall through the role's floor, 32 px on a fine pointer,
  every tap on a row lands on THAT row, and the rows' boxes do not
  overlap; where an option wraps a button again or a list item takes
  `group`, the scan reds

#### Scenario: Every row of the picker is its own target at touch

- **WHEN** the add-level picker is open at 390 with touch, its gallery
  showing the built-in rows, and a measure reads every gallery row and
  every nav row's painted box, sweeps the hit over each and taps 1 px
  inside the bottom edge of a nav row and of a gallery row; alike at
  360; the boxes read at 1440

- **THEN** each gallery row and each nav row paints at least 44 px tall
  by its own box, every swept point lands on THAT row, the tap on a nav
  row's bottom edge selects that group (the list reads its head) and
  the tap on a gallery row's bottom edge applies its grouping (the URL
  carries it), and at 1440 the rows paint 32 px (the row height law);
  where the picker's coarse rule is dropped the rows read 32 at touch,
  and where a hit inset is worn instead of it, a later sibling's band
  eats the bottom of each interior row's reach

#### Scenario: A search rests the cursor on no none row

- **WHEN** the add-level picker is opened by keyboard on Test runs at zero
  levels and "ver" is typed a letter at a time, the listed rows read as
  facts (the none row, "Verdict", and the registry rows whose key or name
  holds the letters), then Enter; alike with the grouping `verdict › env`
  and "life" typed, then Enter, on the add-level picker and in the first
  chip's picker; at 1440 with a fine pointer and at 390 with touch, in
  the light and in the dark theme

- **THEN** while the search is typed the one `aria-selected` option, the
  row wearing the cursor's fill and the option the search names is the
  FIRST field row matched ("Verdict", "Lifecycle"), never the none row;
  the first Enter reads the control "Group by: Verdict" and the URL
  `group_by=verdict`; the second keeps both levels and appends the third
  (`verdict,env,lifecycle`, the chips reading "Verdict › env ›
  Lifecycle"); the third replaces the chip's slot (the chips reading
  "Lifecycle › env", the URL `lifecycle,env`); on the tip the cursor stays
  on "No grouping" in all four cells and Enter applies NO grouping at zero
  levels, LOSES BOTH levels from the add picker ("Group by: None", no
  `group_by`) and REMOVES the chip's level from a chip's picker ("Group
  by: env") (measured; one ArrowDown first lands each pick as this
  scenario says); with the settle leaving the cursor on the none row (the
  tip) each cell reads as on the tip, and with the hand to the LAST field
  row matched they red; with the none row hidden while a search is typed
  the list jumps one row under the typing hand (measured: 33 px at 1440,
  45 at 390) and the no-match state empties the listbox (axe
  `aria-required-children`, critical)

#### Scenario: The search names its cursor

- **WHEN** the add-level picker is open on Test runs, at 1440 with a fine
  pointer and at 390 with touch, in the light and in the dark theme; the
  DOM is read by testid and role at open, after ArrowDown twice, after the
  pointer hovers a fourth row (the fine pointer alone, the pointer parked
  away again), after a search is typed that matches nothing, after an
  arrow from there, and after that search is cleared; axe scans the panel
  at every impact level in each state; Chromium's tree is read once on the
  built tree and reported

- **THEN** while the cursor rests on a row the search's
  `aria-activedescendant` is the id of the one option reading
  `aria-selected="true"` (at open the none row's), the arrows and the
  hover move the two together, and the tree's combobox carries its active
  descendant as a reference to that option; with the search that matches
  nothing the attribute is absent and no option reads selected while the
  listbox stands with its one unselected option, `aria-valid-attr-value`
  reads zero, and the arrow rests the cursor on the none row and names
  it; the search cleared, the two agree on a row again; on the tip the
  combobox names no active descendant in any state and ArrowDown flips
  only the options' selected flags (measured); where the attribute is not
  bound the arrows move nothing at the focus; where it is bound to one row
  the arrows disagree with it; where it is left on with the cursor nowhere
  the scan reds `aria-valid-attr-value` critical (measured in all four
  cells)

#### Scenario: The cursor belongs to a row across a search

- **WHEN** the cursor rests on a field row that is not the first of its
  list (its text read as a fact before each search) and a search is typed
  that keeps that row listed, then cleared; a search that leaves the row
  out, then Enter; a search that matches nothing, then cleared; a walk to
  the none row mid-search, then another letter; the groups are switched
  from the search by PageDown and PageUp; each search typed a letter at a
  time, the picker the add-level picker on Test runs

- **THEN** while its row is listed the cursor rests on it at its new place
  (the selected option's text is the row's, the search naming it); once
  its row has left the list the cursor rests on the first field row
  matched and Enter applies that row (the URL carries its key); with no
  field row matched nothing reads selected, the search names nothing and
  Enter is quiet (the picker open, the URL unchanged); a walk to the none
  row mid-search rests the cursor there until the search's next letter,
  which rests it as this scenario says; the search cleared, the cursor
  rests on the row it rested on before the search where the shown group
  lists it, and else on the none row; a group switch rests it on the none
  row; on the tip the cursor keeps its position number
  (measured: the fourth row of the Run view, "Run ref", stayed fourth
  under "e" and became "Lifecycle", Enter applying it; the sixth row of
  the Label view, "feature", stayed sixth under "s" and became
  "parentSuite", Enter applying it; Enter on a search that matched
  nothing removed the grouping); with the tip's clamp the kept-row cells
  red; with every change resting the cursor on the first row the kept-row
  cell whose row is not the first match reds; with the remembered row
  dropped the return cell reds; with the group switch's home dropped the
  home cell reds; with the tip's Enter taken where the cursor rests
  nowhere the quiet cell reds; with the settle leaving the cursor on the
  none row from home the scenario "A search rests the cursor on no none
  row" reds

#### Scenario: The picker speaks its empty search and its group switches

- **WHEN** a search is typed that matches nothing, then cleared; and the
  groups are switched from the search by PageDown and PageUp, the shown
  group's label and its nav row's count read as facts

- **THEN** `#tor-live` (polite, `role="status"`) reads "No matching
  field." while the search matches nothing and "<group label>, <n>
  fields" after each group switch, its node replaced at each word; on the
  tip the region stays empty through every state (measured); with a word
  dropped its cell reads the previous word or nothing

#### Scenario: The laws in the unit tier

- **WHEN** the component mounts with its registries mocked (the Run
  group's three built-ins and a registry group), the picker is opened, the
  cursor moved by the keys and by a row's mouse event, searches typed
  letter by letter and cleared, a no-match search typed, Enter pressed on
  the search in each state, and the groups switched by PageDown and by a
  nav row's click; the search's attributes, the selected options, the
  picker's `apply` emissions and `#tor-live` are read after each

- **THEN** the search's `aria-activedescendant` equals the selected
  option's id while the cursor rests on a row and is absent with it
  nowhere; the cursor is handed the first match from home by a search and
  from a walk to the none row by the search's next letter, kept, parked
  on the first match, rested nowhere, returned and homed as the scenarios
  above state; Enter emits `apply` with the cursor's row's key (the none
  row's `none` source included) and emits nothing with the cursor
  nowhere; the live region reads the two words at their moments; with the
  cursor's state a position the kept-row cell reds; with the settle
  leaving the cursor on the none row the finding's cell reds; with each
  word dropped its read reds

#### Scenario: The options are no tab stops

- **WHEN** the add-level picker opens on Test runs by a pointer press, by
  Enter and by Space, at 1440 with a fine pointer and at 390 with touch, in
  the light and in the dark theme, its registries landed; a chip's picker
  alike at 1440; and the reader presses Tab from the search until the panel
  closes, Shift+Tab from the search, and Tab from the trigger while the panel
  is open; the panel's tabbable controls are counted by the engine's reader

- **THEN** every option carries `tabindex="-1"` and none is among the panel's
  tabbable controls (the search, the gallery's rows, the star where it shows
  and the nav's four rows alone); Tab from the search rests on each of them in
  turn and the next Tab closes the panel on the first tabbable control after
  the trigger, never on an option; Shift+Tab from the search closes it on the
  trigger; Tab from the trigger enters the search; the arrows on the search
  walk every row and Enter picks the cursor's row, and a row's press picks it
  as before; axe over the panel reads zero violations in each state (on the
  tip before this change: ten tabbables at rest, four of them option buttons,
  nine stops before the closing Tab, and twenty-nine under a search, twenty-four
  of them options; an option's `tabindex` dropped: the walk stands on that row;
  the gallery's or the nav's rows made untabbable too: a control of the panel
  is no longer reached and the walk's count reds)

### Requirement: The chart form switch pattern
Every chart widget whose family offers more than one form SHALL carry a form trigger in its header wherever the widget's `...` menu renders: an icon button wearing the registered `chart-form` glyph (Lucide's combined chart: a chart's kinds; owned by no entity and by no widget type) and a chevron, labelled "Chart form: <form>", opening a `TorPopover` menu of the family's forms as text rows with roving focus and the current form checked. The trigger SHALL NOT render where the `...` menu does not (the TV board, the single-widget surface, the builder). THE FORM TRIGGER SHALL BE VISIBLE AT REST AT EVERY TIER (no hover or focus reveal) and SHALL carry a `title` equal to its label, so a pointer hover names it as a screen reader does; the `...` menu alone keeps the reveal: hidden at rest and shown on hover and focus-within from 1024 up, always visible below 1024 (no hover on touch). Under a coarse pointer the trigger and the `...` menu button SHALL wear `.tor-hit`, and the header that carries them SHALL yield its own top padding to the 44px box (the box takes the row from the card's edge and the title centres on it); a header that carries no tools (the TV board's, the single-widget surface's) SHALL keep its 8px. The trigger's glyph SHALL be the registered `chart-form`: a NAME registered for an installed Lucide glyph under the icon laws (Allure has no chart-form concept, so Lucide carries it; imported in `TorIcon.vue` alone, the one path) (a package glyph registered by name: never a custom icon, never an entity's and never a widget type's mark), worn by every form alike (never a glyph per form). A widget whose resolved form differs from its document's SHALL wear a muted "your view: <form>" mark in the widget's mark slot.

THE SWITCH PAINTS AS A BORN FORM, AND SO DOES AN UPDATE. A form switch
SHALL leave no trace of an earlier hover in the widget's marks, and a
data update no trace of the fill it replaces: before, under and after a
hover, and after an update, every mark wears the fill the picked form and
the data give it (the chart status palette's entry for a status, the
categorical ramp's for the rest), in either theme. Under reduced motion
the chart's STATE transitions (the emphasis a hover gives a mark, and its
release) SHALL be instant as every other motion is, through the one
motion block the chart mounts spread (`chartAnim()`), and the house
builders SHALL leave `universalTransition` off on every series there
(`dashboardCharts.ts` reads the flag from the same motion probe,
`MOTION.update > 0`, at its four sites): a morph at a zero update duration
is one keyframe, and one that starts from a fill the state transition
rewrote, or from a fill an index-keyed hue shift replaced, writes a fill
the canvas cannot parse, which it then paints in the colour before it.

#### Scenario: Switching by keyboard alone
- **WHEN** a keyboard user tabs into a verdict trend widget, opens the form trigger with Enter and picks Lines with the arrows and Enter
- **THEN** the widget re-renders as lines, focus returns to the trigger, and the preference is saved without a Save button

#### Scenario: The trigger shows at rest
- **WHEN** a board renders at 1440px and the pointer rests nowhere
- **THEN** every chart widget's form trigger is visible (opacity 1) with its `title` reading "Chart form: <its form>", while the `...` menu stays hidden until hover or focus

#### Scenario: The wall keeps the author's forms
- **WHEN** the board renders under ?nav=0&tv=1
- **THEN** no form trigger renders and every widget shows its document's form (else its family default), whatever the viewer stored

#### Scenario: The builder offers no switch
- **WHEN** the board renders in edit mode
- **THEN** no form trigger renders, and the widget config panel's Form select sets the document's form

#### Scenario: An overridden widget says so
- **WHEN** a viewer's stored form for a widget differs from the board document's
- **THEN** the widget's header carries the mark "your view: <form>" without any hover

#### Scenario: The trigger wears no entity's glyph
- **WHEN** the form trigger renders
- **THEN** its icon resolves in the registry and is none of the entity glyphs (`ENTITY_GLYPH`'s values), and the glyph law's no-drift pin reports no offender

#### Scenario: A tool-less header keeps its padding
- **WHEN** the TV board or the single-widget page renders at 390px under a coarse pointer
- **THEN** every widget header keeps its 8px top padding and its title or marks sit at the fine pointer's offset from the card's top edge; only a header carrying the form trigger or the menu yields the padding

#### Scenario: A hover, a switch, a hover
- **WHEN** a viewer hovers a mark of a chart widget, picks another form in the form trigger's menu and hovers a mark again, in either theme, under reduced motion and at the default motion
- **THEN** every mark wears the picked form's own fill at rest and with the pointer away, and the hovered mark alone takes the emphasis

#### Scenario: An update shifts no fill invalid
- **WHEN** under reduced motion, the pointer never on the chart, a grouped chart widget's data updates so that a series appears before the existing ones and every existing series' index-keyed hue moves
- **THEN** every mark wears its new hue as its fill, none the colour before it, and every series the house builders emit carries `universalTransition` false

### Requirement: Status is never color-alone in any chart form
Line, step and area forms SHALL pair every status series with a distinct symbol (failed triangle, broken diamond, passed circle, skipped rect, unknown pin), symbols always shown, and SHALL show the legend unless the tile budget hides it, in which case the tooltip names every series. Every status legend's swatch SHALL be a 12px mark (`itemWidth` and `itemHeight` 12, the icon ladder's step), never an 8px dot. The table form SHALL print the status word in its column headers. Status hues SHALL come from the scheme's chart status palette (the record keyed by scheme) and non-status series from the categorical palette.

#### Scenario: A line trend in grayscale
- **WHEN** a verdict trend renders as Lines and is viewed without color
- **THEN** each status series is still told apart by its symbol and its legend entry

#### Scenario: The table form names statuses
- **WHEN** a verdict trend renders as Table
- **THEN** its status columns are headed by the status words and the table scrolls inside the widget body, never the page

#### Scenario: The legend's swatch
- **WHEN** a stacked verdict trend renders its legend at any tier
- **THEN** each entry's swatch measures 12px by 12px beside its word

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

### Requirement: The styleguide's 390 frame measures the section at a phone page's width, whole

The `/_styleguide` route's section rail SHALL become a top strip of one row
above the section at the compact tier (`@media (max-width: 640px)`).
The strip SHALL keep the same section buttons, their `sg-nav-*` testids and
the `?s=` writer. It SHALL scroll sideways, never wrap, and keep the active
button in view, and a keyboard-focused button whole in view the same way.
Each button SHALL carry the coarse-pointer hit floor and the
inset focus ring. At that tier the section SHALL take the full width of a
routed page's content: `.sg-main` adds no inline padding, cap or rule of
its own inside the shell's compact gutter (the `sg-frame` flag's cap and
rule are desktop-only). The route's own
head SHALL fit the compact tier: its rows may wrap, and no toggle's label
SHALL break inside its pill.

In the visual suite, the viewport height SHALL be fitted to each section
before its shot, at 390 and at desktop, so that the content pane holds the
whole section and the shell's bottom bar (compact only) sits below it. The
390 pass SHALL assert the frame before every shot; the desktop pass SHALL
assert the whole section. The desktop rail SHALL be unchanged.

The 26 `styleguide-*-390-*` baselines and the eight clipped desktop ones
(TorSection, TorDetailHeader, TorListRow and TorPaneHeader, light and dark)
SHALL be re-taken once; the other 18 desktop baselines SHALL stay
byte-identical. Every re-taken image SHALL be read by eye against its
section, and every difference from the old image SHALL be explained by the
frame alone or by a change of the same wave already landed, named with its
commit.

#### Scenario: A 390 section is as wide as a phone page's content

- **WHEN** a listed section opens at a 390×844 viewport with
  `?sg-frame=390`
- **THEN** the section's width equals the content pane's content-box width
  (366 px), within 1 px, and the section buttons sit in one row above it

#### Scenario: The rail beside the column cannot pass again

- **WHEN** the compact block is deleted, or `.sg-main` keeps its inline
  padding at the compact tier
- **THEN** the 390 pass fails its width assertion before any screenshot
  compares (117 px or 318 px against 366 px)

#### Scenario: The whole section, with no bar over it

- **WHEN** a section taller than the pane is shot in the 390 pass (844 px)
  or in the desktop pass (900 px)
- **THEN** after the fit, the pane does not overflow, the section's bottom
  lies at or above the bottom bar's top (390) or the pane's bottom
  (desktop), and the image shows no bar pixels and no blank band below the
  content

#### Scenario: The active section stays in view in the strip

- **WHEN** a section whose button lies past the strip's visible width opens
  by deep link at 390 (TorSection, TorPopover)
- **THEN** the active button's box lies inside the strip's box; deleting the
  scroll-into-view call fails this assertion

#### Scenario: A keyboard-focused button is seen whole

- **WHEN** the reader Tabs from the head onto the strip and along all its
  buttons at a 390×844 viewport
- **THEN** every focused button lies whole inside the strip's box, within
  1 px; deleting the view's focus reveal fails this (11 of 36 stops partly
  hidden)

#### Scenario: The head fits the compact tier

- **WHEN** the route opens at a 390×844 viewport in either theme
- **THEN** the head's rows wrap, the note stands on its own line, and every
  toggle's label stays on one line inside its pill

#### Scenario: The desktop rail is untouched; the clipped eight are made whole

- **WHEN** the desktop pass runs on the tree with this change
- **THEN** the 18 desktop styleguide baselines that fit the pane pass
  byte-identical, the eight taller than the pane are re-taken at the same
  size with their last element shown whole, and the flags journey's
  `sg-nav-*` clicks still open their sections

#### Scenario: The re-take is read, not blessed

- **WHEN** the 34 baselines are re-taken
- **THEN** each 390 image is 366 px wide and each desktop one 924 px, each
  ends with its section's last element
  shown whole, and shows the five `TorEntityIdCard` ids whole (prefix and
  full tail). Any difference that is not the frame's stops the re-take for
  that image and is named for the master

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

### Requirement: The coarse-pointer floor reaches the named sites

Under `@media (pointer: coarse)` each control in this table SHALL have
a hit area of at least 44 px tall at 390 and at 820 with touch on (the wide
tier's rows from 1024 up with touch on), measured as where a tap lands: the points
walked out from the control's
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
| Board (`components/dashboards/**`, `DashboardsManage.vue`) | More and Filter; and every other control, at rest and with its sheets, menus, popovers and questions open (openspec fix-touch-floors-rest): a tab's menu, the pin, Auto-refresh, Fullscreen, Edit, the More sheet and menu, Manage's rows and the templates, the new popover, the delete question, the filter bar and its sheets, the editor's bar, palette and panels |
| Shell crumb (`App.vue`) | the root link at the compact tier |
| Traceback viewer (`TracebackView.vue`; the block's copy, download and fullscreen sit on the error-block title, `ResultErrorBlock.vue`) | copy, download, fullscreen, syntax, Wrap |
| Filter groups editor (`FilterGroupsEditor.vue`) | the group row's three icon verbs: Move up, Move down, Delete group |
| Attachment chip (`AttachmentChip.vue`), on the sheet and on the wide plane | its island verbs: the rendered or source switch, the syntax toggle, fullscreen, download |
| Milestones table (`MilestonesTable.vue`, `MilestoneRowMenu.vue`) | the expand verb and the row menu's trigger, at 1024 with touch on (the tablet's table) |
| Settings, every section of both scopes (`components/settings/**`, `components/detectors/**`, `MilestoneSourcesCard.vue`) | every live control, at rest, with its forms, questions and dialogs open, at 390 and 820 |
| Preferences, every section (`components/preferences/**`) | every live control, at rest, with its forms, questions and dialogs open, at 390 and 820 |
| The defect's Test runs tab (`components/defects/runs/**`) and three controls of its page (`DefectHeader.vue`, `tabs/SignatureTab.vue`, `tabs/MuteOverview.vue`) | the grouping switch, Expand all and Collapse all, Retry, Clear filter, the carets, the run's id, the properties' verb, the row's link, the retry count, each attempt; the split strip's cross, the confidence link, the driving defect's link (openspec fix-touch-floors-rest) |
| The filter bar's conditions (`filter/TorFilter.vue`, `TorFilterLane.vue`, `TorFilterValueStep.vue`, `TorFilterPicker.vue`, `TorGroupByPicker.vue`) | under a finger: a condition's name, each of its values, the connectors, "+N", a named filter, the card's verbs and rows, the picker's commit verb, the grips where they are drawn (openspec fix-touch-floors-rest) |
| The wide tier, 1024 and up with touch on (`App.vue`, `TestRunTable.vue`, `ui/TorListRow.vue`, `defects/compare/DefectComparePicker.vue`, `defects/RegistryLane.vue`, `defects/RegistryRow.vue`, `styles/detail-chrome.css`) | the rail's collapse toggle, the rail expanded and collapsed; the heads that sort; every row of the wide tables; the compare picker's cross, dots and verbs; the defect head's verbs and links; the list's heads and select-all; the right bar's icons (openspec fix-touch-floors-rest) |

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
the cell SHALL never be loosened to pass it. THE ROWS OF A DROPDOWN MENU ARE
CONTROLS TOO (openspec fix-touch-floors-rest, R5): they carry no role, so one
rule in `base.css` SHALL stand every menu's row 44 px tall under a coarse
pointer, and the sweep SHALL read the row by its class.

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

A SETTINGS TABLE THAT DOES NOT FIT BECOMES ROWS (openspec
fix-touch-floors-settings): the tables of Settings and Preferences SHALL
NOT scroll sideways and SHALL NOT be cut. Runtime settings, Label kinds,
My notifications and My tokens below 1024, and the property keys of Value types,
Milestone sources, Requirement sources, Template variables and the import preview's changes at 640 and below, SHALL render each entry as a row: the name first, with
a single verb or a status at its right; then a line for each other
column, the column's word before its whole value; several verbs on a last
line of their own; a confirm question on a full line. The head row SHALL
be hidden from the eye alone: the table, its rows, cells and column
heads keep their roles, written in the markup. The column's word SHALL be drawn and not spoken: a cell's accessible name is its value alone. One shared rule SHALL carry the layout. Above
those widths they stay tables while their room holds them ("A Settings
table follows its own room"), their rows at least 45 px tall under a
coarse pointer. The layout follows the width, the floor the pointer.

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

#### Scenario: Settings and Preferences under a finger

- **WHEN** a section of Settings, at either scope, or of Preferences renders at 390 and at 820 with touch on, at rest and with its forms, questions and dialogs open
- **THEN** every live control hits at least 44 px tall (44 wide where it is icon-only) and every point of its own paint answers to it; on the tip 150 of the 213 controls of Labels and properties were short, Link types' order pair the smallest at 22 by 14

#### Scenario: Server's table on a phone and on a tablet

- **WHEN** Settings, Global, Server renders at 320, 390 and 820 with touch on
- **THEN** neither the document nor the main region scrolls sideways; each runtime setting shows its name with Delete at its right, then "Value" and "Updated" each before its whole value; a tap 1 px inside the edge of Delete's hit area asks the question; on the tip the table stood 746 px wide in 366, and in 732 at 820; the shared rule dropped reds the cell at every one of the three widths

#### Scenario: The other tables on a phone

- **WHEN** Label kinds, the property keys of Value types, Milestone sources, Requirement sources, Template variables, My notifications, My tokens and the import preview's changes render at 320 and 390
- **THEN** none scrolls sideways, each value has its column's word in view before it, and the column heads are still found by their role

#### Scenario: A table that fits stays a table

- **WHEN** the property keys of Value types, Milestone sources, Requirement sources and Template variables render at 820 with touch on
- **THEN** the head row is in view, nothing scrolls sideways, and the Delete of a requirement source hits 44 by 44, every row at least 45 px tall; a row set to 44 px reds the cell

#### Scenario: Each picker in Spaces says what it assigns

- **WHEN** Settings, Global, Spaces renders with projects outside a space, whether or not there is a space to pick
- **THEN** each picker's field that takes focus is named by its own words and its project or space ("Assign to: checkout-service", "Assign a project: Payments platform"), no two alike, and axe finds no `label` violation; the name dropped from the field reds the cell

#### Scenario: The API key field stays in its pane

- **WHEN** Preferences, Connection & data renders at 390 and at 820
- **THEN** the key field ends inside its pane; on the tip it ended 24 px past it at 820

#### Scenario: The boards, the runs tab and the conditions under a finger

- **WHEN** a board with its sheets, menus and questions open, Manage, the editor, the
  defect's Test runs tab and its page, and the filter bar on each list that carries it
  render at 390 and at 820 with touch on
- **THEN** every listed control's hit area spans at least 44 px tall (44 wide where it is
  icon-only) and no point of any control's paint answers another control; on the tip 205
  readings of the boards' controls, 255 of the runs tab's and 179 of the conditions' were
  short, and 67 of the conditions' lost points to their neighbours

#### Scenario: The wide tier under a finger, both states of the rail

- **WHEN** every wide page renders at 1024, 1180 and 1440 with touch on, the rail expanded
  and collapsed by its preference
- **THEN** every listed control meets the floor in both states, the collapse toggle answers
  44 by 44 in both, and none of the 25 points of the brand, the root crumb, the list's items or the page's first verb answers to it in either; on the tip the toggle answered 28 by 28,
  and 889 readings of the wide pages' controls were short

### Requirement: The defects cells mask the seed's stamps

The defects view's two masks SHALL ride as additions to the shared masks
(`SHARED_MASKS`, `web/tests/visual/helpers.ts`), carried by the defects
view alone (`view('defects', …)` in `web/tests/visual/keyViews.vis.ts`)
and by no other view: the registry rows' id chips (`.reg-row .idc`) and
the fact that carries the seen stamp (`.reg-row .fact` holding "seen" or
"last seen"). Both ride the seed's clock: a seed mints the `SUG-` tails,
which differ on every reseed, and a suggestion's last-seen time is the
server's clock at triage, so the stamp's minute turns on the seed's own
timing (on the tree before this change the two cells were 1,887 and
1,856 pixels red at the strict threshold, on three seeds 1,789 to 1,887,
over the suite's 1,296-pixel budget; on the review's seeds every pixel
of it was the chips' tails and the nine stamps read 0, "2m ago" by
about half a second; the suite's default pixel threshold absorbed
them). The masks SHALL name what the source renders
(`RegistryRow.vue`: the id chip span and the facts). The mask is
Playwright's pink box: it differs from the chip text a baseline
carries, so the two defects baselines SHALL be refreshed once with this
change, and no other cell.

#### Scenario: The cells go red by the masked boxes before the refresh

- **WHEN** the two defects cells run on the tree with the masks against
  the baselines from before the masks
- **THEN** both are red by the masked boxes alone (22,569 and 22,622
  pixels at the strict threshold: twelve times the before)

#### Scenario: The two baselines refresh and read green on any seed

- **WHEN** the two defects baselines are refreshed once with the masks,
  then the cells run again on the seed they were taken on and on fresh
  ones
- **THEN** both pass under the suite's budget on every seed with no
  snapshot written, they differ by 0 pixels at the strict threshold, and
  the refreshed images differ from the ones before the masks only
  inside the twenty masked boxes

#### Scenario: The masks name what the source renders

- **WHEN** either selector is dropped from the view's mask list, or
  leaves the source, and the cells run on a fresh seed against the
  baselines this change commits, then once more after a refresh made
  without it
- **THEN** against the committed baselines both are red at once by the
  dropped mask's boxes, under the suite's default threshold (on the
  review's seed 12,405 and 12,406 pixels for the id chip, 10,124 and
  10,160 for the seen stamp); after the refresh both read green while
  the strict reading rises by the seed stamps alone, about 1,800 pixels
  for the id chip (1,773 and 1,709 on the review's two seeds) and only
  when its minute turns for the seen stamp, which the suite's default
  threshold hides: the strict reading is the oracle, not a committed
  cell

### Requirement: TorMetaLine's break law and rich items

`ui/TorMetaLine.vue` SHALL render a fact line whose separator never
leads a wrapped line: the mid-dot SHALL glue to the item it follows and
the break opportunity SHALL come after it, so a wrapped line starts
with an item and may end on a separator; the last item SHALL carry no
separator, so a completed fact never ends on a dangling dot (openspec
unify-defects-runs-look: the lane F ruling it reverses had a wrapped
line start with its dot). Its `items` SHALL take strings and numbers
(dropped when `''`, `false`, `null` or `undefined`, with their
separators) and rich items as `{ key }` objects rendered through one
scoped slot, `item` (`item`, `index`), between the same separators and
inside the item span (nowrap, as a string item). Each separator SHALL
ride inside the item it follows (the break opportunity after that
span), so a rich item a host hides takes its separator with it when the
host hides the item's span, never its content alone (two separators
side by side); a line's last rich item is never hidden by CSS but
dropped from `items`. A typed "·" in a template SHALL stay a violation.

#### Scenario: A wrapped line never leads with a dot

- **WHEN** a fact line of items too long for one line wraps in a narrow
  box

- **THEN** every rendered line after the first starts with an item, and
  each separator sits on the line of the item it follows

#### Scenario: A rich item takes its separators

- **WHEN** a fact line holds a link passed as `{ key: 'build' }` between
  two string items

- **THEN** the link renders in its place with a mid-dot on each side,
  a dropped rich item takes none, and a rich item whose span the host
  hides takes its own, one mid-dot left between its neighbours

### Requirement: A Workspace row wears the List's boundary

A Workspace row SHALL take its boundary from `TorListRow`: the
`separated` hairline between rows, never a hand border in the host
(none under an open group's header: the rule separates groups, never a
header from its own first row, and a collapsed group's header keeps it
to the next group), and the chapter's air between rows (a
`--tor-space-1` block inset) through the host's rule on the row,
reading the chapter's token (the primitive carries that air in `hang`
alone, which a row whose title is line 2 cannot wear). The registry's
rows and group rows SHALL wear both at every tier, through one rule on
each row's class, and wherever the registry's lane mounts (openspec
unify-defects-runs-look, the full UI review's P0). A Workspace row
SHALL keep its host's line form and its recorded order.

#### Scenario: The registry's rows

- **WHEN** the registry renders at any tier

- **THEN** every row and group row carries `tor-list-row-sep` with a
  1px top border but the list's first row and each open group's first
  row, and a 4px block inset; the
  owner's line order (the id chip first, the title on line 2) is
  unchanged

### Requirement: The chart status fills are proven
The chart status palette (`CHART_STATUS_PALETTE`, the fills of every status series in a chart) SHALL be keyed by scheme, one map for light and one for dark, each tuned as a mark on its own card. Light SHALL be: failed `#b50f21`, broken `#e68a80`, passed `#8ef2a0`, skipped `#c3cbd4`, unknown `#efbcff`. Dark SHALL be: failed `#ffaca5`, broken `#ad5b55`, passed `#31bd58`, skipped `#677281`, unknown `#b367d2`. Unstable SHALL stay `#f59e0b` in both. The palette SHALL be proven, per scheme, by four laws measured on the scheme's card (`--color-bg-primary`): (A) failed against broken at least 2.5:1 by WCAG contrast and at least 25 L* apart; (B) failed's contrast on its card the highest of the five; (C) on dark, every fill at least 3:1 on the card; (D) on light, broken, passed, skipped and unknown equal the owner's values of 2026-11-22 by hex. The pin of that date ("every chart constant equals the dark binding") SHALL be replaced by these. The palette's readers (`statusColor` in `lib/dashboardCharts.ts`) SHALL read the scheme the chart renders in; `STATUS_PALETTE`, the capsule ink law, the CSS `-chart-fill` tokens and the row segments' damp SHALL be untouched.

#### Scenario: Failed and broken are told apart
- **WHEN** a stacked verdict trend renders with failed and broken segments in either theme
- **THEN** the two fills measure at least 2.5:1 and 25 L* apart, and failed is the most contrasted fill on its card

#### Scenario: Dark passed is no pastel mass
- **WHEN** a board renders in dark with a passed-heavy stack
- **THEN** passed's fill measures 7.11:1 on the card against failed's 9.73:1, and every fill clears 3:1

#### Scenario: Light keeps the owner's greens
- **WHEN** the gate reads the light map
- **THEN** broken, passed, skipped and unknown equal `#e68a80`, `#8ef2a0`, `#c3cbd4` and `#efbcff`

#### Scenario: One map for both themes is refused
- **WHEN** a reader passes a scheme to `statusColor`
- **THEN** `failed` resolves to `#b50f21` in light and `#ffaca5` in dark

### Requirement: A verdict-grouped chart wears the status law
Where a chart groups its marks by a dimension, a `verdict` level's mark SHALL paint through the
same scheme-keyed chart-status law as the status stacks (`groupValueStatus` maps the value; a
`no-results` mark rides the unknown hue): failed is never a categorical hue in either theme. A
MARK'S VALUE SHALL BE ITS VERDICT LEVEL'S OWN: a mark that stands for a path of level values (a
deeper level's series, a leaf, a ring's slice) SHALL route by the value at the verdict level among
the path's own levels, wherever that level sits (first, middle or last), and never by the levels'
joined label. THE NO VALUE GROUP'S MARK AND LABEL SHALL BE DECIDED THE SAME WAY, BY THE NO VALUE
LEVEL'S OWN PART: a mark or a label that stands for a path of level values (a deeper level's
series, a leaf, a ring's slice, an axis label) is the no value group's when the reserved key, the
empty string, sits in the path's own part at ANY level, first, middle or last, and never when the
levels' joined label reads as the key; its mark takes the muted neutral (solid, never a shade of a
band's hue) — the counts bar's stacked bars and horizontal bars (each deeper level's series, and the
no value band's whole column), the grouped pie's horizontal bars (each leaf), a pie's slices and the
two-ring donut's outer leaves and inner band — and its label prints "no value" in the muted token
wherever a label mutes (an axis label, the grouped trend's leaf label when its own text prints "no
value", a band's word, a pie's legend entry); a pie's or donut's tooltip reads in the muted token,
the counts plot's axis tooltip keeping the tooltip's own text colour (the no value bucket law's
recorded carve-out: an axis-triggered rich text tooltip takes one text colour). The no value group
keeps the engine's order, last among its siblings, and a genuine value literally reading "no value"
is a value in every form, the stacked counts bars included (its own column, its own series, its
own count, beside the reserved group's). The law SHALL cover every form: the counts bar's bars (flat; and banded, each
deeper-level series that carries the verdict level), the horizontal bars of either builder (each
leaf), the grouped trend's status series, a pie's slices and a donut's every ring (the inner ring's
level-1 slices and the outer ring's leaves): a VERDICT LEVEL's slices paint its status hue in every
ring, solid, never a shade of it. Every other level's marks SHALL keep the categorical ramp: the
level's key decides, whatever its values read (a donut's categorical leaves keep their shades of
the band's hue).

#### Scenario: Failed is never green in a verdict donut
- **WHEN** a donut grouped by `verdict` renders in either theme with failed leading the size order
- **THEN** every slice's fill equals the scheme's chart-status entry for its value (failed the
deep red, no-results the unknown hue), and a non-verdict level's first slice keeps the
categorical ramp's first hue

#### Scenario: The counts bar's verdict bars
- **WHEN** a counts bar grouped by `verdict` renders in bars or in horizontal bars, flat and again with a dimension before the verdict, and the grouped pie takes its horizontal-bars form under the same grouping, in either theme
- **THEN** every bar's fill equals the scheme's chart-status entry for its value (failed the deep red, no-results the unknown hue) and no bar takes the categorical ramp's first hue; the same words under a level that is not the verdict level keep the ramp

#### Scenario: The verdict at any depth of three levels
- **WHEN** a counts bar, the grouped pie and the grouped trend group by three levels with the verdict first (`verdict,lifecycle,build`), in the middle (`lifecycle,verdict,build`) and last (`lifecycle,build,verdict`), in either theme
- **THEN** every series and every leaf whose own levels carry the verdict paints failed the scheme's red and `no-results` the unknown hue, the trend's failed series the same red, the donut's outer leaves under the middle and the last orderings likewise, and no mark takes a hue outside the scheme's status entries and the categorical ramp (the joined label once painted every series a fallback grey); the marks of a level that is not the verdict keep the ramp: the series when the verdict is level 1, the donut's inner ring when it is deeper, and the same words under levels that are not the verdict

#### Scenario: The two-ring donut's verdict leaves
- **WHEN** a counts bar grouped by `lifecycle,verdict` takes its Donut form in either theme
- **THEN** the inner ring's slices (the lifecycle level) keep the categorical ramp and every outer leaf paints its verdict's status entry at full opacity, failed the deep red its bars paint

#### Scenario: The no value group at any depth of three levels
- **WHEN** a counts bar, the grouped pie and the grouped trend group by three levels and some runs carry no value at one of them, that level first, in the middle and last, in either theme
- **THEN** the no value band, series or leaf is muted in the muted neutral, last in the engine's order (the band's whole column when the level is first, each deeper level's series and each leaf when it is in the middle or last, the donut's outer leaf solid and its inner band muted only when the level is first), the axis labels printing "no value" and the no value leaves' tooltips read in the muted token, the valued series and leaves keep their hues, the same under a level that is not the verdict, and a genuine value literally reading "no value" at the middle level stays unmuted

#### Scenario: A literal "no value" value and the reserved group are two columns and two series

- **WHEN** a counts bar's grouping answers a genuine value literally reading "no value" beside the
  reserved key, banded — the level first (a column each) and in the middle (a series each), in
  bars and in horizontal bars — and flat at one level (a bar each), in either theme
- **THEN** the genuine column, series and bar keep their own mark in their scheme hue, unmuted,
  their label unmuted; the reserved column, series and bar are the muted neutral, their label
  muted wherever a label mutes (a series' legend entry is told by its swatch); the two stand
  apart in the engine's order, never merged into one mark, and no genuine
  mark takes the muted neutral and no reserved mark takes a hue

### Requirement: A shifted card paints in place
Where a `TorPopover` card carries `shiftIntoView`, the shift SHALL bind in the frame the card mounts, before that frame paints: the card's first frame with width SHALL carry the shift and lie inside the viewport at the house's 8px gutter, read from the layout box (the enter keyframes' centre scale corrected from the element's own width), never from its un-shifted place; and a close SHALL keep the shift through the exit fade (the card fades where it stands), the shift dropping only when the panel unmounts.

#### Scenario: The card's first frame and its last
- **WHEN** a 390px viewport opens the grouping picker from a right-hand trigger and a frame sampler reads the card from before the open through the picker's own Esc
- **THEN** the card's first frame with width carries the shift and lies inside the viewport, every painted frame lies inside, and every closing frame keeps the shift; a first-frame rect scaled 0.98 about the centre reads the layout box's edges, so the shift lands the gutter exactly (never short by the scale's inset)

### Requirement: A verdict level's label wears its status mark

Where a chart form prints a `verdict` level's own value as a label, the label SHALL wear that value's status mark beside the word.
THE MARK is the house's status dot, the same four marks the house makes of the verdict vocabulary, in every site of this
requirement: a round mark the status dot's size (`TorStatusLabel`'s 8px), one gap before the word and centered on its line
— `passed`, `failed` and `unstable` (and any other status word the vocabulary carries) a SOLID dot in the status TEXT hue
of the scheme the chart renders in, the hue the tree's and the table's dot take (the scheme's `--color-status-<word>-text`
token, unstable `--tor-status-unstable-text`; a host that cannot read a token falls to the status text map's hex for the
scheme (its light skipped is `#64748b` until the micro-change re-mirrors the token's `#55647a`)); and `no-results` the
house's HOLLOW RING, `.tor-status-dot.no-results`: no fill and a 1.5px stroke in the muted text token
(`--color-text-muted`) — on canvas a rich-text style carrying the border and NO `backgroundColor` key at all (the engine
doubles a bordered box's stroke when its style also carries a fill, `'transparent'` counted). A `no-results` value is RULED
the one exception to the chart-status law's routing, which stays the law of the FILLS (a `no-results` bar, slice and legend
swatch ride the unknown hue, the landed "a `no-results` mark rides the unknown hue"): its label wears the ring beside
them, the house's fill/text split for that one verdict, named, not a defect. The mark SHALL NOT take a chart fill: the fills
are tuned as areas, and on the light card passed measures 1.28:1, skipped 1.54:1 and unknown
1.48:1 where their text hues measure 5.95:1, 5.64:1 and 6.55:1. THE MARK'S VALUE SHALL BE ITS
VERDICT LEVEL'S OWN, and THE LEVEL KEY SHALL DECIDE: the same words under a level that is not the
verdict level are categorical data and wear no mark; a label that stands for a path of level
values SHALL take the value at the verdict level among the path's own parts, wherever that level
sits, never the parts' joined text, and in a joined label the mark SHALL sit beside the verdict's
own part, or lead the label where the neighbour law has stripped that part from its printed text
(the level's parts still decide). THE LAW SHALL COVER EVERY FORM THAT LABELS A VERDICT LEVEL: the
counts bar's category axis labels in the stacked bars and the horizontal bars (the same axis
block under the 100% form, which the counts family does not offer: `formsFor('counts')` is bars,
horizontal bars, donut, table), flat and under levels (the level-1 words); the nested axis's band
word and leaf label (the grouped trend, the grouped quality stack and the grouped pie's
horizontal bars), in either orientation; the table form's cells in DOM — a verdict level's cell
printing through `TorStatusLabel` (the wide table's level cells and the compact key cell's own
value, as they stand), and the compact key cell's second line, where a verdict level's part SHALL
wear the house's dot (`.tor-status-dot` in the verdict's class, `TorStatusLabel`'s 8px and its
ring for `no-results`) before its word while the line stays the muted line it is; and a pie's and
a donut's legend entry, whose swatch is already that value's status mark (the 12px mark in the
hue its slice paints under the chart-status law) and which SHALL carry no second mark. THE PIECES
SHALL KEEP THEIR COLORS: a label's mark SHALL recolor no series, bar, slice or swatch (the
stacked counts bars' pieces under a verdict level 1 keep the categorical ramp, the
improve-dashboards-2 design 4 ruling). THE MARK SHALL BE A DRAWN SHAPE, never a text character
standing for an icon, and THE LABEL'S TEXT SHALL STAY THE BARE WORD: the category data, the
tooltips, the legend entries' names and the model's label strings read the word alone. THE NO
VALUE GROUP'S LABEL SHALL WEAR NO STATUS MARK and stay muted, the mute winning where a label's
own parts carry both the reserved key and a verdict value. In the compact table the key's own
value and its second line are two labels: the second line stands for the levels above the key
alone, so a verdict part there keeps its dot even when the key's own value is the reserved key
(as the wide table's verdict cell wears it beside a muted cell), and a reserved part among those
levels prints "no value" with none. THE MARK SHALL MOVE NOTHING ELSE: it rides inside its label's
slot (a word loses at most the mark's width of its budget; the overlap law reads the DRAWN label,
a marked axis offers every label to it (`interval: 0`: the engine's `'auto'`
estimate measures a label's markup as plain text), so where an unmarked axis
sampled at a stride the marked one keeps the labels its drawn rects leave room
for, and at the wide tiers a label whose word left less than the mark's width
of clearance to a shown neighbour may now yield to it, as it would to a longer
word; the compact tier's first-and-last law and every unmarked axis stand), a label keeps its tier's rotation and the compact chart-axis law, the band row keeps
its law (its offset is the leaf labels' drawn extent as built), the mark scales with its label
under the TV scale, and a form that labels no verdict level (a run trend, a metric line, the
single-run verdict pie's status axis, a level that is not the verdict) renders as today.

#### Scenario: The stacked bars' axis under a verdict level 1
- **WHEN** a counts bar groups by `verdict,lifecycle` and renders as stacked bars, as horizontal bars (and the same axis block built as 100%: the builder's form, not the counts bar's menu), in either theme
- **THEN** every column's label wears the house's mark before its verdict's word — a round dot in the scheme's status text hue (failed `#b50f21` in light and `#ffaca5` in dark, passed `#006f2d` and `#8ef2a0`), a `no-results` column the hollow muted ring — the word reads bare, the pieces of every column keep the categorical ramp, and the series legend and the tooltips change in no word and no color

#### Scenario: A flat counts bar by verdict
- **WHEN** a counts bar groups by `verdict` alone (the shipped Quality template's "testRuns by verdict" tile), in either theme
- **THEN** each axis label wears the house's mark beside its own bar, `unstable` a solid dot in the unstable token's hue and `no-results` the hollow muted ring (no fill, the muted text token's 1.5px stroke) beside its bar in the unknown hue, each beside the bare word

#### Scenario: The nested axis at any depth
- **WHEN** a grouped trend, a grouped quality stack or a grouped pie's horizontal bars group by `verdict,lifecycle`, by `lifecycle,verdict`, by `lifecycle,verdict,build` and by `lifecycle,build,verdict`, in either orientation and theme
- **THEN** the band words wear the dot in the first grouping and the leaf labels in the second, in the last two every leaf label wears ONE dot beside the verdict's own part (under `lifecycle,build,verdict` the label "b1 · failed" wears it before "failed", never before "b1"); where the neighbour law strips the verdict's own part from a leaf's printed label (a band of the leaves "build-2026-12-08-01 · passed" and "build-2026-12-09-01 · passed", printed "08-01" and "09-01") the dot LEADS the printed label, the word still read from the leaf's own parts, never by a search of the printed text; and the status series, the band rules and the band row's offset law change in nothing

#### Scenario: The level key decides
- **WHEN** a level that is not the verdict level answers values reading "failed" and "passed" (a registry field, a label kind)
- **THEN** their labels wear no dot

#### Scenario: The no value group wears no mark, and the mute wins
- **WHEN** a grouped trend, a grouped quality stack or a grouped pie's horizontal bars group by `lifecycle,verdict` and some runs carry no lifecycle, others no verdict, and by `lifecycle,build,verdict` with runs that carry no build, in either theme, and a counts bar groups by `verdict,lifecycle` with runs that carry no lifecycle
- **THEN** the runs without a lifecycle form a band whose word prints "no value" muted with no status dot (its leaf "failed" wears its dot: the leaf's own parts carry no reserved key; under `lifecycle,build,verdict` a leaf whose own parts carry both, "no value · failed", mutes whole with no dot), a leaf of the runs without a verdict prints "no value" muted with no dot, their marks as the standing no value law paints them: the pie's leaves in the muted neutral, the trend's and the quality stack's status stacks keeping their hues under the muted label (the stacked-status carve-out), the valued labels keep their dots, and the counts bar's "failed" column label keeps its dot beside its muted no value piece

#### Scenario: The compact table's key cell
- **WHEN** the table form renders below 640px under `verdict,build`, one build appears under two verdicts, and the runs without a build value sit under two verdicts too
- **THEN** each row of the build prints the build in its key cell, the verdict's dot before its muted word in its second line, and the whole path in the cell's title; each row of the runs without a build value prints its key cell "no value" muted and its second line still wears its verdict's dot (the second line stands for the levels above the key alone); under `build,verdict` the key cell's own value wears the dot as before, and at the wide tiers the verdict column's cells wear it as before

#### Scenario: A pie's and a donut's legend entries
- **WHEN** a counts bar groups by `verdict` alone and by `verdict,lifecycle` and takes its Donut form, in either theme
- **THEN** each verdict entry's swatch is the 12px mark in the hue its slice paints (the scheme's chart-status entry; a `no-results` entry's the unknown hue, the fill's law: the ring is the labels' mark, never the legend's swatch), the entry's text reads the bare word with no second mark, and the reserved entry's swatch and text stay muted

#### Scenario: The text stays bare and nothing else moves
- **WHEN** the engine draws a verdict-level-1 counts bar and a verdict-first grouped trend through its SVG renderer, at a width that keeps the labels flat, at widths that turn them 45 and 90 degrees, and at a compact width
- **THEN** the words it draws are the bare verdict words, each with exactly one shape in its status text hue beside it, every category's word draws at the fixture's widths and none is cut further than the mark's width, every label lies inside the chart, the tooltip's heading and the category data read the bare word, and the band words sit clear of the leaves at every rotation tier

#### Scenario: The forms that label no verdict level
- **WHEN** a run trend, a quality stack, a metric line, the single-run verdict pie's horizontal bars or a board grouped by a non-verdict level alone render
- **THEN** no axis label, band word, leaf label, legend entry or table cell gains a mark

### Requirement: The milestone picker's panel is a dialog over its list

The milestone picker's panel SHALL be a dialog over its list
(`MilestoneCombobox.vue`: the run page's report head in its compact
form, and the unassigned runs lane): the popover engine's `dialog` kind,
a panel whose role is `dialog`, named "Milestone", holding the filter
field ("Filter milestones or create one"), the loading, error and empty
notes, the list and the action error line. The list SHALL be one listbox
named "Milestones" whose options ARE the row buttons (each carrying its
`aria-selected`), reached through list items that take no role of their
own (presentational). The trigger's `aria-haspopup` SHALL read `dialog`,
and by the keyboard contract a Tab from the trigger of the open panel
SHALL enter the panel's first tabbable control, the filter field.
Measured before this change on the report head at 1440 and at 390 in both
themes: the panel wore the listbox role over the field and the notes,
the list carried no role, the options reached it through plain list
items, axe read `aria-required-children` critical on the panel and
`aria-required-parent` critical on every option, and a Tab from the
trigger left the trigger and closed the panel.

THE KEYBOARD MODEL: THE FIELD HOLDS FOCUS, THE ARROWS WALK THE OPTIONS AND
THE FIELD NAMES ITS CURSOR. Measured before this change on the tip
(`d048ecb4`), in Chromium alone (the only engine installed here), on the
report head at 1440 with a fine pointer and at 390 with touch, in both
themes (the cursor's cells in the light theme), and on the unassigned runs
lane: every open (a click, a tap at 390, Enter and Space on the trigger)
called focus on the filter field first and on
the engine's panel after it, so focus rested on the panel, where no key of
the picker acted (two ArrowDowns and an Enter moved nothing and wrote
nothing); by Tab alone the reader reached the field and then stood on EVERY
option in turn (eleven Tabs to leave a ten-row list, twelve with the clear
row), where the arrows and the letters were dead and Enter committed the row
it stood on; the field named no cursor (no combobox role, no
`aria-activedescendant`) while `aria-selected` named the run's assignment and
the highlighted row was the one Enter committed; the cursor was an index:
after a search it fell off the list in three of four measured cells (no row
highlighted, Enter quiet) and in the fourth rested on whichever row had taken
its index; and an assigned run's FIRST open (the list still to load) put the
cursor on the clear row, so an Enter on the field, reached by Tab, CLEARED
the assignment, where its second open put the cursor on the current row. The
model:

- THE OPEN SHALL LAND ON THE FILTER FIELD, by a pointer press, by Enter and
  by Space. The engine's own landing (`TorPopover`'s `openNow` queues it in
  the open) runs first; the picker's own landing SHALL be queued after it,
  from a watcher on the open (the shape the grouping picker, the filter
  picker and the run switcher land by). A focus call awaited inside the
  `update:open` handler runs BEFORE the engine's and is undone by it. A
  re-click on the trigger inside the exit fade of a close the engine
  began (the host's `open` still true through the fade) takes the
  engine's retake branch, which emits no `update:open`: no host's landing
  runs there and focus rests on the panel, in every search-first host
  alike; that path is the engine's owner's, outside this law.
- THE OPTIONS SHALL BE NO TAB STOPS. Each option SHALL stay its row button
  and carry `tabindex="-1"` and an id; the field SHALL be the panel's one
  tabbable control. By the keyboard contract Tab from the field SHALL close the panel
  and land on the first tabbable control after the trigger, Shift+Tab from
  the field SHALL close it on the trigger, and Tab from the trigger SHALL
  enter the field. The list SHALL carry no `tabindex`.
- THE FIELD SHALL BE THE COMBOBOX THAT NAMES ITS CURSOR: `role="combobox"`,
  `aria-autocomplete="list"`, `aria-controls` naming the listbox,
  `aria-expanded` true exactly while the listbox exists and false while the
  list loads, on its error and on its empty note, and `aria-activedescendant`
  naming the cursor's option's id exactly while the cursor rests on an
  option and none while it rests nowhere (a reference to nothing reds axe's
  `aria-valid-attr-value`, critical, measured). The cursor's option SHALL be
  the listbox's one `aria-selected` option and none other: the pick is told
  by the trigger's name and the current row's own style.
- THE CURSOR SHALL BELONG TO AN OPTION, NEVER TO A POSITION: the picker's
  state SHALL be the option under the cursor, or nowhere, and its index
  derived. The open SHALL hand the cursor the run's own row: the option of
  the run's current assignment where the run shows one and that option is
  listed (at once when the rows are cached, once the lazy list answers); a
  run that shows no assignment, or one whose milestone is not listed, SHALL
  rest the cursor nowhere. On every change of the listed options (a letter
  typed or removed, the list's answer landing) the cursor SHALL rest on the
  option it rested on while that option is still listed, at its new place;
  else, while a search is typed, on the first milestone option matched and,
  with none matched, on the create option; else, at rest, on the run's own
  row and, where the run has none, nowhere: a search never rests the cursor
  on the clear option by its own hand. ArrowDown and ArrowUp SHALL move the
  cursor to the next and the previous listed option, wrapping from the last
  to the first and from the first to the last (the clear and the create
  options are reached by this walk alone), and from nowhere ArrowDown SHALL
  rest it on the first listed option and ArrowUp on the last; the cursor's
  row SHALL be scrolled into view. An option SHALL be listed exactly while
  its row is rendered under the listbox: while no listbox is under the panel
  (the list loading, its error shown) the clear option and the create option
  the picker holds take no cursor, the cursor rests nowhere, the arrows and
  Enter are quiet, and the settle runs when the listbox appears (the create
  row of a name typed on the empty note). The pointer's hover SHALL move the
  cursor to the option under it.
- Enter SHALL commit the option under the cursor and close the picker: a
  milestone's option assigns it (every pick writes the manual source, the
  current assignment's option alike: the road by which a derived assignment
  becomes manual), the create option creates the milestone and assigns it,
  the clear option clears; with the cursor nowhere Enter SHALL be quiet
  (nothing written, the picker open). A repeated Enter keydown (Enter held
  from the trigger's own activation; the arrows keep their repeat) SHALL
  commit nothing. Escape stays the
  engine's.
- A pointer press on any part of the picker's content under the panel but
  the field (the list, the notes, the space between and around them) SHALL
  NOT move focus off the field; a press on a row SHALL commit it as Enter
  does. The engine panel's own padding around the content is the engine's:
  a press there rests focus on the panel, and one Tab returns to the field.

#### Scenario: The milestone picker's panel under the scan and the Tab

- **WHEN** the milestone picker opens on the run page's report head at
  390 with touch in each theme, its panel and trigger are read by role
  and attribute, a Tab is pressed on the trigger while the panel is
  open, and axe scans the panel at every impact level

- **THEN** the panel's role is `dialog` under its name, the trigger's
  `aria-haspopup` is `dialog`, exactly one listbox sits under the panel
  and it is every option's own (each option's nearest listbox), no
  element under the panel reads as a list item, the Tab lands on the
  filter field with the panel still open, and `aria-required-children`,
  `aria-required-parent` and `aria-allowed-role` read zero; with the
  `listbox` kind mounted again the scan reads `aria-required-children`
  critical on the panel and `aria-required-parent` critical on every
  option and the Tab leaves the trigger; with the list's role alone the
  scan reads `aria-required-children` critical on the list and
  `listitem` serious on every row's wrapper

#### Scenario: The open lands on the filter field

- **WHEN** the milestone picker opens on the run page's report head at 1440
  with a fine pointer and at 390 with touch, in both themes, by a click on
  the trigger (a tap at 390), by Enter and by Space on the focused trigger,
  and by a click on the unassigned runs lane's picker

- **THEN** focus rests on the filter field with the panel open, and the field
  wears the house ring after the keyboard's open (the landing call moved
  back inside the `update:open` handler: focus rests on the engine's panel)

#### Scenario: The options are no tab stops

- **WHEN** the panel is open with its list overflowing and the reader presses
  Tab on the field, Shift+Tab on the field, and Tab on the trigger while the
  panel is open

- **THEN** Tab from the field closes the panel and lands on the first
  tabbable control after the trigger, read as a fact while the panel is
  open, with no layer left; Shift+Tab from the field closes it on the
  trigger; Tab from the trigger enters the field; the engine's own reader
  finds one tabbable control in the panel (an option's `tabindex` dropped:
  Tab from the field rests on that row)

#### Scenario: The field is the combobox and names its cursor

- **WHEN** the panel is open with its cursor on an option, the arrows move
  the cursor and the pointer's hover rests it on another row, and axe scans
  the panel at every impact level with the cursor on a row and with it
  nowhere

- **THEN** the field reads `role="combobox"`, `aria-autocomplete="list"`,
  `aria-controls` naming the listbox and `aria-expanded="true"`; its
  `aria-activedescendant` equals the id of the ONE option reading
  `aria-selected="true"`, and the two move together with the cursor; with
  the cursor nowhere the attribute is absent and no option is selected; the
  scan reads zero violations in each state (the descendant dropped: nothing
  names the cursor; the descendant left naming a row that left the list:
  `aria-valid-attr-value` critical; `aria-selected` back on the pick's row:
  a reader is told what Enter does not do)

#### Scenario: The open hands the cursor the run's own row

- **WHEN** a run assigned a milestone opens the picker for the first time
  (its list still to load) and, on another run that shows no assignment,
  the picker opens with its rows cached, and Enter is pressed on the field
  in each

- **THEN** on the assigned run the lazy answer lands and the cursor rests on
  the current assignment's option, named and selected, and Enter writes
  that same milestone and closes the picker; on the unassigned run nothing
  is named, no option is selected, Enter is quiet and the run stays
  unassigned (the cursor's home dropped to the first row: on the assigned
  run the first open rests the cursor on the clear option and Enter CLEARS
  the assignment; on the unassigned run Enter assigns the first milestone;
  the home bound to the open alone: the lazy answer lands and nothing is
  named, Enter quiet)

#### Scenario: The cursor belongs to an option across a search

- **WHEN** a search is typed a letter at a time and cleared a letter at a
  time with the cursor on an option, on a run that shows an assignment

- **THEN** while its option is matched the cursor stays on it at its new
  place; once its option has left the list the cursor rests on the first
  milestone option matched; a name matching no milestone rests it on the
  create option and Enter creates that milestone and assigns it; the search
  cleared never rests the cursor on the clear option (the settle dropped,
  the cursor an index: after a search no row is highlighted and Enter is
  quiet, or another row is under the cursor)

#### Scenario: The arrows walk every option; a held Enter is quiet

- **WHEN** the cursor rests nowhere and ArrowDown, then ArrowUp, are pressed;
  when the cursor walks past the last option and back before the first; and
  when a keydown Enter whose `repeat` is set is dispatched on the field

- **THEN** ArrowDown from nowhere rests the cursor on the first listed
  option and ArrowUp on the last; the walk wraps, the clear and the create
  options reached by the walk alone, and in an overflowing list the
  cursor's row is scrolled into view; the repeated Enter commits nothing
  (the wrap dropped: the walk stops at the ends; the repeat guard dropped:
  the held key commits the row under the cursor; the scroll dropped: the
  cursor's row stays under the fold)

#### Scenario: A pointer press keeps the field's focus

- **WHEN** the panel is open with focus on the field and the pointer presses
  the list's own box between two rows, the content's own padding beside the
  list, and then a row

- **THEN** focus stays on the field after the first two presses and the
  picker stays open; the row's press commits it and closes the picker (the
  press's default focus move restored: focus falls to the engine's panel,
  where no key of the picker acts)

#### Scenario: The list absent reads expanded false

- **WHEN** the picker opens while its list is loading, on a failed load, and
  on a project without an assignable milestone, on a run that shows no
  assignment; ArrowDown is pressed on the field during an assigned run's
  first load and after its failed one, a name is typed during the load and
  after a failed one, and a name is typed on the empty note

- **THEN** while no listbox is under the panel the field reads
  `aria-expanded="false"`, names no descendant, no option is selected, and
  Enter and the arrows are quiet: the cursor rests nowhere though the picker
  hold the clear option or the create option; the name typed on the empty
  note raises the listbox with the create option alone, and the field then
  reads `aria-expanded="true"`, names the create option, which is the one
  selected option, and Enter creates that milestone and assigns it
  (`aria-expanded` pinned true and the settle dropped; the cursor bound to
  the options alone: ArrowDown during
  an assigned run's first load rests it on the unrendered clear option and
  Enter CLEARS the assignment; a letter typed during the load names a row
  that is not under the panel: `aria-valid-attr-value` critical)

#### Scenario: A long milestone name carries its whole text in the row's title

- **WHEN** the panel lists a milestone whose name is longer than the row's name span shows (a 97-character name at 1440 and at 390: 236 px shown of 614)
- **THEN** that row carries `title` with the milestone's whole name while the name span stays ellipsized on one line and the row keeps a short name's height; the create row and the clear row carry no `title`; with the title dropped the row carries none (on the tip no milestone row carried one: the name was read nowhere in the panel)

### Requirement: The mobile panel widths follow the two grammars

Every panel that opens from a trigger on a phone SHALL follow one of two
width grammars (the width-law ruling of add-frontend-audit, recorded at
its opus fix round, and the landed rulings of fix-audit-cluster-1; both
lived in those changes' archived deltas alone until now, and are carried
into the main spec by this change):

- A panel WITHOUT a content-sized grammar (a form, a card: the class
  S-C4 measured) SHALL span at least 90vw at the <=640 tier; 92vw is the
  landed width.
- A CONTENT-SIZED panel (the crumb switcher family: the project
  switcher's and the dashboard switcher's menus) SHALL keep a 240px
  floor and a 90vw ceiling clamped through `max-width`, and its rows
  SHALL be 44px tall; the project switcher's menu, anchored at the
  trail's second crumb, SHALL tighten its ceiling to the anchor-safe
  `min(300px, calc(100vw - 90px))` at the <=640 tier because vueuc's
  select follower takes no horizontal shift (fix-audit-cluster-1's
  ruling 2: the project switcher's alone). The New-dashboard popover's start-from menu
  (`DashboardNewPopover.vue`, `.tor-ndstart-menu`) is of this grammar too
  (S-C4's own pin). For the project switcher's menu this grammar is the
  later ruling over ui-shell "Mobile parity for the switcher, the status
  numbers, the defect counts, and the scroll hide" and its
  `min(90vw, max-content)` (fix-mobile-parity-2's formula): the floor and
  the 90vw ceiling are add-frontend-audit's recorded ruling, the
  anchor-safe cap fix-audit-cluster-1's.

The panel of record SHALL be the panel's whole box: an engine panel
(`ui/TorPopover`) is its card, the host's content plus the card's own
padding and border. The two grammars agree and never collide: the
regression of the first is dropping under 90vw, the regression of the
second is dropping under its floor or overflowing its ceiling. A width
rule SHALL be read by what it computes at the tier: a `min()` of the
desktop width and the tier's width is the desktop width wherever the
tier's is the wider one.

THE EDGES. Every panel SHALL ALSO lie wholly inside the viewport, at the
house's 8 px gutter on both sides, at every tier, and SHALL widen no page
(Law L38's clause: the document as wide as its viewport). A host whose
anchor can sit near a side edge SHALL pass the popover engine's
`shiftIntoView` (the prop is the host's to pass); a panel whose content is
as wide as the viewport SHALL first be capped by its host to a width
grammar, for the shift alone moves the overhang to the other edge (measured
before this change on the page header's description popover at 390: [-12,
378] shifted to [8, 398], the document widened to 398). A panel past an
edge, clipped by the viewport's bottom or widening the page is a finding of
the surface that owns it, never of a list.

#### Scenario: The new-dashboard popover spans the mobile panel law

- **WHEN** the New-dashboard popover opens at 390px with touch on
- **THEN** its card spans at least 90vw of the viewport (92vw landed),
  lies inside the viewport and widens no page, and at 1440 the same card
  keeps the 300px density (the form plus the card's padding and border)

#### Scenario: The crumb switcher's menu keeps its content-sized grammar

- **WHEN** the project switcher opens at 390px
- **THEN** its menu stands on its 240px floor with 44px rows, wider than
  its trigger and never past the viewport

#### Scenario: The engine migration keeps the law

- **WHEN** a panel moves onto another engine or primitive
- **THEN** its panel box keeps the width grammar it had, and the tier's
  rule is written as the tier's own rule: the inverted
  `min(300px, calc(92vw - 26px))` restored on the New-dashboard form, or
  the tier's media dropped so the tier's width applies at every width,
  reds the journey cell and the unit pin

#### Scenario: The phone sweep holds

- **WHEN** every popover host's visible trigger on the product's key
  surfaces (the runs list, the Defects registry and a defect's detail, the
  dashboards landing and a created board, the Milestones, Settings, the
  report's Tests, Defects and Attachments tabs, the report detail and its
  own tabs, the compare page, the Test cases and a case's detail) is opened
  at 390 with touch in each theme, and each open engine panel's box, its
  bottom and the document's width are read
- **THEN** every panel lies wholly inside the viewport at the gutter with
  the page no wider than the viewport and no panel clipped by the bottom,
  the attach picker's two mounts, the report head's milestone combobox and
  the page header's description popover among them; a host added later
  joins the cell by existing (the triggers are read from the page), a
  trigger under an open layer is no trigger of the surface (the report
  detail's head under its sheet), a live trigger that opens no panel
  within the cell's wait fails the cell naming it (never a skip), and a
  panel past an edge fails the cell naming its trigger

### Requirement: The contrast gate's rule readers read a selector wherever it stands in its rule

The contrast gate's rule readers SHALL read a selector in ANY position
of its rule's selector list (`web/tests/statusContrast.spec.ts`:
`ruleHas` and `ruleDecl`, the live words' and the switcher's quiet
words' measured walk). A rule's selector list SHALL be split on the
commas outside every bracket and quote, and a part SHALL match whole
(`.a .y` is not `.a .y-x`; a comma inside `:is()` or an attribute's
value is no separator). `ruleHas` SHALL be true when a rule's list holds
the selector and the rule's body holds the declaration; `ruleDecl` SHALL
return the property's last declaration in document order over every rule
whose list holds the selector, and null when none does. The
three-selector rule of the switcher's quiet words SHALL read collapsed
onto one line as it reads with each selector leading its own line, and a
later one-line comma group that re-paints a winner SHALL be read (the
last rule wins), where the leading-only readers returned the stale
earlier value and the gate stayed green while the page painted the
pulse.

#### Scenario: A selector behind another on one line is read

- **WHEN** a rule's selector list stands on one line (`.a .x, .a .y {
  color: var(--t); }`) and the readers are asked for `.a .y`
- **THEN** `ruleDecl` returns `var(--t)` and `ruleHas` is true for its
  declaration; with the leading-only matchers restored the readers return
  null and false

#### Scenario: A later comma group wins

- **WHEN** a rule of `.a .y` declares `var(--one)` and a later rule whose
  list holds `.a .y` behind another selector on one line declares
  `var(--two)`
- **THEN** `ruleDecl` returns `var(--two)`; with the leading-only
  matchers restored it returns `var(--one)` (the false green)

#### Scenario: Nothing over-reads

- **WHEN** the readers are asked for `.a .y` over a source holding
  `.a .y-x` alone, for `.y` over `.a:is(.y, .z)`, and for a rule with no
  such selector; then for `.a:is(.y, .z)` and `.y[data-x='a,b']`, each
  whole, over a source holding it
- **THEN** the first three read null and false; the two whole selectors
  read their rule's value — a comma inside `:is()` or an attribute's
  value is no separator, and a reader split on every comma finds no
  such selector

#### Scenario: The standing sites read as before

- **WHEN** the gate runs its live-word and quiet-word sites over the
  tree's own files
- **THEN** every measured pair and every source law that stands today
  reads the same value, none skipped

### Requirement: An entity id's prefix steps on every fill that reaches it

`TorEntityId`'s root (`.tor-eid`) SHALL carry the prefix's ink:
`--color-text-muted` at rest, and the prefix span (`.tor-eid-pfx`) SHALL
declare no colour of its own (it inherits the root's; the tail keeps
`--color-text-primary`). A fill that reaches an id SHALL step the prefix
to `--color-text-secondary`, at least 4.5:1 in each theme (the
muted-on-fill law, L21), and the step-up SHALL stand IN THE FILL'S OWN
FILE as the law's step-up shape (G5) with the id's root as the muted
part: each comma part exactly two compounds, the fill rule's whole comma
part (at rest, or carrying `:hover` or `:focus-visible` alone, as the
stepped sites' hover parts do) then `.tor-eid`, counting more classes
than `.tor-eid`, declaring a colour of its own, each selector leading
its own line, the hover and the keyboard-focus parts first and the
at-rest part last, declared after the fill rule, its comment naming the
law, the change and the measures.
The primitive's own fills (the interactive chip's `:hover` and
`:active`) SHALL pair their ink in the same rule as the fill and keep
the chip's own opaque ground under it (the rest rule's
`--color-bg-primary`, the tint a layer above it), so the pair is the
same on every surface, a banded row included.
`ui/TorEntityId.vue` SHALL name no host's class (DESIGN.md §2.1, one
direction of dependency; L5's principle), and a host's scoped rule
reaches the id's root alone (it carries the host's scope). Outside the
primitive's own file, no host SHALL declare a `color` on a rule whose
every comma part is one class-only compound equal to a class a
`TorEntityId` mount carries (its static `class` tokens): the root's
tier is the primitive's alone. The chip variant's own opaque background
(`--color-bg-primary`) is not a fill under this law. An `aria-disabled`
row's id SHALL keep the disabled grammar's exemption (as the picker's
linked mark does): under the row's 0.7 opacity neither of the
prefix's two tiers reaches 4.5:1 (muted off the cursor, secondary on
it), and no pin measures it.

This is the muted-on-fill law's first finding inside the per-file
scanner's blind set (a child component's own muted word under a
parent's fill, fix-l21-scanner-class-fills design 9) and the shape its
remedy takes; the cross-file grammar line that reads it mechanically is
its own change, never a list and never a waiver.

THE CROSS-FILE GRAMMAR LINE LANDED as the scanner's G7
(fix-contrast-gate-mechanics): the L21 scan reads the id's muted root
under each host's fill at rest, and the four stepped mounts pass (the
Defects picker's option row and the match row in `ResultDefectLinks.vue`,
the two selected rows in `ResultDefectsTab.vue`); with any of those
step-ups dropped the scan reds naming the host's file and the mount's
line.

#### Scenario: The Defects picker's cursor row in the dark theme

- **WHEN** the Defects picker's panel is open in the dark theme, at 1440
  or at 390, and the cursor stands on an ENABLED option (the
  keyboard's, or the pointer's: the option's `mousemove` sets the same
  state)
- **THEN** the id's prefix on that row reads `rgb(184, 194, 193)`
  (`--color-text-secondary` in the dark theme) on the cursor's fill over
  the panel's overlay (`#465050` by the contrast gate's math), at least
  4.5:1 (about 4.56:1; the muted tier read 3.67:1), the tail stays
  primary, and axe over `.tor-pop` reports no colour-contrast failure on
  the id; the hover row and the selected row (`aria-selected`) are that
  same row

#### Scenario: The match row in the light theme

- **WHEN** a failure's match row (`ResultDefectLinks`'s `.rdl-primary`,
  a fill at rest) renders in the light theme, at rest and then under the
  pointer
- **THEN** the prefix reads `rgb(70, 81, 79)` (`--color-text-secondary`
  in the light theme) on the row's resting fill over the section's
  canvas (about 5.94:1; the muted tier read 4.42:1) and on its hover
  fill (about 5.50:1; it read 4.09:1)

#### Scenario: The primitive's own chip under the pointer

- **WHEN** an interactive chip (`variant="chip"` with an action) is
  under the pointer, then pressed, on any surface or banded row
- **THEN** its prefix reads `--color-text-secondary` on the chip's own
  fill over the chip's own ground: about 6.07:1 in the light theme and
  5.62:1 in the dark theme under the pointer (the muted tier read
  4.52:1 in each over that ground), about 5.70:1 and 4.86:1 pressed
  (4.24:1 and 3.92:1), the same pair on the History list's base row,
  declared in the same rules as the fill

#### Scenario: The chip's ground repainted reds the page

- **WHEN** a state rule of the interactive chip replaces the chip's
  ground with the translucent fill again (the tip's shape)
- **THEN** the journey's History cell reads under 4.5:1 in the dark
  theme on the base row (about 3.86:1 hovered, 3.46:1 pressed) and the
  primitive's source pin fails naming the ground

#### Scenario: At rest no pixel moves

- **WHEN** an id renders on any of the four surfaces with no fill
  reaching it, before and after this change
- **THEN** the prefix is `--color-text-muted` (light `rgb(89, 100, 99)`,
  dark `rgb(162, 175, 174)`) and the tail `--color-text-primary`,
  identical before and after: 6.04:1 light and 6.35:1 dark on the
  overlay, 5.75 and 7.72 on `--color-bg-primary`, 5.19 and 8.22 on the
  canvas

#### Scenario: A step-up dropped reds the gate and the page

- **WHEN** any host step-up is removed from its file
- **THEN** the contrast gate's site for it fails and its walk counts the
  pair as skipped (counted, never the muted ink measured as a pass),
  and the journey's cell for that row
  reads the muted tier again (the picker's cursor row 3.67:1 in the dark
  theme, axe naming `.tor-eid-pfx`)

#### Scenario: The prefix given its own colour again reds the page

- **WHEN** `.tor-eid-pfx` declares `color: var(--color-text-muted)`
  again (the hosts' step-ups then reach the root alone)
- **THEN** the primitive's source pin fails ("the prefix declares no
  colour") and the journey's cells read the muted tier on every filled
  row

#### Scenario: A host colour on the id's root reds the gate

- **WHEN** a host declares a `color` on a rule whose only compound is a
  class an id mount carries (`.rdl-cand-id { color: … }`)
- **THEN** the contrast gate's root-colour walk fails naming the file
  and the selector

#### Scenario: A step-up outside the shape reds the gate

- **WHEN** a host step-up carries an intermediate compound, an extra
  class, an attribute or a `:deep()` wrapper, or its fill rule is
  renamed or loses its fill token
- **THEN** the contrast gate's shape cell fails naming the step-up; and
  the primitive's style names no class but its own (a host's class
  there is a tier violation by DESIGN.md §2.1, L5's principle)

#### Scenario: The disabled row keeps its exemption

- **WHEN** the keyboard's cursor stands on an `aria-disabled` option
- **THEN** the prefix there reads the secondary token through the same
  step-up, under 4.5:1 by the row's 0.7 opacity (about 3.2:1 in both
  themes), an inactive component's text (WCAG 1.4.3's exception), and
  no pin measures it

#### Scenario: The scanner reads the id's muted root under its hosts' fills

- **WHEN** the L21 scan reads the tree after fix-contrast-gate-mechanics
- **THEN** the four mounts of the id under a fill at rest are each withdrawn through its host's step-up and the scan reads zero; with the match row's at-rest part (`.rdl-primary .tor-eid`) dropped the scan reads one naming `ResultDefectLinks.vue` and the mount's line; with the id's root back to the secondary tier the arm reads nothing of the id and the violation count stays at zero (blind), which the arm's placement count and the fixture red

### Requirement: The cursor's row is seen wherever the cursor settles

A SEARCH-FIRST PICKER SHALL SCROLL ITS CURSOR'S ROW INTO VIEW WHEREVER THE
CURSOR COMES TO REST BY THE PICKER'S OWN HAND: at the open (the home row: the
run's own milestone, the current testrun), on every settle of the listed
rows (a search typed or cleared a letter at a time, a scope toggled, the
remembered row's return, the rows landing, a group switched) and under the
arrows, as the arrows already did. The pointer's hover SHALL NOT scroll: the
row the pointer rests on is seen by construction. The law binds the five
hosts whose search names its cursor over a list that can overflow: the
milestone picker, the run switcher, the grouping picker, the filter picker
and the defect picker (openspec fix-house-picker-models-2: the deliberate
improvement the milestone picker's code review queued as a candidate ruling;
that picker's own block ties the scroll to the arrows and stands as written,
the arrows keeping theirs). THE DEFECT PICKER's HOME IS ITS FIRST PICKABLE
ROW: a fresh answer SHALL park the cursor on the first row that is not linked
(a linked row is listed, named and marked, never the cursor's home), and
nowhere while every row is linked. THE WHY: the search names the cursor's
row through `aria-activedescendant`, and a reader following that name is told
a row the list does not show; Enter commits an unseen row, and the first
arrow jumps the list from a place the reader never saw. Measured before this
change on the tip, in Chromium at 1440 with a fine pointer and at 390 with
touch, in both themes, alike in each: the milestone picker opened on an
assigned run whose row sat last of thirteen with its list at scroll top 0,
the row 163 px (1440) and 332 px (390) below the list's bottom edge; the run
switcher, its scope widened to every testrun, held the cursor on the current
testrun, row 21 of 21, 900 px and 644 px under the fold, and a cleared search
returned it to its remembered testrun 262 px and 138 px under; the filter
picker at 390, a search cleared, rested the cursor on the first row while
the list kept its scroll, the row 74 px above the top edge; the grouping
picker at 390, a narrowed search, rested it 29 px above the edge; the defect
picker's fresh answer left the cursor nowhere while later rows were pickable
(one linked row first: nowhere with two pickable rows after it; five first:
nowhere with three), and the park it owed put the cursor on the sixth row,
at 390 the first row wholly under the fold.

#### Scenario: The milestone picker opens on a row it shows

- **WHEN** a run assigned the last-listed of thirteen milestones opens the
  milestone picker by a pointer press, for the first time (its list still to
  load) and again with its rows cached, at 1440 with a fine pointer and at
  390 with touch, in the light and in the dark theme; the cursor's row and
  the list's box are read after each open, then ArrowDown is pressed

- **THEN** at each open the cursor rests on the run's own row (the search
  names it, it is the one selected option) and the row lies whole inside the
  list's box, the list scrolled to it (163 px at 1440 and 332 at 390 on the
  spec lane's world: the row whole inside the box is the law, the pixels the
  fact the cell reads); ArrowDown
  wraps to the first row, shown as before (on the tip before this change the
  list opened at scroll top 0 with the cursor's row under the fold; the
  settle's scroll dropped: the row is under the fold again, the journey cell
  reds; the scroll run before the lazy rows render: nothing is scrolled and
  the cell reds alike)

#### Scenario: The run switcher's settle shows the cursor's row

- **WHEN** the report of the project's oldest testrun opens the run switcher,
  its list holding more testruns than its box shows (its overflow read as a
  fact), and the scope is widened to every testrun; and once, widened, a
  search is typed, four ArrowDowns walk the matches and the search is cleared
  a letter at a time; each at 1440 and at 390 with touch, in each theme

- **THEN** after the toggle the cursor rests on the current testrun (its row
  read as a fact: 21 of 21 on the spec lane's world) and the row lies whole
  inside the list's box (the list scrolled 900 px at 1440, 644 at 390); after the cleared search the
  cursor rests on the testrun it walked onto and its row lies inside the box
  (262 px and 138 px under the fold on the tip before this change); with the
  scroll kept to the arrows alone both cells red with the list at scroll top 0

#### Scenario: A cleared search shows the cursor's row in the filter picker

- **WHEN** the filter picker shows the Status group at 390 with touch, in each
  theme, its list overflowing (read as a fact), "s" is typed, nine ArrowDowns
  walk the matches and the search is cleared

- **THEN** the cursor rests on the first listed row and the row lies whole
  inside the list's box (the list back at its top; on the tip before this
  change the list kept 105 px of scroll and the row sat 74 px above the top
  edge); with the settle's scroll dropped the cell reds; at 1440, where the
  list fits, nothing scrolls

#### Scenario: A narrowed search shows the cursor's row in the grouping picker

- **WHEN** the add-level picker's Label group lists more fields than its box
  shows at 390 with touch, in each theme, "label." is typed, fifteen
  ArrowDowns walk the list and "t" narrows it to a list that still overflows

- **THEN** the cursor rests on the third match and the row lies whole inside
  the list's box (on the tip before this change the list kept its scroll and
  the row sat 29 px above the top edge); with the settle's scroll dropped the
  cell reds

#### Scenario: The defect picker parks on a pickable row and shows it

- **WHEN** the defect picker's search answers one linked row first and two
  pickable rows after it, and once five linked rows first and three pickable
  ones after them (eight candidates), at 1440 with a fine pointer and at 390
  with touch, in each theme; Enter is pressed on the parked row

- **THEN** the cursor rests on the FIRST PICKABLE row (the second, then the
  sixth), named by the search and the one selected option, never on a linked
  one, and at 390 the sixth row lies whole inside the list's box (it sat the
  first row under the fold); Enter on it attaches that defect; a search whose
  every row is linked rests the cursor nowhere and Enter is quiet (on the tip
  before this change the cursor rested nowhere in both answers while later
  rows were pickable, and ArrowDown from nowhere took the linked row, where
  Enter is quiet; the park back to the first row when that row is pickable:
  the cell reds with the cursor nowhere; the park on the first row whatever
  its link: the parked row reads `aria-disabled` and the cell reds; the
  settle's scroll dropped: the 390 cell reds with the row under the fold)

#### Scenario: The hover moves the cursor and never the scroll

- **WHEN** a list overflows and the cursor rests on a row the arrows scrolled
  to, then the pointer rests on another visible row near the list's edge,
  in the grouping picker, the filter picker and the run switcher

- **THEN** the cursor moves to the pointed row and the list's scroll top does
  not move (a guard, green before this change; the scroll bound to the hover:
  the list jumps under the pointer and the cell reds)

#### Scenario: The settle's scroll in the unit tier

- **WHEN** the five components mount with their rows' `scrollIntoView`
  stubbed, where nothing lays out, and a settle comes to rest on a row (the
  milestone picker's lazy answer landing on an assigned run; the run
  switcher's scope toggled; a search cleared in the grouping and the filter
  pickers; the defect picker's answer landing on pickable rows)

- **THEN** the row the cursor rests on is the element whose `scrollIntoView`
  was called, once per settle, after its row renders (never before: the
  milestone picker's first load stubs no call until the rows exist); with the
  call dropped from a settle its cell reds, and with it moved ahead of the
  rows the cell reads no call

### Requirement: A List table's wide wrap is the containing block of its rows' positioned parts

A List table's wide wrap SHALL be the containing block of its rows'
positioned parts: a table rendered from 1024 inside a horizontal
scroll guard (`MilestonesTable.vue`'s `.tbl-wrap`, `overflow-x: auto`)
takes `position: relative` on the guard when the table holds an
absolutely positioned part (today the Milestones table's Actions head
alone: `TestRunTable.vue`'s `.tablewrap` is the other guarded List
table and holds none), so such a part (the Actions head's
screen-reader text) is clipped by the guard with the table and never
extends the document's scrollable area.
`document.documentElement.scrollWidth` SHALL equal the viewport's width
at 1024 and at every wider width, whatever the table's content (on the
tip it read 1080 in 1024 with two short-named milestones and 1228 with
a 97-character one: the screen-reader span's static position rode the
overflowing table while its containing block was the document's).

#### Scenario: The Milestones page at 1024 with a long name

- **WHEN** the Milestones page lists three milestones, one named with 97 characters, at 1024, with a mouse and with touch on
- **THEN** the document's width is the viewport's (1024), the guard alone scrolls its table, and on the touch viewport the layout width stays 1024 (on the tip the document read 1228 and the touch layout viewport widened to it); with `position: relative` dropped from the guard the document reads 1080 with the short names and 1228 with the long one

### Requirement: A ghost verb's hover keeps the family's margin on any ground

A `.tor-btn.ghost` under the pointer SHALL keep its label at the
family's margin, at least 7:1, on every ground the house paints, a
hovered row's wash under the verb included (on the tip the defect
picker's Attach verb read 4.50:1 in the dark theme on a doubled hover
wash). In the dark theme the family's hover rule SHALL paint its wash
over `--color-bg-overlay` (a `background-color` under a flat
`background-image` layer of `--color-control-bg-hover`, the entity-id
chip's shape), so the hovered verb's ground is its own wherever it
sits: on the planes that paint `--color-bg-overlay` (popovers,
dialogs, menus) the box is the one the tip painted, and off them in the
dark theme it is that same ground instead of the surface's wash: a
sheet's frame (`TorSheet.vue`'s `.tor-sheet-frame`) and a fullscreen's
(`TorFullscreen.vue`'s `.tor-fs`) paint `--color-bg-primary`, so a
hovered ghost there reads that ground too (by token: `#3b4242` to
`#465050`, its pair 8.71 to 7.08). The light theme's rule is unchanged
(its doubled pair read 10.23:1).

#### Scenario: The verb's own hover on the cursor row

- **WHEN** a ghost verb sits on a row that paints a hover wash and the pointer rests on the verb's own box, in either theme at 1440
- **THEN** the label measures at least 7:1 in the dark theme (about 7.08: the family's hovered pair on the overlay, the doubled wash hidden under the verb's ground) and in the light theme (about 10.23); with the dark rule dropped the dark pair reads about 4.50 again

#### Scenario: The hovered ghost keeps its ground off the overlay planes

- **WHEN** a ghost verb on a page's canvas, a card or a sheet's frame is under the pointer in the dark theme
- **THEN** its box reads the overlay's hovered ground (about `#465050`: on the tip the canvas's verb read `#373d3c`, a card's `#3b4242`); in the light theme the same verb's box is the surface's wash as before (the canvas's `#ced4d5`), and with the rule's dark scope dropped the light box moves

### Requirement: The contrast gate's resolver, literal readers and walk read the cascade's own shapes

The contrast gate's resolver SHALL be one chain over block maps in the
cascade's order (`web/tests/statusContrast.spec.ts`): the theme blocks
of tokens.css, brand.css and the package for the theme, then the three
sheets' top-level `:root` blocks in the same order, the package's its
`:root` blocks alone; a name resolves to the first block declaring it,
a `var()` reference through the same chain, and a name no block
declares throws. The gate's declaration reader SHALL end a declaration
on its semicolon or on its block's close (the package's minified root
blocks lost their last property: `--font-size-xs`,
`--palette-slate-night-darken-5-28` and
`--color-change-transition-duration`), and its root reader SHALL take
a sheet's top-level `:root` blocks alone: a `:root` block nested in an
at-rule is not read. The hex-hued wash's reader SHALL require one
whitespace or more between the hash token and the percentage (a hash
token glued to its percentage is no wash: the browser drops the
declaration); the two `var()` shapes of the three `color-mix` literal
regexes keep their zero-width reading, which the browser accepts. The
walk SHALL name a one-layer stack in the singular and a multi-layer
stack in the plural.

THE GATE's FILL KINDS SHALL ALSO CARRY `row-hover` on
`--color-row-bg-hover` (fix-compare-shell-contrast): the package's
eight-digit hex row-hover wash (`#1658790f` light, `#9ebff012` dark),
guarded per-kind in `compositeFill` so `row-hover` reads the eight-digit
alpha-hex literal reader (`alphaHexLiteral`) ALONE (mirroring
`diff-subtle`'s per-kind guard, never falling through the `color-mix()`
readers; `pressed` stays untouched) and composites over the row's surface
(over `--color-bg-raised`, `#eef3f5` light and `#242f32` dark; stacked
under `control-hover`, `#d4dadb` light and `#495255` dark). Any other
spelling — a six-digit opaque hex, a token-hued or two-token
`color-mix()` wash, `rgb()`, `oklch()` — skips the pair, is counted, and
reds the walk.

#### Scenario: The resolver reads the cascade's order over the three sheets

- **WHEN** a name is declared in a root block of one sheet and a theme block of another (brand's root and the package's dark block; tokens' root and the package's dark block), in the theme blocks of two sheets, in the root blocks of two sheets, or in one theme block alone
- **THEN** over synthetic maps the theme block's value wins in its theme whatever the sheet, tokens' theme block before brand's and brand's before the package's, tokens' root before brand's and brand's before the package's; a name only in the package's light block throws in the dark theme (its root map carries no theme block's name); on the tree `--color-change-transition-duration` resolves to 120ms in both themes (at the tip it threw naming `--tor-motion-fast` through both resolvers)
- **AND** with each inversion restored in turn (a root before a theme block, brand's theme before tokens', brand's root before tokens', the package's theme blocks merged into its root map) its line reds

#### Scenario: The root reader takes the top-level blocks alone and a declaration ends on its block's close

- **WHEN** tokens.css declares the five motion tokens, `--tor-shift`, `--tor-shift-pane` and `--tor-scale-pop` in the reduced-motion wall's root block and `--tor-tree-indent` in the 640 wall's
- **THEN** the reader holds their top-level values (120ms, 200ms, 320ms, 600ms, 1600ms, 4px, 8px and 24px) and no `--tor-scale-pop`; over a synthetic sheet `:root { --a: 1 } @media (x) { :root { --a: 2; --b: 3 } }` it holds `--a: 1` and no `--b`, and a declaration without its semicolon reads
- **AND** with the walls read again the fast, base and slow tokens read 80ms, draw 0ms, ambient 0s and the transition token 80ms; with the semicolon demanded again the synthetic sheet reads no `--a` and the package's root loses three names; with tokens.css dropped from the chain the transition token throws

#### Scenario: A hash token glued to its percentage is refused

- **WHEN** the hex-hued slot's literal is spelled `#8a5a0610%` or `#facc1512%` (a hash token of eight digits and a stray percent, which the browser drops: nothing painted)
- **THEN** the reader returns null and both sites skip, counted, and the walk reds; the landed literals (`#8a5a06 10%` light, `#facc15 12%` dark), a tab or a newline between, and the zero-width `var(--hue)10%` still read
- **AND** with the whitespace optional again the glued string measures a 10 percent wash

#### Scenario: The walk names a one-layer stack in the singular

- **WHEN** the third batch's walk prints its twenty-four lines
- **THEN** the eight one-layer lines (S1, S2, T1, T2 in both themes) read "on the <kind> fill over" and the sixteen others "on the <a> then <b> fills over", every ratio and composite as before
- **AND** with the plural restored the eight red the walk's line pin; with the singular everywhere the other eight sites red

#### Scenario: The row-hover fill kind composites the package's eight-digit hex wash fail-closed

- **WHEN** the contrast gate resolves `--color-row-bg-hover` in both themes and composites `row-hover` over `--color-bg-raised` (and stacked under `control-hover`)
- **THEN** light resolves `#1658790f` and dark `#9ebff012`, compositing to `#eef3f5` light and `#242f32` dark (and `#d4dadb` / `#495255` under `control-hover`); a six-digit opaque hex, a token-hued or two-token `color-mix()` wash, `rgb()`, `oklch()` or any non-eight-digit spelling on the slot skips the pair, is counted, and reds the walk
- **AND** with the per-kind guard removed from `compositeFill` so `row-hover` falls through the `color-mix()` readers as `pressed` does, a token-hued or two-token `color-mix()` wash on the slot measures instead of skipping and reds the fail-closed pin

### Requirement: TorErrorState carries a cited reference whole
`TorErrorState` SHALL accept an optional `correlationId` prop. When it is
set, the state SHALL render one line between the message and the guidance:
the label `Correlation id` and the id in the id type (`.tor-mono
.tor-nums`, on one line, never below `--tor-text-min`), the same string in
the element's `title`. The id is the server's log key, not an entity id:
it SHALL be shown whole exactly as the server sent it, never shortened,
never re-cast into a display prefix plus a tail (the entity-id registry
stays the citable kinds alone), never re-cased, and it SHALL NOT become a
copy affordance. Without the prop the state SHALL render as before, to the
pixel. The styleguide section and the chapter SHALL show and document the
prop.

#### Scenario: A 500 with a correlation id
- **WHEN** a host passes `correlation-id="4895250ed57b"` with a message and
  a guidance
- **THEN** the alert renders `Correlation id` and `4895250ed57b` in the
  mono id type between the title and the hint, the element's `title` the
  same string; with the id re-cut, re-cased, or the `title` dropped, the
  pin fails

#### Scenario: No id, no line
- **WHEN** a host passes no `correlationId`
- **THEN** the state renders exactly as before the change: the message,
  the hint when one is given, and Retry

### Requirement: A failed load's copy is derived from the thrown value by one shape
Every host of `TorErrorState` SHALL derive the state's `message`,
`guidance` and `correlationId` from the THROWN value of its failed load
through the one error-copy helper's kind table (`loadFailureCopy` in
`lib/errorText.ts`), by ONE shape: the host keeps the thrown value and
derives the copy from it (`useErrorCopy`, the composable: a holder for
the thrown value, the derived copy, a way to record and a way to clear —
the projects store's getter is the same shape in a store), never a
message flattened at the catch, never a literal hint or a literal
operation handed to the state. (The one standing exception is a surface's
own credential sentence the shell spec names as truer than the
reachability hint — the storage view's admin-plane pair on a 401 and a
403; the styleguide's exhibit is a showcase, not a host.) Each host SHALL
name its operation once, as the composable's `what` ("<Thing>
unavailable", sentence case). Two calls of the composable SHALL share no
state. The chapter (`web/styleguide/TorErrorState.md`) SHALL document the
shape and SHALL carry no sentence deferring the kind to another change.

#### Scenario: A host keeps the thrown value
- **WHEN** a host's read fails with a 500 carrying the correlation
  sentence and the host recorded the thrown value
- **THEN** the state renders "server error (500)" under its `what` with
  the id line; with the host flattening the value to its message before
  the helper, the id line is lost and the pin fails

#### Scenario: Two hosts on one page fail independently
- **WHEN** two components on one page each call `useErrorCopy` and only
  the first's read fails
- **THEN** the first renders its error state and the second renders
  none; a holder shared between the two fails the pin

#### Scenario: A thrown value with no status
- **WHEN** a host's read fails with a thrown value that carries no HTTP
  status and its own guidance
- **THEN** the state renders "<what>: <the message>" with the guidance
  verbatim and no reachability hint; with a thrown value that carries
  none, the message alone and no hint; with the carried guidance dropped
  or an invented hint worn, the pin fails

### Requirement: TorErrorState takes its host's actions

`TorErrorState` SHALL offer an `actions` slot that stands in Retry's place. With
the slot filled it SHALL render the host's verbs and no Retry; without it the
state SHALL render as before, to the pixel. A host SHALL fill the slot only for
a failure that asking again cannot cure. The styleguide section and the chapter
SHALL show and document the slot.

#### Scenario: The host's verbs replace Retry
- **WHEN** a host fills `actions` with two verbs
- **THEN** the alert holds the two verbs and no Retry button; with the slot
  empty it holds Retry and nothing else

### Requirement: A field whose frame shows focus shows one ring

A text input inside a frame that takes the focus colour on its border SHALL
NOT draw the global focus outline as well. The exemption SHALL be one class in
`base.css` beside `.tor-ring-inset`, with its own forced-colours fallback, and
never a focus rule in a component. The filter bar's text input is its first
site.

#### Scenario: The focused filter field
- **WHEN** the filter's text input is focused by keyboard, in the light and in
  the dark theme, and under forced colours
- **THEN** the field's border reads the focus ring colour and the input's
  outline style reads none; under forced colours the input shows a system
  outline; with the class dropped from the input two rings paint

### Requirement: A pane head's actions are never the part that is cut

From 1024 up, a level-1 `TorPaneHeader`'s `actions` cluster SHALL keep its
full width and SHALL end inside the header's own box, whatever `nav`
holds. When the top row has too little room, the `nav` side SHALL be the
one that gives way. Below 1024 the wrapping row is unchanged.

#### Scenario: A nav too long for the row

- **WHEN** a level-1 header in a 340 px pane holds a `nav` wider than the
  room its actions leave
- **THEN** the last control in `actions` ends inside the header's box and
  takes a click at its centre

### Requirement: Native controls take the app's font

Every `button`, `input`, `select` and `textarea` SHALL inherit the font and the
ink of its surroundings unless its own class sets them. No visible control SHALL
compute to a font family outside `--tor-font-ui` and `--tor-font-mono`, and none
SHALL show the browser's own `outset` border.

#### Scenario: Settings, Preferences and the styleguide

- **WHEN** every section of Settings, Preferences and the styleguide is open at
  1440, in either theme
- **THEN** each visible native control computes to one of the two families and to
  no `outset` border; with the shared rule dropped, the order buttons in Labels
  and the switches in Appearance compute to Arial

#### Scenario: The Labels buttons are the house button

- **WHEN** a maintainer opens Settings, Labels and properties with a draft label
  kind listed
- **THEN** "Confirm" and the reload button read as small ghost buttons of the
  house, and the reload button has the accessible name "Reload the registry"

### Requirement: A live neutral control is raised and bordered

A live control without an accent, a status or a danger fill SHALL, where it
paints a box, rest on `--color-bg-raised` with its border in
`--color-border-default`, or in the quieter or dashed border its own class sets.
This SHALL hold for buttons, text fields and selects in both themes. A field,
chip or card whose own sheet paints a page surface keeps it. The grey
control fill SHALL NOT be the resting fill of a live control. A segmented
control's trough, a static chip and the pointer's hover wash keep it: under the
pointer a button SHALL still show its wash. A count or
badge inside a live control SHALL keep a fill that differs from the control's. A
select's chevron SHALL read at least 3:1.

#### Scenario: The head of Test runs

- **WHEN** Test runs renders at 1440 in either theme
- **THEN** "Show hidden", "CSV" and the project select rest on the raised surface
  (`#fcfdfd` light, `#1b2424` dark) with a visible border, and the select's
  chevron reads about 8.08:1 light and 8.70:1 dark; with the shared binding
  dropped they rest on `#d6dcdd` and `#2d3332` again

#### Scenario: A count inside a live chip

- **WHEN** run compare shows a chip with a count, "Added 4"
- **THEN** the count's capsule has another fill than the chip, and the number
  reads at least 4.5:1 on it

#### Scenario: A bare button keeps its hover wash

- **WHEN** the pointer rests on a borderless row button, such as a collapsible head
  in run compare, in either theme
- **THEN** the button shows the grey control fill, as before this change

#### Scenario: A static chip stays grey

- **WHEN** a list has no grouping and its bar reads "Group by: None"
- **THEN** "None", which takes no action, keeps the grey control fill

### Requirement: A disabled control reads as off and can be read

A disabled control that has a box SHALL rest on the grey control fill, with no
visible border and no opacity, its ink in `--color-text-secondary` at 4.5:1 or
more on every surface in both themes. A disabled primary button SHALL take the
same form. A disabled tab, menu item, icon button, count chip or bare Cancel or Edit verb SHALL be dimmed
whole, its ink at 3:1 or more in every part, and SHALL gain no box. A disabled
control that is pressed or checked SHALL keep its chosen fill, its ink at 4.5:1 or
more, except a count chip, which dims whole. A disabled select SHALL NOT
be lighter than a live one in the light theme. `TorInput`'s and the detector
editor's read-only text form, native checkboxes and radios, and `aria-disabled`
elements keep the forms ruled for them.

#### Scenario: A button that waits for a name

- **WHEN** Settings, Spaces shows "Create space" with the name field empty, in
  either theme
- **THEN** the button has the grey fill and no visible border, and its label
  reads at least 4.5:1 (about 5.94:1 light and 7.07:1 dark); once a name is typed
  it takes its live look

#### Scenario: Live and disabled selects

- **WHEN** a live select and a disabled one stand on the same surface
- **THEN** the live one is raised with a border and the disabled one grey without,
  in both themes; in the light theme the disabled one no longer reads `#fafafc`

#### Scenario: The first row cannot move up

- **WHEN** Settings, Labels lists the kinds, and "Move up" on the first row is
  disabled
- **THEN** its icon reads at least 3:1 (it read 1.50:1 light and 1.82:1 dark), is
  dimmer than "Move down" beside it, and has no box

#### Scenario: A reader without the right to edit sees the choice

- **WHEN** a project setting's mode switch is disabled because the reader may not
  edit it
- **THEN** the chosen segment keeps its accent fill and the others do not, and its
  label reads at least 4.5:1

#### Scenario: A zero count dims whole

- **WHEN** run compare has no newly failing pair
- **THEN** the disabled chip "Newly failing 0" is dimmed together with its red
  badge, and its label reads at least 3:1

### Requirement: Every control answers a finger over 44 px

Every live control of the views below SHALL answer a tap over at least 44 px of
height under `(pointer: coarse)` at 390 and at 820 px wide, and one without visible text over at
least 44 px of width too, measured where the tap lands: from its centre, 1 px at a
time, while `document.elementFromPoint` answers with the control. Its painted box
SHALL NOT change: the hit area grows, not the control; a row that is itself the control
and an icon that stands 44 px wide among neighbours are the two exceptions, and in Settings
four places where controls stand in a grid or in a row of small fields: the icon picker's
icons, a report tab's chip, Link types' order pair, and its open or closed label and remove verb;
and under openspec fix-touch-floors-rest a tile's bar in the board's editor, which stands taller
under a finger, the wide tables' rows and heads (45 and 46 under a finger), a project card's trend
link and the test's links in a defect's Provenance (Created from, Last found; 44 tall), and the Test runs tab's rows and
heads in a pane of 767 px or less, with a mouse as with a finger. In Settings and Preferences a text field MAY give or take width where its line is laid out anew, and a switch's segment MAY widen, or below 360 give up side padding, to keep its label on one line. Three things are exempt: a
disabled control, a link inside a sentence, and a link whose whole row opens the same
page and stands 44 px tall or more. A row that is itself the control SHALL stand at least 44 px tall by its own box,
its stretched link's share included where the row wears a hairline.

THE MEASURE READS FOUR THINGS MORE (openspec fix-touch-floors-rest, K2): the row of a
dropdown menu is a control; a row wholly covered by its own controls is left to them; a
card's or a row's link is walked from a point no other control holds; and a link is exempt
by its row only where a tap on the row opens the same page and the row is 44 px tall or
more.

The shared controls SHALL carry the floor themselves, so a new use needs nothing: the
button family (`.tor-btn`, `.tor-verb`), the copy button, the failed states' Retry, the
dialog's close, the page head's description button, the zen pill, a toast's close,
`TorListRow`.

| Lot | Views |
|---|---|
| 1 | the shared controls wherever they stand; the shell; the sign-in form; the Projects, space, boards, Test runs, Test cases, Milestones' narrow and storage rows; Detach; History's run toggle; both sort menus |
| 2 | the report, the result view, the external result, the compare views |
| 3 | Milestones, the test case page, the defect page and sheet (its Test runs tab, the split strip's cross, the confidence link and the driving defect's link are `fix-touch-floors-rest`'s), the list heads, the section strips of Settings and Preferences |
| `fix-touch-floors-settings` | every section of Settings, at both scopes, and of Preferences |
| `fix-touch-floors-rest` | the boards, Manage and the editor, at 390, 820 and 1024; the defect's Test runs tab and its page's three controls, at 390 and 820; the filter bar's conditions wherever it renders, at 390 and 820; every wide page at 1024, 1180 and 1440 with touch on, the rail expanded and collapsed |
| `fix-touch-rest` | from 1024 up with touch on, the rail expanded and collapsed: the compare heads' back links, History's run toggle under defect chips, the comment editor's tools, a suggestion draft's Save, a twin's Copy fingerprint, and the wide census's status chips, case names and run links; at 390 and up, the pattern editor's Regex helper while the split strip is open |

A control still owed by a later lot or a named change SHALL stand on the cell's own
list with its owner, and a listed control that meets the floor SHALL red the cell, so
the list only shrinks. After openspec fix-touch-rest it SHALL hold nothing.

#### Scenario: The sweep of a view
- **WHEN** a view of a landed lot renders at 390 and at 820 with touch on, at rest and
  with its menus and dialogs open
- **THEN** every live control meets the floor or stands on the list with its owner; the
  family's selector removed from the band's rule reds the cell naming the dialogs' verbs

#### Scenario: The look is kept
- **WHEN** the same controls are read on a coarse pointer before and after
- **THEN** each painted box is equal, but for the exceptions named above; Detach given a
  44 px box reds the cell

#### Scenario: A row under a hairline
- **WHEN** the Projects list renders on a coarse pointer
- **THEN** each row's link answers over 44 px; a row 44 px tall with the hairline counted
  in it leaves the link 43 and reds the cell

#### Scenario: A tap in the band
- **WHEN** a finger lands 1 px inside the band's edge, outside the paint, of Detach, the
  theme switch, Retry, History's run toggle, Sign in and a dialog's Cancel
- **THEN** each does what a tap at its centre does

#### Scenario: A mouse sees no difference
- **WHEN** the same views render at 1440 with a fine pointer
- **THEN** no control's box differs, no band is drawn, and the visual baselines pass
  unchanged; the Test runs tab in a pane of 767 px or less is the one exception, its layout
  following the pane with a mouse as with a finger (openspec fix-touch-floors-rest)

#### Scenario: The measure's four readings

- **WHEN** the sweep reads a page with a dropdown open, a list row and a table row that
  carry their own controls, and a card whose link covers it, at 390 and at 820 with touch on
- **THEN** each menu row is read as a control and answers 44 px tall; the row covered by
  its controls is left to them and is no finding; the card's link is walked from a point
  no other control holds; and a link whose row opens the same page is exempt only while
  that row stands 44 px tall or more

#### Scenario: The controls the lists still owed
- **WHEN** the nine controls of the `fix-touch-rest` line render at 1024, 1180 and 1440 with touch on, the
  rail expanded and collapsed, the Regex helper at 390 and 820 too
- **THEN** each answers over 44 px, the comment editor's tools over 44 px of width too, and no point of a
  neighbour's paint answers to it; the room or the band of any one taken away reds its view, but for the census chips' room, which the seed's one line of chips does not need for a tap: the cell that reads the filter's box reds instead

#### Scenario: The owed list is empty
- **WHEN** the sweep runs on every view with no control on the owed list
- **THEN** it is green; a control below the floor reds its view and names itself

### Requirement: A touch band never takes a neighbour's tap

Every point inside a control's own painted box SHALL answer to that control, whatever
bands stand near it; where a control stands on a row or in a field that is itself a
control, the points of its paint and of its hit area are its own. Where two controls stand closer than their bands reach, a coarse
pointer SHALL get more room between them; the band SHALL NOT be cut short, and no
control SHALL give up part of its own paint.

#### Scenario: Two lines of small controls
- **WHEN** Settings, Labels and properties renders at 390 with touch on and a kind's offers
  ("metadata", "tree", "filter facet", "case label") wrap onto two lines
- **THEN** 25 points spread inside each offer all answer to it, and each answers over 44 px;
  with 6 px between the lines instead of 22, the lower line's band covers the lowest 5 px
  of the upper offers and the cell reds

#### Scenario: Two verbs of one entry
- **WHEN** Settings, Labels and properties renders at 390 with touch on and a key's Confirm
  and Hide stand on its last line
- **THEN** 25 points spread inside Confirm all answer to Confirm, and both verbs answer
  over 44 px; with the line narrowed by the cell at runtime until the two wrap, the same holds, and with the room between the two lines taken away points of Confirm answer to Hide and the cell reds

#### Scenario: Two icons side by side
- **WHEN** the top bar renders at 820 with touch on
- **THEN** the account chip and the theme switch each answer over 44 by 44, and neither
  answers inside the other's paint

### Requirement: A placeholder has the shape of what it stands for

`TorSkeleton` SHALL draw one of six shapes, chosen by its host: `table` (columns under a
head row), `rows` (two-line list rows), `detail` (a title, a line of facts, sections),
`lines` (text), `board` (a title and cards) and `cards` (a grid of cards in the columns of
the cards to come: Projects from 1024 up). A host SHALL choose the shape of the
content that follows. Below 1024, where a List shows two-line rows, the `table` shape
SHALL draw the `rows` form by itself. How many rows a placeholder draws SHALL be its host's
constant, eight by default, and SHALL NOT follow or suggest the length of the list to come.
One place draws a number it has read: "The failed tests hold their place on a phone".

The blocks SHALL be hidden from assistive technology. Beside them SHALL stand the word
"Loading…", for assistive technology only, in a region that carries `aria-busy`; the
region SHALL NOT be a live region.

One shared class SHALL give every placeholder block its fill, `--color-border-default`
(on `--color-bg-primary` 1.40:1 in light and 1.93:1 in dark), and its one motion, a
change of opacity. Under reduced motion the blocks SHALL stand still. When the content
arrives it SHALL take the placeholder's place without an entrance of its own.

#### Scenario: A list on a phone
- **WHEN** Test runs opens at 390 and its first read has not answered
- **THEN** the placeholder shows rows and no columns; at 1440 it shows columns; the
  columns at 390 red the cell

#### Scenario: A list of 37 rows
- **WHEN** Test cases opens, its first read has not answered, and the project holds 37
- **THEN** eight rows stand, as they do for a project of 2; a row count taken from a read reds
  the cell

#### Scenario: A page that is no table
- **WHEN** the test case page opens and its reads have not answered
- **THEN** the placeholder shows a title, facts and sections, and no columns

#### Scenario: Reduced motion
- **WHEN** reduced motion is on and a placeholder stands
- **THEN** no animation runs on it, and "Loading…" can be read by assistive technology

### Requirement: A loading line reads as one sentence

Where a part is too small for a shape it SHALL show one line that names what is being
read: a verb and its object in sentence case, ended by the ellipsis character, in
`--color-text-muted`, on an element with `aria-busy`. A loading line SHALL draw no live dot:
the dot says live, and a part that waits is not live. The progress of a list's walk, in its
count line or under its rows ("loading 25 of 60"), keeps its words.

The `aria-busy` SHALL be on the line's own element or on a region above it that waits for
the same part, and SHALL hold only while that part waits: an element that outlives the
wait, to show an answer or a failure, SHALL NOT stay busy. A line in a popover, a sheet or
a dialog is a loading line like any other, and so is a button's word while it loads more
of a list ("Loading more…"). These are not loading lines: a button's word for any other
action of its own ("Saving…", "Refreshing…"), a verb that opens a further step ("Merge…"),
the mark of a shortened text, a `title` or `placeholder` attribute, an option's label in a
select, a line hidden from assistive technology, and a redirect that reads nothing.

#### Scenario: A small part of a page
- **WHEN** the defect's run timeline has not answered
- **THEN** its section reads "Loading the run timeline…"; the same words in lower case red
  the scan

#### Scenario: The notes of the defect comparison
- **WHEN** a defect's compare view opens and its case runs have not arrived
- **THEN** the note reads "Gathering the case runs…" and no live dot stands before it; the dot
  back reds the scan

#### Scenario: A line anywhere in the app
- **WHEN** a settings section, a preferences section or a popover has not had its answer
- **THEN** its loading line is on or under a busy element; the attribute dropped reds the
  scan, which names the file

#### Scenario: A note that outlives the wait
- **WHEN** a detection policy's candidates read is pending, and then fails
- **THEN** the row that says it is being checked is busy and a built-in window's row is
  not; after the failure neither is; a static attribute reds the cell

#### Scenario: The projects list fails under Virtual projects
- **WHEN** the projects read fails while the section's "Loading projects" line stands
- **THEN** the line is not busy; a static attribute reds the cell

### Requirement: A column head has one form

A table's column heads SHALL be sentence case at `--tor-text-xs`, weight 500, in
`--color-text-muted`, with no letter-spacing, a sortable head's control included. The
head's padding, its band and its sort control are the host's. The rule reaches Test runs
flat and grouped, the projects table, Storage, the wide Defects table and the dashboards'
table widget (`WidgetRenderer`'s `.wtable th`), which join the tables that already wear
it. The compare pages' own tables (`ParamVariantTable`'s `.pvt-h`,
`CompareModeView`'s `.cmv-pdelta-table th`), under the report's type scale, are
not under this rule: they are UX24's returned item, after `fix-touch-floors` lot 2.

#### Scenario: Six tables beside Milestones

- **WHEN** Test runs, Test runs grouped, the projects table, Storage, the wide Defects
  table and a dashboard widget in its table form render at 1440
- **THEN** each visible head computes the size, weight, colour, case and tracking of the
  Milestones table's heads, and no head's height moves

### Requirement: A status has two forms, one for rows and one for heads

A test status or a verdict in a row of a list or a table SHALL be the dot and the word
(`TorStatusLabel`). In the head of a page, a pane or a card it SHALL be the filled pill
(`TorStatusChip`). There SHALL be no third form. The report's tree, whose status is
Allure's icon (hard rule 6), is not under this rule; nor is a count pill or a chart mark.
The pattern editor's preview (`PatternEditor`) and the report comparison's list
(`ReportCompareView`) still wear the pill in a row: they are UX24's returned rows, a small
change of their own after `fix-touch-floors` lot 2 and `fix-loading-states` lot 3. A
milestone's verdict SHALL keep its own words, its lock when frozen and its title; a
verdict with nothing measured ("no case data") SHALL wear the neutral hollow mark and no
status colour. A lifecycle word, a triage chip, a match tag and a defect's glyph are not
statuses under this rule.

#### Scenario: The rows

- **WHEN** Milestones with an open census and Unassigned runs render
- **THEN** every status in their rows is a dot and a word, with no fill and no border

#### Scenario: The heads

- **WHEN** a test run's report and a run's card render
- **THEN** the status in their heads is the filled pill

#### Scenario: A milestone without case data

- **WHEN** a milestone has no measured test case
- **THEN** its verdict reads "no case data" beside the hollow neutral mark, not in the
  colour of "unknown"

### Requirement: A column head stands on its cells' side

In a table whose number cells are right-aligned, the head of such a column SHALL be
right-aligned too: it takes the cells' class, and the host's `th.num` rule says so. A
sortable head's control SHALL move whole: its word and its mark end at the values' edge.
A head over left-aligned cells SHALL stay left. The rule reaches the wide Defects
table's Count and Cases heads and Test runs grouped's Duration head; in a grouped list a
group head's cell of a number column SHALL stand on the same side as the run rows' cells
under it. The rule reaches the tables under the form above; the compare pages' own tables are not under it: `ParamVariantTable`'s Duration head (`.pvt-h-dur`) stands left over its right-aligned cells today, UX24's returned item, a small change of their own.

#### Scenario: The three heads and the dash

- **WHEN** the wide Defects table and Test runs grouped render at 1440
- **THEN** the Count, Cases and Duration heads compute the text alignment of the cells
  under them, and the group head's Duration cell that of the run rows' cells

### Requirement: An off row is quiet by its ink

A row of a Settings or Preferences table that is off, muted or hidden SHALL say so by a word and
by its ink: its name, its values and its column words SHALL wear `--color-text-muted`, and nothing
in the row SHALL be dimmed by opacity. Every text of the row SHALL read at least 4.5:1 in both
themes, under the pointer too. Its verbs, icons and chips SHALL keep the ink and the ground they
have in a live row. One shared rule SHALL carry this for My notifications, Requirement sources at
both scopes and Milestone sources; a hidden kind in Label kinds SHALL wear the same ink on its key
and its display name. A row that is being saved or dragged, and a disabled control, keep their
own rules.

#### Scenario: A muted subscription
- **WHEN** Preferences, Notifications shows a muted subscription at 1440, and at 390 with touch
  on, in either theme
- **THEN** each of its words reads at least 4.5:1 (the column's word read 2.04:1 in light), and
  "Unmute" has the ink and the ground of "Mute"; an opacity of 0.5 back on the row reds the cell

#### Scenario: A source or a rule that is off
- **WHEN** Requirement sources, at either scope, or Milestone sources holds an entry that is off
- **THEN** its name wears the muted ink, a live entry's does not, and "Off" and Delete are as live
  as in any other row

#### Scenario: A hidden kind under the pointer
- **WHEN** the pointer rests on the display name of a hidden kind in Label kinds
- **THEN** the name reads at least 4.5:1 on its hover fill; the muted ink kept there reads 4.09:1
  in light and reds the cell

### Requirement: A Settings table follows its own room

From 1024 up My notifications, My tokens, Label kinds, the property keys and a project's Milestone sources SHALL be
drawn as rows while the box that holds them is narrower than 664 px, in the row layout they have at
640 and below, with its roles, words and floors; from 664 px of room they SHALL be tables.
From 1024 up no column and no verb of the five SHALL be cut, with a mouse or under a finger. A value
that cannot break (a project's id of 40 characters) MAY still widen a table; the page then scrolls to
its verb. In My tokens the dates of the Activity column SHALL wrap between each other, and a gap
SHALL part each from the next; a date SHALL break inside itself only where its lane is narrower than
the date (a phone of 320). The declarations of the row layout SHALL be the same in each place they stand.

#### Scenario: A laptop at 1024
- **WHEN** the five tables render at 1024
- **THEN** each is rows, no wider than its box, and every verb stands inside it (My tokens stood
  329 px past it, with both Revokes out of sight); the container's name dropped from a host reds
  the cell for that table

#### Scenario: The global Milestone sources at 1024
- **WHEN** the global Milestone sources renders at 1024 and at 1180, with a mouse and with touch on
- **THEN** it stays a table and is not cut; the container's name on both scopes reds the cell

#### Scenario: My tokens at 1280
- **WHEN** My tokens renders at 1280 with a token of three scopes, two projects and three dates
- **THEN** it is a table, Revoke answers at its centre, and no date is broken; the dates kept on one
  line red the cell

#### Scenario: My tokens on a phone
- **WHEN** My tokens renders at 390 with touch on, with the same token
- **THEN** each of its three dates stands whole on one line (the last stood on two)

#### Scenario: Under a finger at the line
- **WHEN** Label kinds renders with touch on and 663 px of room, and then with 664
- **THEN** it is rows, then a table, and is cut in neither

#### Scenario: The property keys at 1024
- **WHEN** the property keys render at 1024, and then with 663 and 664 px of room, with a mouse and
  with touch on, each with keys whose table needs 580 px with a mouse and 651 with touch
- **THEN** they are rows at 1024 and at 663 and a table at 664, every verb stands inside the card (8
  stood outside it at 1024) and the page does not scroll sideways

### Requirement: The confirm strip carries its own ground

`ConsequenceStrip` in its amber tone SHALL paint an opaque ground, mixed from the amber and
`--color-bg-primary`, so that its sentence, its own or one its host puts in the slot, reads at
least 4.5:1 in both themes on whatever surface the strip stands. The plain tone keeps its ground.

#### Scenario: A question on the page's ground
- **WHEN** Delete is pressed on a global requirement source, in the light theme
- **THEN** the sentence reads at least 4.5:1 (it read 4.38:1), as it does for a project's source,
  whose table stands on a card; the translucent wash back reds the cell

### Requirement: A dropdown menu's rows stand 44 under a finger

Under `@media (pointer: coarse)` every row of every dropdown menu SHALL stand 44 px tall by
its own box, by one rule in `base.css` over the menu library's option class, and SHALL be
read as a control by the floors' sweep. With a fine pointer a row SHALL keep today's height
and the desktop baselines SHALL stay byte-identical. A menu whose rows grow taller than its
room SHALL scroll inside the popover engine, never clip a row.

#### Scenario: A menu's rows under a finger

- **WHEN** a dashboard tab's menu, the refresh menu, Manage's row menu and a widget's menu
  open at 390, 820 and 1024 with touch on
- **THEN** every row's box is at least 44 px tall and a tap 1 px inside a row's top edge
  chooses it; on the tip the rows were 34 px tall; at 1440 with a mouse they are 34 and the
  shot is unchanged

### Requirement: The wide tables' rows stand 45 under a finger

From 1024 up, under `@media (pointer: coarse)`, a `TorListRow` SHALL stand at least 45 px
tall as a table row and a head that sorts 46, on Test runs, Projects, Storage and Defects. A
link whose whole row opens the same page SHALL be exempt only where that row stands 44 px
tall or more. In Defects the row itself SHALL take no tap, so its title SHALL
carry the band, its checkbox SHALL stand 44 wide, and its Status cell SHALL be a plain cell,
level with the title. A link or a row that opens another page than its row SHALL NOT be
exempt. With a fine pointer every row and head SHALL keep today's height.

#### Scenario: The tables at 1024 with touch

- **WHEN** Test runs, Projects (as a list), Storage and Defects render at 1024, 1180 and
  1440 with touch on
- **THEN** every body row is at least 45 px tall and every sorting head 46; in Defects the
  Status words stand level with the title and the checkbox answers 44 wide; on the tip the
  heads were 36.5 and the rows 34 to 40; at 1440 with a mouse the rows are as today

#### Scenario: The list's keyboard help under a finger

- **WHEN** the Defects list renders at 1024 with touch on
- **THEN** its head's verbs do not lie over each other or the live dot and its keyboard
  help is not drawn, while `?` still opens it from a keyboard; with a mouse the help is
  drawn as today

### Requirement: The rail's collapse toggle under a finger

From 1024 up, under `@media (pointer: coarse)`, the rail's collapse toggle SHALL answer over 44 by
44 with the rail expanded and collapsed, and no point of another control SHALL answer to it. While
the rail is expanded its paint of 28 SHALL keep its place on the divider and wear the house square
(`tor-hit-square`). While the rail is collapsed its paint SHALL stand 3 px further right than with a
fine pointer, its target SHALL reach from x 50 to 94 and y 4 to 48, the topbar's left padding SHALL
grow 14 px, no glyph of the rail SHALL move, and the brand beside the toggle SHALL answer over 44 px
of width (openspec fix-touch-floors-rest, Q8, ruled by the owner's word of 2026-12-30:
"Do the changes u recommend."). Below 1024 the toggle stays hidden, as today. With a fine pointer
the rail, expanded and collapsed, SHALL be as today, byte-identical.

#### Scenario: The toggle of the expanded rail

- **WHEN** any wide page renders at 1024, 1180 and 1440 with touch on, the rail expanded
- **THEN** the toggle answers 44 by 44, a tap 1 px inside the edge of its target collapses the
  rail, and all 25 points of the brand, the root crumb and the first item of the list answer to
  their own controls; on the tip the toggle answered 28 by 28; with a mouse the rail is as
  today and the G1 cell holds

#### Scenario: The toggle of the collapsed rail

- **WHEN** any wide page renders at 1024, 1180 and 1440 with touch on, the rail collapsed
- **THEN** the toggle answers 44 by 44, a tap 1 px inside each of the four edges of its target
  expands the rail, all 25 points of the brand and the root crumb answer to their own controls,
  the brand answers 44 wide, the breadcrumb starts at 94 and the page's title at 80, and the
  rail's glyphs stand where they stand with a fine pointer; on the tip the toggle answered 28 by
  28 and the brand 41 wide

