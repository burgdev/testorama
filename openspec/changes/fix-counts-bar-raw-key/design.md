# Design: fix-counts-bar-raw-key

A fix-forward on C2 (`improve-dashboards-2`): the counts bar's stacked forms
merge a genuine value that literally reads "no value" with the reserved no
value group, because `countsModel` keys its columns, series and cells by the
PRINTED label. The design settles four things: what the defect IS (sections 1
and 2, measured and read in the code), the fix (section 3), the two facts of
the vendored engine that MOVE the record's fix and are laid before the spec
review (section 4), and the pins, the spec blocks and the zones (sections 5
to 8). The tree: `e040ccaf`, the branch `crk-spec` in the lane's own clone
`~/.tmp-ci/crk-spec`, the worktree read-only; no install, no build, no test
ran in this lane (a spec-only sitting). The engine read is the vendored
`echarts` 6.1.0 under the master's `web/node_modules`.

## 1. The defect as measured

F-OP-5's own numbers (opus, `~/.tmp-ci/idb2-opus4-shots/`, a clean seed and
then one failed run whose `label.suite` reads "no value"):

| Order            | What renders                                                   | The reading                                      |
| ---------------- | -------------------------------------------------------------- | ------------------------------------------------ |
| Middle (`label.suite` at level 2) | one 5-run red "no value · failed" block: 1 genuine + 4 reserved | the counts SUMMED; the 4 reserved runs UNMUTED   |
| Middle, pixels   | Bars muted fell from 24,168 to 7,864                           | the live band's 2 reserved failed runs paint red |
| First (`label.suite` at level 1)  | one "no value" column of 10: 1 genuine + 9 reserved | wholly unmuted; muted 0, against 7,026 clean     |
| The leaf path, the donut, the trend | the genuine "no value · failed" red, the reserved row (4) muted | APART, as the law says                           |

The genuine mark itself is right (unmuted, in its hue); what is wrong is the
reserved group's mark beside it, and the count. Present at the merge base
`838f4fe5` (before C2); made VISIBLE by C2's fix round 6, whose law mutes the
no value group at any depth — before it, the merged mark was red in both legs
and nothing on the board said two groups were one.

## 2. The defect in the code

`countsModel` (`web/src/lib/dashboardCharts.ts`), the stacked branch (a
grouping of two or more levels, `bucketLeaves` answering `bands`):

- **The columns.** `const c = valueLabel(rawC)`; `if (!level1.includes(c))`
  pushes the PRINTED `c` and, beside it, `raw1.push(rawC)`. A reserved `''`
  and a genuine `"no value"` both print "no value": the second is never
  pushed, and `raw1` keeps the FIRST appearance's raw value alone.
- **The series.** `const s = p.slice(1).map(valueLabel).join(' · ')`;
  `if (!names.includes(s))` pushes the printed `s` and, beside it,
  `parts2.push(p.slice(1))`. The same collapse, one level deeper.
- **The cells.** `cells.set(`${c}\u0000${s}`, ...)` sums every bucket of the
  merged key: 1 + 9 = 10, 1 + 4 = 5.
- **The consequence.** `bandMuted = raw1.map((r) => pathNoValue([r]))` and
  the series' `pathNoValue(parts2[i])` read the first appearance's raw path:
  with the genuine bucket first (the server orders the reserved group last),
  the merged column and the merged series are UNMUTED and take the genuine's
  hue. With the reserved first, the genuine's runs would mute. Either way one
  mark stands for two groups.

What keeps them apart today, and why the fix copies none of it: the flat
path (`bucketLeaves` without levels) makes one category PER BUCKET
(`cats = buckets.map((b) => valueLabel(b.key))`), the banded leaf path one
leaf per bucket with `bands` keyed by the RAW level-1 value
(`order.includes(p[0])`), and the pie builders key every slice and legend
entry by the raw key (`pieLegend`: "Entries come in as RAW keys (the slice
identity, never a printed label): the formatter prints each through
valueLabel"). The stacked model alone DEDUPS over printed text, because one
column stands for many buckets and one series for many cells: it is the only
place that needs a key.

## 3. The fix: the identity raw, the print printed

THE RECORD'S FIX, verbatim: "Key `level1`, `names` and `cells` by the RAW
parts (for example `p.slice(1).join('\u0000')`), and keep the printed label as
the display name. Give each series a unique `id` from its raw key, so two
series that both print 'no value · failed' stay two series."

Read as three keys and one print:

