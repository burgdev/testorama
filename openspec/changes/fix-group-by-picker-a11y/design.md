# Design: fix-group-by-picker-a11y

Basis: the master's brief (quoted whole in the proposal), read against
HEAD `bbdbd226`: `TorGroupByPicker.vue` (the `#tgp-list` listbox, the
none row, the section heads, the option rows, the no-match note; the
style's `.tgp-row`, `.tgp-grow`, `.tgp-navrow` and their quiet
children); the landed F7 law (`fix-grouping-control-and-defect-head`,
design 5 / D6, its pin P8 in `tests/journey/ds-runs-narrow.e2e.ts`); the
main spec's requirement "Grouping levels are one primitive"; `DESIGN.md`
("Filter geometry", the semantic vars table, "Accessibility");
`web/STYLEGUIDE.md` ("The grouping levels", "The copy laws", "A11y
floors"); the muted-on-fill law L21 (`web/tests/designLaw/laws.ts`,
`scan.ts`; `brand.css`'s binding comment, "On FILLS muted was never
licensed"); axe-core (the lockfile's 4.14.1; the three rules read in a
4.11 copy of the engine's source, unchanged since: `aria-allowed-role`,
`nested-interactive`, `aria-required-children`, and the standards' role
tables); the review (`_work/briefs/ui-review-fix-popover-wrapper-overhang.opus.md`,
checks 6 and 12, P-1 to P-3).

## 1. P-1 ruled: the note's ellipsis is the designed yield

THE GEOMETRY (the review's measures and the tokens). The card is
`min(480px, calc(100vw - 16px))`: 374 wide at 390 and 344 at 360 (the
popover law's 8px gutters). `.tgp-pop` negates the card's padding
(`margin: calc(var(--tor-space-3) * -1)`), so the body is the card's
width. `.tgp-body` is the nav column (`--tor-filter-picker-nav-w` 152),
the gap (`--tor-space-2` 8) and the list (flex 1): 214 at 390, 184 at
360. The row's own padding (8 and 8), its mark (12) and its two gaps (8
and 8) leave 170 and 140 for the name and the note. "No grouping" at
`--tor-text-sm` measures about 76; "One flat list, no groups" at
`--tor-text-2xs` about 122 (F7's own measures). 198 does not fit 170: at
390 the note keeps about 94 px and reads "One flat lis…"; at 360 about
64. At 820 and 1440 the card is the whole 480, the list 320, the room
276: whole.

THE LAW ALREADY SAYS SO. F7's D6 weighed the two shapes that would make
the note whole and refused both as law changes: the note stacked under
the name moves the row height law (`--tor-filter-picker-row-h` 32, the
filter geometry every picker row wears, `DESIGN.md` "Filter geometry");
a single column under 640 moves the picker's columns (the nav token).
"The yield is the few lines the master's gate asks for": the name takes
its words as its basis, the note and the key shrink first and clip with
an ellipsis. The main spec carries it as a scenario ("its note yields
(clipped with an ellipsis), never "N…""). P-1 reads that scenario.

THE RULING. The ellipsis on the note IS the designed yield: P-1 is not a
defect and nothing moves. The design sources agree: the note is the
third thing a row says (STYLEGUIDE, "A PICKER ROW SAYS A THING ONCE": the
name, then the key, then the kind), the first to yield; it meets the
12px floor (`--tor-text-2xs`); the clip is paint alone, since a
`text-overflow` clip never edits text: the DOM keeps the whole words and
the option's accessible name (the row's content: "No grouping, One flat
list, no groups") carries them to assistive technology, which is where
the whole note matters and where the phone's sighted reader has the name.

WHAT P-1 ADDS: the yield's BOUNDARY, pinned (A4). The landed scenario
gains: 360 beside 390; the clipped note stays inside the row (the row
button's `scrollWidth` equals its `clientWidth`; the list's alike, so
nothing paints under the nav column); the option's accessible name is
the whole text; at 1440 the note reads whole (its `scrollWidth` no more
than its `clientWidth`), so the yield never becomes the rule.

NOT TAKEN. A shorter copy for the note (`dimNote('')` is quoted by the
main spec's own scenario, "No grouping, One flat list, no groups", and
the words say what the row does). A `title` with the whole text (the
copy laws licence `title` for truncated text on hover; the clip happens
on phones, where there is no hover). Hiding the note where it cannot fit
(an ellipsis says "more"; a blank says nothing) and no CSS hides by fit
without a container query the system has not licensed. The two shapes
D6 refused, for the reasons D6 gave.

## 2. P-2: the muted-on-fill law reaches the picker's rows

THE CAUSE. The picker's quiet text is muted at rest: `.tgp-type` (the
note and the kind) with `.tgp-tag` (the draft tag), `.tgp-prefix` (the
registry key's dotted prefix), `.tgp-gkey` and `.tgp-gtag` (the gallery
row's key and tag), `.tgp-navcount` (the nav row's count). The rows take
fills: `.tgp-row` on `:hover` and `.active`
(`--color-control-bg-hover`) and `.picked`
(`--color-accent-bg-subtle`); `.tgp-grow` on `:hover` and
`:focus-visible`; `.tgp-navrow` on `:hover` and `.active`
(`--color-nav-item-bg-active`). On those fills only `.tgp-name` steps
(`color: inherit`); the rest stay muted.

THE MEASURES (the WCAG formula on the composites; the dark active fill
is the review's own `#465050`, text-primary at 18.6 percent over the
overlay `#212c2c`):

| The pair | Dark | Light |
|---|---|---|
| muted on the hover / active fill (`#465050`; `#dfe3e3`) | 3.68 FAIL | 4.74 |
| secondary on it | 4.57 | 6.37 |
| muted on the picked fill (`#223f37`; `#e2eff0`) | 5.06 | 5.20 |
| secondary on it | 6.28 | 6.99 |

The dark active fill alone fails, which is the review's "x1 in dark in
some cells": the none row is `.active` in every cell (the picker opens
with `activeIdx` 0) and `.picked` where the grouping is empty, and the
later `.picked` rule wins the fill; the cells with a grouping read the
hover composite and fail, the cells without read the picked one and
pass.

THE LAW. `brand.css`: "On FILLS muted was never licensed — L21 (the
muted-on-fill law) owns that." L21 (`laws.ts`): "muted text only on the
four-step surface ramp; on a fill, text steps to secondary; quietness
comes from weight and size." `TorInput.vue`, `TorCodeEditor.vue` and
`DetectorEditor.vue` carry the step ("on the control fill, quiet text is
SECONDARY"). The keyboard's active row is not a quarter-second wash (the
cursor stays while the list has it) and the picked row is at rest: both
are L21's class.

