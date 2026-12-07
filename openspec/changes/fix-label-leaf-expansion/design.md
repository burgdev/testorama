# Design: fix-label-leaf-expansion

The NVG review's N4 gap, the master's 17:00 slot ruling (FOLLOWUPS): a label kind made
filter-addressable on testruns for the leaf fetch; lands after `add-no-value-groups`.
Basis: the landed grouping law (`labelGroupKind`, `runGroupsCore`'s label CTE, and NVG's
reserved-key no value group), the landed `api-query` spec's set-field semantics
(`compileSetCmp`: negation is the complement), `PRODUCT.md` ("Ask anything": a group's
count must be the rows a walk of its leaves reaches). Evidence: the demo (label leaves
expand to 0 rows at HEAD before NVG and after it; NVG-L deliberately left the gap, its
design L9).

## 1. The defect, by symbol

`leafFilter` (`web/src/views/TestRunsView.vue`) composes per level
`${k}==${quoteValue(leaf.group[k] ?? '')}`, ANDed beside the active filter. For a label
level the key is `label.<kind>` and the value a label value or the reserved empty string.
On the API the filter compiles through `testRunFieldResolver`
(`internal/query/milestones.go`): built-ins, then the typed-dimension overlay, then the
fallback `fieldDef{prop: name, kind: kProp}`. `label.<kind>` is none of the first two, so
it lands in the fallback: `compilePropertyCmp` probes `testrun_properties` for a key
named `label.env`. Label values are stored in `label_values` joined through
`result_labels` to the run's `test_results`; `testrun_properties` never carries them.
The probe is a legal EXISTS that matches nothing: every label leaf fetch returns 0 rows.
Today's answer is not an error but a silent empty list under a true header count.

The grouping engine resolves the SAME key differently and correctly:
`labelGroupKind` (`internal/query/service.go`) cuts the `label.` prefix, rejects dotted
kinds, consults the project's label registry (`ListLabelKinds`) and answers true only
for a chartable kind (non-hidden, non-draft); `runGroupsCore` then declares the label
CTE: `SELECT DISTINCT r.testrun_id, lv.value FROM label_values lv JOIN result_labels rl
ON rl.label_id = lv.id JOIN test_results r ON r.rid = rl.result_rid WHERE lv.project_id
= ? AND lv.kind = ? AND r.is_latest = 1 AND r.hidden = 0`. That CTE is the membership
law the leaf fetch must speak, including NVG's extension: the runs with no CTE row
(coalesced to the reserved key) are the no value group, whose exact members are the
runs carrying no value of the kind plus any carrying a stored empty value (a DISTINCT
pair with `value = ''`).

## 2. The behaviour (the laws)

- **L1 — The routing mirrors the grouping.** `testRunFieldResolver` asks the same
  question the grouping asks of the same key, through `labelGroupKind` itself: a
  chartable registry kind returns a label-lane def; every other `label.*` key keeps the
  fallback property def. The precedence order is the registry first, the typed overlay
  and the property path after, matching `runGroupsCore`'s order; a filter and the
  grouping over the same key therefore always read the same store.
