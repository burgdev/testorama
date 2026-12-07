## MODIFIED Requirements

### Requirement: The Group by control rides the quick slot and the URL

The registry's Group by control SHALL be the one `TorGroupLevels`
primitive, rendered inside its `TorFilterBar`'s `quick` slot at every
tier, on the registry's own dimensions (Status, Category and Test case)
with a ceiling of three levels (openspec unify-defects-runs-look, Q2,
PENDING THE OWNER'S WORD). It SHALL list no run dimension (no verdict,
lifecycle, env or build), no Favorites, Recent or Templates section;
it SHALL fetch no grouping preset and write no Recent value. Its state
SHALL be the host's: on the Defects page the URL's `?group_by=` in the
levels grammar (comma-joined, in order; a lone key as before; an
absent or empty value reads None; an unknown key drops, and a value of
unknown keys alone reads None); a host that passes no grouping (the
report's Defects tab) leaves it to the lane's own memory, which a pick
writes and which dies with the lane's mount. The hand `button.groupctl`
and its popover SHALL NOT render, the rail inside the scroller SHALL NOT
render, and no session storage key SHALL hold the grouping on any host.
The groups SHALL nest by level: level 1 the outer groups, each able to
hold subgroups and rows; a row with no key at a level SHALL attach to
the nearest ancestor group it names, never to an "Unknown" group;
Status groups SHALL keep the lifecycle order at every level and the
others sort by label. A Status group SHALL start expanded for Suggested
and Open alone, at every level, and every other group SHALL start
expanded. Whenever Status is a level the row's state glyph SHALL drop
while its state fact stays (the Open lane holds New and Open alike) and
the status chip row SHALL drop, its active-chip affordance standing.
The count line's grouping fact SHALL count the level-1 groups.

#### Scenario: a grouped deep link

- **WHEN** the registry opens at `?group_by=status`

- **THEN** the control's chips read "Status", its pickers mark Status,
  the groups render with the chip row dropped and no row's state glyph,
  and a reload keeps the grouping

#### Scenario: a two-level deep link

- **WHEN** the registry opens at `?group_by=status,category`

- **THEN** the chips read "Status › Category", the URL keeps the comma
  grammar through a reload, each Status group holds its Category
  subgroups, and the count line reads "in N groups" with N the Status
  groups

#### Scenario: a row with no key at its level

- **WHEN** a Suggested row carries no category under
  `?group_by=status,category`

- **THEN** the row renders directly under its Suggested group, after
  that group's Category subgroups, and no group reads "Unknown"

#### Scenario: an unknown key

- **WHEN** the registry opens at `?group_by=branch`

- **THEN** the control reads None and the ungrouped list renders, and
  session storage holds no `tor.defects.groupBy:` key

#### Scenario: a host with no grouping URL

- **WHEN** the report's Defects tab mounts the lane with no `groupBy`
  and the viewer picks Status

- **THEN** the rows render in their groups, the chips read "Status",
  the report's URL carries no `group_by`, and session storage holds no
  `tor.defects.groupBy:` key

#### Scenario: no run vocabulary leaks in or out

- **WHEN** a viewer opens either picker on the Defects page, picks a
  level and removes it

- **THEN** the pickers list Status, Category, Test case and "No
  grouping" alone, no request reaches the grouping presets endpoint, and
  the stored `grouping_recent` preference is what it was

#### Scenario: the ceiling

- **WHEN** three levels are set on the Defects page

- **THEN** no add button renders and no fourth level can be picked

### Requirement: The registry's head converges on the List's

The registry's pane head SHALL keep `TorPaneHeader` at level 1 and
SHALL pass `size="xl"`: its h1 reads the List master's rule
(`--tor-text-xl`/600/`--tor-tracking-tight`, one line) at every tier,
and no other pane head's size moves (openspec unify-defects-runs-look,
Q1 (a), PENDING THE OWNER'S WORD). The head SHALL gain a manual refresh
beside the live dot at every tier (the control height, the
coarse-pointer hit pseudo, its label "Refresh defects"; the Defects
page: the report's Defects tab passes no live dot and renders no
refresh) that runs the live classify path: an arrival lands in place
only at the top of the list with the pointer clear and otherwise waits
at the new-items pill. The one more-menu SHALL read "Defects menu" and
each of its items SHALL wear a registered glyph; zen and the keyboard
help SHALL ride that menu below 1024. The count line SHALL read the
total and the reference's facts: "in N groups" under grouping (N the
level-1 groups) and "loading N of M" while the walk runs; the lane
breakdown SHALL NOT repeat in it (the status chips are that breakdown,
as badges). The sort trigger SHALL take the Test runs list's grammar
(one control, "Sort: <key>", the direction arrow, a menu of keys and the
direction pair) and SHALL lead the quick row. The filter placeholder
SHALL read "Search: words, status==open" (one line that fits the field
at 360, at 390 and in the 1440 split) while its accessible label keeps
the whole promise.

