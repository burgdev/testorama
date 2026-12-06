# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". The spec exists and is reviewed BEFORE
implementation (the fallback profile's verdict now, opus's confirmation
at 13:50 — A6); a fresh-context CODE REVIEW follows the last
implementation task — sonnet, because the change carries product code
(design R7; Hard rule 2's tier), the test-only zones riding the same
review; fix-first verdicts get a fix round. Implementers never commit;
the master lands by strict pathspec and re-checks the committed tree.
Commands go through the devtool (`./devtool test '<Name>' ./internal/server`,
`GOFLAGS=-p=4 GOMAXPROCS=4`; `dev lint` ONCE, at the end; `just check` is
the master's); raw `go test` is forbidden in a lane; never the whole
server package in a lane. Every task names its ZONE (design section 3)
and its ORACLE. THE OWNER'S WORDS ARE THE WHY, carried verbatim in the
design: no further ruling is owed but R6a's, which the master ruled (A),
the owner free to overturn (design R6a); the deferred items are NAMED in
design section 4, none dropped. THE ORDER: tasks 1 to 10 are independent
(seventeen test files, one product file, one recipe, disjoint zones).
SECURITY-CRITICAL SURFACES: the compare's maintainer view (task 6) — a
`show=hidden` read; the review reads it at its tier. Vocabulary law:
`testrun`/`testcase` (the gate's grep stays 0); the word that means "to
start" spelled l-a-u-n-c-h appears nowhere in this change. THE REDS at
HEAD: the T1 record's seventeen (design section 1). THE LAW that runs
through the change: design section 0 (no wall-clock window a test cannot
hold).

- [x] 0. THE SPEC REVIEW OF RECORD. The fallback profile's verdict now
      (GLM, a FALLBACK VERDICT), opus's confirmation at 13:50. It rules
      on design R1 to R11 and section 4's R12; the wall-clock law
      (section 0); the archive-method artifact's law (R2: the named skip,
      the counter, TestMain's exit); R7 fixed HERE as the one product
      change (or routed, with its test's honest marking until it lands);
      R4's refusal table against web-ui-dashboards' requirement; R6b
      against the ruling of 2026-11-24 and R6a against the master's
      ruling (A) and the `web-ui-defects` delta it carries; the recipe
      change and its delta (section 6). It re-reads the cited symbols
      against the tree and the T1's logs. ZONE: none, a reading.
      ORACLE: the review record; `npx --no-install openspec validate
      fix-server-red-set-2 --strict` ends `Change 'fix-server-red-set-2'
      is valid`.
- [x] 1. THE ORG-STAMP INVENTORY (zone A:
      `internal/server/it_orgs_tenancy_test.go` alone). R1: the two
      `instance-gate` entries for `GET`/`PUT /api/v1/config/link-types`;
      the stamp battery's two probes (the surface `link types`) and the
      `link_types` census row. ORACLE: `TestOrgStampLaneInventory` green
      (both lanes seen, the stale check quiet); `TestOrgsStampCarryingLanesEnforced`
      green with the two probes answering the uniform 403. THE NAMED
      MUTANTS, each red where R1 says and restored byte-identical after:
      M1 the entries removed (two `INVENTORY GAP` lines); M2 the gate
      dropped from `handleLinkTypesList` in a SCRATCH COPY
      (`link-types list: org-stamped narrow key = (200, …)`). `dev lint`
      once at the lane's end.
- [x] 2. THE ARCHIVE-METHOD ARTIFACT (zone B:
      `internal/server/it_security_usercontent_test.go`, `export_test.go`,
      `baseline_db_test.go`). R2: `skipWithoutBundle(t)` and the counter
      through the bridge; TestMain's post-run check (the bundle embedded
      and the counter above zero → exit 1, the message naming the test)
      and the counts' line carrying the skip count when the bundle is
      absent. ORACLE: WITHOUT the bundle (no `web/distembed_gen.go` at
      compile — the lane's clone's default; THIS worktree carries the
      bridge) the test SKIPs with `web-dist-not-embedded` and the binary is
      `ok`; WITH the bundle (task 3) it runs and is green.
      THE NAMED MUTANTS: M1 the gate removed, the bundle absent (the
      T1's five messages); M2 the gate widened to an unconditional skip,
      the bundle embedded (TestMain exits 1 naming the test); M3 the
      extras dropped from `uiCSPWith` in a SCRATCH COPY, the bundle
      embedded (red at the three SPA directives). `dev lint` once.
- [x] 3. THE OWED PROOF, the bundle built (zone: none in the tree; the
      clone's `web/dist`). THE LEDGER'S OWED LINE ("NOT PROVEN green with
      the bundle"): `just web build` in the clone (through the compile
      slot), then the focused `TestSecurityUserContentCSPExtras` through
      the devtool — GREEN against the built shells, recorded; the clone's
      `web/dist` is never committed (git-ignored). ORACLE: the focused
      run's `ok` line with the bundle embedded; task 2's M2 and M3 read
      on the built binary.
- [x] 4. THE MATRICES' SEED (zone C:
      `internal/server/it_foreign_id_matrix_test.go` alone). R3:
      `fmSeeds.pluginID`, the `idOwner` entry, the body and the
      documented accept for `PUT …/custom-patterns/plugin-opt-ins/{id}`.
      ORACLE: `TestForeignIDMatrixIT` green, the completeness error gone,
      the count still 150, all resolved; the Postgres twin green where a DSN stands
      (its skip otherwise, its reason unchanged). THE NAMED MUTANTS: M1
      the seed removed (today's two lines); M2 the handler refusing an
      unregistered id with 404 in a SCRATCH COPY (`documented accept
      200`). `dev lint` once.
- [x] 5. THE RBAC WALK (zone D: `internal/server/it_rbac_test.go`
      alone). R4: the project spliced by the sweep's idiom; the
      unexpanded-pattern guard; `rbacHandlerRefusals` with its one entry
      (`POST /dashboards`, developer, `dashboard-scope-forbidden`) and
      the `STALE LAW` guard. ORACLE: `TestRBACRouteTableRoleColumns`
      green against the real project (the scratch's corrected walk read
      `ok`, `rbac-fixed-walk3.log`); the `reached` floors stand.
      THE NAMED MUTANTS: M1 the splice removed (the six detector lines
      AND the guard); M2 the entry removed (`ROLE COLUMN: POST
      /dashboards refused 403 for developer`); M3 `mayCreate(scope)`
      always true in a SCRATCH COPY of `internal/query/dashboards.go`
      (`ROLE COLUMN LAW`). `dev lint` once.
- [x] 6. THE COMPARE'S MAINTAINER VIEW (zone G — THE PRODUCT CHANGE:
      `internal/query/compare.go`; `internal/server/it_compare_test.go`
      read, no edit expected). R7: under `showHidden` `compareRows`
      drops the `is_latest` filter and the MAX(seq) dedupe keeps the
      newest row per pairing key; the ordinary view and the run gates
      untouched. ORACLE: `TestCompareAdversarialIT` green at `:369`
      and every other leg; `internal/query`'s compare tests green
      (`./devtool test 'Compare' ./internal/query`). THE NAMED MUTANTS,
      each in a scratch copy and restored: M1 the filter restored for the
      hidden view (`:369` red); M2 the `is_latest` filter dropped for the ORDINARY
      view (`internal/query` reds, `compare_test.go:186`; the server IT is green).
      The DONE note quotes the diff of the one function. `dev lint` once.
- [x] 7. THE LIVENESS SIX (zone E:
      `internal/server/it_upload_lease_test.go`, `it_live_test.go`,
      `it_query_test.go`). R5: `sturdyLiveOpts`; `ageRunActivity`; the
      three shape tests on the sturdy set; the adversarial pair and the
      heartbeat test re-authored around the aging; the export lifecycle
      in two envs. ORACLE: the six green at `-count=3` alone
      (`./devtool test '^(TestUploadLeaseBeginAndRefusalShapes|…|TestExportJobLifecycle)$'
      './internal/server -count=3'`), none slower than today's
      (`lease-six-count2.log` for the before). THE NAMED MUTANTS, each in
      a scratch copy and restored: the lease leg dropped from
      `stalePredSQLite` (the pair's live leg reds); the heartbeat leg
      dropped (the heartbeat's live leg reds); `sweepExpiredLocked` a
      no-op (the expiry poll never sees 404); the `MaxJobs` check
      removed (`export B while A is live: want 429`). `dev lint` once.
- [x] 8. THE TWO RETIRED EXPECTATIONS (zone F:
      `internal/server/it_triage_signature_test.go`,
      `it_defectview_s0_test.go`). R6b (opens now): the re-triage leg
      asserts `retriageStarted == false` and the count 3, the arithmetic
      downstream shifted by one, the comments citing the ruling of
      2026-11-24. R6a (RULED (A) by the master, the owner may overturn;
      design R6a): the S0 leg asserts the pin AND this change carries
      `specs/web-ui-defects/spec.md` — MODIFIED "The registry bulk MERGE
      verb", its text verbatim but the THEN of "Many defects land in one
      survivor" ending "…and a non-representable union (opposite
      wildcards, a patternless target) is PINNED them just the same: every
      merge lands every non-survivor's occurrences in the survivor, the
      honest reason stated, and nothing re-enters triage". ORACLE:
      `TestDefectS0MergeAtomic` and `TestTriagePatternOverrideOwnershipE2E`
      green alone (both were red alone: `triage-five.log`) and at
      `-count=2`; `openspec validate --strict` valid with the delta. THE
      NAMED MUTANTS (scratch copies): the pin's `attachMatchTx` skipped
      (`the voided occurrence must pin to the survivor`); the pass
      restored after the commit and the flag true (red at the flag).
      `dev lint` once.
- [x] 9. THE WAITS (zone H: `internal/server/it_defectview_d0_test.go`,
      `it_triage_test.go`, `it_serverless_test.go`,
      `it_remoteimport_stream_test.go`, `it_test.go`). R8: `d0Settle`
      before every `d0Snapshot` bracket; the shared `eventually` bound
      8 s → 20 s. R9: the tus recovery's two `waitFor`s. R10: the
      streaming import's window 180 s. R11: `envTempDir(t)` for
      `newEnv`. ORACLE: `TestDefectD0CaseRuns`, `TestDefectD0PatternPreview`,
      `TestTusCrossInstanceRecovery` green alone and at `-count=5`;
      `TestCSVExportStreamAndJob` and every other `newEnv` test green;
      `TestRemoteImportStreamingBatches` green alone. THE NAMED MUTANTS
      (scratch copies): the case-runs GET writing one audit row (`case-runs
      wrote audit_log`); a preview writing one outbox row; `removeStaged`
      a no-op (the first wait); the stored event's emission dropped (the
      second); a scratch test leaving a file in its env dir (the cleanup
      reds naming it). `dev lint` once.
- [x] 10. THE RECIPE AND THE DELTA (zone I: `justfile`; this change's
      `specs/ci-release/spec.md`). Section 6: `_check-committed-full`
      installs the web dependencies and builds the bundle right after
      the extract, before `go build ./...`; the preamble, its own recipe
      `_server-bundle-state` (embedded | ABSENT, the skip's reason and
      the remedy, read from the bridge file `web/distembed_gen.go`),
      printed by `test-server` before `go test -list`; the delta as the
      design writes it (the requirement's law and its four scenarios
      verbatim, two sentences and two scenarios added). ORACLE: `bash -n
      justfile`; in a scratch extract of the clone `just
      _server-bundle-state` alone prints the ABSENT line, and after
      `just web build` there (through the compile slot; the recipe
      installs the web dependencies itself) the `embedded` line —
      `just test-server` has no focus valve, so a lane never runs the
      whole battery: the preamble in the battery's own output is the
      master's quiet-window re-read of T1 (task 11); `openspec validate
      --strict` valid; `bash scripts/check-vocabulary.sh` rc=0 on the
      staged paths.
- [x] 11. THE QUIET T1 RE-READ (the master's, in the quiet window; the
      committed tree after task 13's landing, or the lane's tree composed
      on the tip). The T1 record's method with the two new lines (the
      install and the bundle build in the extract): four shards, four
      `ok` lines, the `embedded` preamble in the battery's own output,
      the wall and the margins recorded. ORACLE: the T1 record of this
      change; a shard not `ok` is read and attributed before any
      further landing.
- [x] 12. THE CODE REVIEW (sonnet, fresh context, against the diff of
      tasks 1 to 10 and this spec). It reads: R7's one function (the
      maintainer view widened, the ordinary view pinned by M2); R2's
      counter and TestMain's exit (a skipping binary with the bundle
      embedded fails; the bundle's absence is visible); R4's entry
      against web-ui-dashboards' requirement; R5's aging against the
      finisher's predicate and the four mutants; R6's two legs against
      the two rulings; the settle's brackets and their two mutants; the
      zones (seventeen test files, one product file, the recipe; nothing
      else); the mutants' logs; the vocabulary gate. Fix-first verdicts
      get a fix round, then a short re-read. ORACLE: the review record.
- [x] 13. THE MASTER LANDS (zone: strict pathspec — the seventeen test
      files by name, all under `internal/server/`:
      `it_orgs_tenancy_test.go`, `it_security_usercontent_test.go`,
      `export_test.go`, `baseline_db_test.go`,
      `it_foreign_id_matrix_test.go`, `it_rbac_test.go`,
      `it_upload_lease_test.go`, `it_live_test.go`, `it_query_test.go`,
      `it_triage_signature_test.go`, `it_defectview_s0_test.go`,
      `it_compare_test.go`, `it_defectview_d0_test.go`,
      `it_triage_test.go`, `it_serverless_test.go`,
      `it_remoteimport_stream_test.go`, `it_test.go`; plus
      `internal/query/compare.go`, `justfile` and this change's
      directory, nothing else). `just check` on the working tree;
      commit; the committed tree re-checked; the change archived (the
      `ci-release` and `web-ui-defects` MODIFIED requirements folded
      into `openspec/specs/ci-release/spec.md` and
      `openspec/specs/web-ui-defects/spec.md`). THE LEDGER: the seventeen
      reds close with their dispositions (FIX, this change's hash; the
      four NAMED items of design section 4 entered by name; the
      archive-method artifact's proof recorded). The DONE note carries
      each pin's red at HEAD and green after, every mutant's red, the
      recipe's two lines, the T1 re-read's four `ok` lines. ORACLE: the
      committed tree green, the DONE note, `openspec validate
      fix-server-red-set-2 --strict` valid until the archive,
      `openspec archive` clean.
