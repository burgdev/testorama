# Tasks: fix-unit-trim

- [x] 1. Enumerate non-server unit tests; map each to its subsuming IT
      (or mark it KEEP with the reason: pure-function locality, no IT
      reachability) — see drop-table.md
- [x] 2. Drop the subsumed set with per-assertion proof recorded in
      the drop table (17 funcs, 6 files)
- [x] 3. `just test` green; coverage not below 79.9% (once, at the end)
      — Go legs green; web vitest fails PRE-EXISTING on the untouched
      baseline (3 specs), outside this lane's zone
- [x] 4. Record the drop table in the lane report
