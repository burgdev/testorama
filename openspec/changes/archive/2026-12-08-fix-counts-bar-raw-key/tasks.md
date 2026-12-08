# Tasks: fix-counts-bar-raw-key

Lane law (AGENTS.md): every command through the devtool (`dev build`, `dev check`; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test tests/dashboardCharts.spec.ts --maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is Go's `testf` and runs no vitest). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Two zones (design 7); no in-flight change touches them. THE ORDER IS RED FIRST: the pin's three new legs (Z2) are written and run RED on the tree before Z1 changes — the printed keys in place is the one tree on which they red — and their counts recorded; then Z1; then green; then the mutants. The spec review at opus rules design 4's departure (the series' raw name against the record's printed name) BEFORE any implementation.

## 1. Z2: the pins, red first (`web/tests/dashboardCharts.spec.ts`)

- [x] 1.1 The R3 pin's stacked legs (its comment "The stacked model keys its cells by the printed label, so a genuine 'no value' and the reserved band share one category there" and its `xAxis.data` of two columns for three buckets) are rewritten to the truth of design 5: three columns, the genuine first and unmuted, the reserved last and muted, the counts apart; the axis-mark pin 1's legend leg ("the legend names no data of its own") is rewritten — the counts plot's legend names its raw `data` now — and its series-name leg (`['new', 'live']`) stays green under the one-part key. Nine more standing legs read a stacked series' name as its printed label and were rewritten (design 3): fix round 5's F-SPOT-1 and level-KEY legs and fix round 6's R-1 and own-part legs, each in both themes, through a test-local print (`seriesPrint`, the tables byte-identical), and axis-mark pin 4's reserved one-part name, to the raw key.
- [x] 1.2 P1, first order (design 5): `PLATFORM,verdict` with the genuine `no value · failed` (1), `linux · passed` (4) and the reserved ` · failed` (9); three columns printing `['no value', 'linux', 'no value']`; the genuine column's mark in its hue (the verdict's status hue under `PLATFORM,verdict`) and its label unmuted, the reserved's mark the muted neutral and its label muted; the cells 1 and 9; in `horizontal-bars` the same three; in `light` and `dark`.
- [x] 1.3 P2, middle order (design 5): `lifecycle,env` with the genuine `new · no value` (1) beside the reserved `new · ` (4); two series printing the same label, the genuine's colour its ramp hue, the reserved's the muted neutral; the values 1 and 4; two distinct `id`s; two legend entries (the `data` the two one-part keys `no value` and `''`, both printing "no value"; the reserved entry's swatch the muted neutral); the same two in `horizontal-bars`; in `light` and `dark`.
- [x] 1.4 P3, the flat triple: today's leg kept whole (one level: genuine 5, `linux` 4, reserved 6; the genuine unmuted at its index, the reserved muted at its).
- [x] 1.5 P4, the legend and the heading, on two groupings (design 5; the series are the DEEPER path, so two same-printing series need the reserved key below level 1): the legend leg, the finding's own middle order `lifecycle,label.suite,verdict` (the genuine `['new', 'no value', 'failed']` 1, the reserved `['new', '', 'failed']` 4) — the bars option's legend `data` carries the two raw names, its `formatter` prints both "no value · failed", the reserved entry's series colour the muted neutral; the heading leg, `label.suite,verdict` (the reserved column) — `xAxis.data` reads "no value" there, never `''`, and the tooltip `formatter`, fed an axis-trigger param whose `axisValueLabel` is that datum, heads with "no value"; the forced-legend leg, under `display: { legend: 'show' }` with ONE deeper path (`lifecycle,env,owner`, the one bucket `['new', 'prod', 'alice']`) — the forced legend's `data` is the raw name and its `formatter` prints "prod · alice"; the flat counts bar's forced legend prints "test runs" as today.
- [x] 1.6 The RED run on the tree before section 2, per leg and per theme, the counts recorded in the handoff (P3 green there).

## 2. Z1: the raw key (`web/src/lib/dashboardCharts.ts`)

- [x] 2.1 `countsModel` (design 3): the columns' identity is the raw level-1 value (the reserved `''` and a genuine "no value" two columns), the printed label beside it as the display (the axis data and the leaf labels PRINTED, duplicates kept); the series' identity is the raw deeper path (the parts joined by `\u0000` — design 3's ruled shape: reversible, a one-part path keyed as the part itself; `parts2` beside it as today); the cells keyed by the raw column key and the raw series key; the mute and the mark by the raw value as `bandMuted` and `leafStatus` read it today; the engine's order kept.
- [x] 2.2 One print helper (design 3): it splits the key back into its parts by `\u0000` (a one-part key is its part), prints `valueLabel` per part, joined by the house's ` · `, shared by the model's readers; its doc states the law and its why (the identity is the raw key; a reader meets the printed label alone).
- [x] 2.3 The series' engine name is its raw key (design 4): `PlotSeries.name` the raw key (so `renderPlot`'s `id: seriesId(s.name)` is distinct for two series that print alike); the counts plot's bars legend's natural block gains `data` of the raw names and a `formatter` printing through the helper (`pieLegend`'s shape), and at one series under `display.legend === 'show'` the same in the block `renderPlot` composes where `legendBlock`'s forced `show` would return the bare fallback (`legendBlock` itself untouched); `plotTooltip`'s series line prints `p.seriesName` through the helper; the `PlotSeries` doc says the name is the raw key and who prints it.
- [x] 2.4 Nothing else: `bucketLeaves`, `leveledPieOption`, `pieLegend`, `seriesId`, `legendBlock`, `mutedLeafColor`, `categoryAxisBlock`, `WidgetRenderer.vue`, the tokens and the journeys untouched; the flat counts bar, the run trend and the metric line render as today (their names never carry the reserved key: the print is a no-op).
- [x] 2.5 The GREEN run: the whole spec file green.

## 3. The mutants, logged (A9; design 5)

- [x] 3.1 The printed key back at the column key — P1 red (one column of 10, unmuted), P4's heading leg green.
- [x] 3.2 The printed key back at the series key — P2 red (one series of 5, unmuted in the ramp hue).
- [x] 3.3 A raw axis data — P4's heading leg red (the heading empty), P1's `xAxis.data` leg red (the printed labels would still read through `leafLabels` — the defect hiding from the axis).
- [x] 3.4 A printed series name with a raw `id` (the record's half) — P4's legend leg red (one entry), P2's `id` leg green.
- [x] 3.5 Each restored, green; the tree before the fix — P1, P2 and P4 red, P3 green (the red-first runs of 1.6).
- [x] 3.6 The bare fallback back (the forced legend at one series) — P4's forced-legend leg red (the text `prod\u0000alice`).

## 4. The gates

- [x] 4.1 The unit slice by file, the by-hand form above: `tests/dashboardCharts.spec.ts` green whole, and `tests/dashboardChartForms.spec.ts` and `tests/dashboardPieLegend.spec.ts` green beside it (the model's and the legend's readers).
- [x] 4.2 `dev build` and `dev check` (the lane gate) green.
- [x] 4.3 `openspec validate fix-counts-bar-raw-key --strict` green.
- [x] 4.4 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [x] 4.5 `./devtool typos` green (the recorded count).
- [x] 4.6 The web gates at the landing, named for the master's committed-tree check: `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`); this change's web surfaces: `lib/dashboardCharts.ts` and `tests/dashboardCharts.spec.ts`.
- [x] 4.7 `dev lint`, once, at the end.

## 5. The handoff and the landing (the master's)

- [x] 5.1 The handoff names the web surfaces (4.6), the red-first counts (1.6), the mutants (section 3) and the re-shot cells' paths (the genuine-value run seeded after a clean seed, first and middle order, bars and horizontal bars, both themes) beside the finding's own shots, the opus UI review's evidence (rule 8).
- [x] 5.2 The spec review rules design 4 first (the series' raw name against the record's printed name and the legend's one entry); a fix round answers a fix-first; the code (GLM, by mutation) and UI (opus, the re-shot cells) reviews in parallel (A10).
- [x] 5.3 The MODIFIED blocks re-verified byte-exact against the main specs as the landing finds them (cut at `e040ccaf`; the changes: one sentence and one scenario in each, nothing else).
- [x] 5.4 The ledger line (A12): F-OP-5 of `ui-confirmation-improve-dashboards-2.opus.md` closed by this change's commit; the `fix-counts-bar-raw-key` queue entry retired.
- [x] 5.5 Archive the change.
