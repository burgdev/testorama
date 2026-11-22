# add-ingest-batching — evidence

The oracle re-run (examples/synthetic/audit, fresh scratch) and the
growth-audit EXPLAIN probes. Baseline = the same worktree BEFORE the
change (the detection-policy lane's triage edits present in both runs —
the delta is this change alone).

## Ingest walls (the oracle)

| shape | baseline (calm) | after (final) | target | verdict |
| --- | ---: | ---: | ---: | --- |
| single-4000 (945 MiB, 12,582 files) | 142.1 s | **48.7 s / 41.0 s** (two runs, load 8-13 / 10-28) | ≤ 90 s (from 149 s) | **PASS ×2** (−66% / −71%) |
| single-4000-twin | 167.5 s | **51.3 s / 45.9 s** | (compare pair) | −69% |
| series 2000-shape (run 1) | 45.8 s | **15.0 s / 18.0 s** | ≤ 25 s (from 43 s) | **PASS ×2** (−67%) |
| budget-10000 | 337.9 s = 33.8 ms/result | **97.0 s = 9.7 ms/result** (load ~10-18) | growth clause below | **PASS** (−71%) |
| dedupe-reupload (byte-identical) | 117.9 s | **50.0 s / 50.9 s** | zero new blobs, byte-identical state | **PASS** on state: 8502 content hits, zero new blobs, identical verdicts (3374/278/228/120); wall −58% |
| live-600 (bonus, streaming lane) | 14.3 s | 7.0 s / 9.4 s | — | ~1.7× |

Final audit: **40/44 budgets PASS** — parity with the baseline's calm
40/44 (the 4 FAILs are the same load-sensitive report-status/census
budgets the baseline also failed).

### Run-to-run honesty (the shared box)

Three full audit runs were taken; the shared dev box is both loaded in
waves (sibling batteries + an out-of-repo build storm, loads 8-50) and
bimodal on disk phase — the dedupe re-upload (a path with ZERO raw
puts) also swung 192.9 → 130.1 → 50.0 s across runs, so per-change
attribution from audit walls alone would overclaim. The runs:

| run | code | load | single-4000 | twin | series-1 | dedupe | budget-10k |
|---|---|---:|---:|---:|---:|---:|---:|
| after (first) | pre raw-pool | 36→12 | 122.2 | 172.5 | 48.4 | 192.9 | 339.8 |
| after-calm | pre raw-pool | ~9-14 | 137.3 | 91.9 | 33.4 | 130.1 | 259.1 |
| **after-raw (final)** | raw stage pool | ~8-13 | **48.7** | **51.3** | **15.0** | **50.0** | **97.0** |
| after-raw2 (confirm) | raw stage pool | ~10-28 | **41.0** | **45.9** | **18.0** | **50.9** | (not reached) |

The structural facts that do not depend on disk mood: the retired
probe's round-trips are dead (growth table below), the attachments
pass's summed storage puts exceed its wall by the pool factor (6m17
summed vs 30.8 s wall at the 10k harness shape — the fsync waits
overlap), and the raw plane's serial put loop — the last serial blob
IO inside the store transaction — now stages on the same bounded pool
(task 3's stage workers; the store phase carried 12.5k serial
stage+fsync+rename round-trips at the 4000 shape). The state-diff
oracle (below) proves the deferred puts land byte-identical state.

## The growth clause (10k ≤ 1.3× of 2k, stamp OFF)

The committed harness, same fixture family, stamp off, back-to-back:

| shape | TOTAL | per result | load |
| --- | ---: | ---: | ---: |
| 2000 results | 38.97 s | 19.5 ms | ~39 (wave) |
| 10000 results | 2m38.4 s | **15.8 ms** | ~24 |

**Ratio 0.81×** — per-result cost does not grow with run size (the
10k shape amortizes better); the ≤1.3× clause holds with the skew
AGAINST the bigger run (its window was calmer). On the audit's real
server (stamp on): 9.7 / 7.5 = **1.29×** — also ≤ 1.3×.

## Behavior change (equivalence evidence, restated per the review)

