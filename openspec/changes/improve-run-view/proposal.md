# Proposal: improve-run-view

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern."

The run view is the page a reader opens when something failed. Today it:

- **hides its own menu.** With an external report link the head is wider than
  its pane at 1024 and 1440: the 3-dot menu (Keep forever, Hide run) lies
  outside and takes no click.
- **does not say what failed.** The larger half of the screen shows a donut and
  a trend. No failing test is named there.
- **has no way to compare.** The compare page exists and picks its own base,
  but nothing on a run leads to it. The guide names a tab that does not exist.
- **spends half the screen on controls.** At 1440 the first test starts 458 px
  down a 900 px window, and the run's name stands twice in the report.

## What changes

1. **THE HEAD.** "External report" moves into the menu. The run's title and
   verdict stand once, on the left. "Overview" is offered once.
2. **THE DOT** (THE OWNER'S RULING, Dec 25): none on a finished run while the
   connection is healthy.
3. **THE FAILURES NAMED** (THE OWNER'S RULING, Dec 25): a "Needs attention" card
   first on the overview; on a phone the same list above the tests.
4. **THE COMPARE DOOR.** "Compare with previous run" leads the menu; the guide's
   sentence and the page's words for a first run are cured with it.
5. **THE CHROME.** The hierarchy row on one row, the fact line on one line: the
   first test at 407 px instead of 458.

## What does NOT change

- Any server byte, the API, the database.
- The test's detail, its tabs and `ReportDetailBody.vue`:
  `improve-test-view-results-first` owns them.
- Run order as the default order; the tree, its hash grammar, the back ladder.
- The filter field and its icons (`simplify-filter-field`), the start time's
  source and the pager's count (`fix-false-facts`).
- The compare pages' layout. On a phone they stack against DESIGN.md's Workspace
  law: queued as `fix-compare-phone-sheet` (`design.md`, R9).

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | reds under |
|---|---|---|
| P1 | with an external link the menu takes a click at 390, 1024, 1440 and 1920, in every head state; External report is an entry at every width; an unsafe address is a disabled entry and no anchor | M1, M2 |
| P2 | the title once and the verdict once in the report; the right heading reads "Overview", one level-2 heading, the cards at level 3; once in the sheet | M3 |
| P3 | from 1024 no second Overview verb with nothing selected or a test selected; it stays over a picked defect; focus lands on the back verb; at 390 it opens the sheet | M4, M5 |
| P4 | the overview's meta line holds the absolute start and the duration; the fact line the relative start with the absolute in its title | M6 |
| P5 | finished: no dot when healthy or connecting, the dot when lost; live: the dot; a run that finishes loses it and still follows a pin | M7, M8 |
| P6 | the card first, 5 rows in run order, count equal to failed plus broken, final attempts only, Show all to 50, no card on a passed run | M9, M10, M11 |
| P7 | the first non-empty message line as text, no colour codes, no element; no message, the name alone | M12 |
| P8 | a row selects like the tree: one entry, tab and flags kept, Back to the overview; keyboard too | M13 |
| P9 | a 503 on the list: Retry in the card, totals and trend render | M14 |
| P10 | below 1024 three rows above the filter, gone under a filter, absent from the sheet, 44 px targets measured by hit test | M15, M16 |
| P11 | Compare with previous run is first, sends no `base`, keeps the flags, one entry; the first run of a branch reads the plain sentence and offers the picker | M17, M18 |
| P12 | the first tree row at or above 410 px at 1440x900 and 1024x900 on `ci-nightly#1`; the five quick filters keep their words, lie inside the pane without a fade and take a click at both; the hierarchy selector's name is whole at both | M19, M20 |
| P13 | the actions of a level-1 pane head stay inside it with a nav too long | M21 |

THE MUTANTS:

| # | the mutant |
|---|---|
| M1 | the External report link back in the head |
| M2 | the entry offered below 640 only, or an unsafe address bound |
| M3 | the overview's title or verdict pill kept |
| M4 | the verb always rendered |
| M5 | the verb hidden at every width, or whenever something is selected |
| M6 | the absolute time dropped from the overview |
| M7 | the dot hidden in every state of a finished run |
| M8 | the stream closed on a finished run |
| M9 | the list sorted by status or name, or read without an order |
| M10 | earlier attempts counted |
| M11 | the card rendered empty on a passed run |
| M12 | the message's literal first line, or its raw codes |
| M13 | the row replaces the history entry, or drops the tab segment |
| M14 | one failed read blanks the overview |
| M15 | the list left standing under a filter |
| M16 | the list in the sheet as well |
| M17 | the newest run of the project sent as `base` |
| M18 | the server's guidance printed as it comes |
| M19 | the level buttons on a second row at 1440, or the selector's name cut at 1024 |
| M20 | a quick filter's word dropped, or the row made a scroller, on a fine pointer |
| M21 | the actions cluster allowed to shrink |

## Impact

- Capabilities: `web-ui-reports`, `design-system`, `web-ui-shell` (two
  requirements promised the Overview button in every state), `security` (one
  regression read the head's link; it reads the menu's entry now).
- Class SMALL, one lane: six product files, one of them new, two docs pages. No
  new control, no token. The zone and the landing order are in `tasks.md`. It
  names 31 files outside `openspec/`, 21 of them tests that name what moves; a
  split would give `TestRunReportView.vue` several owners in turn and shoot the
  same screen's evidence pair more than once, so it stays one change.
- Reviews: the code review and the FULL UI review (A18: markup moves).
