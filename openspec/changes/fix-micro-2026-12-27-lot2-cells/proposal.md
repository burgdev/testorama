## Why

The owner's rule: "a red main takes only its cure".

`main` at `1d5072dc` is red (CI run 52162472648): lot 2 of
`improve-web-performance` left two cells behind.

- `auditFixCluster2.spec.ts`, "the external ref is the meta line FIRST
  ITEM": a pin on the source text of `TestRunReportView.vue`. Lot 2
  rebuilt the line it matched; the condition it states is still there.
- `loading-states.e2e.ts`, J1 "the run's read held" at 390: it expects the
  tree's first row visible while the run is read. Lot 2 ruled the Tests
  pane blank below 1024 until the run answers (its design, R10).

## What Changes

Test only; no product file changes.

- The source pin gives way to a behaviour pin in `testRunReport.spec.ts`:
  the reference fact shows, first after the chips and with its full text in
  a title, only where the run has a title that differs from it.
- J1 "the run's read held" below 1024: while the read is held the rows stand
  in the tree and nothing in the pane is visible; at the answer, the first
  frame that shows the pane shows the whole tree. From 1024 up the held
  assertions are as they were.

The mutants that red them: the reference condition without its difference
test, or without its title test; the pane's held rule dropped; a tree
painted short for two frames at the answer.
