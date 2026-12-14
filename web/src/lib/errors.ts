/**
 * Error tracking init (openspec add-pluggable-analytics): the SPA side
 * of "[errors] dsn set → both SDKs initialize; empty → compiled-in
 * no-op". The DSN arrives as a <meta name="testorama-errors-dsn"> tag
 * injected into the shell by the SERVER (a meta tag, not an inline
 * script: the CSP keeps script-src 'self' with zero inline
 * carve-outs). main.ts only dynamic-imports this module when the meta
 * tag exists, so the SDK is a separate chunk that never loads (and
 * never transmits) on deployments without error tracking.
 *
 * Error events ONLY: no tracing, no sessions, no replays: the
 * telemetry law bans anything beyond error tracking. Route context on
 * events is the ROUTE NAME (never the resolved path); the data-content
 * ban is enforced in beforeSend, which strips every path-shaped field
 * (request URL, breadcrumbs) the SDK would otherwise attach.
 */
import * as Sentry from '@sentry/vue'
import type { App } from 'vue'
import type { Router } from 'vue-router'

export function initErrors(app: App, router: Router, dsn: string): void {
  // The no-op path: an empty DSN never initializes anything (the Go
  // plane's InitErrors("") returns nil; the browser matches). main.ts
  // gates the whole module load on the meta tag, so this is defense
  // in depth: no client, no transport, zero outbound requests.
  if (!dsn) return
  Sentry.init({
    app,
    dsn,
    // Vue error boundaries: init({app}) hooks app.config.errorHandler
    // (unhandled component errors + render crashes).
    //
    // THE TELEMETRY LAW, enforced against the 11.x DEFAULTS: the SDK
    // ships a BrowserSession integration (release-health session
    // reporting) by default: strip it (and any replay/tracing-shaped
    // sibling) so error events are the ONLY thing that ever leaves.
    // The spec test (tests/errors.spec.ts) pins this: no session,
    // replay, tracing, router or feedback integration may survive.
    integrations: (defaults) =>
      defaults.filter((i) => !/session|replay|tracing|router|feedback/i.test(i.name ?? '')),
    beforeSend(event) {
      // THE DATA-CONTENT BAN, enforced at the last hop: whatever the
      // SDK auto-attached, only the ROUTE NAME survives. The page URL
      // (project/run ids are paths) and breadcrumbs (from/to
      // navigation URLs) are stripped before anything leaves the
      // browser.
      const name = router.currentRoute.value.name
      event.tags = { ...event.tags, route: typeof name === 'string' ? name : 'unknown' }
      delete event.request
      event.breadcrumbs = undefined
      return event
    },
  })
}
