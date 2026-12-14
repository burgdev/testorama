# Report UX refinements: separator, overview default, background loading

Status: Proposed (user feedback 2026-11-07, three batches verbatim)

## Motivation (user, verbatim)

1. "In compare mode and normal test view mode the separation line shows
   different on hover (where I can move it). (1. image compare separator
   hovered, 2nd the same in normal mode, circle around the split line).
   Unify this, make sure it is the same style everywhere a split view is
   used (currently only this two I think. I prefer the compare style
   (move obvious), maybe the line a bit thinner. Maybe also show a small
   drag handle in the middle to make it obvious?"

2. "Min-width can be lower for both. max-width should be around 500 to
   600px."

3. "When I open a report instead of the 'Select a test' button show the
   'Overview' dashboard. Similar to what we see here:
   http://127.0.0.1:8670/projects/demo/testruns/run_01M6TY4GYAK29WFBFNPP5MDEEQ
   Then this view (…run_…) is not needed any more, the overview is shown
   instead of a test, either when a test is closed or overview button is
   clicked. Instead of `(< Overview)` add `(< back) (Overview)`."

4. "When I have a report open … It always loads in the background some
   data again, why? Is this to check if there is new data? Would one
   meta endpoint not be enough? Just check if it was modified?"

5. "The loading is not good done in the frontend, It rebuild always the
   test list view, without any changes. This lead to flickering, which
   is bad. Do we need the background loading? And if so probably not
   that often (or just for test report which are live (still loading).
   But others it is okay to do it maybe every 30s or even 1 minute or on
   tab in view again…"

## Root causes (investigated)

- The split separator: two hand-rolled CSS treatments (compare view vs
  report list/detail); no shared component or token.
- The report placeholder: TestRunReportView renders a "Select a test"
  empty state when no `#res_` is selected; the run-detail route renders
  the Overview dashboard — two surfaces for the same job.
- The background loading: `stores/live.ts` falls back to a 3-second
  poll (`POLL_INTERVAL_MS = 3000`) after 4 SSE failures (common behind
  proxies), and every reconnect/poll tick fires `onResume` →
  `scheduleLiveRefresh` → a FULL report-state refetch. The refetch
  replaces the list wholesale (new array identity → full re-render)
  even when nothing changed → the flicker the user sees. Finished runs
  poll exactly like live ones.

## What changes

### 1. One split separator (SplitPane law)

- A shared separator style (component or CSS layer) used by EVERY split
  view: the report list/detail split and the compare entry split today.
- Style: the COMPARE treatment (user preference: "move obvious"), line
  a touch thinner, plus a small centered drag handle (grip) visible on
  hover; keyboard-resizable (aria-valuenow etc. preserved).
- Width bounds: lower min-width on BOTH panes; max-width for the
  list/left pane around 500–600 px.
- Tokenized in DESIGN.md/brand.css (not per-view CSS).

### 2. Overview is the report default (Allure-parity behavior)

- Opening a report (`…/report`) with no test selected shows the OVERVIEW
  dashboard (the same summary the run-detail route renders) instead of
  the "Select a test" button.
- The run-detail route (`…/testruns/run_…` without `/report`) is
  retired: it redirects to the report route (which now covers it).
- Nav in the report: `(< back)` (returns to overview / closes the
  selected test) + `(Overview)` (explicit overview button) — replacing
  the single `(< Overview)`.

### 3. Background loading: cheap-check first, no rebuild without change

- LIVE runs (status loading/running): SSE stays the arrival channel;
  refresh on actual events (unchanged).
- FINISHED runs: no 3-second anything. The background check runs at a
  slow cadence (30–60 s) AND on tab re-focus (`visibilitychange`), and
  is a CHEAP modified-check first: compare a small summary projection
  (status/counters/updatedAt) before refetching the heavy report state.
- Server-side meta endpoint: the user asked ("would one meta endpoint
  not be enough?"). The frontend guard above delivers the behavior with
  the existing endpoints NOW; a dedicated lightweight meta endpoint
  (run summary/version) is the follow-up optimization once the server
  zone is free (orgs-slice-2 owns it currently) — noted here so it is
  not lost.
- NO-FLICKER LAW: when the fetched data is unchanged, the test list is
  NOT rebuilt (deep-equal/stable-key guard or versioned envelope);
  changed rows update in place; scroll, selection, and expanded state
  survive every background refresh.

## Impact

- web/src: report + compare views, the live store, the router (route
  retirement), DESIGN.md tokens, tests.
- Server: none in this change (the meta endpoint is a noted follow-up).
