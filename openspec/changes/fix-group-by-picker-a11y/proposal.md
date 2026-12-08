# Fix the group-by picker's accessibility: the filled row's quiet text, the listbox's options, the note's yield ruled

## Why

THE MASTER'S BRIEF, verbatim: "THE FINDINGS (opus, P-1 to P-3 in
`_work/briefs/ui-review-fix-popover-wrapper-overhang.opus.md`; the
group-by picker `web/src/components/filter/TorGroupByPicker.vue`): P-1
(P2): at 390 and 360 the "No grouping" tile's subtitle reads "One flat
lis…" (`.tgp-type`, an ellipsis; the card 374 or 344 wide; 820 and 1440
whole; every option row whole). P-2 (P1 for a11y, pre-existing): in the
dark theme `.tgp-type` ("One flat list, no groups") on the No grouping
tile's hover or selected background reads 3.67:1 (`#a2afae` on
`#465050`, 12 px) against 4.5 required. P-3 (P2):
`li.tgp-sec[role=group]` gives `aria-allowed-role`, and the option `li`s
hold focusable buttons (`nested-interactive`). READ FIRST: the landed F7
law (the picker's row keeps its NAME whole at 390; the note YIELDS before
the name: the ellipsis on the note may be the designed yield: RULE on it
with the design tokens, `DESIGN.md`, `web/STYLEGUIDE.md` "The grouping
levels", and the contrast law for the dark theme); the design-system
requirement "Grouping levels are one primitive" (the picker's placement
and rows) for the MODIFIED block. Each finding gets its scenario and pin
(axe for P-2 and P-3; a measure for P-1); symbols, not line numbers; A4."

The three findings were recorded by the opus UI review of the landed
`fix-popover-wrapper-overhang` as PRE-EXISTING (not that change's): the
review's check 6 read the card 374 wide at 390 and 344 at 360 with every
option row whole and one tile subtitle ellipsized; its check 12 (axe,
scoped to the panel, every touch cell) read `aria-allowed-role` x1,
`nested-interactive` x2 or x4 and, in the dark theme in some cells,
`color-contrast` x1. All three live in `TorGroupByPicker.vue`'s template
and style alone: no token, no engine, no host.

THE RULINGS (design 1 to 3). P-1 is F7's designed yield, not a defect:
the landed law (`fix-grouping-control-and-defect-head`, design 5 / D6)
ruled that the row keeps its name and its note yields with an ellipsis,
because the two other shapes (the note stacked under the name; a single
column under 640) each move a law (the 32px row, the picker's nav column
of `--tor-filter-picker-nav-w` 152). P-1 ADDS the yield's boundary as a
pin: at 360 as at 390 the clipped note stays inside the row and its whole
words stay in the option's accessible name, and at 1440 the note reads
whole (at 360 the note reads "One …" on the measured geometry, design 1:
the name whole, the note yielding; the body's width is Deferred, not
widened here). P-2 is the muted-on-fill law (L21: "on a fill, text steps to
secondary") unapplied to the picker's rows; the dark active fill measures
3.68:1 under the muted tier and 4.57:1 under the secondary one, and the
step reaches the dimmed nav row's label and the picked gallery row under
the pointer (design 2). P-3 is the listbox's shape: the options become
the row buttons and the list items presentational, a shape axe's own
standards accept at every impact level. With it the pre-existing floor
gap at touch CLOSES: under a coarse pointer the options paint 44 tall
through the role's floor (`base.css`'s own list-row family for a row
that is a control: one law, the house's own rule, no gap technique;
32px under a fine pointer), where today the option's touch target is
its 32px painted box and the 12px blank under each row taps nothing
(design 3).

## What Changes

- **P-1: the note's yield is ruled the designed one; nothing moves.**
  `.tgp-name`, `.tgp-type` and `.tgp-key` keep F7's rules; the note's copy
  (`dimNote('')`, "One flat list, no groups") stays. The landed scenario
  "The narrow picker keeps the row's name" gains its boundary (design 1).
- **P-2: a filled row's quiet text reads the secondary tier.** In
  `TorGroupByPicker.vue`'s style the muted text a row paints on its fill
  steps to `--color-text-secondary` on that fill, by row kind: the field
  row's note, draft tag and registry key prefix (`.tgp-type`, `.tgp-tag`,
  `.tgp-prefix`) on `.tgp-row`'s hover, active and picked fills; the
  gallery row's key and template tag (`.tgp-gkey`, `.tgp-gtag`) on
  `.tgp-grow`'s hover and keyboard focus; the nav row's count
  (`.tgp-navcount`) on `.tgp-navrow`'s hover (the active row unscoped);
  the dimmed nav row's label on its hover; a picked gallery row's picked
  pair under the pointer (design 2). The mark's glyph keeps
  muted (the 3:1 non-text law; 3.68 measured) (design 2).
- **P-3: the options are the row buttons.** In the template the row
  `button` carries `role="option"`, the row id and `aria-selected`; the
  `li`s round the rows, the section heads and the no-match note carry
  `role="presentation"`; the head's `role="group"` and its
  `aria-labelledby` leave (the group wrapped the head alone: it named no
  option). The listbox keeps its id (the combobox's `aria-controls`), the
  keyboard walk keeps the row ids, every testid, the inset ring (L14)
  and the row height law stay on a fine pointer (design 3); under a
  coarse one the options paint 44 tall through the role's floor, the
  house's own list-row family, every tap on a row landing on that row.
- **The pins.** One journey leg extends (the F7 measure at 360 and 1440,
  the row's and the list's scroll boxes, the option's accessible name, and the option's box and hit at touch); one scoped axe scan over the open panel, EVERY impact level, in the
  dark theme's fail cells and the light theme at rest (P-2 and P-3); one
  unit pin on the DOM's roles (design 4).
- **One styleguide sentence.** `web/STYLEGUIDE.md`'s "The grouping
  levels" passage names the picker's three laws (design 6).
- **No token, wire, grammar, migration, engine or host-markup change.**
  Not breaking. `TorPopover.vue`, `TorGroupLevels.vue`, `lib/groupDims.ts`,
  `brand.css`, `tokens.css` and `DESIGN.md` are untouched.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: MODIFIED requirement "Grouping levels are one
  primitive" (the main spec's block at `bbdbd226` byte-exact plus: one
  sentence of the body extended with the yield's boundary, the
  muted-on-fill law for the picker's rows (the active and dimmed nav rows
  and the picked gallery row named) and the listbox's shape (the
  options' 44px paint under a coarse pointer, 32 under a fine one); the
  scenario "The narrow picker keeps the row's name" extended to 360, the
  row's box, the accessible name and 1440; two scenarios added, "A filled
  row's quiet text reads the secondary tier" and "The listbox's options
  are the row buttons"). MODIFIED, not ADDED: the requirement is the
  picker's own home, as the brief names it (the wrapper-overhang change
  did the same for the popover engine). The requirement's other
  scenarios, its focus-return laws and its 44px floor are untouched.

