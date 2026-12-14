# web-ui-defects Specification (delta)

## MODIFIED Requirements

### Requirement: The defect header fits every verified width (FX-1)
The defect detail header SHALL stay legible at the verified widths
(1440, 1180, 980) in both themes. The Change-state path popover SHALL
open rightward from its summary's left edge with its width clamped to
the detail container, so its bounding box stays inside the pane. The
state pill SHALL never clip its own word (its base style outranks the
shared info-line chrome) and SHALL fill with a solid status `-bg`
pairing an on-bg word (the report's StatusLabel grammar). The info
line SHALL wrap whole facts only: every fact is nowrap with a 4px
row-gap between wrapped lines, and the hit/miss dots hide below a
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
- **THEN** whole facts move to a wrapped line (4px row gap) with no
  mid-word breaks and no fact overlapping another; under a 520px
  detail container the dots cede the line to the facts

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
- **THEN** its root carries no `tor-type-v1`, its h1 computes 16px, the
  id and kind chips and every fact compute at least 12px, and no
  stylesheet rule of the zone drops `.facts` below `--tor-text-min`

### Requirement: The registry tree ARIA structure
The registry list SHALL be a `role="tree"`. A group header list item
SHALL be a `TorListRow` whose root is `role="treeitem"` carrying
`aria-level="1"`, `aria-expanded` (true or false, never absent) and
`aria-controls` naming the group's rendered rows (design-system law
L30); the toggle in its title slot SHALL be the activation target
without its own expanded state, and its meta slot SHALL read the
pluralized count ("2 defects") and then the lane breakdown of a group
that mixes lanes ("2 open · 1 suggested"); no sums are invented for its
counts slot. A registry
row SHALL be `role="treeitem"` with `aria-level` = depth + 1 (level 2
under a group, level 1 at the root).

#### Scenario: the group treeitem exposes its expanded state
- **WHEN** a group's toggle button is activated
- **THEN** the group's treeitem (the `TorListRow` root) flips
  aria-expanded, `aria-controls` names the rows it shows, and the row
  treeitems beneath it render at level 2; at the compact tier a child
  row carries no indent (the group row above names the group)

### Requirement: Group expansion defaults and j/k roving focus
Grouped lists SHALL expand Suggested and Open by default, and j/k SHALL
move the cursor.
The default expansion law (Suggested and Open under Group by Status;
every group under the other groupings) SHALL also apply to groups that
first appear after mount (an async feed landing or a reload), while a
group the user collapsed themselves stays collapsed through data
reloads. The j/k cursor SHALL move roving focus to the target row's
open button; when the target sits inside a collapsed group, the group
SHALL expand (never toggle) and the row SHALL take focus.

#### Scenario: the feed lands after mount
- **WHEN** the URL names Status grouping (`?group_by=status`) and the rows
  load asynchronously after mount
- **THEN** the Suggested and Open groups stand expanded without any
  user interaction, and the grouping survives a reload because the URL
  carries it

#### Scenario: j crosses into a collapsed group
- **WHEN** j moves the cursor onto a row inside a collapsed group
- **THEN** the group expands, the row takes focus, and k moving back
  into an expanded group never collapses it

### Requirement: Registry polish (the Opus sweep's M10 + m1-m11 wave)

The registry and overview surfaces SHALL teach row kind, stay honest
under polish, and keep selection neutral:

