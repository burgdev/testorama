# Tasks

- [x] Red tests first: (a) no hash → Tests, never the session pick;
      (b) `#tab=meta` / `#tab=defects` open their tab (shareable);
      (c) a tab click pushes, browser Back restores the prior tab;
      (d) the fresh-run auto-Meta law intact and NEVER writing the
      hash, an explicit pick pins via `#tab=tests`; (e) the hash
      composes with a selected test and both facts survive a reload
- [x] `web/src/lib/reportHash.ts`: the grammar module (parse +
      canonical selection build + explicit tab build), one
      implementation shared by the view and the legacy redirect
- [x] TestRunReportView: `paneTab` derived from the hash (`tab` param
      ?? the fresh-run law's default); the session pick, its persist
      watcher and the law watcher RETIRED; every selection write
      (open / step / dismiss / defect-test open) carries the hash's
      own tab param; tab interactions push explicit `tab=` entries
      keeping an open rid beside them; the ARIA keyboard walk focuses
      the target tab key (the derived tab updates asynchronously)
- [x] ReportRedirectView: `?layout=single` maps onto the external
      view only for a real rid; a tab-only hash rides the report
      redirect verbatim
- [x] Existing expectations updated to the composed grammar (the
      defect-test drill-down now opens `#<rid>&tab=defects`; Back
      pops to `#tab=defects`)
- [x] Gates: `npx vitest run` on the report specs (reportBackNavigation,
      testRunReport, reportDetailSheet, refreshStates + the other
      pane-tab specs) and `npx eslint` on every touched file
