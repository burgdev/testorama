# Fix the three live words: the report head's label, the run switcher's word and the test run card's pill read the accent text pair

## Why

THE FINDING (opus, O2 in `_work/briefs/ui-spotcheck-fix-a11y-leftovers-rebased-opus.md`,
the UI spot check of `fix-a11y-leftovers`; queued in `openspec/FOLLOWUPS.md` as
`fix-live-label-contrast`): the report's "live now" label reads 2.08:1 against its
background in the light theme.

THE MASTER'S RULING (2026-12-08, verbatim): "the token STANDS:
`--color-intent-primary-text`, on the two precedents you cite (the toolbar's live
toggle; the runs table's lifecycle word), with your measured pairs in the design" and
"WIDEN the change by the two sibling live words, since they take the same one-token
ruling: `RunSwitcher.vue`'s `.rs-live` and `TestRunCard.vue`'s `.livetag` (both
`color: var(--tor-live-pulse)` at 12 px)". (The card's path on the tree is
`web/src/components/TestRunCard.vue`; the S5 bucket's `components/runs/**` does not
hold it.)

Three live WORDS in `web/src` paint themselves with `--tor-live-pulse`, the live dot's
pulse colour (`--tor-spring-500` in both themes), each at `--tor-text-xs` (12 px on the
report head, inside the report's type scope; 13 px on the two siblings, at the root; both
normal-size text under WCAG 1.4.3, so the floor is 4.5:1 on all three), each
after an `aria-hidden` `.tor-live-dot`, none clearing 4.5:1 in the light theme:

| The word | Its surface | Light, today | Dark, today |
|---|---|---|---|
| the report head's "live now" (`TestRunReportView.vue`, `.rp-live`, weight 500) | `.rp-head`: `--color-bg-raised` | **2.09** | 7.45 |
| the run switcher's "live" (`web/src/components/report/RunSwitcher.vue`, `.rs-live`) | the popover panel (`TorPopover.vue`, `.tor-pop`): `--color-bg-overlay` | **2.10** | 6.76 |
| the test run card's "live" or "uploading" (`web/src/components/TestRunCard.vue`, `.livetag`, weight 500) | `.card`: `--color-bg-primary` | **2.00** | 8.21 |

