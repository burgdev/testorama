# Tasks

- [x] 1. The opus review's six findings, with proof: the pool's clocks (P1); the comment that overclaimed; the temp-dir leak (red at HEAD's file, green after); the parent `FailNow` from subtests (shown before and after); the header that overclaimed; the two extra codegen items (red with the ban disabled). ZONE: the two missed files.
- [ ] 2. Ruling 1 in the e2e soak: the accounting invariant, the counts logged. ZONE: `cmd/testorama/sandbox_worker_e2e_test.go`. ORACLE: a staged break of the warm path (an arm that exits after one job) goes red; the runs under load go green.
- [ ] 3. Ruling 2 in the e2e soak: `MatchTimeout` widened, the reason beside it.
- [ ] 4. Rulings 1 and 2 in the sibling. ZONE: `cmd/testorama-srv/sandbox_worker_test.go`. Its free-headroom assertion untouched. ORACLE: the same staged break goes red; a run under load goes green with the headroom assertion still asserted.
- [ ] 5. The e2e binary's own temp dir, removed at exit (a pre-existing leak, from the new `TestMain`; `e2e_test.go` itself not edited). ORACLE: the count of `testorama-e2e-bin-*` dirs is unchanged across a run.
- [ ] 6. The gates: gofmt; `go vet ./cmd/...`; in an isolated copy, the e2e soak three times and once under load, the sibling once, the adversarial list once; the durations reported.
- [ ] 7. The re-review (sonnet).
- [ ] 8. Land by pathspec, then the dated correction note in the archived change (`oracle-sweep.md` §3 said "codegen ×1", now ×3; the two files; the cause).
- [ ] 9. Archive.
