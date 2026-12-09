# web-ui-reports Specification (delta)

## MODIFIED Requirements

### Requirement: Run context in nav
The breadcrumb SHALL reflect the report; a RunSwitcher dropdown
(standalone component, role/exclude props) SHALL list runs with status
+ labels + a quick filter (keyboard-complete).

THE SWITCHER'S PANEL STAYS IN THE VIEWPORT. The switcher's popover
SHALL carry the popover engine's `shiftIntoView` (design-system's Law
L38: the shift `measureShift` reads lands on the follower's wrapper):
its panel is a fixed-width card (the viewport's width less the two
gutters at the phone tiers), and the follower's own `flip` mirrors
`bottom-start` to `bottom-end` for a trigger right of the viewport's
centre, laying the panel's right edge on the trigger's and its left
edge past the viewport (measured before this change at 390: the panel
from -92 to 282, the live word at -24), or centres the panel on the
trigger short of the gutter, or keeps the start for a trigger left of
centre and runs the right edge past it. With the switcher open at a
phone viewport the panel's box SHALL lie wholly inside the viewport at
the house's 8px gutter, every row reading whole, on every mount of the
component (the shell's trail, the bare mount's trail, the compare
page's selectors), whichever placement the follower picked, and the
page SHALL NOT grow wider than its viewport. The host passes the prop
and reaches for neither the card nor the wrapper.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Breadcrumb and RunSwitcher carry the run context
- **WHEN** the report renders under the shell
- **THEN** the breadcrumb reflects the report and the RunSwitcher dropdown lists runs with status + labels + a quick filter, keyboard-complete

#### Scenario: The switcher's panel lies inside the phone's viewport at the gutter

- **WHEN** a report opens under the shell at a 390px viewport and at a
  360px viewport, in the light and in the dark theme, and the trail's run
  switcher opens by its trigger on a short-titled testrun (the follower
  flips to `bottom-end`) and once on a long-titled one (the placement the
  follower picks follows the trigger's width), a frame sampler reading the
  wrapper, the panel and the document from before each open through the
  panel's own Esc; and once each at 390 the compare page's Base and
  Current selectors and the bare mount's (`?nav=0`) trail's switcher open
  alike
- **THEN** in every frame with a width the wrapper's box and the panel's
  box inside it lie wholly inside the viewport at the 8px gutter (the
  left edge at or right of 8, the right edge at or left of the viewport's
  width less 8, within half a pixel; the width read from the context,
  never `window.innerWidth`), the first placed frame included and every
  closing frame alike, every row reads whole, and
  `document.documentElement.scrollWidth` equals that width; with the
  prop dropped from the switcher's popover the panel reads from -92 at
  390 and the journey fails

#### Scenario: The switcher's measure in the unit tier

- **WHEN** the switcher mounts with the popover engine and opens, the
  panel's box stubbed to the finding's (from -92 to 282 on a 390 room)
  and once to a right edge past the viewport (the engine's standing box,
  from 100 to 474), where nothing lays out
- **THEN** the follower's wrapper carries `100px 0` for the finding's
  box and `-92px 0` for the other, the panel carries no translate of its
  own, and the popover the switcher renders reads `shiftIntoView` true;
  with the prop dropped the wrapper carries no shift and the popover
  reads the prop false

### Requirement: A live word reads the accent text pair

A live word SHALL paint with `--color-intent-primary-text`: the report head's
"live now" label (`TestRunReportView.vue`, `.rp-live`, the sub row's lifecycle item,
rendered while the testrun's `lifecycle` is `live`), the run switcher's word
(`RunSwitcher.vue`, `.rs-live`, in the popover's option rows for a live testrun) and
the test run card's pill (`TestRunCard.vue`, `.livetag`, "live" or "uploading"). The
token is the accent text pair (teal in the light theme, spring in the dark theme)
that the runs table's live word and the toolbar's live toggle already read; no live
word SHALL paint with the live dot's pulse colour (`--tor-live-pulse`) nor with a
literal, and no style block under `web/src` SHALL name the pulse token as its
`color` property (the backgrounds and shadows of the dots and the pulse ring keep
it). Measured with the contrast gate's math on each word's own surface token (the
`.rp-head` rule's background, the popover panel's, the card's), every word-on-surface
pair SHALL measure at least 4.5:1 in BOTH themes (measured after this change by the gate's
math on the bound hexes: the head 8.28:1 light and 7.45:1 dark, the switcher 8.32 and 6.76, the card
7.91 and 8.21). The dots SHALL keep the pulse colour, their size and their
reduced-motion law; each word's size, weight and copy, the head's height, the card's
box and the popover's row SHALL NOT change.
THE ACTIVE ROW's WORD READS THE ACTIVE TEXT TOKEN. On the switcher's option row under the
pointer or the keyboard cursor (`.rs-opt.active`: the row the cursor parks on at the open, the
current testrun's, a control-hover fill composited over the panel) the live word SHALL read
`--color-nav-item-text-active` instead, the token the grouping picker's picked row already
reads on its hover pair (fix-group-by-picker-a11y). Measured with the contrast gate's math on
the row's composite (the hover fill over the panel's overlay), the word on the active row
SHALL measure at least 4.5:1 in BOTH themes (measured after this change: 4.62:1 dark and
6.52:1 light on the page's composite, 4.61 and 6.53 by the gate's unrounded one; the light
hex the accent token's own; on the accent token the dark pair read 3.91:1 before this
change). The plain rows' three pairs, the row's fill, the
dots and every token sheet are unchanged. The sub row's anatomy stays the design
system's ("The report head carries the run id on its sub row at an unchanged
height"): this requirement adds the words' ink, not their place.

#### Scenario: The report head's word in the light theme

- **WHEN** the report of a testrun whose `lifecycle` is `live` renders in the light
  theme
- **THEN** the sub row reads "live now" with its dot, the word's computed colour is
  the light theme's `--color-intent-primary-text`, and that colour on the head's
  surface measures 8.28:1

#### Scenario: The run switcher's word in the light theme

- **WHEN** the run switcher's list opens on a project with a live testrun, in the
  light theme
- **THEN** the live testrun's option row reads "live" with its dot after its status
  label, the word's computed colour is the light theme's
  `--color-intent-primary-text`, and that colour on the popover panel's surface
  measures 8.32:1

#### Scenario: The test run card's word in the light theme

- **WHEN** the runs page renders in its card view with a live testrun, in the light
  theme
- **THEN** the live card's head reads "live" (or "uploading" while it uploads) with
  its dot, the word's computed colour is the light theme's
  `--color-intent-primary-text`, and that colour on the card's surface measures
  7.91:1

#### Scenario: The dark theme keeps its spring words

- **WHEN** the same three surfaces render in the dark theme (the switcher's
  list read on a plain option row: its active row is read by the two scenarios
  below)
- **THEN** each word's computed colour is the dark theme's
  `--color-intent-primary-text` (the spring hex the pulse colour resolves to), and
  the pairs on the three surfaces measure 7.45:1, 6.76:1 and 8.21:1

#### Scenario: The gate reads the rules, not a list

- **WHEN** any one of the three rules takes the pulse token again, or a literal, or
  the surface under a word moves, or a new rule anywhere under `web/src` paints a
  word with the pulse token
- **THEN** the contrast gate's live-word walk fails: that site's light pair by
  measurement under 4.5:1, a literal by finding no token to resolve, a moved
  surface measured on its new pair (red when that pair is under 4.5:1 or unmeasurable:
  the pin follows the surface, never a hard-coded one); and its source law fails on the
  pulse token wherever it paints a word

#### Scenario: The switcher's active row in the dark theme

- **WHEN** the run switcher's list opens on a project with a live
  testrun, in the dark theme (the cursor parks on the current testrun's
  row: on a live report's scoped list it is the first pair the reader
  sees, the resting state of an open list, never a transient hover)
- **THEN** the active row's word reads "live" with its dot, its computed
  colour is the dark theme's `--color-nav-item-text-active`
  (`rgb(67, 217, 157)`), and that colour on the row's hover composite over
  the panel measures 4.62:1 (4.61:1 by the gate's unrounded math); in the
  light theme the same rule leaves the word's computed colour and its
  6.52:1 unchanged

#### Scenario: The gate measures the active row's pair

- **WHEN** the contrast gate's live-word walk runs with the active
  row's pair among its sites (the rule that reaches the word on the
  active row, its ink on the hover fill composited over the panel's
  overlay, per theme)
- **THEN** both themes measure at least 4.5:1 (dark 4.61 and light 6.53 on
  the gate's unrounded composite; 4.62 and 6.52 on the page's), the source
  law finds the active row's rule naming
  `--color-nav-item-text-active` and never the pulse token nor a
  literal, and the plain row's rule still naming the accent text token;
  before this change that walk measured the accent token on the same
  composite at 3.91:1 in the dark theme, and with the active row's rule
  dropped it measures 3.91:1 again

#### Scenario: The cell on a live testrun

- **WHEN** the visual suite runs on the demo seed, which carries live testruns
- **THEN** a key view shoots the report of a live testrun at 1440 in both themes with
  the dot masked and the word in the frame, and the report's finished cell is unchanged
