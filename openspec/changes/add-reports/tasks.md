## 1. Modes & serving

- [ ] 1.1 report.mode config + launch report metadata (mode, ref, rendered_at, renderer_version)
- [ ] 1.2 /r/{launchId}/ immutable serving + content-hash ETag + /files/ boundary respected
- [ ] 1.3 uid mapping (LRU per launch) + report_test_url on result rows; link-mode pattern URLs

## 2. Synthesis & render hooks

- [ ] 2.1 history synthesis (3 policies) from aggregates; partial flag
- [ ] 2.2 `testorama publish`: results upload + optional render (pinned allure CLI) + report upload
- [ ] 2.3 render hooks: renderer plugin list + postprocess endpoint config; CI-side fetch,
      hooks_skipped flag; sidecar compose example

## 3. Tests & commit

- [ ] 3.1 Integration: render a fixture allure-results dir through publish → serve → deep
      link resolves; synthesis policy matrix; hooks_skipped when postprocess unreachable
- [ ] 3.2 Dual review, fix, commit
