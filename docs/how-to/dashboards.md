# Build custom dashboards

Testorama dashboards are grids of chart **widgets** driven by one JSON
document per dashboard — the Grafana model: a `gridPos` rectangle per
widget on a 12-column grid, a registered widget type, and a guided query
(source + RSQL filter + group-by + window). Project dashboards are
curated by maintainers for everyone; **personal** dashboards belong to
you alone. The builder UI (drag/drop, resize, one-click templates) lands
with the web slice — the API below is the whole surface today, and the
shipped **default templates** are served read-only so any client can
render or copy them.

This guide covers: the document model, widget types and their queries,
scoping (who sees and edits what), the batched widget-data endpoint, and
how standing filters apply to every chart automatically.

## The document model

A dashboard is `{version, name, widgets: [...]}`; one widget is:

```json
{
  "id": "w1",
  "type": "verdict-trend",
  "title": "Verdicts over the last runs",
  "gridPos": {"x": 0, "y": 0, "w": 12, "h": 4},
  "query": {
    "source": "runs",
    "filters": "lifecycle == finished",
    "groupBy": "",
    "window": {"limit": 30}
  },
  "option": {}
}
```

- `gridPos` places the cell on the **12-column grid** (`x` 0–11, `w`
  1–12 with `x + w ≤ 12`, `h` 1–24). Validation is honest: a bad
  rectangle, an unknown type, a duplicate id, or an unparsable `filters`
  RSQL is a `400` at save time — a stored document always round-trips.
- `query.source` selects the population: `runs` (testRuns), `results`
  (latest results grouped by a **label kind** from the project's
  registry), or `metric` (a metric-history series).
- `option` is a raw **ECharts option override** (the advanced lane):
  opaque JSON here, merged client-side over the generated chart. ≤16 KB.
- Document version is currently `1`; other versions are refused.

## Widget types (slice 1)

| Type | Source | Reads |
| --- | --- | --- |
| `verdict-trend` | `runs` | Stacked pass/fail/broken/skipped/unknown counts per run, oldest first. |
| `counts-bar` | `runs` \| `results` | Run counts grouped by any registry key (built-in testRun field or property), or result counts grouped by a label kind. |
| `verdict-pie` | `runs` | The latest run's status mix. |
| `metric-line` | `metric` | A metric-history series (`query.metric` = name, optional `dims`, `groupBy`, window). |
| `quality-stack` | `runs` | Known / new / flaky counts per run (defect-aware quality). |
| `kpi` | `runs` | One number tile over the latest run: `pass_rate` (default), `new_fails`, `known_fails`, `flaky`, `total`, `passed`, `failed`. |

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
        "version": 1, "name": "Regression watch",
        "widgets": [
          {"id": "w1", "type": "kpi", "title": "Pass rate",
           "gridPos": {"x":0,"y":0,"w":3,"h":2},
           "query": {"source": "runs", "metric": "pass_rate"}},
          {"id": "w2", "type": "verdict-trend",
           "gridPos": {"x":0,"y":2,"w":12,"h":4},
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
