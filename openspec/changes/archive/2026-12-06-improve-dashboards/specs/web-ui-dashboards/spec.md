# web-ui-dashboards Specification (delta)

## ADDED Requirements

### Requirement: The board groups in up to three levels

The board's grouping SHALL accept up to three ordered levels (`?group_by=a,b,c`). Level 1 SHALL be the category axis of every grouped widget. Level 2 SHALL split a counts-bar into stacked series and a grouped pie into an outer ring (categorical hues); on the status-stacked widgets (verdict trend, quality stack), whose series are already the statuses, the axis SHALL carry two tiers of category labels: level-2 labels inside their level-1 band, the band's level-1 label on the second tier, bands in level 1's order, a 1px `--color-border-subtle` rule between bands. Level 3 SHALL join the level-2 label. Grouped buckets SHALL carry `parts` (one value per level) beside the unchanged joined `key`. Under two or more levels the bucket limit SHALL count level-1 bands, each carried whole; no band SHALL render cut. A widget following the board grouping SHALL name every level in its "grouped by" mark.

#### Scenario: A counts bar under two levels

- **WHEN** a runs counts-bar renders under `group_by=verdict,env.os`
- **THEN** each verdict is one category and each os value one stacked series in a categorical hue

#### Scenario: The wire carries the parts

- **WHEN** the widget-data surface answers a two-level grouping
- **THEN** every bucket carries `parts` of length two, the group's level values (which `key` joins with ` · `)

#### Scenario: A trend under two levels

- **WHEN** a verdict trend renders under `group_by=verdict,external_ref`
- **THEN** each band of the axis is one verdict, the labels inside a band are the run refs, and its header mark reads "grouped by verdict › run ref"

### Requirement: Starred and recent groupings are one click away

The board and the Test runs list SHALL show the viewer's starred groupings (the grouping presets marked favorite, the surface's own context) as quick chips after the levels, at most three by position then name, from 1024 up; below 1024 they SHALL live in the picker's gallery only. The picker's gallery SHALL carry a Recent section of the last five distinct groupings applied in the project, kept in the account preference `grouping_recent` (per project, most recent first) and written whenever a grouping becomes active by a pick, a preset, a quick chip or a URL. Starring SHALL save the whole level list.

#### Scenario: One click to a starred grouping

- **WHEN** the viewer has starred "by platform + branch" and clicks its quick chip on a 1440 board
- **THEN** the board groups by both levels and the chip reads pressed

#### Scenario: A grouping applied by URL is remembered

- **WHEN** the viewer opens a board at `?group_by=env.os,lifecycle`
- **THEN** the picker's Recent section lists `env.os › lifecycle` first at its next opening

### Requirement: A board carries its own default grouping

The board document SHALL accept an optional `groupBy` (the `?group_by=` grammar, at most three levels, validated as a widget's `groupBy`). The board's default selection SHALL include it, Reset SHALL return to it, and the board SHALL count as deviating only when the viewer's grouping differs from it (an empty `?group_by=` is an explicit clear, and a deviation when the document declares a grouping). A non-empty `?group_by=` in the URL SHALL win. The builder's settings panel SHALL set it through the same `TorGroupLevels` control.

#### Scenario: Reset returns to the author's grouping

- **WHEN** a board whose document groups by `env.os` is viewed with `?group_by=verdict` and the viewer presses Reset
- **THEN** the board groups by `env.os` and Reset hides

#### Scenario: Clearing the author's grouping

- **WHEN** a board whose document groups by `env.os` is opened without `?group_by=` and the viewer removes that level
- **THEN** the board groups by nothing, the URL carries an empty `group_by`, and Reset shows

#### Scenario: The author's default is not a deviation

- **WHEN** a board whose document groups by `env.os` is opened without `?group_by=`
- **THEN** the board groups by `env.os` and Reset stays hidden

### Requirement: The section landing keeps the query

Every redirect from the dashboards section landing to a board SHALL carry the incoming query and hash.

#### Scenario: A grouped deep link survives the landing

- **WHEN** a viewer opens `/projects/p/dashboards?group_by=external_ref`
- **THEN** the default board opens grouped by `external_ref`

### Requirement: Every chart widget offers its family's forms

Chart widgets SHALL offer the forms of their family and axis: a run trend on the time axis (verdict trend, quality stack) Stacked bars (default), Lines, Stacked area, Steps, 100% stacked, Horizontal bars, Table; the same widgets on a group axis (under a board grouping) Stacked bars (default), Horizontal bars, 100% stacked, Table, never Lines, Steps or Area; a counts bar Bars (default), Horizontal bars, Donut, Table; a verdict pie Donut (default), Horizontal bar, Table; a metric line Lines (default), Steps, Bars, Area, Table; a KPI none. 100% stacked SHALL normalise each x position to 100. Every run-trend form SHALL keep the run links (bars, points and table rows open the run; the table's run cell reads the list row's run reference (the external ref, else the title, else the `RUN-` short id) with the full id in its title). The table form SHALL scroll inside the widget body and keep three columns below 640 (the key, the total, the rate).

#### Scenario: The trend as lines keeps its links

- **WHEN** a verdict trend renders as Lines and the viewer clicks a point
- **THEN** the point's run report opens

#### Scenario: 100% stacked

- **WHEN** a verdict trend renders as 100% stacked
- **THEN** every x position's stacked values sum to 100

#### Scenario: A grouped trend offers no false line

- **WHEN** a verdict trend renders under a board grouping
- **THEN** its form menu lists Stacked bars, Horizontal bars, 100% stacked and Table only

### Requirement: The chart form persists in two layers

A widget's form SHALL resolve as: the viewer's account preference `chart_forms` (per project, keyed `<boardId>/<widgetId>`; read only where the form trigger renders, so the TV board, the single-widget surface and the builder show the author's form), else the document's `widget.display.form`, else the family default; a stored form the family does not offer on the current axis SHALL fall to the default. The viewer's switch SHALL autosave at once (anonymous and signed-out viewers keep it in the browser's local bucket). Both preference values SHALL be trimmed under the server's 4 KiB value cap before every write, the coldest project's coldest board's entries first (the value is a project map: projects in write order, a project's boards in write order), so the sync never meets a 400. The author's default SHALL be set in Edit through the widget config panel and saved with the board. The board's Reset SHALL clear the viewer's forms for that board only, and SHALL show while any widget of the board wears the "your view" mark. The URL SHALL carry no form.

