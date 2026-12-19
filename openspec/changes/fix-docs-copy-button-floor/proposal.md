# Proposal: fix-docs-copy-button-floor

## Why

THE BRIEF'S WORDS (verbatim): "The mobile overflow's UI review (PR #50,
`_work/briefs/ui-review-fix-docs-mobile-overflow.prereview-sonnet55.md`,
P2-1): "the 'Copy' buttons in the quick-start band are 53×32, under 44
px. That was already true before this change, so I queued it for the
micro-change." The owner's phone screenshots showed those buttons. The
design system's law: the 44-pixel floor holds wherever a tap lands
(DESIGN.md; the lane-worker skill's "HIT AREA IS MEASURED, NEVER READ OFF
A STYLE")." The pull request is
[pull request #50](https://github.com/burgdev/testorama/pull/50). The
review's own line, verbatim: "the 'Copy' buttons in the band are 53×32 on
a phone, under the 44 px floor the brief names for the landing's buttons;
the hero CTAs it names pass. Queue for the micro-change (A13); not a fold
here."

WHY A CHANGE AND NOT A MICRO ITEM: A13's class is a comment, a doc, a
citation or a config fix. This one edits two stylesheets and moves a
pixel in one state (design §2.3), so it owes the pipeline its reviews:
the master opened it as a change.

THE LAW AT ITS SOURCES (read, not remembered):

- `web/STYLEGUIDE.md`, "A11y floors": "24px interactive hit area on fine
  pointers ... **44px on coarse pointers** (`@media (pointer: coarse)`),
  same technique, visual geometry unchanged"; "A floor stands on the
  pointer's media, never on a width line"; "every icon-only square
  trigger's rule (no visible text: its hit area stands 44 wide as well as
  44 tall); a text control keeps its own width".
- `web/src/styles/base.css`, the floor's header: "the floor is a
  HIT-TARGET law, never a box law ... A button keeps its compact visual
  (24–36px) and extends its HIT AREA instead"; the shared opt-in `.tor-hit`
  draws "a transparent 44px-tall pseudo-box over a compact button ... It
  needs no room: the inset reaches into the row's own gaps".
- `openspec/specs/design-system/spec.md`: "Under a coarse pointer the gap
  between the rows SHALL read `--tor-space-3` (12px), so two neighbouring
  rows' 44px hit bands over 32px controls do not overlap"; the scenario
  "The 44 px floor on every host" — "taps the edges of a centred 44 px
  square ... every tap lands on that control: each measures 44 by 44".
- DESIGN.md defers these laws to `web/STYLEGUIDE.md` ("the component
  truth ... lives in web/STYLEGUIDE.md"); its audience names the docs
  site; the `testorama-design` skill binds it (the tokens, the copy laws,
  the pair evidence, no redesign).

## The asks, verbatim (the brief's three "must decide")

| # | The brief's words | Decided in |
| --- | --- | --- |
| 1 | "The cure: a minimum size on the button's hit area (44 by 44 at coarse pointers at least; the visual glyph may stay smaller: an invisible hit area around it, the house pattern `tor-hit`: read the product's own copy button's implementation and DESIGN.md's law on invisible hit areas), at every breakpoint or only at the touch tiers (DESIGN.md's breakpoints law: say which and why); the spacing it costs (the code block's header height at phone widths: no reflow of the page)." | The cure; design §2 |
| 2 | "The pins: a Playwright measurement at 390 and 1440 on the landing and a handbook page: every Copy button's hit area at least 44 by 44 at the touch tier, `elementFromPoint` at all four edges landing on the button or its hit area; its mutant: the rule removed, red. Where the pin lives: the docs mobile check (`scripts/docs-mobile-check.mjs`) gains the measurement, or its own script wired into the docs workflow beside it." | Design §3, §4, §5 |
| 3 | "THE EVIDENCE PAIR for the UI review (A18): before and after at 390 and 1440, light and dark, the landing's band and a handbook code block, with the measured boxes." | Design §6 |

## The diagnosis (measured in the clone before a word of the cure; the logs under `~/.tmp-ci/docs-copy-logs/`)

The built site of `main` (`9c0f69d3`), served on loopback, Chromium at
device scale 2, at 390 and 1440, a fine and a coarse pointer, light and
dark (`10-measure-before.log`).

1. **THE BAND'S COPY BUTTON IS 53×32 AND ITS HIT AREA IS THE SAME, AT
   EVERY WIDTH AND POINTER.** `.proofCopy` (`docs-site/src/pages/
   index.module.css`: `min-height: 32px; padding: 4px 12px; font-size:
   12px`), three of them — `CopyButton` in `docs-site/src/pages/index.tsx`.
   Box 53×32, hit 53×32 (swept from the centre: 16.5 up, 15.5 down, 27
   left, 26 right); read "Copied" the button is 64 wide. The top and
   bottom edges of a centred 44 px square land on the comment line above
   and on `.proofCodeBlock` below.
2. **THE CODE BLOCK'S COPY BUTTON IS 33 BY 33 — AND IT IS NOT ONLY THE
   HANDBOOK'S.** The theme's `CodeBlock/Buttons/CopyButton`
   (`@docusaurus/theme-classic` 3.10.2; no swizzle under
   `docs-site/src/theme/`): `button.clean-btn`, `padding: 0.4rem` around
   an 18 px glyph — 32.8×32.8; 34 tall beside the WordWrap button the
   theme adds when the code scrolls (34×34, 3.2 px to its left:
   `column-gap: 0.2rem`). On `/quick-start/`: 12 rendered buttons at 390
   (six pairs) and 9 at 1440 (four lone Copy buttons, three pairs), plus
   two in a hidden tab item with no box. The API reference's operation
   pages carry the OpenAPI plugin's own copy button
   (`…code-block-copy-btn`, also `button.clean-btn`, `title="Copy"`):
   32.8×32.8, with an Expand button on the same group
   (`12-probe3-api-page.log`). Hit equals box in every context; all four
   edges of the 44 square land on the code or on the sibling.
3. **THE CONTAINER CLASS IS THE STABLE HOOK.** `theme-code-block`
   (`ThemeClassNames.common.codeBlock`) sits on both families' container —
   Docusaurus's `div.codeBlockContainer` and the plugin's
   `div.openapi-explorer__code-block-container`. Every `button.clean-btn`
   inside a `.theme-code-block` is a code block's Copy, WordWrap or Expand
   button on every page kind measured (`11-probe2.log`): the landing 0;
   `/quick-start/` 11; `/reference/cli/` 36; `/self-hosting/install/` 8;
   `/developers/api/` 4; `/send-results/` 4; an operation page 3 plus its
   Expand. No other `clean-btn` lives inside `.markdown`.
4. **THE LIVE SITE IS THIS TREE, AND IT HAS NO TOUCH FLOOR ANYWHERE.**
   `styles.0de7a8d0.css` is sha256-equal live and in the clone
   (`97c1a487…`), carries the same `.proofCopy` rule, and contains no
   `(pointer: coarse)` rule at all (`live-styles.css`).
5. **THE POINTER DECIDES THE TIER — AND THE MOBILE CHECK NEVER REACHES
   IT.** `05-pointer-probe.log`: `isMobile: true` alone leaves
   `(pointer: coarse)` false and `(pointer: fine)` true, at 390 and at
   1440; `hasTouch: true` makes it true at any width. The docs mobile
   check's contexts (`isMobile`, no touch) are fine-pointer at every
   phone width: a cure under `(pointer: coarse)` never fires there.
6. **A REAL TAP PASSES TODAY WHERE THE HIT AREA FAILS.** `11-probe2.log`
   (build 1248), `80-probe2-engine1259.log` (the pin's engine): on the
   band a tap 9 px above the 32 px box copies, 10 px above does not; on
   the handbook's block 1 px outside copies, 2 px outside does not —
   Chromium's touch adjustment pulls a near-miss onto the nearest
   clickable target. The geometric hit area is the judge; a tap is a
   witness (design §3.1).
7. **NOTHING PINS ANY OF IT.** No gate loads the built site under a
   coarse pointer; `custom.css` carries no rule on the Copy buttons; the
   docs stylesheet carries no pointer query.
8. **ANOTHER CLASS, MEASURED AND RETURNED.** The explorer panel's own
   buttons on the API pages read 14 to 30 px tall (Collapse all 17.4,
   Show optional parameters 14, Send API Request 30, Clear 17.4): text
   controls of a third-party form, not Copy buttons — queued below.
9. **THE GAP IS rem: AT A READER'S SMALLER FONT SIZE THE EARLIER SIBLING
   OF A PAIR FELL UNDER THE FLOOR** (round 1's D2, re-measured on the
   pin's engine; `71-`–`78-root-*.log`). Infima sets `html` at 100 per
   cent of the browser's default font size, and the theme's padding,
   glyph and gap are rem, while the squares are px. The root driven
   through Blink's own setting (`--blink-settings=defaultFontSize=N`,
   nothing overridden), with round 1's margin (`0.55rem`): at 14 px the
   centres of a handbook pair stand 39.95 px apart and the later
   sibling's square eats the earlier's — the WordWrap's hit area reads
   39 wide (its right reach ends at a first miss of 17); on the API page
   the Copy's reads 38.5 wide (16.5). At 12 px: 34 (12) and 33.5 (11.5).
   The band is px throughout and unaffected. The ruled margin (design
   §2.2), measured at 12, 14 and 16 px: identical to round 1 at 16;
   every first miss 22 or farther at 14 and at 12 (the centres 45.35;
   44.8 to 44.9 on the API page), no box changed, document heights
   identical at every root (`74-`–`76-root-*-cure-round2.json`,
   `77-root-pairs.log`, `78-root-summary.log`).

## The cure (three sentences)

1. **The landing's Copy button gets the house's 44 band.** Under
   `@media (pointer: coarse)` `.proofCopy` becomes `position: relative`
   and its `::before` a transparent box `inset: calc(50% - 22px) 0` — the
   `.tor-hit` technique verbatim: the button's own width (53; 64 while it
   reads "Copied"), 44 tall, centred on the box, which stays 53×32.
2. **Every code block's buttons get a centred 44 square of hit area
   around their unchanged boxes, 12 px between two neighbours.** In
   `custom.css`, under the same media, `.theme-code-block
   button.clean-btn` becomes `position: relative` and its `::before` a
   transparent 44×44 square (`inset: calc(50% - 22px) calc(50% - 22px)`);
   the second of two sibling buttons takes `margin-left: max(0.55rem,
   calc(45.4px - 2px - 2.1625rem))` — 12 px between the boxes at the
   default root font size (the design-system's own law for two 44 bands
   over 32 controls) and the two centres 45.4 px apart under any root
   font size from 12 px up. The one selector reaches both theme families
   through the container class they share.
3. **The built site proves it before it deploys.** `scripts/docs-hit-check.mjs`
   serves the built tree on loopback, loads the landing, a handbook page
   with code blocks and one API operation page at 390 (a phone) and 1440
   (a touch plane) under a coarse pointer, and the two code-block pages
   once more at 390 with the root font size at 14 px, sweeps every
   rendered Copy button's hit area — and every icon-only button beside
   one — from its centre and taps the edges of a centred 44 square, reds
   naming the page, the width, the button and the measured hit area when
   a sweep stops short of 22 px or a tap targets another element, proves
   a fine pointer gets nothing, and runs through `just docs hit-check`
   after the mobile check in the docs workflow and by hand.

## What does NOT change

- **PIXELS AT REST, ON EVERY PAGE.** Measured with the cure injected after
  load (`25-preview-final.json`, `30-shots.log`, `31-pair-pixdiff.log`):
  sha256-equal captures before and after on the band at 1440 and on every
  code block at 390 and 1440, light and dark. The band at 390 differs in
  341 of 1,161,000 pixels at rest (605 with a button hovered) by at most
  19 of 255 in light and 31 in dark, 285 of them by exactly 1 —
  `position: relative` on the button alone
  reproduces the new hash and every other declaration changes nothing
  (`32-ab-band-which-declaration.log`): compositing rounding, invisible
  side by side.
- **NO BOX GROWS, ANYWHERE.** 53×32, 32.8×32.8, 32.8×34 and 34×34 read
  the same before and after, at every width, pointer and root font size.
- **NO REFLOW.** Document heights identical before and after at 320, 390,
  412, 640, 641, 768, 1023, 1024, 1280 and 1440 (`26-sweep-final.log`,
  `25-preview-final.json`);
  the only box that changes is the theme's absolutely positioned button
  group, a pair from 69.9 to 78.7 wide.
- **THE ONE STATE THAT MOVES A PIXEL (design §2.3).** The theme paints its
  buttons at 0.4 while the block is hovered — on a phone, after the first
  tap on the block. There the left sibling of a Docusaurus pair stands
  12 px from the Copy instead of 3.2 (8.8 px left; the Copy button does
  not move), and on an API page, where the sibling is the later one, the
  Copy button stands 8.8 px further left. A UI review is owed (A18).
- **FINE POINTERS GET NOTHING.** Their floor is 24 px; the buttons read
  32 and 32.8 today. Every row is identical before and after under a fine
  pointer at both widths.
- **NO WIDTH LINE.** Breakpoints stay 640 and 1023 for layout (`web/STYLEGUIDE.md`
  L8); the floor stands on the pointer alone.
- **THE THEME'S COMPONENTS.** No swizzle, no eject, no dependency change;
  the hooks are the theme's own stable classes (`clean-btn`,
  `theme-code-block`), guarded by the pin.
- **THE MOBILE CHECK** (`scripts/docs-mobile-check.mjs`) is untouched, with
  its contexts, its set and its verdict.
- **REDUCED MOTION**, tokens, type and spacing: untouched (DESIGN.md's
  law; hard rule 8).
- **THE STANDALONE EXPLORER** (`/api-reference/`): upstream's page, outside
  the Docusaurus shell (the docs spec's own requirement); its buttons are
  not touched.

## What the owner rules

Nothing new. The floor is the owner's standing law ("the 44-pixel floor
holds wherever a tap lands"), and the master's ruling of round 1 reads it
under a reader's font-size setting too; this change applies it. The
decisions below are the master's and the lane's, listed to be checked.

## The master's rulings of round 1 (verbatim)

"THE MASTER's RULINGS: the floor holds under a reader's font-size setting
too (THE LAW: a browser's font size or Android's text scaling must not
bring a tap target under 44 px): D2 is cured the reviewer's measured way:
the sibling's margin
`margin-left: max(0.55rem, calc(45.4px - 2px - 2.1625rem))`
(identical to the design at a 16 px root, whole down to a 12 px root), a
SECOND coarse pass at a 14 px root in the pin (gate G1b) with its mutant
M5, and the letter's clause and scenario (the centres 44 px apart under
any root font size from 12 px up); re-measure the cure yourself at 12, 14
and 16 px roots (the headless Chromium build 1259 is installed now: the
pin can start on this machine). Cure D1, D3, D4, D5 as the record states
them (D1 byte order named; D3 the viewport heights named and the API
height's reading conditions; D4 the proof sentence covering the
siblings; D5 the `ci-release` paragraph naming both checks) and apply F1
(the two install steps named for both checks)."
Applied: D2 in the cure (sentence 2), design §1, §2.2, §3.4, §5 (G1b,
M5), §8 and the letter's clause, proof and fourth scenario; D1 in design
§3.4 and task 2.3; D3 in design §2.3, §3.3, §6 and tasks 2.2 and 4.3;
D4 in the letter's proof and third scenario; D5 in the second delta
(`specs/ci-release/spec.md`), design §9 and tasks 6.2 and 7.2; F1 in
design §4.3 and task 3.3.

## The master's and the lane's decisions

1. **THE POINTER'S MEDIA, AT EVERY WIDTH — never a width line.** The law
   says so; measured, the buttons read the same under a coarse pointer at
   every width from 320 to 1440, and the cure holds at every one (the
   sweep above). A width line would miss the touch plane and floor a
   mouse in a narrow window.
2. **THE BAND OVER A TALLER BOX.** `min-height: 44px` on `.proofCopy`
   reflows the page: the two single-line command rows grow 32 → 44, the
   band and the document +24 px at every width under a coarse pointer
   (`33-ab-rejected-cures.log`); the brief asks for no reflow and the
   house says "a button keeps its compact visual and extends its HIT
   AREA".
3. **THE SQUARE BAND AND THE 12 PX GAP OVER THE HOUSE'S `min-width`
   ROUTE.** The product gives a narrow icon trigger its 44 width by
   growing its box because its `.tor-hit` pseudo "is as wide as the
   control" (`TorToolbarMore`'s own comment). The docs stylesheet carries
   none of `base.css`, so the limit does not bind: a centred square band
   keeps every box. Measured, the `min-width` route widens every painted
   icon button from 32.8 to 44 and a pair from 69.9 to 91.2 wide; the
   chosen cure changes no box and moves a pair to 78.7. (Round 1 found
   the gap's 12 px was rem alone; the ruled margin's floor leg holds it
   under any root font size — the rulings below, diagnosis item 9.)
4. **THE ICON-ONLY SIBLINGS TAKE THE FLOOR WITH THE COPY BUTTON.** One
   rule covers a group's buttons: Copy, and the WordWrap or Expand button
   3.2 px beside it. Left out, that sibling would be a 32.8 px trigger
   beside a 44 one, and the Copy's square (the later sibling on a handbook
   page) would eat 7 px of its neighbour's — the same defect on the same
   group (A16: one surface, one law, one rule).
