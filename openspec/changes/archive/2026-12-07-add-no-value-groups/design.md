# Design: add-no-value-groups

The owner's ruling (2026-12-07, "yes") carries opus's words verbatim (proposal): runs
without a property value form a "no value" group for properties and labels alike; a
missing and an empty value one group; shown last and muted. Register: product + query.
Basis: `PRODUCT.md` ("Ask anything" — the counts must answer the filtered set);
`DESIGN.md` (the muted text token `--color-text-muted`, the grouped-list laws, "status
never color alone"); `web/STYLEGUIDE.md` (the grouped list's head anatomy); the
allure-parity skill (consulted: no Allure surface to match — see the ruling in 8); the
landed spec `openspec/specs/api-query/spec.md` ("The order of the grouping levels changes
no count", which pinned today's law "so that change cannot slip in unnoticed" and named
this change). Evidence: the demo project (43 testruns; 31 carry no `PLATFORM`); the
archive's open question (fix-grouped-cte-join, 2026-12-06) whose deferred ruling this is.

## 1. The defect, by symbol

`runGroupsCore` (`internal/query/service.go`) builds one CTE per CTE-making level and
INNER JOINs each: `JOIN g<i> ON g<i>.testrun_id = l.id`.

- A **property level** declares `SELECT DISTINCT testrun_id, value FROM testrun_properties
  WHERE key = ?`: a run without the key makes no row; the inner join drops the run.
- A **label level** (`labelGroupKind`) declares the labels join over the runs' latest
  results (`is_latest = 1`): a run whose latest results carry no value of the kind makes
  no row; the inner join drops the run.
- A **column level** declares no CTE: the run row itself carries the value.

The counting law (the landed spec, verbatim intent): a column level every testrun of the
filtered set; a property level the testruns carrying that property; a label level the
testruns whose latest results carry a value of the kind. The law is right about VALUED
runs; its consequence is the defect: the valueless vanish, so `SUM(group.testRuns)` < the
filtered set's total. On the demo every `PLATFORM` grouping misses 31 of 43; the board's
buckets miss the summary figure.

Both surfaces share the engine: `testRunGroups` (the Test runs list) and `runGroupBuckets`
(`internal/query/dashboards.go`, the widget batch). One fix serves both.

## 2. The behaviour (the laws)

- **L1 — The group exists at the property and label levels.** Every testrun of the
  filtered set that has no value at a property or label level appears in exactly one
  group at that level: the no value group. No testrun of the filtered set is absent from
  a grouping's answer.
- **L2 — One group for missing and empty.** A run carrying the key with an empty value
  and a run not carrying the key are ONE group. If no run of the set carries the key at
  all, the level answers the no value group alone (every run in it) — honest, and the
  totals still reconcile.
- **L3 — The reserved key.** The group's value on the wire is the empty string: the
  `Group` map's value, the bucket's `parts` entry. The joined bucket `key`, `data-group`,
  `aria-controls` and the test ids keep the raw reserved key (the list's existing law:
  the KEY stays raw, the LABEL is human).
- **L4 — Last.** The no value group sorts after every valued group among its level's
  siblings, however many runs it holds, at every depth, on both surfaces (the list's tree
  walk and the board's bands follow the engine's order). Each level's no value group sorts
  after its valued siblings UNDER THE SAME PARENT only; the valued groups keep today's
  order at every level (first appearance by size, a parent ranked by its largest leaf, no
  value leaves included). A deeper level's no value flag never moves a parent: a band
  whose runs all lack the level-2 value ranks by its size like any other band.
- **L5 — Muted.** Wherever the group's label prints — the list's head at the wide cell
  and the compact row, the chart's axis label, legend entry, tooltip and table-form key —
  it reads "no value" (the lowercase the list already prints) in the muted text token
  (`--color-text-muted`). The chart mark for the group takes the muted neutral, and the
  label is always present: status (and here membership) is never colour alone.
- **L6 — No status anatomy.** The no value head takes no status dot or status word: the
  list's head anatomy (`TestRunGroupedList.vue`'s `TorListRow` head) carries none at any
  level today. When improve-dashboards-2's `groupValueStatus(levelKey, value)` lands (its
  task 2.3), it SHALL answer null for the reserved key — verdict levels never produce the
  group (L8) and non-verdict levels answer null by its law — so the head stays plain
  muted text.
