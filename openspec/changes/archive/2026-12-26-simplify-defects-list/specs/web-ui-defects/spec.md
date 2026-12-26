## ADDED Requirements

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

## MODIFIED Requirements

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
