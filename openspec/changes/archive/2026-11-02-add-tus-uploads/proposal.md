# TUS uploads: embedded tusd + tusgo client — resumable large-artifact uploads

## Why

Large artifacts (video recordings, traces, dumps) over flaky links need
byte-resumable uploads; retry-the-batch is wrong above ~10MB. tusd embedded as
a library (user decision) gives the battle-tested tus protocol — chunks,
offsets, checksums, expiration — as an http.Handler on our mux; tusgo is the
client for `testo`. Single binary preserved.

## What Changes

- Embedded tusd handler at /api/v1/projects/{p}/testruns/{id}/attachments/upload/
  (creation + creation-with-upload + checksum extensions; Upload-Metadata
  carries filename/mime). filestore+filelocker stage into
  {storage_root}/tus-staging/ (disposable; expiration cleanup on the jobs
  registry). Behind the standard auth middleware (results:write scope).
- CompleteUploads consumer: sha256 the finished file → PutIfAbsent (same
  content-addressed store, dedup + ledger) → attachments row → same post-commit
  pipeline (events, metrics hook). Staging cleaned after ingest.
- Client: `testo upload`/`watch` route files >10MB (tunable) through tusgo;
  smaller files stay on the batch POST (journal retry — correct for small/many).
- Middleware audit: every ResponseWriter wrapper gains Unwrap() (tusd v2
  ResponseController requirement); add if missing.
- OpenAPI: document the tus endpoint as a protocol mount (schema-only note).

## Capabilities

### New Capabilities
- `tus-uploads`: resumable large-artifact uploads via embedded tusd