The gate's math on the bound hexes (`statusContrast.spec.ts`: `parseCssColor`,
`contrast`); opus's live read of the first is 2.08:1, the hundredth below on the page's
composite. Each word is normal-size content text (12 px on the head, 13 px on the two
siblings, as measured), and nothing else carries the state for a
reader who cannot see the dot pulse: WCAG 1.4.3 applies at 4.5:1, and DESIGN.md's
Accessibility law binds the same number ("WCAG AA on text/status pairs in both
schemes"). No gate ever measured them: `web/tests/statusContrast.spec.ts` walks the
status pairs, the state tones and the four text tokens, never a view's own rule. The
head's word shows only while a testrun is live, so no visual baseline covers it (the
key views' report cell opens the finished nightly); the card's pill is the known list's
"reported-not-gated" entry ("~2:1 while a testrun is LIVE", "S5 sweeps it": the sweep
is archived and the pill is still spring).

THE PRECEDENT, the repo's own ruling for this exact word, twice:

- `fix-status-contrast`, minor 1 (2026-11-11): the toolbar's "Auto" live toggle read
  1.80 light (spring-500 on control-bg); "the ON word reads
  `--color-intent-primary-text` (teal-700 light / spring-500 dark - AA in both), the
  pulsing spring DOT stays".
- Lane A1's runs table (`web/src/components/runs/RunTriage.vue`, `.lifecycle.live`,
  commit `6aaed1e2`, the A1 sweep's axe cell of 2026-11-30): "the live WORD rides the
  accent text pair ... the pulse colour never paints the word", pinned by
  `web/tests/listsScrollTables.spec.ts` ("the live word: the accent text pair, not
  the pulse").

These three are the live words the pulse colour still paints.

## What Changes

- **Ruling: every live word reads the accent text pair; the dot keeps the pulse.** The
  `color` of `.rp-live`, `.rs-live` and `.livetag` moves from `--tor-live-pulse` to
  `--color-intent-primary-text` (`--tor-teal-700` in light, `--tor-spring-500` in
  dark), the token both precedents bound. Measured on each word's own surface: the
  head 8.28 light / 7.45 dark, the switcher 8.32 / 6.76, the card 7.91 / 8.21. In the
  dark theme every resolved hex is the SAME as today (the change is invisible there);
  in light each word steps from spring to teal-700, the runs table's live word beside
  them. Sizes, weights, copy, the dots and their reduced-motion law and every box do
  not move.
- **The pin (red before, green after):** `web/tests/statusContrast.spec.ts` gains the
  live-word walk: for each of the three sites, the rule's colour token and the surface
  token of the element it sits on (read from the site's own file, and from
  `TorPopover.vue` for the switcher's panel), resolved per theme through the gate's
  fail-closed resolver, measured at or above 4.5:1 in both themes; and the source law:
  no live word carries the pulse token, each carries the accent token. Red on the tip
  (three light pairs under 4.5), green after.
- **The visual cell (a live testrun is seeded cheaply):** `web/scripts/demo-seed.sh`
  seeds `live-run-44` and `live-run-45` LIVE, so a key view `report-live` is one `view`
  entry in `web/tests/visual/keyViews.vis.ts`: the report of a live testrun at 1440 in
  both themes, the dot already in `SHARED_MASKS`, the word the surface under test. Two
  baselines, born on the fix's tree. The two sibling words take the documented
  measure: the computed-style read per theme and the before-and-after pairs in the
  review (the switcher's list opened; the runs page in its card view), no baseline of
  their own (design 5 says why, and names the cards cell as the master's option).
- **The known list shrinks:** `web/tests/designLaw/a11y-known.json`'s
  "reported-not-gated" entry for the card's live pill is deleted with its cause ("an
  entry dies when its reason does").
- **Unchanged, by ruling:** the dots (`.tor-live-dot` and the switcher trigger's
  `.rs-dot.live-run`: `--tor-live-pulse`, the pulse on the ambient tier, off under
  reduced motion; each `aria-hidden`, the word carries the state);
  `--tor-live-pulse` itself and the root-block pin that guards it
  (`web/tests/tokensRootBlock.spec.ts`); the runs table's and the toolbar's live words
  (already on the token); every existing baseline (the runs cell shows the table, the
  default view, whose live word already reads the token).

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-ui-reports`: ONE requirement is ADDED, "A live word reads the accent text
  pair". **Why ADDED, and why here:** the first brief asked for a MODIFIED block of
  the report head's requirement in `web-ui-reports`, or an ADDED requirement if none
  fits; none fits. The head's two requirements here speak of scope and stack
  ("Two-panel layout with left-only header", "Left panel stack"), never of the sub
  row's words. The sub row's anatomy is `design-system`'s ("The report head carries
  the run id on its sub row at an unchanged height"), and its words stay true verbatim:
  the lifecycle item still renders "live now" with its dot, at the same height. The
  master's ruling keeps the generalized requirement here (two of the three sites are
  the report zone's: the head, and the run switcher of the report's and the compare
  view's crumb); it names the card's site by file and rule.

## Impact

- `web/src/views/TestRunReportView.vue` (zone S6, the report): the `.rp-live` rule's
  `color` (one declaration) and its comment. Sole owner: this lane.
- `web/src/components/report/RunSwitcher.vue` (zone S6, the report): the `.rs-live`
  rule's `color` (one declaration) and its comment. Sole owner: this lane.
- `web/src/components/TestRunCard.vue` (zone S5, the runs): the `.livetag` rule's
  `color` (one declaration) and its comment. Sole owner: this lane.
- `web/tests/statusContrast.spec.ts`: the live-word walk and the source law (one
  `describe`).
- `web/tests/visual/keyViews.vis.ts` and
  `web/tests/visual/__screenshots__/keyViews.vis.ts-snapshots/report-live-{light,dark}-linux.png`:
  the new cell and its two baselines.
- `web/tests/designLaw/a11y-known.json`: the one "reported-not-gated" entry deleted
  (a shrink; the file's own law).
- Not touched: the dots and their carriers, the token sheets, the status palette, the
  embedded viewer's synced copy, the other key views' cells and baselines,
  `TorPopover.vue` (read for its surface token, never edited).
- **Routed, not touched:** the run switcher's ACTIVE row (`.rs-opt.active`, the row
  under the pointer or the keyboard cursor) composites `--color-control-bg-hover` over
  the overlay; on it the word measures 6.52 light after the change but 3.91 dark,
  today and after alike (the dark hex does not move): a pre-existing pair of the
  accent token on a control composite in dark, the R0-d class, a brand.css question
  (design 7).
- Review tiers: spec opus (two rounds at most, A5); code GLM (routine: three
  declarations on a twice-ruled token, plus pins); the UI pairs on a live testrun
  (both themes, 1440 and 390; the head, the opened switcher, the cards view) read at
  the UI tier the master names (rule 8's tiers by complexity; rule 2's "opus for UI").
