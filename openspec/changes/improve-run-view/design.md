# Design: the run view answers first

Code is cited by symbol. Every number was measured on `cd7ff0ad` with the
seeded journey world; "simulated" means the live page with the rule applied in
the browser. The evidence pair replaces the simulated numbers.

## 0. What was checked

| Claim | Verdict |
|---|---|
| UX8: the menu is cut off with an external link | TRUE, and at 1024 too. The pane ends at x 586 (1440) and 560 (1024); the menu's trigger spans 578 to 608 and 566 to 596, and a click at its centre misses it. "Overview" (to 401) and "External report" (from 392) overlap. At 1920 all fits |
| UX14: the title three times, the verdict twice | TRUE: top bar, left head, right pane; left chip, right pill |
| UX14: about 400 px before the first test | 458 px at 1440 and 457 at 1024, on `ci-nightly#1` |
| UX21: a pulsing green dot on a finished run | TRUE: the head hands the connection's state to `TorLiveDot` whatever the run's lifecycle |
| Advisor 1: no failing test is named | TRUE at 1440 and at 390 |
| Advisor 3: compare has no door on a run | TRUE for the run's page and its menu |
| "`CompareModeView` picks a default base" | THE WRONG FILE. `CompareModeView.vue` compares one TEST. Two runs are compared by `TestRunCompareView.vue`, route `testrun-compare`; without `?base=` the server picks (`defaultBaseRun`: the newest earlier finished run with results, under the run's history policy) |
| The guide's "a run's compare tab" | TRUE: no such tab |
| The phone's compare stacks | TRUE: at 390 the list stands at y 250 to 467 and the pair under it, 467 to 791 |

Found on the way:

- **F1.** The compare page of a branch's first run prints the API's guidance:
  "upload another run on this branch, widen the policy (report.history =
  baseline|all), or pass ?base=<runId> explicitly". The new door leads there, so
  it is cured here (R8).
- **F2.** With nothing selected at 1440 the Overview verb does nothing: the
  overview is already shown.
- **F3.** The landed requirement on the run id pins the head at 140 px at 390.
  Today it is 152, so that pin was already stale. The delta carries new numbers.
- **F4.** `RunOverviewView` reads the run once, on mount. On a live run its
  totals stand still while the left counts move. `fix-false-facts` (its R2)
  cures it: the overview takes the host's run. This change lands after it, and
  the card reads that run.

## 1. The head

**R1. "External report" leaves the head and becomes a menu entry at every
width.** The entry exists today below 640 only.

- Why: the head has room for the way back, zen and the menu. A link the
  executor published is used rarely; the menu holds Hide run and must never be
  the part that is lost.
- The cost: one click more for that link. It needs no second home in Meta.
- An unsafe address stays visible and disabled, as the head's inert chip was.
  The browser security regression reads the chip today, so its requirement
  moves with it (the `security` delta).
- The entry stands near "Open external", which opens the TEST on its own page.
  The two names are close; the words belong to `simplify-ui-words`.

**R2. A pane head's actions never shrink from 1024 up (`TorPaneHeader`).**

- Why: R1 removes this overflow; R2 removes the class. If a nav grows too long
  again, the nav gives way, not the menu. One rule in the primitive, so Cases,
  Defects and the compare views have it too. Their pixels do not move: every
  box in the heads of Cases, Defects and the run compare was equal with and
  without the rule at 1024 and 1440.

**R3. The run's title once, its verdict once: on the left.**

| Place | Today | After |
|---|---|---|
| Top bar | the run switcher, the trail's current item | unchanged: it is the shell's, and it is a control |
| Left head | h1, chip, facts | unchanged but for the fact line (R10): the one title, the one verdict |
| Right pane, overview | title at 24 px, pill, created time and duration | the heading "Overview" (level 2), then the start time and the duration |
| Right pane, a test | the test's own title | unchanged |

- Why the left keeps them: it stays on screen while tests are read, and it is
  the page's h1. "ONCE" counts the report's two panes; the switcher is the
  shell's.
