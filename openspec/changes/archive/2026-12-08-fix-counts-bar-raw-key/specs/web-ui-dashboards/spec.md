# web-ui-dashboards Specification (delta)

## MODIFIED Requirements

### Requirement: The no value bucket on the board

A grouped widget SHALL carry the no value bucket for the runs of its window without a
value at a property or label level: one bucket on the reserved key (the empty string in
`parts`), rendered "no value" wherever a level value prints (the axis label, the legend
entry, the tooltip (the counts plot's axis heading excepted, below), the table form's
key cell), in the muted text token. The bucket SHALL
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

In the pie and the ring the reserved entry's legend TEXT SHALL print in the muted text
token (its swatch already does), and a slice whose path carries the reserved key at any
level (the flat reserved slice, the reserved band and its leaves, a leaf whose deeper
level is the reserved group) SHALL name itself in its tooltip in the muted text token.
Both SHALL be decided by the RAW key, never by the printed label. The pie's legend
entries SHALL be keyed by the raw key: a genuine value literally reading "no value"
SHALL keep its own slice, its own legend entry (unmuted, in its scheme hue) and its own
count beside the reserved group's, in the engine's order, and toggling either entry
SHALL hide its slice alone; in the two-ring pie each of the two bands SHALL carry its
own inner slice and count. The stacked counts bars SHALL keep the two apart the same
way, by the raw key: the counts bar's columns, series and cells are keyed by the raw
level values (the printed label is the display name alone), so a genuine value literally
reading "no value" keeps its own column (a level-1 value) or its own series (a deeper
level), unmuted, in its hue, with its own count, beside the reserved group's muted
column or series, in the engine's order, and two series that print the same label stay
two series (distinct ids, two legend entries, the reserved one's swatch the muted
neutral). The flat counts bar keeps them apart as it does today. The counts
plot's axis tooltip (the counts bar and the
horizontal bars) SHALL keep its heading in the tooltip's own text colour: an
axis-triggered rich text tooltip takes one text colour (BLOCKED on the charting
library, recorded in the change's Deferred). Its marker dot, the mark's own fill, reads
the muted neutral.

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

#### Scenario: The legend text is muted, by the raw key

- **WHEN** a grouped pie renders the buckets `linux` and the reserved key
- **THEN** the legend's reserved entry prints "no value" with its text in the muted text
  token and the `linux` entry's text keeps the legend's own text colour

#### Scenario: The pie's tooltip names the reserved slice in the muted token

- **WHEN** the pointer rests on the reserved slice of a grouped pie or ring, on a leaf
  of the reserved band, or on a leaf whose deeper level is the reserved group
- **THEN** that slice's tooltip reads in the muted text token, while a valued slice's
  tooltip keeps the tooltip's own text colour

#### Scenario: A literal "no value" value and the reserved group are two entries

- **WHEN** a flat grouping answers `alpha` (3 testruns), a genuine value literally
  reading "no value" (2) and the reserved key (7), and a two-level grouping answers a
  band literally reading "no value" beside the reserved band
- **THEN** the flat pie carries three slices under three distinct names and three legend
  entries, two of them reading "no value" (the literal's unmuted in its scheme hue, the
  reserved's muted), toggling either hides its slice alone, and the two-ring pie gives
  each of the two bands its own inner slice and its own count

#### Scenario: A literal "no value" value and the reserved group are two columns and two series in the counts bar

- **WHEN** a two-level grouping answers one testrun whose level-1 value literally reads
  "no value" beside nine testruns of the reserved key (the level first), and one testrun
  whose level-2 value literally reads "no value" beside four of the reserved key (the
  level in the middle), the counts bar rendering in bars and in horizontal bars, in
  either theme
- **THEN** the first order carries two columns both printing "no value" (the genuine
  one's mark in its hue, the reserved one's the muted neutral) with the counts 1 and 9,
  never one column of 10; the middle order carries two series both printing the same
  label with the counts 1 and 4, never one series of 5, distinct ids and two legend
  entries (the reserved one's swatch the muted neutral); the reserved column's axis
  label and the tooltip's heading still read "no value"; and the flat counts bar (one
  level) carries the genuine and the reserved bucket as two bars with their own counts,
  as it does today

