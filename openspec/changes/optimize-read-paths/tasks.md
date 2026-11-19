# Tasks

- [ ] 0. THE OPUS REVIEW MUST-FIXES (fix-first verdict on the prior
      landing; each red-first, each pinned):
      a) OWNER DECISION (2026-11-19, verbatim): "We can have PG 16+ as
         requirement, not problem" — Postgres 16+ is the supported
         floor; PG 15 support explicitly dropped. Still add the
         subquery alias ') ranked' (one word, harmless, matches every
         other subquery in the codebase) and document the PG 16+ floor
         in DEVELOPMENT.md; no PG 15 compatibility work
      b) failures.go:157 — add AND r.message_key <> '' so the partial
         ix_results_message_key is actually used (today the census
         full-scans the project per chunk; EXPLAIN-verified) + an
         EXPLAIN pin; compute since only for the top-limit groups
      c) requirements.go:882-885 — pre-seed m.Cells[it.ID] = {} for
         every listed requirement (the wire dropped empty cells
         entries — API break under 'no functionality drops')
      d) service.go:2360 — same-batch twins anchor to the staged file's
         version+key (the in-batch landed set as hash->(version,key)
         map; the twin today lands noop v1 key="" breaking the anchor
         invariant and wedging GC on Delete("")); add the twin case to
         TestUploadNoopAnchorInvariant
      e) correct evidence.md's census claim (the 'one pass over
         ix_results_message_key' line is false as written)
- [ ] 1. The baseline: seed a scale fixture (multi-run, multi-status,
      labels, defects, dashboard windows); EXPLAIN the current hot
      paths (report tree, run totals, dashboard buckets, defect walks)
      — the before picture in evidence.md
- [ ] 2. REPORT LOADING: index/covering decisions landed (migration
      00049+) with planner pins; the tree build + run-detail wire
      measured before/after
- [ ] 3. AGGREGATIONS: the totals/count/bucket paths measured; covering
      or precomputed shapes where the planner shows heap loads
- [ ] 4. DEFECTS: the signature/occurrence/counts paths measured; keyset
      coverage landed where needed
- [ ] 5. DASHBOARDS: the widget window scans verified/extended; the
      grouping-join shapes
- [ ] 6. THE LEDGERED ITEMS: noop-row persistence stopped (anchor
      invariant respected) or BLOCKED with reason; fat-column narrowing
      the same
- [ ] 7. Gates: full suites green; no planner regressions (the 00048
      pins still green); vocabulary; evidence.md complete
