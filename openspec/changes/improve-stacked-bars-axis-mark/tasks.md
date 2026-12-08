# Tasks: improve-stacked-bars-axis-mark

Lane law (AGENTS.md): every command through the devtool (`dev build`, `dev check`; `dev lint`
ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web &&
pnpm run test <spec files> --maxWorkers=2`; the devtool's `dev test` is Go's and runs no vitest).
The implementer never commits; the master lands by strict pathspec and re-checks the committed
tree. Code by symbol; test mechanics are the implementer's (A4). Two zones (design 9). The change
follows the archived `improve-dashboards-2`; no other order.

## 1. The mark in the builders (`web/src/lib/dashboardCharts.ts`)

- [ ] 1.1 A label's status word, beside `pathStatus`: the value at the verdict level among the label's own parts (the LEVEL KEY decides), null without a verdict level, null when the path's own parts carry the reserved key (the mute first, `pathNoValue`), and null for a value the status vocabulary does not carry (design 3, design 4).
- [ ] 1.2 The mark's hue, beside `statusColor`: the status TEXT token of the scheme the chart renders in, read through `chartVar` as `noValueColor` reads the muted token (`--color-status-<word>-text`, unstable `--tor-status-unstable-text`, `no-results` unknown's), the scheme's status text hex the fallback; its comment carries design 2's law (a fill is an area, a dot is a mark) (design 2).
- [ ] 1.3 `PlotModel` carries each axis label's status word the way it carries `muted`: `countsModel` fills it for level 1 from the RAW level-1 values and the grouping's first key; `bucketLeaves` fills it per leaf from the leaf's own parts and per band from the band's key, taking the grouping's level keys as `leafColors` and `leveledPieOption` take `groupBy` today (`groupedTrendOption`, `groupedQualityOption` and the grouped pie's horizontal-bars branch hand them in).
- [ ] 1.4 `categoryAxisBlock` composes the mark before the word on the leaf axis, vertical and horizontal: a drawn shape (a rich fragment with its own box and background, no glyph — the `nameRich` precedent on the same block), the model's strings and the tooltip's data left bare, the neighbour law, the mute (`mutedLeafColor`) and the run render (`run.formatter`, `run.rich`) untouched (a run trend carries no status word).
- [ ] 1.5 `bandAxisBlock` composes the mark before the band word at the band's centre leaf, both orientations, the word's weight and colors as they are; `leafLabelExtent` reads the leaf block as built (design 7).
- [ ] 1.6 THE SLOT (design 7): the label's block stays as wide as it was (the mark is the first token and yields first), so the overlap law hides no label that printed before and a word loses at most the mark's width.
- [ ] 1.7 `bucketTable`: the compact second line answers its parts with each part's own level's status word (`groupValueStatus(keys[i], part)` over the levels above the last), beside the joined `cellSub` string or in place of it — the implementer's call; the cell's title keeps the whole path (design 5).
- [ ] 1.8 `tvScale.ts`: the walk scales the mark's box with the `fontSize` it scales (design 7).
- [ ] 1.9 Nothing else: `pieLegend`, `leveledPieOption`, `pieOption`, `plotTooltip`, every series', slice's and swatch's color, `statusColor` and the palette values untouched (design 6).

## 2. The table's second line (`web/src/components/dashboards/WidgetRenderer.vue`)

- [ ] 2.1 `.wcell-sub` prints its parts in order joined `›`: a verdict level's part preceded by the house's status dot (`.tor-status-dot` in the verdict's class, `aria-hidden`), every word muted as the line is; the standing `td.novalue` and the key cell's own `TorStatusLabel` as they are (design 5).

## 3. The pins (design 10) and the mutants

- [ ] 3.1 Pins 1 to 4 in `web/tests/dashboardCharts.spec.ts`: a new describe at the file's end, by option data and index.
- [ ] 3.2 Pin 5 in `web/tests/dashboardChartForms.spec.ts`, beside pins 22 and 23 (the model and the mounted renderer).
- [ ] 3.3 Pin 7 in `web/tests/dashboardGroupedAxisRender.spec.ts`: the counts bar joins the grouped render in the SSR harness, at the flat, 45, 90 and compact widths.
- [ ] 3.4 Pin 6 in `web/tests/dashboardPieLegend.spec.ts`, as the engine draws it.
- [ ] 3.5 Pin 8 across the builders that label no verdict level.
- [ ] 3.6 The mutants, logged (A9): design 10's "Red" list, each restored, green.

## 4. Docs

- [ ] 4.1 `DESIGN.md`, the dashboards' grouping bullet: the label law (a verdict level's label wears its status dot in every form that labels it; the pieces keep the ramp; the dot is the status text token, never a chart fill; the text stays the bare word) (design 1, 2, 7).
- [ ] 4.2 `web/STYLEGUIDE.md`, the status anatomy's paragraph (R6.4): the canvas mark (the token, the drawn shape, the sites) and the second line's dot; the no value group head's "Never a status dot" sentence stands and gains nothing.
- [ ] 4.3 `docs-site/docs/guides/dashboards.md`: one sentence in the Group by paragraph (a verdict level's labels carry their status dot).
- [ ] 4.4 `web/src/styles/statusPalette.ts`: the header's one sentence (the label's dot is the one chart-side reader of the text map; marks never) — a comment, no value.

## 5. The gates

- [ ] 5.1 The unit slice by file, green whole: `tests/dashboardCharts.spec.ts`, `tests/dashboardChartForms.spec.ts`, `tests/dashboardGroupedAxisRender.spec.ts`, `tests/dashboardPieLegend.spec.ts`, `tests/dashboardChartLabels.spec.ts`, `tests/chartForms.spec.ts`, and every other spec that reads the changed module.
- [ ] 5.2 `dev build` and `dev check` (the lane gate) green.
- [ ] 5.3 The web gates: `bash scripts/token-lint.sh`; the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`).
- [ ] 5.4 `openspec validate improve-stacked-bars-axis-mark --strict` green.
- [ ] 5.5 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [ ] 5.6 `./devtool typos` green.
- [ ] 5.7 `just check-design-zones` green (every touched path already sits in its zone: `components/dashboards/**`, `lib/dashboardCharts.ts`).
- [ ] 5.8 The sheets for the UI review (design 11), both themes, with the owner's shot's before pair.
- [ ] 5.9 The `board` cells of `web/tests/visual/keyViews.vis.ts` re-taken once on this change's tree (`just visual update`), the pair read with 5.8.
- [ ] 5.10 `dev lint`, once, at the end.

## 6. The landing (the master's)

- [ ] 6.1 The reviews at the pipeline law's tiers: the spec at opus (two rounds, A5), the code at sonnet with the UI review at opus in parallel (A10); a fix-first verdict gets its fix round.
- [ ] 6.2 The committed-tree check with the web gates of 5.3 beside the change's own slice.
- [ ] 6.3 The ledger line (A12), ten lines that link the records.
- [ ] 6.4 Archive the change.
