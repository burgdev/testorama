# Spec 11 — Observability

Status: draft v1 · Depends on: 04, 09 · Two planes (architecture §11): product & self

## Scope

What Testorama exposes about *tests* (users' Grafana) and about *itself* (operators):
Prometheus metrics, OTel, health, audit surface. Explicitly **not** in scope: OTel as a
test-result transport (no semantic conventions exist; exporter plugin later).

## Product plane — Prometheus `/metrics`

```text
# ingest
testorama_ingest_uploads_total{project, outcome=ok|rejected|quarantined}
testorama_ingest_results_total{project, format}
testorama_ingest_batch_duration_seconds{project}          (histogram)
# test runs
testorama_testrun_active{project}                           (gauge)
testorama_testrun_tests{project, result_status}   (gauge: counts of result **status** — 01 vocabulary, not verdict — over a rolling window, default 24 h)
testorama_testrun_success_ratio{project}                    (gauge, last finished)
testorama_testrun_duration_seconds{project}                 (histogram)
# cases (rollups, windowed)
testorama_case_flaky_ratio{project}  testorama_case_new_failures_total{project}
# defects (12)
testorama_defects_open{project, category}  testorama_defect_time_to_fix_seconds{project} (histogram)
# system
testorama_up  testorama_storage_ops_total{backend, op, outcome}  testorama_gc_deleted_blobs_total
```

**Cardinality rules:** label sets = project × status (+ promoted properties via
`property_config.metric`, PoC mechanism). Hard caps: 20k active series default; promotion of
a property beyond cap → series dropped + warning metric. `/metrics` is scrape-auth: **global
scrape token or admin scope only (08) — never a project-scoped key** (a scrape returns all
series; project `read` scope must not reach it).

Phasing: M0 = ingest + test run + system series; case/flaky/defect/MTTF series land with the
M1/M2 features they measure (01, 12).

CSV/JSON export on query endpoints (04) covers the ad-hoc/spreadsheet lane.

## Self plane — OpenTelemetry SDK

* **Traces** (OTLP, config-gated): ingest pipeline spans (`ingest.batch` → `parse`,
  `transform:<id>` — inline child, or **linked span** when the 07 async worker ran it,
  `store`, `emit`), render spans, **plugin hook calls**
  (`plugin.call{plugin, hook, lane, outcome, duration}`), SSE session spans, rebuild job spans.
* **Metrics**: the same Prometheus set via OTLP exporter; plus runtime (Go runtime metrics) —
  cheap since the SDK is embedded.
* **Logs**: structured (zap/slog), OTLP optional; correlation: every request carries
  `trace_id` in error bodies (admin-only field) and logs.
* Exporters off by default for T0 (`TESTORAMA_OTEL=off`); on = `otel://collector:4317`.

## Health & readiness

```text
GET /healthz        liveness: process up
GET /readyz         readiness: db ping, **storage stat/HEAD (never a write probe)**, config valid, migrations current
GET /api/v1/status  admin detail: version, supported API versions (10), plugin registry
                    health, last snapshot age, config drift flag
```

`/readyz` is what T0 users wire into their restart policy; failures carry a reason code.

## Audit surface (events land here too)

Audit log (08) + a metrics counter `testorama_audit_actions_total{action}`; JS Action runs
get an OTel span **and** an audit row (script hash, hook, duration, outcome) — plugin
accountability is a design pillar (07).

## Failure modes

| Failure | Behavior |
|---|---|
| Cardinality explosion (user promotes device_id) | Cap + drop + `testorama_metric_series_capped_total` warning |
| Collector down | OTel drops (bounded queue), app unaffected — observability must never hurt uptime |
| /metrics scrape with project-scoped key | Denied by design (global token/admin only) — prevents cross-project series leak |
| High-cardinality trace attributes (urls, ids) | Attribute allowlist rule in CI lint |

## Security notes

Metrics reveal project names + counts — scrape behind auth or localhost. Traces never carry
attachment contents or tokens; attribute lint enforced. Audit export honors RBAC (admin).

## Open questions

1. Usage telemetry (opt-in phone-home for OSS adoption stats)? If ever: opt-in, anonymous,
   documented — decide before 1.0.
2. Pre-built Grafana dashboard JSON shipped in-repo (dashboards/ dir) — v1.x, easy win.
3. SLO self-monitoring (alert rules shipped as examples) — with the dashboard.
