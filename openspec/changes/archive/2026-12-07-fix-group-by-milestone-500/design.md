# Design: fix-group-by-milestone-500

The owner's words (verbatim): "Do all thd follow-ups." "Fix the gaps and do all the final
changes needed ..". Basis: the landed `api-query` spec ("The runs grouping joins each
declared CTE by its own name": the supported dimensions are "builtin columns, run
properties, registry label kinds"; no order answers 500); the no-value review's R6;
AGENTS.md rules 3 and 4. Evidence: by reading only (the brief: no builds); R6's probe.

## 1. The defect, by symbol

`runGroupsCore` (`internal/query/service.go`), the ONE engine behind `testRunGroups` (the
testruns list) and `runGroupBuckets` (`internal/query/dashboards.go`, the widget batch),
does ONE of three things per key:

| the key | the test | what it makes |
|---|---|---|
| a registry label kind | `labelGroupKind` | a CTE over the labels join, LEFT JOINed, coalesced |
| a "builtin" | `ok && def.kind != kProp && def.kind != kPropNum` on `testRunFields[k]` | `def.expr + " AS gv<i>"`, no CTE |
| anything else: a bare property key, or a property ALIAS (`build_name`, `build_order`: registry entries of `kProp` / `kPropNum`, grouped under `def.prop`) | | a CTE over `testrun_properties` (or `testrun_derived`) |

The registry (`internal/query/fields.go`, `testRunFields`) holds three fields that are
built-ins but not columns, the milestone family: `milestone` (`kMilestone`, NO `expr`; its
predicate is `compileMilestoneCmp`'s, a name or alias EXISTS with the `@current` /
`@previous` tokens), `milestone.status` (`kSet`, no `expr`, an EXISTS in `sub`) and
`milestone.isnull` (`kIsNull`, `expr: l.milestone_id`; its VALUE is a boolean).

