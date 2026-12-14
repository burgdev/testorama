## Context

Advisor-reviewed (Claude Opus). Key rulings adopted: envelope/sniffing split replaced by
strict carrier detection (mis-sniffed metric = permanent phantom series in a forever
table — inverted risk profile vs MIME sniffing which self-corrects); dims split
identity-vs-breakdown (app_version as identity fragments every release into one-point
series); forever table must be a case_aggregates sibling (reduce-at-ingest) and MUST be
registered for rebuild-exclusion + snapshots (spec 03: DB is a rebuildable index;
metrics become non-derivable once attachments prune). Inline sparklines inside the
vendored viewer = a fork in disguise -> native UI + tier-2 shell augmentation only.

## Decisions

- Carriers (user decision: MIME marker over filename conventions): long CSV
  auto-detected by reserved header (`metric,value` first two cells); wide CSV declared
  via MIME `text/csv+metrics` (first column must be `t`) — wide headers are ambiguous,
  never auto-sniffed; JSON envelope declared via `application/json+metrics` OR
  auto-detected by exact required keys (metric + (value|points)). MIME structured
  suffixes are the standard extension point (RFC 6839); allure adapters accept free-form
  type strings; Allure itself vendors types (application/vnd.allure.image.diff). One
  internal row format; wide fans out to long rows at parse time (trivial, sugar only).
  Adapter helper emits long CSV with dims/units so users never hand-write formats.
- Serving transparency: the synthesized viewer data files and the raw attachment
  endpoint rewrite `+metrics` to the base type (text/csv, application/json) — the
  embedded viewer and any downstream consumer see plain CSV/JSON; extraction is purely
  a Testorama-side ingest concern.
- captured_at defaults to the result's execution time (start_ms), never ingest time —
  re-uploads/backfills must not skew trends.
- Value types: number (unit required), state (on/off/true/false), string-categorical
  (unit optional). Rendering differs (line vs timeline lanes vs steps) but storage is
  uniform typed rows.
- Dim allowlist lives in project settings (same surface as retention pattern rules);
  each entry: key, class (identity|breakdown). Default empty — test run properties are
  never implicitly dims. Envelope/CSV dim columns become dims only when allowlisted;
  unknown dims are stored as point annotations (visible, not identity).
- Chart prefs: per-metric ECharts option JSON (project-scoped); auto-proposed by type;
  user override with default fallback; JSON-safe subset (no functions — placeholder
  strings); same option object feeds vue-echarts (plot page) and the iframe endpoint.
- Metrics table migration numbers after the quota ledger (00008 in flight): 00009.
- Extraction is a transform-chain stage (spec 02) at ingest, not a change to the
  results-format contract — adapters keep working untouched, envelope is attachment
  content only.

## Non-Goals / Deferred (recorded)

OpenMetrics carrier; spec limits {min,max} out-of-spec marks; regression badges /
p95-breach auto-detection (ship trends first, humans look); Prometheus export;
triage auto-suggestions; tier-3 custom viewer with registered MIME type
(application/x-testorama-metric reserved if ever needed); chart-spec attachments (v2);
image "open original" buttons (v2, same mechanism).
## Chart grouping over point context (user decision)

Charts may group/color by ANY point context — not just envelope dims: test run
properties (env.*, e.g. env.serial_number from environment.properties — the global
environment), test labels (label.* — ALL of them: tag, severity, epic, story, owner,
AND arbitrary custom labels such as label.env for per-test environments set via
@allure.label("env", "staging")), and parameters (param.*). Tags are label.tag;
'test envs' resolve as label.env (per-test, custom label) or env.* (test run-wide). These resolve at QUERY
time via joins (metrics -> result -> test_labels / testrun_properties) — NO
denormalization onto metric rows, no storage change, and cardinality stays the user's
explicit chart-time choice (they pick the group key). The dim allowlist still governs
IDENTITY only. Chart preference shape: { "query": { "group_by": "env.serial_number",
"filters": {...} }, "option": { ...ECharts option JSON... } } — the query block drives
the series API call, the option block renders it (auto-proposed defaults still by
value type; group_by in a user override re-buckets via dataset transform).

## Serving normalization (verified against the vendored viewer)

The Awesome viewer prefix-matches `.startsWith("text/")` but exact-matches
`application/json` — so `text/csv+metrics` would degrade to generic text rendering and
`application/json+metrics` to a download link. Dropping the suffix in the synthesized
viewer data is therefore required and costs nothing; the raw endpoint's type allowlist
normalizes via name-extension fallback anyway. The `+metrics` marker survives verbatim
in the DB and ingest (its actual job) — serving boundaries stay transparent.
