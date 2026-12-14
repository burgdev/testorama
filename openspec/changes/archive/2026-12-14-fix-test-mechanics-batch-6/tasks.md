# Tasks — fix-test-mechanics-batch-6

Section 0 records the spec lane's measurements on tip `575f55d5` (clone
`~/.tmp-ci/tmb6-spec`, logs `~/.tmp-ci/tmb6-spec-logs/`). Sections 1 to
3 open ONLY after spec approval. Always export `TMPDIR="$HOME/.tmp-ci"`,
run Go tests and lint via the devtool (`./devtool test` / `./devtool lint`,
which own `scripts/compile-slot.sh` and `GOFLAGS=-p=4 GOMAXPROCS=4`;
never raw `go test` or nested compile slots), keep edits strictly inside
the 6-file zone map (zero edits under `web/src/`, zero migrations), and
introduce zero skips, sleeps, or widened deadlines.

## 0. Measure & Spec (done on tip `575f55d5`)

- [x] 0.1 Audit Item 1 (`internal/server/it_defectview_d0_test.go`,
      `internal/server/it_triage_test.go`, `internal/ops/usage_refresh.go`,
      `internal/ops/jobs.go`, `internal/ops/defaults.go`,
      `internal/server/jobs.go`, `internal/server/server.go`,
      `internal/snapshot/job.go`, `internal/triage/consumer.go`,
      `internal/tracker/plane.go`, `internal/live/manager.go`, and all
      13 `newTriageEnv` test files) and measure delayed background job
      writes (`item1-baseline.log`, `item1-probe-21s.log`: `default-roles`
      drifts `audit_log 1 -> 2 (+5.0s, analytics-rollup) -> 4 (+15.0s,
      audit-prune + state-snapshot)` and `event_outbox 23 -> 24 -> 27`,
      while `api-role` holds `1 -> 1` and `23 -> 23` across `21.5s`).
- [x] 0.2 Audit Item 2 (`internal/server/it_foreign_id_matrix_test.go`,
      `internal/server/it_security_tenancy_postgres_test.go`,
      `internal/server/it_security_sweep_internal_test.go`,
      `internal/server/routes_remoteimport.go`,
      `internal/server/routes_schedules.go`,
      `internal/server/routes_defect_issues.go`,
      `internal/netguard/netguard.go`, and all `it_remoteimport*_test.go`),
      reproduce `TestSecurityTenancyMatrixPostgres` live failure alone
      (`item2-baseline-pg.log`: `20.01s`, `400 ssrf-refused:unresolvable-host`
      on `"example.com"`), and probe `netguard.CheckHost` + handler order
      (`item2-probe.log`: `198.51.100.1` passes in `6.69 µs` with zero DNS;
      `unresolvable.invalid` and `127.0.0.1:1` currently return `400` ahead
      of `404` on missing/foreign `testRun`).
- [x] 0.3 Assemble `specs/test-strategy/spec.md` and `specs/ingest/spec.md`
      deltas via rooted `~/.tmp-ci/tmb6-spec-logs/build-deltas.py`
      (`0` lost words, `--check --root` verified on fail and pass), and run
      `openspec validate fix-test-mechanics-batch-6 --strict`,
      `scripts/check-vocabulary.sh`, `scripts/check-org-scope.sh`,
      `./devtool typos`, and A4 checks (`design.md <= 120` lines, zero
      `:line` citations).

## 1. Item 1 — API-role `newTriageEnvRaw` and `d0Settle` precondition guard

- [x] 1.1 In `internal/server/it_triage_test.go`, add `srv *server.Server`
      to `triageEnv`, default `cfg.Roles = config.RoleAPI` in
      `newTriageEnvRaw` BEFORE invoking `cfgOpts` (documenting the
      `ops.Registry` background-job isolation rationale, mirroring
      `itVisEnv` in `internal/server/it_visibility_test.go`), and populate
      `srv: srv` in the returned `&triageEnv{...}`.
- [x] 1.2 In `internal/server/it_defectview_d0_test.go`, add an upfront
      guard in `(*triageEnv).d0Settle` failing fast when `e.srv.RunsJobs()`
      is true (naming the `ops.Registry` background-job race), leave
      `(*triageEnv).d0Snapshot` completely unfiltered and unchanged, and
      update the doc comment on `d0Settle`.

## 2. Item 2 — `handleRemoteImport` gate order and DNS-free matrix probes

- [x] 2.1 In `internal/server/routes_remoteimport.go`, remove
      `guard.CheckHost` from `(*Server).acceptRemoteImport` so it performs
      pure-local validation only (updating its doc comment), extract
      `(*Server).checkImportDestination(w http.ResponseWriter, r *http.Request, view config.Imports, u *url.URL) bool`,
      call `checkImportDestination` AFTER `importTargetRun` (`404`) and
      `lifecycle == "closed"` (`409`) in `(*Server).handleRemoteImport`,
      and call `checkImportDestination` AFTER `len(ref) > importMaxRefLen`
      (`400 bad-ref`) in `(*Server).handleProjectImport`.
