# Proposal: refine-shell-and-tables

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern."

Three findings of that review, all small, all in the shell and the lists. Read again
on `main` `2857affd`:

- **UX22, the rail points at a project the page is not about.** After a visit to
  `demo`, the five entries on Projects, a space, Storage, Settings and Preferences
  open `demo`, but the Defects badge reads 6, the count of `casepage`, the first
  project of the listing. `demo` has 1 and 11. Nothing on the page names either.
- **UX24, two header styles and three status forms.** Four tables print their column
  heads in tracked capitals, one in heavier sentence case, the other 16 or so in quiet
  sentence case. A verdict in a row is a dot and a word, a filled pill or a bordered pill.
- **UX34, the way through a list by keyboard is long.** Tab stops 36 times in a list
  of 18 test runs, 24 times in 12 defects, 37 times in the test cases.

## What changes

- **ONE PROJECT BEHIND THE SHELL** (R1, R2): the entries, their badges, the `g` keys
  and Settings read one answer. A badge never shows another project's count.
- **THE RAIL NAMES IT** (R3, R4): on a page without a project, one quiet line above the
  five entries. On a project's own page nothing is added: the breadcrumb names it.
- **ONE COLUMN HEAD** (R6, R7): sentence case, small, medium weight, muted. Five hosts
  change; law L32 stops licensing capitals in a table's head.
- **TWO STATUS FORMS** (R8, R9): the dot and the word in a row, the filled pill in a head.
  Milestones and Unassigned runs change; the bordered pill retires. The two compare rows
  become a small change of their own.
- **ONE TAB STOP PER LIST** (R10 to R14): Test runs, Test cases and Defects. The arrow
  keys walk the list, "Show n more" and Retry included; Home and End reach its ends.
  Ctrl+Enter on a test run opens a new tab; today it opens in the same one.

No new screen, no new control, no smaller hit area. No API, route, field or
migration moves.

## Six lots

The change is not the small class as one: 36 files. Each lot is, at ten files or fewer, and
lands alone. The change stays open until the last one. A baseline is evidence, not a file:
the lots retake four, named in `design.md`, "Zone".

| Lot | What | Files | Moves a pixel |
|---|---|---|---|
| 1 | UX22, the shell's project | 8 | yes: the rail on five pages |
| 2a | UX24, the column heads | 7 | yes: four tables |
| 2b | UX24, Test runs grouped and the law L32 | 4 | yes: one table |
| 3 | UX24, the status forms | 9 | yes: two row hosts |
| 4 | UX34, Test runs and Test cases | 9 | no: the keys |
| 5 | UX34, Defects, and the test run report's Defects tab | 7 | no: the keys |

## Impact

- Specs: `web-ui-shell` (2 modified, 3 added: the rail's stale "right-anchored" layout is
  corrected on the way), `design-system` (1 modified, 2 added),
  `web-ui-defects` (2 modified).
- Order: each lot lands after the lot of `fix-loading-states` or `fix-touch-floors` that
  holds the same file (`design.md`, "Shared files and the order"). Lots 2a and 3 open
  first.
- Review: every lot owes the code review and the UI review with an evidence pair (A18). Lots
  4 and 5 move no pixel at rest but change an interaction, the way by keyboard.
- Returned to the queue: the two compare rows (`PatternEditor`, `ReportCompareView`) and
  compare's column heads, after the lots that hold their files.
