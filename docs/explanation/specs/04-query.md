# Spec 04 — Query API

Status: draft v1 · Depends on: 01, 03 · Feeds: 11 (metrics export), 13 (API reference docs)

## Scope

The read API: RSQL filtering, listing/sorting/paging, group-by, facets, exports. Canonical
endpoints and payload shapes (versioning behavior itself → spec 10).

## Endpoints (canonical, v1)

```text
GET /api/v1/projects                                list/search projects
GET /api/v1/projects/{p}/testruns                   filter, group_by, order, limit/offset, columns
GET /api/v1/projects/{p}/testruns/{l}               detail: counters, properties, links, report_ref
GET /api/v1/projects/{p}/testruns/{l}?since=<id>    live delta (ETag/poll fallback for SSE, 05)
GET /api/v1/projects/{p}/testruns/{l}/results       per-test run results (paged)
GET /api/v1/projects/{p}/testcases                      stable cases (stats, muted, defect links)
GET /api/v1/projects/{p}/testcases/{id}/results         full history across test runs (the PoC's core query)
GET /api/v1/projects/{p}/defects                    + triage queue view (→ 12)
GET /api/v1/projects/{p}/properties                 distinct keys + value samples + run counts
GET /api/v1/projects/{p}/facets?filter=…&facet=…    value histograms for filter building
GET /api/v1/query/suggest?q=…                        RSQL autocomplete (keys, ops, values)
GET  … any list endpoint &format=csv                 CSV export (same filters)
```

All list endpoints share: `?limit=` (default 50, max 1000), `?offset=`, `?order=field:dir`
(repeatable, multi-sort), `?filter=` (RSQL), `?group_by=key[,key]` (+ `?top=N` newest-per-group
pre-aggregation, window-function), `?start_from=…&start_to=…` date range sugar. Deep paging: `?after=` keyset cursor `(order_key, id)` tie-broken by id —
stable under concurrent ingest; rows committed after the cursor position but ordered before
it are not returned (documented snapshot semantics).

## RSQL/FIQL grammar (standard, PoC-proven)

```text
;  AND     ,  OR     ( ) grouping
==  !=  =gt=  =ge=  =lt=  =le=  =in=  =out=
filter=platform==Im910;run_env==dev
filter=(platform==Im910,platform==Elara900);start=ge=2026-09-01
filter=os_build=in=(4.1.0,4.2.0);verdict==failed
```

* Built-in fields (test runs): `group→project`, `external_ref`, `build_name`, `build_order`,
  `lifecycle`, `verdict`, `start`, `finished`, `passed/failed/broken/skipped/unknown/total`, `success_ratio`.
  (cases): `name`, `full_name`, `stable_key`, `current_status`, `flaky`, `muted`,
  `last_seen`, `duration_p50/p95`. (results): own status/duration + test run fields via
  `testrun.*`.
* Any test run property is addressable by key. **Key-scoped predicates are inner-join for every
  operator** — a test run missing the key is excluded whether the operator is `==`, `!=`, or
  `=out=` (PoC behavior, now explicit). `branch!=main` means *"has branch, and it isn't
  main"*; "not main including absent" needs an `=absent=` operator (open question 4).
* Types from property config / discovery: date keys accept `YYYY-MM-DD` (expanded to day
  bounds in ms), numeric keys compare numerically, lists via `=in=/=out=`.
* URL encoding: clients must encode `; , = ( )` (browsers/fetch do; curl `--data-urlencode`).

## Property & column configuration (carried from PoC, unchanged in spirit)

`property_config`: `enabled`, `display_name`, `description`, `show_column` (extra table
columns), `metric` (→ Prometheus label promotion, spec 11). Default mode: all discovered keys
offered; admin-curated subset overrides. Suggest endpoint (`/query/suggest`) powers the chip
filter UI: partial-RSQL aware — suggests keys → operators (type-narrowed) → top-10 values with
run counts; also surfaces saved filters (favorites) inline.

## Saved filters

CRUD `/api/v1/projects/{p}/filters` `{name, filter, description, favorite}` — validated RSQL
on save; included in config export (09) and state snapshots (03).

## Deep links into reports

Test run detail carries `report_ref` + `report_mode` (06); result rows carry `report_test_url`
when a report exists — the **report-side uid mapping** (historyId → report file uid) is
resolved from the stored report's history file at serve time, parsed **once per test run
(LRU-cached)** (PoC's `report_uid_map`, now server-side); link-only mode: URL pattern from
test run metadata (`report_url` + fragment template), no stored report needed.

## Response envelope

```json
{ "data": [...], "page": {"limit":50,"offset":0,"total":1234},
  "columns": [...optional configured columns...], "links": {"next": "..."} }
```

CSV export mirrors the table view (visible columns, active order) — Allure-style
"Export to CSV" parity. **Exports bypass paging** (`limit`/`offset` ignored) and stream the
full filtered set (server cap 100k rows default, configurable; beyond → async export job +
download link).

## Failure modes

| Failure | Behavior |
|---|---|
| Malformed RSQL | 400 with token/position detail (PoC parser errors, kept) |
| Huge `=in=` list (>1000) | 413 — use `=out=` chunks or facets |
| Group-by on high-cardinality key | Guard: 10k distinct limit → 400 hint to facet instead |
| Offset paging deep pages | Max offset 100k — use the `?after=` keyset cursor beyond (contract above) |

## Security notes

Read scope required (08) — project-scoped keys only see their project. No query ever expands
attachment content. Suggest/facet endpoints bound to same scopes + rate limit.

## Open questions

1. Full-text search over failure messages (SQLite FTS5 / Postgres tsvector) — cheap win,
   v1.x candidate.
2. GraphQL? No — RSQL+envelope covers needs; revisit only with real consumers.
3. Webhook "saved query as alert" (notify on match) → belongs to notifier plugin (12).
4. `=absent=` / `=present=` property operators (negation-including-missing) — v1.x, additive
   but new semantics (10 gate).
