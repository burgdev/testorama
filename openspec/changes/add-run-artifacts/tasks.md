# Tasks

- [x] 1. run_artifacts table (portable DDL, next migration number) +
       model + blob-plane refs for attachments
       — 00033_run_artifacts.sql; internal/model/runartifacts.go; the
       blob plane + blobs ledger are shared with the attachments plane
       ({org}/blobs/{sha256}); identity is (testrun, kind, name,
       source) — replace per provenance lane, idempotent re-ingest.
- [x] 2. Ingest: allure3 globals convention → run_artifacts (Emitter
       shell pass extension, journal anchoring)
       — internal/ingest/globals.go (ParseRunGlobals pinned against the
       reader's shapes; insertRunArtifactsTx inside the batch
       transaction — executor.json's discipline; the post-commit
       resolve pass links earlier-batch and late bytes);
       internal/importfmt/results.go's shell-file pass now emits
       *-globals.json verbatim (counted as context, not Ignored).
- [x] 3. API: POST run artifacts + envelopes' globals section
       (counts + previews) + full-body endpoints (attachment access
       rules)
       — internal/server/routes_artifacts.go (POST json/multipart, GET
       list, GET {id} full body under the attachment serving policy);
       the run detail envelope carries the globals key
       (routes_query.go merge); auth table + openapi entries wired.
- [x] 4. CLI: upload --global-{stdout,stderr,error} flags; testo run
       auto-captures exit code + tail on failure
       — internal/commands/upload.go (the flags + the standalone
       crash-capture lane: no results dir needed, ref-required,
       idempotent resolve + finish); internal/commands/run.go (stdio
       tee through tail rings; on failure the exit-code error +
       stdout/stderr tails POST as run globals before the finish).
- [ ] 5. Web run detail: Global errors/attachments fold (C2 grammar,
       capped previews, attachment viewer reuse) — DEFERRED to the web
       zone (slice-c owns it).
- [x] 6. TUI: the same fold in run detail + [O] web-open
       — internal/tui: the [a] fold (globalsBox) over the detail
       envelope's globals section, cursor-walkable rows, enter/[o] full
       body via the opener ladder; [O] web-open was already wired for
       run detail (webURL deep-links the report mount).
- [x] 7. Parity: fixture pairs + screenshot pair vs Allure globals tabs
       — BACKEND slice: the recorded fixtures
       (internal/ingest/testdata/allure3-globals/, PROVENANCE.md pins
       the reader source) pin the parse field-for-field
       (TestParseRunGlobalsMatchesReaderShapes) and the ingest
       discipline (same-batch/pending/late/earlier-batch, org-stamp,
       idempotency). The SCREENSHOT pair vs the AWESOME globals tabs
       rides the web fold (task 5, slice-c) — the report plane's
       widgets/globals.json is still the empty stub (internal/reports,
       the web lane's seam).
- [ ] 8. Review (sonnet-5-5), fix round, commit, archive
