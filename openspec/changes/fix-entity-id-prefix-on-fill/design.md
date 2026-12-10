# Design: fix-entity-id-prefix-on-fill

Read with the proposal. THE LAW IS THE SPEC (add-design-system §4.3):
the rulings below are pinned by their cells; the mechanics that realise
them are the implementer's (A4). Code is cited by symbol. THE LIMIT: a
design of 400 lines or fewer.

## 0. The measure (the tip `d048ecb4`; `~/.tmp-ci/eid-spec-logs/`)

HOW. The page through the recipe's own steps by hand (no install), the
journey seed on the private port, both themes at 1440 and 390: the
computed chain composited, the screenshot's pixel, axe over the panel,
and the gate's math (`gatemath.py`, the `compositeFill` blend) — all
agree to the hundredth. The clean seed holds one registry defect, so
four helper defects, one custom pattern and two runs were added on top
for the candidate list and the match row (a match link is automation's
alone). "light / dark".

| # | The site (the fill rule, the id's root class) | Fill over surface | Before | After |
|---|---|---|---|---|
| S1 | the Defects picker's cursor row: `.rdl-cand.active`, `.rdl-cand-id` (`ResultDefectLinks.vue`) | control-bg-hover over `.tor-pop` (`--color-bg-overlay`) | 4.74 / **3.67** | 6.37 / 4.56 |
| S2 | the match row at rest: `.rdl-primary`, `.rdl-id` | control-bg over `.rdl` (`--color-bg-canvas`) | **4.42** / 5.72 | 5.94 / 7.11 |
| S3 | the match row under the pointer: `.rdl-primary:hover` | control-bg-hover over `.rdl` | **4.09** / 4.93 | 5.50 / 6.12 |
| S4 | the Defects tab's row, hovered and keyboard-focused: `.rdt-row`, `.rdt-idc` (`ResultDefectsTab.vue`) | control-bg-hover over `.rp-right` (`--color-bg-primary`) | 4.52 / 4.52 | 6.07 / 5.62 |
| S5 | the Defects tab's row, selected: `.rdt-row.sel` | accent-bg-subtle over `.rp-right` | 4.98 / 6.24 | 6.69 / 7.75 |
| S6 | the detection policy row under the pointer: `.dp-row:hover`, `.dp-id` (`DetectionPolicyActiveTypes.vue`) | accent-bg-subtle over `.card` (`--color-bg-primary`) | 4.98 / 6.24 | 6.69 / 7.75 |
| S7 | the interactive chip under the pointer (the primitive's own fill): `.tor-eid-chip.tor-eid-btn:hover` | under R5, control-bg-hover over the chip's own ground (`--color-bg-primary`): the pair on EVERY surface | **4.52** / 4.52 over that ground (**4.09** / 4.93 over the canvas, the tip's translucent fill) | 6.07 / 5.62 |
| S8 | the same chip on the History list's base row (`ComposedResultDetail.vue`'s `action="card"` chips; the row wears `.tor-row-on`, and under the pointer its `:hover` sibling, base.css's band `--color-row-bg-selected-hover`, the package's token, over `.rp-right`): the tip's translucent fill, stepped and no ground | control-bg-hover over the selected-hover band over bg-primary | 3.58 / 3.11 | 4.81 / **3.86** (dark under AA; over the canvas 4.39 / 4.15); with R5 6.07 / 5.62 |
| S9 | the interactive chip pressed: `.tor-eid-chip.tor-eid-btn:active` (the package's `--color-control-bg-active`, the one control slot `brand.css` never rebound: `#0b305629` light, `#bfd6fd42` dark) | under R5, control-bg-active over the chip's own ground | 4.24 / 3.92 over bg-primary (on the base row 3.38 / 2.79) | 5.70 / 4.86 (on the base row without R5 4.55 / 3.46) |

READINGS. (a) S1 at both widths, both themes: page, pixel (`#dfe3e3`
light, `#454f4f` dark), axe ("3.67 … 12px … expected 4.5:1" on
`.tor-eid-pfx`, dark only); the cursor row, the hover row and the
selected row are ONE element (`onOptionMove` sets `active`; `aria-selected`
is `i === active`; no row is `:hover` without `.active`). (b) S2, S3 at
both widths; S4 (hover at 1440, focus at both), S5 at both. (c) S6 is
not renderable on the clean seed (no detector type has an id): source
and math. (d) S7 on the styleguide's chip (`?s=TorEntityId`, the after
build); before by the math. S8 and S9 are source and math on the
package's two tokens (its `index.css` under `[data-theme=dark]`): with
the step alone the base row's chip reads 4.81 / 3.86 hovered (round
2's finding) and 4.55 / 3.46 pressed; over the canvas 4.39 / 4.15 and
4.15 / 3.69.
(e) AT REST nothing moves: the overlay
6.04 / 6.35, bg-primary 5.75 / 7.72, canvas 5.19 / 8.22; the one
pixel outside the fills: a link-mode id's hover underline
(`text-decoration-color: currentColor` on the `<a>`) follows the root,
secondary to muted (5.75 / 7.72 on `--color-bg-primary`, over the 3:1
non-text floor; no link-mode id sits under a law fill). (f) The
`aria-disabled` row (opacity 0.7): muted 3.13 / 3.90 off the cursor;
on it muted 2.73 / 2.60, secondary 3.28 / 3.09 (the primary tier is
not the prefix's). (g) The registry row's id is `shortId()` text
(lawful: "or `shortId()` (text)"), secondary at rest 8.08, hovered 7.37,
selected 6.32: not a mount. (h) The report view mounts one id (the run
id on the head's sub row, at rest 6.01 / 7.01); its defect chips are
not `TorEntityId`; the History rows' defect badges ARE
(`ComposedResultDetail.vue`: `action="card"` chips on the base row's
band, S8 and S9), as is the Detectors registry's copy chip
(`.det-row`, no fill of its own). The other mounts (the detail
headers, meta lines, the non-interactive chips) sit on no fill.
`--color-row-bg-*` (TorListRow's hover, the `.tor-row-on` band) is
outside the ruling's fill list (the scanner's own note): the milestone
census rows' run links sit under that wash and are not sites.

WHERE THE RULE LIVES. `.tor-eid-pfx` and `.tor-eid-tail`, in
`ui/TorEntityId.vue`'s SCOPED style: a host's scoped rule reaches the
child's ROOT alone (it carries the host's scope id), never the inner
span.

## 1. The rulings

- **R1 THE SHAPE: the root carries the prefix's ink; a fill steps the
  id through its root.** `.tor-eid` reads `--color-text-muted` (§3.3's
  secondary was the single-tone leftover, dead since the two-tone);
  `.tor-eid-pfx` declares no colour. Each host's fill rule gains its
  step-up IN THE HOST'S FILE, the G5 shape with `.tor-eid` as the muted
  part (the root): two compounds, the fill rule's whole comma part (at
  rest, or carrying `:hover` or `:focus-visible` alone) then `.tor-eid`,
  more classes than `.tor-eid`, a colour of
  its own, one part per line, the hover and the focus parts first and
  the at-rest part last, declared after the fill rule.
- **WHY NOT THE BRIEF'S TWO SHAPES.** A step-up in the PRIMITIVE naming
  `.rdl-cand.active` would be the first `ui/` → host dependency: "A
  tier imports only from tiers below it" and T2 is "domain-free markup"
  (DESIGN.md §2.1; L5's principle, its letter the import). A step-up in
  the HOST reaching the inner span needs `:deep()`, which G5 refuses
  (the review's R1). The ruled shape IS G5's, placed where both laws
  allow it.
- **WHY NOT THE OTHERS.** A custom-property slot (the fill rule sets
  `--x`, the prefix reads it with a muted fallback): sound, but a new
  vocabulary the scan and the gate cannot read (`MUTED_COLOR` is the
  exact declaration; the token lint forbids a `--tor-*` definition
  outside the two sheets), against "the G5 shape so the widened scan
  reads it". The prefix inheriting the ROW (`.tor-eid { color: inherit }`):
  the match row's primary ink collapses the two-tone. The prefix
  re-tiered to secondary everywhere (one line, no host to remember):
  re-tiers the flagship signature on every surface, against the settled
  step-up pattern (the scanner change's design 3) — the owner's, not a
  P2's.
- **R2 THE SITES: every fill that reaches an id TODAY** (the table;
  the sweep of all twenty-one product mounts in fifteen files): S1 to
  S9. The chip's own fills pair their ink in the same rule
  (`.tor-eid-chip.tor-eid-btn:hover` and `:active` name the secondary
  token) and keep the chip's ground (R5). S4 and S5 pass AA by a hair
  and step under the law's letter, as `.rdt-line2` did on the same row.
- **R3 THE ROOT'S TIER IS THE PRIMITIVE'S ALONE.** `.rdl-cand-id`
  (secondary) and `.rdt-idc` (muted) declare the root's `color`: dead
  today, live under R1 (a host rule ties the child's root rule and wins
  by injection order, the TorMetaLine precedent). Both drop it. A
  corpus pin holds the law (P5).
- **R4 THE DISABLED ROW** keeps the disabled grammar's exemption (the
  sites change's design 3): at 0.7 opacity neither of the prefix's two
  tiers reaches 4.5:1. The
  step-up reaches it harmlessly; no pin measures it; the axe cell parks
  the cursor on an ENABLED row.
- **R5 THE CHIP KEEPS ITS OWN GROUND (round 2's finding: S8, S9).** The
  interactive chip's two fills are translucent, and the tip's rules
  REPLACE the chip's opaque rest ground with them: the pair then depends
  on what the host paints beneath, and on the History list's base row
  (its band the stronger selected-hover one under the pointer) the
  stepped hover fill reads 4.81 / 3.86 (dark under AA; over the canvas
  4.39 / 4.15), the pressed one 4.55 / 3.46 (4.15 / 3.69). So the two
  rules KEEP the ground (the rest rule's
  `background: var(--color-bg-primary)`; neither repaints it) and lay
  their tint as a `background-image` layer over it, NavBadge's landed
  shape (the gate's P14: "the pair the chip now shows on EVERY
  surface"): hover 6.07 / 5.62, pressed 5.70 / 4.86, whatever the host
  paints. WHY NOT THE OTHERS: returning the composite leaves a real
  surface under AA in the dark theme behind a law that says otherwise;
  rebinding the band or the pressed token opens the sheets this change
  does not (`tokens.css`, `brand.css`); stepping the chip's fills to
  primary collapses the two-tone on the hover.

## 2. The shape, verbatim (style blocks only)

```
/* ui/TorEntityId.vue */                       /* ResultDefectLinks.vue */
.tor-eid { …; color: var(--color-text-muted); }  .rdl-cand-id { flex: none; }
.tor-eid-pfx { }              /* no colour */    .rdl-cand.active .tor-eid,
.tor-eid-chip.tor-eid-btn:hover { …;             .rdl-primary .tor-eid {
  color: var(--color-text-secondary); }            color: var(--color-text-secondary); }
.tor-eid-chip.tor-eid-btn:active { …;           /* ResultDefectsTab.vue */
  color: var(--color-text-secondary); }         .rdt-row:hover .tor-eid,
                                                .rdt-row:focus-visible .tor-eid,
                                                .rdt-row.sel .tor-eid { …secondary… }
                                                /* DetectionPolicyActiveTypes.vue */
                                                .dp-row:hover .tor-eid { …secondary… }
```

The chip's two rules (R5) keep the ground: no `background` shorthand
in either (the rest rule's `background: var(--color-bg-primary)`
stands) and the tint as `background-image: linear-gradient(<the fill
token>, <the fill token>)` (`--color-control-bg-hover` hovered,
`--color-control-bg-active` pressed). Every step-up rule carries a
comment naming the law (L21), this change and the measures of its row.
`.rdl-primary` is a fill AT REST, so its
step-up has one at-rest part and covers the hover by specificity.
`.tor-eid-plain`, `.tor-eid-glyphw` and `.tor-eid-mark` keep the muted
token (the passthrough text; a decorative glyph; an icon).

## 3. The pins and their mutants (A4)

| # | Unit | The pin | The mutant that reds |
|---|---|---|---|
| P1 | the gate, the sites list | E1 S1 (`.tor-pop`); E2 S2 (fill `control`, a NEW `FillKind` on `--color-control-bg`); E3 S3; E4, E5, E6 S4's hover, focus, sel (`.rp-right` in `TestRunReportView.vue`); E7 S6 (`.card` in `DetectionPolicyForm.vue`); E8 S7 (the chip's hover rule over the chip's own ground: the surface rule `.tor-eid-chip.tor-eid-btn` in the primitive's file); E9 S9 (the pressed rule, a NEW `FillKind` `pressed` on `--color-control-bg-active`, the package's 8-digit hex read fail-closed): the winner's token on its fill over its surface, ≥ 4.5:1 per theme; the walk: 18 measured, none skipped, none below | a step-up dropped: its cells, the walk; the chip's hover or pressed pairing dropped: E8 or E9 skips ("no colour token"), the walk; the ground repainted by a state rule: P4 |
| P2 | the gate, the numbers | E1 reads dark about 4.56 and light about 6.37; E2 light about 5.94 (the muted tier read 4.42); E8 light about 6.07 and dark about 5.62; E9 light about 5.70 and dark about 4.86 | the token swapped for any other tier |
| P3 | the gate, the shape | each host step-up: every comma part is two compounds, the first (whole, its `:hover` or `:focus-visible` included) equal to a comma part of a FILL RULE declared in the same file (the scanner's `FILL_BG` family), the second `.tor-eid` | an intermediate compound, an extra class, an attribute, `:deep()`; the fill rule renamed or its fill token removed |
| P4 | the gate, the source law | each winner names `--color-text-secondary`, never a literal; the primitive: `.tor-eid` muted, `.tor-eid-pfx` NO colour, `.tor-eid-tail` primary, `.tor-eid-plain` muted, the chip's `:hover` and `:active` secondary and keeping the ground (no `background` shorthand in either rule; the tint a `background-image` layer naming its fill token) | a literal; `.tor-eid-pfx` given its own colour again (the load-bearing one, with P7); `.tor-eid` back to secondary; the `:active` pairing dropped; the ground repainted (the translucent `background` shorthand back in a state rule) |
| P5 | the gate, the root-colour law | no style rule under `web/src` outside the primitive's own file, whose every comma part is ONE class-only compound equal to a class a `<TorEntityId>` mount carries (its static `class` tokens), declares `color` | `.rdl-cand-id { color: … }` put back |
| P6 | the gate, fail-closed | `control` composites text-primary at 8.3 / 14; `pressed` is the package's `#0b305629` light and `#bfd6fd42` dark; a drifted literal skips, counts, reds the walk | a slot's literal changed |
| P7 | the journey (new file) | both themes at 1440 and 390: (a) axe over `.tor-pop` with the cursor on an enabled row: NO `color-contrast` node naming `.tor-eid` (the Attach verb's label is logged, never asserted: Returned); (b) the computed pair on the cursor row: the prefix's colour is the secondary token's, ≥ 4.5:1 on the painted fill; (c) the match row at rest and under the pointer ≥ 4.5:1 (light about 5.94 and 5.50); (d) the Defects tab's row: at rest the prefix is the muted token's colour, then secondary on hover, focus and select; (e) the History tab's base row (the current run's, `.tor-row-on`; its chip carries the run's defect), both themes at 1440: the chip under the pointer reads secondary, ≥ 4.5:1 (dark about 5.62); a panel screenshot per cell | P1's first mutant reds (a) and (b) in dark (3.67); P4's load-bearing mutant reds (b), (c), (d); the ground repainted reds (e) in dark (3.86) and P4; P5's mutant reds nothing here (the gate is its kill) |
| P8 | the primitive's spec | P4's primitive half, in `TorEntityId.spec.ts` | the same mutants |

The journey's world is its own (as `listbox-hosts-kind.e2e.ts` builds
its): a defect whose title carries the run's word, a run with one
failed result; for the match row a custom pattern targeting that defect
(`messageRe` and `traceRe` the word) and a failed result whose
`statusDetails.message` carries it — a match link is automation's alone,
and the same match puts the defect's chip on the History base row (cell
(e)).

## 4. The zones

- Z1 `web/src/components/ui/TorEntityId.vue`: the style block and the
  script doc comment that states the two-tone (map S3).
- Z2 `web/src/components/defects/ResultDefectLinks.vue`: the style block
  (S4). Z3 `web/src/components/report/ResultDefectsTab.vue`: the style
  block (S6). Z4 `web/src/components/settings/
  DetectionPolicyActiveTypes.vue`: the style block (SETTINGS).
- Z5 `web/tests/statusContrast.spec.ts`: the sites list, the fill kind,
  the cells (S1). Z6 `web/tests/ui/TorEntityId.spec.ts`.
- Z7 `web/tests/journey/entityIdPrefixOnFill.e2e.ts`: NEW.
- Z8 the docs: `web/styleguide/TorEntityId.md` (the two-tone line), one
  sentence in `web/STYLEGUIDE.md`'s L21 paragraph (a child's word under
  a host's fill).
- NOT TOUCHED: `tokens.css`, `brand.css`, `base.css`,
  `web/tests/designLaw/**`, `known/*.json`, every template and script,
  `TorPopover.vue`, `TorMetaLine.vue`, `listbox-hosts-kind.e2e.ts`.
  One change is in flight and shares a file:
  fix-compare-base-row-tint-contrast shares Z5 (`statusContrast.spec.ts`)
  alone and lands first; the `TestRunReportView.vue` that
  fix-defects-tab-390-no-detail edits is only READ here (the gate's
  surface rules), never edited. THE BRIEF'S ZONE (the
  primitive's style block and the gate) GROWS by the three hosts' style
  blocks: R1's consequence (§2.1), flagged in the proposal, the master's
  to confirm at the spec review.

## 5. The spec deltas

`design-system` ADDED "An entity id's prefix steps on every fill that
reaches it" (the blind set's first finding and its shape); `web-ui-shell`
MODIFIED "One entity id rendering" (cut on the main spec as it stands);
`web-ui-defects`, `web-ui-reports`, `web-ui-settings` ADDED, one
requirement per surface, the numbers of design 0.

## 6. Queued, with the wording (never absorbed)

- **G7, the cross-file arm** (the scanner's change; after this lands,
  its step-ups are what it reads): "A child component's muted word
  under a parent's fill: the arm reads a mounted component's root as
  carrying that component's own muted root rule; exempt when the
  parent's file declares a step-up of exactly two class-only compounds,
  the fill rule's last compound then the child's root class, at rest
  and on the hover and the keyboard-focus parts. Never a list, never a
  waiver."
- **The Attach verb's label** on the cursor row: 3.23:1 dark
  (`#b8c2c1` on `#5d6666`; `.tor-btn.ghost`'s rest fill stacked on the
  row's hover fill, `base.css`); the button family's.
- **The picker's cursor** is not parked when the FIRST row is linked
  (the `watch(options, …)` beside `pickable`); behaviour, not contrast.
- **`nested-interactive`** on the picker's panel: pre-existing.

## 7. The UI verification (rule 8) and the risks

Sonnet for the component states (the cells of P7, both themes,
1440 and 390, localStorage cleared, the before and after pair on one
seed: the after must show the at-rest pixels identical); opus for the
surface audit (the glance test: the two-tone still reads as two tones
on every fill). RISKS: (a) a NEW host fill is invisible until G7 lands
(as today); (b) a host rule on an id's root at two classes or more
outranks the primitive (P5 reads single-class rules alone; the
primitive's own `.tor-eid-chip` rules are its); (c) a `card` id's root
is the popover engine's, not the button: a HOST fill under an
interactive card chip is out of this shape's reach (the History rows'
card chips sit under the `.tor-row-on` band, outside the ruling's fill
list, and under no law fill; the chip's own fills are covered in the
primitive, R5); (d) S6 is a source-and-math pin (only a JS detector
type's row carries an id; the clean seed has none: its page cell comes
with the first journey world that builds one); S7 is the styleguide's
chip and the Detectors registry's (0 (d)), pinned on the page by cell
(e); S9's page cell waits for a journey that presses a chip (its pair
is the gate's, E9).
