# Streaming URL import — preflight sizing, batched upload, bounded disk, resume

## Why

The URL import fetches everything to a spool then uploads ONE batch —
wrong for multi-GB reports: silent minutes, unbounded disk, a late
failure wastes the whole download, and the run only appears in the UI
at the end. Real pipelines publish gigabytes; the import should behave
like the watch lane (batches as data arrives), not a bulk copy.

## What Changes

- **Preflight sizing** (fail fast): after classification, enumerate the
  source CHEAPLY — directory listing Content-Lengths, zip central
  directory (exact, no decompression), report index counts — and print
  `source: ~N files, X (caps …)`; refuse BEFORE the first body fetch
  when over the caps, with the --max-* overrides honored deliberately.
- **Streaming batches**: importfmt exposes a batched iteration (fetch →
  emit → spool-delete per batch of N files / M MiB); the CLI uploads
  each batch through the existing batch lane, then deletes the chunk —
  disk bounded at one batch. Attachments over the tus threshold ride
  the tus lane (resumable) instead of the zip.
- **Resume**: a spool journal (keyed by source URL + path) records
  fetched/uploaded state; re-running the same import skips completed
  files and refetches the rest (server idempotency makes re-uploads
  harmless). Interrupted imports resume; completed ones no-op.
- **Live by construction**: each batch commit fires SSE events — the
  run appears and grows in the web UI during upload; the run finishes
  (implicit-batch) when the last batch commits (existing finish
  semantics).
- **Run-level completeness is the contract**: lifecycle=finished +
  finish reason + counters; NO stored per-result uploaded-flag (it lies
  during retries; per-result completeness stays derivable).

## Capabilities

| Capability | Effect |
|---|---|
| Fail fast on size | caps evaluated before the first body byte |
| Bounded disk | one batch of spool at a time, deleted after upload |
| Resume | interrupted imports continue; re-runs no-op |
| Live UI | batches land incrementally; report grows during upload |

Blocked-by: the import-formats lane (owns internal/importfmt now).
