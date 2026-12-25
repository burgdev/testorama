# Design: simplify-filter-field

Basis: DESIGN.md "Filter geometry", the design-system spec's "The mobile panel
widths follow the two grammars", STYLEGUIDE "A11y floors", the L-laws of `designSystemLaw.spec.ts`,
the kind table in `lib/errorText.ts`, and the advisor's rule (a): an icon shows
only when it has something to act on.

## The measured state

Base `14bdbdf5`, the seeded journey world, light theme, touch at 390 and 360.
"After" is a throwaway prototype of the rulings below, measured by the same
script. It is not the implementation.

### The frame

| | Before | After |
|---|---|---|
| Card width at 1440 / 390 / 360 | 506 / 342 / 312 | the same |
| Picker past the card's inner edge at 390 and 360 | 26 px, all four surfaces | 0 |
| Row content past that edge, worst | 78 px (report, 360), 57 (cases, 360) | 0 |
| Sideways scroll in the list | yes | 0 |
| Group pane / field list at 390 (runs) | 152 / 182, of which 156 inside the card | 95 / 213 |

Two causes, both in `TorFilterPicker.vue`. Its box caps itself at the viewport
less 48 px, the same number as the card around it, and forgets the card's own 26
px of padding and border. Its mono key never shrinks (`flex: none`), so a long
key pushes the type column out. Curing the first alone still leaves the list
scrolling sideways: up to 59 px (report, 360) in a prototype on a card 17 px
wider than today's.

### The height on focus

| Field | Before, rest to focus | After |
|---|---|---|
| Empty, 1440 / 390 / 360 | 32 to 60 (80 at 360 on runs and report) | 32 to 32 |
| Runs, one condition, 1440 | 32 to 60 | 32 to 32 |
| Runs, one condition, 390 / 360 | 32 to 60 / 88 | 32 to 60 / 60 |
| Runs, three conditions, 1440 | 32 to 88 | 32 to 60 |
| Runs, three conditions, 390 / 360 | 32 to 88 | 32 to 88 |

The extra line is an empty conditions row that takes the full width as soon as
the field is edited.

**A correction to the brief.** On the lists the content under the bar does not
jump today: the field grows over it (its slot stays 32 px) and covers the Group
by row. The jump is real in the block layout, where the field is in the flow: a
board's Filter popover moves its buttons down by 28 px. Both are cured.

### A filter the server cannot read

| | In the address | Typed over a loaded list |
|---|---|---|
| Runs | "Test runs unavailable: malformed filter: … at position 1", Retry | "Could not refresh … Showing the last loaded data", 18 old rows, header "18 matching test runs" |
| Cases | the same shape, "0 test cases", and an overview of "matching cases only" | the same, "37 test cases" with old rows and counts |
| Defects | an inline line that covers the quick row, over "No defects match this filter" | the inline line, old rows and count |

The server answers 400 with the code `bad-filter` or `unknown-field`, and its
message names the value, the field and the accepted values.

### The icons

At 390 the three icons take 140 px: the empty field on runs is 226 px wide with
them and 366 without. With one condition it is 226 px today and 272 with Save and
Expand, which is enough to show the condition that hides behind "+1" now.

## Rulings

**R1. The picker takes its card's width.** The card owns the narrow cap; the
picker fills it (`max-width: 100%`) and never reads the viewport. The key may
shrink with an ellipsis, as the name does. At 640 and below the group pane is as
wide as its content, capped by its token. *Why in the primitive*: one component
draws the picker for every surface, and all four measured the same 26 px. *Why
the pane shrinks*: fitting the card costs the list 26 px, and a 152 px pane
holding "Status 11" would leave the list 156. *What is still cut*: at 390 no
key, but 6 of 24 field names on runs and 15 of 19 on cases; at 360 also two
keys on each. The full text stays the option's accessible name.

Considered and refused: a card of 92vw, the other phone grammar. On a board's
Filter popover the card starts at 25 px and would end at 384, past the 8 px
gutter at 382. The recorded narrow law ends at 367. A one-pane picker at 390
was not taken either: it changes how the groups are reached, which nobody asked
for. The unused `narrow` prop of the picker is removed, since no host passes it.

