# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed (opus) BEFORE
implementation; a fresh-context code review follows the last
implementation task. THE REVIEW TIERS: the spec opus; the code sonnet
(product code); the UI opus, in parallel with the code review on one commit
(A10). THE FALLBACK OF 2026-12-07: this spec is a GLM lane's FALLBACK draft
while Claude's window is closed (until 10:00); opus re-confirms it (A6)
before task 1 opens, and the owner's word on the (now RULED) list (design 12)
is folded first. Every task names its ZONE (design 9) and its ORACLE
(design 10's pins; design 11's sheets). Implementers never commit; the
master lands by strict pathspec and re-checks the committed tree. Commands
go through the devtool (`just dev ...`); focused runs only (`dev test <Focus>
<pkg>`); `dev lint` ONCE, at the end; the whole suites and the battery in the
quiet window the master names. Evidence logs carry the machine's load on
their first line and live under `$HOME/.tmp-ci/` with the prefix `idb2-`.

## 0. The spec review, the owner's word and the zone map (zone DB2-D)

- [x] 0.1 THE OPUS SPEC REVIEW (A5, two rounds) re-confirms this FALLBACK
      draft: design 1 (zen and TV), 2 (the strip), 3 (the form trigger, the
      marks row), 4 (the fills and their proof), 5 (the outlier guard), 6
      (grouping), 7 (tiles and pages), the zones and the pins. ORACLE: the
      review record; `openspec validate improve-dashboards-2 --strict`
      valid; the vocabulary gate (the forbidden word in the change: 0); no
      em dash in any title; `dev typos` at its recorded count.
- [x] 0.2 THE OWNER'S WORD on design 12 (Q3 to Q7, DSH-2): DONE: the owner ruled "yes" on every question (2026-12-07), folded
      into the design and the proposal; no fallback stands. ORACLE: the ledger line; design 12 emptied or carrying the
      owner's wording verbatim.
- [x] 0.3 The zone map: append the `DB2-C`, `DB2-Z`, `DB2-G`, `DB2-V` and
      `DB2-D` buckets of design 9 to
      `openspec/changes/archive/2026-11-24-add-design-system/zones.md`,
      naming the two borrowed files of DB2-C. ORACLE: `just check-design-zones`
      green and `--wave DB2-C,DB2-G` and `--wave DB2-Z,DB2-V` name no
      shared file.

## 1. Wave 1: the charts (zone DB2-C; beside 2, file-disjoint)

- [x] 1.1 `web/src/styles/statusPalette.ts` (BORROWED): `CHART_STATUS_PALETTE`
      becomes `Record<Scheme, StatusPalette>` with design 4's values and its
      provenance comment (the 2026-11-22 ruling re-opened, the owner's
      word pending). `web/tests/statusContrast.spec.ts` (BORROWED): the
      scheme-invariant pin becomes the four laws (L-A to L-D), measured on
      each scheme's card read from brand.css. ORACLE: pins 12, 13, 14.
- [x] 1.2 `web/src/lib/dashboardCharts.ts`: `statusColor(status, scheme)`
      reads the scheme's map from the context every builder already takes;
      every status legend's swatch 12 by 12 (`renderPlot`, `pieLegend`, the
      grouped pie and counts bar). ORACLE: pins 15, 16.
- [x] 1.3 `web/src/lib/dashboardCharts.ts`: `neighbourLabels` gains the
      outlier guard (one title set aside when the rest's prefix exceeds 12
      and they are two or more; two outliers keep every title);
      `leafLabels` runs it per band. ORACLE: pins 17, 18.
