# Defect view (detail v2) — spec delta

Detailed design: DESIGN-DETAIL-V2.md (referenced; the requirements live
here). Owner rulings 2026-11-09 recorded verbatim in proposal.md.

## ADDED Requirements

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
when it overflows (horizontal scroll) with a fade-mask affordance at
the overflowing edge(s). The lifecycle track's exit label SHALL never
truncate and SHALL carry its from-any-state law in words, never as a
connector under one node; the track caps at ~560px.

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
`--tor-text-sm` 600 with no letter-spacing, and content text never
below the 12px floor (`--tor-text-min`; RECORDED USER RULING
2026-11-09: "For some text 11px might be okay, e.g. small subtitle
with id or so. All relevant text should be min 12") — inside
`.tor-type-v1`, where `--tor-text-2xs` dips to 11px, ONLY ids and
auxiliary chips (id chips, source/marks, keycaps, attribution meta,
carets, role connectors) keep 2xs; every content use (state words,
action labels, values, guidance, reading text, diff marks) reads
`--tor-text-min`. Visible copy SHALL NOT contain em-dashes (period or
colon instead). The classification is recorded per use in
`web/tests/defectsFloorsFx.spec.ts` (the exact per-file ledger, the
ux-overhaul lane E precedent).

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
- **THEN** it may keep `var(--tor-text-2xs)` — the 11px license is
  for auxiliary metadata only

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
SHALL be `role="treeitem"` carrying `aria-level="1"` and
`aria-expanded` (true or false, never absent); its inner button SHALL
be the activation target without its own expanded state. A registry
row SHALL be `role="treeitem"` with `aria-level` = depth + 1 (level 2
under a group, level 1 at the root).

#### Scenario: the group treeitem exposes its expanded state
- **WHEN** a group's toggle button is activated
- **THEN** the group's treeitem li flips aria-expanded and the row
treeitems beneath it render at level 2

### Requirement: Group expansion defaults and j/k roving focus
Grouped lists SHALL expand Suggested and Open by default, and j/k focus
The default expansion law (Suggested and Open under Group by Status;
every group under the other groupings) SHALL also apply to groups that
first appear after mount (an async feed landing or a reload), while a
group the user collapsed themselves stays collapsed through data
reloads. The j/k cursor SHALL move roving focus to the target row's
open button; when the target sits inside a collapsed group, the group
SHALL expand (never toggle) and the row SHALL take focus.

#### Scenario: the feed lands after mount
- **WHEN** the session remembers Status grouping and the rows load
  asynchronously after mount
- **THEN** the Suggested and Open groups stand expanded without any
  user interaction

#### Scenario: j crosses into a collapsed group
- **WHEN** j moves the cursor onto a row inside a collapsed group
- **THEN** the group expands, the row takes focus, and k moving back
  into an expanded group never collapses it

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

#### Scenario: the six tabs render with icons and counters, disabled tabs expose their reason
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

#### Scenario: the Activity tab is always present and opens its feed for any defect
### Requirement: Issues tab
The Issues tab SHALL list linked issues (tracker glyph, ref, title,
source, state, addedBy/when, open + remove with undo), a paste-URL add
bar, a Create issue tracker picker, and the Copy issue text composer
dialog. Suggestions disable Issues with "Issues attach to defects.
Confirm first." (Q5).

#### Scenario: the issues tab lists, links and creates tracker issues for the defect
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

- **Kind suffix chip (M10).** Every SUGGESTION row in the list
  anatomy SHALL render its kind ("fingerprint suggestion", "merge
  candidate", "scope suggestion", "verify suggestion") as an
  auxiliary suffix chip at the licensed 11px step, ALWAYS rendered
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
  chip SHALL drop its word (badge only) so the chip row never wraps
  a lone "Muted 0" onto a second line; the button's accessible name
  SHALL keep the word.
- **The Sort trigger (m6).** The sort trigger SHALL always show its
  "Sort: <key>" text (with the direction icon) at every pane width;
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
- **One-column select (m10).** In one-column mode (viewport at most
  980px) a FRESH selection from the registry SHALL scroll the detail
  pane into view, motion-safe (instant under reduced motion);
  row-to-row switches SHALL NOT re-scroll.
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

#### Scenario: selecting a row on a narrow viewport
- **WHEN** the viewport is at most 980px and a registry row is
  selected (no prior selection)
- **THEN** the detail pane scrolls into view smoothly (instantly
  under prefers-reduced-motion); a later row-to-row switch keeps the
  scroll position, and at wider viewports no scroll fires


### Requirement: Entry points consistent
Every entry SHALL open the same view at the same route (registry row,
row verb, overview stat, deep link, compare back-link, report chips);
outside entries land in the pane with full width remembered for the
session (Q2); tracker-issue links carry `?full=1`.

#### Scenario: The nav=0 embed stays bare through a deep link
- **WHEN** a defect detail opens from a report chip carrying `?nav=0`
- **THEN** the view opens at the same route with its query intact and the
  shell stays hidden

## Backend asks (separate lane, owner-accepted Q6/Q7/Q8) — DELIVERED
- stored root-cause signature + root_cause_key index — landed with the
  fingerprint round (base 1ad33f6)
- GET /defects/{id}/root-cause-siblings (+ suggestion twin) — the
  group rides the defect detail as `rootCauseGroup` (landed) plus
  open-suggestion ROWS (`suggestions[]`, Attach-here verbs) and the
  suggestion twin GET /triage/queue/{id} (`rootCauseGroup`), this lane
- confirm a suggestion into an arbitrary defect — POST
  /triage/queue/{id}/confirm `{targetDefectId}` (fingerprint kind
  only; invalid target 409, foreign/invisible the honest 404)
- GET /triage/queue/{id}/occurrences (suggestion test runs) — Q7's
  new endpoint: exact-fingerprint rows across test cases when
  case_scoped is off, keyset-paged; scope kind = the case's
  failed/broken results; verify kind = honest empty
- subject-scoped activity feed (defects, suggestions, mutes) — the
  triage log extended with `suggestion_id` (migration 00037):
  GET /triage/queue/{id}/activity (keyed rows + synthesized mint /
  legacy resolution) and GET /mutes/{id}/activity (the created event
  while the mute lives), both on the /defects/{id}/activity shape.
  A lifted mute deletes its subject — its feed 404s with it (Q8's
  "always show" covers every subject that exists)

#### Scenario: opening a defect from the registry keeps the URL query (the nav=0 embed stays bare)