- **What the committed STATE-DIFF oracle proves (determinism):** the
  identical cross-batch fixture (results → late attachments →
  registry read-back) ingested into TWO fresh worlds produces IDENTICAL
  structural state — attachment rows minus id/rid/stored_at, ledger
  refcounts+sizes, event_outbox type+name+dedup order, attachments_json
  retirement (every linked ref retired; exactly the deliberate dup
  twins' inert refs remain, the dedup law) — green stamp-off AND
  stamp-on (real triage matcher wired; re-verified green on the final
  code under `-race`). New-vs-new is a DETERMINISM proof, not by
  itself an equivalence proof (the review's fix 3): the harness no
  longer claims otherwise.
- **The equivalence evidence is the review's CROSS-TREE RUN** (opus
  review, 2026-11-22): the same fixture and dump run on a `git archive
  HEAD` tree and on the WIP tree — **2094 state lines identical**, with
  the stamp off AND on. That is the old-vs-new proof the oracle cannot
  make in-tree (the old code does not exist in the WIP tree).
- **Triage coverage caveat, stated honestly:** the stamp-on world
  exercises the SUGGEST tier only (suggestions=1 — MatchFailureTx
  attaches to EXISTING defects and a fresh world has none); defects,
  occurrences, fingerprint facts/claims and case_revisions are NOT
  exercised by the harness. Their equivalence rests on the covered
  surfaces above plus the triage suites, not on this diff. A
  defect-seeded deterministic variant (pre-create a defect claiming
  the fixture's fingerprint, then re-ingest the failure shape) is the
  known follow-up shape, deliberately not rushed into this fix round.
- Dedupe re-upload counters (the final audit's summary): 8502
  attachment rows over 8502 hashes, **8502 content hits — zero new
  blobs** (blob-plane reuse intact); in-run noop registry rows 96; org
  level 4137.3 MiB logical → 3244.8 MiB stored (21.6% saved). The
  re-upload's verdict line is byte-identical to its first upload
  (passed=3374 failed=278 broken=228 skipped=120).
- Defect-world assertions: the final audit's series world reports 4
  defects / 52 occurrences / 559 retries vs the baseline re-run's 4 /
  81 / 627 — the DEFECT COUNT is stable; occurrence/retry counts vary
  across audit runs (the series gen's fail spread and the async triage
  consumer's grouping lag; the loaded first after-run's 3/61 ran with
  the detection-policy lane's triage WIP mid-edit — its edits are
  uncommitted in the shared worktree). TRIAGE's share is BLOCKED in
  this change with the owner's wording (proposal §4) and handed to the
  triage zone; the ingest-side equivalence evidence is the cross-tree
  run above (stamp-on included).

## The growth audit (task 4) — EXPLAIN + timed, smallest vs biggest run

`TESTORAMA_GROWTH_DB=<scratch>/testorama.db go test ./internal/ingest -run TestIngestGrowthAudit -v`
(green on the baseline-DB AND the after-DB; the after-DB table below,
load ~15 — shapes are load-robust):

| probe | 612-result run | 10000-result run | plan | verdict |
| --- | ---: | ---: | --- | --- |
| registry compare per file (latestRegistryTx) | 214 µs | 214 µs | `SEARCH upload_files USING INDEX uq_upload_files_version (testrun_id=? AND filename=?)` | flat ✓ |
| registry read-back per attachment (attachmentFromRegistry) | 150 µs | 145 µs | same index | flat ✓ |
| result id per file — **RETIRED** (resultIDForFile) | 2.0 ms | **63.2 ms** | `SEARCH test_results USING INDEX ix_results_testrun (testrun_id=?)` — walks the run's rows filtering filename | **the disease, dead** (31× growth) |
| resolution map chunk — **NEW** (resultIDsForFiles) | 19.7 µs/row | 20.6 µs/row | `SEARCH test_results USING INDEX ix_results_filename (testrun_id=? AND filename=?)` | flat ✓ |
| retry-chain seed chunk — **PINNED** (latestResultsForCasesTx) | 84 µs/row | 41 µs/row | `SEARCH test_results USING INDEX ix_results_case (case_id=?)` + 500-row sort | fixed ✓ (no growth; 612's 84 µs was load noise) |
| blob-plane noop probe (attachmentsLinkedTx) | 183 µs | 145 µs | `SEARCH attachments USING INDEX ix_attachments_hash (hash=?)` | flat ✓ |
| retirement chunk read (retireLinkedAttachmentRefs) | 11.1 µs/row | 21.7 µs/row | PK index | flat ✓ |
| landed-refs run scan — **SORT-FREE** (runLandedRefsTx) | 6.7 µs/row | 6.7 µs/row | uq index, NO temp b-tree | perfectly flat ✓ |
| declared-ref run scan (refIndexFor incremental probe) | 8.4 µs/row | 9.7 µs/row | `SEARCH test_results USING INDEX ix_results_filename (testrun_id=?)` | per-run amortized now (cache + seq high-water) |

**ROUND-TRIP EVIDENCE** (after-DB, 10k run, 500 filenames): 500
sequential per-file probes = **21.5 s**; ONE 500-name IN-probe =
**10.3 ms** — ~2000×; the map kills ~500 round-trips per chunk.

### The sweep (other ORDER BY … DESC LIMIT 1 shapes)

- **`metrics/Extractor.resultFor` (extract.go)** and **`tusPlane
  .resolveLinks` (server/tus.go)**: both carried the retired
  probe's EXACT shape (`WHERE testrun_id=? AND filename=? ORDER BY
  seq DESC LIMIT 1`) — EXPLAIN on the audit DB confirmed the disease
  plan (`SEARCH test_results USING INDEX ix_results_testrun
  (testrun_id=?)` — the newest-first walk). Both now carry the same
  dialect-gated `INDEXED BY ix_results_filename` pin as the retry-chain
  seed (Postgres keeps its own planner). **Fix 2's law:** these
  statements live in `internal/db/ingestplans.go` as SHARED builders —
  tus, metrics and the ingest retry-chain render them per dialect, and
  `TestSurvivingPerFileProbesPinnedToFilenameIndex` EXPLAINs the SAME
  builders — a pin dropped from a builder fails the suite (the
  hand-copied SQL the review caught is gone). These two files
  sit OUTSIDE internal/ingest — a zone extension the spec scenario
  ("any ingest-path statement filters by filename within a testRun")
  forces; flagged for the orchestrator.
- `latestRegistryTx` + `attachmentFromRegistry`
  (service.go): `(testrun_id, filename, version) ORDER BY version DESC
  LIMIT 1` — served by the partial unique `uq_upload_files_version`
  (EXPLAIN pins above); no competing sort-avoiding index exists on
  upload_files. Safe by construction.
- `latestRequirementSource` (requirements.go:227): case_id-led,
  ix_results_case, bounded by a case's attempt count; the requirements
  lane is settings-gated (off by default — not ingest-hot). Safe.
- `LandedHashes` (service.go): chunked IN-probes on the registry
  (resume lane only). uq index prefix. Safe.
- `upload_noop_anchor_test.go:143`, `server/it_schedules_test.go`,
  `routes_templates.go`, `routes_remoteimport.go`, `orgs/*`: test-only
  assertions or non-ingest surfaces led by created_at keysets on
  indexed columns — not the filename walk, out of the ingest path.

### The ANALYZE story (out of zone — handed to the triage/db zone)

sqlite_stat1 is absent (never ANALYZE'd): the planner guesses blind —
the root cause the retired probe's plan exposed. The in-zone fixes
(IN-probe, INDEXED BY pins, sort-free scan) remove the dependence; the
systemic fix (periodic `PRAGMA optimize` in maintenance) is the filed
F3 recommendation (`add-sqlite-planner-maintenance`, internal/db zone).

## The committed profile harness (review must-have)

`internal/ingest/profile_harness_test.go`:
cross-batch attachment order (3 batches: results → late files →
read-back refs), per-phase wall table (otel spans + timing storage
wrapper: parse / store / attachments wall / summed storage puts), the
triage stamp option (`TESTORAMA_PROFILE_STAMP=on` wires the real
matcher — the review's nil-stamp catch), and the two-world state diff.
10k-shape output (final code, stamp off, load ~24):

| phase | wall |
| --- | ---: |
| parse (parallel pool) | 288 ms |
| store (batch db tx, raw stage pool included) | 2m7.1 s |
| attachments pass WALL | 30.8 s |
| └ storage puts, SUMMED over the pool | 6m16.6 s (51,879 calls, both worlds) |
| TOTAL | 2m38.4 s = 15.8 ms/result |

The summed-puts line is the fsync-attribution evidence: the pool's
wall is ~5× under the summed put time — the waits overlap instead of
serializing (the review's ~59 s off-CPU finding, now parallel). The
store phase's remaining wall is the DB transaction itself (registry
rows, result inserts, events) plus the raw pool's bounded fsync wall —
per-result flat (growth pair above).

Crash window (the spec's scenario): blobs-before-rows is unchanged —
the raw pool and the attachment prep both land bytes before their
transactions commit, exactly as the inline puts did; orphans are
GC-covered by the refcount ladder (ops/gc.go — unreferenced blobs are
swept; ledger rows only exist once ref rows land).

## The race the server battery caught (fixed in-lane)

`just test-server` found a REAL data race in the attRefs cache:
`pruneAttRefIndex` writes the shared `st.index.byBase` under the mutex,
but pass 2 read the same shared index via `refIndex.linksFor` with NO
mutex — two concurrent batches on the SAME run raced
(TestConcurrentIdenticalUploadsIdempotent's exact shape; HEAD was safe
— the fresh-index-per-call code it replaced never shared state).
Fix: `refIndexFor` now hands every caller an immutable deep-copy
`snapshot()` (one copy per batch, O(live links)); the internal index
mutates only under the mutex. Verified: the catching test green ×4
under `-race`, the full focused ingest set green under `-race`.

## Verify gates (the lane battery)

- Focused suites GREEN on the final code (`-race`): ingest batch/map/
  explain/profile-harness/hidden/raw-plane-law sets, metrics extract,
  tus e2e, the concurrent-identical-uploads race test.
- `just build`, `just fmt`, `just vet`, `just lint` GREEN.
- Growth audit GREEN on baseline- and after-DBs.
- `just check` (tier 2) is blocked by failures that are NOT this lane's
  — each bisected against a pristine `git archive HEAD` tree:
  - `TestOrgCRUDLifecycle` (internal/orgs): FAILS at pristine HEAD —
    pre-existing on the branch, out of zone.
  - `TestUIPathsSubsetOfGolden` + `TestDefectS0MergeAtomic`
    (internal/server): FAIL at pristine HEAD — pre-existing (web/triage
    zones), out of zone.
  - `TestSrvSizeBudget` (cmd/testorama-srv): 47.02 MB vs 47 budget.
    HEAD measures 42.31 MB; HEAD + THIS LANE'S three source files
    measures 42.34 MB (+30 KB, PASS) — the +4.7 MB is sibling lanes'
    uncommitted WIP in the shared worktree, not this change.
  - `TestLeaseCarryingBatchStaysLive` / `TestLeaseOutlivesBatchQuietPeriods`:
    box-flaky — the test's warm-lease window is 250 ms and two HTTP GETs
    between uploads exceed it under race + shared-box load; pristine
    HEAD fails it 2/3 under the same load (verified). Not lane-caused.
  - `TestE2EHiddenAliasMatrix`: passed on every isolated re-run
    (load flake inside the battery).

## The opus-review fix round (fix-first verdict, 2026-11-22)

Four must-fixes, each fixed and gate-verified in this round:

1. **The stale ref-cache 500 (the real bug, reviewer-reproduced).**
   Cause: the cache only invalidated when a batch BOTH replaced a file
   AND had a late attachment; a replacement WITHOUT a late attachment
   left a dead link cached (pointing at the deleted result row), and
   the late attachment then hit `FOREIGN KEY constraint failed (787)`
   as a 500 on every retry until restart — ops' quota purge
   (quota.go) deletes results from outside ingest with the same
   staleness. Fix: `storeAttachments` now validates the chunk's
   late-link result ids against live rows with ONE primary-key
   IN-probe per chunk (`aliveResultIDs`, attResolveChunk-bounded)
   before the chunks commit and drops dead links from BOTH the job
   list (`jobs`) and the cached index (`dropDeadAttRefLinks`) — every
   deletion path covered at the moment of use, no invalidation
   protocol. Regression test: `TestLateAttachmentAfterReplacementLinksLiveResult`
   (att_batch_test.go) — the reviewer's four-batch repro verbatim
   (declare x.png → warm the cache with an unrelated raw file →
   replace a-result.json with different bytes → x.png arrives late).
   Verified BOTH ways: green on the fixed code; with the sweep
   scratch-neutered it fails with the reviewer's exact error
   (`attachment rows x: constraint failed: FOREIGN KEY constraint
   failed (787)`), file restored after.
2. **The EXPLAIN tests that couldn't fail.** The statements now live
   in `internal/db/ingestplans.go` as shared builders
   (`LatestResultIDByFilename`, `LatestResultCtxByFilename`,
   `LatestResultsForCases`, `ResultIDsForFiles`, `LandedRefsScan`,
   `RefIndexIncrement`): tus.go, metrics/extract.go and service.go
   render them per dialect, and att_explain_test.go EXPLAINs the SAME
   builders — a pin dropped or a shape reshaped is a change to the
   statement PRODUCTION runs, and the suite fails. Hand-copied SQL is
   gone (the case-index tautology with it).
3. **The oracle's claim.** evidence's "Zero behavior change" section
   is restated (above): the harness is a DETERMINISM oracle; the
   equivalence evidence is the review's cross-tree run (2094 state
   lines identical, HEAD archive vs WIP, stamp off AND on); the
   triage coverage gap (fresh-world stamp-on exercises the suggest
   tier only) is stated honestly with the follow-up shape named. The
   harness's count loop now FAILS on query errors (a dropped table
   fails the diff, not compares equal) — verified by a scratch test
   dropping `case_revisions` (failed with `no such table:
   case_revisions`, then deleted).
4. **The at-least-once sentence.** specs/ingest/spec.md's retry
   scenario now states the TRUE contract: rows exactly-once
   (unique-ref dedupe), events at least-once — and because every
   distinct blob is put-if-absent BEFORE the first chunk transaction,
   a retry that restarts the pass finds `existed=true` for every
   hash, so links in chunks that NEVER committed land for the FIRST
   time with `dedup=true`: the flag reports blob-plane existence, not
   ref-row novelty.

The review's small cleanups are in too: the no-op `defer` in
`refIndexFor` is gone, and `parseFile`'s doc comment sits on
`parseFile` again (the prepare-pool block had been inserted between
them).
