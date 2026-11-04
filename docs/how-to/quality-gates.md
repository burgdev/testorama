# Gate your runs with quality-gate policies

A **gate policy** turns a run's finish into a verdict you can act on:
an ordered list of rules evaluated at the exact finish transition, with
the outcome stored on the run — reported on every surface, and (only if
you opt in) able to downgrade a passing verdict to failed.

The evaluation is **atomic with the verdict snapshot**: it runs inside
the same transaction that freezes the run's counters and verdict, on
every finish path (explicit `POST …/finish`, implicit batch finish,
heartbeat timeout). History is never re-evaluated — a late batch or a
re-finish never rewrites an outcome.

## Define a policy

One policy per project — the whole ordered rule list, replaced by one
PUT (order IS the policy):

```sh
curl -X PUT http://localhost:8080/api/v1/projects/acme/gates \
  -H 'Content-Type: application/json' -d '{
    "rules": [
      {"kind": "newFails",   "value": 0},
      {"kind": "broken",     "op": "gte", "value": 1},
      {"kind": "duration",   "value": 3600000},
      {"kind": "metricMax",  "metric": "duration", "value": 5000},
      {"kind": "metricMaxDeltaPercent", "metric": "duration", "value": 10}
    ],
    "downgrade": false
  }'
```

`GET` the same path to read it back (404 = no policy — that is
distinct from an empty one, which is refused), `DELETE` to remove it
(runs finish ungated from then on; history keeps its outcomes).

### Rule kinds

| Kind | Compares | Notes |
| --- | --- | --- |
| `newFails` / `knownFails` / `failed` / `broken` | the finish-snapshot counters | new fails = failing results with no open defect; the run-verdict derivation's own split |
| `duration` | run wall time (finished − created), ms | the same measure the duration histogram feeds |
| `metricMax` | the run's per-key **mean** over its run-scope metric rows | any metric key your runs report (perf files, `+metrics` attachments) |
| `metricMaxDeltaPercent` | the mean's change vs the **previous run** carrying the key, in % | worse-direction change: an increase when smaller is better (the default), a decrease when the key's `better` direction is `higher` (metrics settings) |

`op` is `gt` (default) or `gte`; `value` must be finite and ≥ 0
(duration strictly > 0). A policy carries 1–100 rules
(`gates.max_rules`, below).

### Missing-data posture (pinned)

- `metricMax` on a key the run did **not** report → **violated**, with
  a reason naming the key — a gate on absent evidence is not
  satisfied, and a typo'd key surfaces on the very next finish.
- `metricMaxDeltaPercent` with **no earlier run** carrying the key (or
  a baseline mean of exactly 0) → **skipped**, never violated — a
  first run cannot regress against nothing. Skipped rules are carried
  in the outcome so the UI can show why a delta did not fire.

## Where outcomes appear

- **Run payloads** — the finish response, run detail and list rows
  carry a `gate` block (`outcome`, the evaluated rule snapshot,
  `violated` with reasons, `skipped`) whenever a policy was evaluated
  at finish; omitted otherwise.
- **SSE** — `testrun.finished` embeds the same block, and a dedicated
  `gate.outcome` event fires for every evaluated finish (passed or
  violated), with flat fields (`outcome`, `verdict`,
  `violatedCount`) notification predicates can filter.
- **CSV export** — the testRuns export ends with a `gate` column
  (`passed` | `violated` | empty).
- **Notifications** — subscribe to `gate.outcome` like any other event,
  e.g. with predicate `outcome != passed` (see
  [Notifications](notifications.md)).

## The downgrade opt-in

By default a violated gate is **report-only** — it never touches the
verdict. Setting `"downgrade": true` lets a violated policy rewrite a
**passing** run's stored verdict to `failed` at the finish transition
(counters stay truthful; already-failing or unstable runs are never
re-verdicted). That is a deliberate, per-project decision: report-only
keeps the verdict a statement about test results, while the downgrade
makes gates authoritative for CI.

## Deployment knob

```toml
[gates]
max_rules = 100   # TESTORAMA_GATE_MAX_RULES — cap per policy (1..10000)
```

The stored result stays bounded regardless of the cap: beyond 100
violated-or-skipped rules it keeps the first 100 detail entries per
list and notes the dropped counts (`violatedTruncated` /
`skippedTruncated`) — the outcome and the `gate.outcome` event's
`violatedCount` always reflect every rule.

The policy travels with the project-plane settings export/import (the
`gates` section), so a backup/restore carries it.

## What's next

CI check-run annotations from violated gates (mapping a gate breach to
a commit check) land as a separate change — the seam is the stored
outcome plus the `gate.outcome` event.
