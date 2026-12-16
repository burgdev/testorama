# web-ui-dashboards Specification (delta)

## MODIFIED Requirements

### Requirement: The percent form's tooltip speaks in shares

A chart in the 100% stacked form SHALL print each tooltip value as a share at one
decimal with a percent sign, the pie tooltip's own form (`Math.round(v * 10) / 10`:
"9.2%", "50%"), through one helper (`shareText` in `dashboardCharts.ts`, which the pie
tooltip's share line calls too): a counts plot's built tooltip SHALL print the share in
place of its count line (the series name and its marker kept where the legend pages), and
a trend's axis tooltip SHALL carry a `valueFormatter` printing the share. The tooltip
SHALL never print a raw quotient ("9.166666666666666") nor a share with a count noun
("9.167 test runs"). The value axis label SHALL stay `{value}%`. RULING (hard rule 6):
the vendored oracle (`@allurereport/web-awesome` 3.16.0) carries no 100% stacked trend
(its trends are count stacks; its one count-beside-share print is the treemap label);
the house tooltips
print the share alone, in the pie's grammar (the richText ruling: canvas text is no HTML
sink and the names are data).
 The version named in the ruling is the one MEASURED (the vendored
version of the day); the vendored version follows the rule in
web-ui-reports' Embedded Allure viewer requirement, and every
re-vendor re-measures the ruling against the new oracle: an oracle
that then carries the form re-opens the ruling, never silently.

#### Scenario: A leveled counts bar at 11 of 120

- **WHEN** a counts bar of two series over one category renders as 100% stacked and its
  tooltip formatter is called with the shares 9.166666666666666 and 90.83333333333333
- **THEN** the lines read "<marker><series>: 9.2%" and "<marker><series>: 90.8%" over the
  category, and a single-series plot reads "<marker>9.2%" alone; in the stacked bars form
  the same formatter still reads "<marker><series>: 11 test runs"

#### Scenario: A trend at one sixth

- **WHEN** a verdict trend renders as 100% stacked
- **THEN** its tooltip keeps `trigger: 'axis'` and its `valueFormatter` maps
  16.666666666666664 to "16.7%" and 50 to "50%"; in the stacked bars form the tooltip
  carries no `valueFormatter`

#### Scenario: The raw quotient back reds the pins

- **WHEN** the percent flag is dropped from the counts plot's tooltip (the count line
  back: "9.167 test runs") or the trend's `valueFormatter` is removed
- **THEN** the unit pins fail naming the tooltip

### Requirement: The horizontal bars tooltip is the vertical bars' tooltip

A chart in the Horizontal bars form SHALL carry the tooltip its vertical bar form carries for the same data, from the same builder line: a counts plot's built tooltip (rich text, confined, the category's name over each series with a segment on the row: its marker dot and its count in the surface's unit, the series name where the legend pages), and a trend's axis tooltip. A pointer resting on a horizontal bar SHALL paint that tooltip. RULING (hard rule 6): the vendored Allure report (@allurereport/web-awesome 3.16.0) draws one horizontal stacked status bar per report state in its History block (layout "horizontal", stacked, no legend, the index named current or the history timestamp); the board's Horizontal bars form is another surface — every family's vertical form transposed — and its tooltip is the vertical form's by construction: a recorded difference from the oracle's history bar, never silent drift.
 The version named in the ruling is the one MEASURED (the vendored
version of the day); the vendored version follows the rule in
web-ui-reports' Embedded Allure viewer requirement, and every
re-vendor re-measures the ruling's anatomy against the new oracle: a
changed anatomy re-opens the ruling, never silently.

#### Scenario: A counts bar read flat and sideways

- **WHEN** a counts bar's answer is built as Bars and as Horizontal bars
- **THEN** the two tooltips agree on trigger, render mode, confine and the axis pointer,
  and the built formatter prints the same lines for the same params: the category's
  name, the marker, the count in the surface's unit

#### Scenario: A trend read sideways

- **WHEN** a verdict trend, a quality stack, a grouped trend or a grouped quality stack
  is built as Horizontal bars and as Stacked bars
- **THEN** the two tooltips agree on trigger and the axis pointer

#### Scenario: A pie read sideways

- **WHEN** a verdict pie or a grouped pie is built as Horizontal bars
- **THEN** its tooltip is the trends' axis tooltip (axis-triggered, the shadow pointer);
  the donut's own item tooltip stays the donut's

#### Scenario: The pointer rests on a horizontal bar

- **WHEN** a counts bar renders as Horizontal bars on the board, inside the viewport,
  and the pointer rests on one of its rows
- **THEN** the tooltip paints over the chart: the row's name, the marker dot in the
  bar's fill, the count in the surface's unit

#### Scenario: The tooltip dropped for the form reds the pins

- **WHEN** `renderPlot` builds no tooltip for the Horizontal bars form
- **THEN** the unit pins fail naming the form, and the visual cell reads no tooltip
  over the canvas
