# Fix group_by=milestone: a filter-only field is refused, never a 500

## Why

THE OWNER'S WORDS, verbatim: "Do all thd follow-ups." "Fix the gaps and do
all the final changes needed ..".

THE DEFECT (PRE-EXISTING; the code review of add-no-value-groups, its R6,
`_work/briefs/code-review-add-no-value-groups.round1.md`: proven there by a
scratch probe, deleted after, never side-fixed):
`GET /api/v1/projects/{p}/testruns?group_by=milestone` answers 500 `internal`
("internal error; quote correlation id …") on SQLite and on Postgres. In the
widget batch (`POST …/dashboards/data`) ONE runs counts-bar under
`groupBy=milestone` fails the WHOLE batch closed: every widget of the board
reads "Widget data refused".

THE CAUSE, by reading (design 1): `runGroupsCore` (`internal/query/service.go`)
takes every testRun built-in that is not a property kind for a COLUMN and
interpolates its `expr` into the SELECT. `milestone` is
`testRunFields["milestone"]` (`internal/query/fields.go`): `kind: kMilestone`,
NO `expr` (its predicate is `compileMilestoneCmp`'s, a name or alias EXISTS
with the `@current` / `@previous` tokens, never a column). The select list
becomes `SELECT l.*,  AS gv0`, a SQL syntax error at the cardinality guard on
both engines. The same line takes `milestone.status` (`kSet`, no `expr`) to
the same 500, and `milestone.isnull` (`kIsNull`, `expr: l.milestone_id`) to a
200 that answers one group per raw milestone id under a boolean's name.

NO DIMENSION, TEMPLATE OR DOCUMENT OFFERS THE KEY. The group-by picker's
model (`web/src/lib/groupDims.ts`: `BUILTIN_RUN_DIMS` and `REGISTRY_GROUPS`)
lists `verdict`, `lifecycle`, `external_ref`, the build, executor and env
registry fields and the label kinds; the widget config panel's own list
(`web/src/components/dashboards/WidgetConfigPanel.vue`: `REGISTRY_KEYS`) lists
`verdict`, `lifecycle`, `build_name`, `external_ref` and `group`; the filter
contexts' milestone group is in neither, the board's dimension picker reads
the first model, and no built-in template or seeded board carries the family.
Two paths ECHO a key rather than offer it: the picker's Recent section and its
star record whatever grouping became active, a typed URL included. The key is
reached by a typed URL (and, after one, its Recent row or star), a saved
grouping preset, a hand-written board or widget `groupBy` (the widget
validator checks length and a leading underscore; the preset validator those,
the key count and control characters), or the API.

## What Changes

- **Ruling 1: the grammar states its groupable set once, as an ALLOW-LIST.** A
  group level is a built-in COLUMN (a string, number, date, boolean or
  vocabulary column), a registry label kind (`label.<kind>`), or a run
  property key: a bare key or one of the two registry property aliases
  (`build_name`, `build_order`), which group as `build.name` and
  `build.order` today and after. A built-in of any other kind is a
  FILTER-ONLY field and is refused: 400 `bad-group-by` (the engine's own
  code, that of a fourth key or an empty key), the key named in the message,
  in every level position, before any grouping query. Today the family is
  `milestone`, `milestone.status` and `milestone.isnull`; a kind added to the
  registry later is refused until the list admits it.
- **Ruling 2: the refusal is the group level's alone.** The three fields
  FILTER as before (`milestone==<name>`, `milestone==@current`,
  `milestone.status==open`, `milestone.isnull==true`), in the same request as
  a grouping. Every other level answers as before: a column, a property
  alias, a property (a key that merely starts with `milestone` is a property
  and groups as one), a label kind.
- **Ruling 3: both surfaces, both engines, pinned with their mutants**
  (design 4). In the widget batch the refusal is that widget's OWN error
  (`error.code` `bad-group-by`); the other widgets keep their data, where the
  500 blanked them all.
- **Not breaking for any offered surface:** no picker dimension, preset
  template or document offered the key, so nothing is removed; a Recent row
  or a star that echoed a typed key stays and now answers the refusal. A
  typed URL now renders the list's error state with the refusal's message
  and guidance, as the grammar's standing refusals already do; a typed board
  dimension (`?group_by=milestone`) gives every groupable runs widget its
  own refusal message where the 500 blanked the board (design 6).

**Deferred, comes back BLOCKED with the reason, never dropped:** "group
testruns by milestone" as a REAL dimension (one group per assigned milestone
by name, the unassigned in the no value group). It needs a new store path in
the engine (a relation level: a CTE over `testruns` joined to `milestones`)
and a picker dimension in `groupDims.ts`, which is improve-dashboards-2's
unstarted zone DB2-G. It is a feature of its own change, opened on the
owner's word; design 7 records the shape it takes.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `api-query`: ADDED requirement "A filter-only field is refused as a group
  level" (the behaviour, both surfaces, both engines, with the neighbouring
  dimensions and the filters pinned untouched).
- `web-ui-shell`: NO delta. No web surface offers the dimension
  (`groupDims.ts`), so no web file changes. Its requirement "An unknown
  grouping key never errors the Test runs list" rules the `data: null`
  answer, another path, untouched.

## Impact

- **Code:** `internal/query/service.go`, `runGroupsCore` alone: an allow-list
  of the five column kinds in the builtin branch's `else` (the kind test may
  sit in a small predicate beside it); the property aliases `build_name` and
  `build_order` never enter that branch. No other function, no migration, no
  new endpoint, parameter or wire field; `fields.go`, `compile.go` and
  `milestones.go` untouched.
- **Tests:** a new `internal/query/group_by_refusal_test.go`: both surfaces
  (`ListTestRuns`, `WidgetData`), both engines (`newDashTestService`,
  `bootBadgePG`: the loud skip without docker), the mutants of design 4: the
  list without kNumber, kDateMs or kBool, the prefix and first-key-only guards, the guard hoisted above the property
  split, the kSet filter arm refused. No test pins the grammar's standing
  refusals today; the new file carries two base-green rows for them beside
  its own.
- **Zones:** M500-Q (`service.go`'s `runGroupsCore` and the new test file) is
  disjoint from `fix-label-leaf-expansion` (LL-Q: `testRunFieldResolver`, the
  dispatch, the `fieldKind` block, `label_leaf_test.go`; it names `service.go`
  "untouched"), from `improve-dashboards-2` (web zones; DB2-G owns
  `groupDims.ts`) and from `unify-defects-runs-look` (web zones). It lands in
  any order: it needs none of the label-leaf change's lines.
- **Docs:** the spec is the document; the OpenAPI text "facet key to group
  over" stays true. The ledger line at the landing (A12).
