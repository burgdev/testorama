# web-ui-dashboards Specification (delta)

## ADDED Requirements

### Requirement: The horizontal bars tooltip is the vertical bars' tooltip

A chart in the Horizontal bars form SHALL carry the tooltip its vertical bar form carries for the same data, from the same builder line: a counts plot's built tooltip (rich text, confined, the category's name over each series' marker dot and its count in the surface's unit, the series name where the legend pages), and a trend's axis tooltip. A pointer resting on a horizontal bar SHALL paint that tooltip. RULING (hard rule 6): Allure's report has no horizontal-bars chart; the surface is the product's own and the vertical form's by construction, recorded, never silent drift.

#### Scenario: A counts bar read flat and sideways

- **WHEN** a counts bar's answer is built as Bars and as Horizontal bars
- **THEN** the two tooltips agree on trigger, render mode, confine and the axis pointer,
  and the built formatter prints the same lines for the same params: the category's
  name, the marker, the count in the surface's unit

#### Scenario: A trend read sideways

- **WHEN** a verdict trend, a quality stack, a grouped trend or a grouped quality stack
  is built as Horizontal bars and as Stacked bars
- **THEN** the two tooltips agree on trigger and the axis pointer

#### Scenario: The pointer rests on a horizontal bar

- **WHEN** a counts bar renders as Horizontal bars on the board, inside the viewport,
  and the pointer rests on one of its rows
- **THEN** the tooltip paints over the chart: the row's name, the marker dot in the
  bar's fill, the count in the surface's unit

#### Scenario: The tooltip dropped for the form reds the pins

- **WHEN** `renderPlot` builds no tooltip for the Horizontal bars form
- **THEN** the unit pins fail naming the form, and the visual cell reads no tooltip
  over the canvas
