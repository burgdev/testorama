# Proposal: add-storage-v3 (registry slimming + the tus retirement)

## Why (owner ruling, verbatim)

> "Do all of them."

The advisor's highest-value remaining lever: upload_files registry rows
for attachment-class files (~43k rows/report, ~190 MiB at the owner
shape) are redundant with the blob plane's content-addressed copy.
Plus the tus-side attachments_json retirement (the ingest-side landed).

## What changes

1. **Attachment-class files skip the registry row**: a file whose bytes
   are content-addressed into the blob plane (the raw-dedupe path) and
   is not needed for re-parse does not get an upload_files row. The
   blob plane's refcount + the attachments table ARE the record. Files
   needed for re-parse (report JSONs, context files, orphan/late
   arrivals) keep their registry rows exactly as before.
2. **The tus-side attachments_json retirement**: tus-uploaded
   attachments that link to results retire their declared-ref JSON the
   same way the ingest-side does (the bounded chunk pass).
3. **Verification**: dbstat at the owner shape showing the upload_files
   table shrink (projected ~43k→~2k rows per report); the raw ladder
   and the blob GC stay green; the upload resume journal still works
   (the files it tracks are the ones that KEEP rows).

## Impact

internal/ingest (the writer decision), internal/server/tus.go (the
retirement), the registry GC. The upload_files table becomes the
record of files that NEED tracking (re-parseable, orphan, late) — not
every byte that landed.
