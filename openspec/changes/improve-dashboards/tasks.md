# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed (opus) BEFORE
implementation; a fresh-context code review follows the last
implementation task. THE REVIEW TIERS: the spec opus; the code sonnet
(product code, no security path); the UI opus, in parallel with the code
review on one commit (A10). THE FALLBACK OF 2026-12-06: this spec's review
is a GLM lane's FALLBACK VERDICT while the Claude window is closed (until
13:50); opus confirms it later (A6). Every task names its ZONE (design 7)
and its ORACLE (design 8's pins; design 9's sheets). Implementers never
commit; the master lands by strict pathspec and re-checks the committed
tree. Commands go through the devtool (`just dev ...`); focused runs only
(`dev test <Focus> <pkg>`); `dev lint` ONCE, at the end; the whole suites
and the battery in the quiet window the master names. Evidence logs carry
the machine's load on their first line and live under `$HOME/.tmp-ci/`
with the prefix `idb-`.

## 0. The spec review and the zone map (zone DASH-D)

- [x] 0.1 THE OPUS SPEC REVIEW (A5, two rounds; both under the fallback
      profile): rules on design 1 (levels, no chip drag, Recent),
      design 2 (the probe and its parity, the expand's bound and dwell),
      design 3 (the forms per axis, the trigger without new glyphs, the
      account store), design 4 (R4.1 to R4.4), the zones (the SHARED code
      files, docs and baselines, design 7) and the pins. ORACLE: the review
      record; `openspec validate improve-dashboards --strict` valid (the validator
      reads each requirement's FIRST line for its SHALL); the vocabulary gate (the
      forbidden word in the change: 0); `dev typos` at its recorded count.
- [x] 0.2 The zone map: append the `DASH-S`, `DASH-C`, `DASH-G`, `DASH-L`
      and `DASH-D` buckets of design 7 to
      `openspec/changes/archive/2026-11-24-add-design-system/zones.md`.
      ORACLE: `just check-design-zones` green and `--wave
      DASH-S,DASH-C,DASH-G,DASH-L,DASH-D` names no shared file.

## 1. Wave 1: the server and the chart foundations (zones DASH-S, DASH-C)

- [x] 1.1 (DASH-S) `internal/ingest/verdict.go`: `ResolvedSinceFailsBatch`
      probes each project of the page for a resolved defect after the
      oldest finish and answers zero without reading `test_results`;
      otherwise it drives from those defects' occurrences and case links.
      Measure before and after on the fixture copy and record both
      (design 2's budget: the expand's server call under 90 ms on the
      quiet box). ORACLE: pins 13, 14.
- [x] 1.2 (DASH-S) `internal/query/dashboards.go`: buckets carry `parts`; under
      two or more levels the bucket limit counts whole level-1 bands (design 1);
      the document's `groupBy` is validated (at most 128 chars, no leading
      `_`, at most three levels). `internal/server/openapi.go`: the three
      fields and the corrected `top` line; `api/openapi-v1.json` regenerated
      (`just openapi`; shared with fix-triage-followups, which lands first:
      DASH-S regenerates it on the rebased tree). ORACLE: pin 10; a 400 on a
      fourth level and on a leading underscore.
- [x] 1.3 (DASH-C) `web/src/api/types.ts`: `ChartForm`,
      `WidgetDisplay.form`, `DashboardDoc.groupBy`, `CountBucket.parts`.
      `web/src/lib/prefs/registry.ts`: `chart_forms` and `grouping_recent`
      (account, `projectMap`). ORACLE: pin 5; the prefs storage law and
      registry specs green.
- [x] 1.4 (DASH-C) `web/src/lib/chartForms.ts` (new): `formsFor(family,
      axis)` and `resolveForm(preference, document, family, axis)` with the
      family defaults. ORACLE: pins 1, 4.
- [x] 1.5 (DASH-C) `web/src/lib/dashboardCharts.ts`: every form of design
      3's table (the line forms and their symbols, steps, area, 100%,
      horizontal bars, the donut, the table, the two-tier category axis
      under levels); every run-trend form keeps `widgetRunLinks`. ORACLE:
      pins 2, 3, 10; the trend-links spec green.
- [x] 1.6 (DASH-C) `web/src/lib/echartsCore.ts`: `UniversalTransition`
      joins `REGISTERED` with stable series ids; `web/tests/echartsCore.spec.ts`
      pins the new frozen set. ORACLE: pin 21.
- [x] 1.7 (DASH-C) `web/src/components/dashboards/WidgetRenderer.vue`: the
      form trigger (the `charts` glyph, `TorPopover` `kind="menu"`, text
      rows, roving focus) where `menuEnabled()` is true, the "your view"
      mark, the autosaving switch, and the helper Reset calls to clear one
      board's forms. `web/src/components/dashboards/WidgetConfigPanel.vue`:
      the author's Form select. ORACLE: design 9's sheets (each family in
      each form, the menu by keyboard, the mark); pins 4, 6.
