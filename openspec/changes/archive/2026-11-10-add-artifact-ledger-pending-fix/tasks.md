# Tasks: add-artifact-ledger-pending-fix

- [x] 1. The guard restructure in `writeRunArtifactRow`
      (internal/ingest/globals.go): the ledger block fires on
      `prevHash != hash`; bump only when `hash != ""`; hand the
      superseded ref back whenever `prevHash != ""` — including the
      real-hash → PENDING rewrite (PENDING is 'unknown bytes', not
      'no bytes'). Identical bytes, PENDING→PENDING and PENDING→real
      semantics unchanged.
- [x] 2. The PENDING-rewrite ledger-exactness pin (batch lane,
      internal/ingest/globals_test.go): resolved row → changed
      globals rewrite without bytes → superseded ref handed back
      (count 0 while honestly pending); registry heal → count
      returns to EXACT 1 (the pre-fix over-hold was 2).
- [x] 3. Gates: `go test ./internal/ingest/ -count=1 -race` +
      `go test ./internal/server/ -run 'Artifact|Upload' -count=1` +
      `go build ./...` green (TMPDIR on /home).
