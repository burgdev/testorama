# web-ui-dashboards Specification (delta)

## MODIFIED Requirements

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

#### Scenario: A hover after a switch

- **WHEN** the viewer hovers a mark of a chart widget, then switches the widget's form through the form menu or the widget's data updates, and hovers again, in either theme, under reduced motion and at the default motion
- **THEN** the widget paints as one created in the picked form paints: at rest and with the pointer away every mark wears its own scheme-keyed fill, and under the hover the hovered mark alone takes the emphasis (a single-series plot's other marks unchanged; a multi-series plot's other series in the house blur), never a neighbour's fill and never the axis text's colour

#### Scenario: The unit pin runs the sequence on the engine itself

- **WHEN** the pin mounts the vendored ECharts in its server-side mode with a verdict counts bar's Bars option from `countsBarOption`, highlights one datum and downplays it, then sets the Horizontal bars option as a form switch lands it (by a plain merge; the defect holds under every merge plan) and, in a second case, the Bars option again with one count changed (a data update), under reduced motion
- **THEN** in both cases the downplayed datum's element keeps its own hue as its fill, and the mutant that drops both guards — the zero state animation from `chartAnim()` and the builders' flag — reds both with a fill the canvas cannot parse

#### Scenario: The visual cell reads a hover after a switch

- **WHEN** the visual cell beside `dashboardsTooltip.vis.ts` runs the finding's sequence on a board (a hover on a Bars row, Horizontal bars picked in the form menu, a hover again, the pointer rested away), both themes, under reduced motion
- **THEN** each of the first two rows' fills counts its scheme's chart-status entry on the canvas at rest and with the pointer away, and the row away from the pointer keeps its count under the hover; the cell is red on the tree before this change and green after

#### Scenario: A data update under reduced motion keeps every fill valid

- **WHEN** under reduced motion, the pointer never on the chart, a grouped chart widget's data updates so that a series appears before the existing ones and every existing series' index-keyed hue moves
- **THEN** every mark wears its new hue as its fill, and the pin built on `countsBarOption` finds every datum's element so — red, with a fill the canvas cannot parse, when the builders write `universalTransition` at a zero update duration
