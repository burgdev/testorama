# ui-refactor Specification (delta)

## ADDED Requirements

### Requirement: One split separator everywhere

Every resizable split view (the report's list|detail split, the
compare page's list|pair split) MUST use ONE shared separator
treatment (a single component consuming `--tor-split-*` tokens from
brand.css): the compare hover behavior the user picked ("move
obvious" — the accent line on hover/drag/focus), a resting line
thinner than the compare page's old 6px block, and a small centered
drag handle (grip dots) revealed on hover, drag, and keyboard focus.
The WAI-ARIA focusable-separator pattern is preserved: aria-orientation,
aria-valuemin/max/now in the view's own units, arrow-key resizing,
Home/End bounds, double-click AND Enter reset; pointer drags persist
on release, never per move. Width bounds: the minimum pane width is
LOWER for both panes (240px list / 280px content) and the list/left
pane is capped at 560px (the 500–600px band).

#### Scenario: Same separator, both splits

- **WHEN** a user hovers the report's list|detail separator and the
  compare page's list|pair separator
- **THEN** both show the identical accent line + grip handle treatment
  (one component, one token set — no per-view separator CSS)

#### Scenario: Keyboard resize and reset

- **WHEN** the separator has keyboard focus and the user presses
  ArrowLeft/ArrowRight, Home/End, or Enter
- **THEN** the split steps in the view's units, hits its bounds, or
  resets to its default — with aria-valuenow tracking every change

### Requirement: The overview is the report's default pane

Opening the report route with no `#<result-hash>` selection MUST
render the run's OVERVIEW dashboard in the details pane (the same
composed RunOverviewView the run-detail route rendered — composed,
never duplicated; embedded mode drops its Show report button),
matching the vendored AWESOME report, which opens on its overview.
The header navigation is `(< back)` (closes the selected test,
disabled when nothing is selected) plus an `(Overview)` button
(explicit destination); both return to the overview pane. The bare
run-detail route (`/projects/{p}/testruns/{run}` without `/report`)
is RETIRED: it redirects to the report route preserving query and
hash, and no in-app surface links to it anymore.

#### Scenario: Report opens on the overview

- **WHEN** a user opens `…/testruns/{run}/report` with no hash
- **THEN** the right pane is the overview dashboard (summary donut,
  trend, environment, executor) — no "Select a test" empty state

#### Scenario: Back from a test

- **WHEN** a test is selected and the user clicks `(< back)` or
  `(Overview)`
- **THEN** the selection closes (the hash empties) and the overview
  pane returns; scroll, filters, and tree expansion survive

#### Scenario: Legacy run URL

- **WHEN** a user opens `/projects/{p}/testruns/{run}` (old bookmark,
  link, or history entry), with any query and hash
- **THEN** the route redirects to `…/testruns/{run}/report` with the
  query and hash intact

### Requirement: Background loading is cheap-check first and never rebuilds unchanged data

FINISHED runs (lifecycle ≠ live) MUST NOT heavy-refetch on transport
ticks: the live store's polling-fallback/resume advisories trigger a
CHEAP summary-projection compare first (one light testrun-detail
fetch; status/counters/resultSeq/finish/hidden fields — the dedicated
server-side meta endpoint is the noted follow-up), and only a changed
projection escalates to the heavy refetch (results list + tree). The
finished-run background check cadence is 30–60s plus an immediate
check on tab re-focus (visibilitychange). LIVE runs are unchanged:
SSE arrivals still refresh on events. NO-FLICKER: when fetched data
is unchanged, the view keeps the previous reactive identities (no
results-array or run-object replacement), so the list is not rebuilt
and scroll, selection, and expanded state survive every refresh.

#### Scenario: Polling tick on a finished run

- **WHEN** the 3s polling fallback ticks while the run's summary is
  unchanged
- **THEN** at most the light summary check ran — no results/tree
  refetch, no list rebuild, no watcher re-fan-out

#### Scenario: The run actually changed

- **WHEN** a background check sees a changed summary projection
- **THEN** the heavy true-up runs (results, tree, header counters) and
  the pane reflects the new state

#### Scenario: Live settle with identical data

- **WHEN** a live run's debounced SSE settle refetches and the
  payloads are byte-identical
- **THEN** the previous state identities are kept — the derived
  watchers do not re-fire and the visible rows are not rebuilt