## Impact

- **Code (by symbol; four zones, design 5):** Z1
  `web/src/components/filter/TorGroupByPicker.vue` (the `#tgp-list`
  listbox's template: the none row, the section heads, the option rows,
  the no-match note; the style's fill rules for `.tgp-row`, `.tgp-grow`
  and `.tgp-navrow`); Z2 `web/tests/journey/ds-runs-narrow.e2e.ts` (the
  F7 leg extended; the axe cells); Z3 `web/tests/torGroupByPicker.spec.ts`
  (the DOM pin); Z4 `web/STYLEGUIDE.md` ("The grouping levels": one
  hunk). `TorFilterPicker.vue` is NOT in a zone (Deferred).
- **Pins and mutants (design 4):** four pins; the mutants that red them
  named per pin (`flex: none` back on the note; the note's clip let
  paint; the fill rules, the dim rule and the picked-pair rule dropped; `role="group"` back on a head; `role="option"` back on a `li`; the note's `li` bare; the current shape back at touch: the row 32).
- **Docs:** `web/STYLEGUIDE.md` rides the change (design 6).
- **The order:** none. No in-flight change touches Z1 to Z4
  (`fix-popover-wrapper-overhang` landed at `bbdbd226` and edited none
  of them: its record names `TorGroupByPicker.vue` among the files that
  "need no edit"; its archive, `6b7b98ad`, touched `openspec/`
  alone).

## Deferred

- **The sibling picker carries the same three findings.**
  `web/src/components/filter/TorFilterPicker.vue` (the unified filter
  picker) wears the identical markup (`li.tfp-sec[role="group"]`,
  `li[role="option"]` round a focusable `button`) and the same muted
  quiet text (`.tfp-type` and its kin) on `.tfp-row`'s hover fill: the
  same two axe findings and the same 3.68:1 dark pair. OUT OF THIS
  CHANGE'S ZONE: the brief names `TorGroupByPicker.vue` alone. Carried to
  its own change (or the polish change) with this change's shape; never
  dropped.
- **L21's grammar cannot see these fills.** The law's own comment rules
  conditional fills "outside the audit's measured class" (a quarter-second
  hover wash), and its template arm reads static `class` attributes alone
  (the `picked` class arrives through `:class`). The picker's `.active`
  row is no quarter-second wash (the keyboard's cursor stays while the
  list has it) and its `.picked` row is at rest; widening the grammar is
  the design system's own change (`web/tests/designLaw/scan.ts` is not
  in a zone). Until then the journey's axe scan is this picker's gate.
- **A grouped listbox in the APG's shape** (a `div[role="listbox"]` over
  `ul[role="group"]` rows, each naming its options): a restructure of the
  list's DOM and the sticky heads' scoping for a semantics the current
  markup never had (the `group` wrapped the head alone). Not this
  change's; recorded so the next picker work finds it.
- **The picker's body is 24 px narrower than its card and hugs its left
  border.** `.tgp-pop` declares `width: 100%` under its negative margin
  (`margin: -12px`): the body is the card's CONTENT box shifted over the
  padding (measured at 390: the body at x 9, 348 wide, in the card at x 8,
  374 wide), so the search input and the rows sit against the left
  border with a 24 px strip at their right, and the list reads 188 where
  the padding box would give 212 (the note 68 where it would give 92; at
  360, 62). This is why the 360 yield reads "One …". QUEUED as its own fix
  after this change (the spec pre-review's O1: a block-level box with
  `width: auto` under the negative side margins fills the padding box; a
  candidate for the polish change; the sibling `TorFilterPicker` likely
  alike). NOT widened here: P-1's yield stands as designed until then.
- **The gallery's and the nav's rows keep 32 px boxes at touch.** `.tgp-grow` and `.tgp-navrow` are buttons without a role: the floor's button family takes no own box and neither wears `.tor-hit` (measured at 390 touch: 32 and 32 beside the options' 44). A latent floor gap of the same family as the one this change closes; QUEUED with the body-inset fix for the picker's next change. Not this change's (the master's word).