- **L7 — The counting law, restated.** Valued runs: unchanged (a column level every run;
  a property level the runs carrying it; a label level the runs whose latest results
  carry a value). Valueless runs: the level's no value group. Every testrun of the
  filtered set sits in at least one group at each level; a testrun counts once per
  distinct value it carries there (today's multi-value law), and one carrying none sits
  in the no value group; where each testrun carries at most one value and no `top` is
  asked, the groups sum to the filtered set's total. The exceptions are today's laws,
  unchanged: a label kind with several values on a run's latest results, a property key
  stored under several sources (`testrun_properties` is keyed by testrun, key and
  source), and the list's `?top` (it caps each group's counted runs). The totals' honesty
  is the point of the ruling. The same unordered levels answer the same counts in either
  order (order invariance is unchanged).
- **L8 — Column levels never gain the group.** A column level's behaviour is unchanged.
  Where a column value is empty today (`external_ref`), the existing empty group keeps
  its runs and gains only the presentation law (L4, L5): one presentation rule
  everywhere, no new mechanism. The order flag reads a NULL column value as empty (D3),
  so a NULL `external_ref` sorts last on both engines.
- **L9 — The head's link.** On the Test runs list, the no value head of a PROPERTY level
  carries the click-through filter `(key=='',key=isnull=true)` (the OR the parser speaks;
  `=isnull=` compiles key-absent per the B3-02 ruling, the empty compare the EXISTS-with-
  value path, on every property kind per D7): the narrowed list shows exactly the group's
  runs. On a PROPERTY level the leaf fetch of an expanded no value leaf uses the same
  predicate, so the header's count equals the rows a viewer sees (the grouped list tells
  whole truths). A LABEL level's head carries no link: a label kind is not
  filter-addressable on testruns (`testRunFieldResolver` resolves `label.<kind>` to a
  plain run property, so `label.<kind>=isnull=true` would match every run). The label
  LEAF GAP is pre-existing and deferred (proposal, Deferred): a label level's leaves,
  valued and no value alike, expand to 0 rows today, because `leafFilter` sends
  `label.<kind>==value` through that same property path.
- **L11 — Derived keys group through their own rows.** A derived property key (a
  `property_keys` row with a parent, its values in `testrun_derived`) groups through
  `testrun_derived`, not `testrun_properties`. Today the grouping CTE reads
  `testrun_properties` for every property key, so a derived level answers nothing (the
  inner join); under the no value group alone it would answer ONE no value group holding
  every run, a misroute dressed as honesty, and the head's link (which reads
  `testrun_derived` through the typed resolver) would disagree with its count. The group
  picker already offers derived keys (the build and executor registry groups list them),
  so the routing is the precondition of L1 on those levels.
- **L10 — The board's bucket.** The widget surfaces carry the same group: one bucket with
  the reserved key, rendered "no value", muted, as the LAST band; its counters sum over
  its runs. The band limit is met SERVER-SIDE, in `runGroupBuckets`' cut (the leveled
  `bands` map and the flat break): the reservation keeps the no value band WHOLE and
  last, the valued bands taking the remaining slots — the band arrives last (D3), so
  without the reservation it is the FIRST band cut, re-creating the defect the ruling
  removes; beyond the limit the landed cut law (`b4a617ca`) still holds for the valued
  bands. When the bands fit the limit and each testrun carries at most one value at
  every level (L7), the buckets' testrun counts, no value bucket included, sum to the
  widget's run window total; over the limit the cut law governs the sum and the no value
  band is still kept whole and last. "By today's order" is L4's: the valued bands rank
  by their largest leaf, never by a deeper level's no value flag.

## 3. Decisions

- **D1 — The reserved key is the empty string, not a sentinel.** It is what the list's
  `nodeLabel` already renders ("no value" for a falsy value) and what the counting law's
  own vocabulary names. A string sentinel (`__novalue__`) is rejected: it can collide
  with a real property value, it leaks into exports and logs, and it would need a second
  rendering law. The empty string cannot collide (the ruling defines valueless to include
  the empty value).
