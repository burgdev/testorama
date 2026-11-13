# Tasks: fix-unit-trim

- [ ] 1. Enumerate non-server unit tests; map each to its subsuming IT
      (or mark it KEEP with the reason: pure-function locality, no IT
      reachability)
- [ ] 2. Drop the subsumed set with per-assertion proof recorded in
      the drop table
- [ ] 3. `just test` green; coverage not below 79.9% (once, at the end)
- [ ] 4. Record the drop table in the lane report
