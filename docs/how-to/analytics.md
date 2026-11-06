# Add analytics + error tracking (self-hosted, privacy-first)

How to wire OPTIONAL analytics (Umami/Plausible) and Sentry-compatible
error tracking into a Testorama deployment: and why a deployment
without them makes **exactly zero outbound requests** (a test pins
this: `TestZeroTelemetry`).

Everything is GLOBAL config (one deployment = one config: an
infrastructure concern, not a product feature): `testorama.toml`, env
vars, boot-time only (restart to apply).

## The zero-telemetry default

Default config = nothing phones home: no version ping, no usage stats,
no crash reports, no beacon. The SPA shell serves **byte-identical**
to the built bundle: no script tag, no meta tag, the locked-down CSP
unchanged: and the TUI's analytics lane checks `/api/v1/analytics/
active` once, sees `{"active": false}`, and never sends another call.

## Analytics: Umami or Plausible (native)

Set `[analytics]` in `testorama.toml` (or the env spellings):

```toml
[analytics]
provider = "umami"                                  # none | umami | plausible
script_url = "https://umami.example.com/script.js"  # the tool's script URL
site_id = "1a2b3c4d-…"                              # umami website id
```

Env spelling (always wins over the file):

```sh
TESTORAMA_ANALYTICS_PROVIDER=umami
TESTORAMA_ANALYTICS_SCRIPT_URL=https://umami.example.com/script.js
TESTORAMA_ANALYTICS_SITE_ID=1a2b3c4d-…
```

What the server does with it:

- **Injects the provider's script tag** into the SPA shell `<head>` -
  for Umami with `data-auto-pageview="false"`, for Plausible only the
  **manual** script variant (`script.manual.js`; the auto-tracking
  `script.js` is refused at boot with the fix in the log).
- **Extends the CSP** by exactly two directives: the script's origin
  joins `script-src`, the provider's beacon origin joins `connect-src`.
  No inline carve-outs ever.
- **Forwards the TUI's events** server-side (see the proxy below).

Auto-pageview tracking is OFF at the tag level (the data-content ban):
the SPA's shim (`web/src/lib/analytics.ts`) tracks the **route name**
(`testrun-report`, `settings:labels`, `dashboards`): never the
resolved path, never project/run/test names. Events carry feature
variants only (`compare_mode {mode: diff|dual}`,
`filter_applied {type: …}`, `export_used {format: …}`,
`grouping_used {grouping: …}`).

## The TUI proxy lane

The TUI never integrates an analytics SDK. It sends its views through
the server it is already connected to:

```
GET  /api/v1/analytics/active   → {"active": true, "provider": "umami", …}
                                 (called ONCE on connect; false ⇒ the TUI
                                  never sends another analytics call)
POST /api/v1/analytics/event    → 204 always (fire-and-forget)
   {"name": "tui_view", "props": {"view": "results"}}
```

Auth: the same session/PAT the TUI already holds (`results:read`: a
read-level operation, no new scope). The server forwards to the
provider's server-side API (Umami `/api/send`, Plausible
`/api/event`): self-hosted TUI → self-hosted server → the
self-hoster's own analytics tool: nothing leaves their network. When
analytics is unset, the endpoint just returns 204 and drops.

The event grammar is a **closed set** enforced server-side
(`tui_view`, `tui_connected`, `compare_mode`, `filter_applied`,
`export_used`, `grouping_used` with whitelisted property keys): the
server never relays arbitrary client-chosen payloads.

A TUI connecting (`User-Agent: testorama-tui/…`) fires exactly ONE
`tui_connected` event per server process: only when analytics is
configured.

## Error tracking: Sentry-compatible (GlitchTip)

`[errors]` carries a Sentry-compatible DSN: Sentry SaaS or the
self-hosted, API-compatible [GlitchTip](https://glitchtip.com) work
with the same value:

```toml
[errors]
dsn = "https://<key>@glitchtip.example.com/2"
```

Empty (default) = both SDKs stay compiled-in no-ops; set = they
initialize:

- **Go backend**: hard-wired in core (`internal/obs`), initialized in
  `cmd/testorama/main()` BEFORE any command dispatch: config parse, DB
  open, migration failures and boot panics are captured; handler
  panics ride the middleware, error-return paths (500s, future
  slow-query logs) ride the process logger's error-level bridge.
- **SPA**: the DSN rides a `<meta>` tag injected into the shell; the
  SDK init is the first thing `web/src/main.ts` does (before the app
  mounts). Error events only: no tracing, no sessions, no replays.

The DSN is an ingest endpoint by design (client SDKs embed it), not a
secret credential: it may live in the config file.

## Providers beyond Umami + Plausible

The native set is deliberately tiny (two adapters). Every other tool -
Matomo, PostHog, GoatCounter, GA, custom: is a plugin: a provider
adapter registering through the same seam
(`internal/plugins/analytics`), whose two methods mirror the plugin
protocol (`analytics.describe` / `analytics.forwardEvent`) so adapters
lift into protocol-speaking plugin processes unchanged. Never a
config token in core; the compiled-in plugins ship inside the normal
binary (never an external .so).
