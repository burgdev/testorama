# fix-b5-tier3 evidence — the profile, the named seams, the deltas

All probes run on this machine (20-core, 31GB, NVMe), 2026-11-16/17,
sequential, same shape both sides. Throwaway artifacts under `.review/`
(gitignored): `tier3-probe.sh`, `tier3-before/`, `tier3-after/`,
`tier3-cpu/`, `tier3-shared/` (regenerable).

## The shape

The judgment's Run B (the FABLE-corrected prime-suspect shape):
**50,000 results, every historyId distinct → 50,000 distinct cases**,
6 labels, 3 steps, failures carry message+trace, 1 attachment per 8
results (`.review/block5-gen-results.mjs`, 56,250 files, 63.4 MiB).
One `testo upload --results-dir` with **default chunking** (2,000
files/chunk → 29 committed batches against one testrun).

Two instruments:

- **Server probe** (`.review/tier3-probe.sh`): throwaway sqlite+fs
  server (auth=none), a concurrent SSE subscriber on the project topic,
  `/metrics` writer-hold histogram, rc + error scan. BEFORE binary
  built from the pristine tree (the script's first act), AFTER from the
  lane's tree.
- **Go probe** (`internal/ingest/commit_probe_test.go`,
  `TESTORAMA_TIER3_PROBE=1`): the same shape driven through
  `IngestBatch` against a file-backed SQLite DB — per-chunk walls, with
  `-cpuprofile` for the seam naming.

## 1. The profile — the seam, named (BEFORE, cpu-before.out)

Go probe BEFORE (pristine ingest path): **TOTAL 1275.3s**, 29 chunks,
p50 38.37s / p95 **79.21s** / max 81.71s / avg 43.98s — the per-chunk
hold grows ~linearly with the run's accumulated rows (chunk 1: 8.65s →
chunk 25: 79.21s): an O(accumulated) term per chunk, quadratic total.

CPU (919.51s samples over the 1277s run):

| seam | cum | % of total |
|---|---|---|
| `(*Service).latestResultForCase` (the per-case retry-chain probe) | **830.50s** | **90.3%** |
| `(*Service).storeAttachments` (post-commit, outside the hold) | 19.88s | 2.2% |
| `(*Service).resultIDForFile` (inside storeAttachments) | 8.86s | 1.0% |
| `(*Service).latestRegistryTx` (per-file registry probe) | 6.83s | 0.7% |
| `testcase.Maintain` (per-case layer) | 5.79s | 0.6% |
| `(*Service).emit` (ALL outbox INSERTs) | 4.92s | 0.5% |
| `(*Service).ensureCase` | 4.78s | 0.5% |

`recountTx`/`RefreshVerdict`/`textDictID`/`labelValueID` do not appear
in the top 300 nodes (each ≤0.3%).

**Why the probe is quadratic** — confirmed on the probe DB:

```
EXPLAIN QUERY PLAN SELECT id FROM test_results
 WHERE testrun_id = ? AND case_id = ? ORDER BY seq DESC LIMIT 1
→ SEARCH test_results USING INDEX ix_results_testrun (testrun_id=?)
```

The planner serves the ORDER BY from `ix_results_testrun
(testrun_id, seq)` and walks the run's whole index filtering `case_id`
per row — for a NEW case (no row exists) that is the ENTIRE run's
index, per case, per chunk: O(run rows) per case ⇒ quadratic across
chunks. At the 50k-distinct-case shape every case is new — this is the
~5.5× per-testcase fan the correction predicted, isolated to one query.

## 2. The slimming (internal/ingest/service.go)

