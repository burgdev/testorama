# Tasks: fix-label-leaf-expansion

The gates go through the devtool (`dev test <Focus> <pkg>` focused, `dev build`,
`dev check` the lane gate, `dev lint` ONCE at the end; THE BOX, 2026-12-03).
Implementers never commit; the master lands by strict pathspec and re-checks the
committed tree. This change lands AFTER `add-no-value-groups` (NVG-L owns
`TestRunsView.vue`'s `leafFilter` and `web/src/lib/groupLevelKind.ts`, NVG-Q
`compile.go`'s two compare functions until then).

## 1. LL-Q: the engine

- [x] 1.1 `testRunFieldResolver` (`internal/query/milestones.go`): route a
      `label.<kind>` key through `labelGroupKind` ahead of the typed overlay and the
      property fallback; a chartable registry kind returns the label-lane def (the kind
      carried in `prop`); every other key byte-for-byte unchanged (P4). A per-closure
      memo of the registry read is the implementer's (D3).
- [x] 1.2 The `fieldKind` constant `kLabelSet` (`internal/query/fields.go`, the
      `fieldKind` block only; D2).
- [x] 1.3 `compileCmp` and `compileLabelSetCmp` (`internal/query/compile.go`, new): the
      label lane builds the row-independent `l.id IN (subquery)` over the labels join
      (latest, non-hidden results; `lv.project_id IN (the scope's ids)`; evaluated once
      per statement by each engine), `==`/`=in=` with the values in one subquery's `IN`
      list and the negated complement (`!=`/`=out=` wrap the whole in NOT), the empty
      literal the no-value union (IN the stored empty OR NOT IN any, inside lists too),
      the ordering operators, `~=` and `=isnull=` refusing 400 (P1, P2, P3, P5).
- [x] 1.4 `parseOrder` (`internal/query/compile.go`): the new kind joins the set/substring
      refusal row as a forward-safe guard (no caller passes the per-request resolver
      today; the list's 400 stays `resolveTestRun`'s property refusal), pinned directly
      (P5b; L4; N1's comment says so).
- [x] 1.5 The pins P1 to P5b and P7 in `internal/query/label_leaf_test.go` (new), one
      table over design 4's fixture (the eight testruns A to H, the hidden-latest and
      mixed carriers, the hidden and draft kinds WITH label values, the hyphenated kind
      `build-number`), both engines through the package's testcontainers harness
      (skipping loudly without docker), reusing the NVG fixture table's shape.
- [x] 1.6 The risky mutants run and logged (A9): the property fallback kept (P1, P7:
      the base), the `is_latest` probe dropped (P1), the `hidden` probe dropped (P1),
      `IN ('')` alone (P2), the anti-join alone (P2), `NOT EXISTS (a value <> '')` (P2),
      the NOT dropped (P3), the typed overlay consulted first (P4), every `label.*`
      routed unconditionally (P4), the `parseOrder` guard dropped (P5b); the fix round's
      two in section 4.
- [x] 1.7 `dev test LabelLeaf internal/query` focused green; the existing suites
      (`no_value_groups_test.go`, `grouped_cte_join_test.go`, the conformance matrix)
      still green.

## 2. LL-L: the list

- [x] 2.1 `quoteKey` (`web/src/lib/rsql.ts`, new, beside `quoteValue`): the key bare
      when it matches the server's field-name grammar (a letter, `_`, `.` or `*` first, never a digit;
      letters, digits, `_`, `.`, `*` after), single-quoted otherwise (D5).
- [x] 2.2 `leafFilter` (`web/src/views/TestRunsView.vue`, the key alone):
      `${quoteKey(k)}==${quoteValue(v)}` on every level.
- [x] 2.2b `noValuePredicate` (`web/src/lib/groupLevelKind.ts`, the key alone): the key
      quoted on both sides of its OR through `quoteKey` (the second call site: the leaf
      fetch and the head's link share it; the master's ruling; NVG-L's file until
      add-no-value-groups lands); the file's HEAD comment corrected (a label kind is
      addressable now; `=isnull=` refuses 400; label heads still carry no link: Deferred);
      its comment's "a label level keeps today's compare (the deferred label leaf gap)" made true.
- [x] 2.3 `web/tests/labelLeafExpansion.spec.ts` (new): P6's legs (the valued leaf's
      reconciliation, the no-value leaf's, the composed walk beside an active filter)
      and P8's (the hyphenated kind's quoted key on the wire, the `label.env` leaf's
      byte-for-byte bare key) and P9's (the hyphenated property key's quoted no value
      wire; the unhyphenated key's byte-for-byte wire), the API mocked at the wire the grammar speaks
      (`label.env==linux`, `label.env==''`, `'label.build-number'==canary`); `quoteKey`'s
      own cases live here too (no other spec file is opened).
- [x] 2.4 The mutants (A9): the label predicate dropped from `leafFilter`'s composition
      (P6); the empty value's predicate dropped (P6); the key emitted bare (P8);
      `quoteKey` quoting every key (P8); the predicate's key emitted bare (P9). Each red
      exactly its leg, then restored.

