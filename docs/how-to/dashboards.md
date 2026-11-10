# Build custom dashboards

Testorama dashboards are grids of chart **widgets** driven by one JSON
document per dashboard — the Grafana model: a `gridPos` rectangle per
widget on a 24-column grid, a registered widget type, and a guided query
(source + RSQL filter + group-by + window). Project dashboards are
curated by maintainers for everyone; **personal** dashboards belong to
you alone. The builder UI ships the whole edit surface (drag/resize,
keyboard placement, undo, the filter bar), and the **default templates**
are served read-only so any client can render or copy them.

This guide covers: the document model (v2), widget types and their
queries, scoping (who sees and edits what), the builder and filter-bar
UI, the batched widget-data endpoint, and how standing filters apply to
every chart automatically.

## The document model (v2: the 24×40 grid)

A dashboard is `{version, name, widgets: [...], filters?, refresh?}`;
one widget is:

```json
{
  "id": "w1",
  "type": "verdict-trend",
  "title": "Verdicts over the last runs",
  "gridPos": {"x": 0, "y": 0, "w": 24, "h": 7},
  "query": {
    "source": "runs",
    "filters": "lifecycle == finished",
    "groupBy": "",
    "window": {"limit": 30},
    "ignoreDashboardFilters": ["time"]
  },
  "display": {"xLabels": "angled", "runLabel": "title+date", "legend": "auto"},
  "option": {}
}
```

- `gridPos` places the cell on the **24-column grid** (`x` 0–23, `w`
  1–24 with `x + w ≤ 24`, `h` 1–44; rendered rows are 40px with a 12px
  gap). Validation is honest: a bad rectangle, an unknown type, a
  duplicate id, or an unparsable `filters` RSQL is a `400` at save time
  — a stored document always round-trips.
- **v1 documents (12 columns, 72px rows) stay valid forever**: a v1
  save is accepted, checked against the v1 bounds, and stored migrated
  to v2; reads normalize v1 rows to v2 automatically. The migration
  doubles `x`/`w` and scales `y`/`h` pixel-true, keeping every
  widget's rendered geometry within one v2 row of the original.
- `query.source` selects the population: `runs` (testRuns), `results`
  (latest results grouped by a **label kind** from the project's
  registry), or `metric` (a metric-history series).
- `query.ignoreDashboardFilters` opts a widget out of dashboard filter
  layers (`vars`, `adhoc`, `time` — the pinned layer defines the board
  and can never be ignored). Opted-out widgets carry a mark in their
  header so nothing is silent.
- `display` stores the per-widget display preferences (x-axis label
  mode, run label mode, legend mode); `option` is a raw **ECharts
  option override** (the advanced lane): opaque JSON here, merged
  client-side over the generated chart, ≤16 KB.
- `filters` declares the dashboard's filter layers (below); `refresh`
  is the auto-refresh default in seconds (0 = off, min 30).
- Document version is currently `2`; `1` is migrated, anything else is
  refused.

## Run labels: what the x-axis calls each run

Trend widgets (`verdict-trend`, `quality-stack`) name every run on the
x-axis. `display.runLabel` picks the identity:

| Mode | Label | Example |
| --- | --- | --- |
| `auto` (default) | Title + date when titles span days, date when titles are missing or all identical, title otherwise. | `Nightly · Nov 8` |
| `name` | The full run title. | `Python demo suite #25` |
| `short-name` | The distinguishing tail: a trailing `#N`, else the run's short id. | `#25` |
| `short-id` | The run's short id (see below). | `RUN-STV7QT7` |
| `sequence` | The executor's build order when the point carries one, else the `#N` tail, else the short id. | `#25` |
| `date` | The run date (time-of-day when several runs share a day). | `Nov 8` |

Legacy documents that stored `title` / `title+date` still load (they
read as `name` / `name` + date).

Tick **Append date/time** (`display.runLabelDate`) to compose the
identity with its date or time on one line: `#25 · Nov 8`, or
`RUN-STV7QT7 · 14:02` when the whole window is a single day. The full
name keeps the two-line title-over-date treatment instead.

**Run short ids.** Everywhere a run id is shortened for display
(defect pages, run lists, compare pickers, charts) the form is
`RUN-` + the **last 7 characters** of the id's ULID body:
`run_01M6VZA2NM02VB4BP69STV7QT7` reads `RUN-STV7QT7`. The id's first
characters are a timestamp many concurrent runs share, so a prefix cut
would be ambiguous; the random suffix is the identity. Hovering a short
id shows the full id (the `title` attribute); lookups still want the
full id.

## Widget types (slice 1)

