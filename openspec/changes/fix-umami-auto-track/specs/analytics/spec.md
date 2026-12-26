## MODIFIED Requirements

### Requirement: Auto-pageview disabled, route names only (data-content ban)
Provider script tags injected into the SPA shell SHALL disable
auto-pageview tracking: Umami's tag SHALL carry
`data-auto-track="false"` (the switch every supported tracker reads;
`data-auto-pageview` is read only from v3.2.0 on and SHALL NOT stand in
for it); Plausible SHALL only accept the manual
script variant (`script.manual.js` or a manual combo: the
auto-tracking `script.js` is refused at boot). The SPA shim SHALL
track the ROUTE NAME (`to.name`; settings carries the section when it
is one of the settings topics, and the bare route name otherwise), never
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

THE UMAMI SEND: for page views and events alike the shim SHALL hand
the tracker a function (`umami.track(build)`), never a name or an
object. The payload the tracker offers that function holds the
resolved path, the page title and the referrer, so the shim SHALL
return a payload built from an allowlist and SHALL pass nothing else
through. A page view carries exactly `website`, `hostname`, `screen`,
`language` (the tracker's own values) and `url` (the route name). An
event carries those five, with `url` the route name of the last page
view, plus `name` and, when the event has properties, `data`. No
`title`, no `referrer`, and no key a later tracker adds.

THE TRACKER ARRIVES AFTER THE BUNDLE: the server's tag runs after the
bundle's own script, so the shim SHALL look for Umami's global at
each send, never once at import. A send made before the page's `load`
event while the global is absent SHALL be held and sent, in the order
made, on `load` or just ahead of the next send made once the global
exists, whichever comes first; with the global still absent after
`load` it is dropped.

THE OLDEST SUPPORTED TRACKER is Umami v2.1.0, the first release tag
whose `track` takes a function. An older tracker records nothing from
the web UI (v2.0 refuses the function, v1 has no `umami.track`) and
receives no path and no title from the shim.

#### Scenario: Umami's own tracking is off
- **WHEN** a deployment configures umami
- **THEN** the injected tag carries the script URL, the website id and
  `data-auto-track="false"`, and nothing else; with that attribute
  removed or renamed the tag's cell reds

#### Scenario: A send carries the allowed keys and no others
- **WHEN** the tracker's own payload holds a page title, a resolved
  path, a referrer, a tag and a distinct id, and the SPA sends a page
  view and then an event
- **THEN** each payload holds exactly the keys named above, with the
  route name as `url`; a `title` or a `referrer` passed through, the
  path taken as `url`, or the object or name form in place of the
  function form reds

#### Scenario: A page view made before the tracker has run is sent once it has
- **WHEN** the page has not loaded, the tracker's global does not yet
  exist, two page views are made, and then the tracker runs and the
  page loads
- **THEN** the tracker receives both route names, in order, once each;
  with the global read once at import, or with nothing held, it
  receives none

#### Scenario: No tracker, nothing sent later
- **WHEN** the page has loaded without the tracker's global and a page
  view is made
- **THEN** it is dropped: a tracker that appears afterwards receives
  only what is made after it

#### Scenario: An unknown settings section is not sent
- **WHEN** the SPA lands on `/settings?section=secret-project`
- **THEN** the page view's `url` is `settings`; with the section sent
  unchecked the cell reds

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

