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
header shows a true count (the grouped list lies by omission).

The grouping engine (`labelGroupKind` and `runGroupsCore`'s label CTE,
`internal/query/service.go`) already speaks the membership the leaf fetch needs: a
chartable registry kind (non-hidden, non-draft) groups runs by the values their latest,
non-hidden results carry, several values per run, and with `add-no-value-groups` the
runs carrying none sit in the reserved-key group. The filter has no label syntax at all
today; the leaf fetch's dotted spelling is already on the wire and already parses, so
only the resolution is wrong.

THE OWNER'S WORDS, verbatim: "Do all thd follow-ups." and "Fix the gaps and do all the
final changes needed ..". This change is that follow-up, named by the NVG review round
3 as `fix-label-leaf-expansion`, ruled the freed slot's change at 17:00 (2026-12-07); it
lands AFTER `add-no-value-groups` (NVG-L owns `leafFilter` in flight).

## What Changes

- **The routing law.** `testRunFieldResolver` resolves a `label.<kind>` field the same
  way the grouping resolves the same key: `labelGroupKind` decides; a chartable registry
  kind routes to a new label lane in the compiler (an EXISTS over the labels join,
  correlated on the run, latest and non-hidden results only); every other `label.*` key
  (absent, dotted, hidden, draft kinds) keeps the run-property path byte-for-byte. The
  registry-first precedence is the same in both engines, so a filter and its grouping
  always answer the same store.
- **The grammar is today's.** No new field form, no new operator: `label.<kind>==value`,
  `!=`, `=in=`, `=out=` with kSet's semantics (negation honestly matches carriers of
  none); the empty literal `==''` is the no-value spelling and answers exactly the runs
  the level's no value group holds, so the leaf reconciles with its header count.
- **The refusals.** Ordering by a label field refuses (400); `label.<kind>=isnull=true`
  refuses (400) instead of today's silent lie (the property path answers every run).
- **The list pins the reconciliation.** A label leaf expands to exactly its rows:
  valued (each matching testrun once) and no value; beside an active filter the label
  predicate composes ANDed. No product code change on the web: `leafFilter` and
  `quoteValue` already emit the form; the pins live in a new test file.
- **No wire shape change.** No migration, no new column, no endpoint or parameter, no
  OpenAPI document change: the field spelling, the operators and the wire are today's.

## Impact

- **Specs**: `api-query` (ADDED "Label kinds are filter-addressable on testruns"),
  `web-ui-shell` (ADDED "A label leaf expands to its rows").
- **Code** (by symbol): `testRunFieldResolver` (milestones.go), `compileCmp` and
  `parseOrder` plus the new `compileLabelSetCmp` (compile.go), `labelGroupKind` and
  `runGroupsCore` reused as-is (service.go, untouched), `leafFilter` and `quoteValue`
  reused as-is (TestRunsView.vue, rsql.ts, untouched); new `internal/query/` test file
  and new `web/tests/` spec file.
- **Review tiers**: spec review on the fallback profile (GLM 5.3-flash) with opus
  re-confirmation at 20:10 (the 17:00 ruling); code review sonnet (product code, Go
  side); no UI review (no visible UI change: the surface renders as NVG landed it; the
  leaves only stop lying).
- **Parity note (hard rule 6)**: Allure's report has no cross-run label filter to match;
  the label groups themselves are NVG's landed surface. This change touches resolution
  only, so no parity question arises.

## Deferred

- **The label no-value head's link.** NVG ruled label heads carry no link because a
  label kind was not filter-addressable. This change makes them addressable (the empty
  compare alone now carries the exact no-value membership, so a link needs one
  predicate), but the link is a presentation change on NVG's in-flight surface: a
  successor change adds it, with the UI review its tier requires. Recorded here so it
  is never dropped.
- **Label addressability in link templates.** `TestRunWhere` (link templates) and
  `ValidateFilter` (saved filters) compile through the static resolver, which keeps the
  property fallback (the registry is per-project, the static resolver is not
  per-request). A label condition in a link template answers 0 today and answers 0
  after this change: pre-existing, untouched here, recorded for a successor.