The failing assumption: the "builtin" test means "not a property" while the else-branch
assumes "a column". For `milestone` the select list becomes `SELECT l.*,  AS gv0 FROM
testruns l`, and the cardinality guard's query (`WITH top AS (…) SELECT COUNT(*) FROM
(SELECT DISTINCT gv0 FROM top)`) is a syntax error on SQLite and on Postgres. The error
reaches `s.internalQ`: 500 `internal`, a correlation id, no key named. The same line takes
`milestone.status` to the same 500, and `milestone.isnull` to a 200 answering one group per
raw milestone id under a boolean's name.

Both surfaces: `WidgetData` fails the WHOLE batch on any 5xx and answers a 4xx as the
widget's own `error` (`{code, message}`), so today one such widget blanks the board.

Reachable by a typed URL, a grouping preset, a hand-written board or widget `groupBy`
(both validators check length and a leading underscore only) and the API. Not by a
picker: `groupDims.ts` (`BUILTIN_RUN_DIMS`, `REGISTRY_GROUPS`) never lists the family.

## 2. Goals / Non-Goals

**Goals:** no group level answers 500 for a field the registry declares; the grammar's
groupable set is stated once, in the engine; both surfaces and both engines agree.

**Non-Goals:** grouping by milestone as a real dimension (section 7); any web file; any
change to the filters, the resolver, the dispatch, the registry or the wire shape.

## 3. Decisions

- **D1: an ALLOW-LIST of kinds, fail-closed, inside the builtin else-branch.** The
  branch (`builtin := ok && def.kind != kProp && def.kind != kPropNum`: a registry entry
  that is not a property alias) admits the COLUMN kinds only (`kString`, `kNumber`,
  `kDateMs`, `kBool`, `kVocab`: the kinds whose `expr` is the field's value) and returns
  400 `bad-group-by` for every other kind, from inside the key loop, before any CTE or
  query is built. The property aliases (`build_name`, `build_order`: `kProp`, `kPropNum`)
  never enter the branch: they keep `def.prop` and group as their property today and
  after. An unknown future kind is refused the same way: it can never be interpolated.
  The kind test may be a small predicate beside `runGroupsCore`; the property, alias and
  label paths are untouched.
- **D2: the family is three, not one.** `milestone` and `milestone.status` 500 today;
  `milestone.isnull` answers raw ids under a boolean's name. One law for one registry
  family: refusing two and leaving the third's mis-answer needs a why that does not
  exist. Its change from 200 to 400 touches no offered surface, no test and no document.
- **D3: the grammar's own message.** Code `bad-group-by` (that of a fourth key and an
  empty key), the key named as a whole (`%q`, as the standing filter errors spell a
  field: `milestone` is a substring of `milestone.status`), and a guidance line naming
  what groups (a column field, a run property key, a `label.<kind>`) and what filters
  (`milestone==<name>`, `milestone.isnull==true`). The guidance rides the list's answer
  alone: the widget's `error` is `{code, message}` (`WidgetDataResult`) and the web
  renders its message, so the message itself carries the key. The wording is the
  implementer's (A4); the pins read the status, the code and the whole key.
- **D4: one guard serves both surfaces.** `WidgetData` already turns a 4xx into the
  widget's `error`; nothing changes in `dashboards.go`.
- **D5: rejected.** (a) Grouping by the raw `l.milestone_id`: a 200 of unreadable ids
  under the product's ULID display law (hard rule 7). (b) The correct grouping, a
  relation-level CTE over `testruns` joined to `milestones` by name: a fourth level class,
  a value ruling, a picker dimension in DB2-G's file: a feature (section 7). (c) The
  label-set membership pattern of fix-label-leaf-expansion: `milestone` on a testrun is
  not set-valued (one nullable `milestone_id`); the set-valued `milestone` is the CASE
  field (`caseFields`), a registry the grouping engine never reads. (d) The shape test `def.expr == ""`:
  leaves `milestone.isnull` mis-answering and is open to a future predicate kind that
  carries an `expr`. (e) Validating at the preset and board save sites: copies of the
  engine's law for a key no picker offers. (f) A name match on `milestone`: `milestone.note`
  is a lawful run property (P5). (g) A web-side drop of the key: the API would keep the
  500 for every other caller (the master's law: never side-fixed). (h) The guard hoisted
  above the property split (`ok && !column(def.kind)`): it refuses the aliases `build_name`
  and `build_order`, lawful levels, `build_name` the widget config panel's offered build
  dimension (`WidgetConfigPanel.vue`, `REGISTRY_KEYS`).

## 4. Pins, and the mutants that must red them

Behaviour first; the mechanics are the implementer's (A4). The fixture reuses the
fix-grouped-cte-join shape (`seedCteJoinFixture`: four testruns of six results each:
`verdict`, `external_ref`, `PLATFORM`, `env.os`, the label `env`, `build.name` on three)
plus one open `milestones` row (`v1.0`, kind milestone) with one testrun assigned, a run
property `milestone.note` on one testrun, and `build.order` (`7`, `8`, `7`) on the three.
Both surfaces, both engines (`newDashTestService`; `bootBadgePG`, the loud skip without
docker).

| # | The pin | Red |
|---|---|---|
| P1 | `group_by=milestone` on the list, and a runs counts-bar under `groupBy=milestone` in the batch, answer 400 `bad-group-by` naming `milestone`, never 500 | the guard dropped (the base): 500 on both |
| P2 | `milestone.status` and `milestone.isnull`, and `verdict,milestone` and `milestone,verdict`, answer the same 400 naming the key | the `expr == ""` guard: `milestone.isnull` answers 200 with raw ids; a first-key-only guard: the position rows |
| P3 | A batch of two runs counts-bars, under `verdict` and under `milestone`, answers 200: buckets for the first, `error.code` `bad-group-by` for the second | the guard dropped: the batch is the 500 and the `verdict` widget's data is lost |
| P4 | Every admitted kind with a built-in, and the aliases: `verdict` (failed 2, passed 2) and `lifecycle` (finished 4: kVocab); `external_ref` (four of one: kString); `created` (four of one: kDateMs); `total` (one of four: kNumber); `build_name` (`b1` 2, `b2` 1, no value 1) and `build_order` (`7` 2, `8` 1, no value 1) group as their property; a kBool built-in groups too (the registry has none: the test registers a synthetic entry and removes it by defer, in a top-level test that neither it nor its subtests mark t.Parallel: testRunFields is the package map every parallel test reads) | the list without kNumber (`total` 400) or without kDateMs (`created` 400); the list without kBool (the synthetic entry 400); the guard hoisted above the property split (`build_name`, `build_order` 400); an over-wide guard (the column rows 400) |
| P5 | Grouped by `milestone.note`, the carrier sits under its value and the rest in the no value group | the prefix guard (`HasPrefix(k, "milestone")`): 400 |
| P6 | `filter=milestone.isnull==true` with `group_by=verdict` answers only the unassigned testruns' groups; `filter=milestone==v1.0` with `group_by=lifecycle` and ungrouped, `filter=milestone==@current` with `group_by=verdict`, and `filter=milestone.status==open` with `group_by=lifecycle` answer only the assigned testrun; `filter=milestone.status==released` with `group_by=lifecycle` answers 200 with no groups | the refusal written into the resolver or the dispatch (LL-Q's lines; each arm: `compileMilestoneCmp` for `milestone`, `compileIsNullCmp` for `milestone.isnull`, `compileSetCmp` for `milestone.status`): 400 |
| P7 | Base-green: `verdict,lifecycle,external_ref,id` is the 400 "at most 3"; `verdict,,lifecycle` the 400 "empty group_by key" | a merge of the checks that loses one |

## 5. Zones and the landing order

| Zone | Files | Against the open changes |
|---|---|---|
| M500-Q (the engine) | `internal/query/service.go` (`runGroupsCore` only), `internal/query/group_by_refusal_test.go` (new) | disjoint; either order |

- `fix-label-leaf-expansion` (LL-Q) owns `testRunFieldResolver`, `compileCmp`'s dispatch
  and the `fieldKind` block until it lands, and names `service.go` "untouched". This
  change needs none of those lines: the guard READS a kind and adds none.
- `improve-dashboards-2` (DB2-G owns `groupDims.ts`, the picker, the levels, the grouped
  list) and `unify-defects-runs-look`: web zones; the Go tree named untouched by each.
- Untouched by name: `fields.go`, `compile.go`, `milestones.go`, `dashboards.go`,
  `grouping_presets.go`, `internal/server/openapi.go`, `api/openapi-v1.json`, every web
  file, the migrations.

## 6. Risks / Trade-offs

- [A typed URL renders the list's error state] → it did so already, with a correlation id;
  now the message and the guidance name the key and the alternative. The `data: null` law
  (web-ui-shell) is another path, untouched.
- [A typed board URL (`?group_by=milestone`)] → the board's dimension rides every groupable
  runs widget (`DashboardRuntime.vue`): before, the whole board read "Widget data refused";
  now each such widget carries the refusal's message and the kpi keeps its data (Ruling 3).
  The real dimension is section 7.
- [`milestone.isnull` as a group level: 200 to 400] → D2; one line of the guard (D5 d)
  restores it if the owner rules otherwise.
- [Postgres skips in a docker-less lane] → the loud skip; the quiet-window committed-tree
  check runs both engines.

## 7. Open Questions (BLOCKED, the owner's ruling)

- Should "group by milestone" exist? The shape: a relation level in `runGroupsCore` (a CTE
  `SELECT l.id AS testrun_id, m.name AS value FROM testruns l JOIN milestones m ON m.id =
  l.milestone_id WHERE l.project_id = ?`, LEFT JOINed, the unassigned in the no value
  group; single-valued) and a `milestone` dimension in `groupDims.ts` (DB2-G). For: a
  natural question ("what is in 1.4?"), and the filter already speaks the field. Against:
  a feature, not a repair; a fourth level class in the one engine. Until ruled: refused.
