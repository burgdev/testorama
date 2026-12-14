# Design — add-quality-gates

## D1 — The policy: one ordered rule list per project, stored as one row

`gate_policies` (migration 00023) is project-scoped, single row per
project, storing the whole policy as one JSON document
(`policy_json = {rules: [...], downgrade: bool}`). A rule is
`{kind, metric?, op?, value}`:

- verdict-count kinds — `newFails`, `knownFails`, `failed`, `broken` —
  compare the FINISH-SNAPSHOT counters (the run-verdict change's
  stored set; no recomputation, no live badge input).
- `duration` — run wall time `finished_at - created_at` in ms (the same
  measure the duration histogram feeds), `op` gt (default) or gte
  against `value` ms; `value` must be > 0.
- metric kinds — `metricMax`, `metricMaxDeltaPercent` — on ANY metric
  key, evaluated against the run-scope per-key aggregates
  (`metric_run_summaries`, scope='run' — the perf-metrics change's
  run-anchored rows). The compared value is the run's per-key MEAN
  (weight/count over that run's summaries — the identical aggregate the
  metrics Delta surface computes), not a single point.

`op` is `gt` (default) or `gte`; the proposal's examples (newFails > N,
broken ≥ 1) are both expressible. Writes go through
`PUT /api/v1/projects/{project}/gates` (whole-list replace; 1..cap
rules, cap = `[gates] max_rules`, default 100), reads `GET` (404 when
no policy — "no policy" and "empty policy" stay distinct; an empty rule
list is refused), removal `DELETE` (204). Scope class:
`project-settings:read|write` (the maintainer bundle) — a gate policy
IS a project setting, same sensitivity as report settings.

## D2 — Evaluation: inside the finish transaction, extending the
verdict-snapshot seam

The run-verdict change established the seam: `RefreshVerdict` computes
the snapshot inside the finish transaction and the columns are never
rewritten. Gates join THAT seam — `EvaluateGatesAtFinish` (internal/
ingest/gates.go) runs in the same transaction, immediately after
`RefreshVerdict`, on all three finish paths (explicit finish endpoint,
implicit batch finish, heartbeat-timeout finisher). It:

1. loads the policy (`gate_policies`) — absent policy = no evaluation,
   `gate_outcome` stays '' (the run predates or outlives the policy);
2. reads the run's `created_at` (wall time) and, for the metric rules'
   keys only, the run-scope per-key aggregates plus the previous-run
   per-key aggregate (the most recent earlier testRun by `created_at`
   carrying the key — the same resolution and unbounded-then-aggregate
   shape as the metrics Delta surface, minus the visibility gate: gates
   are evaluated server-side on the project's own data before any
   read surface exists) and the project's `better` direction map;
3. evaluates the ordered list; the result (`GateResult`: outcome
   passed|violated, the evaluated rule snapshot, the violated list with
   reasons, the skipped list) is STORED on the run (`gate_outcome`,
   `gate_json`) — atomic with the verdict snapshot by construction
   (one transaction), and frozen by the same snapshot law: a straggler
   batch (RefreshCounters path) never re-evaluates, an idempotent
   re-finish never re-evaluates. The stored document stays bounded:
   the rule snapshot inherits the policy's 64KB PUT bound, and the
   per-rule detail lists (violated/skipped with reasons) are capped at
   100 entries — beyond the cap every rule is still evaluated and
   counted, the dropped counts are noted in the JSON
   (`violatedTruncated`/`skippedTruncated`) and the event's
   `violatedCount`/`skippedCount` stay true (the operator-raised
   `max_rules = 10000` posture must not serialize megabytes of
   reasons onto every finished run row and event);
4. applies the opt-in downgrade: when the policy says `downgrade: true`
   AND the outcome is violated AND the presented verdict at the
   snapshot is `passed`, the stored coarse verdict is written `failed`
   in the SAME transaction (the run is failed from the first moment it
   is finished — not a rewrite; the counters stay truthful, and the
   coarse-failed-with-zero-counters row presents `failed` on every
   surface — the drift-guard branch of PresentedVerdict and the RSQL
   CASE both already map it). Default is report-only: `downgrade`
   false, nothing mutates.

Wall time is passed in by the caller (`now` at the transition), not
re-read from `finished_at` — the lifecycle UPDATE ordering differs per
path and the evaluation must not depend on it.

## D3 — Missing data posture (pinned, adversarial cases)

- `metricMax` on a key the run did not report → VIOLATED, reason names
  the key (fail-closed: a gate on evidence that is absent is not
  satisfied; a typo'd key surfaces immediately in the outcome).
- `metricMaxDeltaPercent` with no earlier run carrying the key →
  SKIPPED with reason (a first run cannot regress against nothing);
  same for a baseline mean of exactly 0 (division undefined — the
  metrics Delta surface leaves DeltaPercent nil there too).
- delta percent math: `(mean - prevMean) / |prevMean| * 100` (the
  metrics surface's contract — magnitude ratio never flips sign on
  negative baselines); violation when the WORSE-direction change
  exceeds `value`: `pct > value` when the key's better direction is
  `lower` or unset (increase = regression — the default posture for
  durations/sizes), `pct < -value` when better is `higher`.
- a policy of 100 rules (the cap): evaluation is O(rules) with one
  bounded aggregate query for the run's keys + two per DISTINCT metric
  key for the baseline — all inside the finish transaction; the IT
  pins a 100-rule policy finishing within the normal path.

## D4 — Surface

- API: the run payload (finish response, detail, list rows) carries
  `gate` (`GateResult`) when a policy was evaluated at finish;
  omitted when `gate_outcome` = '' — the web wave's chip reads this
  shape (typed in openapi.go; golden regenerated).
- SSE: `testrun.finished` embeds the same `gate` block, and a separate
  `gate.outcome` event (outbox → SSE tail + notifications) fires
  whenever a policy evaluated — passed or violated — with flat
  predicate-friendly fields (`outcome`, `verdict`, `violatedCount`) so
  subscriptions like `outcome != passed` work. `gate.outcome` joins
  the closed subscribable set in BOTH declarations (notify/model.go +
  plugin/manifest.go — the wire contract).
- CSV: the testRuns export gains a trailing `gate` column
  (passed|violated|empty) — appended, never reordered.
- Settings export/import: the project-plane document gains a
  `gates` section (the metrics_settings precedent) — policy travels
  with the project's configuration.
- CI feedback (check-run annotations from violated gates) is the NEXT
  change (add-ci-feedback); the seam is the stored `gate_json` +
  `gate.outcome` event — nothing here anticipates its shapes.

## D5 — Config knob

`[gates] max_rules` (env `TESTORAMA_GATE_MAX_RULES`, default 100,
range 1..10000) caps one policy's rule count at PUT time. Schema
regenerated (`just config-schema`, minor bump); the settings-import
path validates against the package default when no server config is at
hand (the import is a restore surface, not a live policy edit).
