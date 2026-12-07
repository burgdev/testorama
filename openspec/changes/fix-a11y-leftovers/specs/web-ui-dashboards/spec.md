# web-ui-dashboards Specification (delta)

## ADDED Requirements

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
