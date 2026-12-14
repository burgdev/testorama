# Design — fix-test-mechanics-batch-6

Measured on tip `575f55d5` (`~/.tmp-ci/tmb6-spec-logs/`). Zero edits
under `web/src` (A18: code review alone), zero migrations, zero skips,
sleeps, or widened deadlines. Code cited by symbol only (A4, zero line
numbers).

## 1. Item 1 — `d0Snapshot` vs Background `ops.Registry` Jobs

- **Diagnosis (`item1-baseline.log`, `item1-probe-21s.log`)**:
  `newTriageEnvRaw` leaves `config.Config.Roles` empty
  (`config.RunsJobs("") == true`), so `server.NewWithOptions` starts
  `ops.Registry` (`(*Server).startJobs` + `EnsureJob` registrations).
  Every tick writes `event_outbox` (`job.finished`, unconditionally in
  `(*ops.Registry).recordRun`) and `audit_log` (`actor="system"`,
  `action="job.run"` whenever `QuietWhen` is nil, false, or errored):
  `analytics-rollup` (`+5s`), `audit-prune` (`+15s`), `state-snapshot`
  (`15s`, `QuietWhen: nil`), `usage-refresh` (`15s` outbox + `60s`
  delayed audit), `milestone-pull` (`+25s`), `quota` (`+35s`, plus
  retention sweep), `gc` (`02:00` local), `textdict-gc` (`1h`), and
  `tus-janitor` (`1h`). Probe `item1-probe-21s.log` measured
  `default-roles` drifting `audit_log` `1 -> 2` (`+5.0s`,
  `analytics-rollup`) `-> 4` (`+15.0s`, `audit-prune` +
  `state-snapshot`) and `event_outbox` `23 -> 24 -> 27` (adding
  `usage-refresh`, `audit-prune`, `state-snapshot`), reproducing
  `precut10`'s `audit_log: 2 -> 3` at `20.71s`. Under `config.RoleAPI`,
  all 14 `d0Snapshot` keys stayed identical across `21.5s`
  (`audit_log 1 -> 1`, `event_outbox 23 -> 23`).
- **Design choice (why `RoleAPI` beats filtering or draining)**:
  Filtering `d0Snapshot` would weaken the read-only oracle (violating
  `fix-server-red-set-2` R8) and still let `audit-prune`/`quota`/`gc`
  mutate tables or contend on SQLite's write lock; draining inside
  `d0Settle` cannot quiesce infinite `15s` periodic timers. Setting
  `Roles: config.RoleAPI` in `newTriageEnvRaw` (before `cfgOpts`, matching
  `itVisEnv` in `internal/server/it_visibility_test.go`) disables
  `ops.Registry` at source while keeping `triage.Consumer`, `s.audit`,
  `s.tri`, `s.svc`, `s.q`, `s.lv`, and `s.trk` live and `d0Snapshot`
  100% unfiltered. Storing `srv *server.Server` on `triageEnv` lets
  `(*triageEnv).d0Settle` assert `!e.srv.RunsJobs()` up front. Audited
  all 13 files calling `newTriageEnv`/`newTriageEnvRaw`: zero touch
  `s.jobs`-gated routes.

## 2. Item 2 — Tenancy Matrix DNS Independence & `handleRemoteImport` Ordering

- **Diagnosis (`item2-baseline-pg.log`, `item2-probe.log`)**:
  `TestSecurityTenancyMatrixPostgres` reproduced the exact `precut10`
  red alone (`20.01s` on `POST .../remote-import`: `400`
  `ssrf-refused:unresolvable-host` on `"example.com"`, want `404`).
  Two independent defects compounded:
  1. `(*Server).acceptRemoteImport` calls `guard.CheckHost` before
     `(*Server).handleRemoteImport` calls `(*Server).importTargetRun`,
     contradicting `handleRemoteImport`'s doc comment and causing
     missing/foreign/closed run requests to trigger outbound DNS and
     answer `400 ssrf-refused` ahead of `404`/`409`. Zero tests in
     `internal/server/` expect `400 ssrf-refused` ahead of `404` on a
     missing/foreign run.
  2. `foreignMatrixRows` (`it_foreign_id_matrix_test.go`, shared by
     SQLite and Postgres matrices) and sibling `sweepBodies`
     (`it_security_sweep_internal_test.go`) embed live-DNS
     `http://example.com/...` URLs in `POST /testruns/{testRun}/remote-import`,
     `POST /remote-import`, and `PUT /schedules/{id}`.
