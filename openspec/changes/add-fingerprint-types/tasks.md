# Tasks

- [ ] 1. THE FACTS TABLE (fresh schema under rule 5; typed rows
      seeded at ingest — NO migration ladder): result_fingerprints (result_id, fp_type,
      hash) + the builtin top/bottom computation at ingest; the
      index; the migration (the existing single fingerprint backfills
      into typed rows)
- [ ] 1b. CLAIMS FOR EVERY TYPE (the review's X7 — without it a
      flip over-splits): whenever a defect gains a member (confirm,
      confirm-into, attach, merge) write registry rows for EVERY
      stored type's hash of that member; defects.fingerprint and
      uq_suggestions_live_fp gain fp_type
- [ ] 2. THE TYPED REGISTRY: (project, fp_type, hash) -> defect; the
      matching-settings type selector (the anchor knob becomes one);
      auto as the rule over stored types
- [ ] 3. THE PLUGIN HOOK: BATCHED per ingest batch, in the async
      consumer NEVER the ingest tx; timeout/plugin-down stores
      builtin types only + falls back to builtin matching while
      unavailable (logged); a hung-plugin adversarial test; the
      type registration + settings gate; a worked example plugin
- [ ] 4. THE RELATED SURFACE: the alternate-anchor query on the
      defect detail (read-time)
- [ ] 5. THE BACKFILL RETIREMENT: the knob flip changes matching
      only; the old fold pass deleted; adversarial tests
- [ ] 5b. RETENTION: result_fingerprints rows reclaimed with their
      results (the GC ladder)
- [ ] 6. Gates: (the millions bar: N rows per FAILING result only);
      a docs task per rule 6; the millions bar (N inserts per failure bounded by
      registered types; point reads); go suites red-first; OpenAPI;
      vocabulary
