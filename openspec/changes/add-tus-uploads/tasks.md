## 1. Server

- [ ] 1.1 tusd embed: handler mount (scoped path), filestore+filelocker staging
      dir, CompleteUploads consumer → hash → PutIfAbsent → attachments row →
      pipeline; expiration/cleanup job on the registry; auth scope + pre-create
      validation (testrun exists, not closed)
- [ ] 1.2 Middleware ResponseWriter wrappers: Unwrap() audit + fix (tusd v2
      ResponseController); e2e tus round-trip incl. mid-upload kill + resume;
      checksum-mismatch rejection; expiration sweep test
- [ ] 1.3 Client: tusgo dep; testo upload/watch threshold routing (>20MB → tus);
      ci-upload.sh stays batch-only (documented — curl has no tus; tusgo binary
      covers the big-file case)

## 2. Docs + ship

- [ ] 2.1 docs how-to (large artifacts: when tus vs batch, client examples);
      OpenAPI note; review, fix, commit