- [x] 1.4 `web/src/components/dashboards/WidgetRenderer.vue`: the form
      trigger visible at rest at every tier with `title` equal to its label
      (the `...` menu's reveal kept); the marks in one wrapper that takes
      its own row under 480px inline size (the tile a named container);
      `kpiDisplay` in `dashboardCharts.ts` prints the count through
      `toLocaleString()` and the line "Latest run · <relTime>" with
      `absTime` in `title`; on the solo surface (`DashboardRuntime`'s
      `solo`) the renderer prints no title row (the page bar names the
      widget, task 4.1). ORACLE: pins 1, 24, 25, 26's unit half.
- [x] 1.5 `web/src/lib/dashboardCharts.ts`: `bucketTable`'s compact key
      carries the parent line when the last level's value repeats; a
      verdict level's cell prints through the status anatomy (the dot and
      the word) using `groupValueStatus` (task 2.3 lands first).
      ORACLE: pins 22, 23.
- [x] 1.6 `web/src/components/dashboards/zenPillReserve.ts` (new): the
      reserve composable of design 1 (R1.4): the pill's box plus its right
      inset, 0 at 640 and below and with no pill. ORACLE: pin 11's unit
      half; the pill's chapter names the `.tor-zen-pill` hook.

## 2. Wave 1: grouping (zone DB2-G)

- [x] 2.1 `web/src/lib/groupDims.ts`: the built-in dimensions read "Verdict",
      "Lifecycle", "Run ref" (sentence case); `dimLabel` unchanged
      otherwise. ORACLE: pin 19.
- [x] 2.2 `web/src/components/filter/TorGroupByPicker.vue`: a row prints its
      name, its key only for a registry field, its kind; `placement` is
      `bottom-start`. `TorGroupLevels.vue` reads the name through
      `dimLabel` as before. ORACLE: pins 20, 21.
