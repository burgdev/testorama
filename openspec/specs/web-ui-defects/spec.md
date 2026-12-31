# web-ui-defects Specification

## Purpose

The defects surfaces: the registry with its tree and filters, the defect detail view with its tabs, and the triage engine's UI laws — signatures, patterns, queue and deep links.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `defect-view` — 23 requirements — the defect detail view, registry tree and tabs
- `triage-defects` — 17 requirements — triage UI and engine — secondary: the fingerprint, mute and MERGE engine laws serve the API plane
## Requirements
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

INLINE DEFECT RENAME SETTLES BEFORE UNMOUNT (openspec
fix-product-follow-ups-batch-3, item 1: before this change, real Escape
on an edited draft fired `PATCH /defects/{id}` on unmount blur at both
1440 and 390). Cancelling an inline defect title rename via Escape
(`DefectHeader` `cancelRename`) SHALL settle the rename BEFORE the input
unmounts so the browser's unmount `blur` SHALL NOT send a `PATCH` for
the cancelled draft. Committing (Enter or an uncancelled blur) SHALL
settle before the request so unmount blur never sends a duplicate
`PATCH`, while a failed `PATCH` SHALL clear the settled mark so the
still-open input stays retryable.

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

#### Scenario: cancelling a defect rename never PATCHes on unmount blur
- **WHEN** a viewer opens inline defect rename (`DefectHeader`), edits
  the draft to a different string, and presses real Escape (at 1440
  standalone or 390 sheet) so the input unmounts and fires `blur`
- **THEN** zero `PATCH /defects/{id}` requests are sent and the defect
  keeps its original title; committing via Enter sends exactly one
  `PATCH` even when unmount `blur` follows, an uncancelled click-away
  `blur` commits once, and a failed `PATCH` leaves the input retryable;
  dropping the settled guard before `editing = false` restores the
  unmount-blur `PATCH` and reds both the unit and journey pins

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

