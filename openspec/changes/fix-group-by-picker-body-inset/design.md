# Design: fix-group-by-picker-body-inset

Basis: the master's brief (quoted whole in the proposal), read against
HEAD `684c9e5c`: the archived `fix-group-by-picker-a11y` (its proposal's
Deferred, its design 1 and 3, its delta, its tasks) and its records
under `_work/briefs/` (the spec pre-reviews, rounds 1 and 2; the code
pre-review; the flash UI pre-review) with the ledger's entry on R2's
reach; `TorGroupByPicker.vue` and `TorFilterPicker.vue` whole (template
and style); `TorPopover.vue` (the card `.tor-pop`, `panelStyle`); the
S6b "eat the padding" grammar in its landed instances
(`TorToolbarMore.vue`'s `.pop.menu`, `MilestoneRowMenu.vue`,
`TorFilterQuickChips.vue`'s `.tqc-pop`, `HistoryKeyPicker.vue`'s
`.hkp-pop`, `RunSwitcher.vue`'s `.rs-pop`, `DashboardTabs.vue`'s
`.more-pop`); `TorFilter.vue`'s `.torf-pop` (the sibling's card);
`base.css` (the coarse floor's `:is()` group, the button family,
`.tor-hit`); `TorGroupLevels.vue` (the chip's own coarse rule);
`tokens.css`, `brand.css`; DESIGN.md ("Filter geometry");
`web/STYLEGUIDE.md` ("The grouping levels", "A11y floors"); the main
spec's "Grouping levels are one primitive" and `web-ui-query-builder`'s
"One filter component, every surface"; L21 and L22's grammar
(`web/tests/designLaw/laws.ts`, `scan.ts`); axe-core 4.14.1 as installed
(`aria-valid-attr-value`'s `idrefs` validation, read for the sibling's
Saved pane); the journeys (`ds-runs-narrow.e2e.ts`: the F7 leg, the P1
to P3 cells and their helpers; `helpers.ts`) and the unit specs
(`torGroupByPicker.spec.ts`'s P4 describe; `torFilter.spec.ts`'s
`mountFilter` and `openPicker`). NO BUILD AND NO MEASURE RAN IN THIS
LANE (a spec-only brief): every figure below is the CSS's own
arithmetic on the tokens, or a record's measured figure named as
which; the lane measures first and reports any that moves.

## 1. The body fills its card's padding box

THE CAUSE, in one sentence: `.tgp-pop` declares `width: 100%`, which
resolves against the card's CONTENT box, and a negative margin shifts
a box without widening it, so the body is the content box (the card
less its 12 px padding and 1 px border a side) slid 12 px left over
the padding. The card is `.tor-pop` with `padding: var(--tor-space-3)`
and a 1 px border, `box-sizing: border-box` (the global reset), its
width `panelStyle`'s `min(480px, calc(100vw - 16px))`. Before S6b
(`635e4877`) `.tgp-pop` was the popover itself (480 wide, its own 12
px padding and border: a 454 content box); the migration moved the
surface to TorPopover and wrote the house "eat the padding" grammar on
the content (`margin: calc(var(--tor-space-3) * -1)`) but added
`width: 100%` with it, which keeps the 454 and shifts it: 1 px from the
left border, a 24 px strip at its right. The grammar's other
search-plus-rows instances of the filter family (`.tqc-pop`, `.hkp-pop`) carry
the margin and NO width: a block-level box with `width: auto` under
negative side margins fills the containing block's PADDING box.

THE ARITHMETIC (the card less 2 for the padding box; the list is the
body less the nav column 152 and the gap 8; the none row's room for its
name and note is the list less its 16 px padding, its 12 px mark and
its two 8 px gaps; "No grouping" measures 76 and its note 122, the
landed F7 measures):

| | 390 | 360 | 1440 |
|---|---|---|---|
| the card | 374 | 344 | 480 |
| today: the body (the content box, slid left) | 348 | 318 | 454 |
| today: the body's gaps in the card, left / right | 1 / 25 | 1 / 25 | 1 / 25 |
| today: the list | 188 | 158 | 294 |
| today: the note's room (122: whole) | 68 | 38 | 174: whole |
| ruled: the body (the padding box) | 372 | 342 | 478 |
| ruled: the gaps, left / right | 1 / 1 | 1 / 1 | 1 / 1 |
| ruled: the list | 212 | 182 | 318 |
| ruled: the note's room | 92 | 62 | 198: whole |

So at 360 the note keeps 62 where it kept 38: the yield reads past its
first word where today it reads "One …" (the records' own figure: "at
360, 62"). At 390 it keeps 92 against 68; at 1440 the note is whole as
today. A field row carrying a key and a draft tag (the opus
reconfirmation's P2-2: its kind note cut to "t…") gains the same 24.

THE RULING: drop `width: 100%` from `.tgp-pop`; the negative margin
stays, and the body's `auto` width fills the card's padding box, one
border's width inside each side. This is the house grammar as its
siblings wear it, minus the one declaration that broke it; the
archived records queued exactly this shape ("a block-level box with
`width: auto` under the negative side margins fills the padding box").
THE LOOK, stated so the UI review reads it on purpose: the search
input and the rows sit flush with the card's border on every side
(the `.tqc-pop` and `.hkp-pop` look, landed in S6b and reviewed then);
the input's 6 px corner, centred a border's width in from the card's
inner arc, reaches about 7.4 px from the card's outer corner against
the border's own 8: within the border line, so nothing paints outside
the card. The gallery keeps its own 8 px inset
(`.tgp-gallery`'s padding): its rows stood 8 px in from the body's
edge before and do so still. The nav column token, the gap, the row
height law and the picker's placement (`bottom-start`, the 8 px
gutters) do not move; F7's law stands (the name whole, the note yields
inside the row, its clip paint alone).

NOT TAKEN. Dropping the margin and keeping the body in the content box
(the sibling `TorFilterPicker`'s look: a 12 px gutter): it mends the
hug and not the width, the body 348 / 318 as today and the 360 yield
still "One …": the brief's lever unpulled. Wearing an own inset under
the eaten padding (`padding: var(--tor-space-1)` or `-2`, the
`TorToolbarMore` rows' and the `.more-menu`'s shape): the filter
family's search-plus-rows siblings wear none (the run switcher's
`.rs-pop` keeps 4 px, the dashboards' `.more-menu` 8: the grammar is
split), and it hands back 8 or 16 px of the
list (the note 84 or 76 at 390, 54 or 46 at 360); the numbers are here
for a fold, should the UI review read the flush input as a defect. A
wider card (`TorPopover`'s `:width` 480 to the sibling's 506): the
card's width law is the popover's, not this change's. A shorter note:
`dimNote('')` is the main spec's own quote.

## 2. Every row of the picker is its own target at touch

THE CAUSE. `.tgp-grow` (the gallery's rows) and `.tgp-navrow` (the
nav's) are `button`s with no role and `height: var(--tor-filter-picker-row-h)`
(32). `base.css`'s coarse floor is one `:is()` group of FIELDS and LIST
ROWS keyed by role or tag (`[role='option']` among them): "THE BUTTON
FAMILY takes NO own-box floor", and neither row wears `.tor-hit`. So at
a coarse pointer they paint 32 and hit 32 while the options beside
them paint 44 (the archived round-2 spec pre-review's N4, measured:
`.tgp-grow` picked alike and `.tgp-navrow` active and dim alike, 32 at
touch, no role, no `.tor-hit`; the flash UI pre-review's findings
alike).

WHY NOT `.tor-hit`. The extension is a transparent `::before` 44 px
tall centred on the control, reaching "into the row's own gaps and
clamping at a clipping ancestor or a later sibling (DOM order wins the
overlap)" (`base.css`'s own words). On 32 px rows at a 1 px gap the
later sibling's band takes each interior row's own bottom 5 px: the
archived change's fix round MEASURED it on a replica (the ledger's
entry): 33 first and interior, 38 last, 28 under the sticky head, a
tap there landing on the NEXT row. The gallery adds its clipping
scroller (`overflow-y: auto`, a capped height). The lane-worker law
says the same (a hit area is measured, never read off a style).

THE RULING: the box floor, by the picker's own coarse rule. One block
in `TorGroupByPicker.vue`'s style, `@media (pointer: coarse)`, puts
`min-height: 44px` on `.tgp-grow` and `.tgp-navrow`. A `min-height`
clamps a declared `height` whatever the cascade, so under a coarse
pointer the gallery's and the nav's rows PAINT 44 tall, their box both
the hit target and the visual, as the options do through their role;
32 on a fine pointer (the row height law, `--tor-filter-picker-row-h`).
The precedent is the grouping chip's own coarse rule
(`TorGroupLevels.vue`: `.tgl-chip { min-height: 44px }`, the
STYLEGUIDE's "A11y floors": a control opts into the BOX floor under
its own coarse rule, and `base.css`: a surface opts into `min-height:
44px` under its OWN coarse rule, never from the sheet). THE LAW,
stated once: a stacked row that is a control takes the box floor, by
its role where it has one and by its component's coarse rule where it
has none, never a hit inset between stacked rows. The nav's scroller
(`max-height` 420) and the gallery's own cap scroll as before; the
rows do not overlap (each box is its own).

WHAT STAYS: the options' floor is the role's alone (design 3 of the
archived change; this rule does not name them); the rows' fills,
their text tiers, the keyboard walk, every testid; the fine-pointer
density at every width (the visual baselines: none opens the picker).

## 3. The sibling carries the shape

`TorFilterPicker.vue` (the unified filter picker, `TorFilter`'s field
list) wears the markup and the muted quiet text the archived change
fixed in the group-by picker. THE THREE, VERBATIM, class by class:

- **The fills (the muted-on-fill law, L21).** `.tfp-type`, `.tfp-tag`
  and `.tfp-prefix` read `--color-text-secondary` on `.tfp-row`'s
  `:hover` and `.active` (the picker has no picked field row); the
  saved row's filter text (`.tfp-savedfilter`, its gallery row's kin)
  on the saved rows' `:hover`; the nav count (`.tfp-navcount`) on
  `.tfp-navrow:not(.active)`'s `:hover` (the active row keeps
  `--color-nav-item-text-active`); the dimmed nav row's label on its
  `:hover` (its dim rule is declared after the hover at equal
  specificity: the archived R3). `.tfp-mark` keeps muted (the 3:1
  non-text law); `.tfp-key` inherits its row's colour.
- **The roles.** The row `button` carries `role="option"`, the row id
  (`tfp-row-${i}`) and `aria-selected`; the `li`s round the rows, the
  section heads and the no-match note carry `role="presentation"`; the
  head's `role="group"` and `aria-labelledby` leave (that group wrapped
  the head alone), and with them the head's `id` (`tfp-sec-${si}`:
  nothing reads it, the archived code review's OBS-2 class, not carried
  forward). `ul#tfp-list`, its name ("Fields"), the combobox's
  `aria-controls`, `flatRows`, `onSearchKeydown`'s scroll-into-view
  (the ids move with the rows), every testid and the inset ring stay.