5. **THE API REFERENCE'S COPY BUTTONS ARE IN.** The same class of item (an
   icon-only Copy button in a `.theme-code-block` container, under the
   floor), the same selector by construction, and the likeliest copy a
   reader makes on a phone (a `curl` line). The cost is one route in the
   pin's set.
6. **THE PIN IS ITS OWN SCRIPT.** The mobile check's contexts are
   fine-pointer (item 5 of the diagnosis), its law is width-bound over
   every page, its exit code speaks of pans; the hit floor is
   pointer-bound over three pages and needs its own contexts, its own
   verdict lines and its own exit code. The cost: one script, one recipe,
   one devtool action, one workflow step (about 15 s), one allowlist
   entry.
7. **THE SWEEP JUDGES; THE TAP WITNESSES.** A tap at an edge passes today
   on the band (item 6): judged by the tap alone the pin would be green
   on the defect. The pin judges by the sweeps and records each tap's
   target as a second witness.
8. **LIGHT ALONE IN THE PIN; DARK IN THE PAIR.** The hit area is geometry;
   measured equal in both themes (every row of `10-measure-before.log`
   and `25-preview-final.json`).
9. **A BUTTON IN A HIDDEN TAB ITEM IS NOT JUDGED.** It has no box until
   its tab is active; it is the same component under the same rule.