The fix batches the per-case lookups ("precompute the lookups"):
`commitBatch` resolves the batch's distinct cases first (first-sight
order unchanged — the testcase.first_seen emission order is
deterministic and identical), then seeds the whole retry-chain map with
`latestResultsForCasesTx` — one `SELECT case_id, id … WHERE
testrun_id = ? AND is_latest = 1 AND case_id IN (≤500)` per slice
(the IN-probe lands on `ix_results_case`, O(log n) per case), instead
of one run-walking probe per case. `ORDER BY seq` keeps the map write
deterministic; the 500-case slices respect every dialect's bind floor
(the same discipline recountTx's flaky marking uses).

Equivalence: `is_latest = 1` IS the case's current latest result in the
run by the visible-chain law (hide.go: a hidden row loses the flag and
the newest visible attempt takes it) — the batched read agrees with the
old `ORDER BY seq DESC` probe on every lawful state and never dangles
`retry_of` into a hidden row. The single-case probe is deleted (dead).

### Go probe AFTER (same shape, same machine)

| metric | BEFORE | AFTER | Δ |
|---|---|---|---|
| TOTAL wall (29 chunks) | 1275.3s | **257.5s** | **−79.8% (5.0×)** |
| avg per chunk | 43.98s | **8.88s** | −79.8% |
| p50 / p95 / max per chunk | 38.4 / 79.2 / 81.7s | **8.78 / 11.89 / 12.18s** | −77% / −85% / −85% |
| curve shape | 8.65s → 79.2s (growing ~linearly) | 7.94s → 7.66s (**flat**) | quadratic term eliminated |

Every future chunk of a live 50k run now costs the same as the first
(the ≤30s p95 bar holds with ~2.5× headroom at the worst shape).
After-profile: `latestResultsForCasesTx` does not register in the top
nodes; the tx's remaining CPU is the per-file registry probe (0.7%) and
the outbox INSERTs (0.5%) — nothing worth a second slimming pass
(the #2 seam, storeAttachments, is post-commit and belongs to
B3-05/B5-04's lane).

## 3. Server probe — BEFORE vs AFTER (end-to-end, same shape)

| | BEFORE (pristine binary) | AFTER (lane binary) |
|---|---|---|
| upload rc | 0 | 0 |
| total wall | 1805.9s | **290.8s** (**6.2×**) |
| writer-hold sum (29 chunks) | 1682.6s | **215.7s** (**7.8×**) |
| per-chunk hold avg | 58.0s | 7.4s |
| hold buckets | 2≤10s, 7≤30s, 15≤60s, 29≤120s (p95 ∈ (60,120]) | **26≤10s, 29≤30s (p95 ≤10s)** |
| server errors | 0 | 0 |
| results / cases / labels | 50,000 / 50,000 / 300,000 | 50,000 / 50,000 / 300,000 |

(BEFORE wall is ~5% above the prior lane's clean artifact at this shape
— 1599.97s sum, `.review/curve-final.txt` — my run overlapped a few
focused test runs; both sides' relative deltas stand.)

## 4. B5-06 — the SSE frame counts (the subscriber's own tally)

| event type | BEFORE | AFTER |
|---|---|---|
| result.ingested | **49,947** | **0** |
| batch.ingested | 29 | **29** (exactly one per committed chunk) |
| total frames | 129,120 | 78,957 |
| testcase.first_seen | 40,834 | 49,730 |
| testcase.status_changed | 13,629 | 16,666 |
| attachment.stored | 10,220 | 12,497 |

The per-result flood is gone from the wire; the one-per-batch summary
rides (29 frames for 29 batches — the red test's contract, pinned by
`TestSSEOneFramePerBatch` and `TestTailAndReplayCoalesceResultFrames`).
first_seen / status_changed / attachment.stored are different event
families with their own consumers and are out of B5-06's scope (they
scale with distinct cases / attachments, not results; at the 50k
distinct-case shape they are ~1:1 — a follow-up could coalesce
first_seen bursts the same way if a consumer ever overflows). The
BEFORE subscriber also demonstrably lost frames to the 1,024-buffer
overflow (49,947 of 50,000 observed; the AFTER subscriber lost none —
every family's count is complete).

Red tests first: `TestSSEOneFramePerBatch` (server) and
`TestTailAndReplayCoalesceResultFrames` (live) were written and
confirmed RED on the pristine behavior (`live tail broadcast 500
result.ingested frames — the wire must coalesce to batch summaries`),
then greened by the tail+replay SQL filter (`event_type <>
'result.ingested'` — SQL-level, so one poll LEAPS past a 50k-row
commit burst instead of paging 1,000 rows per 200ms tick). The outbox
itself is untouched (triage consumer, notify router, tracker plane keep
their per-result rows — pinned by their suites); the replay window and
the buffer behavior are unchanged (dispatch law).

Consumer note: `testo watch`'s E2E readiness wait waited on
`result.ingested` and was updated to `batch.ingested`
(cmd/testorama/e2e_test.go — the only SSE consumer in the repo that
referenced the type). The web report view's live refresh already keys
on `testrun.progress` (still emitted, ≤1/s); the web arrivals feed's
per-result lines go quiet — a web-zone follow-up can key off
`batch.ingested` (noted in the report; web files are out of this
lane's zones).

## 5. Gates evidence

- `go build ./...` OK; `go vet ./...` OK; `gofmt -l cmd internal` = 0.
- Focused suites (race, `just testf`): internal/ingest FULL
  (`ok 313.906s` solo; `ok 408.472s` at tier2 flags), internal/live
  FULL (`ok 77.417s`), internal/server SSE family
  (`TestSSE*`: `ok 16.374s`), cmd/testorama `TestE2EWatchLive`
  (`ok 3.677s`), `TestTier3CommitProbe` PASS (the probe itself).
- `just docs build`: strict, `No issues found` (2.54s).
- **Pre-existing failures on this box, NOT this lane's** (each
  reproduced on a pristine `git archive HEAD` export, /var/tmp):
  - `internal/ops` `TestUsageSnapshotsOrgUnionAndTrend`
    (`storage_analytics_test.go:445: org trend: <nil> []` — identical
    on pristine).
  - `internal/query` `TestMessageSearchOwnerShapeEvidence` — a
    wall-clock perf bar (`best of 5 < 100ms`, fts_test.go:345) that
    blows under in-package load on this shared box (fails in-package on
    BOTH trees under load; passes solo on both).
  - `internal/server` `TestCompareAdversarialIT`
    (it_compare_test.go:369, identical on pristine).
  - The lease-timing family (`TestLease*`) flakes on both trees
    depending on fs speed and load (250ms grace vs inter-batch gap).
- **Zone conflict**: another lane is concurrently writing
  `internal/query/{service,tree}.go` + `tree_cache.go` (B5-08's tree
  cache) and `openspec/specs/ui-shell/spec.md` in THIS checkout — the
  full-battery/sharded runs pick up their in-flight work; full-package
  results beyond my zones are not attributable to this lane. Full
  clean-tree verification belongs to the orchestrator's
  `just check committed-full`.
