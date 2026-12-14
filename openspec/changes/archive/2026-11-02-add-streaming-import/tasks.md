# Tasks

## 1. Preflight sizing (fail fast, transport-honest)

- [x] `internal/importfmt/estimate.go` — `EstimateSource` + `Estimate.OverCap`:
      zip HEAD + Range-fetched central directory (exact count + uncompressed
      sum), tar.gz HEAD + stream-count without materializing (abort at cap
      crossing), listings (exact count; size sum when the pages carry sizes),
      static reports (~ from the report's own index), manifest (exact count),
      single JUnit file. Typed refusals carry the projected numbers.
- [x] Listing size-cell extraction (Apache/nginx autoindex tables), with
      date/time tokens never parsing as sizes (`listing.go`).
- [x] Server lane refuses pre-download (`routes_remoteimport.go` phase
      `preflight`, HTTP 413 `cap-exceeded`, estimate in the SSE frame);
      test pins zero result-body fetches (`it_remoteimport_stream_test.go`).

## 2. Streaming batches with bounded disk

- [x] `internal/importfmt/stream.go` — `StreamConfig` (256 files / 64 MiB
      defaults), `Emitter` (budget caps per emitted file, Progress per file,
      hold-back so only the final sink call is Last), `StreamBatch`,
      `BatchSink`, `StreamFormat` dispatch with the collector fallback for
      plugin formats, `Registry.StreamURL`.
- [x] All four core formats emit through the emitter (Import = collector
      sink over the same walk): allure-results, junit, allure2-report,
      allure3-report.
- [x] Server job streams per-batch through the idempotent ingest: one SSE
      `batch` frame per landed batch with cumulative counts; finish
      (implicit-batch) after the last batch; memory bounded at one batch.
- [x] Zip-over-Ranges transport (`ziprange.go`): central-directory index
      over Range requests, per-member ranged reads, no staging on
      range-capable hosts; staged fallback elsewhere; hostile-directory
      hardening (validated offsets/spans, name match, declared-size bomb
      guard, ZIP64 records).
- [x] Spooler (`stream.go`): per-batch staging dir, removed after the batch
      lands (or fails) — disk bounded at one batch.
- [x] `internal/apiclient/batch.go`: `ZipFiles` + `PostUploadBatch`
      (`?live=1` keeps the run open until the final batch).

## 3. Resumable imports

- [x] `internal/importfmt/journal.go`: on-disk journal bound to the source
      URL, atomic persist (tmp+rename), skip-before-fetch in every format
      walk (case files, orphan retries via `<case>#<uid>` keys, attachments,
      widgets), fully-completed re-runs no-op (`ErrNoResults` conversion).
- [x] Report field `resumed` counts journal skips in a run.

## 4. Progress + lifecycle contract

- [x] `Options.Progress` fires per emitted file through the budget funnel;
      phases (incl. per-batch) surface via `import.progress` SSE.
- [x] Run-level lifecycle=finished remains the completeness contract
      (finish fires once after the last batch; no per-result uploaded flag).

## 5. Docs + wiring follow-ups

- [x] `docs/how-to/remote-import.md`: preflight table, phases, streaming
      batches, bounded disk, resume journal.
- [x] Doc comments on `importfmt.Options` updated to the real defaults
      (200k files / 8 GiB — the CLI lane's floors; the server keeps its
      `[imports]` config defaults).
- [x] CLI surface: `testo upload <URL>` streams through the engine
      (review finding 2): per-source spool root (hash-of-URL under
      `TESTORAMA_IMPORT_SPOOL`/tmp parent), journal bound to source URL
      + ref, `Spooler` staging per batch, `apiclient.ZipFiles` +
      `PostUploadBatch` with `?live=1` on every batch but the last;
      `--batch-files` / `--batch-bytes` / `--resume` flags; preflight
      estimate printed + over-cap refusal before any body fetch; the
      zero-batch full-resume path resolves the ref and finishes
      explicitly (finding 5). Local `--results-dir` uploads keep the
      existing batch/tus lanes unchanged. The seam is fat-binary
      wiring (`commands.StreamURLSource` ← `full.StreamURLSource`);
      the thin client refuses URL positionals as before.
