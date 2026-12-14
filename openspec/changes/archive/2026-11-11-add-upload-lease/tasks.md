# add-upload-lease — tasks

## 1. Server

- [x] 1.1 Migration 00042: `testruns.lease_refreshed_at BIGINT` (unix ms,
      NULL = no lease ever opened); portable ALTER + Down.
- [x] 1.2 ingest: `Options.LeaseGrace` (0 → 15m, lockstep with the live
      manager's heartbeat timeout), `BatchRequest.Lease`
      (`X-Testrun-Lease: 1`), the in-transaction lease stamp on batches
      (carrying batches open-or-refresh while live; headerless batches
      refresh only a WARM lease — a cold lease + classic batch keeps the
      classic implicit finish, never a live-forever resurrection), the
      warm-lease suppression of the implicit batch finish (same-tx read),
      and `RefreshUploadLease` (begin/refresh; 404/409 refusal shapes;
      the `testrun.upload_started` outbox event on OPEN only).
- [x] 1.3 live: the finisher's activity MAX gains `lease_refreshed_at`;
      the heartbeat endpoint refreshes an open lease.
- [x] 1.4 query wire: `uploading` + `leaseRefreshedAt` on the runs
      list/detail rows (grace from the same heartbeat-timeout knob;
      server.NewWithOptions wires query.ExportOptions.LeaseGrace and
      AlignLeaseGrace from cfg.HeartbeatTimeout — one knob everywhere).
- [x] 1.5 routes: `POST …/testruns/{testRun}/upload-lease` (mux + auth
      table + OpenAPI entry + regenerated golden api/openapi-v1.json);
      batch handlers read `X-Testrun-Lease`; tus creation/PATCH/
      completion refresh an open lease where the mount feeds the same
      run (TouchLeaseIfOpen — never opens one).

## 2. CLI

- [x] 2.1 lease session helper (internal/commands/lease.go): begin
      (parse graceMs; nil lease on 404/409/transport error → leaseless
      degrade, never a failed upload), background refresh at grace/3
      (clamped [1s, 60s]; TESTORAMA_UPLOAD_LEASE_HEARTBEAT overrides,
      "0" disables the keeper), Close (idempotent join),
      TESTORAMA_UPLOAD_LEASE=0 disables the whole handshake (the
      old-client escape hatch: zero extra wire calls).
- [x] 2.2 lanes: batch lane (resolve → begin → batch+header → explicit
      finish, output parity from the finished view), tus lane (begin
      after resolve; the side heartbeater's beats refresh the open
      lease server-side; header on the small batch; explicit finish
      closes), URL stream lane (resolve+begin before the fetch; header
      on every batch via PostUploadBatchWithHeaders; snapshot then
      explicit finish at the tail; --resume zero-batch reuses the
      upfront resolve — one resolve per invocation).

## 3. Surfaces

- [x] 3.1 TUI: `uploading` word on the runs-table life column + detail
      chips (live accent; RunRow.Uploading/LeaseRefreshedAt +
      LifeWord()).
- [x] 3.2 Web runs list: `uploading`/`leaseRefreshedAt` in the wire
      types; table + card render dot + `uploading`; `ended?` suppressed
      for leased rows; duration ticks while uploading; SSE
      `testrun.upload_started` flips the row in place. (Report header
      NOT touched — its files are the live-tree-merge lane's zone; the
      wire carries everything that surface needs.)

## 4. Verification

- [x] 4.1 Focused suites: ingest lease tests (lease_test.go),
      server upload-lease IT (it_upload_lease_test.go: shapes, wire,
      carrying batch, adversarial pair), live finisher lease tests
      (lease_test.go), tus e2e liveness reworked for the lease era
      (positive arm gates on transfer completion; control arm runs the
      leaseless old-client shape), CLI e2e TestE2EUploadLeaseHandshake
      (finishReason=explicit + idempotent re-run), upload-stream unit
      contract (handshake wire + leaseless degrade), runs-family web
      specs (uploadingState.spec.ts, 22/22 with runStability +
      runIdentity), docs build (zensical strict).
- [x] 4.2 Adversarial regressions: TestLeaseOutlivesBatchQuietPeriods
      (refreshed lease outlives every timeout with NO batches — stays
      live + uploading; killed uploader lapses to finishReason=timeout
      inside the window) + TestLeaseRefreshDelaysTimeoutFinish (same
      law at the finisher unit level) + the warm/cold suppression pair
      in ingest.
- [x] 4.3 Lane gate equivalents: fmt clean, vet clean, `go build ./...`
      + thin build green, skill links OK, token lint + vocabulary OK,
      web specs + eslint green. NOTE: the full `just check` battery
      cannot complete on this box — the internal/server (and auth/ops/
      query) race suites exceed the 20m timeout from I/O slowness;
      verified IDENTICAL on the base committed tree (git archive HEAD:
      41 tests / 12m both trees) and pre-existing `just lint` red (322
      findings, present in untouched packages). Targeted race suites
      for every touched package are green (ingest 8.5s, live 6.9s,
      query 176s, tui 8.6s, auth scope/middleware 24s, server tus/
      live/lease/drift families 64s, cmd/testorama TestE2E 271s with
      one unrelated MCP flake that passes standalone).
