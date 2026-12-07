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


## The fix, measured (the lane, 2026-12-07; its own builds, never the shared demo)

Two builds of one clone under `$HOME/.tmp-ci/fix-dashboards-band-row`, each served on its
own port against one read-only copy of the demo DB (sqlite's backup API): the tip
`90d8d0da` on :8696 (the spec at `f77f556a` is its ancestor; only the ledger differs), the
fix `4398056d` on :8697. A fresh context per cell, localStorage cleared, reduced motion,
the theme through the system preference; GETs and the board's own widget-data read batch
only (17 and 21 non-GET attempts over the two phases, all that batch; everything else
aborted). The reader is this
file's own (the chart's display list through vue-echarts' `chart`); the scripts, the logs
and the PNGs are transient under `$HOME/.tmp-ci/band-row-logs/` (the `.parity/` class):
`evidence/{before,after}/{evidence.log,facts.json,*.png}`, `evidence/pairs/*.png`.

```
## A-1 AFTER, the offsets as built (the BEFORE column is the table above, re-read identically)
cell                                  plot before → after   leaf row        band row      the gap   overlaps
verdict › PLATFORM, 1440, offset 20   268 → 248             y 286..298      y 306..318     8         1 → 0
verdict › PLATFORM, 390,  offset 20   244 → 224             y 262..274      y 282..294     8         1 → 0
PLATFORM › run ref, 1440, offset 101  191.6 → 167            to y 291.3      y 306..318     14.7      6 → 0
(dark: the same numbers to the pixel; off-canvas: none; the band row ends at the canvas bottom, as the leaf row did before)

## A-2 AFTER, the + picker at ?group_by=verdict,PLATFORM (1440 and 390, light and dark)
the row: "No grouping / One flat list, no groups"  class="tgp-row tor-ring-inset active"   (BEFORE: "... active picked")
gallery: recent-0 "verdict › PLATFORM" picked=true; builtin "by verdict" picked=false   (BEFORE: false, false)
after the click: no group_by in the URL; chips []; "Group by: None"; the None chip renders: 1; Reset: 0   (BEFORE: unchanged)

## G AFTER, the trigger (1440 hovered, 390 at rest; light and dark)
"Chart form: Stacked bars", box 34x24, opacity 1 at hover
  icon 1: Lucide chart-no-axes-combined, 14x14, stroke-width 2.571 on the 24 grid (1.5px absolute)
          d = M12 16v5 | M16 14v7 | M20 10v11 | m22 3-8.646 8.646… | M4 18v3 | M8 14v7
          (BEFORE: the Allure island, 14x14, d = M8 13v4m8-6v6M12 7v10m-4 4h11l2-2V5l-2-2H5L3 5v14l2 2z: the `charts` square)
  icon 2: Allure's chevron, 12x12, non-scaling stroke (unchanged)

## The pins' own SSR readings (dashboardGroupedAxisRender.spec.ts, ECharts 6.1.0, no canvas: zrender's fallback metrics)
FLAT 800x300  offset 20:  grid bottom 260 (plot 230); leaves y 268..280; bands y 288..300; gap 8
R45  1300x318 offset 101: grid bottom 197 (plot 167); leaves y 200.8..292.1; bands y 306..318; gap 13.9
R90  800x318  offset 128: grid bottom 170 (plot 140); leaves y 178..295.1;  bands y 306..318; gap 10.9
```

Read by eye (`evidence/pairs/a1-flat-1440.png`, `a1-flat-390.png`, `a1-rot45-1440.png`,
`a2-picker.png`, `a2-after.png`, `g-trigger.png`, `g-widget.png` — BEFORE beside AFTER, the
axis strip at 3x under each chart cell): the band words bold on their own row under the
leaves, one label margin below, centred over their bands; the rule between bands
unchanged; the plot shorter by the row and no bar narrower; the picker's row unpicked at
two levels and the Recent row of the active grouping picked; the trigger's glyph the
combined chart at 14 px, legible (its bars and its line), in the same box and reveal.

**The mechanism, one correction of reading (for the record; the fix's path is as design 1
says).** ECharts 6.1.0's grid contains its axis labels by default even with
`containLabel: false`: `coord/cartesian/Grid.js`'s `resize` takes the `outerBounds`
branch and `prepareOuterBounds` defaults `outerBoundsContain` to `'all'`. So the design's
third mutant ("the containment dropped for a fixed `grid.bottom` of one row") is reached
only by `containLabel: false` AND `outerBoundsMode: 'none'`; with the flag alone the
labels still laid out inside the canvas and P1 stayed green
(`mutants/A1-M3a-containment-flag-only-green.log`). With the containment truly dropped,
P1 (3) reds: `"failed" ends inside the chart: expected 320 to be less than or equal to
300.01`. The fix itself keeps `containLabel: true` (the `layOutGridByOuterBounds(…,
'axisLabel', …)` path, exactly the containment design 1 reads).