### Requirement: Truthful defect facts (FX-2, the sweep's M2/M3/M4; the owner round 2026-11-10 refines the dots)
The defect detail's facts SHALL state only what the wire carries, and
every surface counting the same feed SHALL agree. The header's last-10
hit/miss dots SHALL render standalone filled dots with NO connecting
line (a joined line reads as a progress stepper): a run whose LATEST
attempt carries an occurrence of this defect is a filled failed-tone
dot; a run with no latest-attempt match where a linked case passed is
a filled passed-tone dot; every other run that exercised the cases is
a HOLLOW neutral ring, never a status hue (unknown is a result status,
not a defect fact). The filled/hollow shape difference SHALL pair the
tone so a dot is never color alone. A retried case's run is ONE dot
reading the NEWEST attempt's outcome (the retry law, item 5): an
occurrence riding only a superseded attempt does not color the dot
(latestOccurrences, not occurrences) and the dot's accessible name
SHALL mention the run's retry count when the wire carries one. A nopass
run whose wire carries ranNoMatch > 0 SHALL name the honest fact
("N linked case(s) failed without matching this defect") in its
accessible name, replacing the pre-wire hedge sentence. The Test runs
tab counter SHALL count the runs where the defect matched (the hit
runs; the tab itself lists the wider exercise universe with per-row
match state) and the Overview timeline head SHALL read "Last N runs, H
with this defect" off the same timeline feed. The registry Overview
SHALL speak the plain-language vocabulary (stateLabel chips, the
"Suggested" stat tile) and the ? cheat sheet SHALL list Shift+C "pick
what to compare" with verbs from the verb table, never the wire verbs.
The Compare action SHALL be a split button: the word links the defect
compare surface, the caret opens the compare target picker (the
picker's visible entry).

#### Scenario: the run that ran but did not pass (the wire gap, CLOSED)
- **WHEN** a linked case ran in a run, none of them passed, and this
  defect matched nothing in it
- **THEN** the dot renders the hollow neutral ring whose accessible
  name states the wire's facts: ranNoMatch > 0 names the
  failed-without-matching count, else the sentence reads "no failure
  of this defect; no linked case passed" — the timeline tick's
  ranNoMatch field is the per-run outcome the FX-2 ledger wanted (the
gap is closed by the owner round's wire extension; a legacy feed
without the field keeps the hedge sentence)

#### Scenario: the numbers agree
- **WHEN** the timeline feed holds N runs of which H carry this defect
- **THEN** the Test runs tab badge reads H (the runs where the defect
  matched: the tab lists the wider case x run exercise universe with
  per-row match state, and its badge names the hit runs), the Overview
  timeline head reads "Last N runs, H with this defect", and the info
  line's occurrence count keeps its own noun; no surface re-labels
  another surface's number

#### Scenario: the split Compare button
- **WHEN** the Compare caret is pressed
- **THEN** the compare target picker opens in the strip slot, the
  caret's aria-expanded mirrors the picker's state, and the Compare
  word still links the defect compare surface directly

#### Scenario: the sheet lists the picker's key
- **WHEN** the ? cheat sheet renders
- **THEN** Shift+C reads "pick what to compare", the verify/invalidate
  wire verbs are absent, and the state verbs match the verb table
  ("close as fixed", "close as not a defect")

### Requirement: Type floors and case laws (FX-4)
The defect view surfaces SHALL obey the recorded type rulings on every
surface under `web/src/components/defects/**` and
`web/src/views/Defect*`: no UPPERCASE small caps anywhere (R12),
section heads and field-label heads in sentence case at
`--tor-text-sm` 600 with no letter-spacing (a table's column heads take
the app's one form instead, `--tor-text-xs` 500: design-system, "A column
head has one form"), and content text never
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

#### Scenario: the registry's column heads
- **WHEN** the registry's TABLE anatomy renders its column heads
- **THEN** they read sentence case at `--tor-text-xs` 500, muted, with no
  tracking, and `defectsFloorsFx.spec.ts` carries no exception for them

#### Scenario: the registry reads the app scale at every tier

- **WHEN** the registry renders at 1440, 820, 390 or 360 with rows,
  grouped or not
- **THEN** its root carries no `tor-type-v1`, its h1 computes the List
  master's `--tor-text-xl` (openspec unify-defects-runs-look, Q1 (a),
  RULED by the owner's word of 2026-12-07), the
  id and kind chips and every fact compute at least 12px, and no
  stylesheet rule of the zone drops `.facts` below `--tor-text-min`

### Requirement: The registry split width model
The registry list pane width SHALL default to clamp(340px, 30% of the
split body, 460px). While no user pick exists (fresh visit, or after a
reset forgets the pick) the default SHALL follow the pane: recomputed
on mount and on every resize, in both directions. A user pick (a
released drag, an arrow step, a bound jump) SHALL replace the default
and only re-clamp into the current bounds on load and resize. A drag
position SHALL persist on release only, never per pointer move;
discrete keystrokes (arrow step 32px, Home/End bounds) SHALL persist
per press. Bounds SHALL be 240px minimum and 560px maximum with a
280px right-pane floor. A reset (double-click or Enter on the divider)
SHALL remove the stored pick (key `tor.defects.listWidth`) so the
default follows the pane again.

#### Scenario: the default follows the pane
- **WHEN** no pick is stored and the window resizes
- **THEN** the list width recomputes as clamp(340px, 30%, 460px) of
  the new pane, growing and shrinking, without writing a pick

#### Scenario: a drag persists on release only
- **WHEN** the divider is dragged through several positions
- **THEN** no width is written during the moves, and exactly one write
  lands on release (the last position)

#### Scenario: a stored pick obeys today's bounds
- **WHEN** a pick saved at a wider pane is loaded onto a narrower one
- **THEN** it clamps to min(560, pane - 280) and the pick survives the
  big window again

#### Scenario: reset forgets the pick
- **WHEN** the divider is double-clicked or Enter is pressed on it
- **THEN** the stored pick is removed and the default split returns
  and follows the pane again

### Requirement: Status grouping never hides an active chip filter
Under Group by Status the status chip row SHALL drop (one control per
dimension), but any active chip set (picked before grouping, or
carried by a `?status=` deep link) SHALL remain visible as a one-line
affordance naming the active filter, with a Clear control that empties
the chip set. The affordance SHALL disappear when the set is empty.

#### Scenario: deep link into a grouped session
- **WHEN** the URL carries `?status=` and the session's grouping is
  Status
- **THEN** the registry shows the filter affordance on arrival and
  Clear restores every group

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

### Requirement: Group expansion defaults and j/k roving focus
Grouped lists SHALL expand Suggested and Open by default, and j/k SHALL
move the cursor.
The default expansion law (Suggested and Open under Group by Status;
every group under the other groupings) SHALL also apply to groups that
first appear after mount (an async feed landing or a reload), while a
group the user collapsed themselves stays collapsed through data
reloads. The arrow keys SHALL move the same focus (web-ui-shell, "A long
list is one tab stop"): they stop at group heads too and open no group on
their way, while j/k walk rows only. The j/k cursor SHALL move roving focus to the target row's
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

#### Scenario: the arrows stop at a collapsed group
- **WHEN** the down arrow moves from a row onto the head of a collapsed
  group, and is pressed again
- **THEN** the head takes focus and the group stays collapsed; the second
  press moves to the next head or row after it

### Requirement: One defect view for every subject kind
The detail surface for registry rows SHALL be a single view component
rendering a subject of kind defect, suggestion, or mute. All kinds
SHALL share the same header grammar, strip slot, tab bar and tab
bodies; kinds differ only in primary verb, stepper state, and which
tabs are disabled (with a one-sentence reason).

#### Scenario: queue row opens the tabbed view
- **WHEN** a queue (suggestion) row is opened
- **THEN** the same view renders with the Queue glyph, the confirm /
  merge / verify verbs, and the strip slot armed per tier
- **AND** the tab ids are identical to a defect's

#### Scenario: confirming transforms the view in place
- **WHEN** a suggestion is confirmed while its view is open
- **THEN** the URL replaces to the new defect, the header crossfades
  to Known, and the selected tab is kept (no "Open" toast)

### Requirement: Two widths, one component
The view SHALL render in a pane width (the registry split) and a full
width (`?full=1`, in-place expand: list hidden, shell kept, prev/next
pager over the filtered registry). An `Open standalone` affordance
SHALL produce `?nav=0&full=1`. Esc SHALL close in order: open strip,
then full width, then the detail.

#### Scenario: full width survives reload
- **WHEN** a defect deep link carries `?full=1&tab=signature`
- **THEN** reload and Back preserve both keys

### Requirement: The tab set
Tabs SHALL be Overview, Test runs, Test cases, Issues, Signature,
Activity (owner ruling Q10: "Signature" per the designer). The pattern
editor SHALL live in the Signature tab (Q3). Empty tabs disable with a
reason; the selected tab persists across selection and kind changes.

<!-- synthesized in sync-openspec-specs: scenario body — the archived header carried none -->
#### Scenario: the six tabs render with icons and counters, disabled tabs expose their reason
- **WHEN** the defect detail renders for any subject kind
- **THEN** the six tabs render with icons and counters, an empty tab disables with its reason, and the selected tab persists across selection and kind changes

### Requirement: The Signature surface
The Signature tab SHALL show: the matching rule sentence; the message
line and BOTH trace windows (entry and root-cause), each tagged
[matching key] or [info only] in text plus glyph; every fingerprint
input with the full hash and a Copy affordance; the raw sample; a
"Same root cause" list with per-row Merge here / Merge selected here;
and the pattern editor below. No value SHALL be readable only in a
tooltip; hashes and messages wrap or offer Copy.

#### Scenario: root-cause merge
- **WHEN** the root-cause surface lists siblings sharing the
  root-cause window
- **THEN** each row offers a consequence-first merge into the open
  defect, and suggestion rows offer Attach here

### Requirement: Activity always shown (owner ruling Q8)
The Activity tab SHALL be enabled for defects, suggestions, and mutes;
a subject-scoped activity feed SHALL back it (suggestion and mute
events included). Until a subject has events, the tab shows an honest
empty state, never a disabled tab.

<!-- synthesized in sync-openspec-specs: scenario body — the archived header carried none -->
#### Scenario: the Activity tab is always present and opens its feed for any defect
- **WHEN** a defect, suggestion or mute opens its detail
- **THEN** the Activity tab is enabled and opens its subject-scoped feed (suggestion and mute events included); with no events yet it shows the honest empty state, never a disabled tab

### Requirement: Issues tab
The Issues tab SHALL list linked issues (tracker glyph, ref, title,
source, state, addedBy/when, open + remove with undo), a paste-URL add
bar, a Create issue tracker picker, and the Copy issue text composer
dialog. Suggestions disable Issues with "Issues attach to defects.
Confirm first." (Q5).

<!-- synthesized in sync-openspec-specs: scenario body — the archived header carried none -->
#### Scenario: the issues tab lists, links and creates tracker issues for the defect
- **WHEN** a confirmed defect's Issues tab renders
- **THEN** linked issues list with tracker glyph, ref, title, source, state and add/remove with undo, the paste-URL bar, tracker picker and Copy issue text composer are offered, and for a suggestion the tab disables with "Issues attach to defects. Confirm first."

### Requirement: The Compare action's target picker (V3-D)
The defect view's Compare action (Shift+C) SHALL open a compare target
picker in the strip slot region: two run selectors over the defect's
run timeline (latest two by default, current = newest), the last-10
hit/miss dots as quick picks for the current side, and a link to the
defect compare view. Every compare landing SHALL be a LINK into the
composed compare surfaces (the advisor round's reuse law): the unified
run-pairing page, the same pairing with `?mode=dual`, and the vs deep
link pairing the defect's newest occurrence in each picked run (left =
current, right = base). No compare pane is embedded in the defect view.
The picker SHALL close on Esc (the view's ladder), on a selection
switch, and via its close verb; while open the shell keymap yields.
A grammar whose pair cannot be built SHALL degrade with a visible
reason, never a dead control.

#### Scenario: Shift+C picks the latest two runs
- **WHEN** a defect with two or more timeline runs is open and Shift+C
  is pressed
- **THEN** the picker opens with base = the second-newest run and
  current = the newest, and Compare runs links to
  `/testruns/{current}/compare?base={base}`

#### Scenario: the three grammar links
- **WHEN** the picker is open with a valid pair
- **THEN** Compare runs links to the run-pairing page (Diff mode, no
  mode param), Side by side links to the same pairing with
  `?mode=dual`, and vs links to `/compare?left={current occurrence}
  &right={base occurrence}` with the run context of each side

#### Scenario: the vs verb without a retained occurrence
- **WHEN** one picked run has no occurrence in the loaded occurrences
  feed
- **THEN** the vs verb renders disabled with its reason exposed
  (aria-describedby), never a silent dead control

#### Scenario: dropped filter levels (BLOCKED, ledgered with cause)
- **WHEN** the picker renders
- **THEN** no filter level (all results / failing only / this defect's
  results) appears, because the run-pairing compare page's filter is
  component state with no URL param grammar (comparePage.ts exposes
  none; the view reads none); a linked level would be a dead control.
  The levels are BLOCKED on a filter param seam in the compare page
  (a future additive `?filter=` owner lane), not dropped as unwanted.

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

### Requirement: Retries never render as peer rows (the owner round 2026-11-10, item 5)
Attempts of one (case, run) pair SHALL never render as peer rows on
any defect surface. The LAST attempt SHALL be the row (its outcome is
the row's status, match state and label); the retry count SHALL ride
as an icon+number affordance on the row; the full attempt list (each
attempt with its own match flag, in ingest order) SHALL live in a
collapsible under the row. The header history dots follow the same
law: a retried case's run is ONE dot reading the newest attempt's
outcome. The wire SHALL carry the attempt set per pair (attempt
number, status, match, duration, time) and the timeline tick SHALL
carry the run's retry count.

#### Scenario: the retried pair in the runs tab
- **WHEN** a case ran twice in one run (the first attempt matching the
  defect, the retry passing)
- **THEN** the tab renders ONE row for the pair whose matchState reads
  the LAST attempt (passed), the retry affordance carries the count,
  and the collapsible lists attempt 1 with its match badge and attempt
  2 marked latest, the earlier attempt never a peer row

#### Scenario: the retried run in the header dots
- **WHEN** the same run is summarized by the header dots
- **THEN** the run is ONE dot whose tone reads the newest attempt's
  outcome and whose accessible name mentions the retry count

### Requirement: The Test runs tab groups by test runs or tests (owner round 3, item 7)
The Test runs tab SHALL carry a Group-by toggle with exactly two
values, Test runs (the landing grouping: one group per test run, its
tests under it) and Tests (one group per test case, its runs under
it), remembered per session under `tor.defects.runsGroupBy`. The
Tests grouping SHALL regroup the SAME loaded rows client-side (no
refetch, no new wire): each test group's header carries the case's
FULL NAME and its match summary ("n of m runs matched", the matched
count reading the matchState law), and the runs listed under it keep
their per-run matchState badges with the RUN identity (short id +
title tail) as the row's context label — the case full name is not
repeated inside its own group's rows. Both groupings SHALL keep the
shared CompareFilterBar and its filter semantics, the M8 nesting
law (the disclosure button with its label cluster as siblings), and
the first-three expansion default per grouping.

#### Scenario: the toggle regroups without a refetch
- **WHEN** the Tests toggle is pressed on a loaded tab
- **THEN** the case groups render (full name + "n of m runs
  matched" headers, the runs under with their match badges and run
  context), the occurrence feed is NOT fetched again, and the
  session remembers the choice on the next mount

#### Scenario: the filters keep working over the regrouped view
- **WHEN** a chip or text needle is active under the Tests grouping
- **THEN** the same predicates narrow the regrouped rows (a group
  emptied by the filter hides), and toggling back to Test runs
  restores the run grouping with its headers

### Requirement: Run properties on the runs tab (owner round 3, item 8)
The runs tab SHALL show each run group's properties (the history view's chosen
The runs-scope wire (`GET /defects/{id}/occurrences?scope=runs`)
SHALL carry each row's testrun's PUBLIC properties (`runProperties`:
key→value, last source wins per key, `_`-prefixed internal keys
stripped — the run detail's own fold); the plain occurrence scope
carries nothing. The run group header SHALL render a compact props
line under the run title: the history view's CHOSEN property subset
first (the settings-defined `prop.*` columns of historyPrefs, chosen
order, absent keys render nothing), then the remaining ad-hoc keys
key-ascending, capped at 4 visible chips; `branch` never duplicates
the branch chip the header already carries. The line's values SHALL
be visible text (never tooltip-only); the FULL set (branch included)
SHALL be one popover away (a +N overflow button when the line hides
non-branch properties; Esc and outside click close it). The line
stays visible when the group's rows are collapsed (header metadata,
not row content); a run whose only property is branch renders no
line. Under the Tests grouping each row SHALL carry its run's
chosen-first property chips (capped at 2, the history row grammar)
instead of a props line.

#### Scenario: the props line and its order
- **WHEN** a run carries properties and the user has chosen history
  columns `env.stage` and `priority`
- **THEN** the line under the run title reads those first (chosen
  order, this run's values), then the remaining keys key-ascending,
  capped at 4, with branch excluded; every value is visible text

#### Scenario: the popover carries the full set
- **WHEN** the +N overflow opens the popover
- **THEN** every property of the run renders in the two-column
  Labels-grid grammar (branch included), Esc and an outside click
  close it, and the line itself remains readable underneath

#### Scenario: the wire fold is the run detail's own
- **WHEN** a run carries two sources for one key and an internal
  `_`-prefixed key
- **THEN** every runs-scope row of that run carries the same folded
  map (the last source wins, the internal key absent), and the plain
  occurrence scope carries no runProperties at all

### Requirement: No interactive nesting in the run header (M8)
The run group header SHALL be a disclosure button (the chevron,
aria-expanded, aria-controls over the run's rows) with the run link as
its SIBLING, and a row's vs verb SHALL sit outside the row's result
anchor. The defect view never nests one interactive element inside
another: no link inside a button, no control inside an anchor.

#### Scenario: the run header anatomy
- **WHEN** a run group header renders
- **THEN** the disclosure button contains only its chevron (no anchor,
  no nested control), the run link is its sibling in the same header
  row routing to the run report, and expanding rides the button alone

### Requirement: The registry chips' whole-set counts (the owner round 2026-11-10, item 4)
The registry status chips' badge numbers SHALL be WHOLE-SET counts,
always: the number of rows the chip ALONE would select over the
unfiltered population (the server envelopes' whole-set totals for the
single-chip dimensions, fetched without the search). A badge SHALL
NOT change when another chip, the search, the Category or the Override
filter activates (never a facet-of-the-filter number). A chip SHALL
disable only when its whole-set count is zero (an honest empty, never
a filter artifact); a chip with a nonzero whole-set count SHALL stay
clickable under any active filter, and a set that selects zero rows
(every named set empty) SHALL render the list's honest empty state
naming the filter while the badges keep their whole-set numbers.
(Owner round 3, item 6: the Muted + Closed example below was the
AND-composition's "provably empty" claim — retired with that
composition; under the OR set the pair shows both sets.)

#### Scenario: the counts never move with a filter
- **WHEN** a chip is pressed, the search narrows, or a quick filter
  (Category, Override) activates
- **THEN** every other chip's badge keeps its whole-set number (Total
  (100) to Open (1) leaves Closed at its whole-set count and Suggested
  at its whole-set count), and only the LIST narrows

#### Scenario: the one honest disable
- **WHEN** a chip's whole-set count is zero
- **THEN** the chip renders disabled at count 0; a nonzero chip under
  any filter stays clickable, and a set whose every member selects
  zero rows shows the empty state, never a disabled chip whose count
  lied

### Requirement: The registry status filter is an OR set with single-select chips (owner round 3, item 6)
The `?status=` URL parameter SHALL be an OR set: a comma-separated
list unions the rows each named status ALONE selects, so
`?status=open,queue` shows BOTH sets (open defects ∪ every
suggestion). The row-matching law SHALL be exactly the badge law's
per-chip-alone predicate (countForChip's): open and closed select
their state-bucket defect rows, queue selects every suggestion row
(any candidate state), muted selects every mute row. The registry
chips SHALL be single-select: clicking a chip sets its one status
(replacing whatever was active); clicking the sole active chip
untoggles back to Total; the comma list is the URL/deep-link grammar,
never a click away. A URL carrying a list SHALL highlight every chip
it names (aria-pressed, accent band ON) — the honest mirror of the
URL truth (highlighting none would read Total over a filtered list) —
and the first chip interaction collapses the list to that one
status.

#### Scenario: the owner's exact deep link
- **WHEN** the registry opens at `?status=open,queue`
- **THEN** both sets show (the open defects AND every suggestion),
  the Open and Suggested chips render pressed, Total renders
  unpressed, and clicking any one chip collapses the filter to that
  single status

#### Scenario: one chip per click
- **WHEN** Open is active and the Suggested chip is clicked
- **THEN** the URL carries `?status=queue` alone (the chips never
  compose through clicks); clicking the sole active chip returns to
  Total (the empty set)

#### Scenario: the retired AND-composition
- **WHEN** a list names a kind chip and a state chip together
  (open,queue or closed,muted)
- **THEN** the sets union (never the old candidate-state narrowing:
  closed,muted shows the closed defects AND the mutes — the old
  "provably empty Muted+Closed" was the composition this ask
  retires), and the badges keep their whole-set counts

### Requirement: Registry polish (the Opus sweep's M10 + m1-m11 wave)

The registry and overview surfaces SHALL teach row kind, stay honest
under polish, and keep selection neutral:

- **Kind suffix chip (M10, amended by openspec simplify-defects-list,
  R1).** A SUGGESTION row in the list anatomy whose confirm does
  something other than create a defect SHALL say so in an auxiliary
  suffix chip at `--tor-text-min` (the registry reads the app scale):
  "merge candidate", "verify" or "scope", rendered with its word at
  every tier. A plain fingerprint suggestion and an imported Allure category
  (both create a defect) SHALL carry NO kind chip:
  its `SUG-` id chip, its ring and the fact "Suggested" already tell it
  from a defect, on every row and with no collision heuristic. The word
  "suggestion" SHALL NOT appear on a list row beside "Suggested". The
  full kind stays in the row's tooltip, and the detail says what
  confirming does. Defect and mute rows SHALL NOT carry the chip (their
  kind mark is the state glyph and its word). The list row's treeitem accessible
  name IS its visible text, its parts separated, never one run-together
  string (the requirement "The registry row's name is its visible
  text": the id chip, the kind chip where one renders, the facts, the title and the
  override or fallback chip, in that order).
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
- **THEN** the suggestion row shows its `SUG-` chip, the suggestion's
  ring and "Suggested" while the defect row shows its `DFC-` chip, its
  state glyph and its state word, neither carries a kind chip, and both
  rows' treeitem names read separated, each its visible text in order
  ("SUG-… Suggested · 9× · … <title>" vs "DFC-… New · 2× · … <title>":
  the id chips in the display law's short form)

#### Scenario: a suggestion that does not create a defect says so

- **WHEN** the registry lists a merge candidate, a verify and a scope
  suggestion
- **THEN** their chips read "merge candidate", "verify" and "scope", and
  no list row holds the word "suggestion"

#### Scenario: a suggestion row is two lines at 1440

- **WHEN** the registry renders at 1440 in its default pane with a plain
  suggestion, a verify and a scope suggestion of any count, and a merge
  candidate of up to 999 occurrences
- **THEN** each row is two lines, the facts on the id chip's line and the
  title under them, 52px as a defect's row is; restoring the
  "fingerprint suggestion" chip reds the cell (66px, three lines)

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

### Requirement: Entry points consistent
Every entry SHALL open the same view at the same route (registry row,
row verb, overview stat, deep link, compare back-link, report chips);
outside entries land in the pane with full width remembered for the
session (Q2); tracker-issue links carry `?full=1`.

#### Scenario: The nav=0 embed stays bare through a deep link
- **WHEN** a defect detail opens from a report chip carrying `?nav=0`
- **THEN** the view opens at the same route with its query intact and the
  shell stays hidden

### Requirement: Fingerprint matching on ingest

Failures SHALL fingerprint-match existing defects (attach the occurrence, suppress
re-triage) or produce triage suggestions; matching is conservative by default.
The signature SHALL be `status + first M message lines + the anchored window of
N distinct surviving trace frames` (M configurable via `fingerprint.message_lines`,
default 1; N via `trace_lines`, default 3). The anchor SHALL be `top` (the first
N surviving frames, default for both statuses), `bottom` (the last N surviving
frames, the raise chain), or `auto` (broken -> bottom, failed -> top), resolved
per project through the fingerprint knob planes. The case stable key SHALL NOT
enter the fingerprint hash by default (the owner's ruling: "Do not use test
cases in the fingerprint"); the `case_scoped` knob restores the historical
case-keyed hash. The bottom-anchored window SHALL also be computed and stored as
the `rootCause` signature (informational, never the matching key unless the
anchor knob selects bottom). Two failures with the same raise chain but a
different first message line and different entry frames SHALL remain different
fingerprints under every anchor (no merge-by-message-normalization default; the
conquest-vs-orthanc ruling: "I agree with the two different paths it should be
two defects"). Matching SHALL run in order: tier-0 custom patterns first (by
regex, full confidence; within tier-0 the HUMAN-AUTHORED customs (`lifecycle`
`authored` or `accepted`) come first, priority then created_at among them, and
the plugin-authored `auto_merged` rules come after every human-authored rule
whatever the priorities, priority then created_at among themselves, so a human
rule that matches a failure preempts every plugin rule), per-defect
pattern overrides second (by regex, full confidence — subsumed into tier-0 by
the custom-patterns migration), computed fingerprints third (message + trace
normalized-identical under the effective anchor, full confidence), then the
message-only tier (same normalized message lines, different surviving trace)
which SHALL only produce a `confidence: "medium"` suggestion linked to the
candidate defect — never an auto-attach. A custom pattern with a referenced
target and `auto_merge` off SHALL likewise produce a suggestion on the target
(the confirm gate; for a SUPPLEMENT-mode custom the computed `match` link
STILL lands on the computed defect — the suggestion is the target's, and
confirming it writes the `custom`-kind link, never a match steal);
`auto_merge` on attaches directly. A STANDALONE custom with `auto_merge` off
(the shape only an auto-merged plugin rule holds; the human create and edit
verbs never write it) SHALL let the computed match land untouched and SHALL
mint a confirm-gate suggestion on the pattern-born defect for each distinct
failure shape it matches (the mint is keyed on the failure's computed
fingerprint, never on the rule), never an attach,
never a custom-kind link, never a suppression; a `proposed` plugin rule SHALL
not participate in matching at all. Failures with no
surviving trace frames SHALL participate via the message-only tier. An inactive
custom target or defect SHALL be skipped; a target merged away SHALL re-point
its custom to the survivor at merge time; a muted target still attaches. A
custom or override SHALL NOT be shadowed by the computed fingerprint it
replaces: its abandoned shape is unclaimed and failures of it SHALL produce
fresh suggestions (the no-resurrection rule). On overlap between a custom, an
override, and a computed fingerprint, the custom SHALL win (priority), then the
override, then the computed. Every `match`-kind write SHALL consult the
result's current holder: live paths (the ingest stamp, the consumer, the
confirm verbs, the generic backfill) SHALL keep an existing foreign primary —
a tier-0 routing records its visibility as a `custom`-kind evidence link
instead — and ONLY the re-triage pass and the custom-pattern backfill SHALL
move the primary (delete-then-attach, both sides recounted).

#### Scenario: Recurring failure

- **WHEN** the same failure signature arrives in a later testrun
- **THEN** the result attaches to the existing defect and renders as a known failure

#### Scenario: The same failure shape across cases is one defect by default

- **WHEN** two different cases fail with the same status, message lines and anchored trace frames
- **THEN** both results attach to the same defect (the stable key is not in the hash)
- **AND** a deployment that turns `case_scoped` on splits them again (the historical shape)

#### Scenario: The anchor moves the trace window, never the message

- **WHEN** a project selects the bottom anchor and eleven per-test failures share one raise chain with per-test entry frames
- **THEN** their fingerprints collapse onto the message line's namespaces (2 defects for the conquest-vs-orthanc shape)
- **AND** the first message lines still split different namespaces (bottom never normalizes the message away)

#### Scenario: Auto anchors by fail type

- **WHEN** a project selects the auto anchor and the same suite fails with broken (infra) and failed (assertion) variants of the same shape
- **THEN** the broken variants match on their bottom (raise-chain) window and the failed variants keep their top (failing-line) window

#### Scenario: Message-only match suggests a merge

- **WHEN** a failure shares the normalized message with an active computed defect but the surviving trace frames differ
- **THEN** a suggestion opens with `confidence: "medium"` and the candidate defect linked, carrying both contexts
- **AND** the occurrence is not attached until a human confirms (one-click merge: attach + case link, no fingerprint rewrite)

#### Scenario: Override splits an over-merged defect

- **WHEN** a human saves a narrowed pattern override on a defect
- **THEN** occurrences the pattern no longer matches are detached and re-enter the matching order as fresh suggestions
- **AND** future failures of the abandoned fingerprint shape produce suggestions instead of re-attaching

#### Scenario: A custom pattern outranks the computed signature

- **WHEN** an incoming result matches a tier-0 custom (replace mode) whose target differs from the defect its computed fingerprint would name
- **THEN** the result attaches to the custom's target and the computed match is suppressed

#### Scenario: A supplement-mode custom keeps both

- **WHEN** a supplement-mode custom with `auto_merge` on matches a result whose computed fingerprint names a DIFFERENT defect than the custom's target
- **THEN** the computed `match` link lands on the computed defect and a `custom`-kind link lands on the target; clearing the custom releases only the `custom` link

#### Scenario: A supplement-mode custom with auto_merge off gates its target

- **WHEN** a supplement-mode custom with `auto_merge` off matches a result whose computed fingerprint attaches to the computed defect
- **THEN** the computed `match` link lands AND an open suggestion names the custom's target (proposed by the custom, medium confidence)
- **AND** confirming that suggestion writes the target's `custom`-kind link — the computed defect keeps its `match` link (never a steal)

#### Scenario: Live matching never steals a primary

- **WHEN** a tier-0 custom routes a result another defect already holds the `match` link of (a replayed consumer event, the generic backfill)
- **THEN** the existing primary stays and the routing lands as a `custom`-kind evidence link — never a constraint error, never a retry-forever poison pill

#### Scenario: A plugin rule never preempts a human rule

- **WHEN** a human-authored custom at a low priority and an auto-merged plugin rule at a high priority both match one failure
- **THEN** the human rule answers it, and the plugin rule contributes no suggestion for that failure

#### Scenario: An auto-merged plugin rule keeps the computed match and suggests

- **WHEN** a failure matches an auto-merged plugin rule and its computed fingerprint names a computed defect
- **THEN** the computed `match` link lands on the computed defect, one open suggestion names the rule's pattern-born defect, and no link lands on the pattern-born defect

#### Scenario: A proposed plugin rule is not in the order at all

- **WHEN** a failure matches a `proposed` plugin rule and nothing else
- **THEN** the failure resolves exactly as it would without that rule: the computed ladder and its suggestion tiers decide

### Requirement: Mute with reason and expiry
Mutes SHALL carry reason + expiry (manual or defect-driven), be visible in the UI-facing
APIs, and lift automatically on expiry or defect resolution.

#### Scenario: Defect-driven mute lifts
- **WHEN** a defect transitions to fixed
- **THEN** mutes it drove are lifted and affected cases re-evaluate on the next run

### Requirement: Signature transparency and editable patterns

Defects and triage suggestions SHALL store the normalized signature lines
(status, message lines, ordered trace frames) alongside the hash, and the API
SHALL expose them plus the generated concrete regex pair (message regex; ordered
trace regex) round-tripped from the stored lines: `<n>` numbers, `<uuid>`,
`<ts>` epoch|ISO, `<hex>`, `<dur>` duration tokens each expand to a concrete
value pattern matching raw failure text. Each defect SHALL carry a recorded
`match_source` (`computed` | `override`; the CHECK constraint is unchanged).
The migration SHALL NOT reset it: `override` marks a defect whose own
computed shape a replace custom abandoned. It is set on the ORIGINAL target
at create time (and on a supplement-to-replace edit), and cleared when no
active replace custom originally targeted it (or on a replace-to-supplement
edit); a merge re-point does NOT flip the survivor (the survivor's own
legitimate fingerprint stays live); supplement-mode targets stay
`'computed'` — the computed tier, the message-only tier and the
alias claim gate all key on this value, and resetting it would resurrect the
old fingerprint the override meant to abandon (the no-resurrection rule).
Their pattern lives on in `custom_patterns` — the pattern row is the
provenance — and the `override_*` columns retire. The editable pattern surface
SHALL be custom patterns (tier-0 routing rules, replace or supplement with a
reference; standalone customs create their pattern-born defect in the same
transaction — fp_type per the pattern's column, fingerprint = the normalized
pattern hash, signature = the pattern's normalized lines, `message_key` empty so
the message-only tier never sees it; editing a standalone custom's regex
rehashes the defect's fingerprint/signature in the same transaction). The
per-defect endpoints (`PUT`/`DELETE /defects/{id}/pattern`) SHALL delegate to
custom-pattern upserts and be deprecated in OpenAPI after the migration;
project-level customs live at `/projects/{id}/custom-patterns` (CRUD, dedup 409
on an identical active pattern, mandatory preview —
`POST /projects/{id}/custom-patterns/preview` (the defect-scoped
`/defects/{id}/pattern/preview` stays as a delegating alias) — with the
breadth confirm above 10% of the project's failures), and every authoring verb SHALL be audited.
A broadening save resolves the open suggestions it covers (a bounded set, never
a backfill) and does not touch attached results.

#### Scenario: The popover explains the fingerprint
- **WHEN** a defect created from a fingerprint suggestion is read
- **THEN** its payload carries the stored signature, the generated regex pair, and `matchSource`
- **AND** the generated regexes match fresh raw messages/traces of the same failure shape under noise

#### Scenario: Broadened override absorbs without duplicates
- **WHEN** a human broadens a defect's override to cover a shape with an open suggestion
- **THEN** the covered suggestion resolves confirmed and future failures of that shape attach via the override without opening duplicates

#### Scenario: A standalone custom pattern

- **WHEN** a user creates a custom pattern without a signature reference
- **THEN** a pattern-born defect is created in the same transaction, and the
  next matching incoming result attaches to it

#### Scenario: A migrated override defect is not matched by its old shape

- **WHEN** a defect whose override was migrated into a replace-mode custom
  recurs with the abandoned fingerprint shape
- **THEN** it is not attached and produces a fresh suggestion (the
  `match_source='override'` gate survives the migration)

### Requirement: Evidence-based verification as a layered policy

The platform SHALL resolve one resolution policy per defect at
global > space (future) > project > per-defect override, merging
field-wise (`mode`, `n`, `withinDays`; absent fields inherit the next
plane; the built-in default is `occurrence` with `n` 3) and SHALL
state the source of every field on the effective read. Modes: `manual`
SHALL never auto-verify; `occurrence` SHALL verify a fixed defect
after N consecutive non-occurrences after `fixed_at` (explicitly
linked defects: N runs whose latest attempt of every linked case is
green; scope defects: N runs matching the scope with no
fingerprint/override match), where an occurrence resets the evidence
and a run exercising only part of the linked set or a flaky pass is
neutral; `quietWindow` SHALL keep the legacy rule (linked cases all
green after `fixed_at` / no scope-matching failure for the window).
The verify transition's triage row SHALL carry the policy snapshot
(mode, N, source). Fixing SHALL stay manual; the state machine and
written transitions are unchanged.

#### Scenario: N consecutive greens verify
- **WHEN** a defect with linked cases is fixed and the following three runs exercise every linked case with a green latest attempt
- **THEN** the sweep verifies it and the triage row names the rule (`occurrence policy N=3 (source: …)`) and the evidence

#### Scenario: A red run resets the streak
- **WHEN** a linked case fails in a run after `fixed_at`
- **THEN** the evidence count restarts (recurrence reopens the defect; a re-fixed defect needs N fresh greens)

#### Scenario: The bound surfaces, never flips
- **WHEN** the policy carries `withinDays` and the bound passes without N evidence runs
- **THEN** the defect stays fixed-unverified and exactly one `kind: "verify"` queue row surfaces for a human decision; confirming verifies, dismissing keeps waiting, and the row never re-mints on the same fix

#### Scenario: Per-field inheritance
- **WHEN** the global plane sets `quietWindow` and the project sets only `n`
- **THEN** the effective policy is quietWindow with the project's n, and the effective read names each field's plane

#### Scenario: Legacy window keeps working
- **WHEN** a deployment configured `verify_window_days` (triage.yaml or env)
- **THEN** boot maps it to the global quietWindow policy once (an admin-set row wins) and the legacy behavior is unchanged

### Requirement: Human re-open exempts a defect from auto-verify

The platform SHALL exempt a defect from automatic verification for its
lifetime when a human-in-origin actor (any actor other than the
system's own recurrence automation and plugins) re-opens it
(fixed/verified → known). The exemption SHALL survive the next fixed
transition and SHALL end at a verified or invalid transition; a
system-driven recurrence re-open SHALL never pin it. The exemption
SHALL be stated on the defect's effective-policy read.

#### Scenario: Automation never fights the human
- **WHEN** a human re-opens a verified defect and it is later fixed again with N green runs
- **THEN** the sweep leaves it fixed (exempt) until a human verifies or voids it

#### Scenario: The system reopen does not pin
- **WHEN** a recurring failure re-opens a fixed defect through the consumer
- **THEN** the defect is not exempt and a later fix can auto-verify

### Requirement: Resolution policy surfaces

The platform SHALL expose the effective policy with per-field
provenance per project (and per defect through the defect detail),
per-defect overrides via the defects API, the global policy via an
admin-validated surface (stored as the `triage.resolution` settings
row), and the project layer via the project settings KV
(`resolution_policy`, shape-validated). Policy writes SHALL refuse
unknown fields and out-of-bounds values naming the accepted shapes;
corrupt stored rows SHALL fall back to the next plane loudly (log),
never 500.

#### Scenario: The defect view names the source
- **WHEN** a defect detail is read
- **THEN** the payload carries the effective policy, the headline source, the raw override, and the exemption flag

#### Scenario: Junk refuses honestly
- **WHEN** a policy write carries an unknown field, an unknown mode, or n outside 1-50
- **THEN** the write refuses with a 400 naming the accepted vocabulary

### Requirement: Fingerprint knob planes and the flip law

The fingerprint's `case_scoped` and `signature_anchor` knobs SHALL resolve per
project at project > global (the settings-plane house pattern; the project
override wins): global = the `triage.fingerprint` settings row (partial JSON
object, strict unknown-key parse; a corrupt row logs loudly — rate-limited, one
line per plane per window, never per failed result — and falls back to the
next plane, never a 500), project = the `project_settings.fingerprint_policy`
key (partial object, absent fields inherit, shape-validated on write). The
global row's admin write surface today is the generic `PUT /api/v1/settings`
(admin, audited); a dedicated validated editor route is deferred (the
resolution-policy editor precedent is the follow-up; ledgered there).
triage.yaml / env values (`fingerprint.case_scoped`,
`fingerprint.signature_anchor`) SHALL seed the global row once at boot when
explicitly configured; an admin-set row always wins. Defaults SHALL be
`case_scoped: false` and `signature_anchor: "top"` (both statuses).

Because fingerprints are computed at ingest and stored on defects and
suggestions, a knob flip SHALL NOT version-cut: new-formula results must never
silently over-split existing defects. A flip SHALL be completed by the
admin recompute pass (`testorama admin fingerprint-recompute`): every stored
fingerprint, signature and message key is recomputed from each defect's seed
result (its earliest occurrence) under the current effective config; the pass
writes NOTHING for rows whose recomputed identity is unchanged (a free re-run
bumps no updated_at), and OVERRIDDEN defects keep their dormant stored
identity (their earliest occurrence post-merge can be the merged source's;
rewriting the dormant columns from it would leave ClearPatternOverride
restoring the wrong shape — they are skipped and counted in the report). Open
fingerprint suggestions are re-keyed the same way; a row whose recomputed
identity an ACTIVE computed defect now owns SHALL resolve confirmed with its
result attached and its case linked (the absorb-attach shape — had the
failure arrived under the current formula it would have attached, and
attachTx's suppress rule would have resolved the row); colliding open rows
fold into the EARLIEST row by first_seen (id as tiebreak; occurrences summed,
last-seen maxed, the survivor keeping its own defect pointer and inheriting
the folded row's only when it has none). Two defects that collapse onto the
same recomputed fingerprint SHALL NOT auto-merge: matching prefers the
ordered first (known > new > fixed, oldest first) and the twin stays for a
human merge. The pass SHALL be idempotent, chunked, per project or global,
and SHALL report recomputed / skipped (seedless, overridden) / folded /
absorbed counts. The identical portable SQL SHALL run on both SQLite and
Postgres.

The upgrade flip SHALL NOT be silent (the formula stamp): a settings row
`triage.fingerprint.formula` SHALL carry the formula generation the stored
fingerprints speak. A fresh database (no defects) is stamped `v2` at boot; a
database WITH defects and no stamp SHALL warn on EVERY boot, naming
`testorama admin fingerprint-recompute`, until the pass runs; every completed
recompute pass stamps the row. Boot-log surface only (no UI).

#### Scenario: The flip never silently over-splits

- **WHEN** an upgrading deployment flips from the historical case-scoped hash to the unscoped default and runs the recompute
- **THEN** stored defects match new results again (recomputed under the new formula) and the report states what moved
- **AND** two case-split defects that collapse onto one fingerprint both remain defects until a human merges them

#### Scenario: The upgrade flip is never silent (the formula stamp)

- **WHEN** a database carrying defects boots without the `triage.fingerprint.formula` marker
- **THEN** the boot log warns on every boot, naming `testorama admin fingerprint-recompute` (a fresh database is stamped at first boot and never warns)
- **AND** a completed recompute stamps the marker; the next boot is silent

#### Scenario: A twin merge lands the occurrences in the survivor

- **WHEN** three recompute-collapsed twins share one fingerprint and a human merges the middle twin into the newest survivor
- **THEN** the merge answers already-covered (the survivor's pattern already covers the source's shape) and the detached occurrences attach to the SURVIVOR
- **AND** the ordered-first twin never claims them by shared fingerprint (the survivor is pinned; the source still voids)

#### Scenario: A corrupt global row never breaks matching

- **WHEN** the `triage.fingerprint` settings row holds junk
- **THEN** the row is ignored with a loud (rate-limited) log and the next plane (project override, then defaults) answers

### Requirement: The registry bulk MERGE verb

The defect registry's bulk bar SHALL offer one Merge verb for a multi-selection
of two or more defects in open or fixed states: the triager picks the survivor
(one of the selected), and each other selected defect merges into it through
the atomic merge flow (pattern broadened or its honest reason stated, source
voided, its occurrences pinned to the survivor, optional retire),
landing every occurrence in the survivor. The verb SHALL state its consequence
before it fires (the strip copy names the survivor and that the non-survivors
stop matching). A selection of medium-confidence message-tier suggestions
(merge candidates with a linked defect) SHALL get the same Merge verb: each
row confirms as the one-click merge (attach + case link, no fingerprint
rewrite) behind a consequence strip. Plain fingerprint misses and verify rows
SHALL NOT offer Merge (nothing to merge into). A mixed defects-plus-suggestions
selection SHALL offer no Merge; its ways out are the requirement "A mixed
selection offers both ways out"'s (openspec simplify-defects-list).

#### Scenario: Many defects land in one survivor

- **WHEN** a triager selects three defects, picks the survivor and confirms the merge strip
- **THEN** the two non-survivors are voided and their occurrences attach to the survivor — a broadened survivor claims them through its fresh override, an already-covered survivor is PINNED them (recompute-collapsed twins share the survivor's fingerprint and matching alone would prefer the ordered-first twin), and a non-representable union (opposite wildcards, a patternless target) is PINNED them just the same: every merge lands every non-survivor's occurrences in the survivor, the honest reason stated, and nothing re-enters triage
- **AND** the copy states the consequence first, names the survivor, and contains no em-dash

#### Scenario: Message-tier suggestions merge in bulk

- **WHEN** a triager selects three medium-confidence suggestions and fires Merge
- **THEN** each attaches its occurrence and links its case to its own candidate defect
- **AND** no fingerprint is rewritten anywhere

### Requirement: The root-cause signature surface and fast merge

The bottom-anchored root-cause window SHALL be stored on every defect and suggestion
(`signature.rootCause`, informational — never the matching key unless the anchor knob
selects bottom) and hashed into an indexed `root_cause_key`. The defect detail SHALL
answer the shared-by-root-cause group (`rootCauseGroup`: the other mergeable defects
sharing the key, capped with honest totals, visibility-gated, plus the count of open
suggestions riding the chain). The signature card SHALL render the root-cause lines as
info and, when twins exist, offer FAST MERGE: one verb (behind a two-step confirm —
merges are always T2) merges every listed twin into THE VIEWED DEFECT (the context is
the pick) through the atomic merge flow; the merged pattern keeps them attached going
forward, and open suggestions the pattern covers absorb while the rest stay queued.

#### Scenario: Eleven tests, one raise chain

- **WHEN** a triager opens a per-test defect whose root-cause group lists the other tests failing on the same raise chain
- **THEN** the card names the twin count and the open suggestions riding the chain
- **AND** fast merge lands every twin's occurrences in the viewed defect, stating the consequence before it fires

### Requirement: One runs surface for every defect kind

Defects, suggestions and mutes SHALL render their test-run listing
through one shared surface (the same grouping toggle with its persisted
preference, the same row grammar, the same counters); a suggestion is
a defect that is not confirmed yet, and the surfaces SHALL NOT fork.
The suggestion rides the queue-occurrences lane scoped to runs; the mute
rides its case's result history with cursor-complete pagination (no
silent caps).

The surface's polish laws (fix-ui-polish): the row carries no visible
status word (the shape-coded icon carries it in title/aria); the res_
id renders inside the row's expanded panel, never at list level; the
transient 'attached' mark reads the accent family, never the amber
diff mark; under By test name the branch chip leads the row's chips;
the tool row reads the loaded summary 'N test runs · N tests' with
'loaded so far' while a page remains, and carries Expand all /
Collapse all quiet verbs acting on the visible groups; the dead vs
reads text-muted with no opacity overlay; and the whole listing is a
keyboard tree (role=tree, one roving tab stop, bands level 1 and rows
level 2) where ↑/↓ walk the visible stops, →/← expand and collapse,
Home/End land on the ends, and Enter opens (a band toggles, a row
follows its result link).

#### Scenario: A suggestion beside a confirmed defect

- **WHEN** a user opens the runs tab of a suggestion and of a confirmed
  defect over the same data
- **THEN** both render the identical surface grammar (toggle, group
  headers, row columns, chips) with only the subject copy differing

#### Scenario: The row anatomy under the polish pass

- **WHEN** a failure row renders at list level
- **THEN** its status word is absent from the visible row and rides
  the status icon's title and aria-label
- **AND** no res_ id renders at list level; expanding the row shows
  the full result id in its panel

#### Scenario: The keyboard tree

- **WHEN** the listing has focus and the user presses arrow keys
- **THEN** ↑/↓ move focus between the visible group bands and rows,
  →/← expand and collapse them, and Enter opens the focused stop
  (a band toggles its group, a row opens its result in the run report)

### Requirement: Pattern edits re-triage existing results

Saving a defect pattern edit SHALL narrow synchronously: the defect's own
non-matching occurrences detach (bounded — never a project-wide scan by
default), and released occurrences re-resolve through the matching order as
fresh suggestions, releasing both occurrence links and fingerprint aliases;
first-match stamps stay frozen (the snapshot law), both sides' counters
recompute, and unaffected results are no-ops. The prior synchronous
project-wide rescan on every save is RETIRED (the owner's ruling: "usually no
backfill on pattern change") in favor of an opt-in long-running backfill: the
chunked, resumable job (`/projects/{id}/custom-patterns/{pid}/backfill` with
status and cancel) runs below consumer priority. Patterns SHALL carry
`match_count` and `last_matched_at`; the preview reports the historical match
count; a pattern with zero matches shows the backfill call to action.

#### Scenario: A pattern change moves an occurrence

- **WHEN** the optional backfill runs for an edited pattern that now
  matches a failure that belonged to another defect with lower rank
- **THEN** the occurrence moves to the edited defect, both sides'
  counters recompute, and the original first-match stamps are unchanged

#### Scenario: The no-backfill default

- **WHEN** a custom pattern is created and results that would match it already
  exist
- **THEN** those existing results are untouched until the optional backfill
  runs; only new incoming results attach

### Requirement: The defects registry filters structurally

The defects registry SHALL carry ONE `TorFilter` inside its
`TorFilterBar` (openspec add-ui-page-anatomy, R-U3): words and
structured tokens in the same bar, as in the report and Cases. The
text-mode search bar SHALL be removed. The one bar SHALL keep BOTH the
owner asked for on 2026-11-16, verbatim: "We need both, search and
filter, e.g. only defects from one test run"
(`openspec/changes/archive/2026-11-16-fix-defects-surfaces/proposal.md`).
The words are the search: free words SHALL match titles exactly as the
old `?q=` search did (each bare word its own `title~=` term, joined
with `and`; each `title LIKE '%word%'` on the server under the same
predicate `?q=` applies per dialect: the host's `rawGrammar` maps each
bare word to its own term, as the report's hook does, never to a
phrase), and while every term of the filter is a `title~=` term (a
bare word's mapping or a typed `title~=`) the client text pass SHALL
stay over the suggestion and the mute rows, each term's value its own
word (today's
`rowSearchText`, `registryRows.ts`, as `DefectsView.vue`
runs it): a suggestion by its message, its trace and its case, a
mute by its case and its reason, each word its own term joined with
`and`, so a word never removes a suggestion or a mute. The tokens are
the filter: structured tokens SHALL keep the closed defect grammar
(status, category, testcase, testrun and the new title field),
including a test-run dimension listing only one run's defects, and a
term on any field other than `title` SHALL remove the suggestion and
the mute rows (they are not defects and cannot match the grammar),
with no client text pass left to run. The host reads the committed
terms' fields and never the raw text, which the bar's `rawGrammar`
(`TorFilter.vue`) has already turned into `title~=` chips. The bar's one placeholder SHALL name what the words
match (titles, messages and test cases) and SHALL NOT promise titles
alone. `?q=` SHALL keep its behaviour on the wire.

A Defects address that carries `?q=` SHALL be read as one term of the bar,
`title~=` with the whole value as its one phrase, joined with `and` to the
address's `?filter=` as a whole. The term SHALL stand in the bar as any term
does and come off as any does; the page SHALL ask the server with the filter
alone. A blank `?q=` SHALL add no term. Reading the address SHALL NOT rewrite
it; the first change of the filter SHALL write `?filter=` and drop `?q=`.

#### Scenario: Only defects from one test run

- **WHEN** the owner filters the registry to a specific testrun
- **THEN** only defects with occurrences in that run are listed

#### Scenario: Free words match titles

- **WHEN** the owner types `card form` into the registry's one filter
- **THEN** the filter reads `title~=card and title~=form` and the list
  narrows to the defects whose title contains both words, in any
  position ("card form", "form card", "card validation form"), never
  the phrase alone

#### Scenario: Bare words keep the suggestions and the mutes

- **WHEN** the registry's one filter holds `card` and nothing else, a
  suggestion's message contains "card" and a mute's reason contains
  "card"
- **THEN** the list shows the defects whose title contains "card"
  beside that suggestion and that mute, and when a term on another
  field (the status, open) is added to the bar the suggestion and the mute
  leave the list and only the open defects whose title contains "card"
  remain

#### Scenario: One bar

- **WHEN** the registry renders at any width
- **THEN** exactly one `TorFilter` sits in its `TorFilterBar` (L29),
  and no second text field renders above or below it

#### Scenario: A link with ?q=

- **WHEN** Defects opens with `?q=card form` on a list where one defect's
  title and one suggestion's message hold that phrase
- **THEN** the bar holds one term, title contains "card form", and the list
  shows that defect and that suggestion; the bar left empty reds the cell

#### Scenario: The word comes off

- **WHEN** the reader takes that term off, and then reloads
- **THEN** the whole list stands both times and the address holds neither
  `q` nor `filter`; `q` left in the address reds the cell

#### Scenario: ?q= beside a filter with an or

- **WHEN** the address holds `?q=card` and a filter of two alternatives
- **THEN** a defect is listed only when its title holds "card" and one of the
  two alternatives matches it; the filter joined without its brackets reds
  the test

### Requirement: The run page carries a Defects tab

The test run page SHALL show a Defects tab listing only the defects
related to that run: a master-detail whose left plane carries the
defects-context structured filter (status/category/testcase/testrun)
scoped `testrun==<this run>`, the run's defect rows, and the
merge-candidate suggestions into this run's defects; selecting a
defect shows all tests with that defect in this run in the right
plane. Each row keeps an open-the-defect-page affordance.

THE DETAIL IS THE REPORT'S ONE DETAIL LOCATION AT EVERY TIER (the
Workspace law, `design-system`: the right pane is a sheet below 1024;
the owner, 2026-11-19: "Defect details needs to be at the same
location the test details are"): from 1024 the pick's detail is the
right plane; below 1024 it is the detail SHEET over the list, opened by
a fresh pick from every open path (a tap, a click, the keyboard's
Enter on the row's open verb), by a URL that carries the pick (a share
link, a reload), and by no other event. The pick SHALL be
URL state at every tier (the hash's `pick` segment, "The report's tab
rides the URL hash"): on the Defects tab the sheet is open exactly
while the URL carries the pick; a pick kept under another tab stands
unshown, and its detail returns with the tab. The sheet SHALL carry the
wide plane's payload whole: the
tests with the picked defect in this run above the picked row's own
defect view, in its sheet posture (its bar drops: the sheet's header
carries Back reading "Defects", no title, and the pick's pager cluster:
the position, previous, next and the open-standalone verb). The list
under the overlay SHALL stay mounted.

#### Scenario: Opening a test run

- **WHEN** the owner opens a test run and picks the Defects tab
- **THEN** the tab lists that run's defects and no others, with the
  structured filter scoped to the run

#### Scenario: The structured filter narrows within the run

- **WHEN** the viewer adds `status==known` on the tab's filter
- **THEN** the tab's defect rows narrow to this run's defects with
  that status (the run scope stays ANDed)

#### Scenario: A row tapped on a phone opens the sheet

- **WHEN** the report renders at 390 with touch on the Defects tab and
  the viewer taps a defect row or a suggestion row
- **THEN** the detail sheet opens over the list, a dialog labelled
  "Defect details" whose Back reads "Defects"; the tests of this run
  list above the row's defect view; the URL carries
  `#tab=defects&pick=<the row's id>`; the list is still mounted under
  the overlay

#### Scenario: The keyboard's path at 390

- **WHEN** the viewer moves focus to a row's open verb at 390 and
  presses Enter
- **THEN** the sheet opens as on a tap; Escape or the Back row closes
  it through the URL and focus returns to that row's open verb

#### Scenario: The tab opens unbanded on a phone

- **WHEN** the Defects tab opens below 1024 with no pick in the URL
- **THEN** no row is banded and no sheet is open: the list is the page

#### Scenario: From 1024 the pane, as before

- **WHEN** a row is picked at 1024 or wider
- **THEN** the pick's detail opens in the right plane, its payload and
  bar unchanged, and the URL carries the pick

#### Scenario: A test of the list, and Back

- **WHEN** below 1024 the viewer taps a test in the sheet's tests list
  and presses browser Back
- **THEN** the sheet shows that test's detail (its Back reading
  "Defects") on `#<resultId>&tab=defects&pick=<id>`, and Back returns
  to the picked row's sheet with its tests list

### Requirement: Filter popups never clip behind the rail

Quick-filter popups on the defects surface SHALL render above the
navigation rail at every viewport tier.

#### Scenario: The Category popup opens

- **WHEN** the owner opens the Category quick filter
- **THEN** the popup is fully visible, overlapping the rail, never
  clipped by it

### Requirement: Defect deep links stay open beyond the registry's pages
A defect-detail URL (the report's Defects tab links, pasted links, bookmarks) SHALL open
the defect's detail pane regardless of whether the defect appears in the registry feed's
loaded pages — the URL is the truth; registry page caps, searches and filters never clear a
defect id the route names.

#### Scenario: A defect past page one of the registry

- **WHEN** a defect beyond the registry's first open/closed pages is
  deep-linked (the report's Defects tab row on a registry with more
  than one page)
- **THEN** the defect's detail pane opens; the selection is not
  cleared by the registry feed landing

### Requirement: The triage queue carries a run dimension

The queue endpoint (`GET /triage/queue`) SHALL scope its feed to a test
run on `?testrun=<id>`: a fingerprint-kind suggestion is in the run iff
a failed/broken result of the run carries its fingerprint (computed
under the project's effective config — the matcher's own tier-2 law,
never a stored-hash-only guess), and a scope-kind suggestion iff its
case carries a failed/broken result in the run. Each run-scoped row
SHALL answer `runOccurrences` (how many of the run's failures ride it)
alongside its whole-history occurrence counter, and a run with no
failures SHALL answer the honest empty list. The dimension composes
with the existing state/kind/category filters and the visibility
boundary (an invisible run is the same honest empty list).

#### Scenario: The failing run's pending suggestions

- **WHEN** a run's failures fell to the fingerprint-miss tier and the
  queue is read with `?testrun=<that run>&state=open`
- **THEN** the feed lists exactly the open suggestions whose
  fingerprints the run's failures carry, each with `runOccurrences`
  counting the run's own failures on that suggestion

#### Scenario: The confirmed defect's suggestion never appears

- **WHEN** a run's failure attached to a confirmed defect at ingest
  (tier 1/2 attach, no suggestion minted)
- **THEN** the run-scoped open feed does not list it (attachment
  suppresses re-triage; there is no row to scope)

#### Scenario: A green run answers empty

- **WHEN** the queue is read with `?testrun=` naming a run without
  failed/broken results
- **THEN** the feed is the honest empty list

### Requirement: The pattern web surface (popover, editor, merge, split)
The defects view SHALL surface the defect-signature model on the existing
triage API, without modals: popovers and inline confirm strips only.

- **The signature popover** SHALL render, per defect AND per triage
  suggestion, the stored normalized signature lines (status, message
  lines, trace frames), the generated message/trace regex pair (from the
  defect payload, or generated client-side from the suggestion's stored
  lines), recent matching examples, and a plain-language token legend
  (`<n>` numbers, `<uuid>`, `<ts>`, `<hex>`, `<dur>` durations).
- **The pattern editor** SHALL offer the editable regex pair prefilled
  from the defect's current effective pattern (override when set, else
  generated); save SHALL PUT `/defects/{id}/pattern` with the consequence
  stated in an inline confirm (rows that fall out re-enter triage as
  fresh suggestions; open suggestions the pattern covers are absorbed;
  while overridden the computed fingerprint is unclaimed); clear SHALL
  DELETE the override with its consequence stated (computed matching
  returns, previously split occurrences are never silently re-merged).
- **Split preview**: while editing, the editor SHALL preview which recent
  occurrences would re-enter triage under the draft pattern, evaluated
  against each occurrence's real failure text (the per-result document
  endpoint), before any save.
- **Merge**: the message-tier suggestion's one-click merge SHALL be
  surfaced in the queue lane (the confirm endpoint: attach + case link,
  no fingerprint rewrite) with copy stating exactly that; a
  merge-two-defects action SHALL compose the override API (broaden the
  target's pattern to cover the source's shape, then void the source's
  pattern: its occurrences pin to the target outright, whatever the
  broadening's reason, and never re-enter matching; its abandoned
  fingerprint stays unclaimed per the no-resurrection rule, and its
  shape is claimed for the target in the fingerprint registry), with
  the composition stated in the confirm copy.
- **match_source visibility**: overridden defects SHALL carry a marker in
  the registry and the detail pane, with the popover explaining
  precedence: overrides match first, computed fingerprints after; the
  human edit is authoritative.

#### Scenario: The popover explains the fingerprint in the UI
- **WHEN** a maintainer opens the signature popover on a defect or a fingerprint suggestion
- **THEN** the stored signature lines, the generated regex pair, and recent examples render, and no modal is used

#### Scenario: The editor round-trips the override API
- **WHEN** a maintainer narrows the pattern and confirms the inline save strip
- **THEN** the client PUTs the override, states how many previewed rows will re-enter triage, and toasts the server's detached/absorbed counts
- **AND** clear DELETEs the override back to computed matching

#### Scenario: Merge two defects composes the override API
- **WHEN** a maintainer merges defect A into target B
- **THEN** B's pattern is broadened to cover A's shape first, then A's pattern is voided and A's occurrences pin to B outright, whatever the broadening's reason, and A's abandoned fingerprint stays unclaimed
- **AND** the queue's message-tier merge reuses the suggestion confirm endpoint and never rewrites the fingerprint

### Requirement: Manual secondary defect links

A user SHALL attach a second defect to a result by hand (`POST
/results/{id}/defects`, detach via DELETE; triage role, audited) while automatic
matching keeps choosing one `match` link (at most one per result, enforced by a
partial unique index). Custom supplement links carry their own `custom` kind.
Re-triage SHALL move only the `match` link; `manual` and `custom` links survive.
The frozen first-match stamp (`test_results.defect_id`) is never rewritten; the
primary is read from the link kind. Tree grouping picks the primary; occurrence
recounts and auto-verify/reopen evidence count `match` links only — and the
same ruling governs EVERY occurrence surface (deliberate, review fix 12): the
defect's occurrence evidence list, the timeline's occurrence counts, the
case-runs case set, the query grammar's `testcase`/`testrun` filters, the
snapshot boundary tie and the fingerprint-claims seeding all count `match`
links only, because manual/custom rows are evidence — their surface is the
result's defect-links list (the primary first, then the evidence rows).
The `link_kind` migration SHALL name the row matching `test_results.defect_id` the
`match` (else the earliest `created_at`) and mark all other pre-existing rows
`manual`.

THE ATTACH VERB's PICKER IS A DIALOG OVER ITS LIST. The section's attach
picker (`ResultDefectLinks.vue`: the result detail's own surface and the
case view's) SHALL open through the popover engine's `dialog` kind: a
panel whose role is `dialog`, named "Defects to attach", holding the
combobox field ("Search defects to attach"), the search notes and, once
a search answers, the candidates list (in the case view a pick arms the confirm strip in the search's place); the list SHALL be the one listbox
under the panel, named "Defects to attach", its id the field's
`aria-controls` and its rows the options. The trigger's `aria-haspopup`
SHALL read `dialog`, and by the keyboard contract a Tab from the trigger
of the open panel SHALL enter the field. Measured before this change on
the report's Defects tab at 1440 and at 390 in both themes: the panel
wore the listbox role over the field and the notes, axe read
`aria-required-children` critical on the panel at open and with a
candidate, and a Tab from the trigger left the trigger and closed the
panel.

#### Scenario: The manual secondary survives re-triage

- **WHEN** a result carries a manual secondary link and re-triage moves its
  primary to another defect
- **THEN** the manual link survives the move and the occurrence recount stays
  keyed to the primary

#### Scenario: The attach picker's panel is a dialog over one listbox

- **WHEN** the attach picker is open for a triage viewer on the report's
  Defects tab at 390 with touch in each theme, at open and after a search
  answers, its panel and trigger are read by role and attribute, a Tab
  is pressed on the trigger while the panel is open, and axe scans the
  panel at every impact level

- **THEN** the panel's role is `dialog` under its name, the trigger's
  `aria-haspopup` is `dialog`, the one listbox under the panel is the
  candidates list under its own name (none at open, before a search
  answers), the Tab lands on the combobox field with the panel still
  open, and `aria-required-children`, `aria-required-parent` and
  `aria-allowed-role` read zero; with the `listbox` kind mounted again
  the panel's role and the trigger's attribute read `listbox`, the Tab
  leaves the trigger, the panel closes and the scan reads
  `aria-required-children` critical on the panel

### Requirement: The assertion-strict fingerprint window (the fifth)

The system SHALL provide `assertion_strict` as a fifth builtin
fingerprint type: a sync-placement Go detector whose key contains
top's FULL input (the status render, the M normalized message
lines, the N top-window frames — the same renders and passes the
`top` type hashes) PLUS the extras (the M literals-kept message
lines, and the first surviving RAW trace frame with its line
number), framed so every assertion_strict group is a subset of
exactly one top group by construction.

#### Scenario: Literal values and line numbers join identity

- **WHEN** two failures share status, normalized message, and trace
  window but differ in an assertion literal ("expected 5" vs
  "expected 6"), a quote style, or the failing line's number
- **THEN** they hash EQUAL under `top` and DIFFERENT under
  `assertion_strict` (masked noise — paths, retry counts,
  timestamps, vendor frames — never separates them under either)

#### Scenario: The subset property holds by construction

- **WHEN** any two failures hash equal under `assertion_strict`
- **THEN** their decoded leading sections (status, M normalized
  lines, N top frames) are identical, hence their `top` hashes are
  identical — the strict group never spans two top groups (checked
  on the corpus, not assumed)

#### Scenario: Trace-less failures carry no strict fact

- **WHEN** a failing result has no surviving trace frame
- **THEN** no `assertion_strict` fact row is written for it (never
  a hash of the extras alone) and its matching runs under the other
  tiers unchanged

#### Scenario: The encoding is unambiguous

- **WHEN** two key tuples differ in any section content or
  sectionization (quotes, embedded newlines and carriage returns,
  delimiter-lookalike bytes, multi-byte or invalid UTF-8, empty
  sections beside non-empty ones, ["ab","c"] vs ["a","bc"])
- **THEN** their encodings differ (fixed-width section count and
  per-section byte lengths; decode(encode(t)) == t)

#### Scenario: The existing four windows are byte-identical

- **WHEN** the frozen normalizer corpus (testdata/fingerprints.json)
  runs before and after the fifth window lands
- **THEN** the four windows' stored hashes and groupings are
  unchanged and the fixture file is untouched

### Requirement: Assertion-strict is opt-in and never a fallback

The system SHALL gate assertion_strict's fact computation on the
project's active set (enabled[]), SHALL keep it selectable as a
primary, and SHALL refuse it as a declared fallback (its fact
family has holes — trace-less failures mint no fact).

#### Scenario: Opt-in via the active set

- **WHEN** no plane lists assertion_strict in enabled[]
- **THEN** its facts never compute and never store (the detector is
  skipped entirely — stock projects pay nothing), and the default
  active set stays [top, bottom]

#### Scenario: Enabling seeds history

- **WHEN** a project adds assertion_strict to enabled[] (or spells
  it primary with the coherence law pulling it active)
- **THEN** its facts seed at ingest, heal on the consumer, and the
  bounded seed job backfills the 30d/10k window under the
  triage.detection.seed marker discipline

#### Scenario: The fallback refusal

- **WHEN** a policy layer spells fallback: "assertion_strict"
- **THEN** the write is refused with the honest 400 naming the four
  concrete windows (on both the triage parse and the settings KV
  write surface)

#### Scenario: The selector never silently degrades

- **WHEN** a resolved primary is assertion_strict
- **THEN** matching probes exactly the assertion_strict key (an
  explicit branch, never the scope×anchor fall-through that would
  answer top's hash under the strict name — the differs-from-top
  gate)

### Requirement: Strictness is a refinement relation, not a rank

The detector registry's type metadata SHALL carry refinement edges
(assertion_strict refines top; case_top refines top; case_bottom
refines bottom) and the over-merge guidance SHALL branch on those
edges — assertion_strict and case_top are incomparable.

#### Scenario: Incomparability is observable

- **WHEN** a fixture pair shares the case stable key and signature
  but differs in assertion literals, and a mirror pair shares the
  literals but differs in case
- **THEN** each of assertion_strict and case_top separates what the
  other merges, and neither is presented as "stricter" than the
  other in any warning surface (the edges, never a linear rank)

#### Scenario: The line-number warning ships with the type

- **WHEN** a surface lists or enables assertion_strict (validation
  help, OpenAPI, and the future policy picker rendering the
  registry metadata)
- **THEN** it carries the pinned warning: line numbers and literal
  values split groups — identical messages at different lines or
  with different values are different defects under this window

### Requirement: The fallback match source is visible on the defect

The system SHALL carry match_source='fallback' on defects minted
by the declared-builtin-fallback tier (immediate deterministic
causes and park-expiry resolutions), SHALL treat fallback-born
defects as computed-shaped for every identity rule (recurrences,
message-tier candidacy, generated patterns, suggest-role claims —
only 'override' abandons the computed shape), and SHALL show the
fallback provenance on the defect surfaces.

#### Scenario: The chip renders beside the override chip

- **WHEN** a defect's match_source is 'fallback' renders in the
  registry row or the overview
- **THEN** it carries the fallback chip ("matched via the declared
  fallback while the primary was down") with the same placement
  laws the override chip follows

#### Scenario: A fallback-born defect receives recurrences

- **WHEN** a later failure matches a defect born
  match_source='fallback' under the same typed shape
- **THEN** the defect is a full candidate (the identity probes
  match computed and fallback alike) and the attach never
  rewrites the match_source of an existing defect

#### Scenario: The parked shape stays in the queue

- **WHEN** a result parks (its async primary transiently
  unavailable) and later attaches when the cause clears
- **THEN** the triage queue showed the shape under the fallback
  identity during the park, and the attach lands on the defect the
  async primary claims — the queue's row follows the existing
  suggestion lifecycle

### Requirement: Defect detection is a detector platform

Detection SHALL run through a Detector interface (the two builtins as
reference implementations, plugins and sandboxed GUI-authored JS as
async adapters), with a per-project policy selecting the primary, the
ordered suggest list, and per-detector settings — JS detectors
sandboxed with hard budgets, deterministic stubs, preview-before-
activation, and never evaluated in the browser.

#### Scenario: A GUI-authored JS detector

- **WHEN** a project admin authors and previews a JS detector
- **THEN** it runs server-side in the sandbox over the preview's
    failures, shows the merge/split diff, and activates only the
    audited generation

### Requirement: The custom-patterns surface carries plugin proposals and the opt-in

The custom-patterns API SHALL carry on every row the fields `lifecycle`
(`authored | proposed | accepted | auto_merged | revoked`), `proposedBy`,
`ruleKey`, `contentHash`, `acceptedBy`, `acceptedAt`, `revokedBy`,
`revokedAt` and `revokedKind`, SHALL add `POST /api/v1/projects/{project}/custom-patterns/{id}/accept`
(body the custom pattern input, every field optional, scope `defects:write`;
404 on an unknown or foreign id, 409 `pattern-not-a-proposal` on an
`authored` or `revoked` row, the create path's 400 and 409 refusals on the
final shape — a proposal whose own pair an active row holds answers the
pair dedup's 409, and the same accept with an edited pair is accepted)
and `POST /api/v1/projects/{project}/custom-patterns/{id}/revoke`
(scope `defects:write`; 400 `pattern-not-plugin-authored` on an `authored`
row; a second revoke a 200 no-op), and SHALL keep `DELETE` and the `PATCH`
of `authored` and `accepted` rows as before while a `PATCH` of a
`proposed` or `revoked` row answers 409 `pattern-not-a-proposal` and a
`PATCH` of an `auto_merged` row is an accept with the edits, the body's
`active` honoured (`active: false` adopts the rule switched off: it
attaches nothing). The opt-in
read and write SHALL be the routes the plugins spec names
(`custom-patterns/plugin-opt-ins`, read `defects:read`, write
`plugins:write` at the project plane). Every route SHALL enter the
OpenAPI table and its golden; no dated API version SHALL be cut (additive
fields and new routes). The web section SHALL list `proposed` and
`auto_merged` rows with their provenance (the plugin id, the key, the
author), SHALL offer Accept (the editor prefilled with the proposal; its
save is the accept) and Revoke on them and not Delete, SHALL show the
switch per plugin with its consequence in words ("N proposals waiting,
about to be merged": the count at the last read; the flip's answer carries
the true merged, superseded and skipped counts) and disabled with its
reason for a reader who cannot flip it,
SHALL show every id under the ULID display law (`CPT-` plus the last 7,
the full id in the title), and SHALL follow the `testorama-design` skill
and the `ui/` primitives and laws with screenshot evidence at 390, 820
and 1440 in both themes and the opus UI review.

#### Scenario: The list shows the lifecycle

- **WHEN** a project holds two authored rules, three proposals and one auto-merged rule
- **THEN** the list answers six rows, each with its `lifecycle`, the proposals reading `proposedBy` as the plugin id and `active` false, and the existing fields unchanged

#### Scenario: Accept runs the human law

- **WHEN** a developer accepts a proposal whose pair matches 40% of the project's failures without `confirmBreadth`
- **THEN** the answer is 409 `pattern-breadth-confirm` with the preview, the row stays `proposed`, and the same body with `confirmBreadth` true accepts it

#### Scenario: Revoke keeps the content away

- **WHEN** a developer revokes a proposal and the plugin proposes the same content at its next spawn
- **THEN** the row stays `revoked` with `revokedKind` human, and the next list shows it revoked

#### Scenario: A reader sees the switch, an admin flips it

- **WHEN** a viewer and a project admin open the section
- **THEN** both see the switch with its waiting count and the admin's identity on the row, the viewer's control is disabled with its reason, and the admin's flip answers 200 with the true counts of what it did (merged, superseded, skipped)

#### Scenario: A plugin id that was never loaded

- **WHEN** the opt-in PUT names a well-formed plugin id that is not loaded
- **THEN** the row is written and listed; a malformed id answers 400

#### Scenario: The section is verified

- **WHEN** the section's change is reviewed
- **THEN** screenshots at 390, 820 and 1440 in both themes show the proposals group, the badges, the verbs and the switch, the design-system law spec stays green with empty ratchet lists, and the opus UI review's record exists

### Requirement: The customs section's editors keep keyboard focus

The custom-patterns section's create editor SHALL open with focus on
its message field; its Cancel SHALL return focus to the New verb that
opened it; a landed create SHALL land focus on the created rule's Edit
in the main list, else on the New verb. The editor's delete confirm
SHALL return focus to the Delete verb that armed it on Cancel and on
Escape, and a confirmed delete SHALL land focus on the section's
toggle. When the verb a cancelled confirm strip would return to is
disabled or absent (the draft turned unsavable while the strip was
armed), the editor's message field SHALL take focus.

When a proposal leaves the proposals group by a landed accept, focus
SHALL land on the Accept verb of the proposal that followed it in the
group's order, else on the accepted rule's Edit in the main list, else
on the section's toggle. A confirmed revoke SHALL land focus by the
same law (the revoked row is a tombstone with no verb of its own). The
revoke strip's Cancel, and Escape inside that strip, SHALL return
focus to the row's Revoke verb. Each of these returns, and the landed
create's fallback to the New verb, is a focus return named here.

A save confirmed under an armed strip and refused by the pair-dedup
409 SHALL land focus, once the strip has left the DOM, on the error's
own verb ("Show the existing pattern") when the refusal named the
existing row, else on the editor's message field.

Every focus return named here SHALL leave the focused element inside
its scroller's visible box (scrolled to the nearest edge, instantly),
so the keyboard's ring is on screen. No path of the create editor, the
edit editor, the accept editor, their confirm strips or the revoke
strip SHALL leave focus on the body.

#### Scenario: The create editor opens

- **WHEN** the New standalone pattern verb is activated by the
  keyboard
- **THEN** the editor is open and focus stands on its message regex
  field

#### Scenario: Cancel in the create editor

- **WHEN** the create editor's Cancel is activated
- **THEN** the editor is closed and focus stands on the New standalone
  pattern verb

#### Scenario: A landed create

- **WHEN** a create is confirmed and the list has re-read
- **THEN** focus stands on the created rule's Edit verb in the main
  list, or on the New verb when the list renders no Edit for it

#### Scenario: The else-New fallback is revealed

- **WHEN** a create lands and the re-read list renders no Edit verb
  for the created rule
- **THEN** the New verb holds focus and is scrolled into view to its
  nearest edge

#### Scenario: The return is in view

- **WHEN** the create editor's Cancel, or a landed create, returns focus after the editor's own height scrolled the section's head out of view (390 and 1440)
- **THEN** the focused verb is inside its scroller's visible box with its ring showing

#### Scenario: The delete confirm returns

- **WHEN** Delete arms the confirm strip and the strip's Cancel, or
  Escape inside it, is activated
- **THEN** the strip is closed and focus stands on the row editor's
  Delete verb

#### Scenario: A confirmed delete

- **WHEN** the delete confirm's verb is activated and the list has
  re-read without the row
- **THEN** focus stands on the section's toggle

#### Scenario: The verb went disabled under the strip

- **WHEN** the save confirm is armed and the draft returns to the
  row's own shape (not dirty; the checked answer not stale, so the
  strip stays armed and its verb is disabled), and the strip's Cancel
  is activated
- **THEN** focus stands on the editor's message regex field, not on
  the body

#### Scenario: The verbs stay enabled

- **WHEN** a strip's Cancel or Escape finds its verb enabled
- **THEN** that verb takes focus, as before this change

#### Scenario: The last proposal's accept lands on the accepted rule's Edit

- **WHEN** the group's only proposal is accepted and the list has
  re-read
- **THEN** the accepted rule's Edit verb in the main list holds focus
  and is scrolled into view to its nearest edge

#### Scenario: A lone proposal's confirmed revoke lands on the section's toggle

- **WHEN** the group's only proposal is revoked and confirmed, and the
  list has re-read with the row as a tombstone
- **THEN** the section's toggle holds focus and is scrolled into view
  to its nearest edge

#### Scenario: Cancel on the revoke strip reveals the Revoke verb

- **WHEN** the revoke strip's Cancel, or Escape inside it, is
  activated
- **THEN** the row's Revoke verb holds focus and is scrolled into
  view to its nearest edge

#### Scenario: A save refused by the dedup 409 lands on the error's verb

- **WHEN** the save confirm strip is armed, its verb is activated and
  the server answers the pair-dedup 409 naming the existing pattern
- **THEN** the strip is gone, the error reads the product copy with
  its verb, and "Show the existing pattern" holds focus, never the
  body

#### Scenario: A dedup 409 without a row id lands on the message field

- **WHEN** the same refusal answers without naming the existing row
- **THEN** the editor's message regex field holds focus, never the
  body

### Requirement: A narrowing save audits its released claims after the commit

Every pattern save that narrows SHALL write one
`defect.fingerprint_claim.release` audit row for each registry claim
the narrowing deleted — the deprecated per-defect verb, a custom
pattern's create or edit, a plugin rule's accept and a merge's broaden
alike — with the row's shape unchanged: the acting actor, the target
`defect:<id>`, the released claim's fingerprint and `fpType` as the
before state and the reason as the after state. The rows SHALL be
collected inside the save's transaction and written after its commit,
before the save's own summary row; the summary's released count SHALL
be unchanged. An audit row that fails to write after the commit SHALL
NOT fail or undo the save: the failure SHALL be logged with the action
named and counted as every audit action is, and the rows that failed
are the ones lost.

#### Scenario: One row per released claim, after the commit

- **WHEN** a replace custom's edit splits off an occurrence whose shape carries a claim on the target, and the save's transaction commits
- **THEN** exactly one `defect.fingerprint_claim.release` row exists for that claim, carrying its fingerprint and `fpType`, written when a reader on another connection already sees the committed edit, before the save's summary row

#### Scenario: A failed audit row does not fail the save

- **WHEN** the audit write fails after the save's commit
- **THEN** the save answers success with its rows committed, the failure is logged with the action named, and nothing is rolled back

### Requirement: A pattern edit's re-match reads the edited pattern

A custom pattern's edit SHALL write the edited pattern before its
synchronous narrowing re-matches any occurrence. Every occurrence the
narrowing splits off SHALL re-resolve against the pattern as edited:
its pair, target, mode, auto_merge and active state. That re-resolution SHALL NOT consult the pattern
as it stood before the save. The save's reported
`detached` and `released` counts, and its
`defect.fingerprint_claim.release` audit rows, SHALL describe only
occurrences and claims that stay detached and released once the save
commits. The one exception is a claim another active custom pattern
lawfully reclaims in the same pass. The edited pattern's `match_count`
SHALL NOT be bumped for an occurrence the save split off.

#### Scenario: An edit that splits an occurrence off keeps it split

- **WHEN** a defect's only active replace custom pattern matches two of its occurrences of different shapes, and the editor saves a narrower pair that matches only one of them
- **THEN** the defect counts one occurrence, the split-off shape's claims on the defect are gone from the registry, and the pattern's match count is unchanged

#### Scenario: The save audits only what stays released

- **WHEN** that save commits
- **THEN** every `defect.fingerprint_claim.release` row it wrote names a claim the registry no longer holds for the defect, and their number equals the `released` count in the save's `pattern.update` row

### Requirement: A pattern row's unique violation answers the dedup 409 on every engine

A pattern-row write's unique violation of the active-pair index SHALL
be recognised on every supported engine and SHALL answer the dedup
409 naming the holder when the re-probe finds one (a custom pattern's
create or edit, the deprecated per-defect verb's save, a plugin rule's
accept). The violation SHALL undo only its own statement: the save's
transaction stays usable, and the re-probe that names the holder never
runs inside an aborted transaction. A merge whose broaden loses the
pair SHALL skip the broaden with reason `pattern-conflict` on every
engine and SHALL hold the merge.

#### Scenario: A racing create on Postgres

- **WHEN** two transactions create the same active pair and the
  loser's insert meets the winner's committed row
- **THEN** the loser answers 409 naming the winner, never a 500

#### Scenario: The merge's broaden loses the pair

- **WHEN** the merged pair collides with an active pattern committed
  while the merge runs
- **THEN** the merge succeeds with reason `pattern-conflict` and its
  source is voided, on every engine

### Requirement: A pattern verb's write transaction is bounded

Every pattern verb's write transaction SHALL run under one budget from
its begin to its commit (the deprecated per-defect save and clear, a
custom pattern's create, edit and delete, a plugin rule's accept and
revoke, a merge). Past the budget the transaction SHALL roll back,
nothing SHALL change, and the verb SHALL answer 503
`pattern-save-timeout` with a retry guidance. The audit rows written
after the commit SHALL ride the caller's context. A cancel of the
caller's own context SHALL keep the answer it has today.

#### Scenario: The save waits past the budget

- **WHEN** a pattern save waits for the database longer than the
  budget and the caller's context is live
- **THEN** the transaction is rolled back, the pattern and the defect
  are unchanged, and the answer is 503 `pattern-save-timeout`

### Requirement: The registry's empty copy is the host's on an unfiltered pane

The registry lane (`RegistryLane`) SHALL keep its own copy for its
unfiltered empty state ("No defects yet" and its hint) and SHALL
accept from its host an optional replacement pair (a title and a
hint) that applies to that unfiltered state ALONE. Under any chip,
search, structured filter, category or override toggle the lane's
filtered-miss copy SHALL be its own, whatever the host passed, and
SHALL read "No defects match this filter" with one verb, "Clear the
filters", which clears the chips, the search, the structured filter,
the category and the override. While the server refuses the filter
the lane SHALL read neither its filtered-miss copy nor the host's pair:
the requirement "A refused filter shows no list and no false number"
states its words (openspec simplify-defects-list). One hint survives under that generic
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
Group by triggers, Category, Override, zen, help (from 1024 up not drawn
under a coarse pointer, where `?` still opens it), the refresh, the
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
suggestion's kind chip, where one renders, SHALL keep its word. At the compact tier Custom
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

- **AND** no closing popover lies over a control when its box is measured:
  a popover that closed over the controls is gone from the page (`.tor-pop`
  has a count of zero) before they are read

### Requirement: The suggestion lifecycle holds

Suggestions SHALL stay one live row per fingerprint (dismissed rows
bump silently instead of re-minting), carry editable state (title,
draft pattern, note, pin), ask on dismiss (this-run vs future-ignore),
and merges SHALL claim the merged shapes for the future through the
fingerprint registry so no stray suggestion can re-mint.

#### Scenario: Merge then rerun

- **WHEN** two defects merge and a later run fails with the source's
  shape
- **THEN** the failure attaches to the merged defect through the
  registry claim and no new suggestion appears

#### Scenario: The dismiss ask

- **WHEN** the reader dismisses a suggestion
- **THEN** the dialog offers this-run hide versus future-ignore (with
  an optional until-date), and the chosen row keeps its identity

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
Override, with no spacer. While the server refuses the filter, the bar's
refusal line stands in the search row under the field, and that row alone is
taller, by the line and by the edited field's second line (openspec
simplify-filter-field, "The inline refusal line carries its verbs and covers
nothing"). Below 1024 and on a coarse pointer the
select-all SHALL leave the quick row for the Select mode's bar, which
SHALL carry "All shown" at its start from zero selected, on EVERY host
that mounts the lane: the report's Defects tab SHALL pass the Select
mode, the same verb and bar as the Defects page's (openspec
unify-defects-runs-look, Q8 and its fix round's F1, RULED by the owner's word of 2026-12-07); from 1024 on a fine pointer the quick row SHALL keep
its select-all box at its start. On a fine pointer an overflowing
strip SHALL take a vertical wheel as its sideways scroll while it can
still scroll that way, and at its end SHALL pass the wheel to the
scroll container under the pointer (the lane's scroller at the wide
tiers, the page on a phone); a write that does not move the strip (at
the touch tier a snap container rounds the step back) IS that end, and
the wheel SHALL be passed on or forwarded, never swallowed, and a
forwarded wheel SHALL move its target in the wheel's own direction (a
wheel up moves it up); on a fine
pointer the strip SHALL scroll free at every width (no snap: a wheel
step moves it by its own pixels); it SHALL NOT
act where the strip cannot
scroll that way, touch a horizontal wheel, or add smooth scrolling,
and a focused control's scroll into view SHALL stay the browser's.

#### Scenario: a fine pointer at 640px or less

- **WHEN** the registry renders at 640 or 390 on a fine pointer and the
  viewer wheels down over an overflowing strip in 100px notches and in
  4px trackpad steps, then on past the strip's end

- **THEN** the strip scrolls free (no snap at a fine pointer): each
  step moves it by its own pixels, a 4px step 4px, until its end, where
  every later wheel moves the lane's scroller or the container under
  the pointer: no wheel leaves everything still while anything under
  the pointer can scroll

#### Scenario: a touch tier with a wheel

- **WHEN** the registry renders at 390 on a coarse pointer and a mouse
  wheels over an overflowing strip in a step its snap rounds back (4px
  at the strip's start, a notch from the last item's start)

- **THEN** that wheel moves the container under the pointer and none is
  swallowed: the strip never traps a wheel at any tier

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

The Custom patterns section SHALL render while it has something to show:
a pattern, a plugin proposal, a plugin switch, a failed read of the patterns,
or its own opened body. A project with none of these SHALL show no section, and the
lane's one menu SHALL then offer "Custom patterns", which renders the
section opened and moves focus to its toggle; the item SHALL NOT render
while the section does. While the section's first read has not answered
it SHALL render nothing and claim no count, and on the Defects page that read
SHALL start with the page's own first reads, never after its rows have
answered. A failed read of the patterns SHALL render
the section with "could not be loaded" in the place of its count, never
"0 patterns". Closing the opened section of a project with none SHALL
remove it and move focus to the menu's trigger (openspec simplify-defects-list).

The Custom patterns disclosure SHALL close with the section rule (a
1px `--color-border-subtle` bottom border and a margin below), and the
registry's first row under it SHALL wear no top hairline, so exactly one
line stands between the section and the suggestion rows. When a project
has no custom patterns the opened section SHALL render its create verb
("New standalone pattern") under the empty note, and the verb SHALL
open the create editor as the populated section's does.

#### Scenario: the suggestions are not the section's children

- **WHEN** suggestions render under a closed Custom patterns disclosure
  of a project with one pattern

- **THEN** the section's rule stands between the disclosure and the
  first row, the first row carries no top border, and at least 8px
  separates the toggle from that row

#### Scenario: a project with no custom patterns

- **WHEN** "Custom patterns" is chosen in the menu of a project with zero
  patterns, proposals and switches

- **THEN** the empty note renders with "New standalone pattern" under
  it, and activating the verb opens the create editor

#### Scenario: nothing stands above the rows at zero

- **WHEN** the registry renders for a project with zero patterns,
  proposals and switches, at 1440 and at 390

- **THEN** no Custom patterns section renders, the first row is the
  list's first block, and the menu holds "Custom patterns"; rendering
  the section at zero reds the cell

#### Scenario: a failed read is not a zero

- **WHEN** the patterns read answers 500

- **THEN** the section renders, names the failure and shows no count of
  patterns; its opened body is the error state with Retry

### Requirement: The defect header's history strip is labelled

The defect header's hit/miss dots SHALL follow a visible lead-in fact
equal to the Overview timeline's own head, stated off the same timeline
feed in the house's grammar: "Last N runs, H with this defect" (N the
feed's runs, H the runs that carry this defect: the two numbers the
Overview head and the Test runs badge read). The lead-in and the
Overview head SHALL read the same words: at H of zero, "Last N runs, 0
with this defect"; past ten runs, the feed's count ("Last 30 runs, H
with this defect"), never the ten dots. A dot is one run that exercised
the defect's cases (the last ten), so the lead-in SHALL NOT call N the
project's last test runs, and a run whose linked case failed without
matching the defect (a nopass dot) SHALL count in N and never in H. The
dots' grammar SHALL
stay FX-2's (filled, filled, hollow; no connecting line; each link
named after its run and outcome), so the strip's tally is in words and
no reader needs a dot's hue for it.

#### Scenario: ten failures

- **WHEN** a defect's timeline renders ten hit dots

- **THEN** the lead-in reads "Last 10 runs, 10 with this defect", ten
  dots follow, and each dot's accessible name names its run

#### Scenario: a clean stretch

- **WHEN** a defect's timeline renders three dots and none is a hit

- **THEN** the lead-in reads "Last 3 runs, 0 with this defect", the
  same words as the Overview head, and three dots follow

#### Scenario: thirty runs

- **WHEN** a defect's timeline feed holds thirty runs, every one
  carrying the defect

- **THEN** the lead-in reads "Last 30 runs, 30 with this defect", the
  same words as the Overview head, and ten dots follow (the last ten;
  the dot law unchanged), where the old lead-in (its ten-dot window,
  its "none" branch) reds this and the clean stretch above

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

### Requirement: The defect picker's linked mark names its disabled row

The defect picker's linked mark SHALL render exactly on the options
that are `aria-disabled="true"` (in the defect picker of the result's
defect links, `ResultDefectLinks.vue`: the defects already linked; the
mark's condition `.rdl-linked` and the row's attribute name the one
expression), and the mark's rule SHALL spell that
disabled row in its selector (`.rdl-cand[aria-disabled='true']
.rdl-linked`) and keep `--color-text-muted`: an inactive component's
text, outside the contrast requirement (WCAG 1.4.3's exception), the
muted-on-fill law's own disabled grammar (design-system's L21, as
`CustomRuleControls.vue` spells `.na:disabled`). No step-up SHALL be
added for the mark: the row fades to 0.7 opacity by its disabled rule
(the text-opacity law's own exemption), under which no tier reaches
4.5:1 (measured on the cursor's fill over the panel's overlay: 2.61:1
muted and 3.09:1 secondary in the dark theme, 2.73:1 and 3.28:1 in the
light one), and the disabled grammar is the zone's own. No rule of the
selector `.rdl-linked` alone SHALL remain (a plain muted rule would
read as a word on an enabled row).

#### Scenario: The mark and the disabled row are one state

- **WHEN** the picker lists candidates of which some are already linked
- **THEN** every option carrying the "linked" mark carries
  `aria-disabled="true"`, every option carrying the attribute shows the
  mark, and no other does; the mark's computed colour is the muted
  token in both themes, on a plain row and on the keyboard cursor's row
  alike, as before this change

#### Scenario: The mark's rule spells the disabled row

- **WHEN** the component's style is read
- **THEN** a rule of the selector `.rdl-cand[aria-disabled='true']
  .rdl-linked` declares the muted token, and no rule of the selector
  `.rdl-linked` alone remains; with the selector respelled back to
  `.rdl-linked` the pin fails and the muted-on-fill scan reads the
  mark as a word on an enabled row

### Requirement: The registry row's name is its visible text

A registry row's treeitem SHALL be named by the row's own visible
text, in DOM order, through `aria-labelledby` over the row's text
parts (the list anatomy, `RegistryRow.vue` on `TorListRow`): the id
chip, the kind chip (where one renders), the facts, the title and the
override or fallback chip, each part that renders. The counts part
(the sparkline) stays out of the name: it contributes no visible text,
and the spark's own image name (`sparkAria`) stands for the spark alone,
as the open verb's name stands for the verb. The treeitem SHALL carry no `aria-label` (under a labelledby it is dead). The status part
SHALL stay out of the name: the bulk checkbox's name and the state
glyph's word are not the row's name (a control's name is not a fact;
the state word is the facts' first word). The row's visible text SHALL
tokenize as the name reads: a whitespace text node SHALL separate each
name part from the next (the rule's reader concatenates text nodes:
without it "merge candidate" and "Suggested" glue into one
word). A fact the one-line facts box clips SHALL be `aria-hidden` (out
of the name) and a fact back inside the box SHALL lose the mark,
measured on the box's resize and on a facts change (never by the
viewport alone: which facts fit depends on the content and the lane's
width). The open verb (the stretched button over the row) SHALL keep
its compact comma form (the id chip, the state word, the count where
the kind has one, the title): it has no visible text. A group row's
head (the toggle's label and the count) SHALL tokenize apart likewise.
Axe's `label-content-name-mismatch` SHALL read zero over the registry's
tree with every row inside the lane's box (the rule reads no row
scrolled out of it and reads a clipped row partly), flat and grouped,
in both themes at 1440 and at 390, and the known-finding ratchet
(`a11y-known.json`) SHALL carry no entry for the registry.

#### Scenario: The treeitem's name is the visible parts in order

- **WHEN** the registry renders a suggestion row at 1440 (the default
  lane)
- **THEN** the treeitem's name, as the accessibility tree computes it,
  reads "SUG-… Suggested · 1× · seen … <title>", and a merge
  candidate's "SUG-… merge candidate Suggested · 31× <title>": the
  visible parts in DOM order, token for token; it never starts
  with the bulk checkbox's "Select" and never carries the open verb's
  compact name inside it

#### Scenario: A clipped fact leaves the name

- **WHEN** a merge candidate's row renders at 390, where the facts box
  clips the seen lead
- **THEN** that fact is `aria-hidden`, the name reads "SUG-…
  merge candidate Suggested · 31× <title>" and the rule reads
  zero; a lane widened until the fact fits returns it to the name, and
  a fact that was never in the box is never marked

#### Scenario: The open verb keeps its compact name

- **WHEN** j or k lands the focus on a row
- **THEN** the focused button's name reads "SUG-…, Suggested, 1×,
  <title>" (a mute's without a count) and its tooltip carries the
  summary

#### Scenario: A group head reads apart

- **WHEN** the registry groups by status
- **THEN** each head's name reads "<Label> <N> defects" with the label
  and the count two words, and the rule reads zero on every head

#### Scenario: The rule reads every row, and the name pin sees what it cannot

- **WHEN** the cell brings every row inside the lane's box and scans,
  in both themes at 1440 and 390, flat and grouped by status
- **THEN** `label-content-name-mismatch` reports zero violations and a
  pass for every treeitem; dropping the row's labelledby (the
  primitive's parts list returns, the checkbox's label leading the
  name) reds the name pin while the rule stays green (the rule reads
  containment, never pollution), and removing a separator, the clipped
  measure or the group head's whitespace reds the rule

#### Scenario: The ratchet entry retires

- **WHEN** the visual a11y gate runs after this change
- **THEN** `a11y-known.json` carries no registry entry and its
  shrink-only cell is green (the entry that waived this finding is
  deleted by the change that fixed it)

### Requirement: The defect picker's id prefix steps on the cursor's row, and the match row's on its fill

The defect picker's id prefix SHALL step to `--color-text-secondary`
on the cursor's row, and the match row's on its fill: in
`ResultDefectLinks.vue` the id mounted on an option row
(`.rdl-cand-id`) and on the match row (`.rdl-id`) has its prefix
stepped on every fill that reaches it, through the step-ups
`.rdl-cand.active .tor-eid` and `.rdl-primary .tor-eid` (design-system:
"An entity id's prefix steps on every fill that reaches it"): the
cursor's row (`.rdl-cand.active`: the keyboard's
cursor and the pointer's are one state, and `aria-selected` names that
same row) and the match row (`.rdl-primary`, a fill at rest, whose
`:hover` the same step-up covers), at least 4.5:1 in each theme. The
cursor row reads 6.37:1 light and 4.56:1 dark on the hover fill over the
panel's overlay (the muted tier read 4.74 and 3.67); the match row reads
5.94 and 7.11 at rest and 5.50 and 6.12 under the pointer, on `.rdl`'s
canvas (the muted tier read 4.42 and 4.09 in the light theme: text
living on a fill). `.rdl-cand-id` SHALL declare no `color` (the root's
tier is the primitive's). The `aria-disabled` option SHALL keep the
exemption of "The defect picker's linked mark names its disabled row".

#### Scenario: The cursor row, the hover row and the selected row are one

- **WHEN** the picker lists an enabled candidate and the keyboard's
  cursor, or the pointer, reaches it, at 1440 or at 390, in either theme
- **THEN** that row alone carries `.active` and `aria-selected="true"`,
  its id's prefix reads `--color-text-secondary` on the cursor's fill
  (about 4.56:1 in the dark theme), and the other rows' prefixes stay
  muted on the overlay (6.04:1 light, 6.35:1 dark)

#### Scenario: The match row at rest and under the pointer

- **WHEN** a failure's match row renders, in the light theme
- **THEN** the prefix reads `--color-text-secondary` at rest (about
  5.94:1) and under the pointer (about 5.50:1), where the muted tier
  read 4.42:1 and 4.09:1

#### Scenario: The gate measures both sites

- **WHEN** `statusContrast.spec.ts` runs its sites list for the id's
  prefix
- **THEN** the cursor row is measured on the control hover fill over
  `.tor-pop`'s overlay, the match row on the control fill (a fill at
  rest) and on its hover over `.rdl`'s canvas, each at least 4.5:1 in
  both themes; with either step-up dropped its cells fail and the walk
  counts the pair as skipped (counted, never the muted ink measured as
  a pass)

### Requirement: The defect picker's Attach verb reads the hover tier on the cursor's row

The defect picker's Attach verb SHALL read `--color-text-primary` on
the cursor's row (the option row's `.rdl-cand-btn`, a
`.tor-btn.ghost.small`, in `ResultDefectLinks.vue`), through the step-up
`.rdl-cand.active .rdl-cand-btn` declared after the verb's rule
(fix-contrast-sites-3: the cursor's row is the row's hover state, and the
ghost family's own pairing for a label on a hover wash is the primary
tier). The verb rests on its own opaque ground, the raised surface
(design-system, "A live neutral control is raised and bordered"), so the
row's hover wash does not reach its label: the primary tier reads about
13.50:1 in the dark theme and 16.38:1 in the light theme. Off
the cursor the verb keeps the family's rest pairing, and the verb's own
hover rule (the family's, in `base.css`) is untouched.
THE FAMILY's OWN HOVER RULE IS SINCE RE-TAKEN (openspec
fix-narrow-tier-overflow, item 7; the sentence above states
fix-contrast-sites-3's scope): under the pointer the verb's own box
reads at least 7:1 on the cursor row in the dark theme (it read 4.50 by
compositing, 4.53 by the gate: over AA by three hundredths) and keeps
its 10.23 in the light theme, by the rule design-system carries ("A
ghost verb's hover keeps the family's margin on any ground").

#### Scenario: The cursor row's Attach verb

- **WHEN** the picker lists an enabled candidate and the keyboard's cursor,
  or the pointer, rests on that row, at 1440 or at 390, in either theme
- **THEN** the verb's label reads `--color-text-primary` (`rgb(232, 238,
  237)` dark, `rgb(21, 32, 31)` light) and measures at least 7:1 on the
  verb's raised ground (about 13.50:1 dark and 16.38:1 light), and axe
  over `.tor-pop` reports no colour-contrast failure on the panel; with
  the step-up dropped the label reads the secondary tier again, and the
  contrast gate's site and the journey's cell red on the label's colour

#### Scenario: The gate measures the verb's own ground

- **WHEN** `statusContrast.spec.ts` runs its sites list for this change
- **THEN** the verb's site is measured on the ground the live-control rule
  gives it, `--color-bg-raised`, fail-closed: with that binding dropped or
  its value unreadable the pair skips, is counted, and the walk reds

#### Scenario: The verb's own hover on the cursor row keeps the family's margin

- **WHEN** the pointer rests on the Attach verb's own box on the cursor row at 1440, in either theme
- **THEN** the label measures at least 7:1 over its painted ground in the dark theme (about 7.08: the family's own hovered pair on the overlay) and at least 7:1 in the light theme (about 10.23), read by the journey's own compositing; with the family's dark rule dropped the dark pair reads about 4.50 again

### Requirement: The match row's kind badge reads the nav active ink under the pointer

The match row's kind badge SHALL read `--color-nav-item-text-active`
under the pointer (`.rdl-kind` on `.rdl-primary`, in
`ResultDefectLinks.vue`: the accent ink `--color-intent-primary-text` on
the accent wash at rest), through the step-up `.rdl-primary:hover
.rdl-kind` declared after the badge's rule
(fix-contrast-sites-3, the R0-d step: the same ink in the light theme, one
step lighter in the dark). The badge's accent wash stacks on the row's
hover wash, and the accent ink read 4.27:1 in the dark theme there (4.97:1
in the light theme, unchanged by the step); the nav active ink reads 5.04:1
dark. At rest the badge keeps `--color-intent-primary-text` (5.35:1 light
and 4.90:1 dark on the row's rest wash).

#### Scenario: The match row's kind badge under the pointer

- **WHEN** a failure's match row renders and (a fine pointer) the pointer
  rests on it, in either theme
- **THEN** the badge reads `--color-nav-item-text-active` (`rgb(67, 217,
  157)` dark; the light theme's value the same teal-700 as before) and
  measures at least 4.5:1 (about 5.04:1 dark and 4.97:1 light), and axe
  over the section reports no colour-contrast failure; at rest it reads
  `--color-intent-primary-text` (about 4.90:1 dark); with the step-up
  dropped axe fires on `.rdl-kind` in the dark theme (about 4.24:1) and
  the contrast gate's hover site fails

### Requirement: The defects surfaces' failed loads read their failure by kind
The defects surfaces' failed loads SHALL read their failure by kind: the
registry (`DefectsView`), the custom-patterns section's two states
(`CustomPatternsSection`: the list and the plugin switches) and the
result's defect-links list (`ResultDefectLinks`) SHALL derive their
error state's copy from the failure kind through the one shape the
design-system spec states, under the operations "Defects unavailable",
"Custom patterns unavailable", "Plugin switches unavailable" and
"Defect links unavailable". The registry's filter-parse 400 SHALL stay
inline in the filter bar as today (the filter's own verdict, never this
rung). The opt-in read's failure SHALL keep the thrown value through the
read's own catch (never its `.message`), so the switches' state shows
the id line under a 5xx too.

#### Scenario: A 500 on the registry
- **WHEN** a registry feed answers 500 with the correlation sentence
- **THEN** the page's error state reads "Defects unavailable: server
  error (500)" with the id line and the quote hint, no API key hint and
  no opaque sentence; under a network failure the reachability hint
  renders

#### Scenario: A 500 on the plugin switches
- **WHEN** the rules list answers rows and the opt-in read answers 500
  with the correlation sentence
- **THEN** the switches' state reads "Plugin switches unavailable:
  server error (500)" with the id line; with the read still flattening
  its error to a message the id line is missing and the pin fails

#### Scenario: A 404 on the defect links
- **WHEN** a result's defect-links read answers 404 with the server's
  message
- **THEN** the section reads "Defect links unavailable: <the server's
  message>" with the server's guidance and no reachability hint

### Requirement: The defect Overview says none only after the answer
The defect's Overview tab SHALL say that a defect has no retained failure or no
retained occurrence only after the reads of the defect's first and last
occurrence have answered with none. Until they have answered once for the open defect, Latest failure and
Provenance SHALL each show a loading line; a later read of the same defect (a
saved rule, a changed state) SHALL leave what stands until it answers. The state of the run timeline SHALL
decide neither: it is another read. When a read fails and the defect's detail
holds no occurrence to fall back on, the section SHALL say that the occurrences
could not be loaded. On a change of defect the previous defect's occurrences
SHALL leave at once. When every one of these reads has answered with none and
the defect's run timeline has answered with no run, Latest failure, Occurrences
by run and Provenance SHALL give way to one section, "Failures", with one line:
"No failures kept for this defect yet." While any of them has not yet
answered once for the open defect, holds something or could not be loaded, the three sections SHALL stand as they do
(openspec simplify-defects-list).

#### Scenario: The occurrences are slow
- **WHEN** a defect with occurrences is opened, its timeline has answered and
  its first and last occurrence are held back
- **THEN** Latest failure and Provenance show loading lines and no text in the
  Overview says "No retained"; when the reads answer, both ends are named; testing the
  timeline's loading state instead reds the cell

#### Scenario: A defect without any failure
- **WHEN** a defect whose first and last occurrence and run timeline have all
  answered with none is opened
- **THEN** one line reads "No failures kept for this defect yet." and no text
  in the Overview says "No retained" or "No recent runs" (the disabled Test runs
  tab keeps its own reason); with one run in the timeline, or with
  the occurrence read failed, the three sections stand; a later timeline read
  of the same defect, held back, leaves the one line

#### Scenario: Provenance answers before the timeline
- **WHEN** the two occurrences have answered and the timeline has not
- **THEN** Provenance names both ends while Occurrences by run still loads

#### Scenario: Another defect
- **WHEN** the reader steps to the next defect while its occurrences are held
  back
- **THEN** no link of the previous defect stands under the new title (a guard:
  the tab is mounted anew for each defect today, so the cell is green on the
  base)

#### Scenario: The same defect is read again
- **WHEN** the close rule of the open defect is saved and the second read of its
  occurrences is held back
- **THEN** Latest failure and Provenance keep both ends and show no loading
  line; raising the loading state on every read reds the cell

### Requirement: The defect pager counts the whole list
The Defects page's pager SHALL read the open row's position and the number of
rows the active search, filter and chips select. While the registry still walks
its pages and nothing narrows the list in the browser, the total SHALL be the
walk's own total, the number the count line reads after "of". Where the page
cannot know the number yet (a chip or a quick filter narrows rows that are
still loading, the search's words narrow the suggestions and mutes, which the
server does not search, or the walk ended short), the total SHALL be the number loaded
followed by "+". The pager and the count line SHALL never name two different
totals for one unfiltered list.

#### Scenario: The registry is still loading
- **WHEN** 896 rows are being walked, 41 are on screen, nothing is filtered and
  the first is open
- **THEN** the pager reads "1 / 896" beside "896 defects"; counting the rows on
  screen reds the cell ("1 / 41")

#### Scenario: A chip during the walk
- **WHEN** the Open chip is pressed while the walk runs
- **THEN** the total ends in "+" until the walk settles, and is the number of
  open defects after it

### Requirement: A mixed selection offers both ways out

A selection SHALL hold only rows a bulk verb can act on: defects and open
suggestions, by whatever way a row is selected: its checkbox, "All shown", `x`
or Shift+`x`; a suggestion that is dismissed while selected SHALL leave the
selection. A mute's row and a dismissed suggestion's row SHALL offer no
checkbox, and "All shown" SHALL select, and read checked over, the selectable
rows alone; with none shown it SHALL be disabled. No bulk request SHALL carry
the id of another kind's row.

While a selection holds defects and suggestions, the bulk bar SHALL show the
total with Clear (and Done in Select mode) on its first line, then one labelled
group per kind: the suggestions' count with Confirm and Dismiss, and the
defects' count with "Keep only defects". Confirm and Dismiss SHALL act on the
suggestions alone, by the same tiers, strips and Undo as a selection of
suggestions, and their accessible names SHALL carry the number ("Confirm 11
suggestions"). "Keep only defects" SHALL drop the suggestions from the
selection and send nothing. Once the suggestions have left the selection, by any
of the three verbs, the bar SHALL show the defects' verbs and focus SHALL land
on the first of them. No defect verb SHALL show while the selection
is mixed. The same bar SHALL stand wherever the lane mounts.

#### Scenario: select all, then dismiss the suggestions

- **WHEN** 11 suggestions and 1 defect are selected through select all and
  Dismiss is pressed and its strip confirmed
- **THEN** the strip names 11 suggestions, one request carries those 11 ids and
  no defect's, and the bar then reads "1 selected" with the defect verbs

#### Scenario: keep only the defects

- **WHEN** "Keep only defects" is pressed on that selection
- **THEN** no request is sent, the bar reads "1 selected" with Acknowledge
  focused, and the suggestions' boxes are clear

#### Scenario: select all over mutes and dismissed suggestions

- **WHEN** the list shows 1 defect, 11 open suggestions, 1 dismissed one and 2
  mutes and select all is pressed
- **THEN** the bar reads "12 selected", 11 and 1; selecting every row again
  reads 15 and reds the cell

#### Scenario: a dismissed suggestion by keyboard

- **WHEN** the cursor stands on a dismissed suggestion and `x` is pressed
- **THEN** nothing is selected and no bulk bar shows; testing the row for a
  mute alone reds the cell

#### Scenario: a category for open defects beside mutes

- **WHEN** the list shows open defects and mutes, all are selected and a
  category is set
- **THEN** the request carries the defects' ids alone

#### Scenario: the bar at 1440 and on a phone

- **WHEN** the mixed bar renders at 1440 in the default pane, at 390 and at 360
- **THEN** it is three lines, nothing passes its edge, and by touch every
  button hits at least 44px both ways

### Requirement: A refused filter shows no list and no false number

The lane SHALL show no list while the server refuses the registry's filter: the
inline refusal line with its Edit filter and Clear filter (openspec
simplify-filter-field, "The inline refusal line carries its verbs and covers
nothing") SHALL be the page's one account of it. The lane SHALL show no row, no bulk bar and no "No defects match
this filter"; in the rows' place it SHALL read "No list for this filter" with
the hint "It returns when the filter can be read." and no verb of its own. This
SHALL hold whether the filter was typed over a loaded list or stood in the
address, and wherever the lane mounts. Whatever else reads the rows SHALL leave
with them: select all, the head's group scope and the page note. Where the
Select verb shows (below 1024 and on a coarse pointer) it SHALL be disabled
while the filter is refused; a Select mode entered before the refusal SHALL
stand, with no bar, until the filter can be read. On the Defects
page the refusal SHALL stand until the next read has answered, so no claim about
the list stands in between, and no key SHALL reach a row that is not shown.

On the Defects page the numbers that do not depend on the filter SHALL read as
the last load read them: the count line, the status chips' badges and the
Overview's open, closed, suggested and mutes counts SHALL read the project's
whole set, never 0 for a number that was not read. What does depend on the
filter SHALL leave: the Overview's oldest open fact, its plot and its latest
list, and the pager's number (an open detail's pager then shows none). A detail that is open SHALL stay open. When the
filter can be read again the list SHALL return with its grouping, sorting and
chips kept.

#### Scenario: a refused filter in the address

- **WHEN** Defects opens with `?filter=status==nope` on a project with 1 open
  defect and 11 suggestions, at 1440 and at 390
- **THEN** the refusal line stands with its two verbs, the lane reads "No list
  for this filter", the head reads "12 defects", the chips read 12, 1 and 11,
  and neither "No defects match this filter" nor "Clear the filters" renders

#### Scenario: a refused filter typed over the list

- **WHEN** `status==nope` is typed over the loaded list with a row selected
- **THEN** no row and no bulk bar stands under the line; keeping the last rows
  reds the cell (one defect stands there as if it matched)

#### Scenario: from one refused filter to the next

- **WHEN** a second refused text is applied, or Clear filter is pressed, on the
  Defects page and the answer is held back
- **THEN** the lane reads "No list for this filter" until the answer, and never
  "No defects match this filter" or "No defects yet"; clearing the refusal
  before the read answers reds the cell

#### Scenario: the way back

- **WHEN** Clear filter is pressed in the line
- **THEN** the 12 rows return, under the grouping and sorting that stood

#### Scenario: Select under a refusal

- **WHEN** a filter is refused below 1024 or on a coarse pointer, and Select is
  pressed
- **THEN** the verb is disabled and takes no pressed state, and no bulk bar
  stands; after the filter is cleared the verb is enabled and a press shows the
  bar; leaving the verb enabled reds the cell

#### Scenario: a test run's Defects tab

- **WHEN** the same filter is typed in a test run's Defects tab
- **THEN** the lane reads "No list for this filter" there too

#### Scenario: a filter that is read and matches nothing

- **WHEN** the filter is `status==invalid` and no defect is invalid
- **THEN** the lane reads "No defects match this filter" with "Clear the
  filters", as before

### Requirement: The registry's letters are live the moment the filter bar loses the focus

The Defects keymap (`installDefectsKeys`) SHALL yield to the filter bar
only while the filter bar HAS THE KEYS: the focus sits in the bar or in one
of its panels, or one of its panels or its expand dialog is open. A panel
SHALL count as open until its close begins: from then on, through its exit
fade, it holds the keys only while the focus is still inside it. The bar's editing state
(`TorFilter` `editing`: the overlay grown, the +N hidden) SHALL linger
its 160 ms after the focus leaves it (`scheduleCollapse`: the pointer gap
of a browser that does not focus a button on click, and the +N's last
fit) and SHALL NOT hold the keys: in that grace every binding the overlay
guard (`RegistryLane` `overlayOpen`) gates is live, each under its own
other gate (`j`, `k`, `x`, `X`, `c`, `/`, `z`, `F`, Enter and, with a
subject open, the detail letters). A reader's quick j/k/x after leaving
the bar (Escape in its input, a tap elsewhere, with a panel of the bar open
or with none) must not be dropped. Test runs' live rows SHALL keep pausing on the
lingering `editing`.

#### Scenario: Escape in the filter, then j at once
- **WHEN** a reader presses Escape in the Defects filter bar's input and,
  within 160 ms, `j`
- **THEN** the walk moves to the row after the cursor's row, as if the bar
  had rested, while the bar's own editing state still runs its 160 ms

#### Scenario: a panel or the dialog of the bar keeps the keys
- **WHEN** the focus sits in one of the bar's panels (the picker, the
  condition step, the save form, the named card), whose DOM lies outside
  the bar's root, or the expand dialog is open
- **THEN** the letters yield: the panel or the dialog has the keys

#### Scenario: the grace is no overlay
- **WHEN** the focus has left the bar and no panel or dialog of its own is
  open, inside the 160 ms the bar's editing state still lingers
- **THEN** the lane's overlay guard (`RegistryLane` `overlayOpen`) reads
  false, and Test runs' live rows stay paused until the grace ends

#### Scenario: a tap outside an open panel, then j at once
- **WHEN** the picker of the Defects filter bar is open, the reader taps
  outside the bar and the panel, and presses `j` before the panel's exit
  fade has ended, at 1440 and at 390
- **THEN** the walk moves to the row after the cursor's row; the panel
  counted open to the end of its fade reds the cell

#### Scenario: Escape in a panel, then a letter at once
- **WHEN** the reader presses Escape in the picker's search field, and a
  letter while the panel fades with the focus still in it
- **THEN** no binding of the lane runs: the letter is the field's

#### Scenario: an open panel with the focus on its dead ground
- **WHEN** a panel of the bar is open and the focus sits on no field
- **THEN** the letters yield, as long as its close has not begun

### Requirement: The registry's table row keeps every cell on its line

In the registry's TABLE anatomy every cell of a row SHALL be a table cell that ends on
the row's line: no cell SHALL declare a display other than the table's own, and a cell
that needs a flex layout SHALL carry it on a wrapper inside. The Status cell's glyph
SHALL stand on the row's line with the title and the verb.

#### Scenario: The Status cell

- **WHEN** the registry's table anatomy renders at 1440
- **THEN** the Status cell computes a table-cell display, its bottom edge stands within
  half a pixel of the row's other cells', and its glyph's centre within half a pixel of
  the row's line (the title's or the verb's)

### Requirement: The Test runs tab follows its pane

`RunsSurface` SHALL be a size container, and its layout SHALL change where its pane is 767 px
or less wide, with a mouse as with a finger: the tool line wraps (the grouping switch, then
the two verbs, the summary at the right); a row puts compare, the caret and the status
first, then the test's name, whole, on as many lines as it needs, and under it, inside the
same link, the message, "changed" and the match chip, with the retry count over the duration
at the right and, under By test name, the branch and the properties on a last line; a run's
head puts the caret, the id, the title, the count and the time first, then the branch, then
the properties (under By test name the name takes the first line whole and the count stands
under it); the head SHALL NOT be sticky there. No test name and no run title in a row SHALL
be cut, and no line of the tab SHALL be wider than its pane. Above 767 px the tab SHALL keep
today's layout and its sticky head. The split strip's cross, the confidence link and the
driving defect's link SHALL meet the floor on a coarse pointer as the design-system
requirement says.

#### Scenario: The tab in a narrow pane

- **WHEN** the defect's Test runs tab renders in a pane of 326 px (390), 394 (1024), 550
  (1180) or 732 (1366, with a mouse), grouped by run and by test name, with retries and
  properties on the wire
- **THEN** no test name and no run title is cut, no line of the tab is wider than its pane,
  the head is not sticky, and with a mouse the layout is the same; on the tip the test's
  name had 0 px on two rows of three at 390 and at 1024, the tool line was 571 px wide in
  326, and the head stood 181 px tall at 320 over its own rows

#### Scenario: The tab in a wide pane

- **WHEN** the same tab renders in a pane of 784 px (1440), with touch on and with a mouse
- **THEN** each row is on one line and the head sticks, as at the tip; the layout keyed on
  the window instead of the pane reds the cell at 1024

#### Scenario: The three controls of the page under a finger

- **WHEN** the defect page renders at 390 and 820 with touch on after a real hand-off from
  the compare view, a suggestion with a confidence, and a mute driven by a defect
- **THEN** the split strip's cross answers 44 wide with 22 px between its lines, the
  confidence link 44 tall, on one line or two, and the driving defect's link 44 tall; on the
  tip they answered 16 by 16, 22 (at 820) and 20 tall

### Requirement: The wide defect pages answer a finger

From 1024 up, under `@media (pointer: coarse)`, the defect page and its list SHALL meet the
floor on every control: the head's way back, its compare caret (44 wide), Change state and
its rename pencil; the compare picker's cross and dots (44 wide, the dots wrapping with 22 px
between their lines), its three verbs and All occurrences; the right bar's icons (44 wide,
the bar 46 tall), on the report and on Test cases too; the Overview's test link and the
list's Show the table; and the list's head (its heads that sort, its select-all 44 wide) and
its rows in the table form (the checkbox 44 wide, the title banded, Confirm and Demute
banded), as the design-system requirement on the wide tables says. From 1024 up the list's keyboard help SHALL NOT be drawn in its head under a coarse pointer, while `?` SHALL still open it from a keyboard; below 1024 it rides the one menu, as today.
With a fine pointer every box and baseline SHALL stay as today.

#### Scenario: The defect page at 1024 with touch

- **WHEN** the defect page renders at 1024, 1180 and 1440 with touch on, its Overview tab,
  the compare picker open by `Shift+C`, the split view and the list in its table form, the
  rail expanded and collapsed
- **THEN** every control's hit area spans at least 44 px tall (44 wide where it is
  icon-only), no point of a control's paint answers another (the rename pencil's among
  them, with the rail collapsed), the list's head shows no keyboard help and `?` opens it,
  and at 1440 with a mouse no box differs; on the tip the picker's cross was 24 by 24, its
  dots 22, the right bar's icons 30 wide and 31 tall, and the select-all 20 by 19

### Requirement: The Overview never reads a narrowed list as the whole

While the bar of the Defects page holds a term, or the rows of the Overview were read under one, the Overview SHALL claim no
more of its list of latest defects than that they match: with none it SHALL
read "No open defect matches." ("No closed defect matches." for the closed
ones); it SHALL show no "most recent of" note, with a match or without; and
its "Oldest open" fact SHALL leave, as it does under a refused filter. The
open, closed, suggested and mutes counts SHALL keep reading the project's
whole set. With no term, and rows read without one, the Overview SHALL read as before.

#### Scenario: A filter that matches nothing

- **WHEN** Defects opens on a project with 4 open defects with a filter no
  title matches, at 1440, and at 390 in the Overview's sheet
- **THEN** the Overview reads "Open 4" and "No open defect matches.", and
  neither "No open defects", "most recent of" nor "Oldest open" renders; the
  narrowing ignored reds the cell

#### Scenario: A filter that matches one

- **WHEN** the filter matches one of the 4
- **THEN** the list shows that defect with no "most recent of" note; the note
  hidden at none alone reds the test

#### Scenario: The term just taken off

- **WHEN** the reader takes off the term of a filter that matched nothing, and the new read has not answered
- **THEN** the Overview still reads "No open defect matches.", with no "most recent of" note and no "Oldest open"; the narrowing
  read from the bar alone reds the test

