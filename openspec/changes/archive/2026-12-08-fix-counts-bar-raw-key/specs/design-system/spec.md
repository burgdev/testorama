# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: A verdict-grouped chart wears the status law
Where a chart groups its marks by a dimension, a `verdict` level's mark SHALL paint through the
same scheme-keyed chart-status law as the status stacks (`groupValueStatus` maps the value; a
`no-results` mark rides the unknown hue): failed is never a categorical hue in either theme. A
MARK'S VALUE SHALL BE ITS VERDICT LEVEL'S OWN: a mark that stands for a path of level values (a
deeper level's series, a leaf, a ring's slice) SHALL route by the value at the verdict level among
the path's own levels, wherever that level sits (first, middle or last), and never by the levels'
joined label. THE NO VALUE GROUP'S MARK AND LABEL SHALL BE DECIDED THE SAME WAY, BY THE NO VALUE
LEVEL'S OWN PART: a mark or a label that stands for a path of level values (a deeper level's
series, a leaf, a ring's slice, an axis label) is the no value group's when the reserved key, the
empty string, sits in the path's own part at ANY level, first, middle or last, and never when the
levels' joined label reads as the key; its mark takes the muted neutral (solid, never a shade of a
band's hue) — the counts bar's stacked bars and horizontal bars (each deeper level's series, and the
no value band's whole column), the grouped pie's horizontal bars (each leaf), a pie's slices and the
two-ring donut's outer leaves and inner band — and its label prints "no value" in the muted token
wherever a label mutes (an axis label, the grouped trend's leaf label when its own text prints "no
value", a band's word, a pie's legend entry); a pie's or donut's tooltip reads in the muted token,
the counts plot's axis tooltip keeping the tooltip's own text colour (the no value bucket law's
recorded carve-out: an axis-triggered rich text tooltip takes one text colour). The no value group
keeps the engine's order, last among its siblings, and a genuine value literally reading "no value"
is a value in every form, the stacked counts bars included (its own column, its own series, its
own count, beside the reserved group's). The law SHALL cover every form: the counts bar's bars (flat; and banded, each
deeper-level series that carries the verdict level), the horizontal bars of either builder (each
leaf), the grouped trend's status series, a pie's slices and a donut's every ring (the inner ring's
level-1 slices and the outer ring's leaves): a VERDICT LEVEL's slices paint its status hue in every
ring, solid, never a shade of it. Every other level's marks SHALL keep the categorical ramp: the
level's key decides, whatever its values read (a donut's categorical leaves keep their shades of
the band's hue).

#### Scenario: Failed is never green in a verdict donut
- **WHEN** a donut grouped by `verdict` renders in either theme with failed leading the size order
- **THEN** every slice's fill equals the scheme's chart-status entry for its value (failed the
deep red, no-results the unknown hue), and a non-verdict level's first slice keeps the
categorical ramp's first hue

#### Scenario: The counts bar's verdict bars
- **WHEN** a counts bar grouped by `verdict` renders in bars or in horizontal bars, flat and again with a dimension before the verdict, and the grouped pie takes its horizontal-bars form under the same grouping, in either theme
- **THEN** every bar's fill equals the scheme's chart-status entry for its value (failed the deep red, no-results the unknown hue) and no bar takes the categorical ramp's first hue; the same words under a level that is not the verdict level keep the ramp

#### Scenario: The verdict at any depth of three levels
- **WHEN** a counts bar, the grouped pie and the grouped trend group by three levels with the verdict first (`verdict,lifecycle,build`), in the middle (`lifecycle,verdict,build`) and last (`lifecycle,build,verdict`), in either theme
- **THEN** every series and every leaf whose own levels carry the verdict paints failed the scheme's red and `no-results` the unknown hue, the trend's failed series the same red, the donut's outer leaves under the middle and the last orderings likewise, and no mark takes a hue outside the scheme's status entries and the categorical ramp (the joined label once painted every series a fallback grey); the marks of a level that is not the verdict keep the ramp: the series when the verdict is level 1, the donut's inner ring when it is deeper, and the same words under levels that are not the verdict

#### Scenario: The two-ring donut's verdict leaves
- **WHEN** a counts bar grouped by `lifecycle,verdict` takes its Donut form in either theme
- **THEN** the inner ring's slices (the lifecycle level) keep the categorical ramp and every outer leaf paints its verdict's status entry at full opacity, failed the deep red its bars paint

#### Scenario: The no value group at any depth of three levels
- **WHEN** a counts bar, the grouped pie and the grouped trend group by three levels and some runs carry no value at one of them, that level first, in the middle and last, in either theme
- **THEN** the no value band, series or leaf is muted in the muted neutral, last in the engine's order (the band's whole column when the level is first, each deeper level's series and each leaf when it is in the middle or last, the donut's outer leaf solid and its inner band muted only when the level is first), the axis labels printing "no value" and the no value leaves' tooltips read in the muted token, the valued series and leaves keep their hues, the same under a level that is not the verdict, and a genuine value literally reading "no value" at the middle level stays unmuted

#### Scenario: A literal "no value" value and the reserved group are two columns and two series

- **WHEN** a counts bar's grouping answers a genuine value literally reading "no value" beside the
  reserved key, banded — the level first (a column each) and in the middle (a series each), in
  bars and in horizontal bars — and flat at one level (a bar each), in either theme
- **THEN** the genuine column, series and bar keep their own mark in their scheme hue, unmuted,
  their label unmuted; the reserved column, series and bar are the muted neutral, their label
  muted wherever a label mutes (a series' legend entry is told by its swatch); the two stand
  apart in the engine's order, never merged into one mark, and no genuine
  mark takes the muted neutral and no reserved mark takes a hue

