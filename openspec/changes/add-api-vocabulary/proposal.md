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
- NOT renamed: DB tables/columns (launches, test_results), Go symbols — pure
  internals, documented alias (launch == test run) in spec 01 glossary.

## Capabilities

### New Capabilities
- `api-vocabulary`: testrun/testcase naming across the entire public surface
