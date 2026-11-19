# Tasks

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
