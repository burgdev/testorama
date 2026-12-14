# Design: fix-defects-tab-390-no-detail

## 0. What was measured, and what binds

On the tip (`d048ecb4`, the record in the proposal): the input lands on
the row's open verb and the pick REGISTERS (the band, `aria-selected`),
and below the wide tier nothing paints, in both themes, for both row
kinds, on a tap, a click and Enter; at 1440 the right plane opens. The
console and the network are silent: no request is missing, no error is
thrown. A POSTURE is absent, not a fetch. Five more facts bind: the
entry auto-pick bands the first row at every tier (with no detail below
wide); browser Back after a tap leaves the report; the test detail's own
Defects tab works at 390; no journey reads the tab's rows; the wide
auto-pick is read by `report.e2e.ts`'s honest-back ladder and stays.

## 1. The cause, and since when

`TestRunReportView.vue` holds the report's ONE detail location in two
hosts. `<section v-if="wide" class="rp-right">` carries three states:
the attachment preview, the defect detail (`run-defect-detail`: the
run-scoped tests list above `DefectView`) and the test's detail. The
`<TorSheet v-else>` below wide carries the test's detail
(`ReportDetailBody`) and the run summary alone. `onPickDefectRow` writes
two refs; below wide no reader of them is mounted, and `sheetOpen` reads
the test selection and the summary flag only. `git log -S`: the plane
became wide-only in `c1ead7b4` (2026-11-14, the compact posture); the
defect detail was born on it in `67f66bd7` (2026-11-19,
`fix-defect-surfaces-2`, task 4: "the full DefectView detail with the
run-scoped tests list"). Never a below-wide posture: three weeks.

## 2. The ruling: the sheet, where the test details are

THE LAW READ: `design-system`, "The Workspace right pane is a sheet
below 1024, never a stack" (the report is that archetype's master; "A
fresh selection SHALL open the sheet"); `web-ui-shell`, "the run's
Defects tab SHALL mirror the main defects view"; `web-ui-defects`,
"selecting a defect shows all tests with that defect in this run in the
right plane. Each row keeps an open-the-defect-page affordance"; the
owner (2026-11-19): "Defect details needs to be at the same location
the test details are". Below 1024 the test details ARE the sheet.

RULING: a product fix in the report. Below 1024 a picked row opens the
detail SHEET; the pick becomes URL state at every tier (design 3). Not
a route to the registry's page (the detail stays in the run's lens, with
the tests of this run; the page stays one verb away through the detail's
own open-standalone); not a stacked pane (the law forbids it).

THE SHEET is the registry's own detail sheet (`DefectsView.vue` below
1024: the oracle), mounted by the report's existing `TorSheet`:
`route-bound` (L19); `back-name="Defects"`; NO title (M11, the
primitive's own doc: the defect sheet withholds it, the detail's h2 is
the one title); `label="Defect details"`; in `#actions` the pick's
pager cluster with the registry's testids (`defect-pager-pos`,
`defect-prev`, `defect-next`, `defect-standalone`), each a 44px hit at
the touch tier; in the body the wide plane's own block, `DefectView`
with `sheet` set (its bar drops, full size reduces away). ONE sheet
host, the wide plane's precedence: an open test, then the pick, then
the summary. Whether the block is lifted or repeated is the
implementer's; both hosts render the same testids. The list stays
mounted under the overlay.

KEYBOARD AND COPY. The row's open verb and Enter open it (the lane's
contract, unchanged). Escape, the Back row and the backdrop close
through the URL (the primitive's law); focus returns to the opener (the
report's sheet law). ← and → step the pick among the tab's listed rows,
replacing, with the registry's guard (`onRightKeydown`: never in a
field or a tab strip). The TEST sheet's Back row reads "Defects" when
the hash carries a pick (it lands there), else "Tests" (the owner:
"Name where back goes"). Sentence case, no em dash.

## 3. The URL law of the pick