WHY L21'S GATE PASSED IT. Its grammar rules conditional fills "outside
the audit's measured class" (the `CONDITIONAL` line in `scan.ts`) and
its template arm reads static `class` attributes alone; the rows'
`active` and `picked` classes arrive through `:class`. The ratchet reads
empty while the DOM reads 3.68. The journey's axe scan is this picker's
gate until the grammar widens (Deferred).

THE FIX. One step per row kind, the same declaration list the hover and
active rules already share: on `.tgp-row`'s `:hover`, `.active` and
`.picked` the `.tgp-type`, `.tgp-tag` and `.tgp-prefix` read
`--color-text-secondary`; on `.tgp-grow`'s `:hover` and `:focus-visible`
the `.tgp-gkey` and `.tgp-gtag`; on `.tgp-navrow`'s `:hover` the
`.tgp-navcount` (the `.active` nav row already reads
`--color-nav-item-text-active`). `.tgp-key` inherits its row's colour
and needs nothing. The mark's glyph (`.tgp-mark`) KEEPS muted: it is not
text, the 3:1 non-text law holds it (3.68 measured) and the step would
flatten it onto the name.

NOT TAKEN. Primary on the fills (L21's word is secondary; primary
flattens the note onto the name). A dark-only override (the law is
theme-agnostic and light already passes; one rule serves both). A token
change (the tokens serve every surface; the step is the picker's to
take). Widening L21 (the design system's change).

## 3. P-3: the listbox's options are the row buttons

THE CAUSE, by the engine's own standards. A `li` may take `menuitem`,
`menuitemcheckbox`, `menuitemradio`, `option`, `none`, `presentation`,
`radio`, `separator`, `tab`, `treeitem` and two document roles; `group`
is not among them, so the section head's `li[role="group"]` reds
`aria-allowed-role` (minor: the standing a11y gate reads serious and
critical only, which is why it never gated). The `option` role has
`childrenPresentational: true`, and `nested-interactive` (serious)
matches every element whose role has presentational children and fails
it when a focusable descendant sits below: each `li[role="option"]` round
its row `button` reds, once per option row in the panel.

THE LATENT ONE. `aria-required-children` (critical) walks a listbox's
owned children: an element whose role, implicit or explicit, is neither
`option` nor `group` is unallowed. The no-match note's `li` carries no
role, so its implicit `listitem` is unallowed the moment a search
matches nothing; the review's cells never searched an empty result.

THE FIX, the ruled shape. The row `button` takes `role="option"`, the
row id (`${testid}-row-${i}`) and `aria-selected`; the `li` round it
takes `role="presentation"`. `button` may take `option` (the standards'
table); a presentational `li` is TRANSPARENT to `aria-required-children`
and `aria-required-parent` (both walk with `noPresentational`, and the
option's listbox is found above it); an option button holds no focusable
child (its spans and glyph are not widgets), so it takes its content as
its name, as before. The section heads and the no-match note take
`role="presentation"` on their `li`s alike; the head's `role="group"` and
its `aria-labelledby` LEAVE: that group wrapped the head ALONE and named
no option (the options were its siblings), so no semantics are lost.

WHAT STAYS. The `ul#tgp-list` listbox and its name ("Grouping fields"),
the combobox's `aria-controls`, `flatRows` and the keyboard walk (the
ids move with the rows; `scrollIntoView` finds them), every testid (the
rows' `-field-` ids stay on the buttons), the inset ring (`.tor-ring-inset`
on the buttons, law L14), the row height law, the sticky heads' styling,
the rows' Tab stops and Enter.

NOT TAKEN. The `li` as the row with no button: the rows would lose their
Tab stops and their ring unless the combobox took `aria-activedescendant`
and a roving `tabindex`, a focus-model change no finding asks for. The
APG's grouped shape (`div[role="listbox"]` over `ul[role="group"]` rows
naming their options): a restructure of the list's DOM and the sticky
heads' scoping for a semantics the current markup never had (Deferred).
`role="none"` for `presentation`: the same to every rule here; the
engine's fixtures use `presentation`.

