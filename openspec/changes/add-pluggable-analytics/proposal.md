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
provider = "none"             # none | umami | plausible | matomo | posthog | goatcounter | custom
script_url = ""               # the tool's script URL (injected into the shell <head>)
site_id = ""                  # the tool's site/website ID

[errors]
dsn = ""                      # Sentry-compatible DSN (empty = no error tracking)
```

NO server-side analytics events (user round: "Not sure about the
server stuff. What would we track? ... Is per api call useful/needed?").
DROPPED: the audit log already answers who-did-what, the run counters
answer ingest volume, the Storage view answers disk, healthz answers
uptime, Sentry answers breakage. Per-API-call events are noise at the
wrong scale for page-view analytics tools. REAL infra monitoring is a
SEPARATE change (a future add-prometheus-metrics: a /metrics endpoint
scraped by the self-hoster's own Prometheus/Grafana — monitoring, not
analytics).

## Analytics: the client-side injection (the de-facto standard pattern)

The Go server injects the provider's script tag into the SPA shell's
<head> ONLY when configured — same place as the CSP, so the CSP
allowlist extends to the configured script origin (never a bypass).
The SPA gains a thin lib/analytics.ts shim:

```typescript
interface Analytics {
  pageView(path: string): void
  event(name: string, props?: Record<string, unknown>): void
}
```

Provider adapters map this to each tool's native API (umami.track,
plausible.pageview, _paq.push, posthog.capture, goatcounter.count;
custom = a generic fetch to the configured endpoint). SPA route
changes tracked; custom events minimal: compare_opened,
filter_applied, export_used — surface + action names, nothing more.

NO user identifiers, NO test data content, NO run/project names.

## Analytics: the server-side events (same config, opt-in)

When server_events = true, the Go backend emits infra events via the
tool's server-side API (or a generic POST):

- ingest.batch_received { results_count, duration_ms }
- api.slow_request { path, duration_ms } (over 2s)
- job.gc_completed { runs_purged, bytes_freed }

Same rules: counts and timings only, no data content.

## Error tracking: Sentry-compatible (GlitchTip for self-hosters)

dsn set → both SDKs initialize; empty → compiled-in no-op:
- Go backend: the Sentry SDK catches panics + error-return paths +
  slow query logs
- JS frontend: the Sentry SDK catches unhandled exceptions + Vue
  error boundaries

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
- [ ] 5. (DROPPED — server-side events removed per the user round; infra
       monitoring is a separate add-prometheus-metrics change)
- [ ] 6. Sentry SDK wiring (Go + JS, no-op when DSN empty)
- [ ] 7. docs/how-to/analytics.md + zensical nav
- [ ] 8. Review (sonnet-5.5), fix round, commit, archive

## Zone notes

Touches: internal/config (the two sections), internal/server (the
injection + server events), web/src/lib/analytics.ts (new), the SPA
shell entry, web/src/main.ts (the Sentry init), docs. NOT: any
product surface beyond the analytics.event calls.