#### Scenario: the head beside the reference

- **WHEN** the registry and the Test runs list render at 1440 and at
  390

- **THEN** both h1s compute `--tor-text-xl` at 600, both heads carry a
  refresh verb at the control height, both sort triggers read "Sort:
  <key>" with an arrow at the control height, and the registry's count
  line reads "4 defects" flat and "4 defects · in 2 groups" grouped

#### Scenario: the other pane heads do not move

- **WHEN** the report, Cases and a compare view render their level-1
  heads beside the registry's

- **THEN** Defects' h1 alone reads the List's size, and the count line
  is one line high in the 360px pane

#### Scenario: the compact head stays one row

- **WHEN** the registry renders at 390 with nothing selected

- **THEN** the h1, the Overview verb, the Select verb, the live dot, the
  refresh and the one menu share one row, and the count line sits under
  it spanning the width

### Requirement: The registry tree ARIA structure

The registry list SHALL be a `role="tree"`. A group header list item
SHALL be a `TorListRow` with `separated` whose root is `role="treeitem"`
carrying `aria-level` (the group's depth plus one: 1 for an outer
group, 2 for a subgroup), `aria-expanded` (true or false, never absent)
and `aria-controls` naming the group's rendered child groups and rows
(design-system law L30); the toggle in its title slot SHALL be the
activation target without its own expanded state, and its meta slot
SHALL read the pluralized count ("2 defects") and then the lane
breakdown of a group that mixes lanes ("2 open · 1 suggested"); no sums
are invented for its counts slot. A registry row SHALL be
`role="treeitem"` with `aria-level` = its group's level plus one (level
1 at the root, level 2 under an outer group, level 3 under a subgroup).

#### Scenario: the group treeitem exposes its expanded state

- **WHEN** a group's toggle button is activated

- **THEN** the group's treeitem (the `TorListRow` root) flips
  aria-expanded, `aria-controls` names each subgroup and row it shows,
  and the row treeitems beneath it render one level deeper; at the
  compact tier a child row carries no indent (the group row above names
  the group)

#### Scenario: a subgroup reads its own level

- **WHEN** the registry groups by two levels

- **THEN** an outer group's treeitem carries `aria-level="1"`, its
  subgroup `aria-level="2"`, a row under the subgroup `aria-level="3"`,
  and j and k walk the rendered rows in visual order at every depth

## ADDED Requirements

### Requirement: The registry's rows carry the List's boundary

Every registry row and every group row SHALL wear the List master's
boundary: `TorListRow`'s `separated` hairline (`--color-border-subtle`,
none on a list's first row) and the row's air between rows (a
`--tor-space-1` block inset above and below the lines, the chapter's
own), at every tier, in the lane and wherever the lane mounts (the
report's Defects tab). The tall variant SHALL stay (52px, 44px at 640
and below: the owner's ask 9), and the 44px figure SHALL stay a floor.
The row's line order SHALL stay the owner's (OWNER RULING 2: the id
chip and the facts on line 1, the title on line 2), which is the List
master's own narrow recipe (`RunListRow.vue`); the review's title-first
direction is PENDING THE OWNER'S WORD and is not built (openspec
unify-defects-runs-look, design 1).

#### Scenario: the hairline at every width

- **WHEN** the registry renders at 1440 in its 360px pane, at 820 and
  at 390

- **THEN** every row and group row carries the hairline but the list's
  first, each row carries the block inset, and the gap from a row's
  last line to the next row's first line is at least 9px

#### Scenario: a wrapped title on a phone

- **WHEN** a row's title wraps to two lines at 390 or 360

- **THEN** the title's second line keeps the inset and the hairline
  between it and the next row's id chip, so a title never touches the
  next row

#### Scenario: the report's Defects tab

- **WHEN** a run report's Defects tab lists its rows

- **THEN** every row carries the same hairline and inset as the Defects
  page's

#### Scenario: the order stays

- **WHEN** a registry row renders at any tier

- **THEN** the id chip precedes the title: the title part's top sits
  below the id part's bottom

### Requirement: The registry's filter bar is three one-line rows