- **Kind suffix chip (M10).** Every SUGGESTION row in the list
  anatomy SHALL render its kind ("fingerprint suggestion", "merge
  candidate", "scope suggestion", "verify suggestion") as an
  auxiliary suffix chip at `--tor-text-min` (the registry reads the
  app scale), ALWAYS rendered with its word at every tier
  (never a collision-only heuristic: a title-prefix twin can sit on
  the next page or arrive with the next reload, and suggestions are
  exactly the rows whose kind must be known before confirming).
  Defect and mute rows SHALL NOT carry the chip (their kind mark is
  the state glyph and its word). The list row's treeitem accessible
  name SHALL separate its parts (state word, title, kind, count) so
  it never reads as one run-together string.
- **The overview plot (m1).** The aggregate occurrences-per-run plot
  SHALL cap each rendered bar at ~24px (the strip's width composes
  min(100%, n x (cap + gap)px)), keep the theme-damped failed token
  for fills, and carry exactly ONE short caption sentence naming the
  counted set and the runs-that-fired evidence rule.
- **The latest rows (m2).** A latest-defect row's sparkline SHALL sit
  inside the row, right-aligned next to its meta line (one cluster
  with the occurrence/case/seen facts), never detached at the pane's
  far edge.
- **The facts line (m3).** The overview's counts SHALL render as ONE
  inline facts line (each fact still its own click target selecting
  the chip it counts), never a grid of identical stat cards.
- **The Muted badge (m4).** The Muted chip's badge SHALL be neutral
  (control surface tokens); muted is a suppression, never a status
  hue, and a whole-set 0 dims with its disabled chip.
- **The chip row (m5).** Under the squeezed filter cluster the Total
  chip SHALL drop its word (badge only) so the chip row never wraps a
  lone "Muted 0" onto a second line; the button's accessible name
  SHALL keep the word. At the compact tier the chip row is a touch
  strip (the owner's ruling) whose every chip keeps its word and its
  number, whose hit area the strip never clips, and whose overflowing
  edge wears the scroll fade; no chip collapses to a bare number.
- **The Sort trigger (m6).** The sort trigger SHALL always show its
  "Sort: <key>" text (with the direction arrow) at every pane width,
  at the control height (`--tor-control-h`) wearing the coarse-pointer
  hit pseudo, in the Test runs list's sort grammar (its menu lists the
  keys and the direction pair);
  it SHALL NOT collapse to an icon-only trigger (wide viewports have
  narrow split panes exactly where the label is needed).
- **The ? sheet grid (m7).** The keyboard sheet's sections SHALL
  share ONE fixed-first-track grid template so every section's
  description column aligns.
- **Closes-when select (m9).** The Closes-when override select SHALL
  bind the empty string to its own "Use project default" option (a
  defect on the project default never shows a placeholder) and SHALL
  carry a real "Pick a rule" placeholder, never the component
  library's default.
- **The sheet below 1024 (m10, amended by openspec add-ui-page-anatomy,
  R-U1).** Below 1024 (the compact and narrow tiers) a FRESH selection
  from the registry SHALL open the detail as the `TorSheet` over the
  list, as the compact tier already does; the one-column stack SHALL
  NOT render, and no scroll-into-view of a stacked detail pane SHALL
  fire. The Overview SHALL NOT stack under the list in the same scroll
  either: it is a verb in the pane head that opens it as a sheet below
  1024 and clears the selection from 1024 up. Row-to-row switches inside the open sheet SHALL NOT re-open
  it. At 1024 and up the split stands and no scroll fires.
- **Selection neutrality (m11).** A selected row's label SHALL stay
  the neutral primary text under hover and focus in both anatomies
  (the link hue is a spring green on dark, and a green label on a
  selected failed row reads "passed"); the band + inset ring + 600
  weight remain the selection's only marks.

#### Scenario: the suggestion twin is distinguishable at a glance

- **WHEN** a suggestion and a defect share a title prefix in flat
  mode
- **THEN** the suggestion row shows its kind chip ("fingerprint
  suggestion") beside the title while the defect row shows its state
  glyph alone, and both rows' treeitem names read separated
  ("Suggested, <title>, fingerprint suggestion, 9x" vs "New, <title>,
  2x")

#### Scenario: selecting a row below 1024

- **WHEN** the viewport is below 1024 (390 or 820) and a registry row
  is selected (no prior selection)
- **THEN** the detail opens as the `TorSheet` over the list; a later
  row-to-row switch keeps the sheet open without re-animating it;
  closing it returns to the list at its scroll position; at 1024 and
  up the split renders and no scroll fires

#### Scenario: the chip strip on a phone

- **WHEN** the registry renders at 390 or 360 with a coarse pointer

- **THEN** every status chip shows its word and its number, each chip's
  hit area measures at least 44px in both directions and is not clipped
  by the strip, and the strip's overflowing edge carries the scroll fade

### Requirement: The Test runs tab lists the defect's exercise universe (M8 + the owner round 2026-11-10)
The Test runs tab SHALL list the defect's case x run exercise universe
(GET /defects/{id}/occurrences?scope=runs): every (case, run) pair of
the linked and affected cases with the pair's LATEST attempt as the
row, each row carrying the honest matchState (matched this signature /
ran this case without a match / passed in this run, the wire's
derivation; a row without the field is an occurrence). The test's FULL
NAME SHALL be the row's primary label (the case's full name first, the
attempt's own as the fallback) and the res_ id SHALL ride as auxiliary
mono (the owner's item 2: "it is more important than the res_ id").
Every row SHALL carry a match badge whose SHAPE pairs the tone (filled
failure-family with a glyph for matched, hollow neutral without a
glyph for ran, filled passed-family with a check for passed), never
color alone. The tab SHALL mount the compare surfaces' shared
CompareFilterBar above the run groups as a consumer, never a second
style: a filter field matching test name, run and branch, the match
chips Match / No match / No passed ("bottom match" is not derivable
from the wire, which knows only matched-or-not, and collapses into
Match until a signature-window tier exists), and the M8 chips Failed /
Broken / Changed / This branch as client-side filters over the loaded
rows. Counts SHALL be whole-set numbers over every loaded row; a
dimension with no rows in the loaded feed SHALL render its chip
disabled at count 0, never hide it; the chips of one dimension OR
together while the other dimension and Changed and This branch (the
branch of the defect's newest occurrence) AND with them; a filter that
empties the view SHALL render an honest empty state with a clear verb
while the tab's pager stays reachable, and the filter state SHALL
reset on a defect switch. Every FAILURE row (matched or ran) SHALL
carry the per-row vs verb (the report History tab's row-compare
grammar): a link pairing this row (left, leftRun = its run) with the
SAME CASE's newest occurrence in the base run (right, rightRun = the
run's predecessor in the loaded feed, the run-pairing page's default
base resolution). A pair that cannot be built SHALL degrade with its
reason exposed, never a dead link or a silent gap. A PASSED row
carries no vs control at all: there is no failure to diff. The run
group's count SHALL read the group's MATCHED rows ("n of M failed
with this defect"; a green run honestly reads 0).
The tab's rows and run group heads SHALL be `TorListRow`s (any `as`,
design-system law L30) carrying the tree's roles on their roots: the
compare verb leading the row in the actions slot (the first cell), the
disclosure gutter and the status icon in the status slot, the test's
full name as the result link with the match badge beside it in the
title slot, the run and branch facts in the meta slot, the retry toggle
and the duration in the counts slot, and no id in the row (the res_ id
stays in the expanded panel); the controls are SIBLINGS of the result
link; a run group head's run link SHALL sit
BESIDE its disclosure button (the M8 contract below). The pager SHALL
stay the recorded cursor walk ("Load more", no count) until the
occurrences feed sends a total (openspec unify-defects-runs-anatomy).

#### Scenario: the row set and the honest states
- **WHEN** the tab renders with its feed loaded
- **THEN** every (case, run) pair appears as exactly one row whose
  matchState is matched, ran or passed, the primary label is the
  test's full name, the res_ id rides auxiliary mono, and the match
  badge's shape and word state the derivation

#### Scenario: the match chips filter the match dimension
- **WHEN** Match is pressed
- **THEN** only matched rows stay visible while every chip count keeps
  its whole-set number; No passed selects every non-passed row
  (matches and no-matches together); a dimension with no rows
  disables at count 0

#### Scenario: the filter field narrows by test, run and branch
- **WHEN** the filter field carries a needle
- **THEN** only rows whose full name (case or attempt), run title or
  RUN- short id or tail, or branch carry the needle stay visible,
  groups emptied by the needle hide, and the chip counts keep reading
  the whole set

#### Scenario: the honest filtered-empty state
- **WHEN** a filter empties the view while rows are loaded
- **THEN** the tab reads "No rows match the current filter." with a
  Clear filter verb, and Load more stays reachable (a later page may
  hold the matches the current one lacks)

#### Scenario: every failure row carries a vs link
- **WHEN** a matched or ran row renders and the same case has an
  occurrence in the base run
- **THEN** the vs links to compare-results with left = this row
  (leftRun = its run) and right = the same case's newest occurrence in
  the base run (rightRun = the base run), the shape CompareEntryView
  redirects into the run-pairing page at the case; a passed row
  renders no vs control at all

#### Scenario: the vs without a pair degrades with its reason
- **WHEN** a failure row's run has no older run in the loaded feed, or
  the same case has no occurrence of this defect in the base run
- **THEN** the vs renders disabled with its reason exposed (title and
  aria-label), never a dead link or a silent gap

#### Scenario: the rows are TorListRows and the walk stays honest

- **WHEN** the tab renders its rows and run group heads

- **THEN** every row and group head root carries `.tor-list-row` with
  its tree role, the pinned test ids are unchanged, the run toggle
  holds only its chevron beside the run link, and "Load more" renders
  while a next page exists, with no count it cannot know

### Requirement: The registry's empty copy is the host's on an unfiltered pane

The registry lane (`RegistryLane`) SHALL keep its own copy for its
unfiltered empty state ("No defects yet" and its hint) and SHALL
accept from its host an optional replacement pair (a title and a
hint) that applies to that unfiltered state ALONE. Under any chip,
search, structured filter, category or override toggle the lane's
filtered-miss copy SHALL be its own, whatever the host passed, and
SHALL read "No defects match this filter" with one verb, "Clear the
filters", which clears the chips, the search, the structured filter,
the category and the override. One hint survives under that generic
title: with the chips Muted and Closed alone active, the hint SHALL read
"A defect-driven mute lifts the moment its defect closes, so a mute can
never be closed." The words "rows" and "registry" SHALL
NOT appear in the registry's user-facing copy: one noun, defects
(openspec unify-defects-runs-anatomy). The
Defects page SHALL pass no pair; the report's Defects tab SHALL pass
the pair the report's requirement names. The hint SHALL be ONE
guidance sentence and the title and hint SHALL follow the copy laws
(sentence case, no em dash).

#### Scenario: The Defects page keeps the registry's copy

- **WHEN** the Defects page mounts the lane with an empty registry and
  nothing active
- **THEN** the empty state reads "No defects yet" with the registry's
  own hint

#### Scenario: A host pair on an unfiltered pane

- **WHEN** a host mounts the lane with a title and a hint and the
  registry is empty with nothing active
- **THEN** the empty state reads the host's title and hint

#### Scenario: A host pair never reaches a filtered miss

- **WHEN** a host passes a pair and the lane is empty under a search,
  a filter, a category or the override toggle
- **THEN** the empty state reads the lane's own filtered-miss copy
  ("No defects match this filter" with "Clear the filters"), not the
  host's


## ADDED Requirements

### Requirement: The Overview is a verb, never a stack

The registry's pane head SHALL carry an Overview verb in its `nav` slot
(the Defects page; the report's Defects tab mounts the lane without it)
(`button.tor-pane-header-verb[data-testid="registry-overview-btn"]`, the
Workspace's form, as Cases and the report do). From 1024 up, with a row
selected, activating it SHALL clear the selection and read the list
anatomy (`view` list), so the right pane shows the Overview whatever the
view was; below 1024 it SHALL open the Overview in a
`TorSheet` over the list (route-bound, its back reading "Defects", its
accessible label "Defects overview", no second title: the Overview's own
heading is the title) and SHALL leave the URL unchanged. The Overview
SHALL NOT render stacked under the list in the same scroll at any tier.
The pins that held the stack RETIRE BY NAME (the fix round, the code
review's F2): `mobileDefectsLayout.spec.ts`'s "the defects page stacks at
the narrow tier", `defectsCompactSheet.spec.ts`'s "with NOTHING selected
the stacked OVERVIEW stays below the list", and the journey
`mobileDefectsComments.e2e.ts`'s stacked-column, seam and
overview-under-nav clauses; its replacement reads the same truths inside
the sheet (the tab affordance, the separators, the plot's value labels,
the tail clearing the scrollport).
Inside the sheet a number SHALL set the chip it counts and close the
sheet, a latest-defect row SHALL open that defect's sheet, and the
"Show the table" verb SHALL NOT render below 1024.

#### Scenario: nothing selected on a phone

- **WHEN** the registry renders at 390 with nothing selected

- **THEN** the page scroller holds the list and no Overview block
  (`[data-testid="defect-detail-scroll"]` is absent), the pane head
  carries the Overview verb, and tapping it opens the sheet over the
  list with the Overview inside

#### Scenario: a selection at 1440

- **WHEN** a defect is selected in the split, from the list or the table,
  and the Overview verb is activated

- **THEN** the selection clears, the list anatomy renders, the right pane
  shows the Overview, and the URL names no defect

### Requirement: The registry walks its pages and says so

`DefectsView.vue`'s `load` SHALL render its first pages as today and
then walk every source (the queue, the dismissed suggestions, the open
defects, the closed defects, the mutes) whose `page.total` exceeds the
rows it fetched, on the list endpoints' `offset`, one request per source
in flight, under a token per load: a newer load (a search, a filter, a
refresh, an unmount) SHALL drop the older walk's pages. A live frame that
fires while a load is in flight (its first pages or its walk) SHALL take
no token (the fix round, the code review's F1): that load SHALL land as
if no frame came, and the true-up SHALL run once after its landing, on the
first pages only. A load whose
inputs did not change (a refresh, a mutation's settle) SHALL hold the
rendered rows until the walk settles and swap once; the live true-up
SHALL fetch the first pages only and merge them through the new-items
law, never walk. The walk's pages
SHALL stage: the rows on screen SHALL NOT move while it runs, and when
it settles the staged rows SHALL land in the list, which takes its sort
once. While a walk runs the count line SHALL read "loading N of M" (N the
rows fetched, M the sum of the five row feeds' totals); the note "showing
the first page" SHALL NOT render. A page that fails SHALL end that source's
walk, land what it fetched and raise one note under the list naming the
failure with a Retry verb.

The report's Defects tab does not walk: its lane keeps the first-page
note while its host passes `pageTotals` and no `walked` prop.

#### Scenario: a registry past its first pages

- **WHEN** a source holds 60 rows in pages of 25 and the registry loads

- **THEN** the count line reads "loading 25 of 60" or later as the pages
  stage and "60 defects" after, no row on screen moves before the rows
  land, the list then shows all 60 rows in their sort, and no "showing
  the first page" note renders

#### Scenario: a search during the walk

- **WHEN** the viewer types a search while the first walk is in flight

- **THEN** the older walk's late pages are dropped, the list shows only
  the search's rows, and the count line reads the search's totals

#### Scenario: a live frame during the walk

- **WHEN** a `defect.created` frame fires while a page of the walk is in
  flight, or while the very first pages are still loading

- **THEN** every page still lands, the count line stops reading
  "loading", and the true-up's first-page fetch runs once, after the
  landing, with no offset request beyond the walk's own

### Requirement: The Group by control rides the quick slot and the URL

The registry's Group by control SHALL render inside its
`TorFilterBar`'s `quick` slot at every tier as one control at the
control height reading "Group by: <value>" (None, Status, Category or
Test case) that opens a menu of the four keys, and its state SHALL be
the host's: on the Defects page the URL's `?group_by=` (an absent or
unknown value reads None); a host that passes no grouping (the report's
Defects tab) leaves it to the lane's own memory, which a pick writes and
which dies with the lane's mount. The rail inside the scroller SHALL NOT
render, and no session storage key SHALL hold the grouping on any host.
Under Group by Status the row's state glyph
SHALL drop, as today, while its state fact stays (the Open lane holds
New and Open alike).

#### Scenario: a grouped deep link

- **WHEN** the registry opens at `?group_by=status`

- **THEN** the control reads "Group by: Status", its menu marks Status,
  the groups render with the chip row dropped, and a reload keeps the
  grouping

#### Scenario: an unknown key

- **WHEN** the registry opens at `?group_by=branch`

- **THEN** the control reads "Group by: None" and the ungrouped list
  renders, and session storage holds no `tor.defects.groupBy:` key

#### Scenario: a host with no grouping URL

- **WHEN** the report's Defects tab mounts the lane with no `groupBy`
  and the viewer picks Status in the Group by menu

- **THEN** the rows render in their groups, the control reads "Group by:
  Status", the report's URL carries no `group_by`, and session storage
  holds no `tor.defects.groupBy:` key

### Requirement: The registry's head converges on the List's

The registry's pane head SHALL keep `TorPaneHeader` at level 1 and
SHALL gain a manual refresh beside the live dot at every tier (the
control height, the coarse-pointer hit pseudo, its label "Refresh
defects"; the Defects page: the report's Defects tab passes no live
dot and renders no refresh) that runs the live classify path: an arrival
lands in place only at the top of the list with the pointer clear and
otherwise waits at the new-items pill. The one more-menu SHALL read
"Defects menu" and each of its items SHALL wear a registered glyph; zen
and the keyboard help SHALL ride that menu below 1024. The count line
SHALL keep its breakdown and SHALL add "in N groups" under grouping. The
sort trigger SHALL take the Test runs list's grammar (one control, "Sort:
<key>", the direction arrow, a menu of keys and the direction pair). The
filter placeholder SHALL read "Search: words, status==open" (one line
that fits the field at 360, at 390 and in the 1440 split: the longer
Cases-form line was cut there; the fix round, the UI review's P1) while
its accessible label keeps the whole promise.

#### Scenario: the head beside the reference

- **WHEN** the registry and the Test runs list render at 1440 and at
  390

- **THEN** both heads carry a refresh verb at the control height, both
  sort triggers read "Sort: <key>" with an arrow at the control height,
  and the registry's count line reads "4 defects · 2 open · 2 suggested"
  flat and "4 defects · 2 open · 2 suggested · in 2 groups" grouped

### Requirement: A phone selects rows through a visible Select verb

The registry's pane head SHALL carry a Select verb
(`button.tor-pane-header-verb[data-testid="registry-select"]`, beside
the Overview verb) at the compact tier and on coarse pointers.
Activating it SHALL enter selection mode: every row's checkbox is
revealed, a tap on a row toggles its selection and never opens it, the
bulk bar renders from zero selected with its verbs disabled at zero and
a "Done" verb that leaves the mode, and Esc leaves the mode after the
page's other rungs. No selection SHALL depend on a long press.

#### Scenario: one row selected on a phone

- **WHEN** the viewer taps Select at 390 and then the second row

- **THEN** the row's checkbox is checked, the detail does not open, the
  bulk bar reads "1 selected" with its verbs enabled, and Done leaves
  the mode with the selection kept

### Requirement: The defect sheet carries one title and one action row

Below 1024 the defect detail's `TorSheet` SHALL take no title: the
sheet's bar carries the back ("‹ Defects") and the pager cluster only,
and `h2.dtitle-main` is the one title. In the sheet the detail header's
crumb ("Defects / <state>") SHALL NOT render. Below 1024 "Change state"
and "Compare" SHALL ride the header's one more menu
(`defect-more-menu`, the kept hand menu), so the action row holds the
primary verb and that menu on one line.

#### Scenario: the sheet's bar and header at 390

- **WHEN** a defect is selected at 390

- **THEN** the sheet's bar reads "‹ Defects" with no title text, the
  detail's title reads once, the crumb is absent, the action row is one
  line (the primary and the menu), and the menu's items include Change
  state and Compare

### Requirement: The registry's table is a TorListRow table from 1024

"Show as table" SHALL be offered from 1024 up only, and the table's body
rows SHALL be `TorListRow as="tr"` with the sortable heads kept. Below
1024 the menu item and the Overview's "Show the table" verb SHALL NOT
render and the lane shows the two-line list. The list row's stretched
open verb SHALL be scoped to the list row, so a table row's title button
never leaves its cell.

#### Scenario: the table at 1440

- **WHEN** the viewer picks "Show as table" at 1440

- **THEN** each row is a `TorListRow` whose title sits inside its own
  cell, the heads sort as before, and the Title column is not blank

#### Scenario: no table on a phone

- **WHEN** the registry renders at 390

- **THEN** the menu offers no "Show as table" and the body is the
  two-line list

### Requirement: Every registry control meets the floors on a touch screen

Every registry control SHALL read the control height and SHALL meet
the 44px hit area on a coarse pointer: the status chips, the sort and
Group by triggers, Category, Override, zen, help, the refresh, the
select-all box, the bulk bar's buttons, the Overview's fact buttons,
the Custom patterns toggle and the group rows' toggle; the one menu's
trigger SHALL stand 44 wide with its height kept (the head's row and the
first row's budget hold); and below 1024 the detail sheet's own
controls SHALL meet the same floor: the bar's back and pager verbs, the
header's primary verb with its menu trigger and items, and a
suggestion's triage verbs (the fix round, the master's ruling). A touch
strip SHALL NOT clip its
chips' hit areas. The registry row's facts SHALL keep a minimum of its
first two facts and SHALL move whole to their own right-aligned line
when they cannot fit beside the id and kind chips, never truncating; the
suggestion's kind chip SHALL keep its word. At the compact tier Custom
patterns' disclosure SHALL read the chevron, its name and a count badge
at the control height reading the proposals' count when any wait and
else the patterns' count, its byline moving inside the opened body.

#### Scenario: the floors at 390

- **WHEN** the registry renders at 390 with a coarse pointer, flat on
  `examples-huge`

- **THEN** every listed control's effective hit box measures at least
  44px in both directions, no text run inside the list renders under
  12px, and no row's facts are truncated (a suggestion row's facts take
  their own line when the chips leave no room)
