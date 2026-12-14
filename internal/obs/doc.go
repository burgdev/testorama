// Package obs is the observability surface (spec 11): two planes.
//
// Product plane (users' Grafana): a Prometheus registry with the M0 metric
// set — ingest counters, testRun gauges, system series — behind global
// cardinality caps (default 20k series; a label set promoted beyond the cap
// is DROPPED and counted in testorama_metric_series_capped_total). The
// registry is served at GET /metrics behind scrape auth: the global scrape
// token (TESTORAMA_METRICS_TOKEN) or the admin token — never a
// project-scoped key (a scrape returns every project's series).
//
// Self plane (operators): the OpenTelemetry SDK (traces + metrics via OTLP,
// TESTORAMA_OTEL=off by default — no collector connection is attempted
// while off). Traces cover the ingest pipeline (ingest.batch → parse,
// transform:<id>, store, emit), SSE sessions and plugin hook calls. The
// same Prometheus set ships via an OTLP metric bridge plus Go runtime
// metrics. Logs stay on slog in v1 (OTLP log export is out of scope).
//
// Health: /healthz (liveness — the process answers), /readyz (readiness —
// db ping, storage HEAD probe (NEVER a write), config validity, migrations
// current) and the admin /api/v1/status detail endpoint.
package obs