## 4. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| P1 | journey, `ds-runs-narrow.e2e.ts` (the F7 leg extended), 390 and 360 touch, one theme; 1440 | The none row: the name whole by the integers and by its box against its text (the landed reads); the note's `scrollWidth` over its `clientWidth` at 390 and 360 and not at 1440; the row button's `scrollWidth` equal to its `clientWidth` and the list's alike; the option's accessible name "No grouping, One flat list, no groups" | `.tgp-type { flex: none }` back: "N…" (the landed mutant); the note's `overflow: hidden` dropped: the clipped words paint and the row's scroll box grows |
| P2 | journey, the same file, the Test runs add picker open at 390 touch, the DARK theme (the fail cells) and the light theme at rest; axe scoped to `.tor-pop`, EVERY impact level | `color-contrast` zero in each cell: at open (the none row `.active`; `.picked` too where the grouping is empty); the cursor walked onto a registry row (its key and prefix printed); the pointer on a gallery row and on a nav row; and each named quiet text's computed colour equal to the row's secondary token in that state | the fill rules dropped (the muted colour stays on a fill): `color-contrast` reds in the dark cells at 3.68 |
| P3 | journey, the same cells' scans | `aria-allowed-role`, `nested-interactive` and `aria-required-children` zero: at open; with a search that matches nothing (the note); with a registry section's head in the list; Tab reaches a row and Enter on it picks | `role="group"` back on a head: `aria-allowed-role`; `role="option"` back on a `li`: `nested-interactive`; the note's `li` bare: `aria-required-children` |
| P4 | unit, `torGroupByPicker.spec.ts` (a new describe at the file's end) | The DOM after open: the `-field-` testids sit on `BUTTON[role="option"]` elements carrying `aria-selected`, each inside an `li[role="presentation"]`; no `li` under `#tgp-list` carries `group` or `option`; the head's `li` carries `presentation` and no `aria-labelledby`; no `[role="option"]` contains a `button`; a no-match search renders `.tgp-note` inside an `li[role="presentation"]` | the same three mutants of P3, red without a server |

A9: the mutants run on the shared caches and are logged. A4: the
mechanics are the implementer's; three hazards to honour: the scans
filter NO impact (the gate's serious-only habit would pass `aria-allowed-
role`); the dark cells set the theme through the app's own key (the
Allure `theme` key in localStorage, `useTheme.ts`) and assert
`data-theme` before the scan, as the review's probe did; the registry-row
cell reaches a row that prints a key (a scoped search such as `env.`
lists registry fields alone).

## 5. Zones and the landing order

| Zone | Files | Findings |
|---|---|---|
| Z1 the picker | `web/src/components/filter/TorGroupByPicker.vue` (the template's listbox; the style's fill rules) | P-1 (none), P-2, P-3 |
| Z2 the journeys | `web/tests/journey/ds-runs-narrow.e2e.ts` | P1, P2, P3 |
| Z3 the unit pin | `web/tests/torGroupByPicker.spec.ts` | P4 |
| Z4 the styleguide | `web/STYLEGUIDE.md` ("The grouping levels": one hunk) | docs |

Untouched: `TorPopover.vue`, `TorGroupLevels.vue`, `TorFilterPicker.vue`,
`lib/groupDims.ts`, `brand.css`, `tokens.css`, `DESIGN.md`,
`web/tests/designLaw/*`. The order: none; no in-flight change touches a
zone (the wrapper-overhang change edited none of them and its archive
touches `openspec/` alone).

## 6. Docs riding the change

`web/STYLEGUIDE.md`, "The grouping levels", gains after its picker
sentences: THE PICKER'S ROW KEEPS ITS NAME (fix-grouping-control-and-
defect-head, F7): the note yields with an ellipsis by design, inside the
row; on a row's fill its quiet text reads secondary (L21); the listbox's
options are the row buttons, the list items presentational
(fix-group-by-picker-a11y). The MODIFIED requirement is the spec's doc.

## 7. The review tiers

The spec review: GLM-5.4, the routine tier (the master's brief); opus
gates round 2 in a fresh context (A6). The code review: GLM, a fresh
context (routine, the master's brief), and the master may raise it to
sonnet for the fill rules (product code). The UI review: opus, for P-2
alone, the item that renders differently (the open panel at 390 touch
and at 1440, both themes, the none row active, a registry row under the
cursor, a gallery row hovered; screenshots as evidence, hard rule 8);
P-1 renders nothing new (the ruling is the landed law's) and P-3 renders
nothing (roles alone). Re-check rounds on sonnet (A6); code and UI in
parallel on one commit (A10).
