# Tasks: fix-defect-runs-parity

- [x] 1. One runs surface: the suggestion view adopts the confirmed defect's RunsTab (or the extracted shared core) - same grouping toggle (Test runs | Tests), same persisted preference, same row grammar (run identity, match-state chips, retry law, properties); DOM-parity spec suggestion-vs-confirmed
- [x] 2. UX polish pass from the opus review (layout rhythm, hierarchy, density) - not a redesign; copy laws hold
- [x] 3. Pattern re-triage: pattern save triggers the re-triage pass over the project's failures (move/recompute via the updated matcher; snapshot law preserved; idempotent via the wrote-gates); progress surface on the pattern editor + manual re-run action
- [x] 4. Regressions: suggestion-vs-confirmed parity spec; re-triage spec (edit pattern -> occurrence moves to the new defect, unaffected untouched, idempotent re-run); the runs-family specs stay green
- [x] 5. Gates: export TMPDIR=$HOME/.tmp-ci; cd web && pnpm vue-tsc -b && pnpm vitest run (full suite); go build ./... + go test ./internal/triage/ ./internal/server/ -run "Defect|Triage|Pattern" -count=1
