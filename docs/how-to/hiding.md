# Hide and delete runs, results and cases

Bad data happens: a flaky-infrastructure run pollutes the trend, one
broken test skews the pass rate, an obsolete case clutters the triage
queue. Testorama's answer is a reversible **hide** at three
granularities — the test run, a single result, the test case — plus
**delete** as hide-with-purge-intent: the entity disappears from every
list and statistic immediately, and the retention GC removes its raw
data and rows later, after a grace window you can still cancel.

This guide covers: the three granularities and their scopes, Option A
(the counter re-derivation on result hides), resurrection of removed
cases, the "not seen in N days" stale facet, and what a delete actually
removes.

## The model: hide now, GC later

```
POST   /api/v1/projects/{p}/testruns/{id}/hide|unhide      # maintainer+
DELETE /api/v1/projects/{p}/testruns/{id}                  # = hide + purge
POST   /api/v1/projects/{p}/testruns/{id}/results/{r}/hide|unhide
DELETE /api/v1/projects/{p}/testruns/{id}/results/{r}
POST   /api/v1/projects/{p}/testcases/{c}/hide|unhide      # editor+
DELETE /api/v1/projects/{p}/testcases/{c}
```

Every hide stores who, when and why (`hidden_by`, `hidden_at`,
`hidden_reason`) and is audited with before-values. A hidden entity:

- vanishes from lists, facets, suggestions, dashboards, metrics
  history, report synthesis, SSE and CSV exports;
- answers **404** at its own endpoints — a hidden run is a missing run;
- stays findable for maintainers under `?show=hidden` (the runs list,
  the cases list, and the entity's own `GET ...?show=hidden`), each row
  carrying its flag block so the UI can badge it.

`DELETE` (or `POST .../hide` with `{"purge": true}`) adds the purge
marker and answers **202**: the row is hidden now, and the retention GC
pass removes attachments → raw objects → result rows → run rows once
the grace window (anchored at `hidden_at`, default 7 days) has passed.
Unhide before the GC pass and the deletion never happens.

> **Irreversible after the GC pass.** Purged raw means purged from every
> future rebuild, too — the architecture rebuilds from raw storage, and
> raw that is gone cannot come back.

## Option A: hiding a result re-derives the run's counters

Stored run counters are frozen history — with one sanctioned exception.
Hiding (or unhiding) a **result** re-derives the parent run's stored
counters through the same code path a late CI batch uses: live runs
recompute everything; finished runs recompute the plain counters while
the verdict and the known/new fail split stay frozen. The audit row
carries the counters before and after, because that rewrite is exactly
what the audit must explain.

```console
$ curl -X POST "$URL/api/v1/projects/demo/testruns/l42/results/r7/hide" \
    -H "Authorization: Bearer $KEY" -d '{"reason":"flaky infra"}'
{"data":{"target":"result","id":"r7","countersBefore":{"total":42,"failed":3,...},
         "countersAfter":{"total":41,"failed":2,...},"after":{"hidden":true,...}}}
```

Hiding a **run** rewrites nothing — the run merely exits aggregates
(trends, dashboards, case statistics), leaving every stored snapshot
byte-identical.

## Resurrection: removed tests come back by themselves

Cases are living entities: when a hidden case appears again in a NEW
ingest, it auto-unhides — inside the ingest transaction, audited with
actor `system`. Runs and results are historical facts; they stay hidden
until a human unhides them.

## The stale facet: "not seen in N days"

Alongside hiding, the case list answers *does the system detect removed
tests?*: every case whose last visible result is older than the
project's `stale_after_days` window (a project setting, default 30,
`0` disables it) carries `stale: true` and renders a "not seen in 30d"
chip. It is a facet, never a state change — the case list envelope
carries the effective window.

```console
$ curl -X PUT "$URL/api/v1/projects/demo/settings" \
    -H "Authorization: Bearer $KEY" -d '{"stale_after_days": 14}'
```

## Rebuilds keep the decisions

Hidden flags are decisions, not derived data: they ride the state
snapshot (`GET /api/v1/projects/{p}/snapshot` gains a `hidden` section)
and the rebuild replay re-applies them after re-ingest, re-deriving the
affected counters to identical values — entity ids are deterministic,
so the replay lands on the same rows. Take regular snapshots (or the
debounced snapshot job does it for you) and a full rebuild from raw
storage restores your hides along with everything else.

## Who may hide what

| Action | Scope | Role bundles |
| --- | --- | --- |
| Hide/unhide/delete a run or result | `testruns:hide` | maintainer, admin |
| Hide/unhide/delete a case | `testcases:hide` | editor, maintainer, admin |
| See `?show=hidden` | `project-settings:write` | maintainer, admin |

API keys can carry the scopes only by explicit grant — hiding is a
human triage action by default.
