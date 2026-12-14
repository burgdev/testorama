# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: The chart form switch pattern
Every chart widget whose family offers more than one form SHALL carry a form trigger in its header wherever the widget's `...` menu renders: an icon button wearing the registered `chart-form` glyph (Lucide's combined chart: a chart's kinds; owned by no entity and by no widget type) and a chevron, labelled "Chart form: <form>", opening a `TorPopover` menu of the family's forms as text rows with roving focus and the current form checked. The trigger SHALL NOT render where the `...` menu does not (the TV board, the single-widget surface, the builder). THE FORM TRIGGER SHALL BE VISIBLE AT REST AT EVERY TIER (no hover or focus reveal) and SHALL carry a `title` equal to its label, so a pointer hover names it as a screen reader does; the `...` menu alone keeps the reveal: hidden at rest and shown on hover and focus-within from 1024 up, always visible below 1024 (no hover on touch). Under a coarse pointer the trigger and the `...` menu button SHALL wear `.tor-hit`, and the header that carries them SHALL yield its own top padding to the 44px box (the box takes the row from the card's edge and the title centres on it); a header that carries no tools (the TV board's, the single-widget surface's) SHALL keep its 8px. The trigger's glyph SHALL be the registered `chart-form`: a NAME registered for an installed Lucide glyph under the icon laws (Allure has no chart-form concept, so Lucide carries it; imported in `TorIcon.vue` alone, the one path) (a package glyph registered by name: never a custom icon, never an entity's and never a widget type's mark), worn by every form alike (never a glyph per form). A widget whose resolved form differs from its document's SHALL wear a muted "your view: <form>" mark in the widget's mark slot.

#### Scenario: Switching by keyboard alone
- **WHEN** a keyboard user tabs into a verdict trend widget, opens the form trigger with Enter and picks Lines with the arrows and Enter
- **THEN** the widget re-renders as lines, focus returns to the trigger, and the preference is saved without a Save button

#### Scenario: The trigger shows at rest
- **WHEN** a board renders at 1440px and the pointer rests nowhere
- **THEN** every chart widget's form trigger is visible (opacity 1) with its `title` reading "Chart form: <its form>", while the `...` menu stays hidden until hover or focus

#### Scenario: The wall keeps the author's forms
- **WHEN** the board renders under ?nav=0&tv=1
- **THEN** no form trigger renders and every widget shows its document's form (else its family default), whatever the viewer stored

#### Scenario: The builder offers no switch
- **WHEN** the board renders in edit mode
- **THEN** no form trigger renders, and the widget config panel's Form select sets the document's form

#### Scenario: An overridden widget says so
- **WHEN** a viewer's stored form for a widget differs from the board document's
- **THEN** the widget's header carries the mark "your view: <form>" without any hover

#### Scenario: The trigger wears no entity's glyph
- **WHEN** the form trigger renders
- **THEN** its icon resolves in the registry and is none of the entity glyphs (`ENTITY_GLYPH`'s values), and the glyph law's no-drift pin reports no offender

#### Scenario: A tool-less header keeps its padding
- **WHEN** the TV board or the single-widget page renders at 390px under a coarse pointer
- **THEN** every widget header keeps its 8px top padding and its title or marks sit at the fine pointer's offset from the card's top edge; only a header carrying the form trigger or the menu yields the padding

### Requirement: Status is never color-alone in any chart form
Line, step and area forms SHALL pair every status series with a distinct symbol (failed triangle, broken diamond, passed circle, skipped rect, unknown pin), symbols always shown, and SHALL show the legend unless the tile budget hides it, in which case the tooltip names every series. Every status legend's swatch SHALL be a 12px mark (`itemWidth` and `itemHeight` 12, the icon ladder's step), never an 8px dot. The table form SHALL print the status word in its column headers. Status hues SHALL come from the scheme's chart status palette (the record keyed by scheme) and non-status series from the categorical palette.

#### Scenario: A line trend in grayscale
- **WHEN** a verdict trend renders as Lines and is viewed without color
- **THEN** each status series is still told apart by its symbol and its legend entry

#### Scenario: The table form names statuses
- **WHEN** a verdict trend renders as Table
- **THEN** its status columns are headed by the status words and the table scrolls inside the widget body, never the page

#### Scenario: The legend's swatch
- **WHEN** a stacked verdict trend renders its legend at any tier
- **THEN** each entry's swatch measures 12px by 12px beside its word

### Requirement: Grouping levels are one primitive

Every surface that groups its rows by a dimension SHALL render its
grouping through ONE `TorGroupLevels` primitive placed in its
`TorFilterBar` quick slot (the board's filter bar, the Test runs list,
the Defects registry and the Cases list): the "Group by" label, one chip per level
(at most three, or the surface's ceiling) joined by a muted `›`, an
add-level button (at three levels it opens the gallery and the star
alone, no dimension), and a remove button beside every chip's pick
button as its sibling (never nested). Each chip SHALL re-pick its own
level through `TorGroupByPicker`. A chip's picker SHALL list dimensions
only (its "No grouping" row removes the level); the add-level picker
alone SHALL carry the gallery and the star, and a gallery pick SHALL
replace the whole level list. The add-level picker's "No grouping" row
SHALL clear every level (the control reads "Group by: None"), and the
picked state of its rows SHALL read the active grouping: the none row
picked at zero levels alone, a gallery row picked when its grouping
equals the whole level list. The chips SHALL wear the filter geometry
(`--tor-filter-token-h` 24, radius 6) and the starred quick chips
`--tor-filter-quick-h` 28. A focused chip SHALL move with Alt+Left and
Alt+Right (the tab strip's reorder grammar); chips SHALL NOT drag. Under
a coarse pointer the pick, remove and add-level buttons SHALL wear the
shared `.tor-hit` extension (the 44px coarse hit floor). The URL state
SHALL stay `?group_by=` with the levels comma-joined in order, or the
surface's own law where it has one. At zero levels the control SHALL
read "Group by: None" in the anatomy's copy law, its accessible name
alike. A DIMENSION'S NAME SHALL BE SENTENCE CASE everywhere it renders (the
chip, the picker's row, the "grouped by" mark, the table's level
column): the built-in run dimensions read "Verdict", "Lifecycle" and
"Run ref"; a registry's display name stays its own. A picker row SHALL
print the name once, then its key in mono only for a registry field (a
property path a viewer may type), then its kind; a built-in's row SHALL
NOT print its key. A surface whose dimensions are not run dimensions
SHALL pass them as the primitive's `groups` (a `PickerGroup[]`) and MAY
pass its ceiling as `maxLevels` (openspec unify-defects-runs-look, Q2,
RULED by the owner's word of 2026-12-07); on a host vocabulary the
control SHALL read no run registry: its pickers SHALL list the host's
dimensions and "No grouping" alone (no Favorites, Recent or Templates),
the add button SHALL render only under the ceiling, no grouping preset
SHALL be fetched and no Recent value SHALL be written. Under `compact`
on a host vocabulary the control SHALL keep its None chip and drop the
add button's word alone (the Defects pane at 360px reads "Group by:
None" with its add glyph at zero levels); Test runs' and the dashboards'
compact form is unchanged (openspec unify-defects-runs-look). The picker
SHALL open under its trigger (`bottom-start`: its start edge at the
trigger's), flipping at the viewport's edge — at a right-hand trigger
and a viewport too narrow for the panel, the panel SHALL shift left
until its right edge sits inside the viewport with an 8px gutter (the
flipped twin's geometry; every row reads whole) — never over the side
navigation.

#### Scenario: Adding a second level

- **WHEN** the viewer presses the add-level button and picks `env.os`
  while the grouping is `verdict`

- **THEN** the chips read `verdict › env.os`, the URL carries
  `group_by=verdict,env.os`, and every grouped surface re-buckets

#### Scenario: A repeated dimension moves

- **WHEN** the viewer adds `verdict` as a level while `verdict` is
  already level 1

- **THEN** `verdict` moves to the new position and appears once

#### Scenario: A chip re-picks its own level

- **WHEN** the viewer picks `lifecycle` on the chip of level 1 while
  the grouping is `verdict › env.os`

- **THEN** the chips read `lifecycle › env.os`: the slot is replaced
  and the count unchanged, at one, two and three levels alike; a
  dimension already at another level moves instead

#### Scenario: The fourth level is not offered

- **WHEN** three levels are set on the Test runs list

- **THEN** the add-level button, labelled "Grouping gallery", opens the
  gallery and the star with no dimension row, and the three-level list
  can be starred

#### Scenario: The levels reorder by keyboard

- **WHEN** the grouping is `verdict,env.os`, focus sits on the second
  chip and the viewer presses Alt+Left

- **THEN** the chips read `env.os › verdict` and the URL carries
  `group_by=env.os,verdict`

#### Scenario: Clearing in one click

- **WHEN** the viewer presses the remove button of the only level's
  chip on the Test runs list

- **THEN** the control reads "Group by: None" (the anatomy's copy law)
  and the URL carries no `group_by`

#### Scenario: The add picker's "No grouping" clears every level

- **WHEN** the grouping is `verdict › PLATFORM` and the viewer opens the
  add-level picker and picks "No grouping, One flat list, no groups"

- **THEN** the control emits no levels, the chips read "Group by:
  None", and the URL carries no `group_by` (or an empty one where the
  surface's write law says so)

#### Scenario: The add picker's rows read the active grouping

- **WHEN** the grouping is `verdict › PLATFORM` and the viewer opens
  the add-level picker

- **THEN** "No grouping" does not read picked, and a Favorites or Recent
  row whose grouping is `verdict,PLATFORM` does; at zero levels "No
  grouping" reads picked

#### Scenario: A host vocabulary

- **WHEN** Defects passes Status, Category and Test case as `groups`
  and the viewer opens its add picker

- **THEN** the picker lists the three dimensions and "No grouping"
  alone, no Favorites, Recent or Templates section renders, and no
  preset request or Recent write happens

#### Scenario: A surface's ceiling

- **WHEN** Cases passes Package as `groups` with `maxLevels` of one

- **THEN** the control reads "Group by: None" flat and "Group by:
  Package" in the tree, and no add button renders at one level

#### Scenario: The compact tier on a host vocabulary

- **WHEN** Defects renders its Group by control under `compact` at
  zero levels

- **THEN** it reads "Group by: None" with its add glyph and no add
  word, and at one level the level's chip with its remove button

#### Scenario: A dimension reads its name
- **WHEN** the grouping is `verdict` on the Test runs list and the viewer opens a chip's picker
- **THEN** the chip reads "Verdict", the picker's Verdict row prints its name and its kind and no key, the Run ref row prints "Run ref" with no key, and a registry row prints its name beside its mono key

#### Scenario: The picker opens under its trigger
- **WHEN** the viewer opens the add-level picker from the quick row at 1440px
- **THEN** the panel's left edge sits at the trigger's left edge (or its flipped twin at the viewport's right edge), and the side navigation is not covered

#### Scenario: The panel stays inside a narrow viewport
- **WHEN** a 390px viewport opens the picker from a right-hand trigger (the Test runs list's chips or the board bar)
- **THEN** the panel's box lies wholly inside the viewport, its right edge at most 8px from the viewport's edge, and every row reads whole

## ADDED Requirements

### Requirement: The chart status fills are proven
The chart status palette (`CHART_STATUS_PALETTE`, the fills of every status series in a chart) SHALL be keyed by scheme, one map for light and one for dark, each tuned as a mark on its own card. Light SHALL be: failed `#b50f21`, broken `#e68a80`, passed `#8ef2a0`, skipped `#c3cbd4`, unknown `#efbcff`. Dark SHALL be: failed `#ffaca5`, broken `#ad5b55`, passed `#31bd58`, skipped `#677281`, unknown `#b367d2`. Unstable SHALL stay `#f59e0b` in both. The palette SHALL be proven, per scheme, by four laws measured on the scheme's card (`--color-bg-primary`): (A) failed against broken at least 2.5:1 by WCAG contrast and at least 25 L* apart; (B) failed's contrast on its card the highest of the five; (C) on dark, every fill at least 3:1 on the card; (D) on light, broken, passed, skipped and unknown equal the owner's values of 2026-11-22 by hex. The pin of that date ("every chart constant equals the dark binding") SHALL be replaced by these. The palette's readers (`statusColor` in `lib/dashboardCharts.ts`) SHALL read the scheme the chart renders in; `STATUS_PALETTE`, the capsule ink law, the CSS `-chart-fill` tokens and the row segments' damp SHALL be untouched.

#### Scenario: Failed and broken are told apart
- **WHEN** a stacked verdict trend renders with failed and broken segments in either theme
- **THEN** the two fills measure at least 2.5:1 and 25 L* apart, and failed is the most contrasted fill on its card

#### Scenario: Dark passed is no pastel mass
- **WHEN** a board renders in dark with a passed-heavy stack
- **THEN** passed's fill measures 7.11:1 on the card against failed's 9.73:1, and every fill clears 3:1

#### Scenario: Light keeps the owner's greens
- **WHEN** the gate reads the light map
- **THEN** broken, passed, skipped and unknown equal `#e68a80`, `#8ef2a0`, `#c3cbd4` and `#efbcff`

#### Scenario: One map for both themes is refused
- **WHEN** a reader passes a scheme to `statusColor`
- **THEN** `failed` resolves to `#b50f21` in light and `#ffaca5` in dark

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
is a value (the stacked counts bars keeping the no value bucket law's label-keyed
merge of the two, its recorded difference). The law SHALL cover every form: the counts bar's bars (flat; and banded, each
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

### Requirement: A shifted card paints in place
Where a `TorPopover` card carries `shiftIntoView`, the shift SHALL bind in the frame the card mounts, before that frame paints: the card's first frame with width SHALL carry the shift and lie inside the viewport at the house's 8px gutter, read from the layout box (the enter keyframes' centre scale corrected from the element's own width), never from its un-shifted place; and a close SHALL keep the shift through the exit fade (the card fades where it stands), the shift dropping only when the panel unmounts.

#### Scenario: The card's first frame and its last
- **WHEN** a 390px viewport opens the grouping picker from a right-hand trigger and a frame sampler reads the card from before the open through the picker's own Esc
- **THEN** the card's first frame with width carries the shift and lies inside the viewport, every painted frame lies inside, and every closing frame keeps the shift; a first-frame rect scaled 0.98 about the centre reads the layout box's edges, so the shift lands the gutter exactly (never short by the scale's inset)
