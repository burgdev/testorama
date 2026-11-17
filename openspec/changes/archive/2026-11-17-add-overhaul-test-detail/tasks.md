# Tasks

- [x] 1. The tab layout law: Tests/Meta/Defects/Attachments strip; the
      active tab owns the full height below the strip; the filter
      cluster + tree render only under Tests; session pick migration
      summary→tests; the height-capped panel + compact fold retired
- [x] 2. The Meta tab: Environments/Executor/Other sections (the
      shared MetadataSection anatomy) + the run links, full height
      left; the overview right; the flaky/untriaged/known chips join
      the overview's totals card
- [x] 3. The Failures removal + the one-gesture equivalent: drop the
      tab and its drill-down; add the Failures quick filter
      (failed+broken, flat view) on the Tests tab; the tags-menu
      message lane keeps its lazy feed
- [x] 4. The Defects tab master-detail: the defects-context TorFilter
      scoped to this run; this run's defect rows + the merge-candidate
      suggestions; selecting a defect shows its tests in this run
      right; a test click opens the report detail (#rid push law);
      the per-row defect-page affordance kept
- [x] 5. The defect-links fix: DefectsView never clears a defect id
      the URL names (deep links beyond the registry's first pages
      stay open); red test pinning the paginated-registry case
- [x] 6. The Attachments tab: globals only (attachments + captures +
      the errors fold), full height left; click shows the attachment
      in the right pane (AttachmentChip expanded posture); the
      per-result fan-out retired
- [x] 7. The clickable trend bars: the overview's trend binds the
      dashboard run-link interaction (click → that run's report,
      flags kept; the a11y anchor strip)
- [x] 8. The honest back: the report's `(< back)` never disables —
      selection → close; tab-local selection → close; otherwise the
      deterministic runs-list destination with the session flags
- [x] 9. Tests: reds first for every item above; the touched suites
      green (vitest + eslint on touched files)
- [x] 10. Evidence: the parity pairs (the canonical set + the meta
       pair, ours vs awesome, both themes, fresh builds), the new-tab
       captures both themes; vision critic round filed
       (parity-critic.md — findings folded)
- [x] 11. Docs: the testruns guide's tab/overview sections rewritten
       to the new anatomy (the page exists in the zensical nav — no
       nav change); `just docs build` clean
