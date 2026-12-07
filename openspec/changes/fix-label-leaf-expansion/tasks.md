# Tasks: fix-label-leaf-expansion

The gates go through the devtool (`dev test <Focus> <pkg>` focused, `dev build`,
`dev check` the lane gate, `dev lint` ONCE at the end; THE BOX, 2026-12-03).
Implementers never commit; the master lands by strict pathspec and re-checks the
committed tree. This change lands AFTER `add-no-value-groups` (NVG-L owns
`TestRunsView.vue`'s `leafFilter` and `web/src/lib/groupLevelKind.ts`, NVG-Q
`compile.go`'s two compare functions until then).

## 1. LL-Q: the engine

- [ ] 1.1 `testRunFieldResolver` (`internal/query/milestones.go`): route a
      `label.<kind>` key through `labelGroupKind` ahead of the typed overlay and the
      property fallback; a chartable registry kind returns the label-lane def (the kind
      carried in `prop`); every other key byte-for-byte unchanged (P4). A per-closure
      memo of the registry read is the implementer's (D3).
- [ ] 1.2 The `fieldKind` constant `kLabelSet` (`internal/query/fields.go`, the
      `fieldKind` block only; D2).
- [ ] 1.3 `compileCmp` and `compileLabelSetCmp` (`internal/query/compile.go`, new): the
      label lane builds the correlated EXISTS over the labels join (latest, non-hidden
      results; `lv.project_id = l.project_id`; the kind and the values the only bound
      args), `==`/`=in=` with the per-value probes ORed and the negated complement
      (`!=`/`=out=` wrap the whole in NOT), the empty literal the no-value union (EXISTS
      the stored empty OR NOT EXISTS any, inside lists too), the ordering operators,
      `~=` and `=isnull=` refusing 400 (P1, P2, P3, P5).
- [ ] 1.4 `parseOrder` (`internal/query/compile.go`): the new kind joins the set/substring
      refusal row as a forward-safe guard (no caller passes the per-request resolver
      today; the list's 400 stays `resolveTestRun`'s property refusal), pinned directly
      (P5b; L4).
- [ ] 1.5 The pins P1 to P5b and P7 in `internal/query/label_leaf_test.go` (new), one
      table over design 4's fixture (the eight testruns A to H, the hidden-latest and
      mixed carriers, the hidden and draft kinds WITH label values, the hyphenated kind
      `build-number`), both engines through the package's testcontainers harness
      (skipping loudly without docker), reusing the NVG fixture table's shape.
- [ ] 1.6 The risky mutants run and logged (A9): the property fallback kept (P1, P7:
      the base), the `is_latest` probe dropped (P1), the `hidden` probe dropped (P1),
      `IN ('')` alone (P2), the anti-join alone (P2), `NOT EXISTS (a value <> '')` (P2),
      the NOT dropped (P3), the typed overlay consulted first (P4), every `label.*`
      routed unconditionally (P4), the `parseOrder` guard dropped (P5b).
- [ ] 1.7 `dev test LabelLeaf internal/query` focused green; the existing suites
      (`no_value_groups_test.go`, `grouped_cte_join_test.go`, the conformance matrix)
      still green.

## 2. LL-L: the list

- [ ] 2.1 `quoteKey` (`web/src/lib/rsql.ts`, new, beside `quoteValue`): the key bare
      when it matches the server's field-name grammar (a letter, `_`, `.` or `*` first, never a digit;
      letters, digits, `_`, `.`, `*` after), single-quoted otherwise (D5).
- [ ] 2.2 `leafFilter` (`web/src/views/TestRunsView.vue`, the key alone):
      `${quoteKey(k)}==${quoteValue(v)}` on every level.
- [ ] 2.2b `noValuePredicate` (`web/src/lib/groupLevelKind.ts`, the key alone): the key
      quoted on both sides of its OR through `quoteKey` (the second call site: the leaf
      fetch and the head's link share it; the master's ruling; NVG-L's file until
      add-no-value-groups lands); the file's HEAD comment corrected (a label kind is
      addressable now; `=isnull=` refuses 400; label heads still carry no link: Deferred);
      its comment's "a label level keeps today's compare (the deferred label leaf gap)" made true.
- [ ] 2.3 `web/tests/labelLeafExpansion.spec.ts` (new): P6's legs (the valued leaf's
      reconciliation, the no-value leaf's, the composed walk beside an active filter)
      and P8's (the hyphenated kind's quoted key on the wire, the `label.env` leaf's
      byte-for-byte bare key) and P9's (the hyphenated property key's quoted no value
      wire; the unhyphenated key's byte-for-byte wire), the API mocked at the wire the grammar speaks
      (`label.env==linux`, `label.env==''`, `'label.build-number'==canary`); `quoteKey`'s
      own cases live here too (no other spec file is opened).
- [ ] 2.4 The mutants (A9): the label predicate dropped from `leafFilter`'s composition
      (P6); the empty value's predicate dropped (P6); the key emitted bare (P8);
      `quoteKey` quoting every key (P8); the predicate's key emitted bare (P9). Each red
      exactly its leg, then restored.

## 3. Gates

- [ ] 3.1 `dev build`; `dev test` focused green (1.7, 2.3); vue-tsc clean.
- [ ] 3.2 `openspec validate fix-label-leaf-expansion --strict`;
      `bash scripts/check-vocabulary.sh`; `./devtool typos`.
- [ ] 3.3 `dev lint` ONCE, at the end (THE BOX).
