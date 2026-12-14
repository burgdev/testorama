# Tasks

- [x] 1. The opus review's six findings, with proof: the pool's clocks (P1); the comment that overclaimed; the temp-dir leak (red at HEAD's file, green after); the parent `FailNow` from subtests (shown before and after); the header that overclaimed; the two extra codegen items (red with the ban disabled). ZONE: the two missed files.
- [x] 2. Ruling 1 in the e2e soak: the accounting invariant, the counts logged. ZONE: `cmd/testorama/sandbox_worker_e2e_test.go`. ORACLE: a staged break of the warm path (an arm that exits after one job) goes red; the runs under load go green.
- [x] 3. Ruling 2 in the e2e soak: `MatchTimeout` widened, the reason beside it.
- [x] 4. Rulings 1 and 2 in the sibling. ZONE: `cmd/testorama-srv/sandbox_worker_test.go`. Its free-headroom assertion untouched. ORACLE: the same staged break goes red; a run under load goes green with the headroom assertion still asserted.
- [x] 5. The e2e binary's own temp dir, removed at exit (a pre-existing leak, from the new `TestMain`; `e2e_test.go` itself not edited). ORACLE: the count of `testorama-e2e-bin-*` dirs is unchanged across a run.
- [x] 6. The gates: gofmt; `go vet ./cmd/...`; in an isolated copy, the e2e soak three times and once under load, the sibling once, the adversarial list once; the durations reported.
- [x] 7. Round 2: the jobs sized for inflation (ruling 4). The sibling's
  jobs shrink (forty jobs and the headroom assertion stay); the e2e
  soak takes a rotating slice of the golden keys per job, every key
  still covered. ORACLE: the measured quiet CPU per job times sixteen;
  green under fourteen burners.
- [x] 8. The re-review (sonnet) after round 2: APPROVED. Four nits: three comment lines were corrected at landing (the per-job figures now match the record; "a coin flip" became "near the limit"); the fourth, a rare leak in `e2e_test.go` when its build fails, is ledgered (outside this change).
- [x] 9. Land by pathspec, then the dated correction note in the archived change (`oracle-sweep.md` §3 said "codegen ×1", now ×3; the two files; the cause).
- [x] 10. Archive

Landed at `6197d73d` and verified on a pristine `git archive` of that
commit: `go vet ./cmd/...` clean, the e2e soak, the adversarial list and
the sibling soak green, and no e2e binary directory left behind. The
delta stays in the archive unsynced, like the earlier archives; the
owner may call for a sync.
