# audit — the scale-audit harness

`audit` runs the owner's mandate ("use the generator to really test
performance and issues — test detail loading, defect stuff and so on")
against a REAL server: it builds the server + generator, boots a
SCRATCH testorama (fresh sqlite + fs storage under `$TMPDIR` — never
the demo's state), seeds the audit shapes, then measures the hot
surfaces over HTTP and the hot SQL directly on the scratch database.

One command seeds + probes + prints the tables:

```sh
export TMPDIR=$HOME/.tmp-ci        # the repo convention (see AGENTS.md)
go run ./examples/synthetic/audit              # full audit (~20 min, ~7 GiB scratch)
go run ./examples/synthetic/audit -skip-build -skip-seed   # re-probe a seeded scratch
go run ./examples/synthetic/audit -only defects            # one probe group
go run ./examples/synthetic/audit -tiny                    # dev self-check (not an audit)
```

Every run writes `results.json` (machine-readable) into the scratch
dir; `-keep` preserves the scratch (server log, per-ingest logs, the
sqlite DB) for inspection. The published numbers + verdicts + filed
findings live in `openspec/changes/scale-audit-generator/evidence.md`.

## The shapes (proposal.md)

| shape | generator flags | lane |
|---|---|---|
| live-600 | `-seed 9 -results 600 -budget 32MiB -retries 1` | `testo run` wrapping (live streaming) |
| batch-600 | the same fixture directory | `testo upload` (the live-vs-batch pair) |
| series 1..6 | `-seed 5 -series … -results 2000 -budget 96MiB -failrate 0.15 -retries 3` | upload (the recurring-defect world; top suggestions confirmed into defects after run 1) |
| single-4000 | defaults (4000 results, ~1 GiB) | upload |
| single-4000-twin | `-seed 11` (the compare pair) | upload |
| dedupe-reupload | single-4000's dir, byte-identical | upload (storage dedup) |
| budget-10000 | `-seed 2 -results 10000` (~1 GiB) | upload |

## The measurements

- **INGEST** — wall + client/server peak RSS per shape (procfs
  sampling), throughput, and the dedup counters (registry noop rows,
  blob-plane reuse, org-level saving).
- **REPORT** (the owner's named surface) — report status, tree root +
  first expansion, flat pages (first + tail), ONE test detail
  (document + attachment list incl. the 10-80 MB videos), the
  attachment stream, case history at series depth, the failure census.
- **DEFECTS** (the owner's named surface) — the defects tab (project +
  run-scoped), defect detail, occurrences across runs, timeline,
  confirm-into (a timed write), the dismissed filter, the open queue.
- **LISTS/DASHBOARDS** — runs list, one batched dashboards/data request
  (verdict-trend + quality-stack + kpi, sanity-checked for real data),
  compare of two 4000-result runs.
- **GC** — one dry-run `admin job run gc` sweep over the 1 GiB world.
- **DIRECT SQL** — the hot statements (census walk + chunk probe, tree
  walk, results page, runs count, defects page/count, occurrences
  keyset page, case history) EXPLAIN'd and timed on the scratch DB.

Every HTTP surface carries an explicit budget (stated in
evidence.md); the exit line counts PASS/FAIL verdicts. Warm p50 over 5
reps after 1 warmup; wire sizes are gzip-passthrough (the browser's
view) with the decoded size measured separately.
