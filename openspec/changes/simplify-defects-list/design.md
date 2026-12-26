# Design: simplify-defects-list

Basis: DESIGN.md "Defects, the member's rulings" and its BOUNDARY paragraph, the
page state ladder (`TorEmptyState`), STYLEGUIDE "A11y floors", the
`web-ui-defects` spec, and the words of `simplify-filter-field` (its R4 to R6).

The owner's rulings that stand: the id line first on defect rows, the coloured
Defects badge, the large title, the three one-line strips.

## The measured state

Base `49e7000e`, the seeded journey world (1 defect, 11 suggestions), light. The
refusal was read on the base and on the tip of `simplify-filter-field`
(`d433e681`, before its folds). "After" is the base's page edited in the browser,
not an implementation.

### The row

| | Before | After |
|---|---|---|
| Plain suggestion, 1440 | 66px, three lines | 52px, two |
| Plain suggestion, 390 / 360 | 49 / 66px | 49 / 49px |
| Whole rows on the first screen, 1440 / 390 / 360 | 8 / 9 / 7 | 10 / 9 / 9 |
| Facts shown at 390 | Suggested, count | Suggested, count, last seen |

The rows gained do not count the strip that R6 removes. Other kinds, their data
staged in the browser, at 1440:

| Chip | Two lines up to |
|---|---|
| "merge candidate" | 999 occurrences |
| "scope suggestion" | not at 128 (three lines); fewer was not tried |
| "verify", "scope" (R1's words) | 9999, the most tried |

### The mixed selection

The bar is 107px at 1440 and 115 at 390 and 360, holding a sentence and Clear.
R2's bar measures 130, 138 and 138: 23px more, three lines, no overflow.

With 2 mutes and 1 dismissed suggestion staged in the list, select all reads
"15 selected" with 13 boxes checked. With Open and Muted on, select all and
Category sends the two mutes' ids to the defects' endpoint. A dismissed
suggestion answers `failed: 1` to both bulk verbs, and `queueBulk`'s toast does
not read the answer.

### The refused filter (`status==nope`)

| | In the address | Typed over the list |
|---|---|---|
| Rows | none, "No defects match this filter", "Clear the filters" | 1 old defect, the suggestions gone |
| Head and chips | "0 defects", every chip 0 | 12, true |
| Overview | every count 0 | true, with the old latest list |
| A run's Defects tab | not reachable: its filter is not in the address | 3 rows leave, "No defects match this filter" |

The zeros come from `load` in `DefectsView`: eight reads in one `Promise.all`,
and the two that carry the filter fail them all.

## Rulings

**R1. The chip says only what "Suggested" does not.** A plain fingerprint
suggestion carries no kind chip. The others keep one, in a word: "merge
candidate", "verify", "scope". An imported Allure category (kind `category`, "category
suggestion" today) creates a defect as a plain one does, so it carries no chip either.

*Why the older ruling (M10, a chip on every suggestion) gives way*: it was made
when a suggestion had no id on its row and could be taken for its defect twin.
The `SUG-` chip came later and does that job, with the ring and the word. What a
triager must know before confirming is when confirming does NOT create a defect,
and a chip on every row hid exactly those. *Why the shorter words*: "scope
suggestion" repeats the word again and breaks the second line at 128. *Where the
word goes*: the row's tooltip keeps the full kind, and the detail's first
sentence says "Fingerprint match: confirming creates a new defect." *What is
left*: a merge candidate past 999 occurrences takes a third line at 1440, as the
facts law says (never cut).

**R2. A mixed selection works by kind.** Line 1: "12 selected", Done in Select
mode, Clear. Line 2: "11 suggestions", Confirm, Dismiss. Line 3: "1 defect",
"Keep only defects".

*Why Confirm and Dismiss at once, where the review asked for "Keep 11
suggestions" first*: these are all the verbs a mixed set of suggestions has, so
a step to reach them buys nothing, and the count beside them says what they act
on. The strip from ten rows up and Undo below stay. *Why defects keep a step*:
they have seven verbs; two families in a 350px pane would be a wall of buttons.
*Why not one Confirm for all rows*: a defect has nothing to confirm. *Lost*:
Merge for a selection of merge candidates needs the Suggested chip first, as it
does today; Confirm merges each of them anyway.

After a verb takes the suggestions, the defects stay selected (the landed pruning
does it), so the reader goes on to them. Undo brings the rows back unselected, as
today. "Keep only defects" goes out as the landed `toggle-row`, one per
suggestion, so neither host changes for it.

**R3. A selection holds only what a bulk verb can act on.** `rowSelectable`
refuses mutes and, new, dismissed suggestions; select all, its checked state, the
`x` and Shift+`x` keys (`toggleCursorSelect` tests the kind alone today) and the
pruning of a selection (a suggestion somebody else dismisses leaves it) read it. *Why here*: R2 shows two counts under a total, and today they would not
add up. *Lost*: the box on a dismissed row, which led to two verbs that always
fail. Its one verb, Reopen, is in the detail. The run report needs no edit: its
feeds hold neither kind.

**R4. A refused filter has no list.** The line of `simplify-filter-field` says what
happened and carries Edit filter and Clear filter. In the rows' place:

> **No list for this filter**
> It returns when the filter can be read.

*Why these words*: that change says "No overview for this filter" with the same
hint on Test cases. *Why no verb*: the verbs stand in the line above, and a
second "Clear the filters" would clear more than the reader was told is wrong
(chips, Category, Override). *Why the old rows leave when typed*: under a new
filter they read as its answer; Test runs and Test cases do the same (its R5).
The bulk bar leaves with the rows, and so does all that reads them: select all, the
head's "in N groups", the page note. On the Defects page the rows are none, not
hidden: no key (`j`, `x`, Enter, `c`) and no pager step reaches an old row, and the
selection empties.

*The refusal stands until the next read has answered.* `load` clears `filterError`
before it asks, so between two refused texts, and after Clear filter, the lane would
claim "No defects match this filter" or "No defects yet" for the length of the read.
The page keeps the refusal until the answer. The report's tab clears its own error in
`TestRunReportView`, which this change does not touch: there the old rows stand for
that moment, as they do under any new filter today.

*The sentence by kind*: the title and reason of the line come from
`lib/errorText` and are not written twice here. The lane decides on its
`filterError` prop, so the report's tab is cured without touching
`TestRunReportView.vue`. Any 400 under a filter counts: `handleDefectsList`
answers 400 for the filter alone (a list too large is 413 and stays the page's
error).

**R5. A number that was not read is not 0.** The queue, the mutes and the count
reads do not carry the filter; their answers stand when the filtered reads are
refused. So the head, the chips and the Overview's four counts are true in both
cases, which the standing requirement on whole-set badges already asks. The oldest
open fact, the plot, the latest list and the pager's number need the filtered
rows and leave (an open detail's pager shows no number, never "0 defects"). A refused
load is an input change to the next one. *Kept*: a 5xx or a lost connection on any read is still the page's
error. *Not changed*: a live event under a refusal still asks and is still
refused in silence, so the numbers are those of the last load.

**R6. Custom patterns leaves the list at zero.** The section shows while there is a
pattern, a proposal or a switch, while its read has failed, or while it is open.
At zero the lane's menu holds "Custom patterns", which opens it in place with its
note and its create verb.

- *Gains*: the first row moves up by 41px at 1440 and 53 at 390, and a feature few projects use
  no longer heads every list.
- *Loses*: at zero, one press more to the create verb.
- *Why the menu opens the section and not the editor*: the section's focus law
  and its empty note stay as they are.
- *Before the answer* it renders nothing. The section asks when the lane mounts, and
  the lane mounts when the rows have answered, so today its answer always comes
  after them: 3 ms locally, a round trip on a real line, and the rows of a project
  WITH patterns would drop each time. So on the Defects page its first read starts
  with the page's own, and the section stands at the first paint unless its answer
  is slower than all eight of the page's. The report's tab keeps the late read (its
  host is not in the zone).
- *A failed read* reads "0 patterns" today. It says it could not be loaded. The
  patterns' read decides; the switches' read failing alone keeps its landed line
  inside the section.

**R7. A defect without failures says it once.** Latest failure, Occurrences by run
and Provenance become one section, "Failures": "No failures kept for this defect
yet." Only when all the reads have answered with none; one run in the timeline,
one failed read or one that has not answered yet for this defect keeps the three as
they are (the landed law "says none only after the answer"). A later read of the same
defect (a saved rule) leaves the one line until it answers, as that law says too. A failed timeline read must therefore be told
from an empty one, which `DefectView` does not do today. *Lost*: nothing the
reader could use.

## The simplify list, item by item

| The review's item | Ruling |
|---|---|
| The "fingerprint suggestion" chip | removed (R1) |
| "Custom patterns, 0 patterns" | hidden at zero (R6) |
| The dead end of select all | replaced (R2) |
| Three "No retained…" sections | merged (R7) |
| "In a small project the first pane is nearly empty" | left: the review names no cure and calls the pane useful on the demo |
| Group by and Sort as one "View" on a phone | `simplify-phone-lists` |
| "Suggested" on each row under a Status grouping | left: the facts are the row's name; dropping one by grouping is a law of its own |

## Zone

| File | Change |
|---|---|
| `web/src/components/defects/RegistryRow.vue` | R1 |
| `web/src/components/defects/RegistryLane.vue` | R2, R4, R6 (the menu item) |
| `web/src/components/defects/registryRows.ts` | R3 (`rowSelectable`) |
| `web/src/views/DefectsView.vue` | R3 (select all), R4, R5 |
| `web/src/components/defects/overview/DefectsOverview.vue` | R5 |
| `web/src/components/defects/CustomPatternsSection.vue` | R6 |
| `web/src/components/defects/tabs/OverviewTab.vue`, and `DefectView.vue` for the timeline's failure alone | R7 |
| `DESIGN.md` "Defects, the member's rulings", `docs-site/docs/guides/defects.md` | the rulings; the mixed bar and where Custom patterns is |
| `web/tests/journey/ds-defects-look.e2e.ts` | the new cells and the pair |
| Re-pins: `defectsPolish`, `defectsListUx`, `registryRowName`, `defectsUnifiedRegistry`, `defectsFrameV3`, `defectsParity`, `defectsCustomPatterns`, `defectsFactsFx`, `pluginRuleOptIn`, `reportV3List`, `reportDefectsUx`; journeys `registry-row-name`, `ds-defects-floors`, `error-copy-by-kind`, `pluginRules` | the old chip, the toggle at zero, the old bar, the empty timeline's label |

Not touched: `TorFilter.vue`, `lib/errorText.ts`, `TestRunReportView.vue`,
`useRegistryBulk.ts`.

**The overlap with `simplify-filter-field`**: no product file. It owns the line, this
change what stands under it. It re-pins `reportDefectsUx.spec.ts` and edits
`DESIGN.md`, both also named here, so this change is built on its landed tree. Its delta
modifies "The registry's filter bar is three one-line rows"; nothing in that
requirement changes here, so it is not carried and the two deltas cannot collide.

## Acceptance

| Pin | Reds when |
|---|---|
| P1. At 1440 a plain, a verify and a scope suggestion (9999) and a merge candidate (999) are 52px, facts on the id's line; at 390 and 360 the facts never drop a line | the old chip or the old words return |
| P2. No list row of any of the five kinds (plain, merge candidate, verify, scope, category) holds "suggestion", and a category row has no chip; the id line stands above the title; the tooltip keeps the kind | the words return, on a category row too; the lines swap |
| P3. The row's name is its visible text, with and without a chip; axe's label rule reads zero | the name keeps a part that is gone |
| P4. The mixed bar: three lines, both counts, three verbs, no defect verb, no overflow at 1440, 390 and 360; 44px by touch | the sentence returns; a group wraps |
| P5. Dismiss on 11 and 1: the strip says 11, the request holds 11 ids, the defect stays selected, focus on Acknowledge | a defect's id is sent; the selection is cleared; focus falls to the body |
| P6. "Keep only defects" sends nothing | it fires a verb |
| P7. Select all over 1, 11, 1 dismissed and 2 mutes reads 12; `x` on the dismissed row selects nothing; Category over defects and mutes sends the defects alone; only mutes shown: the box is disabled | select all takes every row; `x` tests the kind alone |
| P8. Refused in the address: R4's words, 12, 1 and 11 in the head, chips and Overview, with no oldest open, plot or latest list; no "No defects match", no "Clear the filters" | the empty copy ignores the refusal; the reads fail together again; the Overview says "No open defects" |
| P9. Refused by typing with a row selected: no row, bar, select all or group scope; `j` then `x` selects nothing; an open detail stays, its pager without a number. A second refused text with its read held back, and Clear filter with its read held back: R4's words until the answer. Clear filter brings 12 back, grouping kept | the old rows stay; only the lane hides them; `filterError` is cleared before the answer |
| P10. The report's Defects tab reads R4's words | the cure sits in the page alone |
| P11. A filter that is read and matches nothing reads as before; a 500 on a count read is the page's error | the refusal test is always true; every failure is swallowed |
| P12. At zero no section and the menu item, which opens it with focus on the toggle; closing it lands on the menu. One pattern, one proposal or one switch: the section, no item. The patterns' read is sent before the page's rows have answered, and once | it renders at zero; proposals are forgotten; focus falls to the body; the section asks on its own mount |
| P13. A failed patterns read shows no "0 patterns" | the failure reads as zero |
| P14. R7's one line; the three sections with one run in the timeline, a failed read, or a first read held back; a later timeline read held back leaves the one line | any one of the reads is left out of the test; the timeline's loading flag decides |

P1, P4, P8, P9, P10 and P12 are journey cells. Kinds, mutes and dismissed rows are
not in the seed: the cells stage them by answering the reads.

## The evidence pair

The full form of A18: markup moves. The cells live in `ds-defects-look.e2e.ts`, the
surface's own file, run unchanged on a build of the base and of the tip, each shot
taken BEFORE its assertion. The before is `49e7000e`, as the brief says; since this
lands after `simplify-filter-field`, the refused shots are taken a third time on that
change's landed commit, or the pair would credit its line to this change.

| State | Widths | Theme |
|---|---|---|
| The list, seeded; and with every kind | 1440, 390 (360: the first) | light; dark at 1440 and 390 |
| The mixed selection | 1440, 390, 360 | light; dark at 1440 |
| Refused, in the address and typed | 1440, 390 | light; dark at 1440 |
| Refused in a test run's Defects tab | 1440, 390 | light |
| Custom patterns opened from the menu | 1440, 390 | light |
| A defect without failures | 1440, 390 | light |

Each side's log names its commit and every shot's sha256. axe runs on the mixed bar,
the refused state and the opened section.

## Questions for the review

- **Q1.** R2 gives Confirm and Dismiss at once, where the review wanted "Keep 11
  suggestions" first. The brief asks for the two verbs. Is that right for Confirm,
  which creates defects?
- **Q2.** R6 accepts a late section above painted rows on a slow line. Is that
  better than holding its place?
- **Q3.** R3 fixes a bug nobody reported (ids of mutes sent to the defects'
  endpoint). It is needed for R2's counts. Keep it here?
- **Q4.** R7 leaves the list for the detail. It is UX18's last item, but the brief's
  zone does not name its file. Keep it or return it?