## 3. Gates

- [x] 3.1 `dev build`; `dev test` focused green (1.7, 2.3); vue-tsc clean.
- [x] 3.2 `openspec validate fix-label-leaf-expansion --strict`;
      `bash scripts/check-vocabulary.sh`; `./devtool typos`.
- [x] 3.3 `dev lint` ONCE, at the end (THE BOX).

## 4. The fix round (the security review's S1/S2, re-run by the fallback lane)

- [x] 4.1 The probe row-independent (`f24b1903`): `compileLabelSetCmp` builds
      `l.id IN (SELECT tr.testrun_id ... WHERE lv.project_id IN (<the scope's ids>) AND
      lv.kind = ? AND tr.is_latest = 1 AND tr.hidden = 0 [AND lv.value IN (?, ...)])`;
      `fieldDef.scope` (fields.go) carries the request's project ids; both resolvers
      stamp it (`testRunFieldResolver`; `resultFieldResolver` wraps it, so the results
      and history filters inherit the scope); `!=`/`=out=` negate the whole; the empty
      literal keeps L3's union (`IN` the stored empty OR `NOT IN` any, NULL-safe:
      `testrun_id` is NOT NULL).
- [x] 4.2 P10, the once-proof (`TestLabelLeafEvaluatedOnce`): each engine's own plan
      over the results-filter shape proves the subquery is evaluated ONCE per statement
      (SQLite: an uncorrelated `LIST SUBQUERY`, `CORRELATED` refused; Postgres: no
      per-row `(SubPlan n)`), over the empty literal, a value, `!=`, `=in=` and `=out=`;
      green on BOTH engines (docker up; the postgres legs ran, no skip). The
      many-results-on-one-run-within-a-bound fixtures are REPLACED by the plan proof
      (the plan is each engine's own statement of evaluated-once; design 4's ruling).
- [x] 4.3 P11, the cross-project leak pin (`TestLabelLeafResultsAndScope`): the scope
      `lla` over EVERY run (no outer project predicate) never answers `llb`'s run `y`
      carrying the same kind and value; the results filters carry the same membership;
      green on BOTH engines.
- [x] 4.4 The fix round's mutants run and logged (A9), each restored green after: the
      row-dependent form back (`lv.project_id = l.project_id` re-correlated) reds P10 on
      both engines (SQLite `CORRELATED LIST SUBQUERY`; Postgres per-row `SubPlan 1`);
      the scope dropped reds P11 on both engines at the leak leg (`got [a e h y]`,
      want `[a e h]`), the results legs staying green (their outer project predicate
      covers them).
- [x] 4.5 N1: the comment on `parseOrder`'s `kLabelSet` row (a forward-safe guard,
      unreachable over HTTP; `f24b1903`). N3: noted in design D2 (a registry read error
      falls back to the property path, never wider access). N2: noted in design D2, NOT
      taken — reading the kinds list once per request needs `labelGroupKind` widened
      (service.go, outside this change's zone; D3 forbids the re-derivation); the
      successor's.
- [x] 4.6 The fix round's gates (both engines where the Go package runs): `dev test
      LabelLeaf ./internal/query` green on both engines (58.8s); the neighbours
      (`TestNoValue|GroupedCTE|ParseOrder|Rsql`) green once (40.7s); the web specs
      (`labelLeafExpansion`, `testRunsGroupedLevels`, `resultGrouping`) green once
      (3 files, 54 tests); `vue-tsc -b` clean; the token lint OK; `just lint` once at
      the end; `check-vocabulary.sh` OK (3096 files, no stray L-word);
      `openspec validate fix-label-leaf-expansion --strict` over the finished text.

## 5. The fix round 2 (the routine pre-review's F1: the fence)

- [x] 5.1 The valued part FENCED (`1bcbaefe`): `compileLabelSetCmp` emits it as
      `(NOT (l.id NOT IN (SELECT tr.testrun_id … AND lv.value IN (?, …))))`, never a
      bare `l.id IN (…)`: Postgres pulls a top-level `IN` up into a semi join run per
      outer row; under NOT it stays a hashed SubPlan. NULL-safe (`testrun_id` NOT
      NULL). The `kLabelSet` comment (`fields.go`) names the fenced form.
- [x] 5.2 P10 over BOTH shapes (`TestLabelLeafEvaluatedOnce`: the list's shape through
      `compileTestRunWhere`, the results filter's through `resultFieldResolver`), all
      five forms: Postgres refuses `Semi Join`, refuses a per-row `(SubPlan n)` and
      requires `hashed SubPlan`; SQLite's `LIST SUBQUERY` proof unchanged.
- [x] 5.3 The mutants, each restored: the fence dropped reds P10 on Postgres at
      exactly the list and the results `==linux` legs (SQLite green); the
      re-correlated form reds all ten legs on both engines; the scope dropped reds
      P11's leak leg on both engines. The gates: `dev test LabelLeaf
      ./internal/query` green on both engines; the neighbours green once; `just lint`
      once (logged, A9).
