# Proposal: fix-report-deeplink-selection-race

## Why

THE FINDING (the lane `799f31b1`, `fix-deps-npm-web-2026-12-16` at `30a5d3f7`,
its proposal's queued list item 2, its `61-matrix-*` and `ab-diag2`): under
the new journey harness (Playwright 1.66.0 / Chromium 160) a same-document
fragment deep link issued right after the page's first load — the journey
cell's `setTheme` (`goto` of the bare report, then `goto('…/report#<rid>')`)
— intermittently leaves the result UNSELECTED within the cell's 15 s: no
detail, no tabs. The lane's matrix: base build + old harness (1.64.1 /
Chromium 1248) 10/10; tip + old harness 10/10; base + new harness 8/10; tip
+ new harness 9/10 — the web build is not the variable, the browser is; the
race predates the dependencies change and users on a current Chromium may
meet it today. That change HELD the Playwright update back (its option (c));
THIS change cures the race and carries the Playwright 1.66 move with it.
The exposure is read honestly under "What does NOT change": the harness's
shape first, a person's second.

The owner's standing word, carried verbatim: **"Fix the open issues first .."**
Its reading here: the open issue is this queued residual, and it is cured
BEFORE the harness move it blocks — the move rides behind the cure in the
same change, proven by the whole journey battery twice under the new browser.

## The race as the code reads it (symbols, no line numbers)

The finding placed the race "in the report's hash selection". The code says
the report's selection is never reached. The flat report URL the journey
suite, old bookmarks and stale client-side histories use is NOT the report's
route: `router/routes.ts` matches `/projects/:pathMatch(.*)*` to the record
`project-space-redirect`, a lazy RESOLVER component
(`views/ProjectSpaceRedirect.vue`, `onMounted`: read `route.params.pathMatch`,
await the projects listing, then ONE `router.replace` onto the space-scoped
record, carrying `route.query` and `route.hash` read at that moment). The
report itself is the record `testrun-report`
(`/spaces/:spaceId/projects/:project/testruns/:testrunId/report`, the lazy
`views/TestRunReportView.vue`).

The sick sequence, measured (`timeline-new2.json`, `<main>` reads the
resolver's own "Opening…" to the end):

1. The document loads at the flat URL; the initial navigation mounts the
   resolver; its `onMounted` issues `router.replace(…/spaces/general/…)`
   with `hash: ''` — the URL carries no fragment yet. The replace is
   asynchronous: vue-router (`createWebHistory`; `pushWithRedirect`) resolves
   the entering record's lazy component and its guards before
   `finalizeNavigation` — the report view's JS and CSS chunks, cold on a
   fresh load (the CSS the long pole). From the replace's issue to its
   cancel that window measured roughly 100 ms here.
2. The app shell is `App.vue`'s own (`nav.sidenav` / `BottomBar`, outside
   `<router-view>`), so the journey fixture's `appReady` passes while the
   replace is still pending. The cell's second `goto` finds the URL
   unchanged and is a SAME-DOCUMENT fragment navigation: `popstate` →
   vue-router's listener (installed by `setupListeners` at `markAsReady`) →
   a navigation to the flat URL with `#<rid>` — the SAME resolver record —
   becomes `pendingLocation`.
3. That navigation finalizes at once (its component is already resolved):
   `currentRoute` carries the hash. The resolver's replace resolves
   `NAVIGATION_CANCELLED` (type 8) when its chunk lands.
