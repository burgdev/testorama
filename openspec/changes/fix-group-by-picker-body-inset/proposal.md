# Fix the group-by picker's body inset: the body fills its card, every row is its own target at touch, the filter picker carries the shape

## Why

THE MASTER'S BRIEF, verbatim: "THREE DEFERRED FINDINGS of the archived
`fix-group-by-picker-a11y` (its proposal's Deferred, its reviews'
records under `_work/briefs/`, its design 1 and 3): (1) THE PICKER's
BODY IS 24 PX NARROWER THAN ITS CARD and hugs its left border: `.tgp-pop
{ width: 100% }` cannot be widened by its negative margin (the opus
review's own screenshots show it): the lever for the 360 yield that
reads "One ..." on the No grouping tile's note; (2) THE GALLERY's AND
THE NAV's ROWS keep 32 px boxes at touch (`.tgp-grow`, `.tgp-navrow`:
buttons without a role: the floor's button family takes no own box;
neither wears `.tor-hit`): a latent gap of the same family as the one
the archived change closed for the options; (3) THE SIBLING
`web/src/components/filter/TorFilterPicker.vue` carries the same three
findings the archived change fixed in the group-by picker (the quiet
text on fills; the roles; the 32 px options at touch): carry that
change's SHAPE verbatim. READ FIRST: the archived
`fix-group-by-picker-a11y` (its requirement, its reach ruling, its
pins), `DESIGN.md` "Filter geometry" (the picker's nav column, the 32
px row), `web/STYLEGUIDE.md` "The grouping levels", the design-system
law of 44 by 44 at a coarse pointer, L21's grammar. THE HOME:
design-system "Grouping levels are one primitive" (MODIFIED, cut from
the current main spec) and, for the filter picker, whichever
requirement governs it (find it; MODIFIED cut from the current text).
Each finding: its scenario, its pin, its mutants (A4); symbols, not
line numbers."

THE RULINGS (design 1 to 3). (1) `.tgp-pop`'s `width: 100%` resolves
against the card's content box and a negative margin shifts a box
without widening it: the body is the content box slid 12 px over the
padding, 348 / 318 / 454 wide at 390 / 360 / 1440 in a card 374 / 344 /
480, 1 px from the left border with a 24 px strip at its right. S6b
wrote the house "eat the padding" grammar on this content (its
search-plus-rows siblings `.tqc-pop` and `.hkp-pop` carry the margin
and no width) and added the one declaration that broke it. Dropped,
the body fills the card's padding box: 372 / 342 / 478, its gaps 1 and
1; the list 212 / 182 / 318 where today 188 / 158 / 294; the none
row's note keeps 92 / 62 px where today 68 / 38, and the 360 yield
reads past its first word where today it reads "One …". F7's law
stands (the name whole, the note yields inside the row). (2) The box
floor, by the picker's own coarse rule: `min-height: 44px` on
`.tgp-grow` and `.tgp-navrow` under `@media (pointer: coarse)` (the
grouping chip's own shape, `TorGroupLevels.vue`). Not `.tor-hit`: the
archived change's own replica measured a later sibling's band eating
each stacked 32 px row's bottom 5 px (33 first and interior, 38 last).
The rows paint 44 at touch, 32 on a fine pointer. (3) The sibling
carries the three verbatim (the fill rules by row kind; the options as
the row buttons, the list items presentational; the options 44 at
touch through the role), and two items carrying it surfaces are ruled
with them: the dimmed nav row's count is faded by `opacity: 0.6` (L22's
ban, unseen by its grammar; by the formula about 3.3:1 at rest in dark
and 2.5:1 in light: a fail at rest in each theme) and is unfaded to the
muted tier its label reads; the nav's and the saved rows take finding
2's coarse rule alike.

## What Changes

- **The body fills its card.** In `TorGroupByPicker.vue`'s style
  `.tgp-pop` loses `width: 100%`; its negative margin stays and a
  comment names the grammar (design 1). Nothing else moves: the nav
  column token, the gap, the row height law, the placement, F7's rules.
- **Every row is its own target at touch.** One coarse block in the
  same style puts `min-height: 44px` on `.tgp-grow` and `.tgp-navrow`
  (design 2). The options keep the role's floor alone.
