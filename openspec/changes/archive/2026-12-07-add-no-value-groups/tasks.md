# Tasks: add-no-value-groups

The gates go through the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev
check` the lane gate, `dev lint` ONCE at the end; THE BOX, 2026-12-03). Implementers
never commit; the master lands by strict pathspec and re-checks the committed tree.

## 1. NVG-Q: the engine (first; both surfaces follow from it)

- [x] 1.1 `runGroupsCore` (`internal/query/service.go`): each CTE-making level's join
      becomes a LEFT JOIN and its `gv<i>` selection coalesces NULL to `''` (D2); the
      column levels and the join loop untouched.
- [x] 1.2 The order term (D3): the no value group last among its siblings under the
      same parent only; the valued groups keep today's order (a parent ranked by its
      largest leaf); the flag NULL-safe (`external_ref`); the same answer on SQLite and
      Postgres (P16, P18).
- [x] 1.2a The derived route (D8, L11): `runGroupsCore` declares a derived key's CTE
      over `testrun_derived` (P19).
- [x] 1.2b The empty compare (D7): `compileNumericPropCmp` and `compileTypedPropCmp`
      (`internal/query/compile.go`) answer `key==''` with the empty-text compare on the
      key's own table; non-empty literals and ordering unchanged (P17).
- [x] 1.3 `runGroupBuckets` (`internal/query/dashboards.go`, by symbol only): the
      band-limit reservation (L10, D6) — the leveled path keeps limit-1 valued bands by
      today's order plus the whole no value band last; the flat path reserves the same
      at the bucket cut (P15).
- [x] 1.4 The pins P1 to P8, P15 to P17 (API legs), P18 (API leg), P19 and P20, in
      `internal/query/no_value_groups_test.go` (new), one table over the fixture, both
      engines through the package's testcontainers harness (skipping loudly without
      docker), reusing the fix-grouped-cte-join table plus the `PLATFORM=''` run.
- [x] 1.5 The risky mutants run and logged on the shared caches (A9): the inner join
      restored (P1), the COALESCE dropped (P2), the order term dropped (P6), the
      reservation dropped (P15), every level's flag leading the ORDER BY (P16), the
      numeric lane parsing `''` (P17), the NULL-unsafe flag (P18), the derived CTE on
      `testrun_properties` (P19).
- [x] 1.6 `dev test NoValue internal/query` focused green; the existing grouping pins
      (`grouped_cte_join_test.go`, `TestGroupByLabelKind`, the dashboards and
      grouping-presets suites) still green.

## 2. NVG-L: the Test runs list

- [x] 2.1 `TestRunGroupedList.vue`: the no value head renders "no value" (the existing
      `nodeLabel` law) in the muted text token at the wide cell and the compact row; the
      raw key stays on `data-group`, `aria-controls` and the test ids (L3, L5, P12).
- [x] 2.2 The head's link (L9): on a PROPERTY level's no value head, a real button beside
      the toggle applying `(key=='',key=isnull=true)` to the list's filter; no link on
      label or valued heads; keyboard reachable.
- [x] 2.3 `leafFilter` (`web/src/views/TestRunsView.vue`): a PROPERTY no-value level's
      leaf predicate is the same OR, joined with the other levels' compares (P13, P14);
      label levels untouched (the deferred leaf gap, never side-fixed).
- [x] 2.4 The list pins in `web/tests/testRunsGroupedLevels.spec.ts` (P12 to P14, the
      list legs of P17 and P18).

## 3. NVG-B: the board's widgets

- [x] 3.1 The label steps (`web/src/lib/dashboardCharts.ts`): every level-value print
      (axis label, legend entry, tooltip, the table form's key) maps the reserved key to
      "no value"; the mark takes the muted neutral; the label always prints (never colour
      alone) (L5, L10).
- [x] 3.2 The band keep's rendering (L10): the no value band renders last and whole
      under the band limit, the valued bands taking the remaining slots (P10) — the
      reservation itself is server-side (task 1.3); the label steps keep the label/muted
      law only.
- [x] 3.3 The bucket pins in `web/tests/dashboardGrouping.spec.ts` and
      `web/tests/dashboardChartLabels.spec.ts` (P9 to P11).

## 4. Verification and the gates

- [x] 4.1 Visual verification, tiered (design 6): glm-5.3-flash did-it-render; sonnet the
      component states; opus the surface audit per the oracle (design 7) with screenshot
      evidence, both themes, 1440 and 390, localStorage cleared, the pair evidence
      against today's tree.
- [x] 4.2 The vocabulary gate (`scripts/check-vocabulary.sh`, the forbidden word: 0)
      over the change's tree; no em dash in any title.
- [x] 4.3 `dev build`, `dev check` green; `dev lint` ONCE at the end.
- [x] 4.4 Docs (NVG-D): the DESIGN.md "Grouping in levels" bullet and the STYLEGUIDE's
      grouped-list passage, by named block (design 5).

## 5. Reviews and the landing

- [x] 5.1 Spec review: opus (done before implementation; this change's gate). (DONE at the opus tier: three rounds after two fallback rounds; APPROVED-WITH-FOLDS at 55380163.)
- [x] 5.2 Code review: sonnet, after the check, fresh context. (DONE on the fallback profile while Claude was closed: two rounds, the second APPROVED-WITH-FOLDS; sonnet re-confirms at the 20:10 reset.)
- [x] 5.3 UI review: opus, on the landed commit's tree (rule 2). (DONE on the fallback profile: two rounds on the reviewers' own builds, the second APPROVED-WITH-FOLDS; OPUS ON THE LANDED COMMIT'S TREE IS OWED at the 20:10 reset.)
- [x] 5.4 The master lands by strict pathspec (NVG-Q, then NVG-L, then NVG-B, then (DONE: the ten rebased commits cherry-picked at ecb97408; the committed-tree check green: both type checks, 211 unit tests, the Go table on both engines, the token lint, nine visual cells on a private port.)
      NVG-D), re-checks the committed tree, and archives when the change lands.