The grammar (`lib/reportHash.ts`): `&`-joined segments; `pick=<id>`
carries the row's WIRE id (a defect's `dfc_…`, a suggestion's
`sug_…`), escaped like the rid. The kind-neutral name is the code's own
noun ("the pick", `onPickDefectRow`). Canonical order: rid, tab, pick,
summary. A pick write carries `tab=defects` and drops `summary` (a pick
takes the run-summary sheet over, as a selection does). A pick segment
with no tab segment reads on the Defects tab; a hand-made pick without
it, or beside `summary`, folds on arrival by a replace (the selection's
fold's mirror). Undecodable: absent.

| The write | Push or replace | The pick |
|---|---|---|
| a pick, no test open | push | written |
| a pick while a test is open | replace | written beside the rid |
| a step (the pager, ← →) | replace | replaced |
| the picked row itself changed (a confirm's fresh defect, a merge's survivor) | replace | replaced |
| a dismissal (the sheet's paths, the pane's close, the Overview verb at wide, the header back's pop) | replace | dropped |
| the hand-off | replace | replaced, or dropped when no row remains (the hash's other segments kept, under any tab) |
| a selection (open, step, dismiss) and the fold | the selection's own law | KEPT |
| a tab click | push | KEPT (over a shown pick, wide-only: below wide the pick's sheet inerts the strip); under another tab the pick stands UNSHOWN: no sheet below 1024, the plane back to its own payload at wide (a test, the overview, the Attachments tab's preview), its detail back with the tab |
| the summary push (the Overview verb below wide) | push | over a shown pick it never fires (the sheet's inert set); over an unshown pick the head is live, it fires, and the pick is dropped: Overview ends the pick at every tier |

Only a dismissal or a hand-off drops it (the Overview verb ends the
pick wherever it fires: the dismissal's replace at wide, the summary
sheet's own push below wide); nothing else is the end of a pick. A pick
under an open test replaces because a push there would
leave Back popping to an identical view.

THE READER: the route watcher writes the pick into the two refs by the
row's kind, once the tab's rows name it (a deep link opens when the rows
land, after the hand-off check). The header back's ladder reads the pick
the Defects tab SHOWS: the wide auto-pick as today (cleared, no write)
and the URL pick of EITHER kind (replaced away; today it reads
`selectedDefectId` alone); an unshown pick is no rung — under another
tab the button reads the runs list (`web-ui-shell`: "an OPEN tab-local
selection").

## 4. State: the auto-pick, the band, the hand-off

The URL's pick is the truth; the refs are its image, plus the wide
tier's auto-pick. THE AUTO-PICK IS THE WIDE PANE'S OWN: when the tab's
rows land with no pick in the URL and the report is at the wide tier,
the first row of the unified list is the pane's content (view state:
no URL write, no entry), as today. Below wide nothing is picked by
default: an unbanded list, no sheet unasked (a tab that opened straight
into a full-screen sheet would bury the list the reader asked for).
THE BAND: below wide the URL's pick alone; at wide the pick or the
auto-pick. A FLIP: a URL pick opens the sheet on arrival below wide and
the pane on arrival at wide, on the Defects tab (under another tab it
stays unshown at both; the tier-flip law of
`reportDetailSheet.spec.ts`); leaving wide drops the auto-pick.
THE HAND-OFF, over BOTH feeds: a pick whose row left the tab's feeds
when they land (the defect feed after its filter; the queue feed after
a confirm or a dismiss) hands itself by a replace to the first row of
the unified list, or clears by a replace. A picked suggestion the queue
feed still lists STAYS picked when the defect feed re-lands (the
measured jump, closed).

## 5. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| 1 | journey, 390 touch, both themes | a defect row and a queue row tapped: the sheet ("Defect details", Back "Defects") over the mounted list, `run-defect-tests` naming the test, `defect-view` with the row's title, `#tab=defects&pick=<id>`; Back to the list where it was; Forward re-opens | the payload not mounted below wide (the tip's shape) |
| 2 | journey | Enter on the open verb opens; Escape closes; focus on that verb | the sheet closed to the URL with no focus return |
| 3 | journey | `#tab=defects` at 390 opens unbanded, no sheet | the auto-pick kept below wide (the band) |
| 4 | journey | a test of the list: the sheet shows the test on `#<rid>&tab=defects&pick=<id>`, Back "Defects"; Back returns to the pick's sheet, a second Back to the list | the selection write dropping the pick |
| 5 | unit, compact and narrow | the pick opens the sheet with the payload; wide opens the pane and pushes | the tier branch dropped (either side) |
| 6 | unit | the writers' table, each row, and the unshown pick's cells (history lengths read): the tab click keeps the pick under another tab and nothing opens below 1024; the Overview push there drops it; a shown pick's summary row reads the sheet's open, `#app` inert (jsdom does not honour `inert` for a dispatched click) | a push for a replace, a drop for a keep, a keep for a drop (the Overview push over an unshown pick), the tab gate dropped |
| 7 | unit | `parseReportHash`: `pick` parsed, the order, no tab segment, undecodable | the segment unparsed |
| 8 | unit | the hand-off both ways; the picked suggestion survives a refetch; a deep link to a suggestion stays picked through the defect feed's landing first | the defect-rows-alone check (the tip); the hand-off run before the pick's own feed lands |
| 9 | unit | the auto-pick at wide only; the flips | the auto-pick firing at compact |
| 10 | standing | `reportBackNavigation.spec.ts`'s drill-down re-pinned (`&pick=dfx1`); `report.e2e.ts`'s ladder and `reportDetailSheet.spec.ts` green, unedited | a stale string |
| 11 | UI pairs | before and after, both themes, 1440, 820, 390 | none (evidence) |

A9: the mutants run on the shared caches, each restored. A4: the
mechanics are the implementer's; six hazards. (1) The journey's run is
ITS OWN: a testrun with two failed results of distinct messages (no
seeded failure's shape) through the public API (two suggestions), one
confirmed (one defect row beside one queue row), hidden at the end;
never a seeded run, whose badges other journeys count. (2) Both themes
by the H1 recipe (`ds-defects-floors.e2e.ts`). (3) jsdom mounts the
tiers by stubbed MediaQueryLists (`reportDetailSheet.spec.ts`). (4) The
suggestion kind needs its row before its view: the reader waits for the
rows. (5) The 44px floors of the cluster and the tests list are
measured with `elementFromPoint`, never read off a style. (6) The two
feeds land apart (`fireTabData` fires both, independently): until a
deep-linked pick's OWN feed has landed its row is not "left" — the
hand-off judges a departure only from feeds that have landed.

## 6. Zones and the landing order

Z1 `web/src/views/TestRunReportView.vue`; Z2 `web/src/lib/reportHash.ts`;
Z3 `web/tests/reportDefectsSheet.spec.ts` (new); Z4
`web/tests/journey/report-defects-sheet.e2e.ts` (new); Z5
`web/tests/reportBackNavigation.spec.ts` (three strings; and only where
an assertion names the old law: `reportDefectsPicker.spec.ts`). NOT
touched: `RegistryLane.vue`, `RegistryRow.vue`, `DefectView.vue`,
`ui/TorSheet.vue`, `ComposedResultDetail.vue`, `ResultDefectsTab.vue`,
tokens, `STYLEGUIDE.md`, `helpers.ts`, the seeds. No change sat open at
`d048ecb4`; three spec lanes were dispatched with this one: Z1 is the
tree's hottest file. ORDER: a P2 live on the phone for three weeks.

## 7. Not taken (with the why), and found on the way

NOT TAKEN. (a) A below-wide-only URL law: one gesture, two URLs by
viewport; a window narrowed across 1024 with a view-state pick falls
back into today's hole; the desktop could still not share or reload a
pick; the registry this tab mirrors pushes at every tier. (b) A
view-state sheet (`view-state` on `TorSheet`): L19. (c) The registry's
page as the row's destination: the owner's ruling and the tab's lens.
(d) The wide pane's arrows and Escape joining this change: not the
finding, and the pane's contract is its own.
FOUND ON THE WAY, RETURNED: the Attachments tab's preview is the same
class (1440 opens, 820 and 390 open nothing; 18 of 18 inputs): this
design's shape fits it (`pick=` is kind-neutral), as its own change;
the wide pane's defect pager titles promise ← and → and its close verb
Esc, and neither key acts in the report's pane (measured at 1440); the
retired picker's two scenarios, replaced here by the landed behaviour,
disagreed with the product for three weeks: the master's ruling if the
old law was meant to outlive the picker.

## 8. The review tiers, and the risks

Spec: opus, round 1 (A6; re-checks on sonnet). Code: sonnet (product
code), by mutation (A9). UI: opus (a new sheet surface): the pairs,
both themes, 1440, 820 and 390, the entry state, a picked defect, a
picked suggestion, a test of the list (A10, in parallel).
RISKS. The URL law moves at the wide tier too: a pick adds one entry
(Back from a test opened in the pick's list lands on the pick, then the
list); the standing pins' three strings; a share link cut before this
change keeps its meaning (no segment is renamed). Z1 is shared by every
report change in flight. jsdom cannot draw the drawer: the sheet's real
geometry is the journey's and the UI review's.