#### Scenario: The viewer's form follows them

- **WHEN** a signed-in viewer switches a counts bar to Horizontal bars and opens the board in another browser
- **THEN** the counts bar renders as Horizontal bars there

#### Scenario: Reset clears only this board

- **WHEN** the viewer presses Reset on board A
- **THEN** board A's widgets return to their document forms and board B's stored forms are unchanged

#### Scenario: A form without an axis falls back

- **WHEN** a viewer stored Lines for a verdict trend and then groups the board
- **THEN** the trend renders Stacked bars, and renders Lines again when the grouping clears

### Requirement: The compact chart-axis law reaches the board

A board chart's category axis SHALL never rotate its labels at a viewport of 640 px or less, whatever the display mode, and SHALL take the tile budget below the measured body height: the compact tier SHALL reach every chart builder through the renderer's context, read once at setup.

#### Scenario: A phone board

- **WHEN** a board with a verdict trend renders at a 390 px viewport
- **THEN** the trend's category labels lie flat (rotation 0), sampled and truncated at the measured slot, and the tooltip carries the full labels

### Requirement: Labels tell neighbours apart

When the run titles of a trend's axis share a longest common prefix longer than 12 characters, the Auto run label SHALL be the text after it, with a common suffix dropped too, both cuts at word boundaries (the prefix ends before a whole word, the suffix begins at one), so "Synthetic scale fixture (4000 results), run 1/10 (series daily)" reads "run 1/10"; when the shared prefix holds no space (one-token labels such as run references), the prefix cut SHALL fall at its last `-`, `_`, `/` or `:` instead, while the suffix cut keeps the whitespace law; when a cut would leave any label empty the titles stay. The label SHALL still be truncated at the measured slot, and in the title-and-date composition the title row is the stripped label; the full title SHALL ride the axis tooltip and the run-link strip. A grouped axis SHALL apply the same law within each level-1 band. An explicit author run-label mode SHALL still win.

#### Scenario: Ten runs named alike

- **WHEN** ten runs titled "Synthetic scale fixture (4000 results), run N/10 (series daily)" render their verdict trend on Auto
- **THEN** the labels read "run 1/10" to "run 10/10"

#### Scenario: One-token references read their tails

- **WHEN** a grouped trend's leaves are the run references "huge-4000-20261203204444-r1", "huge-4000-20261203211502-r1" and "huge-4000-20261204080011-r1" on Auto
- **THEN** the labels read "20261203204444-r1", "20261203211502-r1" and "20261204080011-r1"

#### Scenario: Distinct titles keep theirs

- **WHEN** the titles share no prefix longer than 12 characters
- **THEN** the Auto labels are the titles, as before

### Requirement: The KPI states its moment in the house grammar

A KPI tile's as-of line SHALL be the house absolute time of the value's run (`absTime`), never a bare `toLocaleString()`; the relative form SHALL ride the line's `title`.

#### Scenario: The as-of line

- **WHEN** a KPI tile describes a run created (`createdAt`, the field the subline reads) at 21:10:53 on 3 December 2026, in an en-US locale
- **THEN** its as-of line reads "Dec 03, 2026, 09:10 PM" and its title reads the relative time
