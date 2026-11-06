# Pluggable analytics + error tracking: tasks

Mirrors the proposal's task list; carried requirements and their
delivered states (openspec law 7).

## 1. The zero-telemetry test — THE LAW

- [x] 1.1 `TestZeroTelemetry` (internal/server/it_analytics_test.go):
      fresh boot, SPA + read endpoints loaded, every non-loopback
      outbound HTTP(S) request routed at a capture listener via the
      proxy env vars (Go never proxies loopback) — zero connections
      asserted; shell byte-identical to the bundle; active = false;
      event POST → 204 dropped
- [x] 1.2 `TestZeroTelemetryShellCSP`: the unconfigured shell serves
      the exact base CSP, byte-for-byte

## 2. Config fields + validation + the read-only surface

- [x] 2.1 `[analytics]` section (provider/script_url/site_id) +
      `TESTORAMA_ANALYTICS_*` env; `[errors]` dsn +
      `TESTORAMA_ERRORS_DSN`; file+env share one law
      (cfgfile.ValidateAnalyticsPair / ValidateAnalyticsScriptURL /
      ValidateErrorDSN — merged-view re-check in applyEnv)
- [x] 2.2 JSON Schema regenerated (config.v1.json v1.6.0) + `testo
      init` starter sections noted as follow-up (out of lane zone —
      flagged for the orchestrator)
- [x] 2.3 Read-only surface: GET /api/v1/analytics/active carries
      {active, provider, errors} — the global settings UI can surface
      it (UI surfacing itself deferred: web settings components are
      another lane's zone)

## 3. The shell injection + CSP extension (core)

- [x] 3.1 routes_ui.go: the injection point (tags before `</head>`,
      index.html only) + `uiBaseCSPWith` parameterized rendering
      (script-src/connect-src); injection and CSP precomputed at boot
- [x] 3.2 `TestAnalyticsInjectionAndCSP`: script tag + meta verbatim,
      placement inside <head>, exactly two directives extended

## 4. The provider plugin (Umami + Plausible, compiled in)

- [x] 4.1 internal/plugins/analytics: the Registry (Register/Lookup/
      Names) + the Provider seam whose methods MATCH the plugin
      protocol 1:1 (analytics.describe / analytics.forwardEvent —
      the add-plugin-platform ruling: plugins speak public JSON-RPC,
      never internal signals; every crossing type is plain JSON-shaped
      data, no imports from server/config internals)
- [x] 4.2 Umami: `data-auto-pageview="false"` tag via Describe,
      `/api/send` server-side forward via ForwardEvent (UA carried —
      umami rejects blank UAs)
- [x] 4.3 Plausible: manual-variant-only describe refusal (auto-
      tracking scripts refused at boot, analytics stays OFF loudly),
      `/api/event` forward
- [x] 4.4 lib/analytics.ts (the shim, ~15-line native dispatch over
      window.umami/window.plausible + pageViewRoute + the four
      feature-variant helpers) + web/tests/analytics.spec.ts
- [x] 4.5 Route tracking wired in main.ts (router.afterEach →
      pageViewRoute; ROUTE NAMES, settings carries the section)
- [ ] 4.6 Emission call-sites for the four feature events inside the
      compare/filter/export/grouping components — OUT OF LANE ZONE
      (web/src/components/report/compare explicitly excluded); the
      helpers ship, the call-sites are the follow-up lane's work

## 5. The TUI proxy lane + tui_connected

- [x] 5.1 GET /api/v1/analytics/active + POST /api/v1/analytics/event
      (results:read, KindGlobal — the session/PAT the TUI already
      holds; auth table + OpenAPI updated, goldens regenerated)
- [x] 5.2 Closed event grammar enforced server-side (name allowlist +
      whitelisted prop keys + length caps); 204 always for valid
      bodies, 400 for malformed JSON
- [x] 5.3 tui_connected: User-Agent detection on the active check,
      one event per process, only when analytics is configured
      (TestAnalyticsProxyActiveAndForward)
- [ ] 5.4 The TUI-side integration (active check on connect + event
      posts + the `User-Agent: testorama-tui/<version>` header) —
      internal/tui is explicitly OUT OF LANE ZONE; the server lane is
      ready and tested (BLOCKED on the TUI lane, per the zone split)

## 6. Sentry SDK wiring (Go + JS) — HARD-WIRED IN CORE (user ruling)

- [x] 6.1 internal/obs/errors.go: the core plane — InitErrors /
      ErrorsPlane, panic-capture middleware (Repanic ON: net/http's
      own recovery owns the response), error-level slog bridge
      (writeErr 500s; future slow-query logs ride the same seam);
      error events only (no tracing/sessions)
- [x] 6.2 cmd/testorama/main.go: SDK init BEFORE any command dispatch
      (env wins over file; refused DSN is loud, never fatal) + the
      process-logger bridge installed at the same seam
- [x] 6.3 web: the DSN rides the injected meta tag; the SDK init is
      the FIRST thing main.ts does (async bootstrap before mount);
      dynamic import → separate chunk that never loads when the meta
      is absent (compiled-in no-op)
- [x] 6.4 internal/obs/errors_test.go: no-op nil-receiver law, slog
      bridge, panic capture against a GlitchTip-shaped stub

## 7. Docs

- [x] 7.1 docs/how-to/analytics.md + zensical nav + how-to index
- [x] 7.2 Spec delta: openspec/changes/add-pluggable-analytics/specs/
      analytics/spec.md (six requirements, scenarios included)

## 8. Review + fix round + archive

- [ ] 8.1 Fresh-context review, fix round, orchestrator commit +
      archive (the orchestrator's lane)
