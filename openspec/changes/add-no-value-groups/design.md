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
  walk and the board's bands follow the engine's order).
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
  carry a value). Valueless runs: the level's no value group. Consequently every
  grouping's group counts sum to the filtered set's total — the totals' honesty is the
  point of the ruling. The same unordered levels answer the same counts in either order
  (order invariance is unchanged).
- **L8 — Column levels never gain the group.** A column level's behaviour is unchanged.
  Where a column value is empty today (`external_ref`), the existing empty group keeps
  its runs and gains only the presentation law (L4, L5): one presentation rule
  everywhere, no new mechanism.
- **L9 — The head's link.** On the Test runs list, the no value head of a PROPERTY level
  carries the click-through filter `(key=='',key=isnull=true)` (the OR the parser speaks;
  `=isnull=` compiles key-absent per the B3-02 ruling, the empty compare the EXISTS-with-
  value path): the narrowed list shows exactly the group's runs. The leaf fetch of an
  expanded no value leaf uses the same predicate, so the header's count equals the rows a
  viewer sees (the grouped list tells whole truths). A LABEL level's head carries no
  link: a label kind is not filter-addressable on testruns (the filter picker's law) —
  the limitation is recorded here, not worked around.
- **L10 — The board's bucket.** The widget surfaces carry the same group: one bucket with
  the reserved key, rendered "no value", muted, as the LAST band; its counters sum over
  its runs. The band limit is met SERVER-SIDE, in `runGroupBuckets`' cut (the leveled
  `bands` map and the flat break): the reservation keeps the no value band WHOLE and
  last, the valued bands taking the remaining slots — the band arrives last (D3), so
  without the reservation it is the FIRST band cut, re-creating the defect the ruling
  removes; beyond the limit the landed cut law (`b4a617ca`) still holds for the valued
  bands. When the bands fit the limit, the buckets' testrun counts, no value bucket
  included, sum to the widget's run window total; over the limit the cut law governs the
  sum and the no value band is still kept whole and last.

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
- **D3 — The order term.** The aggregate's ORDER BY leads with one no-value flag per
  level (valueless after valued), then today's count-and-key terms. The mechanics are the
  implementer's; the behaviour is L4.
- **D4 — The OR spelling for the link and the leaf.** `(key=='',key=isnull=true)` is the
  exact membership of L2. `=isnull=` alone would miss the empty-carrying runs; `==''`
  alone would miss the key-absent runs. The parser's top-level OR, the property compare
  and `propKeyAbsentCmp` all exist; no compiler change.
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
| P5 | API, columns untouched: `verdict` and `lifecycle` answer no no value group and the same sums as today | a LEFT JOIN or coalesce added to a column level |
| P6 | API, last: the no value group is the answer's last group at its level in every order asked, at any count | the order term dropped (it sorts by count among the rest) |
| P7 | API, order invariance: `PLATFORM,verdict` and `verdict,PLATFORM` answer the same counts, no value rows included | an order-dependent coalesce or filter |
| P8 | API, the deeper level: `PLATFORM,verdict,env.os` where one `PLATFORM` run lacks `env.os`: that run sits in the no value group under its `PLATFORM`; valued counts unchanged | the old inner-join behaviour at level 2 |
| P9 | Widgets, the same group: a runs counts-bar under the same `groupBy` carries the no value bucket, its counters equal | a widget path that filters the empty key out |
| P10 | Widgets, last band whole: at the band limit with a no value band present, the no value band renders last and whole; the valued bands take the remaining slots | the reservation dropped (the band cut by the limit); the band sorted into the middle |
| P11 | Widgets, the sums under the limit: when the bands fit the limit, the buckets' testrun counts (no value included) equal the window's run count (the board's summary figure); over the limit the landed cut law governs the sum, the no value band kept whole and last | any group dropped from the sum |
| P12 | List, the head: the no value head reads "no value" in the muted token at the wide cell and the compact row; `data-group` and the test ids stay the raw key | the muted token dropped (text-primary); the label renamed; the key humanized |
| P13 | List, the link: clicking the no value head of a property level narrows the list to exactly the group's runs (the OR predicate in the URL); a label level's head carries no link; the valued heads are unchanged (no link today) | the `=isnull=`-only spelling (loses the empty-carrying runs); a link on label or valued heads |
| P14 | List, the expansion reconciles: expanding the no value leaf shows the header's count of rows (the leaf fetch's OR predicate) | the leaf fetch's plain `==''` (misses the key-absent runs) |
| P15 | Widgets, the reservation at the server's cut: a grouped widget whose level answers more valued bands than the limit keeps its no value band whole and last, the valued bands taking the remaining slots — the keep lives in `runGroupBuckets` (the leveled `bands` map and the flat break), not in a builder | the reservation dropped: the no value band, arriving last (D3), is the first band cut |

