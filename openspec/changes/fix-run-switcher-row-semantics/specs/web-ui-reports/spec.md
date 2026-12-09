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

THE ACTIVE ROW's QUIET WORDS READ THE SECONDARY TEXT TIER. On the
switcher's option row under the pointer or the keyboard cursor
(`.rs-opt.active`: the same control-hover fill composited over the panel
as the live word's) the time text (`.rs-when`, the relative time, on
every row, a live testrun's or a finished one's), the compare base mark
(`.rs-mark-base`) and the hidden mark (`.rs-mark-hidden`) SHALL read
`--color-text-secondary`, never `--color-text-muted`: the muted-on-fill
law (design-system's L21) at sites its scanner cannot see, the row's
fill arriving through a `:class` binding. Measured with the contrast
gate's math on the row's composite, each of the three on the active row
SHALL measure at least 4.5:1 in BOTH themes (measured after this change:
4.57:1 dark and 6.37:1 light on the page's 8-bit composite, 4.56 and
6.37 by the gate's unrounded one; on the muted token the dark pair read
3.67:1 before this change and the light one 4.74:1). The plain rows'
time text and marks keep the muted token (6.04:1 light and 6.35:1 dark
on the panel's overlay), the rule SHALL name the token and never a
literal, and the row's fill, the title, the chips and the "this run"
mark are unchanged.

THE PANEL IS A DIALOG, THE LIST IS THE LISTBOX, AN OPTION IS NAMED BY
ITS ROW. The switcher's popover SHALL mount the popover engine's
`dialog` kind: its panel (the engine's `role="dialog"`, named by the
engine's `label`) holds the quick filter, the list and the footer and
SHALL NOT carry the `listbox` role (a listbox owns options and their
groups alone: with the role on the panel the filter, the inner list and
the scope button were its unallowed children); the `listbox` role SHALL
sit on the inner list alone, under its own accessible name, the list
the filter's `aria-controls` names, and the trigger's `aria-haspopup`
SHALL read `dialog`. By the popover keyboard contract (design-system's
"The popover keyboard contract") a Tab from the trigger while the panel
is open SHALL enter the panel, its first tabbable control: the `dialog`
kind's arm, where the `listbox` kind left the trigger's Tab to the
browser (every open moves focus into the panel, so a reader reaches
that state only by a focus put back on the trigger). Every option SHALL
be named by its content alone, the words its row shows in the row's
order (the status word, the live word when the testrun is live, the
title, the relative time, the counts' summary, the label chips and the
marks), space-joined by the engine, and SHALL carry neither `aria-label`
nor `aria-labelledby`: the name the rows carried (the title and the
status) left out the time, the counts, the chips and the marks the row
shows (WCAG 2.5.3, Label in Name). The dots stay hidden from the name
and the tooltips (the whole title, the absolute time) stay outside it.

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


#### Scenario: The time text on the active row in the dark theme

- **WHEN** the run switcher's list opens, in the dark theme (the cursor
  parks on the current testrun's row: with the panel open it is the
  first row the reader sees, never a transient hover)
- **THEN** the active row's time text's computed colour is the dark
  theme's `--color-text-secondary` (`rgb(184, 194, 193)`), and that
  colour on the row's hover composite over the panel measures 4.57:1
  (4.56:1 by the gate's unrounded math); in the light theme the same
  rule reads `rgb(70, 81, 79)` and measures 6.37:1, where the muted
  token read 4.74:1 before this change; on a plain row the time text
  keeps the muted token (6.04:1 light and 6.35:1 dark on the panel's
  overlay)

#### Scenario: The gate measures the active row's quiet words

- **WHEN** the contrast gate's walk runs with the active row's time
  text, compare base mark and hidden mark among its sites (the rule that
  reaches each word on the active row, its ink on the hover fill
  composited over the panel's overlay, per theme)
- **THEN** each measures at least 4.5:1 in both themes (dark 4.56 and
  light 6.37 on the gate's unrounded composite; 4.57 and 6.37 on the
  page's), the source law finds each active-row selector naming
  `--color-text-secondary` and never a literal, and each plain rule
  still naming the muted token; before this change that walk measured
  the muted token on the same composite at 3.67:1 in the dark theme;
  with the active row's declaration dropped all three measure 3.67:1
  again, and with one selector dropped its own word does

#### Scenario: The open panel's roles in the unit tier

- **WHEN** the switcher mounts with the popover engine and opens, where
  nothing lays out
- **THEN** the panel carries `role="dialog"` and its name, the trigger's
  `aria-haspopup` reads `dialog`, exactly one `listbox` sits under the
  panel (the inner list, carrying its name, its id the filter's
  `aria-controls`), and no option carries `aria-label` or
  `aria-labelledby`; with focus put on the trigger while the panel is
  open, a Tab on it is intercepted and focus lands on the quick filter;
  with the `listbox` kind mounted again the panel carries that role,
  the trigger reads `listbox`, two listboxes sit under the panel and the
  Tab is left alone

#### Scenario: An option is named by its row

- **WHEN** the list renders its rows in a real browser (a live
  testrun's among them, a row carrying a label chip, the cursor on the
  current testrun's row) and the engine's accessible name is read for
  every option, the active one's included
- **THEN** each name is its row's words in the row's order,
  space-joined (the status word, the live word, the title, the relative
  time, the counts' summary, the chips and the marks the row shows);
  with the old name (the title and the status) put back on the options
  an option is no longer found by its row's words

#### Scenario: The open panel under axe

- **WHEN** the switcher's list opens in a 390px viewport with touch, in
  the light and in the dark theme, and axe scans the panel at every
  impact level: at open, with a quick filter that matches nothing, and
  with the scope toggled to every run of the project
- **THEN** `aria-required-children`, `label-content-name-mismatch` and
  `color-contrast` read zero over the panel (the dark active row's time
  text was the review's one contrast finding); with the `listbox` kind
  mounted again the scan reports the critical `aria-required-children`
  on the panel, and with the old name put back on the options it
  reports the serious `label-content-name-mismatch`
