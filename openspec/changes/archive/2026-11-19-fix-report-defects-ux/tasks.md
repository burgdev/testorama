# Tasks

- [x] 1. TREE: show-when-loaded (no mid-render shifting), the
      open-to-level rail beside the Hierarchy picker ([Suites][Parent]
      [Suite][Package] example naming; clicking a level opens to it and
      marks the contained levels active), stable scroll
      — ResultsTreeSidebar: treeReady gates the first reveal behind
      the root fetch + initial expansion (one paint, parallel level-1
      opens); the rail renders the tree API's own `levels` names
      (Suites / Parent / Suite / Sub-suite) plus the grouping's ALL
      button; expandToLevel walks lazily (bounded 40 fetches, honest
      cap note); the active marking is the owner's exact semantic
      (click a level: every level up to and including it lights up).
- [x] 2. PERSISTENCE: KeepAlive (or equivalent) for the tree and Meta
      across tab switches; collapse state memory per test while the
      report is open
      — the four run panes mount on first visit and stay mounted
      (v-show, per-pane scroll containers); ComposedResultDetail's six
      tab bodies the same (per-test lifetime: the component is keyed
      per result, so a new test starts fresh); pinned by
      tests/reportDefectsUx.spec.ts (no remount, no refetch) and the
      updated visibility assertions across the report specs.
- [x] 3. THE TEST'S DEFECT SURFACE: the Defects tab gets the same
      master-detail as the defects view (clickable suggestions with
      their tests below, full detail), inline confirm/add-issue without
      leaving the test, the LEFT list shows all test runs for the
      selected test (image 2's shape), a defect tab on test open, the
      muted/confirmed/suggestion status icon beside the tree rows (the
      flaky pattern), a quick filter
      — ResultDefectsTab (new): run-history rail left (case-results
      endpoint, click opens that run's report #rid), master rows with
      the registry's DefectStatusGlyph, detail (state pill, facts,
      sample failure via ResultErrorBlock, consequence sentence),
      inline Confirm (registry tier law) / Dismiss / Add issue
      (IssueComposer), the defect's tests below (occurrences); the
      detail tab strip gains Defects second; tree rows carry the
      defect mark (DefectStatusGlyph, caseId-keyed map from the
      bounded occurrence walk + the run's queue feed); the Defect
      quick filter (flat view, like Transition). Known gap: MUTES are
      not part of the mark map (the mute lane is a separate surface;
      noted in the lane report).
- [x] 4. PARITY: defect colors + icons match the defects view exactly
      (suggestions included); the selection experience mirrors it; the
      two defects links styled as a footer in the defect view
      — DefectStatusGlyph (the registry's own component) replaces the
      local amber pills in the run's suggestion rows AND the
      DefectPicker trigger/options; the two links (All suggestions in
      Defects / This run in Defects) consolidated as one footer strip
      pinned at the pane bottom.
- [x] 5. FILTER: quick-filter chips insert real filter tokens; the
      value pickers prefill the current token value; tokens clickable
      -> inline editable (typed for text, listview for enums, date
      picker for dates)
      — the status row, Failures, Retry and Flaky write tokens into
      resultsFilter (one in= chip for a multi-status set; on-states
      derive back from the model — the agreement law); the value step
      seeds its search with a single current value and renders
      selected-but-unknown values as checked rows; value pills are
      clickable: freeform/scalar swap to an inline input (Enter/blur
      commit, Esc cancel), enum fields open the prefilled condition
      popover. Known gap: DATE-typed values edit as text (RSQL
      literals) rather than a native date picker — noted for the
      follow-up with the block builder.
- [x] 6. FILTER BUGS: the +1 overflow pill shows all when space
      allows; the OR group (name ~ a or name ~ b) matching bug fixed
      red-first
      — the OR bug had TWO roots, both fixed: the client matcher
      flattened OR-chains into one AND word set (now chain-aware:
      every chip in a chain ANDs, any chain ORs) and the wire
      composition joined per-chain parts with a global AND (now
      per-chain, with the tree filter grouping top-level ORs in
      parens); the +N pill: at rest with tokens the input lane yields
      its 96px min-width (the tokens lane took the squeeze while the
      bar still had room).
- [x] 7. EXPORT DIALOG: full-width input, the help dialog positioned
      correctly, no fullscreen/question-mark icons in dialog mode
      — the raw-RSQL textarea spans the dialog (width 100%); the help
      dialog's backdrop sits ABOVE the expand dialog's (z 110 over 90
      — the footer Help opened underneath because the teleported
      dialog lands later in the DOM); embedded bars (the dialog's own,
      the named-card edit) hide their fullscreen + question-mark
      actions.
- [x] 8. FILTER STRUCTURE: order semantics documented in the UI,
      bracket grouping + drag-to-move blocks (may spec as follow-up if
      it outruns the change — then the task returns BLOCKED with the
      design)
      — DELIVERED as designed-follow-up: the order semantics line
      ships in the expand dialog's footer ("AND (;) binds tighter than
      OR (,); parentheses group"); the brackets + drag-blocks builder
      is fully designed against the RSQL grammar in
      design-filter-structure.md (the recursive GroupChip model, the
      pointer-drag + keyboard-move interaction, the no-server-change
      wire story) and proposed as the `fix-filter-blocks` follow-up —
      this task returns BLOCKED-with-design per its own clause.
- [x] 9. Gates: vitest + typecheck + lint; the copy laws (no em-dash,
      testrun/testcase vocabulary, status not color-alone); reduced
      motion; screenshot evidence in _work/
      — tests/reportDefectsUx.spec.ts (the lane battery, 10 green);
      the updated report/filter specs; gates run (see the lane
      report); screenshots in _work/report-defects-ux/.