## 5. Zones (disjoint; one owner per file)

The three in-flight changes: C1 `unify-defects-runs-look`, C2 `improve-dashboards-2`,
C3 `fix-a11y-floors-and-popovers`. THE ORDER (the master's ruling, 2026-12-07: C4, C3,
C1, C2): this change is the first lane and lands before C2's implementation opens (C2's
spec review is already underway; all its tasks unchecked), so C2's DB2-G and DB2-C
implement on the landed NVG blocks (C2's design 9 already records the rebase habit; the
landing order C4, C3, C1, C2 is folded there).

| Zone | Files | Against the in-flight |
|---|---|---|
| NVG-Q (the engine) | `internal/query/service.go` (`runGroupsCore` only), `internal/query/dashboards.go` (`runGroupBuckets` only), `internal/query/no_value_groups_test.go` (new), `api/openapi-v1.json` checked untouched | `service.go`: none, the Go tree is named "untouched" by C1 (UDL-N, UDL-D, UDL-F, UDL-C), C2 and C3 alike. `dashboards.go` is the landed improve-dashboards' file (its cut law `b4a617ca`), not C2's unstarted wave: NVG lands first in the ruled order and C2 rebases (its design 9 records the habit) |
| NVG-L (the list) | `web/src/components/runs/TestRunGroupedList.vue` (the muted class, the link), `web/src/views/TestRunsView.vue` (`leafFilter`'s no-value OR), `web/tests/testRunsGroupedLevels.spec.ts` | C2's DB2-G names `TestRunGroupedList.vue` and `testRunsGroupedLevels.spec.ts` (with `groupDims.ts`, `TorGroupByPicker.vue`, `TorGroupLevels.vue`): NVG-L lands first; C2 rebases and its `groupValueStatus` anatomy (R6.4) wraps NVG-L's label law. C1's UDL-F owns `components/filter/**` and is left whole: the picker gains NOTHING here (a dimension picker lists dimensions, not values). C3's zones (the popover, the report, milestones, settings, nav) are disjoint |
| NVG-B (the board) | `web/src/lib/dashboardCharts.ts` (the label steps, the muted mark), `web/tests/dashboardGrouping.spec.ts`, `web/tests/dashboardChartLabels.spec.ts` | C2's DB2-C names `dashboardCharts.ts` (the scheme-keyed fills, R3/Q5) and `WidgetRenderer.vue`/`DashboardRuntime.vue`: NVG-B lands first and touches only the label steps and the muted neutral; C2 rebases. No `WidgetRenderer.vue` or `DashboardRuntime.vue` edit is planned; if one proves needed it waits for C2's tree |
| NVG-D (docs) | the DESIGN.md "Grouping in levels" bullet and the STYLEGUIDE's grouped-list heading passage, by named block | C2's DB2-D owns other named passages of the same files; one owner per passage, NVG-D's blocks land first |

One owner at a time (AGENTS.md rule 3). Untouched by name: `components/filter/**`,
`TorGroupByPicker.vue`, `TorGroupLevels.vue`, `groupDims.ts`, `WidgetRenderer.vue`,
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
- [The label-level link gap] → recorded (L9): a label kind is not filter-addressable on
  testruns today; the group still renders and expands (the leaf fetch needs no filter
  grammar for its own rows: it reuses the grouping's join path). A future change may add
  the label predicate; not here.

## 10. Not in this change

The results-tree `group_by` (a different engine; untouched). The facets. The export
surfaces (they read the same wire and keep today's values verbatim). The group-by picker
and the presets (a dimension picker lists dimensions, not values). A "no value" filter
preset in the query builder. The report wave's donut and trend fills (improve-dashboards-
2's deferred items). Label-kind filter addressability (the L9 gap, named above).
