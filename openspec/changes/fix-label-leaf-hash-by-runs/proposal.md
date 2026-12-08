# Size the label probe by runs, not by results

## Why

THE OWNER'S WORDS, verbatim: "Fix the gaps and do all the final changes needed ..".

THE DEFECT IS AN OPUS RECORD, carried verbatim:
`_work/briefs/security-recheck-fix-label-leaf-expansion-landed-opus.md`, the opus SECURITY
RE-CHECK of the LANDED `fix-label-leaf-expansion` (`cd52e10a`, archived
`2026-12-07-fix-label-leaf-expansion`). Its verdict: FIX-FIRST, as a fix-forward (one word
plus one pin); 1 HIGH (L1), 0 critical, 0 medium; no injection and no scope leak; the
visibility boundary unchanged.

L1 (HIGH, missed by three earlier rounds): THE LANDED ONCE-PROOF HOLDS ONLY ON SMALL DATA.
Postgres hashes the probe once only while its ESTIMATE of the subquery fits `hash_mem`
(8 MB by default); the landed subquery (`compileLabelSetCmp`'s `sub` closure in
`internal/query/compile.go`) returns ONE ROW PER LABELLED RESULT, not per run: a project
with about 150k or more labelled results crosses the line (about 1k runs x 150 results).
Then the probe becomes a plain `(SubPlan 1)` over a 200k-row `Materialize` (the record's
seed: 2,000 runs x 200 latest results on `postgres:17-alpine` 17.11). THE RESULTS SURFACE
STAYS LINEAR (`loops=1`: S2 stays closed), but THE RUNS LIST's `COUNT(*)` RESCANS that set
for every run: S1's QUADRATIC COST IS BACK ON POSTGRES (about 4 x 10^8 text comparisons per
request at that seed; about 10^10 at 10k runs x 1M); the history filter has the same
per-run shape. NO BACKSTOP: no `statement_timeout` or query deadline in `internal/query`,
`internal/db` or the server routes, and each request pins a read connection. THE APP'S OWN
UI TRIGGERS IT: expanding a label leaf on a mid-sized Postgres deployment sends exactly
this filter. SQLite is unaffected (an uncorrelated `LIST SUBQUERY` is materialized once
whatever its size). Every plan proof before the record ran on a seed of about 5 rows,
which is the only data on which the landed pin is green.

## What Changes

- **One word.** `sub` returns `SELECT DISTINCT tr.testrun_id ...`: the planner sizes the
  set by runs instead of results (the estimated distinct runs of `test_results.testrun_id`,
  clamped by the join: about 1k rows, 56 KB, at the record's seed), so the gate moves from
  about 150k labelled results to about 150k labelled runs in scope. Unchanged by it: the
  semantics (an IN/NOT IN set is unchanged by DISTINCT; a run answers once before and
  after), the fence (`(NOT (l.id NOT IN (...)))`), the empty-literal union, the argument
  order and SQLite's plan (it already materializes a distinct list).
- **One pin.** `TestLabelLeafEvaluatedOnce` on Postgres: `SET LOCAL work_mem = '64kB'` for
  the probed statement (`hash_mem` 128 kB) and a fixture of about 3k labelled results over
  a handful of runs; the landed assertion kept (every probe a `hashed SubPlan`, never a
  per-row `(SubPlan n)`, never a `Semi Join`). RED with `DISTINCT` dropped at `list
  label.env==linux` and `list label.env==''`; green with it. The rows are identical with
  and without `DISTINCT` on both engines: the archived change's P1 to P5b, P7, P10 and P11
  stay green.
- **No wire, grammar, migration or document change.** No endpoint, parameter or OpenAPI
  text changes; no web file changes; not breaking for any surface.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `api-query`: MODIFIED requirement "Label kinds are filter-addressable on testruns" (the
  landed text byte-exact, plus: the subquery names each run once; the once-proof holds
  past the planner's hash estimate), with one scenario for the addition.

## Impact

- **Code (by symbol; one zone, LLH-Q):** `compileLabelSetCmp`'s `sub` closure alone
  (`internal/query/compile.go`) and its doc comment; `internal/query/label_leaf_test.go`
  (`TestLabelLeafEvaluatedOnce` and a fixture helper). No other function; no migration;
  `fields.go`, `milestones.go` and `service.go` untouched.
- **Zones:** no open change names them. `improve-dashboards-2` is web-only (its deltas:
  `design-system`, `web-ui-dashboards`); `fix-a11y-leftovers` is web-only (`design-system`,
  `web-ui-dashboards`, `web-ui-shell`); neither names `internal/query`.
- **Review tiers:** the spec's review is the opus record itself (the security tier's
  finding and fix, verbatim; the master's ruling of 2026-12-08). The implementation's
  reviews run in parallel on the same commit (A10): the code review at sonnet (product
  code: a Go closure and a Go test), the security re-check at opus; one fix round answers
  both. No UI review: no web file changes.
- **Parity note (hard rule 6):** Allure's report has no cross-run label filter to match;
  the probe's SQL shape is not a report surface, so no parity question arises.

## Deferred

- **The missing backstop: `fix-query-deadline`.** No `statement_timeout` or query deadline
  bounds a read; a follow-up of its own, never folded into this one-word change. The
  owner's words, verbatim: "Fix the gaps and do all the final changes needed ..".
- **The bound, for the owner if it ever matters.** Past about 150k DISTINCT labelled runs
  in scope (at the default `hash_mem`) the probe would un-hash again. The record's
  options, not a ruling: fence only when the planner is not free, or bound the request
  with a `statement_timeout` on read connections. A note beside them: at that scale the
  bare `IN` semi join the fence forbids is costed by the planner (a hash semi join) and is
  not quadratic; round 2's "a semi join runs per outer row" is true only of the
  nested-loop variant picked on tiny seeds.
- **N1, optional, not taken.** `sub` has no `tr.project_id = lv.project_id`. It is
  harmless (`result_labels` rows are written by ingest within one project, and the outer
  `l` row is scope-bound); one equality would make the scope independent of ingest's
  invariant. Outside the one-word zone; recorded so it is never dropped.
