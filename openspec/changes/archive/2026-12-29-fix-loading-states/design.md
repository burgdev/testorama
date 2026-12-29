# Design: fix-loading-states

Basis: DESIGN.md "Page anatomy" (the state ladder), STYLEGUIDE "Patterns" (the page
state ladder), "The copy laws" and "Motion", hard rule 7 (the id display law), and the
requirement "The report surfaces show shape-matched loading skeletons" of
`web-ui-reports`.

Allure parity (hard rule 6): the vendored report is a finished file and reads nothing
late. Its settled screens do not move here.

The owner's rulings that stand: the report's tree appears once, whole ("I would prefer
to show it when fully loaded"); no placeholder above the hierarchy selector; the test
detail's placeholder has the detail's shape.

## The measured state

`main` `e5f32288`, the seeded journey world and the 600 result run, Chromium, 1440 and
390 (touch emulated), light, and six views in dark. Two passes: every read held 1.5 s to
shoot each step, and every read held 300 ms with the page read each frame.

### Every loading state, and whether it is true

| Surface | Form today | True? | What a phone shows |
|---|---|---|---|
| Test runs | head without a count, table placeholder | yes, the wrong shape | six columns for a list of rows; the list lands 26 px lower |
| Test cases | "0 test cases", five zero pills, table placeholder | no | the same |
| Test cases, right pane | an empty ring, "No cases in this window yet.", "Nothing to show yet." | no | behind Overview |
| Defects | the table placeholder alone | no head, no filter | the same; the first row lands 217 px lower |
| Milestones | "0 milestones", "0" on the tab, table placeholder | no | the same |
| Projects | "0 projects", table placeholder | no | the same |
| Manage dashboards | "0 dashboards", table placeholder | no | the same |
| Space | no count, table placeholder; then a counter bar that sums the runs read so far | the bar, no | the same |
| Test case page | table placeholder | the wrong shape | nothing names the page but the trail |
| Test case, defect line | "Loading links…", the verb waits | yes | the same |
| Report, left | short id as the title and again under it, five zero pills, tree placeholder | the pills, no | the same |
| Report, trail | `run_01MAV2…` | a raw id | `run_01MAV...` |
| Report, right | "Loading run overview…" on an empty pane | yes | behind Overview |
| Report, failed tests | "Loading the failed tests…", then three rows | yes | the tree moves down 112 px, then 152 |
| Report, a test by its address | "resolving result…", then the detail's placeholder | yes, two forms | in the sheet |
| Report, Meta, Defects, Attachments, flat list, tree, test detail | row and detail placeholders | yes, the right shape | the same |
| Defect | "0 defects" in the pager, "loading defect…" on an empty pane | the pager, no | one grey line on a white screen |
| Defect, Overview | three loading lines | yes | the same |
| Run comparison | "Changed 0", "All 0", raw ids, one centred line | no | the line in the middle of an empty screen |
| Defect comparison | "Only matches 0", "Failed 0", "Broken 0", "gathering the case runs…" | no | the same; the dot measures 0 by 18 px |
| A board | "Opening…", "Loading dashboard…", "Loading widgets…", one after the other | yes, three forms | three sentences in three places |
| Settings | "No projects yet" in the project select | no | the same, 0.2 s at 300 ms a read |
| Storage | table placeholder | yes | six columns for rows |
| Two policy forms, the metric panel, the description | table placeholder | the wrong shape | the same |
| A deep link while the project list is read | "Opening…" | yes | the same |
| Preferences, the other Settings sections, Milestones' panels | one line, "Loading tokens…" | yes | the same |

### What moves

The sum of layout shifts, 300 ms a read:

| View | 390 | 1440 |
|---|---|---|
| Defect | 0.329 | 0.052 |
| Report on a test | 0.249 | 0.034 |
| Report | 0.239 | 0.088 |
| Run comparison | 0.147 | 0.045 |
| Settings | 0.121 | 0.017 |
| every other view | 0.026 or less | 0.009 or less |

A placeholder that is replaced does not count as a shift: Defects reads 0.000 with its
217 px. So the pins below measure positions, and the sum is a second reading.

### What can be seen

`--color-border-subtle`, the blocks' fill today, against the pane, at rest and at the
shimmer's dim end (0.55 opacity). `--color-border-default` is the fill of R4.

| Pair | Light | Dark |
|---|---|---|
| `--color-border-subtle` on `--color-bg-primary` | 1.16, 1.08 | 1.47, 1.22 |
| `--color-border-default` on `--color-bg-primary` | 1.40, 1.20 | 1.93, 1.39 |
| `--color-border-default` on `--color-bg-canvas` | 1.26, 1.13 | 2.05, 1.42 |
| `--color-text-muted` (a loading line) on `--color-bg-primary` | 5.75 | 7.72 |
| `--color-text-muted` on `--color-bg-canvas` | 5.19 | 8.22 |

No font, weight or size changes: a loading line is `--tor-text-sm` in the app's text face.
A block owes no 3:1. WCAG 1.4.11 asks it of what identifies a user interface component or its
state, and of graphics needed to understand the content; a placeholder takes no input and
stands for content that is not there yet. (The clause's exception for inactive components is
not the ground: it is no component. It is the ground for a waiting pill.) The state is also in
words for assistive technology (R3). The fill was tried on the live page in both themes: the
blocks can be seen, and stay quieter than the text around them.

### The tree that opens closed

`TestRunReportView` hands the tree `initialExpansion` from `hasFailures`, which is false
until the run's own read has answered. `ResultsTreeSidebar` reads it once, when the
root level lands. On the 600 result run, five loads each:

| Held back 600 ms | Height of the tree |
|---|---|
| the run's read | 152 px, five times: level 1 only |
| the tree's reads | 7,388 px, five times: open to the first failure |
| nothing, three probes side by side | 152 three times, 7,388 twice |
| the run's read, with R7's cure in the served script | 7,388 px, five times |

The state does not heal: the initial expansion runs once. This is the red
`the arrival` of `web-performance.e2e.ts` (10 of 60 loads on `main`).

## Rulings

**R1. Nothing is said before it is read.** Until a read has answered once, no count, no
pill, no chip, no pager and no sentence states what it holds: no "0", no "none", no "No
… yet". The place stays, empty of a claim (R2, R4). A failed first read is the error
state's, never a zero. A number that sums several reads waits for all of them, as the
space's header already does: its counter bar shows when no member is unread or failed. The
space's roll-up by verdict stays: it counts projects as they are read, a landed ruling.
A second read of the same thing keeps what stands. *This ruling includes* the views the
review did not name (Milestones, Projects, Manage dashboards, Space, Settings, both
comparisons, the defect's pager): one law, one class (A16).

**R2. The head is there from the first frame.** Title, verbs and filter bar are drawn before
the list answers, so a reader can filter at once. Defects mounts its lane with its head and
puts the placeholder, and the error state of a failed first read, where the rows go. The
lane then mounts before the page's first load: Custom patterns' early read (`readPatterns`,
`takePatternsRead`) starts before the lane mounts, or it is asked twice. The count line is
held by one block of its own height: `TorPageHeader` and `TorPaneHeader` take a `counting`
flag, so the content under them does not move when the number lands. When the first read
FAILS the line stays held, empty (`unread`, the word `TorStatusCount` uses), so the error
state lands where the rows go and nothing above it moves. Manage dashboards sits under the
dashboard tab strip, which holds the height of its tabs while the boards are unread
(`DashboardTabs`: a reserved box, nothing painted). The board count is not known before
its read: a project with no boards settles its strip shorter than the reserved box, so its
page moves up 6 px at 1440 and 19 px at 390 (a coarse pointer) when the read answers — the
ruling's known price; the alternative, keeping the height after settling, would change every
boardless project's settled screen. *Not taken*: leaving
the line out, as Test runs does today. It costs the 26 px.

**R3. A placeholder has the shape of what comes.** `TorSkeleton` gets `shape`:

| Shape | Draws | For |
|---|---|---|
| `table` (the default) | today's six columns at 1024 and up; the `rows` form below, by CSS alone | the full-page Lists |
| `rows` | a round mark, a long line over a short one, at the list row's height | Test cases, Defects, the pairs of a comparison |
| `detail` | a title, a line of facts, three sections of lines | the test case page, a defect, the run overview |
| `lines` | text lines | the description, a policy form, the metric panel |
| `board` | a title and four cards | a dashboard |
| `cards` | a grid of card frames in the cards' columns, three bars each | the Projects cards from 1024 up |

A placeholder is still hidden from assistive technology; how many rows it draws is its
host's constant, eight by default, so it states no number; beside it stands the hidden word
"Loading…" and the region says `aria-busy`. It is no live region: it announces nothing by
itself. The report's own three placeholders (tree, row, detail) have the right shape and
keep their markup. *Not taken*: one placeholder drawn from each page's real markup; six
shapes cover every surface of the table.

**R4. A placeholder can be seen, and one class owns it.** `.tor-shimmer` in `base.css`
carries the fill `--color-border-default` with the loop. The private copies of the loop in
`TestRunReportView`, `ResultsTreeSidebar` and `ComposedResultDetail` wear the class instead
(lot 2), and `TorSkeleton`'s blocks, `EntityCard`'s bars and the styleguide's `FixtureCard`
lose their own fill (lot 1): a scoped fill beats the class. U3's scan finds two wearers more
with a fill of their own, outside lot 1's list: `report/RunAttention.vue`'s and
`late/HeldRows.vue`'s blocks lose it too (1a), so the report's held failed tests and its Defects
lane grow darker: the UI review reads them. `BoardBareHeader`'s live dot
borrows the loop by name, not the class, and keeps its colour. No new token. A status pill
that waits keeps its hue and its icon, dims as a disabled pill does today, and has a short
block for its number; its name reads "Failed, loading".

**R5. A run is named by its name or its short id.** `RunSwitcher` and the comparison's trail
fall back to `shortId`: `RUN-` and seven characters, the full id in a title. It amends "One
shell, one trail", which leaves the raw id after a failed read. The switcher's status dot
waits for the run: a grey or violet dot is a verdict nobody read. One component serves the
report's trail and both selectors of a comparison.

**R6. A part waits for its own read only.** The run overview is drawn as soon as its host
knows the run; the trend's card alone waits for the trend. On a phone the failed tests hold
the height of the rows that will come: as many as the run's own counts say, three at most,
each of two lines (a test without an error line is one line shorter). A test opened by its
address shows the detail's placeholder from the first frame; the words "resolving result…"
go. The defect shows the `detail` shape. Its three loading lines on the Overview tab stay
lines: the requirement "The defect Overview says none only after the answer" says so, and
each is one sentence in a short section.

**R7. The tree decides from its own counts.** The report always asks for the first failure.
The tree's root groups carry their failed and broken counts, and without one the walk
already stops at level 1, so nothing else changes. Lot 0 carries it out of this change. *Not
taken*: holding the tree until the run has answered. It makes every reader wait for the
slower of two reads. This is no new behaviour: "Tree initial expansion" already asks for it,
and gains the sentence that no order of answers changes it.

**R8. One loading line.** Where a part is too small for a shape it shows one line: a verb
and its object in sentence case, with the ellipsis character, muted, `aria-busy`: "Loading
the run timeline…". It draws no live dot: the dot says live, and a part that waits is not
live (the master's ruling; seven lines wear one today). Of the 29 lines written in lower
case in a template's text today the sweep takes 26, and with them the words three buttons
and notes choose in code (`ChangeList`, `IssueComposer`, `TestRunCompareView`). Three go
with their placeholder ("loading defect…", "resolving result…" on the report, "pairing the
two runs…").

**R9. What stays as it is.** "Opening…" on a deep link (`ProjectSpaceRedirect`,
`ProjectHomeRedirect`, `AppLanding`): the page to come is not known yet, and the word is
true. "Loading links…" on the test case page. The one-line notes of Preferences and
Settings. "loading 25 of 60" inside a count line while a list walks its pages. No delay
before a placeholder and no fade after it: "Motion system" keeps initial renders still, and
a placeholder that holds its place does not flicker into a jump. The review's "the existing
fade" yields to it.

## The purpose of the motion

The shimmer says one thing: this place is waiting, the page is not stuck. It is opacity
only, 1600 ms a cycle, from the shared class. Under reduced motion the blocks stand still
(read on the live page: no animation runs), and the shape with the hidden word carries the
state. Nothing else moves when a page loads.

## What a cell pins

Journey cells (J) live in `loading-states.e2e.ts`: each holds the named reads, reads the
page, then releases them. Unit cells (U) live beside their component's spec. Every mutant
is run once and seen red.

| Lot | Cell | Asserts | Mutant that reds it |
|---|---|---|---|
| 0 | J1 | the run's read held: the tree opens to the first failure; the same with the tree's reads held | the mode from `hasFailures` again (red at the base) |
| 0 | U1 | a run without failures: level 1 only | the walk opening the first group further |
| 1 | J2 | each list with its first read held, 390 and 1440: title, verbs and filter are there; no "0", no "No … yet", no pill with a number in its text, name or title; Defects' first reads answered 500: the same head over the error state | one per view: the count passed while loading; Defects' placeholder, then its error state, in place of its lane |
| 1 | J3 | the first row stands within 2 px of the placeholder's first row, on Test runs, Test cases, Defects (a project without Custom patterns), Milestones and Projects; on Manage dashboards the first group's heading does | the `counting` block dropped |
| 1 | J4 | the run's detail held, then answered 500: no text and no accessible name in the shell or a selector holds a full run id; the switcher has no dot | the raw fallback; the dot on "unknown" |
| 1 | J5 | one member of a space held: no counter bar, and the roll-up counts it in no row; released: the whole sum | the bar on the partial sum |
| 1 | J6 | the project list held: Settings says "No projects yet" neither in the select nor in the guidance; an empty list: both do; the space list held: no "No spaces visible" | the placeholder text by length alone |
| 1 | U2 | the six shapes; eight rows whatever total the host holds; `table` in rows below 1024; blocks hidden, the word there, `aria-busy` | a shape's branch dropped; the rows taken from a total; the word inside the hidden block |
| 1 | U3 | source scan: `.tor-shimmer` carries the fill, no wearer sets its own, and `base.css` stills it under reduced motion | the old token; one private fill back; the class left out of the reduce block |
| 1 | U4 | `TorStatusCount` without a number: icon, block, name "Failed, loading"; with 0: "0" | the missing number read as 0 |
| 2 | J7 | the trend held: the overview's title, verdict and totals stand, its card waits | the whole view gated on the trend |
| 2 | J8 | 390, the failed tests held, the run answered: the tree's place does not move when they land (2 px) | the one-line note back |
| 2 | J9 | a defect held: the detail shape, no "0 defects", no sentence | the pager's zero; the sentence back |
| 2 | J10 | the report's first read held: the pills hold no number, a test by its address never shows "resolving" | `resultsTotal` before its read; the note back |
| 3 | J11 | both comparisons held: no chip with a number, the pairs' rows shape | the counts of an empty delta |
| 3 | J12 | from the dashboards' address to a held board: the placeholder's cards at every step, no sentence | one of the three sentences back |
| 3 | U5 | source scan: no loading line in a template starts in lower case (the walk's progress named) or draws a live dot | one line lowered; one dot back |

Standing cells that must stay green unchanged: P1-5 of `ds-runs-narrow.e2e.ts` (no count
line before the first load: the held block has a name of its own), the title cell of
`testcase-page.e2e.ts`, `page-titles.e2e.ts`, `treeRoving`, `liveTreeMerge`.

Pins that move, by name: "Loading run overview…" in `runOverviewTrend.spec.ts`; "Opening…"
in `dashboardShellRoutes.spec.ts` (two) and in `false-facts.e2e.ts` (one), to the board's
placeholder; the three loading lines in `defectsDetailTabs.spec.ts`, by their capital; the two
raw id cells of `oneShell.spec.ts` ("the badrun case", "the compare trail degrades"), to the
short id. "Loading the failed tests" in `runAttention.spec.ts` stays: the words are kept for assistive technology.
The defect Overview's cell in `false-facts.e2e.ts` looks for "loading" by its case and moves too.
THREE PINS GO SILENT, not red, and are rewritten in the lot that moves their words: "not … loading
the run timeline" in that cell, "not … loading runs" in `refreshStates.spec.ts`, and `/loading the/`
at none in `ds-defects-look.e2e.ts` (lot 3). `run-view.e2e.ts` still waits on "Loading the failed tests" at none: those words stay.

## Evidence (A18, the full form)

The pair is the lane's, by the committed recipe: `loading-states.e2e.ts` shoots each
state before it asserts, at 390 and 1440 in both themes, the before at the lot's base. By
lot: 0, in its own change; 1, each list, the test case page, Settings, the trail; 2, the overview,
the failed tests, the defect, a test by its address; 3, both comparisons and the board. One
reduced-motion shot per shape. Axe runs on every state of the after side. 1a moves two classes of
loading pixels beyond its lists: the report's held failed tests and Defects lane (their blocks'
fill) and every default-shape host below 1024 (the rows form): its UI review reads one held shot
of each class at the tip, in both themes.

This spec's own shots show today's state: 304 files at `e5f32288`, sums in
`before-shots.sha256` (two of them, `proto-skel-*`, show R4's fill), under
`/home/tobias/.tmp-ci/loadingstates-spec-logs/`.

Baselines: the key views are shot settled and must not move. The styleguide's `TorSkeleton`
section and the two headers' sections gain a form each.

## Zone

| Lot | File | What | Shared with |
|---|---|---|---|
| 0 | `views/TestRunReportView.vue` | R7, one binding | `improve-web-performance` lot 2, `fix-touch-floors` lot 2 |
| 1 | `styles/base.css` | R4 | `refine-control-look`, `fix-touch-floors` lot 1 |
| 1 | `App.vue` | R5, the comparison's trail | the same two |
| 1 | `ui/TorPageHeader.vue`, `defects/RegistryLane.vue` | R2; one line of R8 | `fix-touch-floors` lot 1 |
| 1 | `ui/TorSkeleton.vue`, `ui/TorPaneHeader.vue`, `ui/TorStatusCount.vue`, `case/CaseOverview.vue` | R1 to R4 | none |
| 1a | `report/RunAttention.vue`, `late/HeldRows.vue` | R4: their blocks take the class's fill (U3's scan) | `improve-web-performance` lot 2 (landed) |
| 1a | `dashboards/DashboardTabs.vue` | R2: the strip's height held while the boards are unread | none |
| 1 | `report/RunSwitcher.vue`, `entity/EntityCard.vue` | R5; R4 | `fix-touch-floors` lot 2 |
| 1 | views: `TestRunsView`, `CasesView`, `DefectsView`, `MilestonesView`, `DashboardView`, `DashboardsManage`, `SpaceView`, `CaseDetailView`, `SettingsView` | R1, R2, R3 | `CaseDetailView`: `improve-web-performance` lot 2, `fix-touch-floors` lot 3; `TestRunsView`, `CasesView`, `DashboardView`, `SettingsView`: the latter |
| 1 | `DetectionPolicyForm`, `ResolutionPolicyForm`, `CaseDescriptionCard`, `MetricHistoryPanel` | the shape, one attribute each | `CaseDescriptionCard`: `fix-touch-floors` lot 3 |
| 2 | `TestRunReportView`, `ResultsTreeSidebar`, `ComposedResultDetail`, `RunOverviewView`, `RunAttention`, `ReportDetailBody`, `defects/DefectView` | R1, R4, R6, R8 | `improve-web-performance` lot 2, `fix-touch-floors` lot 2 |
| 3 | `TestRunCompareView`, `CompareModeView`, `CompareResultsView`, `PairDiffPane`, `AttachmentPairView`, `ReportCompareView` | R1, R3, R8 | `fix-touch-floors` lot 2 |
| 3 | `DashboardsLanding`, `dashboards/HeldBoard` (new), `DashboardBoardView`, `DashboardRuntime`, `WidgetRenderer` | R3, R8; the failure line on `TorErrorState` | none |
| 3 | `ReportExternalView`, `RunGlobalsFold`, `ReportViewer`, `DefectCasesSection`, `TestRunGroupedList`, `RunsRow`, `RunsSurface`, `OverviewTab`, `ActivityTab`, `ChangeList`, `IssueComposer`, `DefectComparePicker`, `TorFilterValueStep`, `AttachmentPreview` | R8, the words and the dot | `fix-touch-floors` lot 2: `ReportExternalView`, `ChangeList`; lot 3: `DefectCasesSection`, `OverviewTab`, `IssueComposer`; `improve-web-performance` lot 2: `AttachmentPreview` |

Docs: lot 1 writes `web/styleguide/TorSkeleton.md`, the chapters of the two headers and of
`TorStatusCount`, their `/_styleguide` sections, `FixtureCard`'s fill, STYLEGUIDE's state
ladder and DESIGN.md's "States" sentences (`refine-control-look` holds another section of
DESIGN.md).

`improve-web-performance` lot 2 and this change meet in one idea and not in one state: it
owns a part whose CODE arrives late and the heads' height below 1024; this change owns what
stands while DATA is read. Its late parts take these shapes when lot 1 has landed first;
otherwise lot 2 here swaps them.

## Size

Product files: 1, 23, 7 and 23. With docs, styleguide sections and tests lot 1 is about 40 and
lot 3 about 30, so LOT 1 LANDS IN TWO. **1a**, the lists, 18 product files, about 34 in all:
`base.css`, `TorSkeleton`, `TorPageHeader`, `TorPaneHeader`, `TorStatusCount`, `EntityCard`,
`RegistryLane`, `CaseOverview`, `TestRunsView`, `CasesView`, `DefectsView`, `MilestonesView`,
`DashboardView`, `DashboardsManage`, `DashboardTabs`, `torSkeleton.types`, `RunAttention`,
`HeldRows` (the last two by R4); J2, J3,
U2 to U4; the docs. **1b**, the shell and the detail pages, 9 product files, 11 in all: `App.vue`,
`RunSwitcher`, `SpaceView`, `SettingsView`, `CaseDetailView` and the four one-attribute files; J4
to J6. 1a is whole without 1b, whose hosts show the `table` shape until then: below 1024, in its
rows form, as R3's rule draws it for every host.

A20's small class (ten files, tests counted) does not fit
lots 1 to 3, though nothing else of it is broken: no migration, route, field, permission or
format, no new screen or control. LOT 0 FITS: one product file, one unit spec, one journey
file. It cures the false red of the landing train's check, so it leaves this change
and lands first under A20 as `fix-report-tree-arrival` (the master's ruling of 2026-12-27), with
its modified requirement ("Tree initial expansion") and its two cells.

## Returned to the queue

- Every deep link shows "Opening…" for one read of the project list, also an address that
  already names its space. Drawing the page at once is a routing change.
- The report's layout shift at 390 is 0.239. R6 removes the 152 px; the 112 px of the
  section's own arrival stay for `improve-web-performance`, whose budget is under 0.1.
- The defect's shift at 390 is 0.329, and I did not attribute it. The defect read has no
  failures, so three sections give way to one when its last read answers; that is a landed
  ruling. Lot 2 reads the number again on a defect with failures and names it.

## Questions for the review

- **Q1. The dot: RULED** by the master, 2026-12-27: a loading line draws no live dot. The
  sentence of R8 stands in `fix-touch-floors` too, whose requirement for the dot leaves it.
- **Q2. The waiting pill.** It dims as a disabled pill does. The UI review reads whether
  five dim pills with a block each are quieter than one block for the row.
