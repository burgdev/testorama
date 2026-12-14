# Performance metrics (Allure 3 perf files, run-anchored rows) — tasks

Slice 1 (ingest + run anchoring + surfaced trends; GUI = later web slice).
Spec source: proposal.md (user-approved 2026-11), researched from
allurereport.org/docs/performance-metrics.

## 1. Schema generalization (additive migration)

- [x] 1.1 Migration 00018: `metric_rows.scope` ('case'|'run', backfill
      `case_id=''` → run — the requirement-coverage population),
      `metric_rows.stop_at` (measurement end; 0 = carrier has no stop),
      `metric_run_summaries.scope` (same derivation),
      `metrics_config.better_json` (canonical map name → lower|higher),
      `ix_metric_summaries_run` for the run-surface lookups. result_id/
      case_id keep the '' sentinel instead of going nullable — see the
      migration header for the rebuild rationale.
- [x] 1.2 Decision recorded: run-anchored = `result_id=''`+`case_id=''`
      + `scope='run'` (NOT NULL columns stay; nullable would rebuild a
      retention-critical table in plain portable SQL for no query gain).

## 2. Ingest recognition (internal/importfmt — dirs, archives, streams)

- [x] 2.1 Perf-file matcher (`metrics.IsPerfFileName`: `*-perf.json`,
      `performance.json`) wired into the allure-results walk shared by
      directories, archives and streams; files emitted VERBATIM (base
      name + bytes) so they land in the testRun's raw store.
- [x] 2.2 Import report counts them (`Perf`), separately from `Ignored`;
      never fatal, never a format-gate.
- [x] 2.3 Report-tree formats (allure2-report, allure3-report) do NOT
      carry source perf files (no verified shape in the published trees)
      — documented limit, revisit if upstream defines one.

## 3. Extraction + summaries (internal/metrics)

- [x] 3.1 Strict parser per the doc: all of {id,key,value,start,stop}
      required (null = missing), non-numeric value ignored, per-entry
      counts, file-level errors skip the file only.
- [x] 3.2 `Extractor.ExtractPerf`: run-anchored rows (identity = the
      measured object's id as canonical `{"id":…}`, key → name, start →
      captured_at, stop → stop_at), behind the project toggle in BOTH
      auto and strict (declared carriers), cardinality-capped,
      deterministic ids, idempotent re-import no-op, changed-content
      replace.
- [x] 3.3 Summaries generalized to per-(scope, identity, name) through
      the SAME recomputeSummary — run rows summarize per (object, key);
      scope filter keeps the two populations from merging.
- [x] 3.4 Coverage-snapshot carve-outs preserved (admission bypass,
      summary namespace shared only on exact key collision).

## 4. Config parity + surfacing

- [x] 4.1 `better` (lower|higher) on metric config: validated, stored
      canonical (`better_json`), surfaced through the settings view.
- [x] 4.2 `QueryService.RunMetrics`: run-level keys with count/total/
      avg/min/max (per key, aggregated across objects), current
      per-object values (with source file), delta of the average vs the
      most recent EARLIER run carrying the key, worse/better verdict per
      the configured direction.
- [x] 4.3 Registry no longer counts run-anchored rows as cases; series
      endpoint gains an optional `scope` filter (both scopes stay the
      default — no fork).
- [x] 4.4 Docs: how-to section (perf files + better) in
      docs/how-to/metrics.md (page already in the zensical nav).

## 5. Wiring outside this lane's zone (FLAGGED — owner: ingest/server lanes)

- [x] 5.1 internal/ingest/service.go: the post-commit seam collects the
      batch's perf-named staged files and calls
      `metricx.ExtractPerf(ctx, projectID, testRunID, files)` right after
      `Extract` in `IngestBatch`'s process (--- 5c block; call shape pinned
      by TestPerfFileEndToEndRunAnchoredMetrics in internal/importfmt).
      WIRED in the fix round (review F8): the slice is no longer inert.
      (Was the add-project-properties lane's uncommitted workset — the
      orchestrator granted the seam edit with the fix escalation.)
- [x] 5.2 internal/ingest/requirements.go: the coverage-snapshot INSERT
      now writes `scope='run'` explicitly (fix round, review F2 — one-line
      cross-lane grant) so NEW coverage rows match the 00018 backfill;
      net pinned by TestRequirementCoverageSnapshotScopeRunRegistryHonest
      in internal/importfmt (fresh rows scope='run', registry case count
      honest). stop_at stays defaulted (0 = no stop concept) — the column
      default carries it.
- [ ] 5.3 Server/CLI surfacing of `RunMetrics` (testRun surface rows /  <!-- deferred: add-quality-gates (in flight) -->
      `test runs --json` additive fields) + openapi entry — additive,
      rides the query-route family when that lane frees.

## 6. Slice 2 (later, one feature for BOTH scopes)

- [ ] 6.1 Quality gates: metricMax + metricMaxDeltaPercent rules per  <!-- deferred: add-quality-gates (in flight) -->
      key, `better` decides "worse"; finish carries a gate outcome.