- [x] 1.8 (DASH-C) Design 4 in the charts: `useViewport()` hoisted to
      setup (R4.1); Auto labels by the common prefix and suffix (R4.2);
      `kpiDisplay` reads `absTime` (R4.3). ORACLE: pins 16, 17, 18.

## 2. Wave 2: grouping in levels (zone DASH-G)

- [x] 2.1 (DASH-G) `web/src/components/filter/TorGroupByPicker.vue`: the
      `mode` prop; the Recent section (five, most recent first) fed by
      `web/src/composables/useGroupingRecent.ts` (new). ORACLE: the Recent
      scenario of the dashboards delta.
- [x] 2.2 (DASH-G) `web/src/lib/groupDims.ts`: level parsing and
      serialising, dedupe by move. `web/src/components/filter/TorGroupLevels.vue`
      (new): the chips, the add and remove buttons, Alt+Left/Right, the
      quick chips from 1024 up. ORACLE: pins 7, 15.
- [x] 2.3 (DASH-G) `web/src/lib/dashboardFilters.ts`: `defaultSelection`
      reads `doc.groupBy`; an empty `?group_by=` is a deviation. ORACLE:
      pin 8.
- [x] 2.4 (DASH-G, SHARED with fix-web-followups) `web/src/components/dashboards/DashboardFilterBar.vue`:
      `TorGroupLevels` in the quick slot; Reset clears the board's forms;
      the mark names every level. B2 lands first: this task opens after that
      landing and rebases. Only by the master's call at dispatch may it open
      before, and then it carries B2's `.chip.pinned` colour line
      (VERBATIM-TRIVIAL, A8). ORACLE: pin 6; design 9's level sheets.
- [x] 2.5 (DASH-G) `web/src/components/dashboards/DashboardSettingsPanel.vue`:
      the Default grouping row. `web/src/views/DashboardsLanding.vue`: the
      landing replace carries the query and the hash. ORACLE: pin 9.

## 3. Wave 3: the lists (zone DASH-L)

- [x] 3.1 (DASH-L, SHARED with fix-web-followups) `web/src/views/TestRunsView.vue`:
      the grouping control moves into the `TorFilterBar` quick slot; `top`
      is sent only from the URL; multi-key groups nest; a leaf's fetch
      composes every ancestor predicate; the expand renders 10 rows and
      walks on; the prefetch (120 ms dwell, one in flight). B2 lands first:
      this task opens after that landing and rebases. Only by the master's
      call at dispatch may it open before, and then it carries B2's
      `.live-pill.paused` colour line (VERBATIM-TRIVIAL, A8). ORACLE: pins
      11, 12, 19.
- [x] 3.2 (DASH-L) `web/src/components/runs/TestRunGroupedList.vue`: the
      nested headers, the totals on one line, "Show n more", the hover and
      focus prefetch events. ORACLE: pins 12, 20; design 9's grouped sheet.

## 4. Wave 4: docs (zone DASH-D)

- [x] 4.1 `DESIGN.md` (the dashboards section: the forms per axis, the
      level chips, the label law, the as-of grammar); `web/STYLEGUIDE.md`
      (TorGroupLevels, the chart form switch); `docs-site/docs/guides/dashboards.md`
      (group in levels, switch a chart's form, what persists where).
      ORACLE: `dev docs build` green.

## 5. The gates, the reviews, the landing

- [x] 5.1 Each wave: `just dev build`, `just dev check`, and the focused
      `just dev test <Focus> <pkg>` runs its tasks name; the logs under
      `$HOME/.tmp-ci/idb-*`.
- [x] 5.2 VISUAL VERIFICATION (the testorama-design process): design 9's
      sheets as before and after pairs, both themes, 1440 and 390,
      localStorage cleared; sonnet reads the component states, opus the
      surface audit; `dev visual` after an intended visual change.
- [x] 5.3 THE CODE REVIEW (sonnet, fresh context) and THE UI REVIEW (opus)
      in parallel on one commit (A10); a fix-first verdict gets one fix
      round answering both; the risky mutants of design 8 run on the
      shared caches (A9).
- [x] 5.4 `dev lint` ONCE, at the end; `dev typos`; the vocabulary gate;
      the whole suites and the battery in the quiet window the master
      names.
- [x] 5.5 The landing by strict pathspec and the committed-tree check
      (a train if other changes are ready, A15).
- [x] 5.6 Hand the proposal's Deferred list (design 10 points at it) to
      the master as the full UI review's seed (the owner's "afterwards"):
      recorded there, built by that review's changes, not here.
