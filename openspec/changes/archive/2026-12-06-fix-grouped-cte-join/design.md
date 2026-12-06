# Design — fix-grouped-cte-join

## 1. Context

`runGroupsCore` (`internal/query/service.go`) is the one grouping engine
the testruns list (`testRunGroups`) and the widget batch
(`runGroupBuckets`, `internal/query/dashboards.go`) share. Per key it
does ONE of three things, in key order:

| the key | what it makes | the SELECT |
|---|---|---|
| a registry label kind (`labelGroupKind`) | a CTE over the labels join, named `g<i>` (the KEY's index) | `g<i>.value AS gv<i>` |
| a builtin column (`testRunFields[k]`, kind other than `kProp`/`kPropNum`: `verdict`, `lifecycle`, `external_ref`, …) | NOTHING | `<the column expression> AS gv<i>` |
| anything else (a property, or a registry field that is a property: `build.name`) | a CTE over `testrun_properties`, named `g<i>` | `g<i>.value AS gv<i>` |

Then the body: `WITH <the CTEs>, top AS (SELECT l.*, <the gv columns> FROM
testruns l JOIN g? … JOIN g? … WHERE …)`. The join loop iterates the CTE
slice — `for i := range ctes { JOIN g<i> }` — so it names `g0`, `g1`, …
by POSITION while the declarations name them by KEY index. A builtin key
declares no CTE; from there on the two indices diverge and the first
join names a table the `WITH` never declared. Every order with a column
before a CTE-making key fails; every order with the column last (or no
column) works — "about half" of the two-level orders.

The cardinality guard reads the same `top` CTE, so it fails first
(`no such table: g0` from the `COUNT(*)` query, before the aggregate).

## 2. Goals / Non-Goals

**Goals:**
- Every ordered grouping of up to three levels answers on both surfaces,
  on SQLite and Postgres.
- The repair is one function and changes no count: the same unordered
  levels answer the same groups in either order.

**Non-Goals:**
- A `no value` group for runs without a property value (a LEFT JOIN) —
  the owner's ruling (proposal, Deferred; §6).
- Renaming the CTEs or the `gv` aliases; touching `dashboards.go`,
  the OpenAPI document, or any web file.
- The results-tree `group_by` (a different engine; untouched).

## 3. Decisions

**D1 — the join reads the declared names.** The CTEs keep their names
(`g<key index>`) and the body carries the names beside the bodies (a
`cteNames` slice appended where each CTE is); the join loop walks the
names: `JOIN <name> ON <name>.testrun_id = l.id`. Eleven changed lines
in the reference fix, one function.

Alternatives considered:
- *Number the CTEs by slice position* (`g0…g<n-1>`): also closes the
  gap, but the `gv<i>` aliases and the SELECT already speak the key
  index, so it leaves two index systems in one function — the same
  class of bug one edit away.
- *Give builtin keys a CTE too*: a per-key CTE over `testruns` for a
  column the row already carries — cost and a shape change for no gain.
- *Parse the name out of the body string*: string surgery on SQL; no.

**D2 — the inner join stays; the fix changes no count.** Which runs a
level counts is the law's, not the join's: a column level every run of
the filtered set; a property level the runs carrying the property; a
label level the runs whose latest results carry a value of the kind. A
LEFT JOIN would add a `no value` group to every property grouping on
every board and in the list — a product ruling the owner has not made
(§6). The pin asserts the sums (P6), so that change cannot slip in
  unnoticed.

**D3 — one table, both surfaces, both engines.** The pins are a table
of ordered groupings over one fixture of four testruns (six results
each): three carry `PLATFORM`, `RUN_INDEX` and `build.name`; two carry
`env.os`; two carry the label `env` on their latest result; one carries
nothing (the run without the dimension). Each row names the sum its
levels count (P6). The check runs every row through `ListTestRuns` and
through `WidgetData` (a runs counts-bar under the board dimension), on
SQLite (`newDashTestService`) and on Postgres (`bootBadgePG`, the
package's testcontainers harness; skips loudly without docker). The
review's fourteen ordered pairs are covered: its six refusals, their
six reverses, the two column-only orders; the table adds the two
shapes the mechanism takes beyond them (a label after a column; a
column first and in the middle of three levels).

## 4. Pins and the mutants that must red them

Behaviour first; test mechanics are the implementer's (A4). Each mutant,
named after "red", must fail the pin; the implementer runs them on the
shared caches and logs the result (A9).

| # | The pin | Red |
|---|---|---|
| P1 | A column then a property answers its groups on both surfaces (the review's six) | the join by the slice's position (the base): all six 500 |
| P2 | A column then a label answers (the label CTE at `g1`) | the join by position: 500 |
| P3 | Three levels with a column first, and with a column in the middle, answer | the join by position: `g1` never declared; a join that keeps only the first CTE: both three-level rows answer 500 (`no such column: g2.value`: the SELECT still reads the third level's CTE) |
| P4 | The reverses and the column-only orders keep answering | a join by position on a property-first order: still green (the base's half that worked) — pinned so the fix cannot break it |
| P5 | Each group carries exactly the grouping's keys, and 6 results per testrun | a SELECT alias off by one: a key missing or duplicated |
| P6 | The sums are the levels' laws: a property level sums to the runs carrying it (3; `env.os` 2), a label level to 2, a column-only order to 4 | a LEFT JOIN: every CTE level counts the run without the dimension (16 of 18 rows) |
| P7 | The widget batch's buckets equal the list's groups, row for row | a widget path that bypasses the engine |

Measured on the reference fix and the confirmation test
(`$HOME/.tmp-ci/cte-join-logs/`): the base reds 9 of 18 rows per engine
(`M1-base-join-by-position.log`; both legs in `base-sqlite.log`, despite its name); the dropped join reds the two
three-level rows (`M2-first-cte-only.log`); the LEFT JOIN reds 16
(`M5-left-join.log`), those two on the SQLite leg, the Postgres red following from the same SQL shape; the fixed tree is green, 36 of 36
(`fixed-both-v2.log`). The existing grouping pins (`TestGroupByLabelKind`,
`TestWidgetGroupedModes`, `TestWidgetGroupedUnknownLabelKindFallsBack`,
the dashboards and grouping-presets suites) stay green under the fix.

## 5. Zones and the landing order

| Zone | Files | Owner |
|---|---|---|
| CTE-Q (this change) | `internal/query/service.go` (`runGroupsCore` only), `internal/query/grouped_cte_join_test.go` (new) | fix-grouped-cte-join |
| DASH-S (improve-dashboards) | `internal/ingest/verdict.go`, `internal/query/dashboards.go`, `internal/server/openapi.go`, `api/openapi-v1.json` | improve-dashboards |

Disjoint by file; DASH-S's design already names `service.go` "untouched".
No web file, no shared file, no `zones.md` edit.

THE ORDER: CTE-Q lands FIRST, on the base — a P0 behind both surfaces,
eleven lines, one lane, one review. improve-dashboards rebases onto the
landed tree (a clean rebase: disjoint files) and its fix round re-runs
the review's six orders on the demo as its F1 evidence. Should DASH-S
land first, CTE-Q rebases — equally clean.

## 6. Risks / Trade-offs

- [The sums pin today's property-level law, so a later `no value`
  ruling flips it] → the ruling is recorded (proposal, Deferred) with
  its exact question; that change edits the table's rows on purpose,
  in its own change, with the owner's words.
- [A `cteNames` slice drifting from `ctes`] → both are appended at the
  same two sites, one line apart; the pins P1–P3 red any drift.
- [Postgres skips in a docker-less lane] → the loud skip marker
  (`skipPostgresLane`); the committed-tree check in the quiet window
  runs both engines.
- [The dashboards lane keeps hitting the 500 until this lands] → that is
  why this lands first; its sheets used the two working orders meanwhile.

## 7. Open Questions (BLOCKED — the owner's ruling)

- Should a run WITHOUT a property value form a `no value` group (a LEFT
  JOIN on the property CTE)? The review's words: "the 30 runs without
  the dimension vanish from every grouping that works" (31 of the demo's
  43 testruns carry no `PLATFORM`). For: the list's header already reads
  an empty value as "no value"; the board's buckets would reconcile with
  its KPI. Against: a bucket with no name on every chart; the leaf fetch
  needs an `==''` predicate (the query-builder's "no value" precedent);
  the label law already says a run with no value joins no group. Until
  ruled, this change changes no count (D2).
