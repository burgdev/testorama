# Tasks: fix-label-leaf-expansion

The gates go through the devtool (`dev test <Focus> <pkg>` focused, `dev build`,
`dev check` the lane gate, `dev lint` ONCE at the end; THE BOX, 2026-12-03).
Implementers never commit; the master lands by strict pathspec and re-checks the
committed tree. This change lands AFTER `add-no-value-groups` (NVG-L owns
`TestRunsView.vue`'s `leafFilter` and NVG-Q `compile.go`'s two compare functions until
then).

## 1. LL-Q: the engine

- [ ] 1.1 `testRunFieldResolver` (`internal/query/milestones.go`): route a
      `label.<kind>` key through `labelGroupKind` ahead of the typed overlay and the
      property fallback; a chartable registry kind returns the label-lane def (the kind
      carried in `prop`); every other key byte-for-byte unchanged (P4).
- [ ] 1.2 `compileCmp` and `compileLabelSetCmp` (`internal/query/compile.go`, new): the
      label lane builds the correlated EXISTS over the labels join (latest, non-hidden
      results; `lv.project_id = l.project_id`; the kind and the values the only bound
      args), `==`/`=in=` and the negated complement, the empty literal the no-value
      union (EXISTS the stored empty OR NOT EXISTS any), the ordering operators
      refusing (P1, P2, P3).
- [ ] 1.3 `parseOrder` (`internal/query/compile.go`): the new kind joins the
      set/substring refusal row; the label lane's def refuses `=isnull=` (P5).
- [ ] 1.4 The pins P1 to P5 in `internal/query/label_leaf_test.go` (new), one table
      over the fixture, both engines through the package's testcontainers harness
      (skipping loudly without docker), reusing the NVG fixture table's shape.
- [ ] 1.5 The risky mutants run and logged (A9): the property fallback kept (P1, the
      base), the `is_latest` probe dropped (P1), the empty compare as `IN ('')` (P2),
      the NOT dropped (P3), the typed overlay consulted first (P4), the `parseOrder`
      branch dropped (P5).
- [ ] 1.6 `dev test LabelLeaf internal/query` focused green; the existing suites
      (`no_value_groups_test.go`, `grouped_cte_join_test.go`, the conformance matrix)
      still green.

## 2. LL-L: the list pins

- [ ] 2.1 `web/tests/labelLeafExpansion.spec.ts` (new): P6's legs, the valued leaf's
      reconciliation, the no-value leaf's, the composed walk beside an active filter;
      the API mocked at the wire the grammar speaks (`label.env==linux`,
      `label.env==''`).
- [ ] 2.2 The mutants (A9): the label predicate dropped from `leafFilter`'s
      composition; the empty value's predicate dropped. Both red exactly their leg,
      then restored.

## 3. Gates

- [ ] 3.1 `dev build`; `dev test` focused green (1.6, 2.1); vue-tsc clean.
- [ ] 3.2 `openspec validate fix-label-leaf-expansion --strict`;
      `bash scripts/check-vocabulary.sh`; `./devtool typos`.
- [ ] 3.3 `dev lint` ONCE, at the end (THE BOX).
