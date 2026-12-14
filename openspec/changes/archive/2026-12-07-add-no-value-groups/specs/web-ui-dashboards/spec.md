# web-ui-dashboards Specification (delta)

## ADDED Requirements

### Requirement: The no value bucket on the board

A grouped widget SHALL carry the no value bucket for the runs of its window without a
value at a property or label level: one bucket on the reserved key (the empty string in
`parts`), rendered "no value" wherever a level value prints (the axis label, the legend
entry, the tooltip, the table form's key cell), in the muted text token. The bucket SHALL
be the LAST band of the axis and its own mark SHALL take the muted neutral
(a stacked-status form keeps the status hues and carries the group through
the muted label), with its label
always present: membership is never colour alone. Under the band limit the no value band
SHALL be kept whole and last, the valued bands taking the remaining slots (the keep
lives in the widget batch's band cut, server-side); the valued bands SHALL rank by
today's order (a band by its largest leaf), never by a deeper level's no value group.
When the bands fit the limit and each run carries at most one value at every level, the
buckets' testrun counts, the no value bucket included, SHALL sum to the widget window's
run count (the board's summary figure); over the limit the landed cut law holds (the
valued bands beyond the limit are cut whole) and the no value band SHALL still be kept
whole and last. A widget whose window holds no valueless run SHALL render unchanged.

#### Scenario: The band renders muted and last

- **WHEN** a runs counts-bar renders under `groupBy=PLATFORM` on the demo board
- **THEN** the last band reads "no value" in the muted token and its mark is the muted
  neutral, labelled, at 1440 and at 390

#### Scenario: The band limit keeps it whole

- **WHEN** a grouping answers more valued bands than the limit, with a no value band
  present
- **THEN** the chart carries limit-1 valued bands and the whole no value band, last

#### Scenario: The buckets reconcile with the window

- **WHEN** the same widget's buckets are summed, the no value bucket included, the
  level's bands fit the limit, and each run carries one value at the level
- **THEN** the sum equals the window's run count, the figure the board's summary states

#### Scenario: Over the limit, the cut law holds

- **WHEN** a grouping answers more valued bands than the limit, with a no value band
  present
- **THEN** the valued bands beyond the limit are cut whole (the landed law) and the
  whole no value band is kept, last

#### Scenario: A valueless window changes nothing

- **WHEN** every run of a widget's window carries the grouped property
- **THEN** the widget renders as today, no no value band present

#### Scenario: The kept bands are the largest

- **WHEN** a two-level grouping answers a 10-run band whose runs all lack the level-2
  value, a 2-run valued band and a no value band, under a limit of 2
- **THEN** the kept bands are the 10-run band and the no value band, last
