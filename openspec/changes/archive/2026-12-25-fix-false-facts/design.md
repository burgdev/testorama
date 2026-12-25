# Design: make every fact on the screen true

Code is cited by symbol. "Probe" is a browser run against a private copy of the
seeded journey world at `cd7ff0ad` (`ux-falsefacts-spec-logs/probe/`: `p.mjs`,
`p2.mjs`, their logs and shots).

## 1. What was claimed, what is true

| Finding | Read in the source | Seen | Verdict |
|---|---|---|---|
| UX1 false "No dashboards yet" | `DashboardsLanding`: the landing hangs on a bare `v-else`; `empty` is never asked | `huge-board-desktop-light`; probe P5: "1 dashboard No dashboards yet" while the board's code is held | TRUE |
| the same after Retry | the redirect runs in `onMounted` only; Retry calls the store alone | probe P5b: the board list answers, the false page stays for good | NEW, worse |
| UX2 two start times | `RunOverviewView` prints `createdAt`, the head `startedAt \|\| createdAt` | `huge-report-loaded-desktop-dark`: Oct 21 against Dec 03 | TRUE |
| UX3 "unknown" on cards | `TestRunCard` replaces a live run's verdict | `testruns-cards-desktop-light` | TRUE |
| "unknown" in the report | `RunOverviewView` loads in `onMounted` only; the left head follows the stream | probe P1: left "failed", right "unknown", six seconds after the failure | TRUE, another cause |
| the wrong run's facts | the same `onMounted`; the overview is not keyed by run | probe P2, `p2-switch.png`: `ci-nightly#2` passed on the left, "Nightly regression #1" failed on the right | NEW, the worst |
| UX4 compare's sentence | `PairDiffPane`: both branches inverted | `compare-run-desktop-light`; probe P4 | TRUE |
| UX6 "No retained occurrences" | `OverviewTab`: Provenance reads `firstRow` and `lastRow`, filled by `loadOverview`, not the timeline | `huge-defect-loaded-mobile-light`; `huge-defect-loaded-desktop-dark` shows Provenance filled while the timeline still loads; probe P3: said with the read held | TRUE, its proposed cure FALSE |
| UX7 report pager | `pagerContext` walks attempts in the tree; its comment "its rows ARE attempts" is wrong: the tree API answers `is_latest` rows | probe P7: ten rows, "5 / 11" on row 4 | TRUE |
| UX7 Defects pager | `pagerText` divides by the rows painted; the walk stages the rest | `huge-defect-loaded-desktop-dark`: "1 / 41" beside "896 defects" | TRUE |
| UX12 compare's default | `filter` starts at `changed` whatever the delta counts | `compare-run-desktop-light`; probe P4: "0 of 4 pairs shown" beside an open pair | TRUE |
| UX25, the health wording | `DashboardView` and `SpaceView` print the newest run's rate without its scope | `projects-desktop-light`, `space-d-light`, `projects-m-light` | TRUE |
| "no runs" beside "19 runs" | both views derive it from the missing newest run | probe P6: "no runs · 19 runs", the space's roll-up "no runs 2" | NEW |

## 2. Rulings

**R1. The landing speaks only from a settled read.** Three states from the
store's own facts (not loaded, failed, loaded): the opening line, the failure,
the empty page; and the opening line again while boards are known and the board
route is on its way. The landing is resolved when the read settles, not when
the page mounts. WHY: with the condition alone corrected, a Retry would leave
the opening line standing for ever. The opening line keeps its words; a
skeleton for it is `fix-loading-states`' decision. One navigation per act:
`createFromTemplate` and the New dashboard popover already navigate, and the
settle must not answer their new board a second time.

**R2. The overview takes the run from its host.** `TestRunReportView` already
holds the run, refreshes it live and clears what belongs to an old run. The
overview gets that run through `ReportDetailBody` and keeps only its trend read,
repeated when the run's id changes. WHY: two reads of one fact is the cause of
three findings; a second watcher would cure each and leave the two free to
differ again. Until the host's run carries the address's id, the overview shows
its loading state.

