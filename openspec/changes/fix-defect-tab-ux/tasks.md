# Tasks

- [x] 1. The openspec change: the owner's three reports verbatim in the
      proposal, the picker-composition + loading spec deltas
- [x] 2. RED tests: the picker composition (defect switch updates the
      list with a test open, no close-first; a test opens right with
      the list staying; the membership survival law; the back law),
      the loading skeletons during deferred fetches (10 reds in
      reportDefectsPicker.spec.ts, all failed first, all green;
      continuation +1: the DEBOUNCE FLUSH pin — proven red by
      disabling both flush call sites, green restored)
- [x] 3. The DefectPicker component (combobox, keyboard, the ↗
      affordance per option)
- [x] 4. The Defects tab re-composition in TestRunReportView (picker +
      test list left, ReportDetailBody always right; auto-pick; the
      membership law; the occurrence-walk cache; the viewer-driven
      enforce flag — the background auto-pick never closes a detail,
      the demo-proven trap the sweep caught)
- [x] 5. The loading sweep: defects feed, occurrence walk, tests tree
      first load, flat list first load, Meta, Attachments, the test
      document fetch skeleton
- [x] 6. The debounce flush on Defects tab open (the 250ms designed-in
      pause the timing numbers name; covers clicks, Back-returns, deep
      links via the paneTab watcher) — continuation: pinned by an
      explicit test (the feed fires at the tab click, ~170ms before
      the debounce would)
- [x] 7. The timing numbers on the demo (in the proposal; measured
      2026-11-18: document 8-70ms/4.9KB, every report feed
      single-digit ms — no backend fix named, the debounce flush +
      the loading design carry it)
- [x] 8. Docs: the testruns guide's Defects-tab passages + the sweep
      capture routes for the new tab shape (light + dark + mobile,
      all scroll-gate passes)
- [x] 9. Gates: vitest run (the report specs + the reds green; the
      only deterministic failure is defectsChipsLaw, proven
      pre-existing on committed HEAD), eslint touched clean, the
      sweep captures both themes. `just check` tier2 fails on five
      Go packages with ZERO Go files modified in this worktree
      (TestStorageViewReadPathBudget reproduces in isolation at
      4.4s vs 4s — pre-existing, foreign zone, reported)