## Queued (returned to the master, not absorbed — A16)

- **THE EXPLORER PANEL'S OWN BUTTONS** on the API pages: 14 to 30 px tall
  (diagnosis item 8) — text controls of the OpenAPI plugin's form,
  another class; the plugin's own CSS or a swizzle.
- **THE LANDING'S "Compare runs →" TEXT LINKS**, small by the same UI
  review's note; not measured here.
- **THE MACHINE'S BROWSER — RESOLVED:** at the first pass `web/`'s
  lockfile pinned `@playwright/test` 1.66.0, whose Chromium build (1259)
  was not in the browser cache; build 1259 is installed since round 1
  and the plain browser start works (`70-engine-smoke.log`): the mobile
  check and the pin can start on this machine.
- **THE TAP-ADJUSTMENT NOTE FOR THE PRODUCT'S OWN PINS:** a journey that
  judges a touch target by a tap alone can read green on an under-floor
  control (the band copied from 5 px outside its box). The master's to
  weigh against `web/tests/journey/`.

## The gates this spec owes (evidence under `~/.tmp-ci/docs-copy-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words,
two MODIFIED requirements (`docs`, `ci-release`), three pure insertion
spans;
`openspec validate fix-docs-copy-button-floor --strict`; `bash
scripts/check-vocabulary.sh` over the tracked tree and the banned word's
grep over this change's untracked files; `./devtool typos`; the design 400
lines or fewer — recorded in `tasks.md` §7.
