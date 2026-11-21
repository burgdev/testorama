# Tasks

- [ ] 1. THE FACTS TABLE: result_fingerprints (result_id, fp_type,
      hash) + the builtin top/bottom computation at ingest; the
      index; the migration (the existing single fingerprint backfills
      into typed rows)
- [ ] 2. THE TYPED REGISTRY: (project, fp_type, hash) -> defect; the
      matching-settings type selector (the anchor knob becomes one);
      auto as the rule over stored types
- [ ] 3. THE PLUGIN HOOK: the fingerprint method on the platform;
      the type registration + settings gate; a worked example plugin
- [ ] 4. THE RELATED SURFACE: the alternate-anchor query on the
      defect detail (read-time)
- [ ] 5. THE BACKFILL RETIREMENT: the knob flip changes matching
      only; the old fold pass deleted; adversarial tests
- [ ] 6. Gates: the millions bar (N inserts per failure bounded by
      registered types; point reads); go suites red-first; OpenAPI;
      vocabulary
