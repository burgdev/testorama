# Fix the grouped query's CTE join: every ordered grouping answers

## Why

THE OWNER'S STANDING WORDS (verbatim): "I still see many issues."

THE DEFECT (P0, the dashboards' UI review's F1 on the demo,
PRE-EXISTING — the base build `idb-before-887f0c2a` refuses the same
six; the record `_work/briefs/ui-review-improve-dashboards.round1.md`):
`GET /api/v1/projects/{p}/testruns?group_by=…` and
`POST …/dashboards/data` answer 500 `internal error` on about half of
the two-level group orders — a COLUMN dimension at level 1 (`verdict`,
`lifecycle`, `external_ref`) followed by a property or label dimension:
`verdict › PLATFORM`, `verdict › env.os` (improve-dashboards' own
scenario "A leaf under two levels"), `lifecycle › PLATFORM`,
`external_ref › PLATFORM` (what Alt+Left on `PLATFORM › run ref`
yields), `verdict › RUN_INDEX`, `external_ref › build.name`, and the
three-level `PLATFORM › run ref › name`. SQLite says `no such table:
g0`; Postgres says `relation "g0" does not exist (SQLSTATE 42P01)`; a
column in the MIDDLE of three levels names `g1`. Fourteen ordered pairs
were tried by curl: six refused. The testruns list shows its error state
("Could not refresh the test run list: internal error"); the board
shows "Widget data refused: internal error" over blank widgets. The
change's promise is "up to three ordered levels" through two clicks and
a keyboard reorder, and half of the orders fail on the owner's own data.

The mechanism, in two lines. `runGroupsCore`
(`internal/query/service.go`) names each grouping CTE by the KEY's
index (`g%d`, `i`, at the label CTE and the property CTE) but joins
them by the CTE SLICE's index (`for i := range ctes { JOIN g%d }`): a
builtin key makes no CTE, so past a column level the slice position
lags the key index and the first join names a table never declared.
Both surfaces share the engine: `testRunGroups` (the testruns list)
and `runGroupBuckets` (`internal/query/dashboards.go`, the widget
batch) — one function, both 500s.

CONFIRMED (the focused test, run by name on the base, both engines
through the package's testcontainers harness): 9 of 18 ordered
groupings refused per engine — the review's six, `verdict › label.env`
(the label CTE at `g1`), and `PLATFORM › verdict › env.os` /
`verdict › PLATFORM › env.os` (the `g1` error); the nine others answer.
Under the fix: 36 of 36 green. The logs: `$HOME/.tmp-ci/cte-join-logs/`.

## What Changes

- **Ruling 1 — the join reads the declared names.** Every CTE the
  `WITH` clause declares is joined exactly once, by the name it was
  declared with (the key index), never by its position in the slice.
  The declared names stay (`g<key index>`, the `gv<key index>` aliases
  the SELECT and GROUP BY already read); only the join loop changes.
  One function: `runGroupsCore`. No new endpoint, parameter, column or
  migration; `api/openapi-v1.json` untouched.
- **Ruling 2 — the fix changes no count.** The inner join stays. A
  level counts the runs its law names, in every order: a COLUMN level
  every run of the filtered set (the expression reads the run row); a
  PROPERTY level the runs carrying the property; a LABEL level the runs
  whose latest results carry a value of the kind (the
  fix-dashboards-grouping law, verbatim: "a run joins the group of
  each label value its latest results carry"). The same unordered
  levels answer the same groups in either order. The review's "the 30
  runs without the dimension vanish from every grouping that works" is
  today's property-level law at work (31 of the demo's 43 testruns
  carry no `PLATFORM`), not a second defect of the join — see
  Deferred.
- **Ruling 3 — the pins, both engines, both surfaces.** One table of
  ordered groupings (the review's six and their reverses, the two
  column-only orders, a label after a column and before it, and the
  two three-level shapes with a column first and in the middle) answers
  on `GET …/testruns` and on `POST …/dashboards/data`; the groups'
  testrun counts sum to the levels' laws; the mutants (the join by
  position; a dropped join; a LEFT JOIN) red it (design §3).

**Deferred — comes back BLOCKED with the review's words, never
dropped:** whether a run WITHOUT a property value forms a `no value`
group (a LEFT JOIN; the list's group header already reads an empty
value as "no value", `TestRunGroupedList.vue`'s `groupLabel`). That is
a product ruling on every property grouping's answer, the owner's to
make — not this repair's.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `api-query`: ADDED requirements "The runs grouping joins each declared
  CTE by its own name" and "The order of the grouping levels changes no
  count" — the testruns list's `group_by` and the widget batch's
  `groupBy` share the engine; today no requirement in `api-query`
  states the grouping's contract (only `latest_per_group` does).

## Impact

- **Code:** `internal/query/service.go`, `runGroupsCore` alone (11
  changed lines in the reference fix: 9 insertions, 2 deletions —
  `cteNames` beside `ctes`, the join loop reads it). The reference fix
  and the confirmation test sit UNCOMMITTED in
  `$HOME/.tmp-ci/cte-spec-clone` (`git diff -- internal/query/service.go`;
  `internal/query/grouped_cte_join_test.go`); the implementer lifts or
  rewrites them (A4).
- **Tests:** a new `internal/query/grouped_cte_join_test.go` (or the
  implementer's name): the table on SQLite (`newDashTestService`) and
  on Postgres (`bootBadgePG`, the package's testcontainers harness —
  it skips loudly without docker).
- **Zones:** `internal/query/service.go` (`runGroupsCore`) and its new
  test file — disjoint from improve-dashboards' DASH-S
  (`internal/query/dashboards.go`, `internal/ingest/verdict.go`,
  `internal/server/openapi.go`, `api/openapi-v1.json`; its design names
  `service.go` "untouched") and from every web zone. No shared file.
- **The landing order:** this change lands FIRST, on the base, before
  improve-dashboards; its one function is behind both surfaces, so the
  dashboards' fix round re-runs the review's six orders on the demo as
  its F1 evidence. improve-dashboards rebases onto the landed tree
  (disjoint files: a clean rebase). If DASH-S has already landed when
  this is ready, the order flips trivially — still disjoint.
- **Docs:** the ledger line in `openspec/FOLLOWUPS.md` at the landing
  (the master's, A12). No user-facing document changes: the behaviour
  is the one the docs already promise.
