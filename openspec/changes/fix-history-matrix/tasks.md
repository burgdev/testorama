# Tasks: fix-history-matrix

- [x] 1. History: per-run collapse (latest attempt per run, retry
      count marker, this-testrun kept; the badge/list agree) + the
      owner refinement: the retries expand IN PLACE behind the
      attempt-count marker (collapsed by default)
- [x] 2. Matrix: per-variant collapse (no duplicate base row) + the
      base/current row clearly highlighted
- [x] 3. The columns menu: anchored to the trigger, clamped to the
      content area (no sidebar overlap)
- [ ] 4. Gates: vue-tsc + vitest (the report specs); the visual pass
      on the owner's exact URLs (history 2 rows, matrix 2 rows with
      base highlighted, the columns menu fully visible)