- [x] 2.3 `web/src/lib/groupDims.ts`: `groupValueStatus(levelKey, value)`
      (the palette word for a verdict level's value, null otherwise). A
      five-line pure function: it lands BEFORE task 1.5 runs (the master's
      dispatch order). ORACLE: pin 22's unit half.
- [x] 2.4 `web/src/components/runs/TestRunGroupedList.vue`: a verdict level's
      group head prints the status anatomy at both sites (the wide `.gid`
      cell and the compact row): `groupValueStatus(props.levels[node.depth],
      node.value)` to `TorStatusLabel`, `nodeLabel` keeping the word;
      `web/tests/testRunsGroupedLevels.spec.ts` (new). ORACLE: pin 29.

## 3. Wave 2: zen, TV and the strip (zone DB2-Z)

- [x] 3.1 `web/src/components/dashboards/DashboardTabs.vue`: the More count
      is the hidden count or none (wide, narrow, compact); one entry per
      board in `moreSections` and the sheet; at compact on a board the
      active chip leads and the others follow as far as the row fits beside
      More (the chip row measured as the wide strip is). ORACLE: pins 2 to
      6.
- [x] 3.2 `DashboardTabs.vue`: in zen (not TV) the tablist only (the right
      cluster and the active tab's ⋯ absent; More only while tabs are
      hidden). `web/src/views/DashboardsShell.vue`: under `tv=1` no strip.
      ORACLE: pins 7, 8.
- [x] 3.3 `web/src/components/dashboards/BoardBareHeader.vue`: no Exit; the
      name yields where the strip names the active board; the pill's
      reserve at the bar's end above 640. `web/src/views/DashboardBoardView.vue`:
      hands the strip's presence to the bar (the name once), drops the
      `exit` wiring. ORACLE: pins 9, 10, 11.

## 4. Wave 2: the pages (zone DB2-V)

- [x] 4.1 `web/src/components/dashboards/BoardWidgetView.vue`: the title
      once (the bar's; the card's title yields on the solo surface through
      `DashboardRuntime`'s `solo`), the "‹ <board name>" link to
      `?focus=<wid>` when the page is the top document. ORACLE: pin 26.
- [x] 4.2 `DashboardsManage.vue`: the root's cap goes, the empty picker takes
      the frame; `DashboardsLanding.vue` and `DashboardTemplatePicker.vue`: the
      `plus` glyph (the landing's `.empty` cap stays). ORACLE: pin 27.
- [x] 4.3 `web/src/components/dashboards/DashboardGridEditor.vue`: the
      preview cells render no title row. ORACLE: pin 28.

## 5. Wave 3: the docs (zone DB2-D)

- [x] 5.1 `DESIGN.md`: the dashboards section (the More law: the hidden
      count, one entry per board, the active chip at 390; zen and TV: the
      tabs only, the pill's reserve, TV without the strip; the form trigger
      visible at rest; the marks row; the label law's outlier guard; the
      KPI line); Color semantics: a NEW chart-status paragraph (the ruling
      of 2026-11-22 lived in code alone): the scheme-keyed record and its
      four laws, with the owner's word and date; the dashboards bullet
      "status hues stay the chart status palette" reads "the scheme's chart
      status palette". ORACLE: `dev docs`.
- [x] 5.2 `web/STYLEGUIDE.md`: the chart form switch and the grouping
      levels patterns (the trigger at rest, the picker under its trigger,
      sentence-case names); `web/styleguide/TorZenPill.md`: the
      `.tor-zen-pill` hook a zen surface may reserve; `TorFilterBar.md`: the
      picker's placement. ORACLE: `dev docs`.
- [x] 5.3 `docs-site/docs/guides/dashboards.md`: TV mode (no strip), the
      More trigger's count, the widget page's way back, the KPI line. The
      zone map's buckets (task 0.3) re-read. ORACLE: `dev docs`.

## 6. The evidence, the reviews, the landing

- [x] 6.1 The visual baselines: re-take the board's `keyViews` sheets (the
      board, zen, TV at 1440 light and dark) once, on this change's tree;
      the styleguide's form-switch and grouping sections if their fixtures
      moved. THE TWO REPORT CELLS (`report-light`, `report-dark`, re-taken
      in the same pass), their causes named: (a) the seed stamp's
      wall-clock (Dec 06 → Dec 07; a time-dependent cell the masks do not
      cover, older than this change); (b) C3's nav badge (the Defects
      badge lost its ring glyph at 2b5bb950) — (a) and (b) were already
      red on the BASE tree, the baselines dating from before the change
      (git-log proof); (c) this change's scheme-keyed fills and 12px
      legend on the Run-overview trend through the shared
      `verdictTrendOption` (design 4's Consumers, the Q5 ruling) — the
      only cause of the three this change owns. ORACLE: the new baselines
      reviewed by eye in the UI review; the pairs read (the palette's
      change only).
- [x] 6.2 THE EVIDENCE (rule 8): the sheets of design 11 at the three tiers
      of the visual verification (glm-5.3-flash did-it-render, sonnet the
      component states, opus the surface audit), both themes, 1440 and 390,
      localStorage cleared; the palette's proof printed by the gate. ORACLE:
      the report with screenshot evidence; a lane without screenshots is
      not done.
- [x] 6.2a O3's pin in both builders (`web/tests/dashboardCharts.spec.ts`) and the donut sheet in both themes (`1f693887`, `97adf392`); the delta's ADDED "A verdict-grouped pie wears the status law" (re-titled "A verdict-grouped chart wears the status law" by fix round 4's O3-B, the law covering the counts bar's and the pie's horizontal bars: pins 34 to 37, design 2, 4 and 7; fix round 5, the spot check's F-SPOT-1 and F-SPOT-2: the mark routes by its verdict level's OWN value in every form, the two-ring donut's every ring included, a status entry solid: pin 38, design 4; fix round 6, the previous lane's R-1: the no value mute by the no-value level's own part at any depth, in every form that mutes — the requirement gains the law's sentence and its three-level scenario: pin 39, design 4).
- [x] 6.3 THE REVIEWS (A10, in parallel on one commit): the code review
      (sonnet; product code) and the UI review (opus); one fix round answers
      both (A7: the same implementer). ORACLE: two verdicts; the fix round
      closed.
- [x] 6.4 THE LANDING: the master lands by strict pathspec, re-checks the
      committed tree in the quiet window (`dev check`, the whole suites
      once, `dev lint` once), archives the change; the Deferred items
      return BLOCKED with the owner's words (the report wave). ORACLE: the
      ledger entry; `dev check` green on the committed tree.
