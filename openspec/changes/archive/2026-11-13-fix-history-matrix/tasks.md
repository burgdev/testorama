# Tasks: fix-history-matrix

- [x] 1. History: per-run collapse (latest attempt per run, retry
      count marker, this-testrun kept; the badge/list agree) + the
      owner refinement: the retries expand IN PLACE behind the
      attempt-count marker (collapsed by default)
- [x] 2. Matrix: per-variant collapse (no duplicate base row) + the
      base/current row clearly highlighted
- [x] 3. The columns menu: anchored to the trigger, clamped to the
      content area (no sidebar overlap)
- [x] 4. Gates: vue-tsc clean; 124/124 focused; full suite 1944+ (only
      known flakes + a pre-existing treeOrder fixture drift the review
      flagged for separate handling). The visual pass on the owner's
      exact URLs (live on the demo cbe7928): history EXACTLY 2 entries
      (this testrun x9 + #683 x3 = the 12 attempts collapsed; badge 2;
      chevrons present; the x9 cross-checks the Retries badge 8+1);
      matrix EXACTLY 2 rows (the On base with the 'current' chip +
      Off; badge 2); the columns menu fully visible, anchored under
      its trigger, complete text, clear of the sidebar
