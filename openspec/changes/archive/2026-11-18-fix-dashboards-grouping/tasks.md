# Tasks

- [x] 1. The openspec change: the owner's reports verbatim, the
      reproduced break named (B1 nothing follows, B2 label dims
      silently empty, B3 no marks), the spec deltas
- [x] 2. RED tests: the board grouping actually grouping (a trend
      board re-buckets, marks appear, kpi honest), a favorite applies
      in one click, a hidden label/property vanishes from both
      pickers while a URL referencing it still works — all red first
      (web/tests/dashboardGrouping.spec.ts 5 failing reds on arrival,
      groupingPresets + propertyHiding specs written red; Go
      grouping_test.go red on the shipped TrendPoint answer)
- [x] 3. THE GROUPING FIX (web): composeWidgetQuery re-points trend /
      quality-stack / pie (runs-source) via GROUPABLE_RUN_WIDGETS, the
      marks extend, the grouped-mode chart builders (trend per-group
      points, quality sums, pie of buckets, isGroupedWidgetData
      routing)
- [x] 4. THE GROUPING FIX (server): widgetTrend / widgetLatestRun /
      widgetCountsBar runs path ride the ONE shared runGroupsCore
      engine (grouped bucket answers); the label.<kind> group-key
      resolution through the labels join shared by the runs list
      group_by and the widget paths (B2 dead on both surfaces)
- [x] 5. GROUPING FAVORITES + TEMPLATES: the grouping_presets store
      (migration 00047), the CRUD routes + auth-table + openapi
      entries, the picker gallery (Favorites + Templates + built-ins
      from the live registries), starring from the popover, one-click
      apply on testruns + dashboards
- [x] 6. THE HIDE FLAGS: property_keys.hidden (migration 00047,
      preserved by scans by construction — the ON CONFLICT clauses
      never list it, pinned by test), the visibility PUT route,
      PropertyTypeRegistry hide controls (property keys + label
      kinds; hidden kinds now stay listed and manageable),
      loadFieldRegistries + pickerGroups/groupDims filtering hidden
      property keys, the suggest key feed excluding hidden keys,
      graceful saved-URL behavior pinned by test
- [x] 7. Gates: vitest (dashboard/grouping/settings specs + reds —
      2289/2290, the 1 failure a proven pre-existing main regression,
      see the report), eslint touched clean, go build/vet/gofmt + the
      touched suites green, the live demo verification captured
      (.lane-screenshots/01–05 + the API pins in the lane report;
      evidence under `_work/shots/`, untracked since fix-repo-layout)
