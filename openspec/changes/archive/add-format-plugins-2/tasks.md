# Tasks

- [x] 1. plugins/cucumberjson/: describe/detect/convert (elements→
       cases, steps, tags→tag+feature, embeddings→attachments,
       hooks); fixture parity vs allure3's cucumberjsondata
- [x] 2. plugins/xcresult/: bundle unpack, activities, summaries,
       native attachments; fixture parity vs xcresultdata
- [x] 3. Format-support table rows + converter-guide examples (docs
       landed). DIST BUNDLING (goreleaser/justfile wiring for the two
       new plugin binaries) is NOT wired yet - moved to the platform
       follow-up ledger (follow-up: dist bundling rides the platform
       server-wiring task)
- [x] 4. Detection-order integration (priority/confidence rules;
       adversarial tie behavior is the PLATFORM's own test:
       internal/importfmt/pluginadapt_test.go:407 ClassificationTieError
       - a file two format plugins both claim errors, never silent
       first-wins; the plugins' claims are structurally disjoint:
       .json arrays vs bundle dirs vs XML)
- [x] 5. Review (sonnet-5-5) FIX-FIRST round cleared: the xcresult
       payload-ref path confinement (arbitrary file read via a
       crafted bundle - separator/dot-dot/drive rejection + symlink
       EvalSymlinks containment, adversarial
       payload_ref_confinement_test.go), stray build binaries
       deleted, docs line count corrected, tasks 3/4 restated
       honestly
