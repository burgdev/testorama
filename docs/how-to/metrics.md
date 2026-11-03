# Collect metric history

Testorama keeps the numbers your tests *measure* — app startup time, sensor
readings, memory, device states — as per-case **history**, not just test run
statistics. Metrics ride along as ordinary Allure **attachments**, are
extracted at ingest, and survive raw-result and attachment pruning: you keep
every scalar and a per-run summary (min/max/mean/p95/count) forever, so the
"boot time trend for this test" answers survive cleanup. Query them through
the API today; the plot page lands with the native UI.

This guide covers: the three carrier formats, value types, the dimension
model (series identity vs breakdowns), grouping over point context
(`env.*`, `label.*`, `param.*`), chart preferences, and the retention story.

## Enable extraction (off by default)

Extraction is a per-project toggle — default **off**; nothing is extracted
until you say so (test run properties are cardinality landmines, and a
misdetected metric would be a permanent phantom series in a forever table).

```console
$ curl -X PUT "$BASE/api/v1/projects/demo/metrics/settings" \
    -H 'Content-Type: application/json' \
    -d '{"mode": "auto", "dims": [{"key": "device", "class": "identity"}]}'
```

- `off` — attachments stay plain attachments (default).
- `auto` — all three carriers extract; JSON envelopes additionally
  auto-detect by exact shape (see below).
- `strict` — **declared** carriers only: the `+metrics` MIME markers and the
  long-CSV reserved header (which is itself an unambiguous declaration).
  Undeclared JSON is never sniffed in strict mode.

Extraction failures never fail the upload: a malformed carrier is logged and
skipped, the attachment stays a normal attachment.

## The three carriers

| Carrier | Declared as | Auto-detected? | Shape |
| --- | --- | --- | --- |
| **Long CSV** | nothing needed | yes — first two header cells exactly `metric,value` | one row per named metric value; optional `unit`, `t` and dim columns |
| **Wide CSV** | MIME `text/csv+metrics` | never (wide headers are ambiguous) | first column `t`, one value column per metric; fans out to series at parse |
| **JSON envelope** | MIME `application/json+metrics` | in `auto` mode, by exact shape: object with `metric` + (`value` or `points`) and only known keys | scalar `value` or dense `points[]`, with `unit`, `type`, `dims` |

### Long CSV (the adapter-friendly default)

```csv
metric,value,unit,t,device
boot_ms,1234,ms,,SN-42
app_state,on,,,SN-42
```

Every column beyond the reserved `metric,value` pair is either `unit`, `t`,
or a **dim** (any other column name becomes a dim key). One row per value —
usually the scalar your test reports once.

Retention follows the row's shape: a row **without** a `t` value is a
forever-lived scalar; a row **carrying** a `t` value is a point of a dense
series and prunes with the attachment, exactly like the wide-CSV and JSON
`points[]` carriers (its per-run summary keeps the trend forever either
way).

### Wide CSV (dense series)

```csv
t,battery_v,rssi_dbm
0,3.9,-42
0.5,3.88,-44
```

Declared with `allure.attach(body, name="battery.csv",
attachment_type="text/csv+metrics")` — the structured-suffix MIME marker
(RFC 6839 style) is the standard extension point and Allure adapters accept
free-form type strings. Each column fans out to its own series. Wide CSV
cannot carry units; use long CSV or a JSON envelope when you need them.
Without the marker, a structurally identical CSV is **never** extracted.

### JSON envelope (scalar or dense, typed, with dims)

```json
{"metric": "boot_ms", "value": 1234, "unit": "ms", "type": "number",
 "dims": {"device": "SN-42"}, "plot": "line"}
```

or a dense series:

```json
{"metric": "battery", "unit": "V", "dims": {"cell": "1"},
 "points": [{"t": 0, "value": 3.9}, {"t": 0.5, "value": 3.88, "dims": {"cell": "2"}}]}
```

A top-level array of envelopes is fine. Point `dims` merge over (and win
against) envelope `dims`. `plot` is accepted as a chart hint and travels
with the test (rendering support is v2). In `auto` mode an *undeclared*
JSON body extracts only when it matches the exact envelope shape — a random
JSON response that happens to carry `metric` and `value` keys plus foreign
keys is left alone.

### Serving stays transparent

The `+metrics` marker never reaches a consumer: the report viewer's
synthesized data and the raw attachment endpoints present `text/csv` /
`application/json` (suffix dropped), so the embedded viewer and any
downstream tool render metric attachments exactly like any other CSV/JSON.
The marker survives verbatim in the database, where its job (carrier
detection at ingest) lives.

## Value types and time

| Type | Values | Stored as |
| --- | --- | --- |
| `number` | numeric literals | `value_num` (+ unit) |
| `state` | `on`/`off`/`true`/`false` | 1/0 + raw literal |
| `categorical` | any other string | raw string |

