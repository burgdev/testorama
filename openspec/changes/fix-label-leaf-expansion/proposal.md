# Make label kinds filter-addressable on testruns

## Why

THE GAP (recorded BLOCKED in `add-no-value-groups`'s proposal Deferred block, its design
L9, and FOLLOWUPS: "queued below"; the opus re-confirmation's N4). An expanded LABEL leaf
of the Test runs list answers 0 rows today, valued and no value alike. `leafFilter`
(`web/src/views/TestRunsView.vue`) sends `label.<kind>==value` through the testruns
filter, where `testRunFieldResolver` (`internal/query/milestones.go`) has no built-in for
the name and falls through to `fieldDef{prop: name, kind: kProp}`: a plain run-property
read over `testrun_properties`. Label values live in the v2 label tables
(`label_values` / `result_labels` / `test_results`), never in `testrun_properties`, so
the compare matches nothing and every label leaf expands to an empty list while its
header shows a true count (the grouped list lies by omission). A second lie sits beside
it: a registry kind may hold a hyphen (`ValidLabelKind` admits the character), the
filter's field-name grammar does not, and `leafFilter` emits the key bare, so such a
level's leaf fetch is a parser 400 today.

The grouping engine (`labelGroupKind` and `runGroupsCore`'s label CTE,
`internal/query/service.go`) already speaks the membership the leaf fetch needs: a
chartable registry kind (non-hidden, non-draft) groups runs by the values their latest,
non-hidden results carry, several values per run, and with `add-no-value-groups` the
runs carrying none sit in the reserved-key group. The filter has no label syntax at all
today; the leaf fetch's dotted spelling is already on the wire and already parses for
every kind inside the grammar, so the resolution is wrong and one quoting is missing.

THE OWNER'S WORDS, verbatim: "Do all thd follow-ups." and "Fix the gaps and do all the
final changes needed ..". This change is that follow-up, named by the NVG review round
3 as `fix-label-leaf-expansion`, ruled the freed slot's change at 17:00 (2026-12-07); it
lands AFTER `add-no-value-groups` (NVG-L owns `leafFilter` in flight).

## What Changes

- **The routing law.** `testRunFieldResolver` resolves a `label.<kind>` field the same
  way the grouping resolves the same key: `labelGroupKind` decides; a chartable registry
  kind routes to a new label lane in the compiler (an `l.id IN` subquery over the labels join,
  row-independent and scope-bound, latest and non-hidden results only); every other `label.*` key
  (absent, dotted, hidden, draft kinds) keeps the run-property path byte-for-byte. The
  registry-first precedence is the same in both engines, so on a real project a filter
  and its grouping always answer the same store. On a virtual project they do not, and
  this change promises nothing there (BLOCKED, Deferred).
- **The grammar is today's.** No new field form, no new operator: `label.<kind>==value`,
  `!=`, `=in=`, `=out=` with kSet's semantics (negation honestly matches carriers of
  none); the empty literal `==''` is the no-value spelling and answers exactly the runs
  the level's no value group holds, so the leaf reconciles with its header count; inside
  an `=in=` or `=out=` list the empty literal carries the same meaning (ORed with the
  other values' probes; `=out=` negates the whole).
- **The refusals.** The ordering operators and `~=` on a label field refuse (400);
  `label.<kind>=isnull=true` refuses (400) instead of today's silent lie (the property
  path answers every run). Ordering by a label field (`order=label.<kind>:asc`) answers
  400 today already, through the static resolver's property refusal, and keeps that
  answer. A saved filter carrying a refused label spelling is ruled, never silent: its
  read answers 400 (the per-project validation is a successor's, Deferred).
- **The key is quoted on the wire.** One web helper, two call sites: `quoteKey`
  (`web/src/lib/rsql.ts`, beside `quoteValue`) and `leafFilter` quoting every level's
  key (and `noValuePredicate` its own), so a registry kind outside the field-name grammar
  (a hyphen) fetches too: the
  wire is byte-for-byte today's for every kind inside it, `'label.build-number'==v`
  outside it. The first draft's "zero web code" is corrected to this.
- **The list pins the reconciliation.** A label leaf expands to exactly its rows:
  valued (each matching testrun once) and no value; beside an active filter the label
  predicate composes ANDed; a hyphenated kind's leaf fetches with the quoted key. The
  pins live in a new test file.
- **No wire shape change.** No migration, no new column, no endpoint or parameter, no
  OpenAPI document change: the field spelling, the operators and the wire are today's
  (a quoted field is the parser's standing law).

## Impact

- **Specs**: `api-query` (ADDED "Label kinds are filter-addressable on testruns"),
  `web-ui-shell` (ADDED "A label leaf expands to its rows").
- **Code** (by symbol): `testRunFieldResolver` (milestones.go), the `fieldKind` const
  block (fields.go: the new kind's constant), `compileCmp`, `parseOrder` and the new
  `compileLabelSetCmp` (compile.go), `labelGroupKind` and `runGroupsCore` reused as-is
  (service.go, untouched), `quoteKey` (rsql.ts, new) and `leafFilter`'s key
  (TestRunsView.vue) and `noValuePredicate`'s key (groupLevelKind.ts), two call sites, `quoteValue` reused as-is; new `internal/query/`
  test file and new `web/tests/` spec file.
- **Review tiers**: spec review on the routine tier (GLM-5.4's pre-review and its fix
  round; opus gates round 2 at 20:10 in a fresh context, the 17:00 ruling); code review
  sonnet (product code: the Go side and the web's one helper and two call sites); no UI
  review (no visible UI change: the surface renders as NVG landed it; the leaves only
  stop lying, and the fetch's wire form changes for hyphenated kinds alone).
- **Parity note (hard rule 6)**: Allure's report has no cross-run label filter to match;
  the label groups themselves are NVG's landed surface. This change touches resolution
  and one quoting only, so no parity question arises.

## Deferred

- **The label no-value head's link.** NVG ruled label heads carry no link because a
  label kind was not filter-addressable. This change makes them addressable (the empty
  compare alone now carries the exact no-value membership, so a link needs one
  predicate), but the link is a presentation change on NVG's in-flight surface: a
  successor change adds it, with the UI review its tier requires. Recorded here so it
  is never dropped.
- **Label addressability in the static paths, and saved filters.** `TestRunWhere` (link
  templates), `ValidateFilter` (saved filters) and `resolveScope` (a virtual project's
  standing predicate) compile through the static resolver, which keeps the property
  fallback (the registry is per-project; those paths are not). A label condition in a
  link template or a standing predicate answers 0 today and 0 after this change. A SAVED
  filter's read is per-request: its label conditions become live here, and a saved
  refused spelling (`=isnull=`, an ordering operator, `~=` on a label field), today
  every run, 400s on read while its validation stays static. Recorded for a successor:
  the per-project validation at `CreateFilter` and `UpdateFilter`, which hold the scope.
- **BLOCKED: label levels on a virtual project.** The two engines read different stores
  there: `labelGroupKind` reads the VIRTUAL project's own registry (a kind confirmed in
  a member alone stays the property path: 0 rows, today's answer), and `runGroupsCore`'s
  label CTE binds the virtual project's id, where no label value lives (the v2 triggers
  bind `label_values` to the result's project), so the level answers one no value group
  of every run while a charted kind's filter answers the members' values. The filter is
  the one that is right; the engine's routing and store binding are the grouping's, not
  this change's zone. It comes back BLOCKED: "Fix the gaps and do all the final changes
  needed ..".
- **BLOCKED: the web classes a `label.<x>` level by prefix.** NVG-L's `groupLevelKind`
  (`web/src/lib/groupLevelKind.ts`) answers `label` for any `label.<single segment>`;
  the server classes by registry. A run PROPERTY named `label.ghost` (a level this
  change's P4 filters as the property it is) is a label level to the web: its no value
  head carries no link and its no value leaf sends the plain empty compare, which the
  property path answers with the stored empty alone, never the key-absent runs the group
  holds. The leaf lies there after this change. The same holds for a hidden or draft kind's key reached as a level by URL (`group_by=label.<hidden kind>`): the server groups it on the property path, and the web sends the plain empty compare.  The fix classes a level by the registry
  the group picker already loads: NVG-L's and C2's files (DB2-G names `groupDims.ts`),
  a successor on the no-value change's zone. The owner's words, verbatim: "Fix the gaps
  and do all the final changes needed ..".
- **RULED IN by the master (2026-12-07): the no value link's bare key.** `noValuePredicate`
  (`groupLevelKind.ts`, NVG-L's) emits the key bare, so a hyphenated PROPERTY key's no
  value leaf and link are a parser 400 today. This change's `quoteKey` mends both:
  `leafFilter` quotes every level's key and `noValuePredicate` quotes its key (one
  function, the leaf and the link both). Not deferred: L7, task 2.2, pin P9. This change
  lands after add-no-value-groups, so the file has one owner at a time. The owner's
  words, verbatim: "Fix the gaps and do all the final changes needed ..".
