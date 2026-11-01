## Context

Spec 11: two planes; cardinality caps (20k series) with promoted properties; /metrics never
reachable with project-scoped keys; readyz must not write.

## Goals / Non-Goals

**Goals:** M0 metric set + auth + caps; OTel off by default but wired; health endpoints
CI-usable. **Non-Goals:** shipped Grafana dashboards (docs change), usage telemetry.

## Decisions

- prometheus/client_golang; OTel SDK with OTLP exporter, env-configured collector URL.
