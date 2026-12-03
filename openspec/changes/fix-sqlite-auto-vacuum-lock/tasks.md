# Tasks: fix-sqlite-auto-vacuum-lock

- [ ] 0. THE OPUS SPEC REVIEW (two rounds at most).
- [ ] 1. THE FIX (zone: `internal/db/db.go` (the two DSNs, the comments at the DSN and at Migrate's conversion), `internal/query/querycount_test.go`'s `sqliteTestReadDSN` (the read-DSN mirror, dropped in lockstep), the pins): R-V1 and R-V2 as ruled — pin (a) RED FIRST, then GREEN; pin (b) with its write-DSN mutant RED; `just dev test '.' ./internal/db/...` (the package's suite), `dev lint` once, the vocabulary gate.
- [ ] 2. THE SONNET REVIEW (product code: the database layer).
- [ ] 3. THE MASTER LANDS; archived. The db-template routing lands after.