- **The floor.** The options paint 44 at a coarse pointer through the
  role (the floor moves from the 44 px `li` round a 32 px row to the
  row button), 32 on a fine pointer.

WHAT CARRYING IT SURFACES, RULED HERE (two items, each forced by a
cell the carried pins need):

- **The dimmed count's opacity (L22).** `.tfp-navrow.dim .tfp-navcount
  { opacity: 0.6 }`: L22's ban ("quieter text picks a lower token,
  never opacity < 1") that its grammar cannot see (the opacity sits in
  a block apart from the count's font). By the WCAG formula on the
  composites the faded count reads about 3.3:1 at rest in dark and
  2.5:1 in light (under 4.5: a fail at REST in each theme, not only on
  a fill), and about 2.7:1 with the secondary tier under it on the
  dark hover fill; the muted tier unmuted reads 6.3:1 at rest in dark.
  The group-by picker's dimmed row has no such rule (its label and
  count read the muted tier). RULED: the rule is dropped; the dimmed
  row's count reads the muted tier as its label does, and on the row's
  hover fill the secondary tier through the not-active rule above.
- **The nav's and the saved rows' floor.** `.tfp-navrow` and the saved
  pane's `.tfp-row` (buttons with no role, 32 px at touch) are the
  sibling's own instance of finding 2: the same coarse rule
  (`min-height: 44px` under `@media (pointer: coarse)`), scoped to the
  nav rows and the saved list's rows alone so the options' floor stays
  the role's and the role's mutant keeps its bite.

NOT TAKEN. The saved pane as a second listbox (its rows are buttons
that apply at once, and the combobox's walk never reaches them: the
group-by picker's gallery rows stayed buttons too). The dead narrow
variant (`.tfp-navstrip[role="tablist"]` over un-roled `.tfp-navchip`s:
`narrow` is passed by no host): untouched, the daily micro's if it
ever renders (the proposal's Deferred). The Saved pane's dangling references: DEFERRED with its finding (design 3's tail and the proposal); the no-match search's empty listbox (axe aria-required-children, critical: pre-existing): DEFERRED, queued as fix-filter-picker-empty-listbox with the Saved pane's, one change.

THE SAVED PANE'S REFERENCES, DEFERRED WITH THE FINDING. While the
Saved pane renders (`navKey === 'saved'` at rest, a saved filter
existing) `#tfp-list` is absent, and the search's `aria-controls` and
every nav row's still name it: axe's `aria-valid-attr-value` (serious),
by the engine's own `idrefs` validation (an id that resolves to nothing
is invalid unless `aria-expanded` is `false` or `aria-haspopup` set).
Pre-existing; not one of the three; the saved-row cell LOGS it, never
gates it (the archived stance: any other rule's finding is reported).
The candidate shape for the sibling's next change: the references worn
while the listbox renders, `aria-expanded` false while the Saved pane
shows.

## 4. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| P1 | journey, `ds-runs-narrow.e2e.ts` (the P1 cells: 390 touch, 360 touch, 1440) | The card's box (`.tor-pop`) and the body's (`.tgp-pop`): the body's width equals the card's less 2 (within 0.5), its left edge one border's width inside the card's left and its right the same inside its right (the gaps equal); the list's client width equals the body's less 160; the none row's note keeps at least 88 px at 390 and 58 at 360, its scroll box still over its client box (clipped), whole at 1440; the name whole; the row's and the list's scroll boxes equal their client boxes (the landed reads, kept) | `width: 100%` back: the body 24 narrow, its gaps 1 and 25, the note 38 at 360; the margin dropped with the width `auto`: the body 24 narrow and centred (gaps 13 and 13) |
| P2 | journey, the P3 cell extended (390 touch, 360 touch; 1440) | Every `.tgp-grow` and `.tgp-navrow` paints at least 44 tall at touch (its `min-height` 44 px) and 32 at 1440; the sweep over each row's painted box lands on THAT row at every point; a tap 1 px inside a nav row's bottom edge selects that group (the list reads its head) and a tap 1 px inside a gallery row's bottom edge applies its grouping (the URL carries it, the panel closes) | the picker's coarse rule dropped: 32 at touch, the bottom-edge taps landing on the next row or nothing; `.tor-hit` worn instead: the interior rows' sweeps miss their bottom 5 px |
| P3 | unit, `torFilter.spec.ts` (a new describe at the file's end) | The filter picker's DOM after open: `#tfp-list` a listbox named "Fields", the search's `aria-controls` resolving; every `filter-picker-field-*` testid on a `BUTTON[role="option"]` carrying `aria-selected` and its row id `tfp-row-N`, inside an `li[role="presentation"]`; no `li` under the listbox carrying `group` or `option`; the head's `li` presentational, no `aria-labelledby`, its `p` without an id; no `[role="option"]` containing a `button`; a no-match search's note inside an `li[role="presentation"]`; Enter on the search with the cursor on a row opens that row's value step | the three role mutants (a head's `group` back; `option` back on a `li`; the note's `li` bare), red without a server; the id left on the `p` |
| P4 | journey, the filter picker's cells (390 touch, dark and light; 1440 light): `scanPanel` over `[data-testid="filter-popover"]` | `color-contrast`, `aria-allowed-role`, `nested-interactive` and `aria-required-children` zero at every impact level: at open (the no-match cell LOGS `aria-required-children`: the listbox holds no option: never gates it); the cursor on a registry row (`build.name` on Test runs; the draft-tag cell on the run view's results filter, `label.platform`, at 1440 dark: Test runs' filter context has no Label group and the results filter's `+` is not clickable at 390); a search that dims nav rows with the pointer on a dimmed one (its label and count secondary, the count's opacity 1); the Saved pane with the pointer on a saved row (its filter text secondary; a saved filter made for the cell); a no-match search; the light theme at rest. Each quiet text's computed colour equal to the secondary token on its fill (the active nav count its active text colour). The options, the nav rows and the saved rows at least 44 tall at 390 touch (an option's `min-height` the role's), 32 at 1440; a tap 1 px inside a nav row's bottom edge selects its group | the fill rules dropped (the dark cells red at 3.68); the saved-row rule dropped; the dim rule dropped; the opacity back (the dimmed count reds at rest in each theme and on the dark hover fill); the coarse rule dropped (the nav and saved rows 32 at touch); the role off a button (its row 32 at touch, the role rules red) |

A9: the mutants run on the shared caches and are logged. A4: the
mechanics are the implementer's; the hazards: (1) the journey seed
carries no saved filter, so the saved-row cell makes one (the filters
API or the save popover: the lane's choice, the count reported); (2)
the Saved pane's dangling references (Deferred) are logged by the scan, never gated, and so is the no-match cell's `aria-required-children` (the listbox holds no option: pre-existing, queued); (3) the scans filter no impact (the gate's
serious-only habit would pass `aria-allowed-role`), the theme is set
through the app's own key with `data-theme` asserted before each scan,
and the incomplete channel is read with the landed guard (the need
parsed off axe's `"4.5:1"`); (4) the boxes are read after the entrance
(the cells run reduced motion: the scale is off) with
`getBoundingClientRect` against the card's own; (5) the sweep reads
`elementFromPoint`, the corners past the 6 px control radius (the
landed P3's form); (6) the filter picker has no none row (it is the group-by picker's
own): the shape pin keys the `filter-picker-field-*` testids alone.

## 5. Zones and the landing order

| Zone | Files | Findings |
|---|---|---|
| Z1 the group-by picker | `web/src/components/filter/TorGroupByPicker.vue` (`.tgp-pop`; one coarse block) | 1, 2 |
| Z2 the filter picker | `web/src/components/filter/TorFilterPicker.vue` (the listbox's template; the style's fill rules, the dim rule, one coarse block) | 3 |
| Z3 the journeys | `web/tests/journey/ds-runs-narrow.e2e.ts` (the P1 cells extended; the P3 cell extended; the filter picker's cells; `scanPanel` taking its panel) | P1, P2, P4 |
| Z4 the unit pin | `web/tests/torFilter.spec.ts` (a describe at the end) | P3 |
| Z5 the styleguide | `web/STYLEGUIDE.md` ("The grouping levels", "A11y floors": two hunks) | docs |

Untouched: `TorPopover.vue`, `TorFilter.vue`, `TorGroupLevels.vue`,
`base.css`, `tokens.css`, `brand.css`, `DESIGN.md`,
`web/tests/designLaw/*` (L21's and L22's lists stay EMPTY). The order:
none; no change is open (`openspec/changes/` holds the archive alone).

## 6. Docs riding the change

`web/STYLEGUIDE.md`, "The grouping levels", gains after its picker
sentences: THE PICKER'S BODY FILLS ITS CARD (the content eats the
card's padding and takes the padding box whole: no width under the
negative margin) and EVERY ROW IS ITS OWN TARGET AT TOUCH (the options
through the role, the gallery's and the nav's rows through the picker's
own coarse rule: the box floor, never a hit inset between stacked rows)
(fix-group-by-picker-body-inset). "A11y floors" gains the law's
sentence: a stacked row that is a control takes the box floor, by its
role or by its component's own coarse rule, never `.tor-hit` (a later
sibling's band eats the inset); the unified filter picker wears the
grouping picker's three laws (its fills, its options as the row
buttons, its floor). The two MODIFIED requirements are the spec's doc.

## 7. The review tiers

The spec review: opus (hard rule 2), round 1 and any round with a logic
change; re-checks on sonnet (A6). The code review: sonnet (product
code: two product components' CSS and one template), re-checks on
sonnet (A6). The UI review: opus (hard rule 8): the body renders
differently at EVERY width (the add picker open at 1440, 390 touch and
360 touch, both themes, the none row active; the flush input read on
purpose), and the rows at the phone tier (the gallery's and the nav's
rows 44 beside the options' 44); the filter picker's cells at 390
touch and 1440, both themes, the dimmed nav row under the pointer
before and after a search. Code and UI in parallel on one commit (A10).
