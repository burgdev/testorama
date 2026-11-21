# add-ingest-batching — evidence

The oracle re-run (examples/synthetic/audit, fresh scratch, calm box) and
the growth-audit EXPLAIN probes. Baseline = the same worktree BEFORE the
change (the detection-policy lane's triage edits present in both runs —
the delta is this change alone).

## Ingest walls (the oracle)

| shape | baseline | after | target | verdict |
|---|---:|---:|---:|---|
| single-4000 (945 MiB, 12,582 files) | TBD | TBD | ≤ 90 s (from 149 s) | TBD |
| series 2000-shape (run 1) | TBD | TBD | ≤ 25 s (from 43 s) | TBD |
| budget-10000 per-result | TBD | TBD | ≤ 1.3× of 2k per-result | TBD |
| dedupe-reupload (byte-identical) | TBD | TBD | zero new blobs, byte-identical state | TBD |

## Zero behavior change

- dedupe re-upload: blob-plane reuse counters, attachment rows, ledger
  refcounts — TBD (after-run probe output)
- facts/claims/revisions: the audit's defect-world assertions (7
  defects, 156 occurrences, series spread) — TBD

## The growth audit (task 4)

`TESTORAMA_GROWTH_DB=<scratch>/data/testorama.db go test ./internal/ingest
-run TestIngestGrowthAudit -v` — every ingest-path statement EXPLAIN'd
and timed at the smallest vs the biggest (budget-10000) run, plus the
round-trip evidence (500 sequential per-file probes vs the ONE chunk
probe that replaced them). Table lands here after the after-run.