- **D2 — LEFT JOIN plus COALESCE, at the CTE levels only.** Each CTE-making level's join
  becomes a LEFT JOIN and its `gv<i>` selection coalesces the NULL to `''`, in
  `runGroupsCore`'s one body. The COALESCE is not optional: SQL groups NULL apart from
  `''`, so without it the answer carries two indistinguishable "no value" groups (the
  mutant in P2). The join loop, the CTE names and the guard (the added key costs at most
  one distinct key per level) are untouched.
- **D3 — The order term, scoped to the parent.** The level-1 no value flag leads the
  aggregate's ORDER BY; each deeper level's flag orders only among the siblings of one
  parent, after the parent's own rank (its largest leaf), never ahead of it. Leading the
  ORDER BY with every level's flag is rejected: it ranks a band by its children's
  valuedness, so a 10-run band whose runs all lack the level-2 value would sort after a
  2-run band and be the one cut at the board's limit (P16). The flag is NULL-safe
  (`COALESCE(CAST(gv<i> AS TEXT), '') = ''`; the cast keeps a numeric column level such
  as `passed`, reachable by URL, from erroring on Postgres): a nullable column
  (`external_ref`) carries NULL, and
  SQLite and Postgres sort NULL at opposite ends. One portable form is a hierarchical
  order (the flag, the parent's largest leaf by a window `MAX(testRuns) OVER (PARTITION
  BY` the ancestors' values`)`, the value, per level); the mechanics are the
  implementer's, inside `runGroupsCore`; the behaviour is L4.
- **D4 — The OR spelling for the link and the leaf.** `(key=='',key=isnull=true)` is the
  exact membership of L2. `=isnull=` alone would miss the empty-carrying runs; `==''`
  alone would miss the key-absent runs. The parser's top-level OR, the plain property
  compare (`compilePropertyCmp`) and `propKeyAbsentCmp` exist; the typed lanes need D7.
- **D7 — The empty compare on every property kind (a compiler change).** `key==''`
  compiles to the string-lane empty compare (EXISTS … `value = ''` on the key's own
  table: `testrun_properties`, or `testrun_derived` for a derived key) for EVERY property
  kind. Today the numeric lanes parse the literal first: `compileNumericPropCmp`
  (kPropNum, `build_order`) and `compileTypedPropCmp`'s int, float and derived date
  branches answer 400 "not a number" (or "not a date") on `''`, so the no value head's
  link and its leaf fetch would 400 on those levels. The empty literal is the "no value"
  spelling, not a number; the ordering operators and every non-empty literal keep
  today's typed behaviour. A stored empty value has no numeric projection (`num_value`
  is NULL), so only the text lane can answer it.
- **D5 — The muted token, not a new colour.** `--color-text-muted` for text; the muted
  neutral for chart marks. No new token, no status-palette entry, no categorical hue: the
  group is the absence of a value, and it must never read as a status.
- **D6 — Widgets take the group through the engine, no widget-side SQL.**
  `runGroupBuckets` (`internal/query/dashboards.go`, by symbol only) maps the engine's
  rows to buckets and owns the band-limit reservation in its cut (L10): the leveled path
  keeps limit−1 valued bands by today's order plus the whole no value band last; the flat
  path reserves the same at the bucket cut. The builders' label steps (`web/src/lib/
  dashboardCharts.ts`) keep the label/muted rendering only: the reserved key to "no
  value", the muted neutral mark.
- **D8 — The derived route (L11).** `runGroupsCore` resolves a property level against
  the project's `property_keys` (a row with a parent is derived) and declares that
  level's CTE over `testrun_derived` (key, value), the same shape as the
  `testrun_properties` CTE; every other level is untouched. The why: the picker offers
  derived keys today and their grouping answers nothing; with the no value group alone
  the misroute would show as "every run has no value", and L9's link would disagree with
  its count. Hiding derived keys from the picker is rejected: the picker
  (`groupDims.ts`) is C2 DB2-G's and C1 UDL-F's zone, and a typed URL would still reach
  the misroute.
- **D9 — The stacked model keys its cells by the printed label (the fix round's ruling).** `countsModel`'s two-level branch builds its category×series matrix from the printed labels (`cells`), so a genuine user value literally reading "no value" and the reserved band share one category there; the flat path stays bucket-keyed and never merges. The muted determination reads the RAW first-appearance key in the engine's order (`raw1`/`raw2`: valued first, the band last), so the shared column renders unmuted and the reserved runs fold into its counts — muting the merged column would wrongly mute the genuine group, and two same-labelled columns would be tellable apart by colour alone. The scenario is pinned in `web/tests/dashboardCharts.spec.ts` ("a valued group whose value is literally \"no value\" stays unmuted", flat and stacked legs).

## 4. Pins, and the mutants that must red them

Behaviour first; test mechanics are the implementer's (A4). Each mutant, named after
"red", must fail the pin; the implementer runs the risky ones on the shared caches and
logs the result (A9). Fixtures reuse the fix-grouped-cte-join table (four testruns, six
results each) extended with a run carrying `PLATFORM=''`.

| # | The pin | Red |
|---|---|---|
| P1 | API, the demo's honesty: the `PLATFORM` grouping answers the valued groups (12 runs) plus one no value group carrying the 31; all groups sum to 43 | the inner join kept (the base): no empty-string group, the sum 12 |
| P2 | API, one group: a run with `PLATFORM=''` and a run without the key land in ONE group | the COALESCE dropped: NULL and `''` answer as two groups |
| P3 | API, the label level: runs whose latest results carry no value of the kind sit in the no value group; a run carrying the kind only on a non-latest result joins it too | the label CTE's `is_latest` probe dropped |
| P4 | API, valued runs unchanged: the landed sums pin's counts hold (3 `PLATFORM`, 2 `env.os`, 2 `label.env` under their values) | any law that moves a valued run |
| P5 | API, columns untouched: `verdict` and `lifecycle` answer no no value group and the same sums as today; a numeric column level (`passed`) answers as today on Postgres | a LEFT JOIN or coalesce added to a column level; the uncast flag (`COALESCE(gv, '')` on a bigint level: Postgres errors) |
| P6 | API, last: the no value group is the answer's last group at its level in every order asked, at any count | the order term dropped (it sorts by count among the rest) |
| P7 | API, order invariance: `PLATFORM,verdict` and `verdict,PLATFORM` answer the same counts, no value rows included | an order-dependent coalesce or filter |
| P8 | API, the deeper level: `PLATFORM,verdict,env.os` where one `PLATFORM` run lacks `env.os`: that run sits in the no value group under its `PLATFORM`; valued counts unchanged | the old inner-join behaviour at level 2 |
| P9 | Widgets, the same group: a runs counts-bar under the same `groupBy` carries the no value bucket, its counters equal | a widget path that filters the empty key out |
| P10 | Widgets, last band whole: at the band limit with a no value band present, the no value band renders last and whole; the valued bands take the remaining slots | the reservation dropped (the band cut by the limit); the band sorted into the middle |
| P11 | Widgets, the sums under the limit: when the bands fit the limit and each run carries one value per level, the buckets' testrun counts (no value included) equal the window's run count (the board's summary figure); over the limit the landed cut law governs the sum, the no value band kept whole and last | any group dropped from the sum |
| P12 | List, the head: the no value head reads "no value" in the muted token at the wide cell and the compact row; `data-group` and the test ids stay the raw key | the muted token dropped (text-primary); the label renamed; the key humanized |
| P13 | List, the link: clicking the no value head of a property level narrows the list to exactly the group's runs (the OR predicate in the URL); a label level's head carries no link; the valued heads are unchanged (no link today) | the `=isnull=`-only spelling (loses the empty-carrying runs); a link on label or valued heads |
| P14 | List, the expansion reconciles on a PROPERTY level: expanding the no value leaf shows the header's count of rows (the leaf fetch's OR predicate); label levels are out of scope (the deferred leaf gap, L9) | the leaf fetch's plain `==''` (misses the key-absent runs) |
| P15 | Widgets, the reservation at the server's cut: a grouped widget whose level answers more valued bands than the limit keeps its no value band whole and last, the valued bands taking the remaining slots — the keep lives in `runGroupBuckets` (the leveled `bands` map and the flat break), not in a builder | the reservation dropped: the no value band, arriving last (D3), is the first band cut |
| P16 | API and widgets, the parent's rank: `PLATFORM,env.os` with linux (10 runs, none carrying `env.os`) and mac (2 runs, valued) and a no value band: linux ranks before mac at level 1, its no value leaf last under it, and at limit 2 the kept bands are linux and the no value band | every level's flag leading the ORDER BY: mac ranks first and the 10-run linux band is cut |
| P17 | API and list, the typed empty compare: grouped by `build_order` (kPropNum) and by a confirmed int key, the no value link `(k=='',k=isnull=true)` and the leaf fetch answer exactly the group's runs, a stored `''` included; `build_order==7` still compares numerically | the numeric lane parsing `''` first: the 400 comes back |
| P18 | API and list, the nullable column: an `external_ref` grouping with NULL-ref runs answers their group last on SQLite and Postgres, the head muted and reading "no value" | the NULL-unsafe flag (`gv = ''`): the NULL group sorts first on SQLite |
| P19 | API, the derived route: grouped by a derived key (`version.major` under a semver parent), the runs carrying a derived value sit in their valued groups and only the runs without one in the no value group | the CTE reading `testrun_properties` for the derived key: one no value group holding every run |
| P20 | API, the multi-value law kept: a run whose latest results carry two `env` label values counts once in each valued group and never in the no value group; a run with none sits in the no value group alone | a no value test that also catches valued runs (the multi-valued run counted three times), or a dedup that moves it to one group |

## 5. Zones (disjoint; one owner per file)

The three in-flight changes: C1 `unify-defects-runs-look`, C2 `improve-dashboards-2`,
C3 `fix-a11y-floors-and-popovers`. THE ORDER (the master's ruling, 2026-12-07: C4, C3,
C1, C2): this change is the first lane and lands before C2's implementation opens (C2's
spec review is already underway; all its tasks unchecked), so C2's DB2-G and DB2-C
implement on the landed NVG blocks (C2's design 9 already records the rebase habit; the
landing order C4, C3, C1, C2 is folded there).

| Zone | Files | Against the in-flight |
|---|---|---|
| NVG-Q (the engine) | `internal/query/service.go` (`runGroupsCore` only), `internal/query/dashboards.go` (`runGroupBuckets` only), `internal/query/compile.go` (`compileNumericPropCmp` and `compileTypedPropCmp` only, D7), `internal/query/no_value_groups_test.go` (new), `api/openapi-v1.json` checked untouched | `service.go` and `compile.go`: none, the Go tree is named "untouched" by C1 (UDL-N, UDL-D, UDL-F, UDL-C), C2 and C3 alike. `dashboards.go` is the landed improve-dashboards' file (its cut law `b4a617ca`), not C2's unstarted wave: NVG lands first in the ruled order and C2 rebases (its design 9 records the habit) |
| NVG-L (the list) | `web/src/components/runs/TestRunGroupedList.vue` (the muted class, the link), `web/src/views/TestRunsView.vue` (`leafFilter`'s no-value OR), `web/src/lib/groupLevelKind.ts` (new), `web/tests/testRunsGroupedLevels.spec.ts` | C2's DB2-G names `TestRunGroupedList.vue` and `testRunsGroupedLevels.spec.ts` (with `groupDims.ts`, `TorGroupByPicker.vue`, `TorGroupLevels.vue`): NVG-L lands first; C2 rebases and its `groupValueStatus` anatomy (R6.4) wraps NVG-L's label law. C1's UDL-F owns `components/filter/**` and is left whole: the picker gains NOTHING here (a dimension picker lists dimensions, not values). C3's zones (the popover, the report, milestones, settings, nav) are disjoint |
| NVG-B (the board) | `web/src/lib/dashboardCharts.ts` (the label steps, the muted mark), `web/src/components/dashboards/WidgetRenderer.vue` (the muted table key cell — required by this delta's muted-cell requirement; R4 at the fix round), `web/tests/dashboardGrouping.spec.ts`, `web/tests/dashboardChartLabels.spec.ts` | C2's DB2-C names `dashboardCharts.ts` (the scheme-keyed fills, R3/Q5) and `WidgetRenderer.vue`/`DashboardRuntime.vue`: NVG-B lands first and touches only the label steps, the muted neutral and the renderer's 7-line muted key cell; C2 rebases. No `DashboardRuntime.vue` edit is planned; if one proves needed it waits for C2's tree |
| NVG-D (docs) | the DESIGN.md "Grouping in levels" bullet and the STYLEGUIDE's grouped-list heading passage, by named block | C2's DB2-D owns other named passages of the same files; one owner per passage, NVG-D's blocks land first |

One owner at a time (AGENTS.md rule 3). Untouched by name: `components/filter/**`,
`TorGroupByPicker.vue`, `TorGroupLevels.vue`, `groupDims.ts`,
`DashboardRuntime.vue`, `App.vue`, every `components/ui/` primitive, `styles/brand.css`,
the report, `internal/server/openapi.go`, the migrations.

## 6. The review tiers and the visual verification

- Spec review: opus, before any implementation (the pipeline law; the 15:10 slot).
- Code review: sonnet (product code on both the Go and the web side).
- UI review: opus (rule 2: the UI is affected), after the code review, on the same
  landed commit's tree.
- Visual verification (testorama-design, tiered): glm-5.3-flash did-it-render; sonnet
  the component states; opus the surface audit with screenshot evidence. A UI lane
  without screenshots is not done.

## 7. The UI oracle (opus)

Sheets, both themes, localStorage cleared, fresh timestamps: the Test runs list grouped by
`PLATFORM` at 1440 and at 390 (the no value head last and muted, reading "no value" and
"31 test runs", expanding to exactly 31 rows, the link narrowing the list); a two-level
`verdict,PLATFORM` walk (each valued verdict band's last child the muted group); the
board at 1440 and 390: the counts-bar, the trend and the table form under `groupBy=
PLATFORM` (the band last, muted, labelled; the table's key cell muted; the tooltip naming
it); the two-tier band chart with the no value band (no label collision, the band row's
law held); a project where no run carries the key (one muted group, the count line
honest). Pass when: the head works by keyboard alone (the link is a real button beside
the toggle), status is never colour alone, the totals and the count lines reconcile with
the rows everywhere, and the pair evidence (today's tree beside this one, same data)
shows the 31 runs coming back.

## 8. The parity ruling (hard rule 6)

Allure's tree has no such group: the vendored report is per-test, its hierarchies are
test-suites and its defects never group runs by a property. There is no Allure surface to
match and none to diverge from. The muted last group is therefore a RULING of this
product, recorded here with the why: the query surfaces answer the filtered set in full
(PRODUCT "Ask anything"), a grouping that loses 31 of 43 runs fails that law, and the
presentation follows the product's own precedents (the list's "no value", the filter's
`=isnull=`) rather than an oracle that does not face the question. Recorded in the spec
deltas; no vendored file is touched.

## 9. Risks / Trade-offs

- [The landed spec pins today's sums] → this change edits that requirement on purpose,
  with the owner's words, in its own delta; P4 keeps the valued rows honest so the edit
  cannot drift.
- [A viewer reads the muted group as "broken data"] → the label names it; the tooltip and
  the link say what it holds; muted is the token the product already uses for quiet
  truths (the run totals' dashes), not a state colour.
- [Boards gain a band where they had none] → that is the ruling: the summary figure and
  the bands reconcile. Widgets whose window holds no valueless run change nothing.
- [The cardinality guard] → the reserved key adds at most one distinct key per level; the
  10k guard's meaning is unchanged.
- [Postgres and SQLite agree] → LEFT JOIN and COALESCE are portable SQL (hard
  rule 4); P1 and P9 run on both engines through the package's testcontainers harness,
  skipping loudly without docker.
- [The label-level link and leaf gap] → recorded (L9) and deferred (proposal,
  Deferred, BLOCKED): a label kind is not filter-addressable on testruns, and the leaf
  fetch goes through the filter grammar (`leafFilter`), so a label level's leaves expand
  to 0 rows today, valued and no value alike. The group still renders, muted and last,
  with its true count; the expansion's gap is pre-existing and never side-fixed here.
- [The typed empty compare] → D7 widens `==''` on the numeric and date lanes only for
  the empty literal; P17 keeps a non-empty numeric compare typed.

## 10. Not in this change

The results-tree `group_by` (a different engine; untouched). The facets. The export
surfaces (they read the same wire and keep today's values verbatim). The group-by picker
and the presets (a dimension picker lists dimensions, not values). A "no value" filter
preset in the query builder. The report wave's donut and trend fills (improve-dashboards-
2's deferred items). Label-kind filter addressability and the label leaf expansion (the
L9 gap, deferred BLOCKED in the proposal). Hiding derived keys from the group picker
(rejected in D8; the picker is not this change's zone).
