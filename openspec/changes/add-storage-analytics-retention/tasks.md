# Tasks — add-storage-analytics-retention

Status after the implementer lane + the sonnet fix-first round. The
proposal's task list (proposal.md) maps 1:1 below; items 7–8 remain
orchestrator-owned.

## Delivered

- [x] 1. usage_snapshots (org_id from day one) + the ledger-snapshot job —
      migration 00030 (`internal/db/migrations/00030_storage_analytics.sql`),
      snapshot writer + reader (`internal/ops/usage.go`), written by the
      quota job's phase E (gated `!DryRun`; dry-run writes no snapshot).
- [x] 2. Retention MODIFIED: pin rung (`testruns.pinned`, TTL + quota
      tiers exempt pinned runs; pin never un-hides or resurrects) +
      project overrides shorten-only (`Ladder.ShortenOnly`; a stale
      LONGER override CLAMPS to the org default with a loud warning —
      per-project self-heal, never an org-wide halt — the fix-first
      ruling; the clamp is whole: ladder and rules).
- [x] 3. Sweep: dry-run same code path; org keep-floor of 2 runs (built
      from `OrgKeepFloor`; shields the newest NON-LIVE runs — live runs
      never consume slots, hidden runs count; `, id DESC` tiebreaker);
      >50% projected deletion refuses without the dry-run confirm token
      (token binds to the projected run set); sweep-before-quota (quota
      job phase 0, `GraceDays: DefaultGCGraceDays` — the DELETE-intent
      grace window holds in the pre-quota sweep too); tombstones reused
      from the deletion machinery's purge path (tested tombstone→cascade
      →re-import-as-new-run).
- [x] 4. "Run purged" states: the state name is pinned (`purged`). Ops
      side delivered + tested (hidden≠retained; pin semantics; tombstone
      trail). The compare/history/gate SURFACES live in internal/query +
      internal/reports (parallel lanes; C3's pairing battery owns the
      wiring) — coordination item, see Open.
- [x] 5. Usage API (GET /api/v1/admin/usage, usage:read admin-plane,
      audited reads, cross-org/admin-boundary adversarial tests) + DB
      bytes probes (SQLite page_count*page_size; Postgres
      pg_total_relation_size; per-project row-proportional estimates,
      labeled). Pin/unpin API (testruns:write, audited, never un-hides).
- [x] 6. Analytics web view (`web/src/views/StorageView.vue` + nav/route
      + `web/src/api/usage.ts`, non-additive + estimate label laws) and
      the TUI read-only card (`:storage`, `internal/tui`).
- [x] fix-first round: pre-sweep GraceDays; dry-run snapshot gate;
      keep-floor from the constant + tiebreaker + live exclusion; refused
      quota sweep surfaces mass_deletion + confirm_token in its own
      summary/log; stale-longer-override clamp; the missing tests
      (tombstone+re-import, refused quota sweep, dry-run snapshot,
      stale-override clamp, blob_bytes_additive:false in the API test).

## Open

- [ ] openapi follow-up (BLOCKED on the parallel lane that owns
      `api/openapi-v1.json`): move the three undocumented routes
      (`GET /api/v1/admin/usage`, `POST …/testruns/{testRun}/pin`,
      `POST …/testruns/{testRun}/unpin`) from
      `undocumentedAPIPrefixes` (internal/server/routes_mux_drift_test.go)
      into `apiRoutes` (internal/server/openapi.go), run `just openapi`
      to regenerate the golden, and DELETE the prefix entries — all in
      one pass so the mux→table drift test and the golden regen land
      together.
- [ ] "run purged" state surfaces in compare/history/gate baselines
      (internal/query + internal/reports lanes; rides C3's battery).
- [ ] CLI `--confirm` flag for `testorama job run gc` (commands plane;
      today the token travels via the one-shot TESTORAMA_GC_CONFIRM env).
- [ ] 7. Docs how-to page + `docs/zensical.toml` nav + spec deltas
      (orchestrator-owned).
- [ ] 8. Review, fix round, commit, archive (orchestrator-owned).