Types are inferred per value (a numeric literal is a number; state literals
are states; everything else is categorical) or forced with the JSON
envelope's `type` field (a forced type must be compatible — strict errors,
the attachment is skipped whole, never half-landed).

`captured_at` anchors to the **result's execution time** (`start_ms`) plus
the point's `t` offset in seconds — never ingest time, so re-uploads and
backfills cannot skew trends. A result without timestamps falls back to the
test run's `started_at`/`created_at` (deterministic stored values).

## Series identity: the dim allowlist

A metric series is **case × metric name × identity dims**. Dims come from
envelope/CSV dim columns, but they only *partition* when you allowlist them
— the default allowlist is empty, and test run properties never become dims
implicitly.

```json
{"mode": "auto", "dims": [
  {"key": "device",  "class": "identity"},
  {"key": "app_version", "class": "breakdown"}
]}
```

- `identity` — part of the series key: `boot_ms` on device A and device B
  are two series.
- `breakdown` — annotates points (color-by, filter) without fragmenting:
  a new `app_version` continues the series, annotated per point.
- unknown dims (not in the allowlist) are stored as point annotations,
  visible but never identity.

Two safety rails keep the forever table sane:

- **Unit drift → quarantine.** When a metric that has always reported `ms`
  arrives in `s`, the new rows are stored but flagged `quarantine` — never
  silently merged — and the registry surfaces the conflict
  (`unitConflict: true`).
- **Cardinality cap.** `TESTORAMA_METRICS_CARDINALITY_CAP` (default 10000,
  mirroring `TESTORAMA_CASE_DURATION_CAP`) bounds distinct series per
  project; new series beyond the cap are dropped-and-logged, existing series
  keep appending.

Test **parameters already fold into case identity** — they are never dims.

## Grouping over point context (query time)

Charts can group by *any* point context — not just attachment dims — and it
all resolves at query time via joins over the stored rows (no
denormalization; cardinality stays your chart-time choice):

| `group_by` key | Resolves from | Example |
| --- | --- | --- |
| `dim.<k>` | the point's attachment dims | `dim.device` |
| `env.<k>` | test run properties (`environment.properties`) | `env.serial_number` |
| `label.<name>` | any Allure test label — `severity`, `epic`, `story`, … and custom labels like `env` set with `@allure.label("env", "staging")` | `label.env` |
| `tag` | test tags (`label.tag`) | `tag` |
| `param.<name>` | the result's parameters | `param.browser` |

```console
$ curl "$BASE/api/v1/projects/demo/metrics/series?name=boot_ms&group_by=env.serial_number&from=2026-01-01T00:00:00Z"
```

```json
{"data": {"metric": {"name": "boot_ms", "type": "number", "units": ["ms"]},
          "groupBy": "env.serial_number",
          "series": [{"group": "SN-42", "points": [{"capturedAt": 1767139200000, "value": 1234, "unit": "ms", "dims": {"device": "SN-42"}}]}],
          "runs": [{"testrunId": "l…", "count": 1, "min": 1234, "max": 1234, "mean": 1234, "p95": 1234, "firstAt": 1767139200000, "lastAt": 1767139200000}],
          "total": 1}}
```

Filters: `name` (required), `case`, `from`/`to` (epoch ms or ISO-8601),
`dims=<k>=<v>` (repeatable), `group_by`, `limit` (default 2000, max 10000).

## The metric registry

`GET /api/v1/projects/{p}/metrics` lists what has been extracted — names,
types, units used, quarantine state:

```json
{"data": [
  {"name": "boot_ms", "type": "number", "units": ["ms"], "scalar": true,
   "cases": 2, "points": 14, "quarantined": 0, "unitConflict": false,
   "earliestAt": 1767139200000, "latestAt": 1767225600000},
  {"name": "battery_v", "type": "number", "dense": true, "cases": 1, "points": 96}
]}
```

## Chart preferences

Every metric carries an ECharts option preference, auto-proposed by type —
number series → line, number scalar (one value per run, like `boot_ms`) →
gauge, state → stepped timeline lanes, categorical → steps — and
user-overridable per project. The stored document is
`{"query": {...}, "option": {...}}`: the query block drives the series API
call, the option block renders it.

A grouped-histogram example (per-run `boot_ms` by device serial):

```console
$ curl -X PUT "$BASE/api/v1/projects/demo/metrics/boot_ms/chart" \
    -H 'Content-Type: application/json' -d '{
      "query": {"group_by": "env.serial_number"},
      "option": {
        "tooltip": {"trigger": "axis"},
        "xAxis": {"type": "category", "name": "run"},
        "yAxis": {"type": "value", "name": "boot_ms [ms]"},
        "series": [{"type": "bar", "name": "boot_ms"}]
      }}'
```

