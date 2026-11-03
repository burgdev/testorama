# API vocabulary: testrun/testcase across the entire public surface — one vocabulary, no aliases

## Why

The product vocabulary settled on test runs / test cases (UI, URLs, CLI, docs).
The API still speaks launches/cases — the last surface with the old names.
Alpha: rename in place, no compat, no redirects, one vocabulary everywhere.

## What Changes

- API paths: `/launches` → `/testruns`, `/cases` → `/testcases` (results/defects/
  metrics/settings unchanged — unambiguous already). Includes sub-paths
  (`/testruns/{id}/results`, finish/close, attachments), the report mount
  (`/testruns/{id}/report` — matches the UI anatomy), SSE topics, and event
  type names (`launch.started` → `testrun.started` etc.).
- Auth scopes: `launches:read|write` → `testruns:read|write`, `cases:*` →
  `testcases:*` (results/defects/metrics unchanged). Existing dev keys with old
  scopes are alpha-casualties (throwaway DBs).
- OpenAPI + golden regenerated; api-version docs + specs 01/02/04/05/08/10/13
  path/scope/event references updated (mechanical sweep).
- Consumers updated: web API layer, CLI client (testo/watch/upload/run), 
  ci-upload.sh, demo-seed, examples, docs snippets, MCP-server spec refs.
- **ALSO renamed (user decision: no 'launch' anywhere)**: DB table `launches` →
  `testruns` (+ `launch_id` columns → `testrun_id`; migrations edited IN PLACE —
  alpha, dev DBs regenerate); Go symbols (LaunchRow→TestRunRow, CreateLaunch→
  CreateTestRun, …; short forms `Run`/`runID`/`runRef` allowed where context is
  clear); wire protocol (`X-Launch-Ref`→`X-Testrun-Ref`, body fields
  `launch_ref`→`testrun_ref`, SSE payload `launchId`→`testrunId`, filter
  selectors `launch.*`→`testrun.*`); web components/stores/types; every doc/spec
  prose mention. `test_results` table + `/results` paths STAY (clear
  test-context). Hard gate: repo-wide `grep -ri launch` (minus archive/_work/
  node_modules/_site/vendor) returns ZERO. External Allure-format files that say
  'launch' are mapped at ingest — spec 01 notes the lineage.

## Capabilities

### New Capabilities
- `api-vocabulary`: testrun/testcase naming across the entire public surface
