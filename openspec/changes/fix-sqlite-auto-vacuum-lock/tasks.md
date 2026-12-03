# Tasks: fix-sqlite-auto-vacuum-lock

- [ ] 0. THE OPUS SPEC REVIEW (two rounds at most).
- [ ] 1. THE FIX (zone: `internal/db/db.go`, the migration step's pragma
      list, the pin): R-V1 and R-V2 RED FIRST (a short busy timeout),
      then GREEN; `just dev test '.' ./internal/db/...` (the package's
      suite), `dev lint` once, the vocabulary gate.
- [ ] 2. THE SONNET REVIEW (product code: the database layer).
- [ ] 3. THE MASTER LANDS; archived. The db-template routing lands after.
