# analytics Specification (delta)

## MODIFIED Requirements

### Requirement: Auto-pageview disabled, route names only (data-content ban)
Provider script tags injected into the SPA shell SHALL disable
auto-pageview tracking: Umami's tag SHALL carry
`data-auto-pageview="false"`; Plausible SHALL only accept the manual
script variant (`script.manual.js` or a manual combo: the
auto-tracking `script.js` is refused at boot). The SPA shim SHALL
track the ROUTE NAME (`to.name`; settings carries the section), never
the resolved path, and events SHALL carry feature variants only
(compare_mode, filter_applied, export_used, grouping_used with their
whitelisted property keys). No user identifiers, no test data
content, no project/run/test names. A PAGE VIEW IS COUNTED FOR A
NAVIGATION THAT COMPLETED, AND FOR NO OTHER: the SPA hands the shim a
route only when the router reports its navigation as not failed. A
navigation a later one supersedes (cancelled), a navigation a guard
refuses (aborted) and a navigation to the page already shown
(duplicated) count none — the target of a cancelled navigation is a
page the reader never reached. A navigation a guard redirects counts
once, for the route it landed on.

#### Scenario: Plausible auto-tracking script refused
- **WHEN** a deployment configures plausible with the default auto-tracking script URL
- **THEN** the server boots with analytics OFF, loudly (log + event-stream alarm), naming the manual variant as the fix

#### Scenario: Route names, never paths
- **WHEN** the SPA navigates to /projects/acme/testruns/42/report
- **THEN** the tracked pageview is the route name "testrun-report", and nothing containing the project or run id is transmitted

#### Scenario: A failed navigation counts no page view
- **WHEN** the SPA's page-view subscription runs on a real router: first
  the report's deep-link sequence — the flat report URL lands, the
  resolver's first redirect is still pending when a fragment navigation
  onto the same flat URL supersedes it, and the resolver's second
  redirect lands on the space-scoped report URL with the fragment; then,
  each on its own, a plain navigation, a navigation a later one
  supersedes, a navigation a guard refuses, a navigation to the page
  already shown, and a navigation a guard redirects to another route
- **THEN** the sequence counts exactly ONE page view for
  `testrun-report` — the cancelled redirect's target is never counted,
  its landing is — and every navigation of it that completed counts
  once; the plain navigation counts one, for its route; the superseded
  navigation counts none and the later one counts one, for its route;
  the refused and duplicated navigations count none; the redirected one
  counts one, for the route it landed on; with the failure check removed
  the sequence counts `testrun-report` twice and each failed navigation
  counts one for its target; with the check
  inverted only failed navigations are counted — the sequence's one
  `testrun-report` view is the cancelled redirect's, its landing
  uncounted, and the plain navigation counts none (each red)

#### Scenario: A subscription that is not afterEach is told from the app's line on every guard phase
- **WHEN** the page-view law's cells install the subscription before a
  `beforeResolve` guard that holds a navigation until a later one
  supersedes it, on a minimal real router
- **THEN** the superseded navigation counts none and the later one
  its own (the list is the later route alone); a subscription wired
  to `beforeResolve` through a wrapper that hands the route alone
  survives the standing cells (a navigation cancelled in the
  `beforeEach` phase never reaches a `beforeResolve` guard) and reds
  here, counting the superseded navigation too; the law's own mutants
  red here as on the standing shape; the same wiring made raw (the
  function itself, which declares three parameters) hangs every
  navigation — a red by timeout in a cell and a dead app at the first
  navigation — and is recorded, not pinned
  (`fix-test-mechanics-batch-9`, `web/tests/analytics.spec.ts`)

#### Scenario: The app's own line is read
- **WHEN** the cells install the subscription themselves and no cell
  reads the app's bootstrap
- **THEN** a source pin reads the bootstrap's text with comments
  dropped first (the button law's precedent: a comment cannot opt
  anyone in): the page-view function is handed to exactly one router
  hook and that hook is `afterEach`, by name, bare; the line rewired to
  `beforeEach` or `beforeResolve`, raw or through a wrapper that hands
  the route alone, or to an `afterEach` wrapper that drops the failure,
  reds the pin naming the line; the live line gone while a comment still
  names it reds too (`fix-test-mechanics-batch-9`, `web/src/main.ts`,
  `bootstrap`)
