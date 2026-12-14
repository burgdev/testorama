# Design: fix-no-value-groups-floor-and-legend

A fix-forward on the landed `add-no-value-groups` (`ecb97408`), answering the opus UI
review of the landed tree (`_work/briefs/ui-review-add-no-value-groups.landed-opus.md`):
F5 (P1), F6 and F7 (P2). Register: product UI. Basis: the owner's words, verbatim, "Fix
the gaps and do all the final changes needed .."; the owner's rulings (the group muted,
last, never a status colour, with its true count; the 44px floors); base.css's floor law
("every interactive target reaches the 44px floor"; "A surface with roomy standalone
buttons opts into min-height: 44px under its OWN coarse rule"; "Sweeps ... must read the
HIT area"); `web/STYLEGUIDE.md` "A11y floors"; L30 (the list rows are `TorListRow`). No
design-system L-law covers hit areas (L1 to L38, `web/tests/designLaw/laws.ts`): the
floor is base.css's law, pinned by `coarseFloor.vis.ts` (fix-a11y-floors-and-popovers,
P16).

## 1. The findings, by symbol

- **F5.** `TestRunGroupedList.vue`'s coarse block sets `min-width: 44px` on
  `.ghead-toggle` and `.gnarrow` and leaves the height to `.tor-hit::before` (`inset:
  calc(50% - 22px) 0`, base.css). In the compact row both sit in TorListRow's title
  part, `.tor-list-row-title` (`overflow: hidden`, 26px tall around a 26px toggle): the
  clipping ancestor cuts the pseudo to 26. The NVG cell of `coarseFloor.vis.ts` reads
  `hitOf`, the pseudo's COMPUTED inset: 44. The clip changes nothing it reads.
- **F6.** `pieLegend` emits `{ name }` entries, no per-entry `textStyle`; `pieTooltip`
  prints the heading in the tooltip model's one text colour.
- **F7.** The flat branch of `leveledPieOption` names slices `valueLabel(b.key)`; the
  two-ring branch keys `bandOf`, the inner ring's sum and the legend by the band's
  LABEL. ECharts matches legend entries to slices by NAME: two "no value" collide.

## 2. The behaviour

- **L1, the floor by the control's own box.** Under a coarse pointer the head's toggle
  and link reach at least 44 by 44, both tiers (the block is tier-agnostic, as its
  `min-width` half was). `.tor-hit` stays (its pseudo is now the box).
- **L2, the measure.** A hit area is where `elementFromPoint` resolves to the control:
  walked out from the centre, then tapped at the edges.
- **L3, the legend text.** The reserved entry's text is the muted token, by raw key.
- **L4, the pie's tooltip.** A slice whose RAW path carries the reserved key at any
  level reads in the muted token. Marks are unchanged.
- **L5, the identity by the raw key.** A slice's name (the legend's key, the toggle's,
  the tooltip's fallback) is its raw key; the label prints through `valueLabel`.

## 3. Decisions

- **D1, `min-height: 44px` in the existing coarse block, not un-clipping the title
  part.** base.css names this path for standalone buttons. Rejected: a surface rule
  turning `.tor-list-row-title`'s clip off (it fights the primitive's ellipsis contract
  and leaves the hit to paint order: "a later sibling wins the overlap"). The
  consequence is named: the compact head's first line is 44px under a coarse pointer
  and the wide cell's head row grows to host the button; fine pointers do not move; both controls' hover paint (the touch feedback after a tap, sticky on touch) covers the 44 by 44 box, not the control's compact height.
- **D2, the NVG cell measures; `hitOf` stays for the P16 cell (queued:
  `fix-coarse-floor-probe-taps`).** For BOTH controls and one valued head's toggle: the
  `hitBox` sweep of `ds-runs-floors.e2e.ts` (from the centre, 1px each way while the
  point resolves inside) at least 44 by 44; a real tap 1px inside the toggle's top edge
  expands the group; a real tap 1px inside the link's bottom edge narrows the list.
  The probe's proof, run once and logged: on the landed tree the new cell is RED (44
  by 26) where the old reading was green.
