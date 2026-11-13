# Tasks: fix-upload-dedup

- [x] 1. The ingest law: per-run file-content dedup (sha256 within
      the testrun; parse + skip + honest deduped count in the
      response)
- [x] 2. The repair: one-off collapse command (dry-run default,
      --apply; keep earliest per identity; recompute aggregates +
      case reconcile)
- [x] 3. The repro tests: same-directory-twice (imported 0, deduped
      N); real-retry still lands; the repair idempotent
- [ ] 4. Gates: just testf the ingest/upload ITs; the repair run on
      a DB copy; the visual check (history 2 entries on the owner's
      case after repair)
      — testf + command/test batteries green (below); the visual
      check on the owner's live DB copy is the operator's step after
      merge (the web lane owns the history surface this week)
