# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: The chart form switch pattern
Every chart widget whose family offers more than one form SHALL carry a form trigger in its header wherever the widget's `...` menu renders: an icon button wearing the registered `chart-form` glyph (Lucide's combined chart: a chart's kinds; owned by no entity and by no widget type) and a chevron, labelled "Chart form: <form>", opening a `TorPopover` menu of the family's forms as text rows with roving focus and the current form checked. The trigger SHALL NOT render where the `...` menu does not (the TV board, the single-widget surface, the builder). THE FORM TRIGGER SHALL BE VISIBLE AT REST AT EVERY TIER (no hover or focus reveal) and SHALL carry a `title` equal to its label, so a pointer hover names it as a screen reader does; the `...` menu alone keeps the reveal: hidden at rest and shown on hover and focus-within from 1024 up, always visible below 1024 (no hover on touch). Under a coarse pointer the trigger and the `...` menu button SHALL wear `.tor-hit`. The trigger's glyph SHALL be the registered `chart-form`: a NAME registered for an installed Lucide glyph under the icon laws (Allure has no chart-form concept, so Lucide carries it; imported in `TorIcon.vue` alone, the one path) (a package glyph registered by name: never a custom icon, never an entity's and never a widget type's mark), worn by every form alike (never a glyph per form). A widget whose resolved form differs from its document's SHALL wear a muted "your view: <form>" mark in the widget's mark slot.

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
Every surface that groups test runs by a dimension (the board's filter bar and the Test runs list) SHALL render its grouping through ONE `TorGroupLevels` primitive placed in its `TorFilterBar` quick slot: the "Group by" label, one chip per level (at most three) joined by a muted `›`, an add-level button (at three levels it opens the gallery and the star alone, no dimension), and a remove button beside every chip's pick button as its sibling (never nested). Each chip SHALL re-pick its own level through `TorGroupByPicker`. A chip's picker SHALL list dimensions only (its "No grouping" row removes the level); the add-level picker alone SHALL carry the gallery and the star, and a gallery pick SHALL replace the whole level list. The add-level picker's "No grouping" row SHALL clear every level (the control reads "Group by: None"), and the picked state of its rows SHALL read the active grouping: the none row picked at zero levels alone, a gallery row picked when its grouping equals the whole level list. The chips SHALL wear the filter geometry (`--tor-filter-token-h` 24, radius 6) and the starred quick chips `--tor-filter-quick-h` 28. A focused chip SHALL move with Alt+Left and Alt+Right (the tab strip's reorder grammar); chips SHALL NOT drag. Under a coarse pointer the pick, remove and add-level buttons SHALL wear the shared `.tor-hit` extension (the 44px coarse hit floor). The URL state SHALL stay `?group_by=` with the levels comma-joined in order. At zero levels the control SHALL read "Group by: None" in the anatomy's copy law, its accessible name alike. A DIMENSION'S NAME SHALL BE SENTENCE CASE everywhere it renders (the chip, the picker's row, the "grouped by" mark, the table's level column): the built-in run dimensions read "Verdict", "Lifecycle" and "Run ref"; a registry's display name stays its own. A picker row SHALL print the name once, then its key in mono only for a registry field (a property path a viewer may type), then its kind; a built-in's row SHALL NOT print its key. The picker SHALL open under its trigger (`bottom-start`: its start edge at the trigger's), flipping at the viewport's edge, never over the side navigation.

#### Scenario: Adding a second level
- **WHEN** the viewer presses the add-level button and picks `env.os` while the grouping is `verdict`
- **THEN** the chips read `Verdict › env.os`, the URL carries `group_by=verdict,env.os`, and every grouped surface re-buckets

#### Scenario: A repeated dimension moves
- **WHEN** the viewer adds `verdict` as a level while `verdict` is already level 1
- **THEN** `verdict` moves to the new position and appears once

#### Scenario: A chip re-picks its own level
- **WHEN** the viewer picks `lifecycle` on the chip of level 1 while the grouping is `verdict › env.os`
- **THEN** the chips read `Lifecycle › env.os`: the slot is replaced and the count unchanged, at one, two and three levels alike; a dimension already at another level moves instead

#### Scenario: The fourth level is not offered
- **WHEN** three levels are set
- **THEN** the add-level button, labelled "Grouping gallery", opens the gallery and the star with no dimension row, and the three-level list can be starred

#### Scenario: The levels reorder by keyboard
- **WHEN** the grouping is `verdict,env.os`, focus sits on the second chip and the viewer presses Alt+Left
- **THEN** the chips read `env.os › Verdict` and the URL carries `group_by=env.os,verdict`

#### Scenario: Clearing in one click
- **WHEN** the viewer presses the remove button of the only level's chip on the Test runs list
- **THEN** the control reads "Group by: None" (the anatomy's copy law) and the URL carries no `group_by`

#### Scenario: The add picker's "No grouping" clears every level
- **WHEN** the grouping is `verdict › PLATFORM` and the viewer opens the add-level picker and picks "No grouping, One flat list, no groups"
- **THEN** the control emits no levels, the chips read "Group by: None", and the URL carries no `group_by` (or an empty one where the surface's write law says so)

#### Scenario: The add picker's rows read the active grouping
- **WHEN** the grouping is `verdict › PLATFORM` and the viewer opens the add-level picker
- **THEN** "No grouping" does not read picked, and a Favorites or Recent row whose grouping is `verdict,PLATFORM` does; at zero levels "No grouping" reads picked

#### Scenario: A dimension reads its name
- **WHEN** the grouping is `verdict` on the Test runs list and the viewer opens a chip's picker
- **THEN** the chip reads "Verdict", the picker's Verdict row prints its name and its kind and no key, the Run ref row prints "Run ref" with no key, and a registry row prints its name beside its mono key

#### Scenario: The picker opens under its trigger
- **WHEN** the viewer opens the add-level picker from the quick row at 1440px
- **THEN** the panel's left edge sits at the trigger's left edge (or its flipped twin at the viewport's right edge), and the side navigation is not covered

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
