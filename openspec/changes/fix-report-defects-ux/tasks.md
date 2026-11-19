# Tasks

- [ ] 1. TREE: show-when-loaded (no mid-render shifting), the
      open-to-level rail beside the Hierarchy picker ([Suites][Parent]
      [Suite][Package] example naming; clicking a level opens to it and
      marks the contained levels active), stable scroll
- [ ] 2. PERSISTENCE: KeepAlive (or equivalent) for the tree and Meta
      across tab switches; collapse state memory per test while the
      report is open
- [ ] 3. THE TEST'S DEFECT SURFACE: the Defects tab gets the same
      master-detail as the defects view (clickable suggestions with
      their tests below, full detail), inline confirm/add-issue without
      leaving the test, the LEFT list shows all test runs for the
      selected test (image 2's shape), a defect tab on test open, the
      muted/confirmed/suggestion status icon beside the tree rows (the
      flaky pattern), a quick filter
- [ ] 4. PARITY: defect colors + icons match the defects view exactly
      (suggestions included); the selection experience mirrors it; the
      two defects links styled as a footer in the defect view
- [ ] 5. FILTER: quick-filter chips insert real filter tokens; the
      value pickers prefill the current token value; tokens clickable
      -> inline editable (typed for text, listview for enums, date
      picker for dates)
- [ ] 6. FILTER BUGS: the +1 overflow pill shows all when space
      allows; the OR group (name ~ a or name ~ b) matching bug fixed
      red-first
- [ ] 7. EXPORT DIALOG: full-width input, the help dialog positioned
      correctly, no fullscreen/question-mark icons in dialog mode
- [ ] 8. FILTER STRUCTURE: order semantics documented in the UI,
      bracket grouping + drag-to-move blocks (may spec as follow-up if
      it outruns the change — then the task returns BLOCKED with the
      design)
- [ ] 9. Gates: vitest + typecheck + lint; the copy laws (no em-dash,
      testrun/testcase vocabulary, status not color-alone); reduced
      motion; screenshot evidence in _work/
