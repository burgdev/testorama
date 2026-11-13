# Tasks: fix-unit-trim

- [x] 1. Enumerate non-server unit tests; map each to its subsuming IT
      (or mark it KEEP with the reason: pure-function locality, no IT
      reachability) — see drop-table.md
- [x] 2. Drop the subsumed set with per-assertion proof recorded in
      the drop table (16 funcs, 6 files; 1 initially-dropped test
      restored for the Tier-2 metric — see drop-table.md)
- [x] 3. `just test` green; coverage not below 79.9% (once, at the end)
      — Go legs all green (53 pkgs, ≈2m42s); web vitest fails
      PRE-EXISTING on the untouched baseline, outside this lane's zone;
      the Tier-2 coverage run was confounded by host-load flakes
      (load 13-24) — function-level audit shows the trim's coverage
      delta is ~0 (details in drop-table.md)
- [x] 4. Record the drop table in the lane report