4. The resolver is still the matched component and has spent its one
   `onMounted`: no second replace. The URL and the route carry `#<rid>`,
   `TestRunReportView` never mounts, and nothing selects — ever. Its own
   machinery (`parsedHash`, the `route.hash` watcher → `onHashChange` →
   `resolveRid`; the boot watcher's `resolveRid`; `watch(results)`) is
   sound and untouched: driven on the space-scoped URL it selected 20/20
   under the new browser, the 4 same-document runs included.

The healthy runs are the ones where the second `goto` landed AFTER the
replace finalized: the URL already read `/spaces/general/…`, so the goto
(to the flat URL with its fragment) was a cross-document load; the server's
301 and the resolver's redirect both carry the fragment, the report boots
with the hash (the boot watcher's `resolveRid`, then the local hit through
`watch(results)`) and selects.

The outcome is one binary fact — did the fragment navigation land INSIDE the
resolver's pending window — and the browser moves only the odds of landing
in it (measured below: 9 of 20 under Chromium 1248, 15 of 20 under 160).

## The reproduction (this spec's own; the scripts under the logs dir)

A private clone at `7415864c` (`main`), built by `./devtool web build`; the
seeded scratch server by the devtool's own journey setup
(`JOURNEY_PORT=8971 bash scripts/compile-slot.sh just _journey-serve`: the
demo seed + the journey extras, auth=none, `.journey/` state, pid recorded);
a private install of `@playwright/test` 1.66.0 under the clone (`.pw166/`,
git-excluded; Chromium 1259 = Chrome for Testing 160.0.8195.19, already in
the shared browser cache); the old harness from the clone's own
`web/node_modules` (1.64.1 / Chromium 1248). The probe
(`repro.mjs`) replicates the cell's steps exactly — the 390 touch context,
the theme init script, `goto(report)` (`load`), `appReady`'s own locator,
then `goto(report#<rid>)` — and waits 15 s for the Defects tab:

```
cd /home/tobias/.tmp-ci/deeplink-race-spec
OLD=$PWD/web/node_modules/.pnpm/playwright@1.64.1/node_modules/playwright
NEW=$PWD/.pw166/node_modules/playwright
L=/home/tobias/.tmp-ci/deeplink-race-spec-logs
node $L/repro.mjs "$OLD" http://127.0.0.1:8971 20 $L/11-repro-flat-old.json flat-old
node $L/repro.mjs "$NEW" http://127.0.0.1:8971 20 $L/11-repro-flat-new.json flat-new
SCOPED=1 node $L/repro.mjs "$NEW" http://127.0.0.1:8971 20 $L/10-repro-scoped-new.json scoped-new
node $L/timeline.mjs "$NEW" http://127.0.0.1:8971 8 $L/timeline-new2.json new
node $L/timeline.mjs "$NEW" http://127.0.0.1:8971 6 $L/timeline-new3.json new
```

| URL | harness | selected | unselected | the split |
|---|---|---|---|---|
| flat (`/projects/…`, the cells' form) | 1.64.1 / Chromium 1248 | 11 / 20 | **9** | the 9 unselected: ALL same-document; the 11 selected: ALL cross-document |
| flat | 1.66.0 / Chromium 160 | 5 / 20 | **15** | the 15 unselected: ALL same-document; the 5 selected: ALL cross-document |
| space-scoped (`/spaces/general/…`) | 1.66.0 / Chromium 160 | **20 / 20** | 0 | its 4 same-document runs: all selected |

`timeline.mjs` (`timeline-new2.json`, 8 runs, 4 sick) adds the proof of the
mechanism per run: the `afterEach` log shows the fragment navigation
finalize (`failure: null`) and, 70–130 ms later, a navigation to
`…/report` WITHOUT a hash resolve `failure: 8` — the resolver's replace,
issued before the fragment landed, cancelled by it; `<main>` reads
"Opening…" after 4 s; `location.hash` and `currentRoute.hash` carry `#<rid>`
throughout; no third navigation ever runs. `timeline-new3.json` (6 runs, 4
sick) adds the Resource Timing: the resolver's chunk lands, then the report
view's `TestRunReportView-*.js` and `-.css` load (the CSS 25–75 ms cold)
and the popstate lands inside that load in every sick run; in the healthy
runs both chunks were instant and the second `goto` was cross-document.

## What changes

- THE CURE, in the resolver alone (`ProjectSpaceRedirect.vue`): the
  reversed redirect answers every navigation that lands on the flat URL
  while an earlier redirect from it is still resolving — the params, query
  and hash read at that moment — instead of once per mount. A navigation
  that supersedes a pending redirect and lands on the flat URL again is
  followed by its own redirect, carrying its hash. A navigation that leaves
  the flat URL is not redirected (the record guard on `route.name`: before
  the listing await, and — the one the sequences exercise — after it). One
  edit in one file; the report view is byte-identical.
- THE PINS: a unit pin in `spaceRouting.spec.ts`'s "the reversed redirect"
  describe (the resolver's redirect held pending, a hash navigation onto the
  flat URL, the hold released: the router sits on the space-scoped record
  WITH the hash); the journey cells that carry the shape
  (`attach-picker-popover-390`, both themes; `report-attachments-sheet` pin 4)
  stay as the end-to-end pin, proven N of N under the new browser.
- THE PLAYWRIGHT 1.66 MOVE: `@playwright/test` ^1.64.1 → ^1.66.0 with its
  lockfile and browser build, behind the cure, proven by the whole journey
  battery twice and the two guard controls (see "Queued").
- THE DOCS: the resolver's header and the route record's comment state the
  law; the journey fixture's `appReady` doc says what it waits for (the
  shell) and what it does not (the view).

## What does NOT change

- `TestRunReportView.vue`: its selection law already IS "the parsed
  selection applies when the view is ready — the boot watcher's `resolveRid`,
  the loaded set's local hit through `watch(results)`, else the one-row
  fetch — once, and a later hash change reapplies it through the `route.hash`
  watcher". The spec states it (the reports delta); the code keeps it. The
  master's first shape (apply-when-ready inside the view) is honoured by the
  view as it stands — the defect was that the view never mounted.
- The journey cells' recipe: the flat URL + a fragment deep link right after
  the shell shows stays the cells' pin. THE EXPOSURE, HONESTLY — the
  harness's shape first: the battery is a legitimate consumer and this
  shape is what reds. A person's second: NO in-app path navigates onto the
  flat URL with a hash — every report link is by name, space-scoped; the
  copy-link actions copy the scoped URL the page sits on; the flat in-app
  links (`UnassignedRunsLane`, `MilestonesTable`) carry their hash from the
  start, read at mount (healthy); the one flat href with a fragment
  (`ReportExternalView`) is a cross-document load (healthy) — and during
  the window the page shows the shell and "Opening…" and no fragment link.
  A person meets the shape only by re-entering the SAME flat URL with a
  fragment — pasted, typed, or a bookmark clicked while the tab already
  sits on that URL — inside a window a slow first load leaves open (the
  listing fetch and the report chunk: roughly 100 ms here, longer cold or
  on a slow link). The cure is still owed: one edit, the battery consumes
  it, the slow-load reader exists. The lane's option (b) — the cells click
  the tree leaf instead — is not taken: it would hide the race, not cure
  it. THE SIBLING, named and not owed: `ReportRedirectView` (the legacy
  `/testruns/{id}/report`) has the same one-shot shape, but its URL is
  answered by the server with a 301 onto the awesome viewer's mount on
  every fresh load (`handleReportViewerRoot`) — the shape cannot reach it.

## Queued (returned to the master, not absorbed — A16)

- THE ORDER with `fix-deps-npm-web-2026-12-16`: that change's fix round 2
  carries the journey fetch guard's law by failure kind (`collectFetchFailures`
  in `helpers.ts`, the five cells' fold, the two committed controls
  `fetchGuard.e2e.ts`) — the guard the new harness makes necessary
  (`net::ERR_ABORTED` on a `goto` right after the first commit). This
  change's tasks name both orders: if that change lands first, the controls
  run as they stand; if this one lands first, the master carries that fold
  with this change's battery (a zone hand-over, flagged — never widened
  silently). The two batteries here prove whichever tree the move lands on.
- The browser install's garbage collection (the deps lane's first-round
  finding: `playwright install` removed shared browser builds with no live
  `.links` entry; 1248 restored with a protective entry) is an environment
  fact for the implementer's install step, not a product change.
- `perf.vis.ts`'s 60fps probe reds on this box at base (the deps lane's
  queued item 3): pre-existing, not this change's.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/deeplink-race-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate fix-report-deeplink-selection-race --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md`.
