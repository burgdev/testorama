# Design: fix-label-leaf-expansion

The NVG review's N4 gap, the master's 17:00 slot ruling (FOLLOWUPS): a label kind made
filter-addressable on testruns for the leaf fetch; lands after `add-no-value-groups`.
Basis: the landed grouping law (`labelGroupKind`, `runGroupsCore`'s label CTE, and NVG's
reserved-key no value group), the landed `api-query` spec's set-field semantics
(`compileSetCmp`: negation is the complement), `PRODUCT.md` ("Ask anything": a group's
count must be the rows a walk of its leaves reaches). Evidence: the demo (label leaves
expand to 0 rows at HEAD before NVG and after it; NVG-L deliberately left the gap, its
design L9); the GLM-5.4 pre-review record
(`_work/briefs/spec-review-fix-label-leaf-expansion.prereview-glm54.md`), whose fourteen
items this revision folds.

## 1. The defect, by symbol

`leafFilter` (`web/src/views/TestRunsView.vue`) composes per level
`${k}==${quoteValue(leaf.group[k] ?? '')}`, ANDed beside the active filter (a property
level's no value leaf sends NVG-L's OR instead). For a label level the key is
`label.<kind>` and the value a label value or the reserved empty string. On the API the
filter compiles through `testRunFieldResolver` (`internal/query/milestones.go`):
built-ins, then the typed-dimension overlay, then the fallback `fieldDef{prop: name,
kind: kProp}`. `label.<kind>` is none of the first two, so it lands in the fallback:
`compilePropertyCmp` probes `testrun_properties` for a key named `label.env`. Label
values are stored in `label_values` joined through `result_labels` to the run's
`test_results`; `testrun_properties` never carries them. The probe is a legal EXISTS
that matches nothing: every label leaf fetch returns 0 rows. Today's answer is not an
error but a silent empty list under a true header count.

