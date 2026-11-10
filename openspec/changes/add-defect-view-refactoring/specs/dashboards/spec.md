# Dashboards spec delta (owner round 3, item 9: trends linked to runs)

Owner ask, verbatim (proposal.md owner round 3): "In the dashboard and
everywhere else where we have trends I want them linked to the actual
test run .."

## ADDED Requirements

### Requirement: The project overview's pass curve links the latest run
The projects landing's per-card pass-rate curve SHALL be a single link
to the card project's LATEST run report. The curve link's accessible
name SHALL state both the trend fact (plotted run count, latest pass
rate) and the destination. Clicking the curve SHALL open the run
report WITHOUT triggering the card's own open-project navigation; the
card remains clickable elsewhere. A card with no plotted runs SHALL
render no curve link. Per-point hit areas are deliberately NOT built:
a 32px decorative polyline offers no honest per-point hover grammar
and per-point anchors would add up to 12 tab stops per card; full
per-run navigation lives on the project boards, where the trend charts
link every point.

#### Scenario: the curve opens the latest run, the card opens the project
- **WHEN** a viewer clicks a card's pass curve
- **THEN** the app navigates to the latest run's report and the card's
  open-project handler does not fire
- **WHEN** a viewer clicks the card elsewhere (or focuses it and
  presses Enter)
- **THEN** the project opens at its opening section as before

#### Scenario: a project without runs has no dead link
- **WHEN** a project card renders with no plotted runs
- **THEN** no curve link renders (the honest "no runs yet" state
  stands)

### Requirement: Other trend surfaces follow the same law
Every other per-run trend surface SHALL expose its runs the same way: the
defect header's history dots already link their runs (FX-2); the defects
registry overview's occurrence chart is reworked by the parallel
defects-polish lane and SHALL adopt run links in its follow-up (noted
here so the ask's coverage is explicit, not silently dropped).

#### Scenario: A linked chart clicks through to its run
- **WHEN** a user clicks a bar of a verdict-trend chart that carries a run
- **THEN** the app opens that run's report (named route, never a raw URL)

## MODIFIED Requirements

### Requirement: Trend charts link their runs
Every dashboard chart that plots per-run data SHALL navigate to the
clicked point's run report. A `verdict-trend` or `quality-stack` chart
SHALL open the run at the clicked x position (every stacked series
shares the run axis, so any segment of a column opens that column's
run); a `verdict-pie` stands for exactly one run (the latest) and
SHALL open that run from any segment. Charts that plot no single run
(counts-bar buckets are aggregates; metric-line points are metric
captures) SHALL NOT navigate and SHALL NOT show a pointer cursor, so
the cursor never promises a destination that does not exist. Links
SHALL be off entirely on TV/kiosk boards (a stray click must not
navigate the display) and in the builder's preview cells. Navigation
SHALL use the SPA router's named `testrun-report` route (or a
safeHref-vetted same-origin path in anchor form), never a raw URL
string.

#### Scenario: clicking a trend column opens that run's report
- **WHEN** a viewer clicks any status segment of the column at x
  position i on a verdict-trend or quality-stack widget
- **THEN** the app navigates to the testrun-report route for the run
  at index i of the plotted series, and no navigation happens for an
  out-of-bounds or missing click position

#### Scenario: the verdict pie opens its one run
- **WHEN** a viewer clicks any status segment of a verdict-pie widget
- **THEN** the app navigates to the report of the latest run the pie
  summarizes (a pie segment names a status within one run, never a
  second run)

#### Scenario: aggregates show no false affordance
- **WHEN** a viewer hovers a counts-bar bucket or a metric-line point
- **THEN** the cursor stays default and a click navigates nowhere

#### Scenario: keyboard and screen-reader access to the run links
- **WHEN** a linked chart renders
- **THEN** it carries a fallback list of real anchors, one per linked
  run (label = run title or short-id form, full id on the anchor's
  title attribute), visually clipped until keyboard focus reveals the
  strip over the chart's bottom edge without shifting the canvas;
  anchor hrefs pass the safe-URL allowlist and modifier-clicks
  (middle-click, open in new tab) keep working

#### Scenario: TV mode and the builder stay inert
- **WHEN** a board renders in TV/kiosk mode (`?tv=1`) or a widget
  renders as a builder preview cell (no project context)
- **THEN** no fallback list renders and chart clicks navigate nowhere
