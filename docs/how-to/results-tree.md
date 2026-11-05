# Query the results tree and report URLs

How to navigate large test runs with server-side grouping (the results
tree API), what the standalone `/testruns/{id}/report/` URL serves, and
how filtered report datasets work. All examples assume `tor` is an API
key with `results:read` (queries) on the target project.

## The results tree API

Flat result lists stop being navigation past a few hundred rows. The
tree API groups a run's results server-side and answers one lazy level
per request — node summaries first, children only when expanded:

```sh
tor="Authorization: Bearer tor_…"
base="http://localhost:8080/api/v1/projects/demo/testruns/<runId>/results/tree"

curl -H "$tor" "$base?group_by=suite"
```

```json
{
  "data": {
    "groupBy": "suite",
    "levels": ["parentSuite", "suite", "subSuite"],
    "node": "",
    "children": [
      {
        "type": "group",
        "key": "Web",
        "name": "Web",
        "path": "Web",
        "counters": {"total": 4, "failed": 2, "passed": 1, "skipped": 1, "broken": 0, "unknown": 0, "flaky": 0},
        "expandable": true
      }
    ],
    "truncated": false,
    "totalChildren": 3,
    "results": 6
  }
}
```

Every group child carries `path` — echo it back as `?node=` to expand
that node (one level per request, truly lazy):

```sh
curl -H "$tor" "$base?group_by=suite&node=Web"          # suites under Web
curl -H "$tor" "$base?group_by=suite&node=Web/Auth"     # subSuites
curl -H "$tor" "$base?group_by=suite&node=Web/Auth/Login"  # the result leaves
```

Grouping keys:

| `group_by` | levels |
|---|---|
| `suite` | `parentSuite` → `suite` → `subSuite` |
| `behaviors` | `epic` → `feature` → `story` |
| `package` | the `package` label |
| `file` | the case's source file (the upload's result file name) |
| any label key | e.g. `severity`, `owner`, `ALLURE_ID` — Allure-3-style flexible grouping |

Missing levels are **skipped, never rendered as `Unknown …` nodes** —
the exact behavior of the vendored Allure report's tree builder
(`@allurereport/plugin-api`, `byLabels` drops absent levels per
result): a result missing intermediate labels attaches to its nearest
known ancestor, and a result with no labels for the grouping is a
result leaf at the root. A node can therefore hold groups and result
leaves side by side. `path` is opaque — treat it as a token and echo it
verbatim (values containing `/` are escaped).

**Counts** are per-node and always over the node's full subtree
(post-filter), even when children are capped. The tree covers the run's
latest attempts; retries stay per-result detail — matching the report
viewer's tree.

**Filters** apply server-side before grouping, with the same RSQL
grammar as the results list:

```sh
curl -H "$tor" "$base?group_by=suite&filter=status==failed"
```

When a filter change empties a node, expanding it answers `404
tree-node-not-found` — refetch the root instead of expanding stale
paths.

**Caps**: `limit` bounds the children returned per node (default 200,
max 1000); `truncated: true` plus `totalChildren` tell the UI more
exist.

**Which tabs exist** is a project setting (`add-grouping-settings`,
evolved by add-report-refinements item 9): the tree API's companion
endpoint serves the effective list — the project's `grouping_options`
(an ordered subset of `suites | behaviors | packages`; absent → Suites
only, empty → the hide-all) mapped to `group_by` keys. Flat is not in
the list — it is the web's always-offered display mode:

```sh
curl -H "$tor" "http://localhost:8080/api/v1/projects/demo/results/groupings"
# {"data":[{"key":"suite","label":"Suites"}]}
```

The web renders exactly these tabs, in this order — see
[settings planes](settings-planes.md#grouping-tabs-grouping_options)
for editing the setting.

## The standalone report URL

`/testruns/{id}/report/` negotiates what it serves:

- **Runs with an uploaded report snapshot** (the `report_snapshot`
  artifact — remote imports with `--include-report`, landing with the
  remote-import change) serve **that snapshot as-is**: a zip download,
  byte-identical to what was imported. The download is inert by
  construction (`Content-Disposition: attachment`, `nosniff`,
  `default-src 'none'`) — uploaded report HTML/JS never executes on the
  Testorama origin.
- **Every other run** serves the embedded viewer: the synthesized shell
  plus the run's synthesized data files (the same dataset the report
  consumes).

The report-status endpoint tells you which:

```sh
curl -H "$tor" "http://localhost:8080/api/v1/projects/demo/testruns/<runId>/report"
# {"data": {"mode": "artifact" | "embedded" | "link", …}}
```

The snapshot link contract (for tooling that writes snapshots directly):
the testRun property `report_snapshot` names the snapshot's
content-addressed storage key, and the key must be registered in that
testRun's upload registry. A link that fails that ownership check or
whose blob was pruned answers an explicit "stale link" error at the
mount — never foreign bytes, never a silent fallback.

## Filtered report datasets (`?dims=`)

The viewer's data files accept dimension filters over the
label/env/param vocabulary shared with the Filter Builder and the
metrics series API:

```sh
curl "http://localhost:8080/testruns/<runId>/report/awesome/widgets/statistic.json?dims=platform=android"
curl "http://localhost:8080/testruns/<runId>/report/awesome/widgets/default/tree.json?dims=label:severity=blocker&dims=param:env=staging"
```

- bare `key=value` matches a **label or a parameter** of that name
  (Allure's `platform`/`serial` style),
- `label:`, `param:`, `env:` prefixes pin the vocabulary (`env:` is
  run-level: the testRun's environment properties),
- entries are repeatable params or comma-separated lists; values
  containing commas use the repeatable form.

Filtered responses carry their own ETag (a 304 is always the same bytes
for the same filter set). Requests without `dims=` are byte-identical
to the unfiltered dataset — filters are a derived view, never a
rewrite.