- **The filter picker carries the shape.** In `TorFilterPicker.vue`:
  the fill rules (`.tfp-type`, `.tfp-tag`, `.tfp-prefix` on a field
  row's hover and active fills; `.tfp-savedfilter` on a saved row's
  hover; `.tfp-navcount` on a not-active nav row's hover; the dimmed
  row's label on its hover), the dim count's opacity rule dropped; the
  row `button`s `role="option"` with the row id and `aria-selected`,
  the `li`s presentational, the head's group, labelling and id gone;
  one coarse block for `.tfp-navrow` and the saved list's `.tfp-row`
  (design 3).
- **The pins.** The P1 cells gain the body's geometry; the P3 cell
  gains the gallery's and the nav's rows; the filter picker gets its
  cells (the axe scans over its own panel, the token reads, the boxes
  and taps at touch); one unit describe for the filter picker's DOM
  (design 4).
- **Two styleguide hunks.** "The grouping levels" (the body, the rows)
  and "A11y floors" (the stacked-row law, the sibling's three) (design
  6).
- **No token, wire, grammar, migration, engine or card change.** Not
  breaking. `TorPopover.vue`, `TorFilter.vue`, `TorGroupLevels.vue`,
  `base.css`, `tokens.css`, `brand.css`, `web/tests/designLaw/*` and
  `DESIGN.md` are untouched.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: MODIFIED requirement "Grouping levels are one
  primitive" (the main spec's block at `684c9e5c` byte-exact plus,
  as insertions: the body's law in the requirement's text, the floor on
  every other row of the picker, the scenario "The narrow picker keeps
  the row's name" extended with the body's geometry and the note's
  room, and one scenario added, "Every row of the picker is its own
  target at touch"; zero words removed, five base lines re-wrapped at
  the spans' edges). MODIFIED, not ADDED: the requirement is the
  picker's own home, as the brief names it.
- `web-ui-query-builder`: MODIFIED requirement "One filter component,
  every surface" (the main spec's block byte-exact plus: the field
  picker's laws, and three scenarios added: "A filled row's quiet text
  reads the secondary tier", "The listbox's options are the row
  buttons" and "Every row of the picker is its own target at touch").
  THE HOME, found: the requirement names `TorFilter`, whose field
  picker `TorFilterPicker` is, and its scenario "Settings-defined
  fields only" is the field picker's own; no other requirement names
  the picker.

## Impact

- **Code (by symbol; five zones, design 5):** Z1
  `web/src/components/filter/TorGroupByPicker.vue` (`.tgp-pop`; the
  coarse block); Z2 `web/src/components/filter/TorFilterPicker.vue`
  (the listbox's template; the fill rules, the dim rule, the coarse
  block); Z3 `web/tests/journey/ds-runs-narrow.e2e.ts` (the P1 and P3
  cells extended; the filter picker's cells); Z4
  `web/tests/torFilter.spec.ts` (the DOM describe); Z5
  `web/STYLEGUIDE.md` (two hunks).
- **Pins and mutants (design 4):** four pins; the mutants named per
  pin (`width: 100%` back; the margin dropped; the coarse rule dropped
  and `.tor-hit` worn instead; the fill rules, the saved-row rule, the
  dim rule and the role mutants; the opacity back).
- **Docs:** `web/STYLEGUIDE.md` rides the change (design 6).
- **The order:** none. No change is open (`openspec/changes/` holds the
  archive alone); no in-flight change touches a zone.
- **Measured, not assumed:** this lane built nothing; every figure is
  the CSS's arithmetic or a record's measure (design's basis). The lane
  measures first and reports any that moves.

## Deferred

- **The Saved pane's dangling references.** While the filter picker's
  Saved pane shows, `#tfp-list` is absent and the search's
  `aria-controls` and every nav row's still name it: axe's
  `aria-valid-attr-value` (serious) by the engine's own `idrefs`
  validation. Pre-existing, not one of the three; the saved-row cell
  logs it, never gates it. The candidate shape: the references worn
  while the listbox renders, `aria-expanded` false while the Saved pane
  shows. The sibling's next change; never dropped.
- **The filter picker's card at a phone width, read off the style and
  NOT measured:** `.tfp` caps at the viewport less 48 and `.torf-pop`
  caps alike while padding 12 and bordering 1: by the CSS the content
  would overrun its card's right edge by 26 px at 390. The cause is not
  the group-by picker's (no negative margin, a token width). The
  sibling's next change measures it first.
- **The dead narrow variant.** `.tfp-navstrip[role="tablist"]` over
  un-roled `.tfp-navchip` buttons: `narrow` is passed by no host, so it
  never renders; if it ever did, `aria-required-children` would red.
  The daily micro's (A13), with its removal or its roles.
- **The compact buttons of the button family at touch.** The star
  row's `.tgp-starbtn` and `.tgp-starsave` (26 px) and the value step's
  commit `.tfp-commit-btn` (28 px): standalone buttons, `.tor-hit`'s
  own class, not among the three findings. The pickers' next change.
- **`aria-selected` tracks the keyboard's cursor, not the pick** (the
  archived code review's OBS-1): a ruling for the pickers' next
  change, still open, not this change's.
- **A grouped listbox in the APG's shape** (the archived proposal's
  Deferred): unchanged, recorded so the next picker work finds it.