`GET …/metrics/{name}/chart` answers `{stored?, effective, default}`: the
stored preference when one exists and validates, the auto-proposed default
otherwise — and if a stored preference has gone invalid (validation evolved,
or it predates a rule), the default takes over with `invalid: true` so
nothing renders broken. Options are restricted to the **JSON-safe subset**:
no JS functions or eval-like strings (`function`, `=>`, `eval(`, `new
Function`, `javascript:`), no `__proto__`/`constructor` keys, no non-finite
numbers — rejected with 400 on write, re-validated on every read.

> **Rendering note (hard requirement for the plot page):** JSON-safe
> validation makes stored preferences *function-safe*, **not HTML-safe** —
> ECharts renders tooltips, axis labels and formatter output as HTML by
> default. The render path must sanitize or HTML-disable tooltip/formatter
> strings; metric names, dim values and series labels are user input and
> must never reach the DOM as raw HTML.

## Run-level performance metrics (perf files)

Besides per-case attachment metrics, Testorama understands Allure Report 3's
**performance metric files** — run-level measurements that sit *next to* the
result files rather than attached to any one test: page load times, API
response times, bundle sizes, throughput.

Drop a file named `performance.json` (or anything ending in `-perf.json`)
into the results directory, containing a JSON array of measurements:

```json
[
  {
    "id": "home-page",
    "key": "page.load",
    "value": 1240,
    "start": 1792065109697,
    "stop": 1792065110937
  }
]
```

- `id` — the measured object (a page, an endpoint); keep it stable across
  runs, it identifies the series.
- `key` — the metric name; measurements with the same key aggregate
  together.
- `value` — the measured number. `start`/`stop` — Unix-ms timestamps.

All fields are required. Entries with missing fields, a non-numeric
value, or a timestamp outside the int64 Unix-ms range are **ignored and
counted** — never fatal, the rest of the file (and the upload) is
unaffected. Perf files are recognized in every results import: plain
directories, archives, and streaming remote imports all carry them into
the run's raw store, counted in the import report.

Perf metrics extract under the same toggle as attachment metrics, in both
`auto` and `strict` (a perf file name is an unambiguous declaration — the
same reasoning as the long-CSV reserved header). They store as
**run-anchored** rows — anchored to the testRun itself, `id` as the series
identity — and summarize per (measured object, key) within each run. The
query surface aggregates those per key: count, total, average, min, max,
the **delta of the average against the previous run** (average-per-key-
per-run is exactly what Allure saves into its history), and the current
per-object values with the file each came from. Two honesty notes on that
surface: the current-values list is bounded to the 5,000 most recent
measurements per run (the raw rows stay queryable through the series
endpoint), and re-importing a perf file **replaces** that file's rows —
objects that vanish from the new content drop out of the run's aggregates
and summaries entirely (replace, never merge). The delta percentage is a
magnitude ratio against the previous run's average — `|previous|`, so a
negative baseline (say a memory delta of -200 ms) does not flip the
percentage's sign.

### The `better` direction

Some metrics get worse when they go up (durations, sizes), others when
they go down (throughput, scores). Tell Testorama which is which and
deltas gain a direction:

```console
$ curl -X PUT "$BASE/api/v1/projects/demo/metrics/settings" \
    -H 'Content-Type: application/json' \
    -d '{"mode": "auto",
         "better": {"page.load": "lower", "api.rps": "higher"}}'
```

`lower` marks smaller-is-better, `higher` larger-is-better. The run
surface flags a delta that is a change for the **worse** accordingly
(and quality-gate delta rules — a later change — will reuse the same
direction). Without a direction, deltas render directionless.

## Retention: history survives pruning

Metric rows are a `case_aggregates` sibling — reduce at ingest, keep
forever:

- **scalar rows** (one value per run) and **per-run summaries**
  (min/max/mean/p95/count) are retained forever and registered in the
  [storage spec's rebuild-exclusion list](../explanation/specs/03-storage.md):
  once a metric attachment's blob has pruned, its history is no longer
  derivable from raw — a rebuild preserves it.
- **dense point rows** (wide-CSV columns, JSON `points[]`, long-CSV rows
  carrying a `t` value) are an index of their attachment blob and prune
  with their result row; the summaries keep the trend.

## Adapter snippet (pytest)

The demo suite ships a reusable helper ([`examples/python/conftest.py`](https://github.com/burgdev/testorama/blob/main/examples/python/conftest.py)):

```python
from conftest import allure_metrics

def test_boot_time():
    boot_ms = measure_boot()
    allure_metrics(boot_ms=boot_ms)  # long CSV w/ dims + units
```

`allure_metrics(**values)` emits the long CSV (reserved header) with units
guessed from the name suffix (`_ms` → ms) and attaches it to the result.
Attach wide CSVs and JSON envelopes directly with
`allure.attach(body, name, attachment_type="text/csv+metrics")` /
`"application/json+metrics"`.

See [Run the demo suite](demo.md#metrics-history) for a full worked example
with all three carriers, and the [quickstart](../tutorials/quickstart.md)
for the server basics.