**R2. Focus costs no height; conditions do.** The law exists already ("The
filter bar holds one height at rest": the bar "grows only with chips"). Focus
broke it by adding an empty row. An empty conditions row is not rendered or takes
no space, and conditions share the last line with the input. *Why not a fixed 32
px*: with three conditions the reader could not see what they are editing. *Why
grow in place*: the list under the bar never moves, today or after. *What
remains*: at 390 and 360, and in Defects' narrow list pane at 1440, one
condition still makes a second line, because the
condition, its connector and a 140 px input do not fit 272 px.

**R3. One ring.** The focused field shows its frame in the focus colour and,
inside it, the input's own outline: two rings for one focus. With the empty row
gone they stand a few pixels apart. The frame carries the ring. The exemption is a
house class in `base.css` beside `.tor-ring-inset`, with its forced-colours
fallback, because L14 forbids a focus rule in a component.

**R4. A refused filter is a kind of failure.** `errorText.ts` gains the kind
`filter`: status 400 with code `bad-filter` or `unknown-field`.

- Title: "This filter cannot be read".
- Reason: the server's sentence without "malformed filter: " and without " at
  position N", first letter upper case. Example: `Invalid value "broken" for
  field "verdict" (want one of passed|failed|unstable|no-results) near "broken"`.

*Why drop the position*: it counts characters of the raw text, which the reader
of chips never sees; "near" names the spot. One helper makes the words for the
lists' state and for the inline line, so they cannot drift. The code decides,
never the message. A list too large (413 `in-list-too-large`) keeps its copy: it
was read, and its cure is another one.

**R5. Test runs and Test cases show one state for it.** `TorErrorState` gains an
`actions` slot that replaces Retry; the two views fill it with Edit filter and
Clear filter.

- *No Retry*: the same text gets the same refusal.
- *The same state typed or in the address*: old rows under a new filter read as
  its answer. Rows, the header's count and details, the status counts and the
  "could not refresh" note leave; Export is disabled; Group by and Sort stay.
- *The cases overview* reads "No overview for this filter" with "It returns when
  the filter can be read.", in the pane and in the narrow sheet. A case opened
  beside the list stays open.
- *A live event asks nothing*: today every event on a list without rows loads it
  again, which would flash a skeleton over the state.
- *Edit* focuses the field and changes nothing. *Clear* removes `filter` and
  `saved` and keeps what stands under other keys: Test cases' quick filters and
  status picks, grouping and sorting. A saved filter's chip is part of `filter`
  on both lists and leaves with it.
- *Focus after Clear*: the verb leaves with the state, and focus measured on the
  body. By keyboard it lands on the field's input. By pointer it does not, or a
  phone would open its keyboard over the rows the reader asked for.

**R6. Defects keeps its inline line, with the same words and verbs.** Its
requirement says "stay inline", and the report's Defects tab uses the same line.
The line now stands in the flow, so it covers nothing (today it covers the quick
row and, at 390, the counts). While it stands, the edited field is in the flow
too. *Why*: Edit filter focuses the field, the field grows to a second line at
390, and it would cover the reason just when the reader needs it. Today the
field covers 26 px of the line at 390 and 54 at 360; the prototype reads 0 at
all three widths, and the line moves down by 28 px on focus. That is the one
exception to R2's "nothing moves".
*The verbs' press does not move focus*: the line stands inside the field's
root, so a press that focused a verb would grow the field and drop the line 28
px before the button is up, and the click would miss (measured on the
prototype: 6 of 6 presses and taps dead). The add verb's landed pointerdown
guard is the cure. Clear lands focus as in R5.
Only the two codes of R4 get these words. Defects passes a plain string today,
for any 400 under a filter, so `TorFilter` recognises the refusal by the
server's two fixed sentence forms ("malformed filter: …", "unknown filter field
…") through the R4 helper. Any other text shows as it does now, without verbs.
*Why not pass the thrown value*: that edits `DefectsView`, `RegistryLane` and
`TestRunReportView`, and the last belongs to `improve-run-view`. The sentence is
pinned at both ends, as the correlation id's is: a Go cell holds the server's
two forms, a unit cell the helper's reading of them.

**R7. Icons appear with something to act on.**

| | When | Reader gains | Reader loses |
|---|---|---|---|
| Save | a filter is present | no dead button | nothing: it was disabled |
| Expand | a filter is present | a wider empty field | the button for writing a filter from nothing; Ctrl+Shift+F stays, and the field takes typed RSQL |
| Help | the picker's foot, "Filter syntax" | a label instead of "?", beside the fields it explains | one step: open the picker first |

*Why Expand is not in the foot* (the UX review's UX16 put it there beside Help):
an empty filter has nothing to expand, the advisor's rule (a); the picker and
typed text both start one, and Expand stands from the first condition on.
*Why the foot*: help is wanted while choosing or writing a condition, and the
picker is open then. In the "more" menu of each page it would be a per-page
cure. It shows on the field list, not in the value step (whose foot holds
"Add filter") and not inside the expand dialog (whose footer has Help). The foot
takes its height out of the list's cap: the report's card already ends at 788
of 844 px at 390, and a taller one would leave the screen. A short list grows by
the foot.

Two landings follow, both measured as losses to the body without them:

- Help: the bar's input is focused before the picker closes, so it is the
  dialog's opener and Escape returns there.
- Expand: a filter emptied in the dialog removes the button that opened it. Focus
  lands on the input after the dialog's layer has left; two ticks after the
  close is too early (measured).

**R8. Words that fit.** Cases' placeholder becomes "Search: words,
milestone:v1.2", the form Defects already uses: 178 px, whole at every width,
where today's 301 px is cut at all three. No placeholder stands beside a
condition at rest, where it reads "Fil" today. The input's name no longer
comes from its placeholder: it takes the `label` the host already passes, else
the placeholder, else "Filter" and the noun.

## What stays for others

| Item | Where |
|---|---|
| Group by and Sort as one "View" control; row heights on a phone | `simplify-phone-lists` |
| Defects' "No defects match this filter" and "0 defects" under a refused filter | `simplify-defects-list` |
| The report's 324 px placeholder (one line in `TestRunReportView.vue`) | `improve-run-view`, or after it |
| The copy for 413 `in-list-too-large` | the queue |

`FilterHelpDialog.vue` tells the reader to use "the terminal icon", which does
not exist. Since this change moves help, it corrects that sentence to name
Expand, its icon's label and its shortcut.

## Zone

| File | Change |
|---|---|
| `web/src/components/filter/TorFilter.vue` | R2, R3 (the class), R6, R7, R8 |
| `web/src/components/filter/TorFilterPicker.vue` | R1, the foot |
| `web/src/components/ui/TorErrorState.vue` | the `actions` slot |
| `web/src/lib/errorText.ts` | the `filter` kind and its words |
| `web/src/styles/base.css` | the one-ring class |
| `web/src/views/TestRunsView.vue`, `web/src/views/CasesView.vue` | R5, the placeholder |
| `web/src/components/FilterHelpDialog.vue` | one sentence |
| `scripts/screenshot-sweep.mjs` | `OPEN_CLICKS`: the help dialog opens through `filter-add`; the expand dialog needs a filter first |
| `DESIGN.md`, `web/STYLEGUIDE.md`, `web/styleguide/TorErrorState.md`, its section in `views/styleguide/sections/` | the laws and the slot |
| `web/tests/journey/filter-field.e2e.ts` | new: the cells and the pair |
| `internal/query/refusal_sentence_test.go` | new: P17's server end |
| Unit pins: `torFilter`, `torFilterHeights`, `torFilterPicker`, `errorText`, `reportDefectsUx`, `auditFixCluster1` and the two lists' specs | new cells and re-pins |
| Journey and visual pins that open Expand on an empty filter, name the four icons or count the walk: `house-picker-models-2`, `filter-picker-combobox-laws`, `filter-card-clipped`, `audit-phone-panels`, `product-follow-ups-batch-3`, `coarseFloor.vis` | re-pins |

Not touched: `TorFilterBar.vue`, `DefectsView.vue`, `RegistryLane.vue`,
`TestRunReportView.vue`.

**Over ten files, and one change.** Eight are product files; the rest are docs
and pins. It does not split well: the frame, the height and the icons are one
flex row in one component, and the picker's foot changes both the frame's
height and the walk. The one separable part is the refusal (R4 to R6). Split
off, it would share `TorFilter.vue` and need a second pass over the same pins
and a second evidence pair. If the reviewer wants two changes, that is the cut.

## Acceptance

Each pin is seen red on the base or under its mutant.

| Pin | Reds when |
|---|---|
| P1. Picker, rows and list inside the card's inner edge, card inside the viewport, no sideways scroll; runs, cases, defects, report; 1440, 390, 360; every group | the picker's viewport cap returns; the key is rigid again |
| P2. The list is at least 200 px wide at 390 on runs, and no key is cut | the group pane keeps its token width on a phone |
| P3. Empty field 32 px before and after focus; content top unmoved; the four surfaces and the board popover | the conditions row renders while empty |
| P4. One condition, runs, 1440: 32 px focused. Three at 390: at most 88, list top unmoved | conditions take a full row; the bar grows in the flow without a refusal |
| P5. One ring in each theme; an outline under forced colours | the class is dropped; its forced-colours fallback is dropped |
| P6. Kind and words for `bad-filter` and `unknown-field`; 413 and any other 400 stay `client` | either code is dropped; the kind keys on status alone; the lead or the position is left in |
| P7. Runs and cases, in the address and typed: the state, both verbs, no Retry, no rows, count, status counts or note; Export disabled; cases' overview words | each surviving piece, one mutant each |
| P8. Edit focuses the input. Clear keeps the grouping (runs) and the Flaky quick filter (cases) and drops `filter` and `saved`. Keyboard Clear lands on the input, pointer Clear does not focus it | `saved` is kept; the landing is dropped; the landing ignores the pointer |
| P9. A live event under a refusal sends no list request | the guard is dropped |
| P10. A 500 keeps the note over rows and Retry | the refusal test is always true |
| P11. Defects: the line's words and verbs; line and field never overlap, focused or not; the quick row under the line; another 400's text without verbs; both verbs act on the first press and tap from the resting field; keyboard Clear lands on the input | the line is laid over the page; the edited field is; the verbs are unconditional; the verbs' pointerdown guard is dropped; the landing is dropped |
| P12. Save and Expand absent without a filter (blank text included), present with one; no reserved room; Ctrl+Shift+F on an empty field | either is unconditional; the empty box stays |
| P13. Help is the walk's last stop; absent in the value step and in the dialog; Escape lands on the input; 44 px tall by touch | the foot shows there; help opens straight from the verb; the coarse floor is dropped |
| P14. A full card is no taller than before the foot | the list's cap ignores the foot |
| P15. The filter emptied in the dialog: focus on the input | the landing is dropped or runs before the layer has left |
| P16. One accessible name in four states; no placeholder beside a condition; cases' placeholder no wider than its input at 360 | the name follows the placeholder; the old text returns |

| P17. The two sentences, both ends. Go: `status==nope` and an unclosed bracket answer `bad-filter` with "malformed filter: … at position N", `flavor==salty` answers `unknown-field` with `unknown filter field "flavor"`. Unit: the helper reads those three strings as refusals and "invalid filter" as none | the lead, the position tail or the field sentence is reworded on either side |

Hit areas are measured by the `elementFromPoint` walk with a real tap, never
read off a style. axe reads zero on the open picker, the refused state and the
inline line. Pins P1 to P4, P7, P8, P11 and P13 are journey cells; the others
are unit cells where nothing has to lay out.

## The evidence pair

The full form of A18. `filter-field.e2e.ts` is the one recipe, run unchanged on
a build of the base and of the tip. It shoots BEFORE it asserts, because on the
base it must red and still leave its pictures. *Why one new file*: the cases
list has no filter cell today, and two files with the same measure would drift.

| State | Surfaces | Widths | Theme |
|---|---|---|---|
| Empty, at rest and focused | runs, cases | 1440, 390, 360 | light |
| Picker open | runs, cases | 1440, 390, 360 | light; dark at 1440 and 390 |
| One condition, at rest and focused | runs, cases | 1440, 390, 360 | light |
| Refused, in the address and typed | runs, cases | 1440, 390, 360 | light; dark at 1440 and 390 |
| Refused, field focused | defects | 1440, 390, 360 | light |
| Filter popover, at rest and focused | a board | 1440, 390 | light |

Each side's log names its commit and every shot's sha256, and prints the measured
edges and heights beside them. Key-view baselines that show a filter bar will
differ by the icons; the landing reads each and retakes those that red. How many
do was not measured here.

## Questions for the review

- **Q1.** Is an empty phone filter without an Expand button acceptable (R7)? A
  phone has no Ctrl+Shift+F, so a filter from nothing starts in the picker or
  as typed text.
- **Q2.** Should Defects' false "No defects match this filter" join now? It
  needs `DefectsView` and `RegistryLane`, so it was left out.
- **Q3.** R6 recognises a refusal by the server's sentence, since the prop is a
  string. Is that acceptable until the hosts can pass the thrown value?
