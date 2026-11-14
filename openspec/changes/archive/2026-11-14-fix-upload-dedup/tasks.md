# Tasks: fix-upload-dedup

- [x] 1. The ingest law: per-run file-content dedup (sha256 within
      the testrun; parse + skip + honest deduped count in the
      response)
- [x] 2. The repair: one-off collapse command (dry-run default,
      --apply; keep earliest per identity; recompute aggregates +
      case reconcile)
- [x] 3. The repro tests: same-directory-twice (imported 0, deduped
      N); real-retry still lands; the repair idempotent
- [x] 4. Gates: just testf the ingest/upload ITs; the repair run on
      a DB copy; the visual check (history 2 entries on the owner's
      case after repair)
      — testf batteries green; the owner-copy gate ran for real:
      dry-run 2667 rows → 1967 would collapse (true set 700);
      --apply collapsed 1967; confirm re-run 0/exit 0; post-state
      verified in SQL (700 visible, one is_latest per case, chains
      re-threaded, case aggregate runs=2 = "history 2 entries",
      updated_reason=repair). The web history surface render itself
      belongs to the concurrent fix-history-matrix lane — the data
      state it renders is verified here.