**R3. One time, "started".** The run's start is what a reader of results asks
for, and what the table, the cards and the switcher already use. One helper
answers the word and the time for both panes. WHY the second word: with no
start the head today prints `createdAt` after "started", which is the same
untruth. WHY "created" and not "uploaded": the server stamps `createdAt` when it
registers the run, which for a wrapped or live run is before any upload, and a
run without a start is mostly one that has received nothing; the sort menu of
Test runs already calls the field "Created". It stays in the overview's title
where it differs, for the late upload that explains itself.

**R4. The card repeats the server.** The live mark already says the verdict is
not final. A live run with no result has no verdict: "unknown" is then true,
and the table says it too.

**R5. Compare's sentences** are the review's, in full. No other word of the pane
changes. The history, matrix and defect modes mount the same pane but always
have both sides.

**R6. Compare opens on what there is.** The default is "Changed" when it counts
a pair, else "All". It is set when the pairing's first answer lands and never
moves afterwards; toggling a class off returns to it. The `#caseId` landing law
is untouched and runs after it. WHY not hide the empty chips too: showing
every chip at wide is a recorded choice (`stripChips`' comment, B1B-06), and an
empty chip is dull, not false.

**R7. The Overview has its own loading fact**, set when a defect's first
two occurrence reads begin and cleared when both have settled (a re-read of the
same defect, `updatedAt` moved, does not raise it), shared by Latest failure and
Provenance. The previous defect's rows are cleared on the change. A failed read
falls back on the embedded occurrences as today; with none it says so. WHY not
the timeline's flag: it is wrong both ways (section 1).

**R8. The report's pager follows the rows.** In the tree: the loaded results
that are their test's last attempt, in the active order; in the flat list: its
own rows, as today. An open earlier attempt is found by its test case. WHY: the
row numbers, the tab's count and "Run totals" all count tests; the pager alone
counted attempts. An attempt is reached from its test's Retries tab, so Next
never opens the same test twice. In a grouped tree the row numbers restart in
each group and the pager keeps the run's order, as today.

**R9. "+" means at least.** Where a total cannot be known (a filter over a
partly loaded run, a chip during the registry's walk, a walk that ended short)
the pager prints the loaded number and "+". WHY: the alternative is a wrong
number or none; the true total is used wherever a read already carries it. In Defects a chip's
whole number stands on its badge, and a search leaves the walk's total too high
(suggestions and mutes are searched in the browser): both take "+" until the
walk settles.

**R10. The health sentence** has the advisor's words: "Latest run 100% (4
tests)". One helper in `lib/format` builds it from the counters for the card,
the phone row and the space's page. The card's foot goes through `TorMetaLine`
and may take a second line at 280 px: about 45 characters against 28 today; it
is never cut, because the label is the point. The projects table keeps its
columns; "Pass rate" is headed "Latest pass rate". The ring is unchanged: the
sentence below it and its accessible name label it.

**R11. "No runs" comes from a known none**, never from a missing answer: a real
project's own count, or a virtual project's answered read. WHY two sources: the
listing's entry for a virtual project (`virtualProjectItems`) sets no count, so
the wire reads 0 while the project has runs; that 0 is printed nowhere. The
listing counts hidden runs and the read leaves them out, so a real project can
count runs and answer none: its number stands, without a statement. An unread
newest run is silence, not a statement, and a space's line sums only what it can
sum whole. A card whose runs have no results reads "no results yet" where the
curve would stand.

## 3. The landing for a project with runs and no board (PENDING)

**Today** the written rule is the create flow: `web-ui-dashboards`, "The
dashboards shell owns the section IA" ("a project with no visible boards renders
the template-picker empty state instead of redirecting"); `design-system`, "The
deliberately not unified surfaces" (the zero-row List); `DESIGN.md`, Page
anatomy, List. The owner's word decides whether that rule changes.

**R12. The proposal**: `DashboardRuntime` renders the template's document
without a board id, which already means no widget menu; run links stay. The
header is `TorPageHeader` with the template's name, the fact line "default view,
not saved", and "Save as my dashboard" (today's `createFromTemplate`) as the one
accent, "New dashboard" beside it. It has no filter bar and no auto-refresh,
and it does not read the link's query: it is a view to look at, and saving it
gives the rest. The number of runs is the project listing's own; while it is
unread the opening line stands, and where it cannot be known (a failed read, a
virtual project) the picker stays.

WHY yes: eleven of eighteen runs failed in the seeded project and its first page
says there is nothing. WHY not create the board silently: a visit must not write.

**If the owner says no**, strike whole blocks, no sentence elsewhere changes:
the ADDED requirement "A project with test runs and no board opens on a
read-only default board"; the MODIFIED blocks "The dashboards shell owns
the section IA" (`web-ui-dashboards`; its other MODIFIED block, the pass curve,
stays), `design-system` and `journey-battery`; task group 7. **If the word is late**, the
same blocks move to a change of their own, `add-default-board-landing`.

