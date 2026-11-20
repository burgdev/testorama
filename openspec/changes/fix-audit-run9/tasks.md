# Tasks

- [x] 1. MED: the mapped-link org gate (DefectOrg compared on the
      mapped branch; LinkByIssue org-scoped or gated after resolve);
      the name-reuse opener (DeleteAPI cleans or archives
      tracker_issues mappings, or ReplaceAPI refuses a name with
      surviving foreign mappings) — red-first adversarial: org A's
      defect untouchable via org B's same-named webhook
- [x] 2. LOW: the denyAudit tenant stamp restored
- [x] 3. LOW: the SSE testrun topic org-scoped (the replay sibling's
      fix pattern)
- [x] 4. LOW: the messages/traces dictionary GC quota (the
      rate-limiter bucket's fix shape); FIX ROUND: the sweep honors a
      24h grace window on created_at (migration 00050, both dialects,
      stamped by the ingest writer and the 00044 backfill) — the
      Postgres DO NOTHING-reuse TOCTOU (a concurrent READ COMMITTED
      sweep deleting a just-referenced pre-existing row, leaving a
      committed result's message_id/trace_id dangling) is closed by
      construction; the false "dead by construction, never mid-ingest"
      comment corrected
- [ ] 5. Gates: go build/vet + the touched packages' suites + the
      security sweep tests; vocabulary
