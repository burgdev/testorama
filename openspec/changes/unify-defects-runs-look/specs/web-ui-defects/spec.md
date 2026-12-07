## MODIFIED Requirements

### Requirement: The defect header fits every verified width (FX-1)
The defect detail header SHALL stay legible at the verified widths
(1440, 1180, 980) in both themes. The Change-state path popover SHALL
open rightward from its summary's left edge with its width clamped to
the detail container, so its bounding box stays inside the pane. The
state pill SHALL never clip its own word (its base style outranks the
shared info-line chrome) and SHALL fill with a solid status `-bg`
pairing an on-bg word (the report's StatusLabel grammar). The info
line SHALL wrap whole facts only: every fact is nowrap, and the gap
between wrapped lines SHALL measure at least 4px (the fact line's own
leading, through `TorMetaLine`; openspec unify-defects-runs-look), and
the hit/miss dots hide below a
520px detail container (a container query, never viewport media). The
defect title SHALL be a heading (h2) wearing the report's 2-line
clamp; rename SHALL be a separate pencil button or the `r` key, never
a click on the title. The tab strip SHALL keep every tab reachable
when it overflows: from 1024 by horizontal scroll with a fade-mask
affordance at the overflowing edge(s); below 1024 the tabs beyond the
measured strip width SHALL collapse into a More menu (a popover listing
each hidden tab with its label and count; its trigger reads the active
tab's label while the active tab is among them; openspec
unify-defects-runs-anatomy, Q4, PENDING THE OWNER'S WORD). The lifecycle track's exit label SHALL never
truncate and SHALL carry its from-any-state law in words, never as a
connector under one node; the track caps at ~560px. Below 1024 the
track SHALL wrap one state per line (glyph and word whole) with the exit
label on its own line and no connector between wrapped nodes.

#### Scenario: the popover at the verified widths
- **WHEN** the Change-state popover opens at 1440, 1180 or 980
- **THEN** its bounding box lies inside the detail pane and the
  viewport, and the lifecycle track it teaches is fully readable

#### Scenario: the pill keeps its word
- **WHEN** any state pill renders in the header info line
- **THEN** the pill's scrollWidth does not exceed its clientWidth and
  the word reads whole in both themes (the Open pill's word sits on
  the white on-bg, not a dark tone-on-tone pair)

#### Scenario: narrow widths wrap facts, never words
- **WHEN** the info line outgrows the pane below ~1200px
- **THEN** whole facts move to a wrapped line (a gap of at least
  4px) with no mid-word breaks and no fact overlapping another; under
  a 520px detail container the dots cede the line to the facts

#### Scenario: a stray click on the title
- **WHEN** the defect title is clicked
- **THEN** nothing happens: the title is an h2 heading, and rename
  opens only through its pencil button or the `r` key, both seeding
  the draft from the current title

#### Scenario: the exit reads whole, draws no false branch
- **WHEN** the lifecycle track renders (popover or Overview rail)
- **THEN** the exit label reads "Closed: not a defect" in full beside
  "from any state", no connector implies a single exit node, and the
  track spans at most ~560px

#### Scenario: the tabs and the track on a phone

- **WHEN** the defect detail renders in the sheet at 390 or 360
- **THEN** every tab is reachable: the tabs that fit render in the strip
  and the rest are items of the More menu, the active tab never hiding
  (the trigger reads its label while it is among them), and the
  lifecycle track shows each state's word whole, one state a line

### Requirement: Type floors and case laws (FX-4)
The defect view surfaces SHALL obey the recorded type rulings on every
surface under `web/src/components/defects/**` and
`web/src/views/Defect*`: no UPPERCASE small caps anywhere (R12),
section heads and field-label heads in sentence case at
`--tor-text-sm` 600 with no letter-spacing, and content text never
below the 12px floor (`--tor-text-min`; RECORDED USER RULING
2026-11-09: "For some text 11px might be okay, e.g. small subtitle
with id or so. All relevant text should be min 12") — inside
`.tor-type-v1`, where `--tor-text-2xs` dips to 11px, ONLY ids and
auxiliary chips (id chips, source/marks, keycaps, attribution meta,
carets, role connectors) keep 2xs; every content use (state words,
action labels, values, guidance, reading text, diff marks) reads
`--tor-text-min`. The registry (`web/src/views/DefectsView.vue` and the
defect detail in its right pane and sheet) SHALL NOT carry `.tor-type-v1`
(openspec unify-defects-runs-anatomy, Q1, PENDING THE OWNER'S WORD): it
reads the app scale, where `--tor-text-2xs` equals `--tor-text-min`, and
no rule under `web/src/components/defects/**` or in
`web/src/views/DefectsView.vue` SHALL render text under 12px at any tier. Visible copy SHALL NOT contain em-dashes (period or
colon instead). The per-use ledger of `web/tests/defectsFloorsFx.spec.ts` (the
ux-overhaul lane E precedent) reduces, for the registry, to the floor:
no content rule under `--tor-text-min`.

#### Scenario: no uppercase small caps
- **WHEN** the defect view surfaces render (registry, detail, tabs,
  dialogs, compare, pattern editor, cheat sheet)
- **THEN** no stylesheet under the zone declares
  `text-transform: uppercase` — heads read sentence case at
  `--tor-text-sm` 600 (the ? sheet's section heads, the Test cases
  tab's head, the pattern editor's Browser preview head, the server
  check head, the compare picker's Base/Current field labels, the
  composer's Sections legend, the compare view's Base label), and the
  split mark chip reads plain "split"

#### Scenario: content never under the floor
- **WHEN** a state word (failed, muted, confirm, Open/Suggested), an
  action label (Edit pattern (e), Link, the registry row verb), a
  value (run duration, occurrence case count), guidance (the deduped
  frames note, the frames-between note, the mutes hint, the split
  pins subtitle), reading text (a failure message line) or a diff
  mark (changed/attached/match) renders inside `.tor-type-v1`
- **THEN** its rule reads `var(--tor-text-min)` — 12px, never the
  11px step

#### Scenario: ids and auxiliary chips keep 2xs
- **WHEN** an id (case id, run ids, issue ref, branch ref) or an
  auxiliary chip (computed/override source chip, window tags, the
  split mark, the base role mark, keycaps, the filter slash, actor
  initials, attribution meta lines, carets) renders
- **THEN** inside a `.tor-type-v1` root it may keep
  `var(--tor-text-2xs)` (the 11px license is for auxiliary metadata
  only); under the registry's root, which carries no parity scale, the
  same token reads 12px

#### Scenario: no em-dashes in visible copy
- **WHEN** any visible copy renders (text nodes, titles, tooltips,
  empty states)
- **THEN** it uses a period or colon, never an em-dash ("No runs in
  the current filter: the case is still linked to this defect";
  "pinned for split (from the compare view): leads the preview")

#### Scenario: the registry table-head exception (LEDGERED, out of
FX-4's zone)
- **WHEN** the registry's TABLE anatomy renders its column heads
- **THEN** `.reg th` in `RegistryLane.vue` still declares
  `text-transform: uppercase` — the one remaining hit in the zone
  grep, flagged to the RegistryLane frame owner (FX-4's zone carved
  RegistryLane out except CSS values where M7 demands; this is M6,
  the R12 case law). The fix is one rule (sentence case,
  `--tor-text-sm` 600, drop the transform + tracking); until the
  owner lands it, `defectsFloorsFx.spec.ts` carries it as the
  single-entry known-remaining ledger so any SECOND uppercase hit
  anywhere in the zone fails the gate

#### Scenario: the registry reads the app scale at every tier

- **WHEN** the registry renders at 1440, 820, 390 or 360 with rows,
  grouped or not
- **THEN** its root carries no `tor-type-v1`, its h1 computes the List
  master's `--tor-text-xl` (openspec unify-defects-runs-look, Q1 (a),
  RULED by the owner's word of 2026-12-07), the
  id and kind chips and every fact compute at least 12px, and no
  stylesheet rule of the zone drops `.facts` below `--tor-text-min`

### Requirement: The Group by control rides the quick slot and the URL

The registry's Group by control SHALL be the one `TorGroupLevels`
primitive, rendered inside its `TorFilterBar`'s `quick` slot at every
tier, on the registry's own dimensions (Status, Category and Test case)
with a ceiling of three levels (openspec unify-defects-runs-look, Q2,
RULED by the owner's word of 2026-12-07). It SHALL list no run dimension (no verdict,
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
Q1 (a), RULED by the owner's word of 2026-12-07). The head SHALL gain a manual refresh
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
boundary: the hairline through `TorListRow`'s `separated`
(`--color-border-subtle`; none on a list's first row and none on an
open group's first row, for the rule separates groups, never a header
from its own first row, while a collapsed group's header keeps it to
the next group) and the row's air between rows through the host's
block inset reading the chapter's token (a `--tor-space-1` inset above
and below the lines; ONE rule on the row's class in each of the
registry's two hosts, the row's and the group row's), at every tier,
in the lane and wherever the lane mounts (the report's Defects tab).
The tall variant SHALL stay (52px, 44px at 640
and below: the owner's ask 9), and the 44px figure SHALL stay a floor.
The row's line order SHALL stay the owner's (OWNER RULING 2: the id
chip and the facts on line 1, the title on line 2), which is the List
master's own narrow recipe (`RunListRow.vue`); the review's title-first
direction is RULED by the owner's word of 2026-12-07 and is not built (openspec
unify-defects-runs-look, design 1).

#### Scenario: the hairline at every width

- **WHEN** the registry renders at 1440 in its 360px pane, at 820 and
  at 390

- **THEN** every row and group row carries the hairline but the list's
  first row and each open group's first row (that pair's gap is 8px,
  no line), each row carries the block inset, and the gap from a row's
  last line to the next row's first line is at least 8px (4, the
  hairline, 4, nominal)

#### Scenario: a wrapped title on a phone

- **WHEN** a row's title wraps to two lines at 390 or 360

- **THEN** the title's second line keeps the inset and the hairline
  between it and the next row's id chip, so a title never touches the
  next row

#### Scenario: an open group's first row

- **WHEN** a group stands open with rows under it

- **THEN** its first row computes no top border and the gap from the
  group row's last line to that row's first line is at least 8px; the
  next group's header keeps its hairline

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
scroll; its edge fades only while it can scroll, by the owner's fade
ruling "Transition is only needed when I can scroll it": at the touch
tiers as before, and at the fine-pointer tiers only a strip that
overflows (openspec unify-defects-runs-look, the fifth ruling, RULED by the owner's word of 2026-12-07); the snap stays a touch-tier property; the owner's
M4 ruling stands for the status chips). The quick row's parts SHALL
read, in order, the sort trigger, the Group by control, Category and
Override, with no spacer. Below 1024 and on a coarse pointer the
select-all SHALL leave the quick row for the Select mode's bar, which
SHALL carry "All shown" at its start from zero selected, on EVERY host
that mounts the lane: the report's Defects tab SHALL pass the Select
mode, the same verb and bar as the Defects page's (openspec
unify-defects-runs-look, Q8 and its fix round's F1, RULED by the owner's word of 2026-12-07); from 1024 on a fine pointer the quick row SHALL keep
its select-all box at its start. On a fine pointer an overflowing
strip SHALL take a vertical wheel as its sideways scroll while it can
still scroll that way, and at its end SHALL pass the wheel to the
scroll container under the pointer (the lane's scroller at the wide
tiers, the page on a phone); it SHALL NOT act where the strip cannot
scroll that way, touch a horizontal wheel, or add smooth scrolling,
and a focused control's scroll into view SHALL stay the browser's.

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

#### Scenario: the report's Defects tab on a phone

- **WHEN** the report's Defects tab renders at 390 on a coarse pointer

- **THEN** its Select verb renders with the tab's actions, its quick
  row holds no select-all box, and pressing Select shows the bar with
  "All shown"

#### Scenario: a strip that fits on a fine pointer

- **WHEN** the registry renders at 1440 on a fine pointer with a strip
  that fits its pane

- **THEN** that strip carries no `data-scroll` value and no edge fade,
  and one that overflows fades at the edge that holds more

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
stated off the same timeline in the house's grammar, the Overview
timeline's own head: "Last N runs, H with this defect" (H the hit dots,
N the dots rendered, ten or fewer) and, at H of zero, "Last N runs,
none with this defect". A dot is one run that exercised the defect's
cases, so the lead-in SHALL NOT call N the project's last test runs,
and a run whose linked case failed without matching the defect (a
nopass dot) SHALL count in N and never in H. The dots' grammar SHALL
stay FX-2's (filled, filled, hollow; no connecting line; each link
named after its run and outcome), so the strip's tally is in words and
no reader needs a dot's hue for it.

#### Scenario: ten failures

- **WHEN** a defect's timeline renders ten hit dots

- **THEN** the lead-in reads "Last 10 runs, 10 with this defect", ten
  dots follow, and each dot's accessible name names its run

#### Scenario: a clean stretch

- **WHEN** a defect's timeline renders three dots and none is a hit

- **THEN** the lead-in reads "Last 3 runs, none with this defect" and
  three dots follow

#### Scenario: a run without a matching failure

- **WHEN** a defect's timeline holds a run whose linked case failed
  without matching the defect

- **THEN** its dot counts in N and not in H, and the lead-in reads the
  house's grammar, never "No failure in the last N test runs"

### Requirement: The defect header's facts join through TorMetaLine, and the id chip leaves the title's row on a phone

The defect header's facts line SHALL join through `TorMetaLine` (the
status pill and the dots as rich items, the counts as its string items
and links) at the primitive's own `--tor-text-sm` (14px at the app
scale, one step over the `--tor-text-xs` `.dhead-info` reads today: the
primitive's contract, no host override; openspec
unify-defects-runs-look), and SHALL NOT wear the shared `.info-data`
separators: no "|" SHALL render between two facts, and a wrapped line
SHALL never start with a separator. Whole facts SHALL wrap, never words;
the gap between wrapped lines, measured between their em boxes (the
line pitch less the font size: the fact line's own leading), SHALL be
at least 4px (FX-1's clause, carried under MODIFIED). The dots SHALL
still hide under a 520px detail container (FX-1's container query) by
their whole item span, so no two mid-dot separators stand side by side.
At the compact tier (640 and below) the entity id chip SHALL leave the
title's row and lead the facts line, and the title SHALL take its whole
row; from 641 the chip SHALL ride the title row as before.

#### Scenario: the facts line at 390

- **WHEN** the defect detail renders in the sheet at 390 with facts
  long enough to wrap

- **THEN** the facts join through mid-dots, the second line starts with
  a fact and not a separator, the id chip leads the first line, the
  title's width is at least 300px, and the dots being hidden, no two
  mid-dots stand side by side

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
boundary, the three rows, the one Group by control). The tab SHALL pass
the Select mode to the lane: its Select verb and bulk bar render there
as on the Defects page (openspec unify-defects-runs-look, the fix
round's F1). What the report's right plane shows when the tab opens is
the report's own and is ROUTED to its zone (BLOCKED there).

#### Scenario: the Defects tab

- **WHEN** a viewer opens a run report's Defects tab

- **THEN** no heading inside the tab's panel reads "Defects", the count
  line renders, every row carries the hairline, and on a coarse pointer
  the tab's Select verb renders beside the actions

### Requirement: The sheet's inner controls meet the touch floor

Below 1024 the defect sheet's inner controls SHALL meet the 44px hit
area on a coarse pointer through `.tor-hit`: the rename pencil, every
fact link ("30x", the test case count, the tabs' counts), the updated
line's "Show changes" and each of the Overview's three run links. The traceback
viewer's own buttons are another change's (C3) and are not this
requirement's.

#### Scenario: the sheet's controls at 390

- **WHEN** the sheet renders at 390 with a coarse pointer

- **THEN** each named control's effective hit box measures at least
  44px tall, and the square rename trigger's at least 44px both ways (the
  shared `.tor-hit` law: the band reaches into the row's gaps above and
  below, never sideways into an adjacent inline target)
