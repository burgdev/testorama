# Design: simplify-phone-lists

Basis: DESIGN.md "Page anatomy" (the List, the Workspace's compact head) and "THE
BAR" of the Defects rulings; the design-system spec's `TorPageHeader`, "List tables
below 1024 render as TorListRow rows" and "Grouping levels are one primitive";
STYLEGUIDE "A11y floors".

## The measured state

Base `75526949`, the seeded journey world (18 test runs, 37 test cases, 12
defects), light, touch. "After" is the base's page edited in the browser, not an
implementation.

### Where the first row starts

| List | 390 before | 390 after | 360 before | 360 after | 820 before | 820 after |
|---|---|---|---|---|---|---|
| Test runs | 337 | 242 | 337 | 242 | 341 | 246 |
| Test cases | 284 | 254 | 284 | 254 | 266 | 266 |
| Defects | 265 | the same | 265 | the same | 273 | the same |

On Test runs the head gives 46 px back and the Sort row 49.

### What the phone shows of Sort and Group by today

| List | Sort | Group by |
|---|---|---|
| Test runs | a row of its own inside the list's card; gone when grouped, refused or empty | a row of its own: the word and "+" |
| Test cases | none: the list has one fixed order | a row of its own under Failures, Flaky, Muted |
| Defects | first in one scrolling row | second in it, then Category (cut) and Override (off the edge) |

So "Sort vanishes under a refused filter" is drift: `simplify-filter-field` ruled
that Group by and Sort stay there. At 360 two grouping levels wrap onto a second
line and the first group starts at 342.

With nothing to list, each page shows its empty state under the same rows.

### The page head

`TorPageHeader` has ten hosts. Height before and after, in px:

| Page | 360 | 390 | 820 | Fits beside the title |
|---|---|---|---|---|
| Test runs | 107 / 61 | 107 / 61 | 107 / 61 | everywhere |
| Projects | 103 / 61 | 103 / 61 | 103 / 61 | everywhere |
| Storage | 110 / 66 | 105 / 61 | 105 / 61 | everywhere |
| Dashboards, manage | 133 / 91 | 133 / 91 | 128 / 86 | everywhere |
| The default board | 103 / 93 | 103 / 93 | 103 / 61 | at 820 |
| Milestones | 161 / 119 | 129 / 119 | 124 / 86 | at 820 |
| Settings, Preferences, Space | the same | the same | the same | no buttons |

A saved board was not measured: the seed has none.

### The run row

Rows at one or two lines, of 18, and the tallest row:

| | 390 today | 390, chips beside the title | 360 today | 360, chips beside the title |
|---|---|---|---|---|
| The seed | 12, 85 px | 12, 63 px | 8, 85 px | 8, 63 px |
| Staged: 4,000 results each | 0, 90 px | 0, 63 px | 0, 90 px | 0, 63 px |

At 820 every row is two lines, before and after. No row overflows.

### Unassigned runs

At 390 the table is 548 px wide in 366. The page scrolls sideways inside its body.
Run, Verdict and Results show; Created is cut and Assign is not on the screen. With
the total staged at 120, Load more sent the first request again and drew 32 rows
for 16 runs.

## Rulings

**R1. Test runs' head takes the Workspace's phone form.** Below 1024
`TorPageHeader` with its new prop `oneRow` is one wrapping row: the h1, then the actions at the right, then
the count line under both at full width. Actions that do not fit beside the title
wrap under it, right-aligned. This is the landed compact form of `TorPaneHeader`,
by the same means: CSS over one DOM.

- *Why a prop, off by default*: the owner's ruling names three lists. Test cases and
  Defects have the form through `TorPaneHeader`; Test runs is the third. The other
  nine hosts keep their head to the pixel; moving them is a named follow-up
  (Returned), and the table above is its measurement.
- *Why in the primitive*: no view carries a rule of its own for a head (DESIGN.md).
- *Gains*: 46 px on Test runs.
- *Refused*: keeping the count beside the title in the same block. The count's
  length would then decide whether the buttons fit, so "loading 1,000 of 4,000"
  would move them while the list loads.
- *From 1024 up* nothing moves: the actions hang from the count line as before.

**R2. One shared row: Sort, Group by, then the list's quick filters.** Below 1024
the filter bar's quick row is one line on all three lists, in the order Defects
has. A row that is wider than the page scrolls sideways, and its edge fades only
while it can.

- *Test runs*: Sort leaves the list's card and leads the row. The saved quick
  filters follow Group by, behind the hairline.
- *Test cases*: no Sort, so Group by leads and Failures, Flaky and Muted follow.
  Clear stays pinned at the right end, outside the scroller.
- *Defects*: unchanged.
- *The one line* is a named extension of the registry's ("The registry's filter bar is
  three one-line rows"): `TorFilterBar`'s rows wrap below 1024 unless their list rules
  otherwise. The wheel comes with it (`useWheelSideways`): the scrollbar is hidden, so
  in a narrow desktop window a mouse has no other way to the row's end.
- *Why Group by before the quick filters on Test cases*: one order on three lists.
  The other order cuts Group by at 390, this one cuts part of "Muted" (the row is
  424 px in 374). *Lost*: Muted needs a small scroll to read whole.
- *From 1024 up* the rows stay as they are. The table's heads sort there.

*Why not the "View" button* (the advisor's cure; the owner chose the shared row):

| | Shared row | "View" beside the filter field | "View" in the page head |
|---|---|---|---|
| First test run, 390 / 360 | 242 / 242 | 186 / 186 | 222 / 222 |
| The filter field with one condition, 390 | 272 px, readable | 188 px, it reads "+1" | 272 px |
| Reaching Sort or Group by | on the page | one more tap each time | one more tap each time |
| Gain on Test cases and Defects | the same row | none in height: the quick filters keep the row | the same |
| New parts | none | a sheet and a count badge | the same |

Beside the field the button hides the reader's own condition, which
`simplify-filter-field` had just made readable. In the head it pushes the buttons
under the title again. What it would give Defects is Category and Override whole on
the first screen. The owner's paper says to try the button "only if the shared row
misses its target"; it does miss the review's 200 px, so Q1 asks.

**R3. The row does not come and go.** Below 1024 Sort stands on Test runs whenever
no grouping is set: while the list loads, when it is empty and when the filter is
refused. Under a grouping it leaves, as today: the grouped list has no sort control
at any width, and the levels need the room. *Why*: a control that vanishes when the
filter fails moves the row under the reader's finger, and a landed ruling says it
stays.

**R4. The chips stand beside the title.** On a run row below 1024 the second line
holds the title, then the triage chips, then the totals with the rate. What does not
fit wraps: the totals and the rate go together to a third line, at the trailing
edge. Today chips and totals move as one block, which leaves the title alone on its
line and, on a large run, splits the block in two.

- *Kept*: the title's minimum width, the rate never away from its totals, one x for
  every reference, and no title when it only repeats the reference (already so).
- *What the review asked and this does not give*: two lines for every row. With
  "untriaged 548" and five totals the facts need about 560 px and a line has 344.
- *Not taken*: leaving out the total (the sum). It would bring 15 of 18 seeded rows
  to two lines at 390 instead of 12, and none of the large ones. The total leads the
  totals by an owner round (DESIGN.md, the run totals), so it is Q2.
- The rows inside a group are the same component and change alike.

**R5. Unassigned runs are run rows below 1024.** The lane renders `RunListRow` with
the milestone control in the row's `actions` part, last on the second line; it wraps
like the rest. From 1024 up the table stays.

- *Gains*: the control is on the screen; the row reads as it does on Test runs; no
  sideways scroll (R-U6).
- *Loses*: height. A row is 66 to 109 px where the table's is 57, because the control
  needs 44 px of its own for a finger. Where the totals fill the third line the control
  takes a fourth: R4's three lines are the row's without a control. "1 / 3 failing"
  becomes the totals.
- *A tap on the row opens the run; a tap on the control never does*, and the same holds
  for Enter and Space: `RunListRow` is a tab stop and its host reads the keys. The control's
  whole hit area lies inside its own row, so a tap near its edge cannot open the
  neighbour.
- *The control keeps its words* ("Unassigned"): they are the assigned state's, and an
  icon alone would be a new form of the control.
- *The table at 1024 and up* is a hand table outside the law's row files. It fits its
  page and nothing in the finding names it: returned.

## Returned

| Item | Where |
|---|---|
| The one-row head on Projects, Storage, Milestones, Dashboards manage and the default board | a follow-up, `extend-one-row-page-head`: `oneRow` per page, once the owner rules on them |
| Load more in Unassigned runs asks for the first page again (`fetchUnassignedRuns` takes no cursor) | the next micro, after this change: it touches two files and needs a failed-page state |
| The report's Group by and Sort | stays, by the owner's ruling |
| UX12's compare chips at 0 and the empty matrix, sent here by `fix-false-facts` | a compare change: another surface, and a ruled layout |
| The Unassigned hint, four lines on a phone | a words item |
| The two sort triggers' glyphs differ (Test runs: an arrow; Defects: an arrow and a caret) | `refine-control-look` |
| The Unassigned table at 1024 and up | `refine-shell-and-tables` |

## Zone

| File | Change |
|---|---|
| `web/src/components/ui/TorPageHeader.vue` | R1 |
| `web/src/views/TestRunsView.vue` | R1's `oneRow`, R2, R3 |
| `web/src/components/TestRunTable.vue` | the Sort control leaves it |
| `web/src/components/runs/RunSortMenu.vue` | new file, the same control moved |
| `web/src/views/CasesView.vue` | R2 |
| `web/src/components/runs/RunListRow.vue` | R4, the `actions` part |
| `web/src/components/milestones/UnassignedRunsLane.vue` | R5 |
| `DESIGN.md` ("Page anatomy", the List), `web/styleguide/TorPageHeader.md` and its section in `views/styleguide/sections/` | R1, R2 |
| `web/tests/journey/phone-lists.e2e.ts` | new: the cells and the pair |
| Re-pins, by a search for the old forms: `ds-runs-narrow.e2e.ts`, `listsScrollTables.spec.ts`, `torPageHeader.spec.ts`, `milestones.spec.ts`, `caseShellParity.spec.ts` | the actions' place, the sort's home, the taller row, the lane's rows |

Not touched: `RegistryLane.vue`, `DefectsView.vue`, `TorFilterBar.vue`,
`TorGroupLevels.vue`, `TorListRow.vue`, `TestRunReportView.vue`. No page under
`docs-site/` names the Sort row or the Unassigned table.

**In flight.** `fix-attachment-viewer-ux` and `improve-web-performance` share no file
with this zone, so it need not wait for either. `add-page-titles` adds one sentence to
`DESIGN.md` in another section; the later of the two rebases it.

**The small class (A20): no.** Seven product files, three docs, one new journey and
five re-pinned files make 16, over the ten. No migration, route, field, permission or
new control. R5 alone would fit.

## Acceptance

Widths 390 and 360 unless named; touch on. Each pin is seen red on the base or under
its mutant.

| Pin | Reds when |
|---|---|
| P1. Test runs: the actions' box overlaps the title's line, right edge on the header's; the h1 whole; the count under both | `oneRow` leaves Test runs or its rule leaves the primitive |
| P2. The styleguide's `oneRow` header with three buttons at 390: the actions under the title, right-aligned, nothing past the page; a title longer than the page: the h1 whole or with an ellipsis, never pushed out | the actions may not wrap; the title may not shrink |
| P3. Test runs' head at 1024 and 1440 measures as on the base; Projects, Storage and Milestones measure as on the base at 390 too | the rule loses its tier; `oneRow` is on by default |
| P4. The count line changing its text while the list loads moves neither the title nor the actions | the count shares the title's block |
| P5. The first row's top at 390 and 360: Test runs at most 250, Test cases at most 260, Defects at most 270 | Sort keeps a row; Group by does |
| P6. In the row, in DOM order and by x: Sort, Group by, the quick filters; one line; Tab follows it; at 1440 the row holds no Sort | CSS alone orders it; the tier is dropped |
| P7. With two saved quick filters and three levels: one line, the last part reachable by scroll, a fade on the side that holds more, none when it fits; at 800 with a mouse a wheel over the row scrolls it, then the page | the row wraps; the fade is unconditional; the wheel is not wired |
| P8. Sort's menu opens whole inside the page from the scrolled row, a pick writes `order`, focus returns to the trigger | the menu is clipped by the scroller |
| P9. Sort stands while the first read is held back, on an empty list and under a refused filter; it is absent under a grouping | Sort mounts with the table; it ignores the grouping |
| P10. Test cases: Clear stays in view while the row scrolls; the Group by picker opens whole | Clear scrolls away |
| P11. No run row over three lines, on the seed and with 4,000 results staged; the rate on its totals' line; the title at or above its minimum; no gap for a run without chips | the chips and totals are one block again; the pair splits; the empty chips part keeps its place |
| P12. A grouped list's run rows obey P11 | the change sits in the table alone |
| P13. Unassigned at 390, 360 and 820: nothing scrolls sideways, every row's control is inside the page; at 1024 the table | the table returns; the tier is dropped |
| P14. The control: 44 by 44 by the `elementFromPoint` walk, inside its own row; a tap opens the picker and the address stays; a tap on the row opens the run; Enter on the control opens the picker and the address stays; Enter and Space on the focused row open the run | the control's press or key reaches the row; the hit area crosses the hairline; the row reads no keys |
| P15. Assigning a run takes its row away and lowers the tab's count; the control is not part of the row's name | the row's key is its place; the control joins the name |

P1 to P3, P5, P7, P8, P10, P11, P13 and P14 are journey cells: they need layout. axe
reads zero on Test runs, Test cases and Unassigned at 390, both themes. The controls
of the new row (Sort, "+", a level's pick and remove, the quick filters) are measured
by the same walk; `ds-runs-floors.e2e.ts` and `ds-cases-grouping.e2e.ts` hold them
today and stay green unedited.

## The evidence pair

The full form of A18: controls and layout move. `phone-lists.e2e.ts` is the one
recipe, run unchanged on a build of the base and of the tip, each shot taken BEFORE
its assertion. *Why a new file*: the pair spans three surfaces and one primitive, and
three files with the same measure would drift.

| State | Widths | Theme |
|---|---|---|
| Test runs: plain, two levels, empty, refused, 4,000 results | 390; 360 and 820 for the first two | light; dark at 390 |
| Test cases: flat, by package, a quick filter on | 390, 360; 820 for the first | light; dark at 390 |
| Defects: the list (it must not differ) | 390 | light |
| Unassigned runs: the list, the picker open | 390, 820; 1024 (it must not differ) | light; dark at 390 |
| Milestones, Projects, Storage: the head (it must not differ) | 390 | light |
| Test runs, Test cases, Milestones at 1440 (they must not differ) | 1440 | light |

Each side's log names its commit and every shot's sha256, with the measured tops
beside them. Phone baselines that show a List's head will differ; the landing reads
each and retakes those that red.

## Questions for the review

None blocks the implementation.

- **Q1, for the owner** (the master ruled on 2026-12-26 that the shared row stands; the
  owner may overrule). The shared row brings the first test run to 242 px; the
  review aimed for 200. "View" beside the field reaches 186 and hides a single
  condition behind "+1". Keep the shared row? Recommended: yes.
- **Q2, for the owner.** May the total leave the run row on a phone (R4)? Recommended:
  not now. The total stays in this change (the master's ruling, 2026-12-26).
