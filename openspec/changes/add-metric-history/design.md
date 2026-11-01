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
  each entry: key, class (identity|breakdown). Default empty — launch properties are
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
