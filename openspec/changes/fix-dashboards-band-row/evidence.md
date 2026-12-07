# Evidence: the reproduction (fix-dashboards-band-row)

The diagnosis's reproduction on the demo (`http://127.0.0.1:8670`, the
build that carries `b4a617ca`; GETs and the board's own widget-data READ
batch only, every other non-GET request aborted and logged; a fresh
context per cell, light theme, reduced motion, localStorage cleared). The
script is transient (`$HOME/.tmp-ci/band-spec/evidence.mjs`, the
`.parity/` class); this log is the record. The chart is read through the
page's own ECharts instance (vue-echarts exposes `chart`; the prod bundle
exposes no module), from the zrender display list: every text element's
rect under its transform, in canvas pixels. The x-axis rows are the
texts at or below the grid's bottom edge; the BAND words are the bold
ones (weight 600, the band axis' own style), the leaves the rest.

```
demo examples-huge: dsh_3b51659b0037fa0d6bd741c4afaf9981 "Last test runs" (doc.groupBy=null)
the wire at ?group_by=verdict,PLATFORM (window limit 10): ONE band, "failed", three leaves
  {"key":"failed · darwin","parts":["failed","darwin"],"testRuns":4,"total":16000}
  {"key":"failed · linux","parts":["failed","linux"],"testRuns":4,"total":16000}
  {"key":"failed · windows","parts":["failed","windows"],"testRuns":4,"total":16000}

## A-1, ?group_by=verdict,PLATFORM, 1440x900  (canvas 1170x318; grid bottom 298; plot 268px; xAxis[0] offset 0 rotate 0 width 120 fontSize 12; xAxis[1] position bottom offset 0)
bands:  failed[x 595.5..628 y 306..318]
leaves: darwin[x 226.5..263 y 306..318] linux[x 598.5..625 y 306..318] windows[x 954.5..1003 y 306..318]
OVERLAPS 1: "failed" [x 595.5..628, y 306..318] over "linux" [x 598.5..625, y 306..318]

## A-1, ?group_by=verdict,PLATFORM, 390x844  (canvas 364x294; grid bottom 274; plot 244px)
bands:  failed[x 193.2..225 y 282..294]
leaves: darwin[x 93.3..129 y 282..294] linux[x 196.2..222 y 282..294] windows[x 283.1..331 y 282..294]
OVERLAPS 1: "failed" [x 193.2..225, y 282..294] over "linux" [x 196.2..222, y 282..294]

## A-1, ?group_by=PLATFORM,external_ref, 1440x900  (canvas 1170x318; grid bottom 221.6; plot 191.6px; xAxis[0] rotate 45 width 120)
bands:  darwin[x 173..212 y 229.6..241.6] linux[x 547.8..576 y 229.6..241.6] windows[x 906.2..956 y 229.6..241.6]
leaves: twelve references, y 225.4..315.9 (20261203204444-r1, 20261203205034-r3, ... huge-audit-202611...)
OVERLAPS 6: "darwin" over 20261203205034-r3 and 20261203205440-r4; "linux" over 20261203210316-r7 and 20261210542-r8; "windows" over huge-4000-202612... (two)

## the live simulation: the band axis offset on the page's own chart instance (setOption, no server write)
plot heights BEFORE: 1440 flat 268, 390 flat 244, 1440 rotated 191.6
flat tier, offset = margin 8 + line height 12 = 20
  1440: grid bottom 298 -> 278 (plot 248); leaves y 286..298; band y 306..318; OVERLAPS 0; gap 8px; off-canvas none
  390:  grid bottom 274 -> 254 (plot 224); leaves y 262..274; band y 282..294; OVERLAPS 0; gap 8px; off-canvas none
rotated tier (45 degrees), offset = margin 8 + (cap 120 + line 12) x sin45 = 101
  1440: grid bottom 221.6 -> 197 (plot 167); leaves to y 291.3; bands y 306..318; OVERLAPS 0; gap 14.7px
the same cell, the 90-degree measure (offset 128)
  1440: grid bottom 221.6 -> 170 (plot 140); leaves to y 264.3; bands y 306..318; OVERLAPS 0; gap 41.7px

## A-2, the + picker at ?group_by=verdict,PLATFORM (1440)
before: ?group_by=verdict,PLATFORM; chips ["verdict","PLATFORM"]
the row: "No grouping / One flat list, no groups"  class="tgp-row tor-ring-inset active picked"
after the click: ?group_by=verdict,PLATFORM; chips ["verdict","PLATFORM"]; the None chip renders: 0

non-GET requests the pages attempted: 3 (POST /api/v1/projects/examples-huge/dashboards/data, the read batch); everything else aborted
```

Read by eye (`a1-verdict-PLATFORM-1440.png`, `-390.png`,
`a1-PLATFORM-ref-1440.png`; the simulation's `sim-flat-offset20.png`,
`sim-rot45-offset101.png`): BEFORE, "failed" in bold prints over
"linux", the middle leaf unreadable, at both flat cells; under the
rotated references each band word sits on its neighbours' labels. AFTER
the offset, the band words stand in their own row under the leaves, bold,
centred over their bands, the plot shorter by the row, no bar narrower.

## Item 3 (the master's full web check on the landed tree 7884e948)

```
FAIL  web/tests/glyphLaw.spec.ts > glyphLaw 2 — no entity drift (the four audited literals) > no file names an audited entity literal as an icon value outside glyphs.ts/TorIcon.vue
src/components/dashboards/WidgetRenderer.vue: 'charts' as an icon value — read ENTITY_GLYPH (or pick a non-entity glyph)
```

298 files and 4410 tests green, this one red. The site:
`WidgetRenderer.vue`, the chart-form trigger's `<TorIcon name="charts">`
(the design's "the registered `charts` glyph"). The registry read:
Allure's `lineCharts*` family (3.22.1) holds the bar-chart square
(`charts`, `ENTITY_GLYPH.dashboards`) and the timeline alone; the
registered chart-family glyphs owned by no entity are `pie` (Lucide
`ChartPie`, rendered nowhere) and `activity` (Lucide's pulse, unrendered;
the app's "Activity" tab reads on that word). The ruling: `pie`.

CORRECTED by the spec review (R1): the "rendered nowhere" reading was a
literal grep's. `WidgetPalette.vue`'s `TYPE_ICON` maps
`'verdict-pie': 'pie'` and `'metric-line': 'activity'` and renders each
through `:name="TYPE_ICON[t.type]"` (16 px, the builder's "+ Add widget"
list; seen: `review/g-palette-1440.png`), a binding the law's patterns
do not read either. No registered chart-family glyph is free of a
concept. The ruling of the fix round: ONE name registered,
`chart-form` to Lucide's `ChartNoAxesCombined` (exported by the pinned
`lucide-vue-next` 0.552.0: `dist/esm/icons/chart-no-axes-combined.js`).
