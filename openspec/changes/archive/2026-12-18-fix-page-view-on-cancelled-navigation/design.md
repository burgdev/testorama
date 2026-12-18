# Design: fix-page-view-on-cancelled-navigation

Short by intent: the cure is one check in one subscription. What follows is
the shape, the reason the subscription must become installable, the law's
edges as the router reports them, and the observation the pin needs.

## 1. The subscription reads the failure

`bootstrap()` in `web/src/main.ts` today hands `pageViewRoute` itself to
`router.afterEach`; the function takes `to` alone, and the third argument
falls away. The subscription becomes an arrow that reads all three and
hands the shim the route only when the failure is void:

```
router.afterEach((to, _from, failure) => {
  if (!failure) pageViewRoute(to)
})
```

- `!failure` and `failure !== undefined` are the same read here: the router
  passes a `NavigationFailure` (an `Error`) or `undefined`, never `null`,
  `0` or `''`. `installLayers`'s own `afterEach` in
  `web/src/composables/useLayerRouter.ts` already reads it the second way;
  either idiom is true, and the implementer's is the one the pin covers.
- `pageViewRoute` in `web/src/lib/analytics.ts` is NOT changed: its name,
  its signature (`{ name?, query?, fullPath? }`), its cells and its
  settings-section law stand. "A route → its page view" stays a pure map;
  "which navigations count" is the subscription's question, and the
  subscription is where the check lives. The arrow's `to` is a
  `RouteLocationNormalized`, assignable to `pageViewRoute`'s parameter as
  the direct hand-off of today already compiles.

## 2. The installer and its slot

The arrow moves out of `bootstrap()` into `web/src/lib/analytics.ts` as an
exported installer that takes the router and returns what `afterEach`
returns (the unsubscribe) — the `initErrors(app, router, dsn)` pattern of
`web/src/lib/errors.ts`. `bootstrap()` calls it. Two reasons, in order:

1. **The pin must observe the production subscription (A9).** A mutant of
   the production file has to red the pin; `main.ts` runs `bootstrap()` at
   import and mounts the app, so no test can import it. A test that
   re-typed the subscription would be green under every mutant of the real
   one — a pin on nothing. With the installer exported, the pin installs
   the real function on a real router and the mutants are edits to the real
   file.
2. **The slot.** `bootstrap()` awaits the errors chunk (when a DSN is
   configured) and mounts before it registers the page-view subscription
   today; the router's initial navigation, started at `app.use(router)`,
   resolves its lazy route component in parallel, and a route whose chunk
   lands first is never counted (read, not measured; the proposal's queued
   list). This change RECOMMENDS the call beside `installLayers(router)`,
   before that await: the same law — a completed navigation counts — by
   placement. It is not pinned (the bootstrap is not importable); the
   master rules whether the letter owes it a pin of its own.

The installer is the shim's to own: the module is "the ONLY interface the
SPA calls", its header already names route tracking, and the router enters
it as a type and a method call, never as an import of the router module.

## 3. The law's edges, as the router reports them

| the navigation | the router's report | counts |
|---|---|---|
| lands | no failure | one, for its route name |
| a later one supersedes it while it is in flight | `cancelled` (8) | none — its target is a page the reader never reached; its `afterEach` fires when its hold releases, AFTER the superseding navigation's own view |
| a guard returns `false` | `aborted` (4) | none |
| to the page already shown | `duplicated` (16) | none — no history entry is written (the failure is raised before the guard chain runs), so the native providers' history-hooked auto-pageview would not count it either |
| a guard returns a location | not a failure that reaches `afterEach`: the router recurses into the target | one, for the route that landed (unchanged from today) |

Two things the law does NOT change, named so no review hunts them:

- THE RESOLVER'S `router.replace` IS A SECOND NAVIGATION, not a guard's
  redirect. The flat URL's landing and the fragment navigation onto it each
  completed and each count — under the resolver record's name,
  `project-space-redirect` — on both sides of this change. The deep-link
  sequence therefore sends three views after the cure (the flat landing,
  the fragment navigation, the report), where today it sends four.
- A FAILED NAVIGATION's target can share its route name with the landing
  that follows it — the sequence's cancelled redirect and its landing are
  both `testrun-report`.

## 4. The pin's observation

Because of the last line above, "exactly one `testrun-report` view" is true
under the inverted mutant too (it counts the cancelled one and drops the
landing). The sequence's pin reads WHICH navigation produced each view:
the simplest mechanics is the ordered list of views sent — the flat
landing's, the fragment navigation's, the report's — compared whole; the
subscription installed before the first landing, as the app installs it.
The five-shape pin on the minimal router has no such ambiguity: each shape
is a fresh router and its list is compared whole.

## 5. What does not change

- `pageViewRoute` and its cells; the data-content ban (route names, never
  paths; the settings section).
- `installLayers`'s `afterEach`, the two `beforeEach` guards, the provider
  adapters, the injected tags, `initErrors`'s filter (the Sentry router
  integration stays out), the server's CSP and injection point.
- No template, no style, no render path: no pixel and no interaction moves.
  The diff under `web/src` is not empty, so A18's proof is the
  pixel-identical pair of one surface (the report page), taken by the lane.

## 6. The stored-data reading

In the proposal, in full: a page view's only egress is the provider's own
global; the usage rollups are functions of testruns and storage bytes; no
correction is owed and no one-off is run.

## 7. Risks, bounded

- **A provider's history keeps its phantoms.** Accepted (the proposal's
  ruling): the data is the operator's, approximate by nature, and not ours
  to rewrite.
- **The first view of a session.** Closed by placement if the recommended
  slot is taken; unpinned either way (queued for the master's ruling).
- **Nothing reaches the render path.** The build's type check and the
  existing cells are the regression net; the two pins are the law's.