The second defect is one character. `ValidLabelKind` (`internal/model/model.go`) admits
`-` in a kind (the default kinds are camelCase; a confirmed custom kind may carry a
hyphen), `group_by` keys are not grammar-checked, and the grouping charts the level. The
filter's field-name grammar (`validFieldName`, `rsql.go`: letters, digits, `_`, `.`,
`*`) refuses the bare key, and `leafFilter` emits it bare: a parser 400 on every leaf
fetch of that level, before this change. A QUOTED field skips the name check (the
parser's law for any field), so the mend is the wire's, not the grammar's (D5).

The grouping engine resolves the SAME key correctly: `labelGroupKind`
(`internal/query/service.go`) cuts the `label.` prefix, rejects dotted kinds, consults
the project's label registry (`ListLabelKinds`) and answers true only for a chartable
kind (non-hidden, non-draft); `runGroupsCore` then declares the label CTE: `SELECT
DISTINCT r.testrun_id, lv.value FROM label_values lv JOIN result_labels rl ON
rl.label_id = lv.id JOIN test_results r ON r.rid = rl.result_rid WHERE lv.project_id
= ? AND lv.kind = ? AND r.is_latest = 1 AND r.hidden = 0`. That CTE is the membership
law the leaf fetch must speak, including NVG's extension: the runs with no CTE row
(coalesced to the reserved key) are the no value group, whose exact members are the
runs carrying no value of the kind plus any carrying a stored empty value (a DISTINCT
pair with `value = ''`).

## 2. The behaviour (the laws)

- **L1: The routing mirrors the grouping, on a real project.** `testRunFieldResolver`
  asks the same question the grouping asks of the same key, through `labelGroupKind`
  itself: a chartable registry kind returns a label-lane def; every other `label.*` key
  keeps the fallback property def. The precedence order is the registry first, the
  typed overlay and the property path after, matching `runGroupsCore`'s order; a filter
  and the grouping over the same key therefore read the same store on a REAL project
  (`sc.projectWhere` pins `l.project_id`, and the probe's `lv.project_id IN (<the scope's
  project ids>)` binds the same id the CTE binds). On a VIRTUAL project they do not, and nothing here promises
  it: `labelGroupKind` reads the virtual project's own registry (a kind confirmed in a
  member alone stays the property path), and the grouping's CTE binds the virtual id,
  an empty store. The filter answers the members' values for a kind the virtual
  registry charts; the grouping's level is the engine's defect (BLOCKED, Deferred).
- **L2: The label compare speaks the CTE's membership.** `label.<kind>==v` answers the
  runs whose latest, non-hidden results carry v; a run carrying v on several latest
  results answers once (the predicate filters rows, it never joins rows in). A run
  carrying the kind only on a superseded or a hidden result is NOT a carrier: it sits
  in the no value group and answers the empty literal, never the value. `=in=` is membership in the
  value list (one subquery, the values inside its `IN` list; a run carrying any of them answers once). `!=` and `=out=` are the complement (kSet's law: the whole probe
  wrapped in NOT): a run carrying no value of the kind honestly matches "not x".
- **L3: The empty literal is the no-value spelling.** `label.<kind>==''` answers
  exactly the runs the level's reserved-key group holds: `l.id IN (a value = '')` OR
  `l.id NOT IN (any value of the kind)` (the row-independent forms of D2), both halves over the same latest, non-hidden
  join. Neither half alone reconciles: the plain set form (`IN ('')`) misses the common
  no-row runs; the anti-join alone misses stored-empty carriers, which the grouping
  (DISTINCT pairs) seats in the no value group beside any valued group they carry; and
  `NOT EXISTS (a value <> '')` misses the MIXED carrier (a stored empty beside a valued
  label), which the grouping counts in both. Inside an `=in=` or `=out=` list the
  empty literal carries the same meaning: each value's probe ORed with the no-value
  union, `=out=` negating the whole (`=in=('',mac)` answers the no value runs and the
  mac carriers; `=out=('',mac)` answers the runs carrying something else alone).
  A RULING on the asymmetry this makes: on a chartable label field the empty literal is
  the whole no value group, where on a property it is the stored empty alone (NVG D7:
  the inner-join law has no other way to ask for the key-absent runs, so the property
  link spends the OR). A label leaf has one wire form to spend (`leafFilter`) and
  `=isnull=` is refused (D4), so the union is the only spelling that reconciles; a kind
  hidden or set to draft moves its key to the property's meaning with the rest of its
  path (L5).
- **L4: The refusals.** Ordering by a label field refuses 400, and the refusal is
  today's already: every `parseOrder` caller hands it a STATIC resolver, and
  `ListTestRuns` hands `resolveTestRun`, whose property refusal answers
  `label.env:asc` with `ordering by property "label.env" is not supported yet`, before
  and after this change (a label-specific wording needs `service.go` or `fields.go`,
  outside this change). `parseOrder`'s refusal row gains the new kind as a
  forward-safe guard (a def with no order expression must never reach ORDER BY),
  pinned directly, never through the list. The ordering operators (`=gt=` and kin) and
  `~=` on a label field refuse 400 (membership has no order and no substring).
  `label.<kind>=isnull=true` refuses 400: today that spelling resolves through the
  property path and matches every run, a lie; nothing the product renders sends it (the
  leaf sends the empty literal; NVG ruled label heads carry no link), but a saved filter
  may: its READ becomes a 400 (D6).
- **L5: Non-chartable keys keep today's answer.** An absent kind, a dotted key
  (`label.a.b`), a hidden or draft registry kind: the property fallback byte-for-byte
  (a dotted run property named `label.ghost` stays filterable as the property it is,
  and a kind's label values under such a key answer nothing).
- **L6: Portable SQL.** The `IN` subquery is one portable form on SQLite and Postgres (the
  same joins the grouping CTE speaks); the package's testcontainers harness runs the
  pins on both engines.
- **L7: The key is quoted on the wire.** `leafFilter` composes `${quoteKey(k)}==
  ${quoteValue(v)}`: byte-for-byte today's wire for every kind inside the grammar
  (`label.env==linux`), `'label.build-number'==canary` for a kind outside it. The
  server parses the quoted field as the same field and resolves it through the same
  lane; the bare spelling stays the grammar's 400, as for every field. A hyphenated
  PROPERTY key's valued leaf is mended by the same line (the key was bare there too);
  its no value leaf and the no value link take `quoteKey` too: `noValuePredicate`
  (`groupLevelKind.ts`) quotes its key on both sides of its OR, so the leaf fetch and
  the head's link share one wire form. The second call site is this change's (the
  master's ruling): it lands after add-no-value-groups, the file's owner until then.

## 3. Decisions

- **D1: Keep the grammar, fix the resolution.** The chosen form is the one already on
  the wire: the dotted field `label.<kind>` with the compare operators the parser
  already accepts. Rejected: a `label:<kind>` field form or a `has` operator (parser
  churn, a second spelling for one concept, and `leafFilter` would change to emit it);
  typing labels as confirmed properties through `typedPropStringCmp` (labels are not
  properties; that lane probes `testrun_properties`/`testrun_derived`, the wrong
  store); a web-side side-fix (the leaf fetch bypassing the filter) would leave the API
  filter lying for every other consumer (the master's law: the gap is never side-fixed).
- **D2: A new kind with its own compile lane, not an extended `compileSetCmp`.** The
  new `fieldKind` constant `kLabelSet` takes its place in `fields.go`'s `fieldKind`
  block, where every kind is declared and documented (LL-Q, by symbol). Its def carries
  the kind in `prop` and the scope's project ids in `scope` (the resolver already
  receives them), and `compileLabelSetCmp` (compile.go) builds the probe: `(NOT (l.id
  NOT IN (SELECT tr.testrun_id FROM label_values lv JOIN result_labels rl ON
  rl.label_id = lv.id JOIN test_results tr ON tr.rid = rl.result_rid WHERE
  lv.project_id IN (<scope ids>) AND lv.kind = ? AND tr.is_latest = 1 AND
  tr.hidden = 0 AND lv.value IN (?, ...))))` (the fence, below), args `[scope ids...,
  kind, values...]`; the empty literal adds the two-half
  union of L3 (`l.id IN (... AND lv.value = '')` OR `l.id NOT IN (...)` over the same
  join, no value predicate); negation wraps the whole probe in NOT. WHY NOT A
  CORRELATED EXISTS (the security review's S1 and S2): the subquery names no outer
  row, so each engine evaluates it ONCE per statement (SQLite materializes an
  uncorrelated IN list; Postgres hashes the SubPlan). A correlated EXISTS re-ran per
  run on SQLite, which never runs ANALYZE (the planner may drive from `label_values`,
  runs x results: any reader could trigger it with `label.env==''`), and per RESULT
  row on the results and history filters (`testrun.label.<kind>`, where the probe is
  row-constant but Postgres cannot hoist it under OR or NOT: O(N squared) on a run
  that does not match). `NOT IN` is chosen over `NOT (... IN ...)` or a negated EXISTS
  because Postgres plans it as a hashed SubPlan evaluated once (a negated correlated
  EXISTS under OR is re-run per row), and it is NULL-safe here: `testrun_id` is NOT
  NULL. The project scope is the bound `lv.project_id IN (...)` of the request's
  project ids: on a virtual scope the members' ids (the truthful binding, L1); no
  outer-row scoping remains. THE FENCE (fix round 2, F1 — a ruling beside this
  WHY-NOT): the valued part is emitted as `(NOT (l.id NOT IN (...)))`, never a bare
  `l.id IN (...)`, because Postgres pulls a top-level `IN` subquery up into a SEMI
  JOIN (`pull_up_sublinks_qual_recurse`) and re-runs it per outer row on either
  surface — per result row on the results shape, per run on the list — never a
  SubPlan, so the once-proof below could not see it (the commonest spelling was
  left to the planner); a SubLink under NOT, an ALL (`NOT IN`) and anything under
  OR it leaves alone, a hashed SubPlan — the same planner law the `!=` form rides.
  The fence is NULL-safe (`testrun_id` is NOT NULL: `NOT (x NOT IN S)` is `x IN S`),
  a `hashed SubPlan` on Postgres and a `LIST SUBQUERY` on SQLite, the rows
  identical. The proof is the engine's plan
  (`TestLabelLeafEvaluatedOnce`: an uncorrelated LIST SUBQUERY on SQLite; on
  Postgres every probe a `hashed SubPlan`, never a `Semi Join`) over the list and
  the results shapes, and a leak pin over every run (the scope dropped reds it).
  N3 (noted): a registry read error makes `labelGroupKind` answer false, so the key
  falls back to the property path: the old behaviour, never wider access. N1: the
  `parseOrder` kLabelSet row is a forward-safe guard that cannot be reached over HTTP.
  N2 (noted, not taken): the resolver's memo is per name — each distinct `label.*` key
  in one filter costs one registry read (`ListLabelKinds`, two queries), bounded by the
  filter's length; reading the kinds list once per request needs `labelGroupKind`
  widened (service.go, outside this change's zone, and D3 forbids the re-derivation):
  the successor's.
  Rejected:
  extending `compileSetCmp` to prepend def args (shared code on four case fields, a
  second arg-ordering convention in one lane); declaring the constant in `compile.go`
  (a kind outside the list that registers the kinds).
- **D3: Route through `labelGroupKind`, not a re-derivation.** The resolver calls the
  grouping's own predicate, so eligibility can never drift between the two surfaces
  (the registry, the hidden and draft law, the dotted rejection live in one function).
  A per-closure memo of the registry read, the `typedPropDefs` pattern, is the
  implementer's.
- **D4: Refuse isnull, do not define it.** The membership `=isnull=` would need is
  already the empty literal's (L3); a second spelling invites the drift D4 of NVG
  rejected for properties. The refusal turns today's every-run lie into an honest 400.
- **D5: Quote the key on the wire, never widen the parser.** `quoteKey`
  (`web/src/lib/rsql.ts`, beside `quoteValue`): the key bare when it matches the
  server's field-name grammar (a letter, `_`, `.` or `*` first, never a digit; letters, digits, `_`, `.`,
  `*` after), single-quoted otherwise (the escape `quoteValue` uses). `leafFilter`
  quotes every level's key and `noValuePredicate` its own: one helper, two call sites,
  the grammar and the suggest feed untouched. Widening `validFieldName` is rejected: one grammar shared by every
  surface's filter, the saved-filter validation and the web's own tokenizer, for one
  character. The first draft's "zero web code" is corrected.
- **D6: Saved filters are read, not migrated.** A saved label condition becomes live on
  read (the per-request resolver; the web resolves `?saved=` to its text and the read is
  the ordinary one). A saved refused spelling 400s on read, named; `ValidateFilter`
  (static, project-less) keeps accepting it at save time in this change. A transition
  rule (mapping `=isnull=true` on a label to the union) is rejected: it would make one
  spelling mean the key-absent question on properties and the group on labels, the
  drift D4 refuses, and a silent every-run answer is worse than a named 400. The
  successor: the per-project validation at `CreateFilter` and `UpdateFilter`, which
  hold the scope.
- **D7: Scope the reconciliation to a real project.** On a virtual scope the filter is
  truthful and the grouping's label level is not; making the filter bind the virtual id
  to lie alike is rejected. The requirement names the scope; the engine's defect is
  BLOCKED with its reason (Deferred).

## 4. Pins, and the mutants that must red them

Behaviour first; the mechanics are the implementer's (A4). The fixture extends the NVG
table's shape in project A: eight testruns, A (`env=linux` on three latest results), B
(`linux` on a superseded result alone), C (`linux` on a HIDDEN latest result alone), D
(`mac`), E (`linux` and `mac`), F (no `env`), G (a stored `''` alone), H (a stored `''`
beside `linux`: the MIXED carrier); the registry kinds `env` (chartable) and
`build-number` (chartable, hyphenated; A carries `canary`), a hidden kind and a draft
kind carrying label values on A's latest results; a confirmed property named
`label.env` on F carrying a value no label carries, and a run property under the hidden
kind's key on B; the second project: no `env` kind, a dotted run property
`label.ghost`, and a run carrying `env=linux` labels though the kind is unregistered
there (the leak pin's donor).

The fix round (the security review's S1 and S2) adds P10 and P11 and rules the cost
fixtures away: the once-proof is the ENGINE'S PLAN read on both shapes, the list's
(`label.<kind>` over `testruns l`) and the results filter's (`testrun.label.<kind>`
over the `l` join) —
SQLite's `EXPLAIN QUERY PLAN` prints an uncorrelated `LIST SUBQUERY` exactly when the
probe names no outer row (a correlated probe prints `CORRELATED`), Postgres's `EXPLAIN`
plans every probe as a `hashed SubPlan`, never a `Semi Join` (a re-run prints
`(SubPlan n)`; a bare top-level `IN` is pulled up into a semi join and re-run per
outer row on either surface, which the valued form's fence forecloses: D2, fix round
2's F1);
the plan is each engine's own statement of evaluated-once, so the
many-results-on-one-run-within-a-bound fixtures are REPLACED by it (a time bound
measures the same property indirectly and flakily). The API
pins run on SQLite and Postgres through the harness; the web pins in a new vitest file.
Each mutant is named with the pin that reds it; the risky ones run on the shared caches,
logged (A9); the fix round's three mutants ran on both engines and their reds are logged
in the lane's record.

| # | The pin | Red (the mutant, the pin that reds it) |
|---|---|---|
| P1 | API, the valued membership: `label.env==linux` answers A, E and H once each (H carries `linux` beside its stored empty), not B (superseded), C (hidden) or D; `label.env==mac` answers D and E | the property path kept (the base bug: 0 rows); the `is_latest` probe dropped (B answers: P1); the `hidden` probe dropped (C answers: P1) |
| P2 | API, the no value leaf: `label.env==''` answers B, C, F, G and H, and not A, D or E: exactly the grouping's no value group, whose count it equals | `IN ('')` alone (B, C and F missed: P2); the anti-join alone (G and H missed: P2); `NOT EXISTS (a value <> '')` (H missed while the header counts it: P2) |
| P3 | API, negation, lists, composition: `label.env!=linux` answers B, C, D, F and G and none of A, E, H; `=in=(mac,'')` answers all but A; `=out=(mac,'')` answers A alone; `verdict==failed;label.env==linux` ANDs | the NOT dropped (A, E, H answer the negation: P3); `=out=` negating each value apart instead of the whole (P3); the probe ORed into the rest (P3); the empty literal in a list read as `IN ('')` (P3) |
| P4 | API, the precedence and the fallback: `label.env` answers the labels store though a confirmed property of that name carries another value (the property's value answers nothing); the hidden and draft kinds' keys answer only the run property stored under the hidden key (their label values answer nothing); the second project's `label.ghost` answers its
  stored property | the typed overlay consulted before the registry (the property's value answers: P4); every `label.*` routed unconditionally (the hidden kind's label values answer: P4) |
| P5 | API, the refusals: `label.env=isnull=true`, `=gt=a` and `~=a` are 400s naming the field, never the every-run answer; `order=label.env:asc` is a 400 (today's property refusal's wording; a base-green regression pin of the real path, `resolveTestRun`) | the isnull spelling falling through to the property path (every run: P5); the ordering operators or `~=` accepted (P5) |
| P5b | UNIT, the `parseOrder` guard: `parseOrder` with a resolver answering the label-lane def refuses 400 (the `fts_test.go` pattern for `message:asc`) | the guard dropped (an empty order expression reaches ORDER BY: P5b) |
| P6 | List, the leaves reconcile: grouped by `label.env`, the `linux` leaf expands to exactly its header's testruns (E once, in each of its leaves), the no value leaf to its group's; beside an active filter the composed filter ANDs | the label predicate dropped from `leafFilter`'s composition; the empty value's predicate dropped (the no-value leaf fetches unfiltered) |
| P7 | API, the quoted key: `'label.build-number'==canary` answers A through the labels store; the bare `label.build-number==canary` is a parser 400 (the grammar's law, base-green) | the property path kept for a kind outside the grammar (0 rows: P7); the bare spelling accepted (a grammar widened against D5: P7) |
| P8 | List, the quoted key: grouped by `label.build-number`, the `canary` leaf's fetch sends `'label.build-number'==canary` and shows the leaf's testruns; a `label.env` leaf's fetch still sends the bare `label.env==linux`, byte for byte | the key emitted bare (a 400 at the wire; the mocked API asserts the exact filter: P8); `quoteKey` quoting every key (the byte-for-byte leg: P8) |
| P9 | List, the no value link on a hyphenated property key: grouped by `env.build-os`, the no value head's link and the no value leaf's fetch send `('env.build-os'=='','env.build-os'=isnull=true)` and answer exactly the group's testruns; an unhyphenated key's wire is byte for byte today's (`(env=='',env=isnull=true)`) | the predicate's key emitted bare (a 400 at the wire: P9) |
| P10 | API, THE ONCE-PROOF (the fix round, S1/S2): on the list and the results shapes (`label.env` over `testruns l`; `testrun.label.env` over the `l` join) the probe is evaluated ONCE per statement on each engine: SQLite plans one uncorrelated `LIST SUBQUERY` (never `CORRELATED`), Postgres every probe a `hashed SubPlan`, never a `Semi Join` nor a per-row `(SubPlan n)` — over the empty literal, a value, `!=`, `=in=` and `=out=` (`TestLabelLeafEvaluatedOnce`, both engines) | the row-dependent form back (`lv.project_id = l.project_id` re-correlated: SQLite prints `CORRELATED`, Postgres a per-row `SubPlan`, all five forms on both shapes: P10); the fence dropped, the bare `IN` back (Postgres a `Semi Join` at the valued form on both shapes: P10); verified red on both engines (the fence mutant on Postgres) |
| P11 | API, THE LEAK PIN (the fix round, S1/S2): the scope bound from the request's project ids: over EVERY run (`FROM testruns l`, no outer project predicate) a run of the second project carrying the same kind and value answers nothing; the results filters carry the same membership (`TestLabelLeafResultsAndScope`, both engines) | the scope dropped from the subquery (the second project's run answers: P11); verified red on both engines |

## 5. Zones (disjoint; one owner per file)

This change lands AFTER `add-no-value-groups` (the master's ruled order, FOLLOWUPS
17:00): NVG-L owns `TestRunsView.vue`'s `leafFilter` and `web/src/lib/groupLevelKind.ts`
in flight, NVG-Q owns `compile.go`'s `compileNumericPropCmp` and `compileTypedPropCmp`;
all land before this change's implementation opens. Against the other open changes:
C1 `unify-defects-runs-look` and C2 `improve-dashboards-2` name web files only (C1 lists
`TestRunsView.vue` and the Go tree untouched by name; C1's UDL-F owns
`components/filter/**`: the filter picker gains nothing here, the grammar keeps today's
spelling); neither names `rsql.ts`; the Go tree is named untouched by C1, C2 and C3
alike. `add-no-value-groups` has landed (`ecb97408`, archived `edd7e017`): NVG-L's and
NVG-Q's files are free. `fix-group-by-milestone-500` is filed (`535dff01`; M500-Q:
`service.go`'s `runGroupsCore` and a new test), disjoint from LL-Q and LL-L: either
landing order.

| Zone | Files | Notes |
|---|---|---|
| LL-Q (the engine) | `internal/query/milestones.go` (`testRunFieldResolver` only), `internal/query/compile.go` (`compileCmp`'s dispatch, the new `compileLabelSetCmp`, `parseOrder`'s refusal row; never NVG-Q's two functions), `internal/query/fields.go` (the `fieldKind` const block: `kLabelSet`; and `fieldDef.scope`, the fix round's bound: D2), `internal/query/label_leaf_test.go` (new) | `service.go` untouched: `labelGroupKind` reused as-is |
| LL-L (the list) | `web/src/lib/rsql.ts` (`quoteKey`, new, beside `quoteValue`), `web/src/views/TestRunsView.vue` (`leafFilter` only: the key quoted; NVG-L's until it lands), `web/src/lib/groupLevelKind.ts` (`noValuePredicate` and the file's head comment: its key quoted, and the comment's "a label kind is not [filter-addressable] (`label.<kind>=isnull=true` would match every run)" corrected: addressable now, `=isnull=` refuses 400, label heads still carry no link (Deferred); NVG-L's until it lands), `web/tests/labelLeafExpansion.spec.ts` (new) | `TestRunGroupedList.vue` untouched (NVG-L's) |

One owner at a time (AGENTS.md rule 3). Untouched by name: `service.go`,
`dashboards.go`, `groupLevelKind.ts` beyond `noValuePredicate` and its head comment, the
migrations, `components/filter/**`,
`TestRunGroupedList.vue`, `groupDims.ts`, every `components/ui/` primitive, the report.

## 6. The review tiers

Spec review: the routine tier (GLM-5.4's pre-review and fix round; opus gates round 2 at
20:10 in a fresh context, the 17:00 ruling). Code review: sonnet (product code: the Go
side; the web's one helper and two call sites; the rest of the web side is a test-only
file). No UI review: no visible UI change (the surface renders as NVG landed it; the
leaves only stop lying; the fetch's wire form changes for hyphenated kinds alone); the
successor head-link change carries the UI review its tier requires.

## 7. Not in this change

The label no-value head's link (Deferred). Label addressability in link templates and
the standing predicates, and the per-project saved-filter validation (Deferred). Label
levels on a virtual project (BLOCKED, Deferred). The web's prefix-based level kind (BLOCKED, Deferred: NVG-L's and
C2's files); the no value link's bare key is RULED IN (L7, P9). The filter
picker and the suggestion lists (a dimension picker lists dimensions, not values;
UDL-F's zone; the operator feed for a typed `label.<kind>` key is static today and
advertises the ordering operators that refuse here, the suggestion lists' follow-up).
`testrun.label.<kind>` on the results and history filters and a widget's filter inherit
the lane through `resultFieldResolver`'s `l` join and `compileTestRunWhere`: pinned now
by the fix round (P10's once-proof runs the list and the results shapes; P11's
membership-and-scope pin runs the results shape; the history resolver wraps
`resultFieldResolver`, and the widget filter rides the same resolver with the
scope's ids). Ordering by label values and `=isnull=` on label fields (L4). Any
change to the grouping engine, the wire shape, the grammar or the storage (none
needed).