- **L2 — The label compare speaks the CTE's membership.** `label.<kind>==v` (and `=in=`
  lists) answer the runs whose latest, non-hidden results carry v; a run carrying v on
  several latest results answers once (the predicate filters rows, it never joins
  rows in). `!=` / `=out=` are the complement (kSet's law): a run carrying no value of
  the kind honestly matches "not x".
- **L3 — The empty literal is the no-value spelling.** `label.<kind>==''` answers
  exactly the runs the level's reserved-key group holds: `EXISTS (a value = '')` OR
  `NOT EXISTS (any value of the kind)`. Neither half alone reconciles: the plain set
  form (`IN ('')`) misses the common no-row runs; the anti-join misses stored-empty
  carriers, which the grouping (DISTINCT pairs) seats in the no value group beside any
  valued group they carry.
- **L4 — The refusals.** Ordering by a label field refuses 400 (membership has no
  order; `parseOrder`'s existing refusal rows gain the new kind, which otherwise falls
  through a def with no order expression). `label.<kind>=isnull=true` refuses 400:
  today that spelling resolves through the property path and matches every run, a lie;
  nothing sends it (the leaf sends the empty literal; NVG ruled label heads carry no
  link).
- **L5 — Non-chartable keys keep today's answer.** An absent kind, a dotted key
  (`label.a.b`), a hidden or draft registry kind: the property fallback byte-for-byte
  (a dotted run property named `label.ghost` stays filterable as the property it is).
- **L6 — Portable SQL.** The EXISTS is one portable form on SQLite and Postgres (the
  same joins the grouping CTE speaks); the package's testcontainers harness runs the
  pins on both engines.

## 3. Decisions

- **D1 — Keep the grammar, fix the resolution.** The chosen form is the one already on
  the wire: the dotted field `label.<kind>` with the compare operators the parser
  already accepts. Rejected: a `label:<kind>` field form or a `has` operator (parser
  churn, a second spelling for one concept, and `leafFilter` would change to emit it);
  typing labels as confirmed properties through `typedPropStringCmp` (labels are not
  properties; that lane probes `testrun_properties`/`testrun_derived`, the wrong
  store); a web-side side-fix (the leaf fetch bypassing the filter) would leave the API
  filter lying for every other consumer (the master's law: the gap is never side-fixed).
- **D2 — A new kind with its own compile lane, not an extended `compileSetCmp`.** The
  new def kind carries the kind in `prop` and a new `compileLabelSetCmp` (compile.go)
  builds the probe: `EXISTS (SELECT 1 FROM label_values lv JOIN result_labels rl ON
  rl.label_id = lv.id JOIN test_results r ON r.rid = rl.result_rid WHERE r.testrun_id =
  l.id AND r.is_latest = 1 AND r.hidden = 0 AND lv.project_id = l.project_id AND
  lv.kind = ? AND lv.value = ?)`, args `[kind, values...]` (the `def.prop` prepending
  convention `compileTypedPropCmp` uses); negation wraps the probe in NOT. The
  project scope is the correlated `lv.project_id = l.project_id`: zero bound args
  beyond the kind and the values, and self-scoping per run. Rejected: extending
  `compileSetCmp` to prepend def args (shared code on four case fields, a second
  arg-ordering convention in one lane).
- **D3 — Route through `labelGroupKind`, not a re-derivation.** The resolver calls the
  grouping's own predicate, so eligibility can never drift between the two surfaces
  (the registry, the hidden and draft law, the dotted rejection live in one function).
- **D4 — Refuse isnull, do not define it.** The membership `=isnull=` would need is
  already the empty literal's (L3); a second spelling invites the drift D4 of NVG
  rejected for properties. The refusal turns today's every-run lie into an honest 400.

## 4. Pins, and the mutants that must red them

Behaviour first; the mechanics are the implementer's (A4). The fixture reuses the NVG
table (runs with latest and superseded results, a several-value run, a stored-`''`
carrier, a valueless run; a second project with a dotted run property `label.ghost` and
a confirmed property named `label.env` beside the registry kind `env`). The API pins run
on SQLite and Postgres through the harness; the web pins in a new vitest file. Risky
mutants on the shared caches, logged (A9).

| # | The pin | Red |
|---|---|---|
| P1 | API, the valued membership: `label.env==linux` answers the runs whose latest, non-hidden results carry linux, each once; a run carrying linux only on a superseded result does not answer | the property path kept (the base bug: 0 rows); the `is_latest` probe dropped (the superseded-only run answers); the `hidden` probe dropped |
| P2 | API, the no-value leaf: `label.env==''` answers exactly the reserved-key group's runs (none of the kind; a stored-`''` carrier in; a linux carrier out) and the count equals the grouping's no value count | `IN ('')` only (the no-row runs missed: the common case); the anti-join only (the stored-`''` carrier missed) |
| P3 | API, honest negation and composition: `label.env!=linux` answers carriers of none and of mac, not linux carriers; `verdict==failed;label.env==linux` ANDs; `=in=` and `=out=` behave as kSet's | the NOT dropped (negation answers linux carriers); the probe ORed into the rest |
| P4 | API, the precedence and the fallback: a registry kind `env` beside a confirmed property named `label.env`: the filter AND the grouping answer the labels store; `label.ghost`, `label.a.b`, a hidden and a draft kind filter as properties (a stored dotted property answers) | the typed overlay consulted before the registry (the filter reads the property, the grouping the label); every `label.*` routed unconditionally (the fallback answers change) |
| P5 | API, the refusals: `order=label.env:asc` is a 400; `label.env=isnull=true` is a 400, never the every-run answer | the `parseOrder` branch dropped (a broken order spec, a 500); the isnull spelling falling through to the property path |
| P6 | List, the leaves reconcile: grouped by `label.env`, the valued leaf expands to exactly its header's runs (the several-value run once, in each of its leaves), the no-value leaf to its group's runs; beside an active filter the composed filter ANDs | the label predicate dropped from `leafFilter`'s composition; the empty value's predicate dropped (the no-value leaf fetches unfiltered) |

## 5. Zones (disjoint; one owner per file)

This change lands AFTER `add-no-value-groups` (the master's ruled order, FOLLOWUPS
17:00): NVG-L owns `TestRunsView.vue`'s `leafFilter` in flight, NVG-Q owns
`compile.go`'s `compileNumericPropCmp` and `compileTypedPropCmp`; both land before this
change's implementation opens. Against the other open changes: C1 `unify-defects-runs-look`
and C2 `improve-dashboards-2` name web files only (C1's UDL-F owns
`components/filter/**`: the filter picker gains nothing here, the grammar keeps today's
spelling); the Go tree is named untouched by C1, C2 and C3 alike. The queued but
unfiled `fix-group-by-milestone-500` (NVG code review R6) names the grouping engine's
milestone path, not this change's files; the master arbitrates if it opens on
`milestones.go` first.

| Zone | Files | Notes |
|---|---|---|
| LL-Q (the engine) | `internal/query/milestones.go` (`testRunFieldResolver` only), `internal/query/compile.go` (`compileCmp`'s dispatch, the new `compileLabelSetCmp`, `parseOrder`'s refusal branch; never NVG-Q's two functions), `internal/query/label_leaf_test.go` (new) | `service.go` untouched: `labelGroupKind` reused as-is |
| LL-L (the list) | `web/tests/labelLeafExpansion.spec.ts` (new) | no product web code: `leafFilter` and `quoteValue` already emit the form; NVG-L's files untouched by this change |

One owner at a time (AGENTS.md rule 3). Untouched by name: `service.go`,
`dashboards.go`, `fields.go`, the migrations, `components/filter/**`,
`TestRunGroupedList.vue`, `groupLevelKind.ts`, `groupDims.ts`, every `components/ui/`
primitive, the report.

## 6. The review tiers

Spec review: GLM 5.3-flash (the fallback verdict; opus re-confirms at 20:10, the 17:00
ruling). Code review: sonnet (product code, the Go side; the web side is a test-only
file). No UI review: no visible UI change (the surface renders as NVG landed it; the
leaves only stop lying); the successor head-link change carries the UI review its tier
requires.

## 7. Not in this change

The label no-value head's link (Deferred in the proposal; a successor with its UI
tier). Label addressability in link templates and saved-filter validation (the static
resolver paths; Deferred in the proposal). The filter picker and the suggestion lists
(a dimension picker lists dimensions, not values; UDL-F's zone). Ordering by label
values (L4's refusal). The report wave and the facets. `=isnull=` on label fields
(D4). Any change to the grouping engine, the wire, or the storage (none needed).
