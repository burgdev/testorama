# Add the no value group to the property and label groupings

## Why

THE OWNER'S RULING (2026-12-07, the master's and opus's recommendation asked, the owner's
answer "yes"). Opus's words, verbatim: "yes, runs without a property value should form a
'no value' group for properties and labels alike: today 31 of the demo's 43 testruns
silently drop out of every PLATFORM grouping (the totals miss the board's summary figure);
the product already says 'no value' in the grouped list and the filter (`=isnull=`); the
shape: a missing and an empty value one group, shown last and muted". Its own change, with
the owner's words, as opus ruled.

THE DEFECT. `runGroupsCore` (`internal/query/service.go`) is the ONE grouping engine the
Test runs list and the dashboards' grouped widgets share (`testRunGroups` and
`runGroupBuckets` in `internal/query/dashboards.go`). Per level it builds a CTE (a run
property over `testrun_properties`; a registry label kind over the labels join) and INNER
JOINs it: `JOIN g<i> ON g<i>.testrun_id = l.id`. A testrun without the level's value makes
no CTE row and silently drops out of every group. On the demo, 31 of the 43 testruns carry
no `PLATFORM`; the review's words (recorded in the fix-grouped-cte-join archive): "the 30
runs without the dimension vanish from every grouping that works". Every property or label
grouping's counts therefore sum far below the filtered set's total, and a board's grouped
buckets miss the summary figure its own KPI states.

The review deliberately deferred this (fix-grouped-cte-join, archived 2026-12-06: design
Non-Goals "A `no value` group for runs without a property value (a LEFT JOIN) — the
owner's ruling"; design Open Questions "a `no value` group is a ruling yet to be made").
The landed spec pins today's inner-join law "so that change cannot slip in unnoticed" and
promises the change "edits the table's rows on purpose, in its own change, with the
owner's words". This change IS that ruling.

## What Changes

- **Ruling 1 — the no value group.** A testrun without a value at a run-property level or
  a registry-label level joins a visible "no value" group at that level, on both surfaces
  (the Test runs list, the dashboards' grouped widgets). A missing value and a stored
  empty value are ONE group. The group rides the wire as the reserved key (the empty
  string, what the list's `nodeLabel` already renders as "no value"), sorts LAST among its
  level's siblings, and renders muted (the muted text token; status is never colour
  alone).
- **Ruling 2 — the counting law moves only the valueless.** The laws for valued runs are
  unchanged: a column level counts every run; a property level the runs carrying it; a
  label level the runs whose latest results carry a value. What changes: the runs WITHOUT
  a value no longer vanish; they sit in the level's no value group, so every grouping's
  group counts now sum to the filtered set's total (the totals' honesty).
- **Ruling 3 — the column levels never gain the group.** `verdict`, `lifecycle`,
  `external_ref` and every other builtin column keep today's behaviour; every run carries
  a verdict. Where a column's value is empty today (`external_ref`), the existing empty
  group gains the presentation law (last, muted) and nothing else.
- **Ruling 4 — the group head's filter.** The no value head on the Test runs list carries
  the click-through the query language already speaks: `(key=='',key=isnull=true)` (the OR
  of the empty compare and the key-absent `=isnull=`, the B3-02 ruling's spelling). The
  leaf fetch of an expanded no value group uses the same predicate, so the header's count
  reconciles with the rows shown (the grouped list tells whole truths). Label levels carry
  no link: a label kind is not filter-addressable on testruns (the filter picker's law);
  the limitation is recorded, not worked around.
- **No wire shape change.** No migration, no new column, no new endpoint or parameter, no
  OpenAPI document change, no server-ops or storage capability change: the reserved key is
  the empty string on the existing `value`/`parts` fields.

## Impact

- **Specs**: `api-query` (MODIFIED "The order of the grouping levels changes no count" —
  the valueless move into the group; ADDED "The no value group"), `web-ui-shell` (ADDED
  "The no value group on the Test runs list"), `web-ui-dashboards` (ADDED "The no value
  bucket on the board"). No `server-ops`, no `storage` delta: no migration, no column, no
  config (stated per the change law).
- **Code** (by symbol): `runGroupsCore`, `nodeLabel`, `leafFilter`, `runGroupBuckets`,
  the chart builders' label steps in `web/src/lib/dashboardCharts.ts`; their specs.
- **Parity note (hard rule 6)**: Allure's tree has no such group — the vendored report
  never faces the question (it has no cross-run property grouping; its tree is per-test).
  The muted last group is a deliberate difference, recorded as a RULING with the why in
  the design, not silent drift.
- **Review tiers**: spec review opus (before any implementation), code review sonnet, UI
  review opus (the UI is affected).