- **Design**:
  1. Split destination pre-check out of `(*Server).acceptRemoteImport`
     into `(*Server).checkImportDestination(w, r, view, u) bool`. Keep
     `acceptRemoteImport` strictly local and network-free. Call
     `checkImportDestination` AFTER `importTargetRun` (`404`) and
     `lifecycle == "closed"` (`409`) in `handleRemoteImport`, and AFTER
     `len(ref) > importMaxRefLen` (`400 bad-ref`) in
     `handleProjectImport`.
  2. Replace the four parameterized `http://example.com/...` ownership
     probes (`POST /testruns/{testRun}/remote-import` and
     `PUT /schedules/{id}` in `foreignMatrixRows` and `sweepBodies`)
     with RFC 5737 `http://198.51.100.1/...` (`6.69 µs`, zero DNS,
     admitted by `netguard.Guard.CheckHost`), and set non-parameterized
     `sweepBodies["POST /remote-import"]` to loopback
     `http://127.0.0.1:1/nowhere` (matching sibling `POST /schedules`
     `http://127.0.0.1:1/x` so `TestRBACRouteTableRoleColumns` gets
     synchronous `400 ssrf-refused:private-ip`, zero DNS, zero enqueued
     jobs/TCP dials). Guard both tables with literal-IP checks
     (`net.ParseIP != nil`, anti-vacuous floors: `>= 2` non-private in
     `foreignMatrixRows`; `>= 4` in `sweepBodies` — `>= 2` non-private
     parameterized + `>= 2` private-refused project-enqueue).

## 3. Zone Map (6 Files, Disjoint)

- Item 1: `internal/server/it_triage_test.go`,
  `internal/server/it_defectview_d0_test.go`.
- Item 2: `internal/server/routes_remoteimport.go`,
  `internal/server/it_remoteimport_test.go`,
  `internal/server/it_foreign_id_matrix_test.go`,
  `internal/server/it_security_sweep_internal_test.go`.

## 4. Acceptance — Pins & Deterministic Single-Site Mutants

| Pin | Behaviour verified (parallel-safe, zero skips/sleeps/widened bounds) | Single-site mutant (must red deterministically) |
|---|---|---|
| P1 | `TestDefectD0CaseRuns` & `TestDefectD0PatternPreview`: `newTriageEnvRaw` boots `config.RoleAPI`; `d0Settle` asserts `!e.srv.RunsJobs()` and drains `triage.Consumer`; unfiltered `d0Snapshot` holds steady across both read-only handlers | `M1a`: drop `Roles: config.RoleAPI` in `newTriageEnvRaw` -> `d0Settle` reds immediately on `!e.srv.RunsJobs()`; `M1b`: plant rogue `s.audit.Record` (even `actor="system", action="job.run"`) in `handleDefectCaseRuns` -> `case-runs wrote audit_log` reds; `M1c`: plant rogue `event_outbox` insert (even `job.finished`) in `handleDefectPatternPreview` -> `preview wrote event_outbox` reds; `M1d`: plant rogue `UPDATE defects SET updated_at = updated_at + 1` in `handleDefectCaseRuns` -> `checksum:defects` reds |
| P2 | `TestRemoteImportRunOwnershipPrecedesDestinationCheck`: missing/foreign `{testRun}` with `http://127.0.0.1:1/nowhere` or `http://unresolvable.invalid/nowhere` answers `404 testrun-not-found`; closed owned run answers `409 testrun-closed`; live owned run and project-scoped route still answer `400 ssrf-refused:private-ip`; oversized `ref` on project-scoped route answers `400 bad-ref` before `CheckHost` | `M2a`: restore `guard.CheckHost` inside `acceptRemoteImport` ahead of `importTargetRun` -> missing/foreign/closed legs red with `400 ssrf-refused:*`; `M2c`: drop `checkImportDestination` from `handleRemoteImport` or `handleProjectImport` -> positive controls & `TestRemoteImportSSRFDefaultDeny` red (`202` vs `400`) |
| P3 | `TestForeignIDMatrixIT`, `TestSecurityTenancyMatrixPostgres`, `TestSecuritySweepForeignProjectIsolation`, `TestOrgsCrossOrgRouteSweep`, `TestRBACRouteTableRoleColumns` + literal-IP probe guards: all 4 parameterized probes use `198.51.100.1` (zero DNS, `CheckHost == nil`); both project-enqueue probes (`sweepBodies` `POST /remote-import` & `POST /schedules`) use `127.0.0.1:1` (zero DNS, `KindPrivateIP`, zero enqueued jobs/TCP dials); anti-vacuous floors (`>= 2` in `foreignMatrixRows`, `>= 4` in `sweepBodies`: 2 non-private + 2 private-refused) | `M2b`: restore `http://example.com/nowhere` or `http://example.com/x` in `foreignMatrixRows` or `sweepBodies` -> literal-IP guard reds immediately regardless of DNS state; `M2d`: swap `198.51.100.1` -> `127.0.0.1` on a parameterized probe, OR swap `127.0.0.1:1` -> `198.51.100.1` on `sweepBodies["POST /remote-import"]` -> two-class `netguard.CheckHost` guard reds immediately in both directions |