The registry's `TorFilterBar` SHALL hold three rows before the list at
every tier, pointer and pane width: the search row, the quick row and
the status strip, each ONE line (the strip's form: no wrap, a sideways
scroll with the fades where it overflows; the owner's M4 ruling stands
for the status chips). The quick row's parts SHALL read, in order, the
sort trigger, the Group by control, Category and Override, with no
spacer. Below 1024 and on a coarse pointer the select-all SHALL leave
the quick row for the Select mode's bar, which SHALL carry "All shown"
at its start from zero selected; from 1024 on a fine pointer the
quick row SHALL keep its select-all box at its start (openspec
unify-defects-runs-look, Q8, PENDING THE OWNER'S WORD). On a fine
pointer an overflowing strip SHALL take a vertical wheel as its
sideways scroll while it can still scroll that way, and SHALL pass the
wheel to the page at its end.

#### Scenario: the 360px pane at 1440

- **WHEN** the registry renders in its default 360px pane on a fine
  pointer

- **THEN** the bar is three rows (search, quick, status), the quick row
  shows the sort trigger and the Group by control inside the pane, and
  the first defect row's top lies below the status row's bottom

#### Scenario: a phone

- **WHEN** the registry renders at 390 on a coarse pointer

- **THEN** the sort trigger's box lies inside the viewport, both
  strips are one line with a fade where they overflow, the quick row
  holds no select-all box, and pressing Select shows the bar with "All
  shown"

#### Scenario: the wheel on a fine pointer

- **WHEN** the quick row overflows and the viewer wheels down over it

- **THEN** the strip scrolls sideways and the page does not, until the
  strip's end, where the page scrolls

### Requirement: The Custom patterns section closes with a rule and offers its create verb when empty

The Custom patterns disclosure SHALL close with the section rule (a
1px `--color-border-subtle` bottom border and a margin below), and the
registry's first row under it SHALL wear no top hairline, so exactly one
line stands between the section and the suggestion rows. When a project
has no custom patterns the opened section SHALL render its create verb
("New standalone pattern") under the empty note, and the verb SHALL
open the create editor as the populated section's does.

#### Scenario: the suggestions are not the section's children

- **WHEN** suggestions render under a closed Custom patterns disclosure

- **THEN** the section's rule stands between the disclosure and the
  first row, the first row carries no top border, and at least 8px
  separates the toggle from that row

#### Scenario: a project with no custom patterns

- **WHEN** the disclosure is opened on a project with zero patterns

- **THEN** the empty note renders with "New standalone pattern" under
  it, and activating the verb opens the create editor

### Requirement: The defect header's history strip is labelled

The defect header's hit/miss dots SHALL follow a visible lead-in fact
stated off the same timeline: "Failed in H of the last N test runs" (H
the hit dots rendered, N the dots rendered, ten or fewer) and, at H of
zero, "No failure in the last N test runs". The dots' grammar SHALL stay
FX-2's (filled, filled, hollow; no connecting line; each link named
after its run and outcome), so the strip's tally is in words and no
reader needs a dot's hue for it.

#### Scenario: ten failures

- **WHEN** a defect's last ten test runs each carry it

- **THEN** the lead-in reads "Failed in 10 of the last 10 test runs",
  ten dots follow, and each dot's accessible name names its run

#### Scenario: a clean stretch

- **WHEN** a defect's last three test runs passed its linked cases

- **THEN** the lead-in reads "No failure in the last 3 test runs" and
  three dots follow

### Requirement: The defect header's facts join through TorMetaLine, and the id chip leaves the title's row on a phone

The defect header's facts line SHALL join through `TorMetaLine` (the
status pill and the dots as rich items, the counts as its string items
and links), and SHALL NOT wear the shared `.info-data` separators: no
"|" SHALL render between two facts, and a wrapped line SHALL never start
with a separator. Whole facts SHALL wrap, never words, with the 4px row
gap, and the dots SHALL still hide under a 520px detail container. At
the compact tier (640 and below) the entity id chip SHALL leave the
title's row and lead the facts line, and the title SHALL take its whole
row; from 641 the chip SHALL ride the title row as before.

#### Scenario: the facts line at 390

- **WHEN** the defect detail renders in the sheet at 390 with facts
  long enough to wrap

- **THEN** the facts join through mid-dots, the second line starts with
  a fact and not a separator, the id chip leads the first line, and the
  title's width is at least 300px

#### Scenario: the facts line at 1440

- **WHEN** the defect detail renders in the registry's right pane at
  1440

- **THEN** the id chip and the title share the title row and the facts
  line reads through mid-dots

### Requirement: The report's Defects tab carries no second heading

In a run report's Defects tab the registry's lane SHALL render no page
title: the tab is the title. The count line and the head's top row (the
actions) SHALL render as they do on the Defects page, and the filter
bar and the rows SHALL read exactly as the Defects page's (the
boundary, the three rows, the one Group by control). What the report's
right plane shows when the tab opens is the report's own and is ROUTED
to its zone (BLOCKED there).

#### Scenario: the Defects tab

- **WHEN** a viewer opens a run report's Defects tab

- **THEN** no heading inside the tab's panel reads "Defects", the count
  line renders, and every row carries the hairline

### Requirement: The sheet's inner controls meet the touch floor

Below 1024 the defect sheet's inner controls SHALL meet the 44px hit
area on a coarse pointer through `.tor-hit`: the rename pencil, every
fact link ("30x", the test case count, the tabs' counts), the updated
line's "Show changes" and the latest failure's run link. The traceback
viewer's own buttons are another change's (C3) and are not this
requirement's.

#### Scenario: the sheet's controls at 390

- **WHEN** the sheet renders at 390 with a coarse pointer

- **THEN** each named control's effective hit box measures at least
  44px in both directions
