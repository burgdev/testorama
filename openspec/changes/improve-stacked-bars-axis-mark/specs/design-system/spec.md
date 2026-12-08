# design-system Specification (delta)

## ADDED Requirements

### Requirement: A verdict level's label wears its status mark

Where a chart form prints a `verdict` level's own value as a label, the label SHALL wear that value's status mark beside the word.
THE MARK is the house's status dot, the same four marks the house makes of the verdict vocabulary, in every site of this
requirement: a round mark the status dot's size (`TorStatusLabel`'s 8px), one gap before the word and centered on its line
— `passed`, `failed` and `unstable` (and any other status word the vocabulary carries) a SOLID dot in the status TEXT hue
of the scheme the chart renders in, the hue the tree's and the table's dot take (the scheme's `--color-status-<word>-text`
token, unstable `--tor-status-unstable-text`; a host that cannot read a token falls to the status text map's hex for the
scheme (its light skipped is `#64748b` until the micro-change re-mirrors the token's `#55647a`)); and `no-results` the
house's HOLLOW RING, `.tor-status-dot.no-results`: no fill and a 1.5px stroke in the muted text token
(`--color-text-muted`) — on canvas a rich-text style carrying the border and NO `backgroundColor` key at all (the engine
doubles a bordered box's stroke when its style also carries a fill, `'transparent'` counted). A `no-results` value is RULED
the one exception to the chart-status law's routing, which stays the law of the FILLS (a `no-results` bar, slice and legend
swatch ride the unknown hue, the landed "a `no-results` mark rides the unknown hue"): its label wears the ring beside
them, the house's fill/text split for that one verdict, named, not a defect. The mark SHALL NOT take a chart fill: the fills
are tuned as areas, and on the light card passed measures 1.28:1, skipped 1.54:1 and unknown
1.48:1 where their text hues measure 5.95:1, 5.64:1 and 6.55:1. THE MARK'S VALUE SHALL BE ITS
VERDICT LEVEL'S OWN, and THE LEVEL KEY SHALL DECIDE: the same words under a level that is not the
verdict level are categorical data and wear no mark; a label that stands for a path of level
values SHALL take the value at the verdict level among the path's own parts, wherever that level
sits, never the parts' joined text, and in a joined label the mark SHALL sit beside the verdict's
own part, or lead the label where the neighbour law has stripped that part from its printed text
(the level's parts still decide). THE LAW SHALL COVER EVERY FORM THAT LABELS A VERDICT LEVEL: the
counts bar's category axis labels in the stacked bars and the horizontal bars (the same axis
block under the 100% form, which the counts family does not offer: `formsFor('counts')` is bars,
horizontal bars, donut, table), flat and under levels (the level-1 words); the nested axis's band
word and leaf label (the grouped trend, the grouped quality stack and the grouped pie's
horizontal bars), in either orientation; the table form's cells in DOM — a verdict level's cell
printing through `TorStatusLabel` (the wide table's level cells and the compact key cell's own
value, as they stand), and the compact key cell's second line, where a verdict level's part SHALL
wear the house's dot (`.tor-status-dot` in the verdict's class, `TorStatusLabel`'s 8px and its
ring for `no-results`) before its word while the line stays the muted line it is; and a pie's and
a donut's legend entry, whose swatch is already that value's status mark (the 12px mark in the
hue its slice paints under the chart-status law) and which SHALL carry no second mark. THE PIECES
SHALL KEEP THEIR COLORS: a label's mark SHALL recolor no series, bar, slice or swatch (the
stacked counts bars' pieces under a verdict level 1 keep the categorical ramp, the
improve-dashboards-2 design 4 ruling). THE MARK SHALL BE A DRAWN SHAPE, never a text character
standing for an icon, and THE LABEL'S TEXT SHALL STAY THE BARE WORD: the category data, the
tooltips, the legend entries' names and the model's label strings read the word alone. THE NO
VALUE GROUP'S LABEL SHALL WEAR NO STATUS MARK and stay muted, the mute winning where a label's
own parts carry both the reserved key and a verdict value. In the compact table the key's own
value and its second line are two labels: the second line stands for the levels above the key
alone, so a verdict part there keeps its dot even when the key's own value is the reserved key
(as the wide table's verdict cell wears it beside a muted cell), and a reserved part among those
levels prints "no value" with none. THE MARK SHALL MOVE NOTHING ELSE: it rides inside its label's
slot (a word loses at most the mark's width of its budget; the overlap law reads the DRAWN label,
a marked axis offers every label to it (`interval: 0`: the engine's `'auto'`
estimate measures a label's markup as plain text), so where an unmarked axis
sampled at a stride the marked one keeps the labels its drawn rects leave room
for, and at the wide tiers a label whose word left less than the mark's width
of clearance to a shown neighbour may now yield to it, as it would to a longer
word; the compact tier's first-and-last law and every unmarked axis stand), a label keeps its tier's rotation and the compact chart-axis law, the band row keeps
its law (its offset is the leaf labels' drawn extent as built), the mark scales with its label
under the TV scale, and a form that labels no verdict level (a run trend, a metric line, the
single-run verdict pie's status axis, a level that is not the verdict) renders as today.

#### Scenario: The stacked bars' axis under a verdict level 1
- **WHEN** a counts bar groups by `verdict,lifecycle` and renders as stacked bars, as horizontal bars (and the same axis block built as 100%: the builder's form, not the counts bar's menu), in either theme
- **THEN** every column's label wears the house's mark before its verdict's word — a round dot in the scheme's status text hue (failed `#b50f21` in light and `#ffaca5` in dark, passed `#006f2d` and `#8ef2a0`), a `no-results` column the hollow muted ring — the word reads bare, the pieces of every column keep the categorical ramp, and the series legend and the tooltips change in no word and no color

#### Scenario: A flat counts bar by verdict
- **WHEN** a counts bar groups by `verdict` alone (the shipped Quality template's "testRuns by verdict" tile), in either theme
- **THEN** each axis label wears the house's mark beside its own bar, `unstable` a solid dot in the unstable token's hue and `no-results` the hollow muted ring (no fill, the muted text token's 1.5px stroke) beside its bar in the unknown hue, each beside the bare word

#### Scenario: The nested axis at any depth
- **WHEN** a grouped trend, a grouped quality stack or a grouped pie's horizontal bars group by `verdict,lifecycle`, by `lifecycle,verdict`, by `lifecycle,verdict,build` and by `lifecycle,build,verdict`, in either orientation and theme
- **THEN** the band words wear the dot in the first grouping and the leaf labels in the second, in the last two every leaf label wears ONE dot beside the verdict's own part (under `lifecycle,build,verdict` the label "b1 · failed" wears it before "failed", never before "b1"); where the neighbour law strips the verdict's own part from a leaf's printed label (a band of the leaves "build-2026-12-08-01 · passed" and "build-2026-12-09-01 · passed", printed "08-01" and "09-01") the dot LEADS the printed label, the word still read from the leaf's own parts, never by a search of the printed text; and the status series, the band rules and the band row's offset law change in nothing

#### Scenario: The level key decides
- **WHEN** a level that is not the verdict level answers values reading "failed" and "passed" (a registry field, a label kind)
- **THEN** their labels wear no dot

#### Scenario: The no value group wears no mark, and the mute wins
- **WHEN** a grouped trend, a grouped quality stack or a grouped pie's horizontal bars group by `lifecycle,verdict` and some runs carry no lifecycle, others no verdict, and by `lifecycle,build,verdict` with runs that carry no build, in either theme, and a counts bar groups by `verdict,lifecycle` with runs that carry no lifecycle
- **THEN** the runs without a lifecycle form a band whose word prints "no value" muted with no status dot (its leaf "failed" wears its dot: the leaf's own parts carry no reserved key; under `lifecycle,build,verdict` a leaf whose own parts carry both, "no value · failed", mutes whole with no dot), a leaf of the runs without a verdict prints "no value" muted with no dot, their marks as the standing no value law paints them: the pie's leaves in the muted neutral, the trend's and the quality stack's status stacks keeping their hues under the muted label (the stacked-status carve-out), the valued labels keep their dots, and the counts bar's "failed" column label keeps its dot beside its muted no value piece

#### Scenario: The compact table's key cell
- **WHEN** the table form renders below 640px under `verdict,build`, one build appears under two verdicts, and the runs without a build value sit under two verdicts too
- **THEN** each row of the build prints the build in its key cell, the verdict's dot before its muted word in its second line, and the whole path in the cell's title; each row of the runs without a build value prints its key cell "no value" muted and its second line still wears its verdict's dot (the second line stands for the levels above the key alone); under `build,verdict` the key cell's own value wears the dot as before, and at the wide tiers the verdict column's cells wear it as before

#### Scenario: A pie's and a donut's legend entries
- **WHEN** a counts bar groups by `verdict` alone and by `verdict,lifecycle` and takes its Donut form, in either theme
- **THEN** each verdict entry's swatch is the 12px mark in the hue its slice paints (the scheme's chart-status entry; a `no-results` entry's the unknown hue, the fill's law: the ring is the labels' mark, never the legend's swatch), the entry's text reads the bare word with no second mark, and the reserved entry's swatch and text stay muted

#### Scenario: The text stays bare and nothing else moves
- **WHEN** the engine draws a verdict-level-1 counts bar and a verdict-first grouped trend through its SVG renderer, at a width that keeps the labels flat, at widths that turn them 45 and 90 degrees, and at a compact width
- **THEN** the words it draws are the bare verdict words, each with exactly one shape in its status text hue beside it, every category's word draws at the fixture's widths and none is cut further than the mark's width, every label lies inside the chart, the tooltip's heading and the category data read the bare word, and the band words sit clear of the leaves at every rotation tier

#### Scenario: The forms that label no verdict level
- **WHEN** a run trend, a quality stack, a metric line, the single-run verdict pie's horizontal bars or a board grouped by a non-verdict level alone render
- **THEN** no axis label, band word, leaf label, legend entry or table cell gains a mark
