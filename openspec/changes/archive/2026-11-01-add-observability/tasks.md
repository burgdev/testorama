## 1. Metrics & health

- [x] 1.1 /metrics series (M0 set), cardinality caps + capped-warning series, scrape auth
  (internal/obs: metrics.go, capped.go, limiter.go, collector.go, store_meter.go;
   internal/server/routes_obs.go: scrape token or admin token, project keys denied)
- [x] 1.2 /healthz, /readyz (HEAD-only probe), reason codes
  (health.go: db-ping | storage-unreachable | config-invalid | migrations-behind-binary;
   storage probe is a HEAD/Exists — never a write; reason codes asserted in it_obs_test.go)
  NOTE: "wire into CI smoke" is deferred to the cmd/CI lane (scripts/, .github/, cmd/
  e2e are owned by other agents; endpoints are HTTP-tested in internal/server/it_obs_test.go).

## 2. OTel & audit

- [x] 2.1 OTel SDK (traces+metrics, off by default): ingest spans, hook spans, SSE sessions
  (otel.go + spans.go; ingest.batch → parse|transform:<id>|store|emit wired in
   internal/ingest/service.go + transform.go; SSE session span in routes_live.go
   with frame counting incl. replay; plugin.call span shape shipped — registry
   unwired (07), constructors are the blessed call sites)
- [x] 2.2 Audit rows → metric counter; admin status endpoint (version, plugins, drift)
  (auth.AuditWriter.AttachMetrics wired in server.New → testorama_audit_actions_total;
   GET /api/v1/status: version, supported_api_versions, plugin_registry_health (empty
   until registry), last_snapshot_age, config_drift_flag)

## 3. Tests & commit

- [x] 3.1 Integration: auth on /metrics, readyz failure injection (stop storage), series
      cardinality cap behavior
      (server/it_obs_test.go: TestObsMetricsScrapeAuth, TestObsMetricsCardinalityCapOverHTTP,
       TestObsReadyzHealthy, TestObsReadyzStorageFailureInjection, TestObsReadyzDBFailure,
       TestObsOTelOffByDefault, TestObsStatusEndpointShape, TestObsAuditActionsMetric;
       internal/obs/obs_test.go: cap unit tests incl. 20k default, metered store,
       readiness reason codes, migrations-behind-binary, OTel knob table)
- [x] 3.2 Dual review, fix, commit (commit intentionally NOT done — instructed;  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
      `just ci` fully green 08:5x incl. -race; cross-lane fixes applied en route:
      routes_reports.go mux-pattern panic + auth-table entry for its report route,
      openapi golden regenerated — flagged to the reports lane)
      [update: committed later by orchestrator handoff]
