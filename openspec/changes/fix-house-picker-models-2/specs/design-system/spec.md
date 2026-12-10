# design-system Specification (delta)

## MODIFIED Requirements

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


## ADDED Requirements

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