| Type | Source | Reads |
| --- | --- | --- |
| `verdict-trend` | `runs` | Stacked pass/fail/broken/skipped/unknown counts per run, oldest first. |
| `counts-bar` | `runs` \| `results` | Run counts grouped by any registry key (built-in testRun field or property), or result counts grouped by a label kind. |
| `verdict-pie` | `runs` | The latest run's status mix. |
| `metric-line` | `metric` | A metric-history series (`query.metric` = name, optional `dims`, `groupBy`, window). |
| `quality-stack` | `runs` | Known / new / flaky counts per run (defect-aware quality). |
| `kpi` | `runs` | One number tile over the latest run: `pass_rate` (default), `new_fails`, `known_fails`, `flaky`, `total`, `passed`, `failed`. |

## Trends link their runs

Every chart that plots per-run data is clickable: click a bar (or a
point) in a `verdict-trend` or `quality-stack` widget and Testorama
opens that run's report. The `verdict-pie` stands for exactly one run
(the latest), so any segment opens that run. Charts that plot
aggregates (`counts-bar`) or metric captures (`metric-line`) are not
linked and do not show the pointer cursor, so a click never promises
a destination that does not exist. TV/kiosk boards render without
the links, and the builder's preview cells do not navigate.

Keyboard and screen-reader users reach the same links as a visually
hidden anchor strip under each linked chart: Tab into a widget and
the strip appears along the chart's bottom edge, one real link per
run (middle-click and open-in-new-tab work there too).

The project overview's pass-rate curve follows the same rule in
miniature: the whole curve links to the latest run's report (clicking
it opens the run, not the project; click the card elsewhere to open
the project).

## Scoping: project vs personal

Scoping follows the saved-filters pattern:

- **project** — readable by everyone in the project; created, edited and
  re-scoped by maintainers (`project-settings:write`).
- **personal** — created and edited by the owner; invisible to everyone
  else (another user's read is a `404`, never a leak). Anyone who can
  save a saved filter (the editor role and up) can create personal
  dashboards; viewers are read-only.

Re-scoping a dashboard is a management act: only a maintainer moves a
dashboard between scopes. Every mutation is audited
(`dashboard.create|update|delete`) and broadcast as `dashboard.*` SSE
events on the project topic.

```console
$ curl -X POST "$BASE/api/v1/projects/demo/dashboards" \
    -H 'Authorization: Bearer …' -H 'Content-Type: application/json' \
    -d '{
      "name": "Regression watch",
      "scope": "personal",
      "doc": {
        "version": 2, "name": "Regression watch",
        "filters": {"pinned": "lifecycle == finished"},
        "widgets": [
          {"id": "w1", "type": "kpi", "title": "Pass rate",
           "gridPos": {"x":0,"y":0,"w":6,"h":4},
           "query": {"source": "runs", "metric": "pass_rate"}},
          {"id": "w2", "type": "verdict-trend",
           "gridPos": {"x":0,"y":4,"w":24,"h":7},
           "query": {"source": "runs", "filters": "build.name == nightly",
                     "window": {"limit": 30}}}
        ]
      }
    }'
```

The other routes: `GET …/dashboards` (menu), `GET|PUT|DELETE
…/dashboards/{id}`, and `GET …/dashboards/templates`.

## Default templates

Three read-only templates ship as code constants — **Last test runs**
(KPI tiles + verdict trend), **Trends** (verdict trend + quality stack)
and **Quality** (quality stack, severity mix, verdict counts). They are
never stored: `GET /api/v1/projects/{p}/dashboards/templates` serves
fresh copies, and "save as" is a normal create with the template's doc.

## The builder: edit mode, keyboard, undo

Open any board's **Edit** action (the tab strip's Edit button — the one
primary edit door; an empty board offers **Add widgets** in its place)
and the board flips into the grid editor:

- The grid is visible: lanes behind the widgets, per-widget edit bars
  (the drag handle), and resize grips on the right/bottom edges and the
  corner. Every widget carries a minimum size for its type (KPI 4×2,
  pie 6×6, charts 8×5).
- **Keyboard**: Tab to a widget, arrows move it one cell,
  Shift+arrows resize one cell, Delete removes it (with an Undo
  toast), Enter opens its configuration, Esc deselects. Every move is
  announced for screen readers.
- **Undo**: Ctrl+Z / Shift+Z walks a 50-operation history of layout
  and config edits; Ctrl+S saves. Esc never discards your draft, and
  leaving with unsaved changes raises an inline confirm (Keep editing /
  Discard / Save) that takes keyboard focus on Keep editing; closing
  the tab with unsaved changes gets the browser's own guard.
- **Add widget** places the new widget at the first free slot that fits
  its default size, selects it, opens its configuration, and pulses
  once so you can see where it landed.
