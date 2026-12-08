# design-system Specification (delta)

## ADDED Requirements

### Requirement: A verdict level's label wears its status mark

Where a chart form prints a `verdict` level's own value as a label, the label SHALL wear that value's status mark beside the word.
THE MARK is a round dot, the status dot's size (`TorStatusLabel`'s 8px), one gap before the word
and centered on its line, in the status TEXT hue of the scheme the chart renders in — the hue the
tree's and the table's dot take (the scheme's `--color-status-<word>-text` token, unstable
`--tor-status-unstable-text`; a host that cannot read a token falls to that hue's hex for the
scheme), a `no-results` value taking unknown's. The mark SHALL NOT take a chart fill: the fills
are tuned as areas, and on the light card passed measures 1.28:1, skipped 1.54:1 and unknown
1.48:1 where their text hues measure 5.95:1, 5.64:1 and 6.55:1. THE MARK'S VALUE SHALL BE ITS
VERDICT LEVEL'S OWN, and THE LEVEL KEY SHALL DECIDE: the same words under a level that is not the
verdict level are categorical data and wear no mark; a label that stands for a path of level
values SHALL take the value at the verdict level among the path's own parts, wherever that level
sits, never the parts' joined text, and in a joined label the mark SHALL sit beside the verdict's
own part. THE LAW SHALL COVER EVERY FORM THAT LABELS A VERDICT LEVEL: the counts bar's category
axis labels in the stacked bars, the horizontal bars and the 100% form, flat and under levels
(the level-1 words); the nested axis's band word and leaf label (the grouped trend, the grouped
quality stack and the grouped pie's horizontal bars), in either orientation; the table form's
cells in DOM — a verdict level's cell printing through `TorStatusLabel` (the wide table's level
cells and the compact key cell's own value, as they stand), and the compact key cell's second
line, where a verdict level's part SHALL wear the dot (`TorStatusLabel`'s) before its word while
the line stays the muted line it is; and a pie's and a
donut's legend entry, whose swatch IS the mark (the 12px mark in the hue its slice paints under
the chart-status law) and which SHALL carry no second mark. THE PIECES SHALL KEEP THEIR COLORS: a
label's mark SHALL recolor no series, bar, slice or swatch (the stacked counts bars' pieces under
a verdict level 1 keep the categorical ramp, the improve-dashboards-2 design 4 ruling). THE MARK
SHALL BE A DRAWN SHAPE, never a text character standing for an icon, and THE LABEL'S TEXT SHALL
STAY THE BARE WORD: the category data, the tooltips, the legend entries' names and the model's
label strings read the word alone. THE NO VALUE GROUP'S LABEL SHALL WEAR NO STATUS MARK and stay
muted, the mute winning where a label's own parts carry both the reserved key and a verdict
value. THE MARK SHALL MOVE NOTHING ELSE: it rides inside its label's slot (it hides no label
that printed before, and a word loses at most the mark's width of its budget), a label keeps its
tier's rotation and the compact chart-axis law, the band row keeps its law (its offset is the
leaf labels' drawn extent as built), the mark scales with its label under the TV scale, and a
form that labels no verdict level (a run trend, a metric line, the single-run verdict pie's
status axis, a level that is not the verdict) renders as today.

#### Scenario: The stacked bars' axis under a verdict level 1
- **WHEN** a counts bar groups by `verdict,lifecycle` and renders as stacked bars, as horizontal bars and as 100% stacked, in either theme
- **THEN** every column's label wears a round dot before its verdict's word in the scheme's status text hue (failed `#b50f21` in light and `#ffaca5` in dark, passed `#006f2d` and `#8ef2a0`), the word reads bare, the pieces of every column keep the categorical ramp, and the series legend and the tooltips change in no word and no color

#### Scenario: A flat counts bar by verdict
- **WHEN** a counts bar groups by `verdict` alone (the shipped Quality template's "testRuns by verdict" tile), in either theme
- **THEN** each axis label wears its dot beside its own bar, `unstable` in the unstable token's hue and `no-results` in unknown's, each beside the bare word

#### Scenario: The nested axis at any depth
- **WHEN** a grouped trend, a grouped quality stack or a grouped pie's horizontal bars group by `verdict,lifecycle`, by `lifecycle,verdict` and by `lifecycle,verdict,build`, in either orientation and theme
- **THEN** the band words wear the dot in the first grouping and the leaf labels in the second, in the third every leaf label wears ONE dot beside the verdict's own part (under `lifecycle,build,verdict` the label "b1 · failed" wears it before "failed", never before "b1"), and the status series, the band rules and the band row's offset law change in nothing

#### Scenario: The level key decides
- **WHEN** a level that is not the verdict level answers values reading "failed" and "passed" (a registry field, a label kind)
- **THEN** their labels wear no dot

#### Scenario: The no value group wears no mark, and the mute wins
- **WHEN** a grouped trend, a grouped quality stack or a grouped pie's horizontal bars group by `lifecycle,verdict` and some runs carry no lifecycle, others no verdict, in either theme, and a counts bar groups by `verdict,lifecycle` with runs that carry no lifecycle
- **THEN** the leaf label "no value · failed" prints muted whole with no status dot, a leaf of the runs without a verdict prints "no value" muted with no dot, their marks muted too, the valued labels keep their dots, and the counts bar's "failed" column label keeps its dot beside its muted no value piece

#### Scenario: The compact table's key cell
- **WHEN** the table form renders below 640px under `verdict,build` and one build appears under two verdicts
- **THEN** that row's key cell prints the build, its second line prints the verdict's dot before its muted word and the cell's title keeps the whole path; under `build,verdict` the key cell's own value wears the dot as before, and at the wide tiers the verdict column's cells wear it as before

#### Scenario: A pie's and a donut's legend entries
- **WHEN** a counts bar groups by `verdict` alone and by `verdict,lifecycle` and takes its Donut form, in either theme
- **THEN** each verdict entry's swatch is the 12px mark in the hue its slice paints (the scheme's chart-status entry), the entry's text reads the bare word with no second mark, and the reserved entry's swatch and text stay muted

#### Scenario: The text stays bare and nothing else moves
- **WHEN** the engine draws a verdict-level-1 counts bar and a verdict-first grouped trend through its SVG renderer, at a width that keeps the labels flat, at widths that turn them 45 and 90 degrees, and at a compact width
- **THEN** the words it draws are the bare verdict words, each with exactly one shape in its status text hue beside it, every category's word draws (the mark hides none) and none is cut further than the mark's width, every label lies inside the chart, the tooltip's heading and the category data read the bare word, and the band words sit clear of the leaves at every rotation tier

#### Scenario: The forms that label no verdict level
- **WHEN** a run trend, a quality stack, a metric line, the single-run verdict pie's horizontal bars or a board grouped by a non-verdict level alone render
- **THEN** no axis label, band word, leaf label, legend entry or table cell gains a mark
