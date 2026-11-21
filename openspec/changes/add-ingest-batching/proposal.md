# Ingest batching: the per-attachment round-trips die

## Why (the owner's ask, 2026-11-21, verbatim)

"We should not get slower with more data .. If we can do something
faster we should, e.g. different hash. Maybe more in parallel?"
— after asking "what exactly is slow during upload" and ordering a
real profile.

## The profile evidence (pprof, 2000-result/186MiB fixture through
the real service, 2×21ms/result, committed harness re-runnable)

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
4. **F8's growth clause**: the audit's 10k degradation (93ms/
   result) — the same probe class (retry-chain/suggestion lookups
   scaling with failing history) gets an index/probe audit in this
   change's scope: no ingest step may cost more per result as
   project history grows (bounded lookups, EXPLAIN QUERY PLAN
   evidence in the report).

## The oracle

The audit harness re-run: 4000/975MB target ≤ 90s (from 149s),
2000-shape ≤ 25s (from 43s); zero behavior change (the dedup
re-upload byte-identical, the facts/claims/revisions unchanged);
the growth clause: per-result cost at 10k within 1.3× of 2k.