- **The columns' identity is the raw level-1 value.** The model keeps, per
  column, its raw value (the key: `''` and `"no value"` are two) and its
  printed label beside it (`valueLabel`, duplicates kept): the axis DATA and
  the leaf labels are the printed labels (section 4 says why the axis data
  cannot go raw), the mute and the mark by the raw value, as `bandMuted` and
  `leafStatus` already read it. The order is the engine's (`ordered`): the
  genuine column where its first bucket stands, the reserved column last.
- **The series' identity is the raw deeper path.** A string no two different
  paths share (the parts joined by `\u0000`, the record's own key, RULED:
  reversible — the helper of the print bullet two below splits the key back into its parts
  to print each —, shared by no two paths a levelled answer carries (a bucket with no part past level 1 has the empty deeper path, the reserved one-part key: the change's one deferred edge), no value carrying the separator, and
  a ONE-PART path keyed as the part itself, so the standing pin that reads a
  one-level series' name as its bare value (axis-mark pin 1's `['new',
  'live']`) stays green as it is); `parts2` beside it as
  today. Two series `['no value', 'failed']` and `['', 'failed']` are two.
  Nine more standing legs than section 5 and the tasks count read a stacked
  series' name as its printed label and are rewritten: fix round 5's F-SPOT-1
  and level-KEY legs and fix round 6's R-1 and own-part legs (each in both
  themes; a multi-part name, read through a test-local print with their
  tables byte-identical) and axis-mark pin 4 (the reserved one-part name,
  rewritten to the raw key).
- **The cells are keyed by the raw column key and the raw series key.** The
  counts stay 1 and 9, 1 and 4.
- **The print is `valueLabel` per part, joined by the house's ` · `**, through
  one helper the model's readers share (the axis labels already print through
  `leafLabels`; the series' name in the legend and the tooltip is section 4's).

## 4. Two facts of the engine that move the record's fix

Laid before the spec review, since the brief says "the record's exact fix".

**FACT ONE — the legend removes a duplicate NAME.** `LegendModel._updateData`
(`echarts/lib/component/legend/LegendModel.js`): with no `legend.data`, the
entries are the series' names, and `if (legendNameMap.get(dataItem.name)) {
// remove legend name duplicate; return null }`. Two series printing "no value
· failed" are ONE legend entry, whatever their `id`s; its swatch is the first
series' colour; and the legend's toggle selects by NAME (`legendFilter`), so
the one entry hides BOTH marks. The record's "two legend entries with the same
text need a tell: the reserved entry is already muted by `legendBlock`, so this
is a check, not a change" cannot hold with a printed `name`: the check finds
one entry, and that entry is the merge again, one layer up. (The axis-mark
law's "the legend entries' names ... read the word alone" is the printed text's
law — the pie's legend already keys its entries by the raw key, `pieLegend`;
every printed text here is unchanged.) (Read on the code too: `legendBlock`
shows, hides or bounds the block; the counts bar's natural legend for the bars
carries no `data` and no per-entry style — the muted tell the record names is
the series' own colour in the swatch.)

**FACT TWO — the tooltip's heading is the scale's label, not the axis
label's.** `TooltipView` builds `axisValueLabel` through
`viewHelper.getValueLabel` (`component/axisPointer/viewHelper.js`):
`axis.scale.getLabel({ value })`, the category DATA at the ordinal, then the
axis pointer's own `label.formatter` if one is set — never `axisLabel.formatter`.
A raw `''` in the axis data would blank the reserved column's heading
(`noHeader: !trim(axisValueLabel)`); the axis labels would still print through
`leafLabels`, so the defect would hide from the axis and show in the tooltip.

**So the fix takes the pie's pattern, not the record's half of it.** THE
SERIES' ENGINE NAME IS ITS RAW KEY (and so its `id` through `seriesId`, with no
second field): the legend's two entries, the legend's toggle and the tooltip's
line all bind by name, and a raw name makes each of them tell the two groups
apart. Every print of a series' name goes through the helper of section 3: the
legend's `formatter` (`pieLegend`'s precedent, verbatim in shape) and
`plotTooltip`'s `${p.marker}${p.seriesName}: ${text}` line. THE AXIS DATA
STAYS PRINTED: two columns printing "no value" are two ordinals, because the
counts bar's series data is positional (numbers or `{ value }` items, never a
category name: `OrdinalMeta.parseAndCollect`'s name lookup is never called),
and the flat path's three categories are the standing proof. The alternative
— the record's printed `name` with a raw `id`, ONE legend entry, both marks
toggled together — is NOT taken; it is recorded here for the review to rule
back if it disagrees.

