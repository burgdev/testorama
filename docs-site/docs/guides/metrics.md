# Metrics

What this is for: the numbers your tests *measure*, not just pass or
fail. Boot time, sensor readings, memory, page load: Testorama keeps
them as per-case history, plots them over time, and can gate a run on
them.

## How metrics get in

Metrics ride along as ordinary Allure attachments and are extracted
at ingest; a per-project toggle (Settings, default off) governs
extraction. Three carriers:

- **long CSV** (reserved header `metric,value`; auto-detected),
- **wide CSV** and **JSON envelopes** (declared with a `+metrics`
  MIME marker),
- run-level **performance files** (`performance.json` next to the
  results: page load times, bundle sizes).

The demo suite's helper shows the long-CSV carrier:

```python
--8<-- "examples/demo/tests/python/conftest.py:metrics-helper"
```

## Series

A metric series is case × name × identity dims. Dims partition only
when allowlisted (Settings: identity dims split series, breakdown
dims annotate points); test parameters are never dims. Unit drift
quarantines instead of merging silently, and scalar values plus
per-run summaries (min/max/mean/p95) survive attachment pruning
forever. Set a `better` direction (`lower`/`higher`) per metric name
and deltas in run surfaces gain a "worse" flag.

## Where metrics surface

- Charts inside a case's report detail show its series with the
  current run highlighted.
- The `metric-line` dashboard widget plots a series
  ([Dashboards](dashboards.md)).
- Quality-gate rules compare a run's metric means (max, or delta
  percent against the previous run): [Quality
  gates](quality-gates.md).
- The metrics registry (`GET …/metrics`) lists what a project has
  collected.
