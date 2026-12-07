## MODIFIED Requirements

### Requirement: The board groups in up to three levels

The board's grouping SHALL accept up to three ordered levels (`?group_by=a,b,c`). Level 1 SHALL be the category axis of every grouped widget. Level 2 SHALL split a counts-bar into stacked series and a grouped pie into an outer ring (categorical hues); on the status-stacked widgets (verdict trend, quality stack), whose series are already the statuses, the axis SHALL carry two tiers of category labels: level-2 labels inside their level-1 band, the band's level-1 label on the second tier, bands in level 1's order, a 1px `--color-border-subtle` rule between bands. The two tiers SHALL NOT share a line: on a vertical plot the band's label SHALL sit below the leaf labels' drawn extent, one label margin under the leaf row, at every label rotation (flat, angled or vertical) and in the compact tier, and the plot SHALL carry the band row inside the chart's height (the plot's bottom rises by the row and no label is cut off). Level 3 SHALL join the level-2 label. Grouped buckets SHALL carry `parts` (one value per level) beside the unchanged joined `key`. Under two or more levels the bucket limit SHALL count level-1 bands, each carried whole; no band SHALL render cut. A widget following the board grouping SHALL name every level in its "grouped by" mark.

#### Scenario: A counts bar under two levels

- **WHEN** a runs counts-bar renders under `group_by=verdict,env.os`
- **THEN** each verdict is one category and each os value one stacked series in a categorical hue

#### Scenario: The wire carries the parts

- **WHEN** the widget-data surface answers a two-level grouping
- **THEN** every bucket carries `parts` of length two, the group's level values (which `key` joins with ` · `)

#### Scenario: A trend under two levels

- **WHEN** a verdict trend renders under `group_by=verdict,external_ref`
- **THEN** each band of the axis is one verdict, the labels inside a band are the run refs, and its header mark reads "grouped by verdict › run ref"

#### Scenario: The band row sits under the leaf row

- **WHEN** a verdict trend renders under `group_by=verdict,PLATFORM` on a board at 1440 or at 390
- **THEN** the band's label ("failed") prints on its own row one label margin below the leaf labels ("darwin", "linux", "windows"), no band label covers a leaf label, the rule between bands stays on the plot, and the plot is shorter by the band row with every label inside the chart

#### Scenario: The band row clears rotated leaves

- **WHEN** a trend renders under `group_by=PLATFORM,external_ref` and the leaf labels rotate, angled or vertical
- **THEN** the band's label prints below the rotated leaves' ends by at least one label margin (the truncation cap's measure may add a few pixels and never takes any), by the measure of the rotation the leaves took (never the flat row's), and no label is cut off

### Requirement: A board carries its own default grouping

The board document SHALL accept an optional `groupBy` (the `?group_by=` grammar, at most three levels, validated as a widget's `groupBy`). The board's default selection SHALL include it, Reset SHALL return to it, and the board SHALL count as deviating only when the viewer's grouping differs from it (an empty `?group_by=` is an explicit clear, and a deviation when the document declares a grouping). A non-empty `?group_by=` in the URL SHALL win. The builder's settings panel SHALL set it through the same `TorGroupLevels` control. The add-level picker's "No grouping" row SHALL clear every level through the same write law: the board groups by nothing, the `group_by` key is dropped on a board that declares no grouping and left empty on one that declares a grouping, and Reset shows on the latter alone.

#### Scenario: Reset returns to the author's grouping

- **WHEN** a board whose document groups by `env.os` is viewed with `?group_by=verdict` and the viewer presses Reset
- **THEN** the board groups by `env.os` and Reset hides

#### Scenario: Clearing the author's grouping

- **WHEN** a board whose document groups by `env.os` is opened without `?group_by=` and the viewer removes that level
- **THEN** the board groups by nothing, the URL carries an empty `group_by`, and Reset shows

#### Scenario: The author's default is not a deviation

- **WHEN** a board whose document groups by `env.os` is opened without `?group_by=`
- **THEN** the board groups by `env.os` and Reset stays hidden

#### Scenario: The add picker's "No grouping" clears every level

- **WHEN** a board is viewed at `?group_by=verdict,PLATFORM` and the viewer opens the add-level picker and picks "No grouping"
- **THEN** the board groups by nothing, the control reads "Group by: None", the `group_by` key is dropped (a board that declares no grouping) or left empty (one that declares a grouping), and Reset shows only in the latter case
