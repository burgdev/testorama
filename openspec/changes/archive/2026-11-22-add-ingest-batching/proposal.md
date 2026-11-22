# Ingest batching: the per-attachment round-trips die

## Why (the owner's ask, 2026-11-21, verbatim)

"We should not get slower with more data .. If we can do something
faster we should, e.g. different hash. Maybe more in parallel?"
— after asking "what exactly is slow during upload" and ordering a
real profile.

## THE OPUS REVIEW'S CORRECTION (2026-11-21 — the root cause is a
QUERY-PLAN BUG, not round-trips; folded in mid-flight)

- resultIDForFile's probe `WHERE testrun_id=? AND filename=? ORDER
  BY seq DESC LIMIT 1` plans onto ix_results_testrun(testrun_id,
  seq) (chosen to avoid the sort) then WALKS rows newest-first,
  fetching each table row to filter filename: 1-6ms at the 4000
  shape vs ~25µs via ix_results_filename — ~240× (EXPLAIN verified
  on the audit DB; sqlite_stat1 absent = never ANALYZE'd).
- The profile sees 30% CPU; ~59s of wall is off-CPU — the likely
  holder is per-blob fsync (~12.5k blobs). Parallel puts win by
  OVERLAPPING fsync waits, not by CPU.
- F8's growth axis is RUN SIZE (10k in ONE run), not project
  history; the in-zone candidate is buildAttRefIndex O(run) per
  batch (quadratic overall); triage was never measured (the
  harness ran with the stamp nil).

## The profile evidence (pprof, 2000-result/186MiB fixture through
the real service, 2×21ms/result; the harness SHIPS with this
change — cross-batch attachment order, optional triage stamp,
per-phase wall timers incl. fsync attribution)

- **79.8% of ALL ingest time is the per-attachment loop**
  (storeAttachments); the batch commit is only 12%.
- **36.25% flat = resultIDForFile**: ONE SQL round-trip PER
  ATTACHMENT FILE (8.5k attachments at the 4000 shape = 8.5k
  queries, each a fresh VDBE exec + B-tree Moveto).
- **42.7% cum = storeAttachmentBlob**: a PER-ATTACHMENT DB
  transaction (BeginTx+Exec+Commit = 3 round-trips × every blob)
  plus per-blob ledger emit; the fs staging + PutIfAbsent are 19%.
- **SHA-256 is 3.1%** (hardware SHNI): a different hash buys
  NOTHING and breaks content-address stability — ruled out with
  evidence.
- CPU utilization 30%: the work is round-trip-bound, not
  compute-bound — parallelism helps the CPU remainder, batching
  kills the round-trips.

## What Changes

1. **Batch the attachment→result resolution**: ONE query per chunk
   (filename IN (...)), the map in memory — resultIDForFile's
   per-file round-trips die (36% CPU). Precedent: attRefIndex
   already does exactly this for links.
2. **One transaction per chunk** for attachment rows + the ledger
   emits ride the chunk tx (8.5k Begin/Commit → ~chunk count);
   the blob write stays PutIfAbsent-per-blob (content addressing,
   dedup law) but stages in parallel.
3. **Parallel parse/hash/stage workers** bounded (the CPU
   remainder): the single serialized writer law holds — writes stay
   on the write pool, workers only prepare.
4. **THE GROWTH LAW (revised by the review)**: the axis is RUN
   SIZE, not project history. In scope: fix-or-delete
   resultIDForFile (the bad plan survives for its other callers),
   EXPLAIN-asserting unit tests for BOTH probes, sweep other
   `ORDER BY ... DESC LIMIT 1` probes, buildAttRefIndex cached per
   run (not per batch), the ANALYZE/planner-stats story. Target:
   10k-single-run per-result ≤ 1.3× of 2k, stamp OFF, quiet
   machine. TRIAGE's share: measured separately, BLOCKED in this
   change with the owner's wording, handed to the triage zone.
5. **THE RETRY LAW + ORACLE (review must-fixes)**: busy-retry
   semantics stated (at-least-once events, or chunk-resume —
   implementer's call, written down); the oracle gains the
   fresh-upload STATE DIFF (attachment rows minus ids, ledger
   refcounts/sizes, event_outbox counts+order, attachments_json
   retirement) on a CROSS-BATCH fixture with the stamp ON (facts/
   claims/revisions compared) — the dedup re-upload alone never
   exercises pass-2/registry. The crash window (blobs before
   rows) is GC-covered (ops/gc.go) — stated in the spec.

## The oracle

The audit harness re-run: 4000/975MB target ≤ 90s (from 149s),
2000-shape ≤ 25s (from 43s); zero behavior change (the dedup
re-upload byte-identical, the facts/claims/revisions unchanged);
the growth clause: per-result cost at 10k within 1.3× of 2k.