- The right panel is the widget's configuration while one is selected
  (filter chips with a raw-RSQL mode, a group-by picker over the
  registry keys and label kinds, display preferences, and per-layer
  filter opt-outs) and the dashboard's settings otherwise (name,
  pinned and quick filters, default time range, auto-refresh, set as
  project default, delete). Configuration edits preview on the grid
  after a short debounce — no round trip to Save needed to see data.

## The filter bar: layers that compose

One row under the board tabs composes every widget's population:

- **Pinned filters** (lock glyph) are fixed by the author in the
  dashboard settings; viewers cannot remove them.
- **Quick filters** are author-declared menus (up to six); their values
  come from the project's facets, scoped by the pinned filter.
- **+ Filter** builds an ad-hoc filter with the same chip builder the
  test runs list uses. In edit mode it can be **pinned to the
  dashboard**.
- The **time range** picker narrows every widget's window (a widget
  with its own tighter window keeps it; a widget that opts out says so
  in its header).
- **Reset** appears once you deviate from the board's defaults.

Selections live in the URL, so a filtered board is a shareable link.
Layers compose as a plain AND with each widget's own filter; charts keep
their last data (dimmed, with a progress hairline) while refetching.

## One query surface: the widget-data batch

Every widget reads its data through ONE endpoint —

```console
$ curl -X POST "$BASE/api/v1/projects/demo/dashboards/data" \
    -H 'Authorization: Bearer …' -H 'Content-Type: application/json' \
    -d '{"queries": [
      {"ref": "w1", "type": "kpi", "query": {"metric": "pass_rate"}},
      {"ref": "w2", "type": "counts-bar",
       "query": {"source": "results", "groupBy": "severity"}}
    ]}'
```

— up to 16 queries per batch, answered in order, aligned on `ref`. A bad
query (unknown type, unknown label kind, bad window) answers **its own**
error and never fails its neighbors; results carry chart-ready payloads:
trend points, buckets, the latest run, a kpi value, or a full metric
series (the same shape as the metric history API).

### Standing filters apply automatically

Every widget query composes the caller's **standing filter** with the
widget's own RSQL before compilation — the same boundary the testRun
list enforces. A bounded viewer's dashboard never leaks an invisible
run: trends drop hidden runs, the pie and KPIs resolve the latest
*visible* run, label-kind counts see only visible runs' results, and a
widget filter that tries to widen the boundary (`label.platform !=
im910`) simply matches nothing. If the boundary cannot be resolved, the
whole batch refuses (500, fail-closed) rather than render an unbounded
chart.

## Fullscreen, TV mode, and auto-refresh

The ⟳ control in the board tab strip picks the auto-refresh cadence:
**Off · 30s · 1m · 5m · On run finish**. The choice rides the URL
(`?refresh=30`, `?refresh=run`), so a cadence is a shareable link; the
board's stored default (dashboard settings → Auto-refresh) applies when
the URL says nothing, and the URL always wins. Independently of the
timer, a finished testrun in the project refreshes the board through
the live event stream — boards update when the data changes, not only
on a timer.

**Fullscreen** (`⛶` in the tab strip, or Open fullscreen in a tab's
context menu) opens the board at `?nav=0`: no sidenav, no topbar, no
tabs — a slim 40px header carries the board name, the active filters as
read-only chips, a "last updated" stamp with a live dot while
auto-refresh runs, and Exit / browser-fullscreen buttons on the right.
**Esc leaves the fullscreen board** (the same key first returns from a
focused widget), keeping every filter in the URL.

**TV / kiosk** adds `&tv=1` (for example `?nav=0&tv=1&refresh=60`): the
board scales up 1.25× (`--tor-dash-scale` — text, KPI values, chart
fonts), every interactive affordance hides, and the header auto-hides
after three seconds without pointer movement (any movement brings it
back; keyboard focus always keeps it on screen).

## Focus one widget, embed one widget

A widget's `⋯` menu offers **View larger** — the widget renders across
the full board area (`?focus=<wid>`) with the filter bar still active;
Esc or Back returns. **Copy embed code** builds a same-origin `<iframe>`
snippet for the widget's standalone URL:

```text
/projects/{project}/dashboards/{id}/widgets/{wid}?nav=0
```

The standalone widget page renders edge to edge with an optional title
bar (`?title=0` hides it), inherits the board's URL filter grammar
(`?v.*`, `?filter`, `?from`/`?to`), the refresh cadence (`?refresh=`),
and can force its scheme with `?theme=light|dark` (otherwise it follows
the viewer). Embedding works same-origin (for example an internal page
or plugin UI on the Testorama host): the session cookie authenticates
and every visibility rule and standing filter applies as the viewer.
Cross-origin embeds are not supported — share links arrive in a later
slice.
