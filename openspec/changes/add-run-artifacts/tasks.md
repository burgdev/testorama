# Tasks

- [ ] 1. run_artifacts table (portable DDL, next migration number) +
       model + blob-plane refs for attachments
- [ ] 2. Ingest: allure3 globals convention → run_artifacts (Emitter
       shell pass extension, journal anchoring)
- [ ] 3. API: POST run artifacts + envelopes' globals section
       (counts + previews) + full-body endpoints (attachment access
       rules)
- [ ] 4. CLI: upload --global-{stdout,stderr,error} flags; testo run
       auto-captures exit code + tail on failure
- [ ] 5. Web run detail: Global errors/attachments fold (C2 grammar,
       capped previews, attachment viewer reuse)
- [ ] 6. TUI: the same fold in run detail + [O] web-open
- [ ] 7. Parity: fixture pairs + screenshot pair vs Allure globals
       tabs
- [ ] 8. Review (sonnet-5-5), fix round, commit, archive