The cost: the COUNTS plot's bars legend (`opts.measure`) gains a `data` of the
series' raw names and a `formatter` — its natural block, and at one series the
block `renderPlot` composes where `legendBlock`'s forced `show` would return
the bare fallback (the pie's shape: `type: 'scroll'`, `data`, the `formatter`;
`legendBlock` itself untouched, so a plain legend never reads the reserved `''`
as a line break); `plotTooltip` prints `p.seriesName` through the helper. The
run trend's and the metric line's legends are untouched: their names are status
words and metric names.

## 5. The pins and their mutants

THE RECORD'S PIN, verbatim: "the genuine and the reserved group side by side
(first and middle order). The genuine mark is in its hue, the reserved one is
muted, there are two marks, and the counts are 1 and 9 rather than 10. The
mutant: the printed key back."

One pin in `web/tests/dashboardCharts.spec.ts`, beside the R3 pin whose
comment and stacked legs today ASSERT the merge ("The stacked model keys its
cells by the printed label, so a genuine 'no value' and the reserved band
share one category there"; `xAxis.data` of `['no value', 'linux']` for three
buckets): those legs are rewritten to the truth — with axis-mark pin 1's
  legend leg, pin 4's reserved name and the nine legs of C2's fix rounds 5 and
  6 that read a stacked series' name as its printed label (design 3) — and the
  new legs join them.
Four legs, each in both themes (`light`, `dark`), the scheme's
`CATEGORICAL_PALETTE` entries and the muted neutral read as the sibling pins
read them:

- **P1, first order** (`PLATFORM,verdict`; buckets: genuine `no value · failed`
  1, `linux · passed` 4, reserved ` · failed` 9): three columns printing
  `['no value', 'linux', 'no value']`; the genuine column's mark in its hue
  and its label unmuted; the reserved column's mark the muted neutral and its
  label muted; the cell values 1 and 9; in `horizontal-bars` the same three.