- **D3, the legend entry's own `textStyle`.** `pieLegend(names)` takes raw keys:
  `formatter: (name) => valueLabel(name)`; the entry whose name is `NO_VALUE_KEY`
  carries `textStyle: { color: noValueColor() }`. The empty key is the only one that
  mutes, by construction: a genuine value can never be it (one group for missing and
  empty, the landed D1). ECharts reads a plain legend's `''` entry as a line break
  (`LegendView`; only `ScrollableLegendView` sets `newlineDisabled`): the pie legend
  stays `type: 'scroll'`, pinned (P2).
- **D4, the slice's own tooltip model.** The reserved data item carries `tooltip:
  { textStyle: { color: noValueColor() } }`. Receipt (the vendored 6.1.0):
  `_showSeriesItemTooltip` builds its model by `buildTooltipModel([data.getItemModel(
  dataIndex), ...])`, layered so the item's option wins and the chart's `formatter` and
  `renderMode` stay. The slice's whole tooltip reads muted (heading and count), as the
  axis labels mute whole (`mutedLeafColor`). The item's `noValue` flag is set where the
  raw path includes the reserved key: the flat `b.key`, the band (`b.noValue`), a leaf
  (`p.includes(NO_VALUE_KEY)`).
- **D5, the counts plot's heading: BLOCKED, with receipts.** `renderPlot` with a
  `measure` keeps `trigger: 'axis'`, richText. `_showAxisTooltip` takes
  `buildTooltipModel([e.tooltipOption], global)`, a series' option at most: one text
  colour for every category. A formatter string can name only the styles
  `markupStyleCreator` registered, and 6.1.0's marker is a DOT style
  (`getTooltipMarker`: `width`, `height`, `borderRadius`, `backgroundColor`; an empty
  fragment), not a text fill. THE MASTER'S RULING (2026-12-07): the reserved
  category's marker dot takes the muted neutral in the counts bar and the horizontal
  bars; it ALREADY does: the dot's `backgroundColor` is the item's visual fill
  (`getDataParams`), which `leafColors` and `countsModel`'s `bandColors` mute. Pinned
  by the existing mark pins (mutant: `leafColors` returns the series colour) and seen
  in the opus UI re-check's pixels; no code changes; only the heading's TEXT colour is
  BLOCKED. Rejected: an item trigger (it drops the stacked form's
  column list and the axis pointer) and HTML tooltips (the richText ruling: names are
  data). Deferred, BLOCKED, the owner's words carried.
- **D6, the identity by the raw key, end to end.** Flat: `pieOption`'s slices are
  named `b.key` (`{ name, value, itemStyle, noValue? }`). Two rings: `bucketLeaves`
  gives each `PlotBand` a `key` (its raw level-1 value); the inner slice is
  `name: b.key`, its value the sum over `ordered.slice(b.from, b.to)` (bucketLeaves'
  own raw grouping, so a bucket without `parts` never falls into the reserved band),
  and a leaf's band index is the band whose range holds it (`bandOf` retires); an outer
  leaf is `name: b.key` (the raw path), `band` and `leaf` kept as labels for the
  tooltip; the legend is `pieLegend(bands.map((b) => b.key))`.
  `pieTooltip`'s fallback heading becomes `valueLabel(p.name ?? '')`. `verdictPieOption`
  is untouched (status names carry no reserved key).
- **D7, the recorded difference (THE MASTER'S RULING, 2026-12-07).** The pie and the
  ring follow the flat path's identity (the landed D9's flat leg, whose axis already
  prints two "no value" labels told apart by tone and the reserved one's last place):
  two entries, told apart by name and key. The stacked counts bars keep D9's
  documented label-keyed merge, so the bars and the donut of one widget differ on this
  edge: named, not reconciled here. A follow-up opens only if a real value reading "no
  value" is ever seen in one widget's two forms.

## 4. Pins, and the mutants that must red them

| # | The pin | Red |
|---|---|---|
| P1 | The visual cell (NVF-T): the no value head's toggle and link and one VALUED head's toggle (the same coarse block serves every head), each `hitBox` at least 44 by 44 at 390 coarse; the two edge taps act | `min-height: 44px` removed: the walk stops at 13 (44 by 26) on every head, the edge taps miss the control (they land on the head row) |
| P2 | Unit: the grouped pie's legend: `type` is `'scroll'`; the reserved entry's `textStyle.color` is the muted token, the valued entry's absent; `formatter('')` reads "no value" | the `textStyle` dropped; `type: 'plain'` (the `''` entry becomes a line break) |
| P3 | Unit: the reserved item carries its `tooltip.textStyle.color` (flat, the ring's inner slice, a leaf of the reserved band, a leaf whose deeper level is reserved); a valued slice's does not; the formatter's fallback heads "no value" for the name `''` | the item `tooltip` dropped; the `valueLabel` fallback dropped (an empty heading) |
| P4 | Unit: `alpha` (3), the literal `no value` (2), the reserved `''` (7): three distinct slice names and three legend entries, two printing "no value", only the reserved muted; two rings: a literal band beside the reserved band, two inner slices summing 2 and 7; a leveled answer whose one bucket carries no `parts` (its key split) sums into its own band, the reserved band's sum unchanged | the names keyed by label (they merge); the sum keyed by label (the sums double); the sum read off `parts?.[0] ?? ''` (the parts-less bucket lands in the reserved band) |
| P5 | The probe's proof (D2), once: the new cell red on the landed tree | the `hitOf` reading restored (green on the defective tree) |

## 5. Zones, and the landing order

| Zone | Files | Against C2 (`improve-dashboards-2`, in flight in `~/.tmp-ci/idb2-clone`) |
|---|---|---|
| NVF-L | `web/src/components/runs/TestRunGroupedList.vue`: the coarse block alone | DB2-G's `644f1962` edits the label anatomy (`.gval-status`, `valueStatus`) and duplicates the coarse-floor comment directly ABOVE the block; the rule lines are untouched (its tree still reads `min-width: 44px` alone) |
| NVF-B | `web/src/lib/dashboardCharts.ts`: `pieLegend`, `pieTooltip`, `pieOption`, `leveledPieOption`, `bucketLeaves` | DB2-C's `d726dfee` touches `legendBlock`, `renderPlot`'s legend lines, `pieLegend`'s ONE return line (`LEGEND_MARK`), the trend and quality stacks, `verdictPieOption`, `categorical`, the table: none of `plotTooltip`, `pieTooltip`, `pieOption`, `bucketLeaves`, `leveledPieOption` |
| NVF-T | `web/tests/visual/coarseFloor.vis.ts` (the NVG cell), `web/tests/dashboardCharts.spec.ts` (the no value block) | C2 touches neither (it edits `dashboardChartLabels.spec.ts` and `testRunsGroupedLevels.spec.ts`) |
| NVF-S | `.agents/skills/lane-worker/SKILL.md`, `.agents/skills/lane-ui-reviewer/SKILL.md`: one line each, inside the existing sections | none; LANDED with the spec at `b99f9a1a`: the lane does not edit them |

Untouched by name: `components/ui/**` (TorListRow), `styles/base.css`, `web/STYLEGUIDE.md`,
`DESIGN.md`, `WidgetRenderer.vue`, `verdictPieOption`, `countsModel`, `plotTooltip`.

**THE LANDING ORDER.** This fix-forward lands FIRST if C2 has not landed (C2's code is
in flight in its clone; none of it is on this branch): C2 then rebases onto two one-spot
conflicts, (1) `pieLegend`'s return line, both edits kept (the 12px `LEGEND_MARK`, the
muted entry's `textStyle`, the `formatter`), and (2) the coarse-floor comment, which
C2's commit duplicates above the block this change rewrites (a comment: a
verbatim-trivial fold, A8, the duplicate dropped at C2's landing). If C2 lands first,
this change re-cuts on C2's `pieLegend` line and its comment. Every other hunk is
disjoint (C2's design's zone rows and its commits' hunks, read).

## 6. Risks / Trade-offs

- [The head rows grow under a coarse pointer] → the floor's price (D1); fine unchanged.
- [Two legend entries reading "no value"; the bars merge them] → recorded (D7).
- [The counts plot's heading stays unmuted] → BLOCKED with its lifting paths (D5).
- [A two-ring leaf's mark keeps its band shade] → the mark law is untouched; its
  tooltip mutes (L4); a mark-law reading is its own change.

## 7. The visual verification (testorama-design's tiers)

glm-5.3-flash: did it render, the list at 390 in both themes. sonnet: the compact head
at 390 coarse and the wide cell at 1440 fine (unchanged). opus, on the landed tree, the
review's own method: `elementFromPoint` at 390, the legend and tooltip pixels on the
board's pie and ring and the counts bar's marker dot (D5), the review's literal "no
value" seed beside the reserved group.
