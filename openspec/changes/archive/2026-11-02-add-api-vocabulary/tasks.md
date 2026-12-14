## 1. Rename sweep

- [x] 1.1 Server routes: /launches→/testruns, /cases→/testcases (all methods +
      sub-paths incl. finish/close/results/attachments); report mount to
      /testruns/{id}/report(+ /results/{rid}/report); SSE topics; auth scope
      table entries; scope validation
- [x] 1.2 Event type names launch.*→testrun.* (registry, outbox writers, UI
      store, demo docs SSE evidence); OpenAPI regen + golden; version-gate goldens
- [x] 1.3 Consumers: web/src/api + stores, cmd client (testo/watch/upload/run),
      scripts/ci-upload.sh + its docs, web/scripts/demo-seed.sh, examples
      README/docs snippets; grep -ri 'launches' across consumers must only hit
      internal Go/DB references
- [x] 1.4 Spec docs sweep: docs/explanation/specs/01,02,04,05,08,10,13
      (paths/scopes/events/examples); spec 01 glossary gains launch==test-run
      alias note for internals
- [x] 1.5 Tests: full e2e green (TMPDIR discipline), mux-OpenAPI parity golden,
      auth scope matrix updated, SSE topic test

## 2. Ship

- [x] 2.1 Review, fix, commit (landed: 505b2b8 scheme gate + orphaned-test fixes; 1174160 event constants)