- **P2, middle order** (`lifecycle,env`; the genuine `new · no value` 1 beside
  the reserved `new · ` 4, the finding's own numbers): two series printing the
  same label; the genuine's colour its ramp hue, the reserved's the muted
  neutral; their values 1 and 4; two DISTINCT `id`s; two legend entries (the
  `data` the two one-part keys `no value` and `''`, both printing "no value";
  the reserved entry's swatch the muted neutral); in `horizontal-bars` the
  same two.
- **P3, the flat triple** (one level: genuine 5, `linux` 4, reserved 6): three
  categories, the genuine unmuted at its index and the reserved muted at its —
  today's leg, kept whole as the regression guard.
- **P4, the legend and the heading, on two groupings** (the series are the
  DEEPER path, so two same-printing series need the reserved key below level
  1). The legend leg, the finding's own middle order
  `lifecycle,label.suite,verdict` (the genuine `['new', 'no value', 'failed']`
  1, the reserved `['new', '', 'failed']` 4): the bars option's legend `data`
  carries the two raw names, its `formatter` prints both "no value · failed",
  the reserved entry's series colour the muted neutral. The heading leg,
  `label.suite,verdict` (the reserved column): `xAxis.data` reads "no value"
  there, never `''`, and the tooltip `formatter`, fed an axis-trigger param
  whose `axisValueLabel` is that datum, heads with "no value". Under
  `display: { legend: 'show' }` with ONE deeper path (`lifecycle,env,owner`,
  the one bucket `['new', 'prod', 'alice']`) the forced legend's `data` is the
  raw name and its `formatter` prints "prod · alice"; the flat counts bar's
  forced legend prints "test runs" as today.

THE MUTANTS (logged, A9): the printed key back at the column key — P1 red
(one column of 10, unmuted), P4's heading leg green; the printed key back at
the series key — P2 red (one series of 5, unmuted in the ramp hue); a raw axis data — P4's heading
leg red (the heading empty) and P1's `xAxis.data` leg red (the printed labels
would still read through `leafLabels` — the defect hiding from the axis); a
printed series name with a raw `id` (the record's half) — P4's legend leg red
(one entry) and P2's `id` leg green; the bare fallback back — P4's forced
legend leg red (the text `prod\u0000alice`); the tree before the fix — P1, P2
and P4 red, P3 green (the red-first run itself); each restored, green.

## 6. The spec blocks

Both MODIFIED blocks are cut from the main specs at `e040ccaf`, byte-exact,
never from an older copy; each changes ONE sentence and adds ONE scenario.

- **`design-system`, "A verdict-grouped chart wears the status law".** The
  carve-out parenthesis goes: "is a value (the stacked counts bars keeping the
  no value bucket law's label-keyed merge of the two, its recorded
  difference)" becomes "is a value in every form, the stacked counts bars
  included (its own column, its own series, its own count, beside the reserved
  group's)". The scenario "A literal 'no value' value and the reserved group
  are two columns and two series" states the law: the hue and the mute, the
  two apart in the engine's order, bars and horizontal bars, flat at one level
  and banded under levels, in either theme. The scenario "The no value group at
  any depth of three levels" stands as it reads (its last clause is the leaf
  path's, the trend's and the donut's genuine leg).
- **`web-ui-dashboards`, "The no value bucket on the board".** "The stacked
  counts bars SHALL keep their label-keyed merge of the two (a recorded
  difference between one widget's bars and donut)" becomes the raw-key law for
  the counts bar: columns, series and cells keyed by the raw level values, the
  printed label the display name alone; a genuine value's own column or
  series, unmuted, in its hue, with its own count, beside the reserved group's
  muted one, in the engine's order; two series that print the same label stay
  two series (distinct ids, two legend entries, the reserved one's swatch the
  muted neutral); the flat counts bar as today. The scenario "A literal 'no
  value' value and the reserved group are two columns and two series in the
  counts bar" states the counts (1 and 9, 1 and 4), the ids, the legend, the
  heading and the flat triple. The pie's own scenario ("... are two entries")
  stands untouched.

## 7. Zones, the order, the gates

- **Z1** `web/src/lib/dashboardCharts.ts`: `countsModel` (the three keys, the
  print helper); `renderPlot` (the COUNTS plot's bars legend: `data` and `formatter` — design 4's "The cost"); `plotTooltip` (the series line's print); the
  `PlotSeries` doc (the name is the raw key, printed by the readers).
  `bucketLeaves`, `leveledPieOption`, `pieLegend`, `seriesId`, `legendBlock`,
  `mutedLeafColor` and `categoryAxisBlock` untouched.
- **Z2** `web/tests/dashboardCharts.spec.ts`: the R3 pin's stacked legs
  rewritten; the four legs above.
- **The order is RED FIRST:** P1, P2 and P4 are written and run RED on the tree
  before Z1 changes (P3 green there, as today); then Z1; then green; then the
  mutants, each restored.
- **Gates (the lane-worker law):** the unit slice by file by hand
  (`cd web && pnpm run test tests/dashboardCharts.spec.ts --maxWorkers=2`);
  `dev build` and `dev check`; `openspec validate fix-counts-bar-raw-key
  --strict`; `bash scripts/check-vocabulary.sh`; `./devtool typos`; `dev lint`
  ONCE, at the end. The landing's web gates, named for the master
  (`token-lint.sh`, `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); this change's web surfaces: `lib/dashboardCharts.ts`
  and the one spec file.
- **The order among changes:** none; `openspec/changes/` holds the archive
  alone at `e040ccaf`.

## 8. The visual evidence, what is kept out, the reviews

- **Rule 8.** The opus UI review re-shoots the finding's own cells on the fixed
  build (the genuine-value run seeded after a clean seed, first and middle
  order, bars and horizontal bars, both themes; the finding's shots beside
  them: `genuine-r56-nvMiddle-1440-light.png`,
  `genuine-r56-nvFirst-bars-light.png`): two marks, the genuine in its hue,
  the reserved muted, 1 and 9 / 1 and 4, the legend's two entries. NO NEW
  `.vis.ts` CELL: the defect is in the option and the unit pin is the
  reproduction the repo keeps; the fixture is not the visual suite's. A ruling
  for the review: a cell can be added if it rules the pixels must be pinned in
  the tree.
- **Kept out, named:** the flat path, the leaf path, the pie and the donut
  (already apart; P3 guards the flat); the tooltip's heading colour (the
  recorded carve-out that STANDS: an axis-triggered rich text tooltip takes
  one text colour, BLOCKED on the charting library); a value containing the
  house's ` · ` separator (the buckets' joined `key` already carries that
  class; the raw key of section 3 is ruled collision-free (no value carries its
  separator), and the print is per part); `openspec/FOLLOWUPS.md` (the master's ledger).
- **Tiers (hard rule 2):** the spec review at opus, two rounds at most (A5);
  the code review at GLM by mutation (A9), a routine fix; the opus UI review on
  the re-shot cells (rule 8); a fix round answers a fix-first (A7); the code
  and UI reviews in parallel on one commit (A10).