- [x] 2.2 In `internal/server/it_remoteimport_test.go`, add parallel-safe
      `TestRemoteImportRunOwnershipPrecedesDestinationCheck` verifying
      offline (zero public DNS):
      - missing and foreign-project `{testRun}` with
        `http://127.0.0.1:1/nowhere` -> `404 testrun-not-found`;
      - missing and foreign-project `{testRun}` with
        `http://unresolvable.invalid/nowhere` -> `404 testrun-not-found`;
      - closed owned `{testRun}` with `http://127.0.0.1:1/nowhere` ->
        `409 testrun-closed`;
      - live owned `{testRun}` with `http://127.0.0.1:1/nowhere` ->
        `400 ssrf-refused:private-ip` and zero persisted import jobs;
      - project-scoped `POST /api/v1/projects/{p}/remote-import` with
        oversized `ref` (> `importMaxRefLen`) and `http://127.0.0.1:1/nowhere`
        -> `400 bad-ref` before `CheckHost`, and valid `ref` with
        `http://127.0.0.1:1/nowhere` -> `400 ssrf-refused:private-ip`.
- [x] 2.3 In `internal/server/it_foreign_id_matrix_test.go`, replace both
      `http://example.com/...` probe URLs (`POST /testruns/{testRun}/remote-import`
      and `PUT /schedules/{id}`) in `foreignMatrixRows` with RFC 5737
      TEST-NET-2 `http://198.51.100.1/...`, and enforce an in-test guard
      (with anti-vacuous count >= 2) asserting every `/remote-import` and
      `/schedules` probe body URL host parses via `net.ParseIP` and passes
      `netguard.New(netguard.Options{}).CheckHost` without DNS.
- [x] 2.4 In `internal/server/it_security_sweep_internal_test.go`, replace
      the two parameterized `http://example.com/...` probe URLs
      (`PUT /schedules/{id}`, `POST /testruns/{testRun}/remote-import`)
      in `sweepBodies` with RFC 5737 `http://198.51.100.1/...`, replace
      non-parameterized project-enqueue `POST /remote-import` with
      loopback `http://127.0.0.1:1/nowhere` (matching sibling
      `POST /schedules` `http://127.0.0.1:1/x` so
      `TestRBACRouteTableRoleColumns` gets synchronous
      `400 ssrf-refused:private-ip` with zero DNS and zero enqueued
      jobs/outbound TCP dials), and enforce the two-class literal-IP
      guard on `sweepBodies` (all `net.ParseIP != nil`; anti-vacuous
      floors: `>= 2` non-private parameterized probes passing
      `netguard.CheckHost == nil` + `>= 2` private-refused
      project-enqueue probes refused as `netguard.KindPrivateIP`).

## 3. Mutation verification & lane gates

- [x] 3.1 Verify every named single-site mutant deterministically reds its
      pin in scratch edits and restore cleanly:
      - `M1a` (omit `Roles: config.RoleAPI` in `newTriageEnvRaw`),
      - `M1b` (rogue `s.audit.Record` with `actor="system", action="job.run"`
        in `(*Server).handleDefectCaseRuns`),
      - `M1c` (rogue `event_outbox` insert with `event_type="job.finished"`
        in `(*Server).handleDefectPatternPreview`),
      - `M1d` (rogue `UPDATE defects SET updated_at = updated_at + 1` in
        `(*Server).handleDefectCaseRuns`),
      - `M2a` (restore `guard.CheckHost` inside `acceptRemoteImport` ahead
        of `importTargetRun`),
      - `M2b` (restore `http://example.com/nowhere` in `foreignMatrixRows`
        and `sweepBodies`),
      - `M2c` (drop `checkImportDestination` from `handleRemoteImport` and
        from `handleProjectImport`),
      - `M2d` (both directions: swap `198.51.100.1` to `127.0.0.1` on the
        parameterized remote-import probe body in `foreignMatrixRows`, AND
        swap `127.0.0.1:1` to `198.51.100.1` on
        `sweepBodies["POST /remote-import"]`).
- [x] 3.2 Run focused verification via `./devtool test` (never raw `go test`,
      never nested `compile-slot.sh`; `TMPDIR="$HOME/.tmp-ci"`):
      - Item 1 D0 + triage families (`TestDefectD0`, `TestTriage`,
        `TestDefectView`, `TestResolutionPolicies`, `TestPatternUpdateOrder`,
        `TestDefectsFilter`, `TestResultDefects`, `TestFingerprintFormula`),
      - Item 2 remote-import + tenancy matrices + sweep + RBAC + cross-org
        (`TestRemoteImport`, `TestForeignIDMatrixIT`,
        `TestForeignIDHiddenAndDeletedSweeps`,
        `TestSecurityTenancyMatrixPostgres`,
        `TestSecuritySweepForeignProjectIsolation`,
        `TestRBACRouteTableRoleColumns`, `TestOrgsCrossOrgRouteSweep`,
        `TestSchedules`),
      - `openspec validate fix-test-mechanics-batch-6 --strict`,
        `build-deltas.py --check --root`, `bash scripts/check-vocabulary.sh`,
        `bash scripts/check-org-scope.sh`, `./devtool typos`, and
        `./devtool lint` once at the end; confirm empty diff under
        `web/src/` and `internal/db/migrations/`.
