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

- [ ] 8. Review, fix round, commit, archive (orchestrator-owned).

## Closed this pass (the four follow-ups)

- [x] openapi follow-up (was BLOCKED on the parallel lane that owned
      `api/openapi-v1.json`): the three usage/pin routes moved into
      `apiRoutes` (internal/server/openapi.go: UsageView + PinBody/PinOutcome
      schemas), the golden regenerated with `just openapi`, and the
      `undocumentedAPIPrefixes` entries DELETED in the same pass
      (TestMountedAPIRoutesAreDocumented green on the emptied list).
- [x] "run purged" state surfaces in compare/history/gate baselines:
      migration 00032 `run_purge_tombstones` + the sweep's tombstone write
      (purgeTestRunRows, one tx: insert-select then delete; dry-run writes
      nothing); compare answers 404 code `run-purged`; the case history
      answers page.state=`purged` (hidden ≠ purged; filtered empty stays
      silent); gate delta baselines skip with a purged-naming reason.
      Tests: TestCompareBasePurgedState, TestCaseHistoryPurgedState,
      TestCaseHistoryHiddenCarrierIsNotPurged, TestGateEvaluateMetricDelta
      (purged case), TestSweepWritesRunPurgeTombstones,
      TestPinnedRunNeverTombstonedByTTL.
- [x] CLI `--confirm` flag for `testorama admin job run gc` (commands
      plane): DefaultDeps.GCConfirm wins over the one-shot
      TESTORAMA_GC_CONFIRM env (flag beats env; env still works alone).
      Test: TestJobRunGCConfirmFlag (wrong env + right flag proceeds;
      reseeded world binds a fresh token).
- [x] 7. Docs how-to page (`docs/how-to/storage-analytics.md` — the
      storage view's label laws, the ladder + pin rung, the sweep guards
      + --confirm, the purged state, quota interplay) + zensical nav +
      how-to index + spec deltas (storage-ops MODIFIED ladder + ADDED
      tombstones/analytics; compare MODIFIED; query-api ADDED purged
      state; gates MODIFIED purged baseline).
