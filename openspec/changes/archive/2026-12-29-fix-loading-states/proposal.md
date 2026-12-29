# Proposal: fix-loading-states

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern."

The review's finding UX5, "A zero stands in for "not loaded yet"", and its cure:
"the head and filter bar always stay mounted; the count line and the count pills
take a `TorSkeleton` line until the first answer; the breadcrumb shows `RUN-` plus
seven characters (rule 7), never the raw id; the right pane shows `TorSkeleton`,
never a sentence." Seen on `main` `e5f32288`, 17 screens at 390 and 1440 with every
read held back:

- **False zeros.** Test cases, Milestones, Projects and Manage dashboards say "0"
  of what they have not read. The report and Test cases show five zero pills. A run
  comparison says "Changed 0" and "All 0". Settings says "No projects yet".
- **No head.** Defects shows neither its title nor its filter until the list
  arrives; the first row then stands 217 px lower than the placeholder did.
- **One shape for everything.** A six-column table stands for the test case page, for
  the lists of a phone, for forms and for a description. In the light theme its
  blocks stand at 1.16:1 on the pane, 1.08:1 at the dim end of the shimmer: hardly there.
- **A raw id.** The breadcrumb and the comparison's selectors print `run_01MAV2…`.
- **A tree that opens closed.** The report sometimes stops at its first level, and
  stays so. The cause is found: the tree asks whether the run has failures before the
  run has answered. Held back, the run's read gives the short tree 5 times out of 5.

## What changes

In four lots, each whole without the next.

0. **The tree reads its own counts** (R7), so it opens at the first failure whichever
   read answers first. One line of code and its cells. It leaves this change and lands
   first as `fix-report-tree-arrival` (A20; the master's ruling of 2026-12-27).
1. **The lists and the shell** (R1 to R5): no number, pill or "none" before its answer;
   the head and the filter always there; a placeholder with the shape of what comes,
   one that can be seen; the short id of a run.
2. **The report and the defect** (R1, R3, R6): the overview's cards wait each for
   their own read; the failed tests and the defect hold their place.
3. **Compare and the dashboards** (R1, R3, R8): no zero chips; one board-shaped
   placeholder where three sentences follow each other today; every remaining
   loading line in sentence case, and no live dot before one.

## What does not change

- No new motion: the shimmer is the only one, still under reduced motion. Content
  replaces its placeholder without an entrance ("Motion system").
- A refresh keeps the rows on screen, as today.
- The server, the API, the routes, the addresses, the settled screens.
- Code that loads late, the search index and the phone heads' height:
  `improve-web-performance`, lot 2.

## Impact

- Specs: `design-system` (2 added), `web-ui-shell` (3 added, 1
  modified), `web-ui-reports` (2 added, 1 modified), `web-ui-dashboards` (2 modified).
- Code: 1, 23, 7 and 23 product files by lot, lot 1 in two landings of 14 and 9
  (`design.md`, "Zone").
- Not the small class (A20): lot 1 alone is over its ten files. Lot 0 fits it.
- **Order**: lot 0 at any time `TestRunReportView.vue` is free. Lot 1a after
  `refine-control-look` and lot 1 of `fix-touch-floors`; lot 1b after 1a and lot 2 of
  `improve-web-performance` (`CaseDetailView`); lot 2 after both of those lots 2; lot 3
  after lot 2 of `improve-web-performance` (`AttachmentPreview`) and lot 2 of
  `fix-touch-floors`. No lot runs beside a lot of `fix-touch-floors` that shares a file
  with it (`design.md`, "Zone").
