# Pluggable analytics + error tracking (zero telemetry by default)

## Why

The user: "What should we use for analytics? Where web ui and/or
backend? I want privacy first, self hoster can add it, I dont want
telemetry data from self hoster. IS there a standard where you can
plugin your analytic tool of choice? e.g. umami, plausible, google ..."

Plus: "Sounds good, where is it added? Per org? Or even (better) just
global? What about server side? And sentry for bug tracking?"

## The zero-telemetry law (THE foundational requirement)

Default: NOTHING phones home. No check-in, no version ping, no usage
stats, no crash reports, no beacon. The binary makes exactly ZERO
outbound requests that the self-hoster didn't configure. Verified by
a test: boot a fresh server, load the SPA, sniff — zero unexpected
connections.

## Config: GLOBAL (user ruling: "even (better) just global")

One deployment = one analytics + error config. Infrastructure concern,
not product. In the TOML/env; optionally surfaced READ-ONLY in the
global-scope settings UI (the server admin sees it's active; org
admins don't manage it).

```toml
[analytics]
provider = "none"             # none | umami | plausible (NATIVE); others via plugin
script_url = ""               # the tool's script URL (injected into the shell <head>)
site_id = ""                  # the tool's site/website ID

[errors]
dsn = ""                      # Sentry-compatible DSN (empty = no error tracking)
```

## NATIVE PROVIDERS + auto-track disabled (user ruling: "only support very few; we need to disable auto tracking")

NATIVE: Umami + Plausible ONLY — two adapters, ~10 lines each.
Everything else (Matomo, PostHog, GoatCounter, GA, custom) = PLUGINS:
a plugin registers as an analytics provider at boot (script injection
+ event forwarding), riding the existing plugin system. Included in
the normal build.

AUTO-TRACKING DISABLED (data content ban):
- Umami: `data-auto-pageview="false"` on the script tag. We then call
  `umami.track({url: routeName})` — only the ROUTE NAME.
- Plausible: auto-tracks (hooks pushState). We override with
  `plausible('pageview', {u: routeName})` — our sanitized name wins.

THE SHIM (lib/analytics.ts — the ONLY interface the SPA calls):

  interface Analytics {
    pageView(route: string): void        // the ROUTE NAME (to.name)
    event(name: string, props?: Record<string, unknown>): void
  }

  const native: Record<'umami'|'plausible', Analytics> = {
    umami: {
      pageView: (r) => umami.track({url: r}),
      event: (n, p) => umami.track(n, p),
    },
    plausible: {
      pageView: (r) => plausible('pageview', {u: r}),
      event: (n, p) => plausible(n, {props: p}),
    },
  }

ROUTE TRACKING: the ROUTE NAME (to.name — "testrun-report", "settings",
"compare"), NEVER the resolved path. Settings carries the section.
The TUI sends its views the same way (tui/results, tui/dashboards).

EVENT SET (minimal, same for web and TUI):
  compare_mode  + { mode: "diff" | "dual" }
  filter_applied + { type: "status" | "label" | "search" | "flaky" }
  export_used   + { format: "static" | "html" }
  grouping_used + { grouping: "suites" | "flat" | "behaviors" | "packages" }

NO user identifiers, NO test data content, NO project/run/test names.

## TUI analytics: the server as proxy (user ruling: "the tui sends view to the server which the tui is connected to; self hosted does not come to me; inactive for local viewing; same as the web ui")

The TUI does NOT integrate an analytics SDK. Instead, the SERVER is a
thin forwarding proxy — the TUI sends events to the server it is
already connected to, and the server forwards them to the configured
analytics tool (or silently drops them when analytics is unset):

  GET /api/v1/analytics/active
    → { "active": true } | { "active": false }
    The TUI calls this ONCE on connect. If false, it never sends
    another analytics call (zero overhead when unset).

  POST /api/v1/analytics/event
    Body: { "name": "tui_view", "props": { "view": "results" } }
    → 204 always (fire-and-forget; the server forwards or drops)
    Auth: the same session/PAT the TUI already uses (results:read
    scope — a read-level operation, not a new scope)

TUI VIEWS tracked (surface-level, same granularity as the web):
  tui_view + { view: "results" }      — the results list/tree
  tui_view + { view: "dashboards" }   — the dashboards
  tui_view + { view: "attachments" }  — the attachment viewer
  tui_view + { view: "settings" }     — the settings pane
  tui_view + { view: "storage" }      — the storage analytics

OFFLINE TUI (testo tui PATH): no server → no analytics endpoint →
naturally silent. The active-check fails, the TUI never sends.

WHY a proxy (not the TUI calling the analytics tool directly):
- The TUI does not need analytics SDK integration (no Umami Go
  client, no provider adapter in Go)
- The server is the single forwarding point — one place to audit
- The zero-telemetry law is easy to verify (when analytics is
  unconfigured, the POST endpoint just returns 204)
- Self-hosted TUI → self-hosted server → the self-hoster's own
  analytics tool. NOTHING leaves their network.

## Feature detail events (user: "I like to see sometime details, e.g. compare is open with inline diff or side diff")

Event PROPERTIES carry the feature variant — never the data content:

  compare_mode  + { mode: "diff" | "dual" }       which compare mode
  filter_applied + { type: "status" | "label" | "search" | "flaky" | "retry" }
                                                        which filter KIND
  export_used   + { format: "static" | "html" }    which export format
  grouping_used + { grouping: "suites" | "flat" | "behaviors" | "packages" }
                                                        which grouping

These answer "which variant of the feature is used" — actionable for
the product author ("is dual mode adopted? is flat grouping the
default choice?") without any data content. Same rules for web and TUI.

## Error tracking: Sentry-compatible (GlitchTip for self-hosters) — HARD-WIRED IN CORE

**User ruling: Sentry is hard-wired, not a plugin.** Error capture
must exist at every layer from the earliest moment — config parse,
DB open, migration failures, boot panics — and those fire before any
plugin registers. Only core placement catches all errors.

dsn set → both SDKs initialize; empty → compiled-in no-op:
- Go backend: the Sentry SDK is initialized in cmd/ main() BEFORE the
  server boots (so config/migration/boot errors are captured), and
  hooks panic recovery + error-return paths
- JS frontend: the Sentry SDK init is the first thing main.ts does
  (before the app mounts), catching unhandled exceptions + Vue error
  boundaries

GlitchTip is the open-source, self-hostable, Sentry-API-compatible
server — the same DSN works with Sentry SaaS or GlitchTip.

## Tasks

- [ ] 1. The zero-telemetry test (fresh boot + SPA load + network
       sniff = zero outbound) — the law, verified
- [ ] 2. Config fields (TOML/env + validated) + the read-only
       global-settings surface
- [ ] 3. The shell injection (script tag + CSP extension when
       configured; absent when not)
- [ ] 4. lib/analytics.ts + the six provider adapters + SPA route
       tracking + the minimal custom events
- [ ] 5. The tui_connected server event (User-Agent detection, one
       event, only when analytics is configured)
- [ ] 6. Sentry SDK wiring (Go + JS, no-op when DSN empty)
- [ ] 7. docs/how-to/analytics.md + zensical nav
- [ ] 8. Review (sonnet-5.5), fix round, commit, archive

## Zone notes

Touches: internal/config (the two sections), internal/server (the
injection + server events), web/src/lib/analytics.ts (new), the SPA
shell entry, web/src/main.ts (the Sentry init), docs. NOT: any
product surface beyond the analytics.event calls.