## 4. The evidence each item owes (A18)

One recipe shoots both sides: the cells of `web/tests/journey/false-facts.e2e.ts`
(new, one file so that no lane in flight shares it), item 8's in
`dashboards.e2e.ts`. The before is built at `cd7ff0ad` or the change's later
base on `main`, the after at the tip; each log names its commit and every
shot's sha256. A cell that stages a condition shoots inside it BEFORE it
asserts: the base's cell reds.

| Item | Form | Shots, each side |
|---|---|---|
| Landing, the held board page | none: a transient alone goes, the settled board is unchanged; the cell asserts it gone | the cell only |
| Landing after Retry | cheap: a wrong settled screen | 1440, light, after Retry |
| Report: start time, run switch, live run | cheap: words and data | 1440 light and dark, 390 light (the summary sheet), for each of the three |
| Card of a failing live run | cheap | 1440, light and dark |
| Compare: sentence and default | cheap | 1440 and 390, light: an added and a removed pair |
| Defect Overview, slow reads | none: a transient; the failed read is new words: cheap | the failed read, 1440 and 390, light |
| Pagers | cheap | the report on row 4 and Defects during the walk, 1440 light; the sheet, 390 |
| Health wording | FULL: the card's foot and the rows change their markup | Projects as cards, as table, at 390; Space at 1440 and 390; light and dark; axe on each |
| Default board (pending) | FULL | 1440, 820 and 390, light and dark; axe; the saved board after it |

## 5. The zone and the size

Source, all under `web/src/`: `views/DashboardsLanding.vue`,
`views/TestRunReportView.vue`, `views/TestRunCompareView.vue`,
`views/DefectsView.vue`, `views/DashboardView.vue`, `views/SpaceView.vue`,
`components/report/RunOverviewView.vue`,
`components/report/ReportDetailBody.vue`, `components/TestRunCard.vue`,
`components/report/compare/PairDiffPane.vue`,
`components/defects/tabs/OverviewTab.vue`, `lib/format.ts`. Tests: the specs and
journey cells in `tasks.md`. Docs: `docs-site/docs/guides/compare.md` (its sentence on the default
chip); for item 8 only: `DESIGN.md`, the dashboards guide.

SMALL, one lane: twelve files against the review's ten, each a few lines, no
control and no token. A split would cut one class (A16) into two reviews.

Neighbours, read in their clones on Dec 25: `improve-test-view-results-first`
part A edits `ReportDetailBody` (the last-runs strip leaves it; here it gains
the run as a prop and hands it to the overview) and `TestRunReportView` (the
selection writers, which the pager's step calls; here `pagerContext` and the
head's time), and `improve-run-view` will edit `RunOverviewView` and the
report's head. The lines are not the same; whichever of the two in flight lands
second merges `main` first and runs both changes' focused report cells.
This change should land before `improve-run-view`, which then removes the
overview's title and verdict; R2 and R3 stay true for what remains.

## 6. Found, not absorbed

- A failed timeline read reads "No recent runs exercised this defect's cases"
  (`DefectView.loadTimeline` answers an empty list). The same class as UX6,
  another file: for the defects batch.
- `passRatePct` rounds, so 996 of 1,000 reads "100%" on the ring and in the new
  sentence. The rule of `formatPassShare` (never 100 while a test failed) exists,
  and its wider use is a recorded backlog item because it moves numbers on many
  screens. I recommend taking it next.
- "No transitions against the base: every shared case held its status" is empty
  talk when the two runs share no case. After R6 only a reader who presses
  "Changed" sees it.
- The compare guide's "a run's compare tab" does not exist: `improve-run-view`.
