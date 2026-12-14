# web-ui-reports Specification (delta)

## ADDED Requirements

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
box and the popover's row SHALL NOT change. The switcher's option row under the pointer or the
keyboard cursor (`.rs-opt.active`, a control-hover fill composited over the panel) is outside
these pairs: its word reads 3.91:1 in the dark theme before and after this change alike
(6.52:1 in light after it, on the page's 8-bit composite), recorded in the design and routed as the R0-d class, a brand.css
decision. The sub row's anatomy stays the design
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

- **WHEN** the same three surfaces render in the dark theme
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

#### Scenario: The cell on a live testrun

- **WHEN** the visual suite runs on the demo seed, which carries live testruns
- **THEN** a key view shoots the report of a live testrun at 1440 in both themes with
  the dot masked and the word in the frame, and the report's finished cell is unchanged
