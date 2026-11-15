# Tasks

- [x] 1. B1A-02: red test — a mobile-tier (390px) deep link to one test
      opens that test's detail (the sheet); fix the report view's
      selection-at-compact path; the History/Retries tabs reachable from it
      (red: the DEAD #rid case — the sheet never opened for the missing/
      resolving states; happy-path deep links were already landing, now
      guarded too: web/tests/reportDetailSheet.spec.ts "the deep-link law")
- [x] 2. B1A-03: fix the last-runs strip — fits the pane (measured
      fit + newest window with the current-run clamp: web/src/lib/
      lastRuns.ts fittedCount/lastRunWindow + the strip's ResizeObserver),
      the current run always visible, useful labels (date-time only;
      identity rides the tooltip — not eight "#1 · Nov 9"); drop the
      duplicate count row above the clickable status row (FABLE-DECIDED:
      the Summary tab's CounterBar goes :numeric="false"; also the
      position:relative fix that stopped the sr-only span's 29px
      document escape)
- [x] 3. B1A-04: root-cause the defect-count contradiction — STALE
      STORED FINGERPRINT (the demo DB predates an engine change; the
      matcher is innocent), named with evidence in
      b1a-04-root-cause.md BEFORE the fix; adversarial test
      TestB1A04IdenticalFailuresAlwaysAttach (internal/triage) tries to
      break the matching and pins it; the fix: the public-surface demo
      repair scripts/demo-triage-repair.sh (recompute + replay), run —
      the defect now reads 12/12 agreeing with the History
- [x] 4. B1A-04 surface (FABLE-DECIDED): the "new" tag renamed to
      "untriaged" (runStability label + the report Summary chip);
      the Defects-tab rows link to the specific defect
      (reportDefectsTabLink.spec.ts) with the "All defects →" footer
- [x] 5. B1A-05: the empty/error state captures land in the review
      evidence dir (8 states × both themes × both viewports = 32
      captures in .review/screens/ + the manifest: the empty testruns,
      filtered-empty, report 404, dead #res_ selection, the empty
      report, defects outage, registry empty, empty dashboard); the
      copy stands as written (FABLE-DECIDED)
- [x] 6. Gates: web tests green; the affected surfaces swept (desktop 1440
      + mobile 390, both themes — 120 captures, 0 scrollGate fails, 0
      errors; the desktop report surfaces now measure 1440 exactly, the
      29px overflow gone); no 12px floor or status-color-alone violations