- This is TOWARD parity: the vendored report carries one title. It retires the
  ruling recorded in the design-system spec ("The overview title is kept: OUR
  addition"), so three requirements there are carried whole and changed.
- Why the heading "Overview": the Cases overview has the same one, from the same
  primitive. In the sheet the bar already says it, so there the overview passes
  an empty title.
- The cards' headings go from level 2 to level 3 under it, as in Cases.

**R4. "Overview" is offered once.** The review proposed that the back verb always
read "Test runs". RULED OTHERWISE: "Name where back goes" is the owner's word,
and back goes one level down. The separate verb yields instead:

| From 1024 up | Back reads | The Overview verb |
|---|---|---|
| nothing selected | Test runs | absent (F2) |
| a test open | Overview | absent: the same act |
| a defect or attachment picked | Defects, Attachments | present: it skips a level |
| a test open over such a pick | Defects, Attachments | present |

- Below 1024 the verb always stands: it is the one way to the sheet.
- When its press removes it, focus goes to the back verb, never to the body.

**R5. PENDING THE OWNER'S WORD: no connection dot on a finished run.** The
master recommends yes, and so does this spec.

- Why: the pulsing dot with the word "live" is also how the lists mark a run in
  progress. On a finished run it reads as a false state.
- The dot returns when the connection is lost: that is worth knowing, because a
  pin or a hide by someone else would not show.
- "Connecting" is silent on a finished run too; otherwise each opening would
  flash a grey dot.
- The rule is the report's, not the primitive's: `TorLiveDot` stays the one dot.
- If the word is no: section 3 of the tasks and this requirement are dropped;
  nothing else depends on them.

## 2. The failures named

**R6. PENDING THE OWNER'S WORD: the "Needs attention" card.** The master
recommends yes. A RECORDED DIFFERENCE FROM ALLURE (hard rule 6): Allure's
overview names no test. Why we differ: opening a failed run and asking what
failed is the most frequent task here, and the answer stood behind a scroll or a
filter. The report's default order stays run order: that is parity, and the card
removes the reason to change it.

- **Which tests.** Final attempts with status failed or broken, in run order. A
  retried test that passed is not listed. The number equals the run's counters.
- **The source.** The run's results list with the filter for the latest attempt
  and the two statuses. It carries `message` today: no server change. The report's
  default order is asked for by name, because the answer without an order is not
  run order, and the session's `show=hidden` goes along, because a hidden run's
  results answer 404 without it. A run whose counters show no failure needs no
  read; on a live run the list is read again when those counts move.
- **The row.** The tree's status glyph, the name, and below it the first
  non-empty line of the message. Two lines, because a name and an error do not
  fit beside each other at 390, and one row form serves every width. Colour codes
  of terminals are removed, never printed. Many runs carry no message (all three
  failures of `ci-nightly#1`): then the name stands alone, and no sentence is
  invented.
- **A row is a real link** to `#<resultId>` with the tab segment and the session
  flags kept. The report already follows a pushed hash, so no event travels
  through `ReportDetailBody.vue`, and middle click works.
- **Five rows, then "Show all (N)" in place, up to fifty.** Simulated at 1440x900
  with five rows: the card takes y 140 to 443 and the totals 459 to 759, so both
  are on the first screen. A run with 548 failures must not push the totals away.
  Fifty is the Cases overview's own cap; beyond it the Failures filter is named
  as the full list. Show all in place is the Environment card's own pattern.
- **Full width, first in the grid.** An error line needs the room; the totals and
  the trend keep their pair.
- **It can fail alone.** Totals and trend do not wait for it.
- **The pattern is `CaseOverview`'s** (glyph slot, row, hover), in one new
  component, `RunAttention.vue`, mounted by both hosts below. `CaseOverview` is
  not touched: its rows carry runs and age, not errors.

**R7. PENDING with R6: below 1024 the list stands above the filter, three rows.**

- Why above the filter and not between filter and tree: the filter is sticky and
  about 150 px high. Above it, the first failure is on the first screen.
- The cost, simulated at 390: the tests start about 220 px lower on a failed run.
  Accepted: what stands there are tests, the ones that were looked for. Any
  filter removes the list, so a reader who searches pays nothing.
- One home per width: the pane's overview from 1024, the Tests tab below. The
  sheet does not repeat it.
- It follows the run's counts while a run is live, because the view's own run
  does.

## 3. The compare door

**R8. "Compare with previous run", first in the menu, on every run.**

- Why the menu: it is the run's list of actions and exists at every width. Why
  first: it is the one entry about reading results; the others leave or keep the
  run.
- It sends no `base`. The server's rule and the trend's rule for "the previous
  run" are the same one; a base chosen in the browser would be a second truth.
- It is offered on a branch's first run too. Knowing beforehand costs a request
  on every opened report. There the page says "No earlier finished run on this
  branch to compare with. Pick a base run." beside its picker (F1). It names the
  branch because the project may hold many earlier runs on others, and it is true
  under each of the three history policies. The answer's code decides the
  sentence, never its text; other guidance prints as today.
- THE GUIDE: `docs-site/docs/guides/compare.md` reads "Open it from a run's menu
  (*Compare with previous run*) or a `?base={run}` link".
- A second door beside the trend card is not in this change: one door first.

**R9. The phone's compare is QUEUED as `fix-compare-phone-sheet`.** The law is
clear: DESIGN.md's Workspace paragraph and the design-system requirement "The
Workspace right pane is a sheet below 1024, never a stack" name the compare modes
as members. Three files stack today by an older ruling (`TestRunCompareView`,
`CompareShell`, `CompareModeView`). Curing it moves the pair's selection, its
pager, the side-by-side mode and the way back at four compare surfaces: a surface
of its own with its own UI review, not a small part of this one.

## 4. The chrome above the tests

**R10. Two rows become one line each. Nothing is removed.**

| What | Today at 1440 | After | Why it is allowed |
|---|---|---|---|
| Fact line | two lines, 38 px | one line: "ci-nightly#1 · started 1h ago · ran 25s" | the absolute time is in the title and on the overview |
| Hierarchy | selector, then levels and order, 79 px | one row, 47 px, as at 1920 today | tighter padding inside the level buttons and tighter gaps between the three parts; the selector may shrink to its name and is never cut (at 1024 the padding alone leaves "Sui…"; with 4 px paddings and 4 px gaps "Suites" is whole) |

First tree row, `ci-nightly#1`, Suites:

| Width | Today | After, simulated | Head today, after |
|---|---|---|---|
| 1024 | 457 | 406 | 145, 125 |
| 1440 | 458 | 407 | 145, 125 |
| 1920 | 377 | 377 | 125, 125 |
| 820 | 378 | 378, plus the list of R7 | 110, 110 |
| 390 | 410 | 390, plus the list of R7 | 152, 132 |

- The review proposed folding the level buttons into the selector's menu. RULED
  OTHERWISE: the owner asked for them "next to the Hierarchy selector". On one
  row they stand exactly there.
- The quick filters stay as they are: two rows, 56 px, at 1024 and 1440. One row
  would gain 30 px, but only with Transition's word dropped and with a scrolling
  row at 1024 and beside "Clear". Two standing rulings refuse both: the chips
  keep their labels (the owner: "What are this button two left of the 3 dots
  menu"), and a row scrolls and fades "only on mobile or with touch"; on a fine
  pointer it wraps.
- A selector name or level names too long for the row wrap as today.

**R11. THE 300 PX TARGET IS NOT MET, AND WHY.** The brief asks for the first test
at or above 300 px at 1440. With everything above in place it stands at 407. The
rest can only come from three rows that a standing ruling protects:

| Row | Gains | The ruling it would reverse |
|---|---|---|
| The h1 beside the back verb | 28 | the Workspace head has two rows from 1024 up, and every member's h1 sits at the same height |
| The fact line into the overview alone | 20 | the build and commit chips and the reference stay in sight while a test is read |
| The quick filters into a menu | 56 | the owner's one-gesture Failures filter, and the chips' labels |

All three together, simulated, give 304: still not 300. This spec therefore pins
410 (407 and a font's tolerance) and recommends to stop there: with R6 the first
failure is named above 200 px on the right, so the tree no longer has to be.
Without R6 the number stands on the three rulings alone. If the owner wants 300,
it is a change of its own, and it needs more than those three rows.

### The inventory: what leaves the head, and where it goes

| Item | Today | After |
|---|---|---|
| External report | head link; menu below 640 | menu, every width |
| Overview verb | always | when it is not a duplicate (R4) |
| Connection dot | always | live runs, and any lost connection (R5) |
| Absolute start time | fact line | the fact's title; the overview's meta line |
| Title and verdict on the right | overview | the left head alone |
| Upload time on the right | overview ("created") | already corrected to the start by `fix-false-facts` |
| Back, zen, menu, theme (bare), verdict, lifecycle, hidden, pinned, finish reason, milestone, run id, build, commit, reference, relative start, duration | head | unchanged |

## 5. The evidence pair (A18, the full form)

One committed recipe, a new journey file `run-view.e2e.ts`, shoots the before at
this change's base on `main` and the after at the tip. Shots come before
assertions, so the base leaves pictures where its cells red. The log names each
side's commit and every shot's sha256.

| Shot | Widths | Themes |
|---|---|---|
| A. failed run with an external link, nothing selected | 1440, 1024, 390 | both |
| B. the same, menu open | 1440, 1024, 390 | light |
| C. the same, a test selected; a defect picked | 1440 | light |
| D. a passed run | 1440, 390 | light |
| E. the summary sheet | 390 | both |
| F. compare, reached through the menu; and on a branch's first run | 1440, 390 | light |
| G. a live run beside a finished one; the stream cut | 1440 | light |

Every cell asserts the screen it reached (the report, the sheet, the compare page
with its base) and, for A and C, that the menu's centre takes the click. 1920 is
asserted without a shot. Axe runs on A, B and E in both themes; 44 px targets are
measured by hit test at 390. The visual baselines of the report are refreshed at
the landing by the master.
