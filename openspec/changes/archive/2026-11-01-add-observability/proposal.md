# Observability: Prometheus metrics with cardinality cap, OTel SDK, healthz/readyz

## Why

Product metrics for users' Grafana and self-observability for operators (docs/specs/11),
phased M0-first: ingest/launch/system series now, case/defect series with their features.

## What Changes

Prometheus /metrics (global scrape token only), OTel SDK wiring (traces/metrics, config
gated) with ingest + hook spans, /healthz + /readyz (HEAD-only storage probe), audit
surface hookups, metric phasing per spec.

## Capabilities

### New Capabilities
- `observability`: /metrics, OTel self plane, health endpoints
