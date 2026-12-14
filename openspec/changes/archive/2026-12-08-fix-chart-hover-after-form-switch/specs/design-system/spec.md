# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: The chart form switch pattern
Every chart widget whose family offers more than one form SHALL carry a form trigger in its header wherever the widget's `...` menu renders: an icon button wearing the registered `chart-form` glyph (Lucide's combined chart: a chart's kinds; owned by no entity and by no widget type) and a chevron, labelled "Chart form: <form>", opening a `TorPopover` menu of the family's forms as text rows with roving focus and the current form checked. The trigger SHALL NOT render where the `...` menu does not (the TV board, the single-widget surface, the builder). THE FORM TRIGGER SHALL BE VISIBLE AT REST AT EVERY TIER (no hover or focus reveal) and SHALL carry a `title` equal to its label, so a pointer hover names it as a screen reader does; the `...` menu alone keeps the reveal: hidden at rest and shown on hover and focus-within from 1024 up, always visible below 1024 (no hover on touch). Under a coarse pointer the trigger and the `...` menu button SHALL wear `.tor-hit`, and the header that carries them SHALL yield its own top padding to the 44px box (the box takes the row from the card's edge and the title centres on it); a header that carries no tools (the TV board's, the single-widget surface's) SHALL keep its 8px. The trigger's glyph SHALL be the registered `chart-form`: a NAME registered for an installed Lucide glyph under the icon laws (Allure has no chart-form concept, so Lucide carries it; imported in `TorIcon.vue` alone, the one path) (a package glyph registered by name: never a custom icon, never an entity's and never a widget type's mark), worn by every form alike (never a glyph per form). A widget whose resolved form differs from its document's SHALL wear a muted "your view: <form>" mark in the widget's mark slot.

THE SWITCH PAINTS AS A BORN FORM, AND SO DOES AN UPDATE. A form switch
SHALL leave no trace of an earlier hover in the widget's marks, and a
data update no trace of the fill it replaces: before, under and after a
hover, and after an update, every mark wears the fill the picked form and
the data give it (the chart status palette's entry for a status, the
categorical ramp's for the rest), in either theme. Under reduced motion
the chart's STATE transitions (the emphasis a hover gives a mark, and its
release) SHALL be instant as every other motion is, through the one
motion block the chart mounts spread (`chartAnim()`), and the house
builders SHALL leave `universalTransition` off on every series there
(`dashboardCharts.ts` reads the flag from the same motion probe,
`MOTION.update > 0`, at its four sites): a morph at a zero update duration
is one keyframe, and one that starts from a fill the state transition
rewrote, or from a fill an index-keyed hue shift replaced, writes a fill
the canvas cannot parse, which it then paints in the colour before it.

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

#### Scenario: A hover, a switch, a hover
- **WHEN** a viewer hovers a mark of a chart widget, picks another form in the form trigger's menu and hovers a mark again, in either theme, under reduced motion and at the default motion
- **THEN** every mark wears the picked form's own fill at rest and with the pointer away, and the hovered mark alone takes the emphasis

#### Scenario: An update shifts no fill invalid
- **WHEN** under reduced motion, the pointer never on the chart, a grouped chart widget's data updates so that a series appears before the existing ones and every existing series' index-keyed hue moves
- **THEN** every mark wears its new hue as its fill, none the colour before it, and every series the house builders emit carries `universalTransition` false
