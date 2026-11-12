# Tasks: add-audit-followups

## 1. Audit noise (job.run clock noise)

- [x] `ops.Job.QuietWhen` predicate: an OK run whose summary matches is a
      quiet no-op and writes NO job.run audit row; failures always audit;
      the job.finished event still lands (windowed, metrics-fed)
      (`internal/ops/jobs.go`).
- [x] `schedule.tick` registers `QuietWhen: due==0 && fired==0` — the 30 s
      no-op pass stops auditing (~2.9k rows/day retired)
      (`internal/server/routes_schedules.go`).
- [x] Adversarial regression `TestQuietWhenAuditNoiseLaw`: no-op OK pass →
      0 audit rows + 1 event; firing pass → audited; FAILED pass in no-op
      shape → audited (`internal/ops/jobs_test.go`).
- [x] Confirmed audit-prune bounds the rest: hourly job, `DELETE FROM
      audit_log WHERE created_at < cutoff` at the retention default 180 d
      (`internal/ops/defaults.go` pruneAudit; spec 09).

## 2. The finisher claim race (upload-lease review note)

- [x] The staleness predicate (last-activity MAX: creation, latest batch,
      heartbeat property, lease refresh `< cutoff`) is now ONE shared
      constant used by BOTH the stale SELECT and the claim UPDATE —
      alias-free so SQLite's un-aliasable UPDATE target carries it
      (`internal/live/finisher.go` stalePredSQLite/Postgres).
- [x] `finishTestRun` claims with `WHERE id = ? AND lifecycle = 'live' AND
      <stale-pred>` using the sweep's own cutoff: a lease/heartbeat
      refresh landing between SELECT and claim makes RowsAffected 0 — the
      run stays live, no spurious timeout.
- [x] Race pinned deterministically: `TestClaimRespectsLateRefresh` (10 s
      core so the background finisher cannot interfere; explicit 500 ms
      cutoff; refresh-then-claim → live, no event; still-stale control →
      finished/timeout) (`internal/live/lease_test.go`).

## 3. The three instance-wide Def(name) lookups (audit-4 round-2 residual)

- [x] `tracker.Store.Def(ctx, org, name)`: org-scoped (file layer + the
      org's API rows; "" = the operator's instance scope). API rows are
      org-stamped (`Def.Org`, never serialized) for effect-bearing gates
      (`internal/tracker/store.go`, `def.go`).
- [x] Route site `routes_defect_issues.go` resolveCreateTracker: scoped to
      `s.org(r)` — a foreign org's tracker name is indistinguishable from
      nonexistent (name-normalized ghost-twin byte-identity + own-org 409
      control + never-called tripwire: `TestTrackerNameResolveOrgScopedGhostTwin`,
      `internal/server/it_tracker_orgscope_test.go`).
- [x] Webhook site `tracker/webhook.go` HandleWebhook: per-site ruling —
      name resolution stays instance-wide (public mount, no caller org;
      trackers.name is a global PK; the HMAC over the def's own secret is
      the auth), but the MARKER ADOPTION path is now org-gated: an
      API-layer def adopts only defects in its own org; file-layer defs
      (Org "") stay deployment-wide. Regression:
      `TestWebhookMarkerAdoptionOrgGated` (`internal/tracker/orgscope_test.go`).
- [x] Job-lane site `tracker/plane.go` runJob: resolves the def inside the
      DEFECT's org (defect → project → org via `Store.DefectOrg`); a
      foreign def — including a name freed by delete and re-created by
      another org — answers "was removed" and never acts. Regression:
      `TestRunJobDefectOrgScoped` (foreign + freed-name refusals, own-org
      controls) (`internal/tracker/orgscope_test.go`).

## 4. Rebind sweep repo-wide

- [x] Walker upgraded with two proof shapes the old exclusions hinged on:
      local Rebind closures (`q := func(s string) string { return
      s.db.Rebind(s) }`), Rebind method-values (`q := s.db.Rebind`),
      Rebind-assigned vars, and a package-level call-graph FIXPOINT
      proving parameters receive rebound material at every in-package
      call site (`internal/server/it_postgres_rebind_sweep_test.go`).
- [x] Coverage extended to every SQL-executing package (19 total:
      triage, orgs, query, auth, reports, db, ingest, server, ops,
      tracker, snapshot, metrics, live, case, schedule, notify, config,
      plugin, obs — commands censused, zero sites).
- [x] Two live specimens found + fixed + pinned by name:
      `tracker/plane.go tailOnce` (cursor check `?` literal — the tracker
      tailer failed on Postgres past the first event) and
      `db/backfill.go runStorageV2Backfill` (marker read + done write —
      the storage-v2 content backfill failed at boot on Postgres; zone
      cross flagged in the lane report).
- [x] Reasoned dynAllow exceptions pinned per package (orgs orgRefTables,
      ops sweepBlobs + ProjectDBBytes, live listenOnce +
      ensureNotifyTrigger) with the WHY in place.
