## MODIFIED Requirements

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
live dot, its refresh verb, zen, the keyboard help and the one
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

### Requirement: Grouping levels are one primitive

Every surface that groups its rows by a dimension SHALL render its
grouping through ONE `TorGroupLevels` primitive placed in its
`TorFilterBar` quick slot (the board's filter bar, the Test runs list,
the Defects registry and the Cases list): the "Group by" label, one chip per level
(at most three, or the surface's ceiling) joined by a muted `›`, an
add-level button (at three levels it opens the gallery and the star
alone, no dimension), and a remove button beside every chip's pick
button as its sibling (never nested). Each chip SHALL re-pick its own
level through `TorGroupByPicker`. A chip's picker SHALL list dimensions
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
shared `.tor-hit` extension (the 44px coarse hit floor). The URL state
SHALL stay `?group_by=` with the levels comma-joined in order, or the
surface's own law where it has one. At zero levels the control SHALL
read "Group by: None" in the anatomy's copy law, its accessible name
alike. A surface whose dimensions are not run dimensions SHALL pass
them as the primitive's `groups` (a `PickerGroup[]`) and MAY pass its
ceiling as `maxLevels` (openspec unify-defects-runs-look, Q2, RULED by the owner's word of 2026-12-07); on a host vocabulary the control SHALL read no run
registry: its pickers SHALL list the host's dimensions and "No grouping"
alone (no Favorites, Recent or Templates), the add button SHALL render
only under the ceiling, no grouping preset SHALL be fetched and no
Recent value SHALL be written. Under `compact` on a host vocabulary
the control SHALL keep its None chip and drop the add button's word
alone (the Defects pane at 360px reads "Group by: None" with its add
glyph at zero levels); Test runs' and the dashboards' compact form is
unchanged (openspec unify-defects-runs-look).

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

## ADDED Requirements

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
