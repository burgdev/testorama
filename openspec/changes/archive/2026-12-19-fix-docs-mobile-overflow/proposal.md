# Proposal: fix-docs-mobile-overflow

## Why

THE OWNER'S WORDS (Dec 19, with two phone screenshots of
`https://burgdev.github.io/testorama/`, carried verbatim from the
ledger and the brief): "Docu mobile issue ... Comment should wrap or
scrollable." The brief's reading of the screenshots: "At
https://burgdev.github.io/testorama/guides/ on a phone (a 412-pixel-wide
viewport, Chrome Android): the page is wider than the screen and scrolled
sideways: the hero's left edge and the headings are clipped ("...ults
that", "...he CI job."), the buttons cut at the left; a code block's long
lines run past the right edge; the page pans horizontally instead of the
code block scrolling inside its box."

THE MASTER'S LAW (the brief, verbatim): "the DOCUMENT never scrolls
horizontally (`scrollWidth <= innerWidth` at every viewport from 320
up); code blocks, tables and figures scroll INSIDE their box
(`overflow-x: auto`, `max-width: 100%`, `min-width: 0` on the grid
children that hold them); inline code and comments wrap
(`overflow-wrap: anywhere` where a long token has no break); the
landing's hero and buttons never clip. The cure touches the docs site's
CSS (and a component if a width is set inline); it does not redesign:
the tokens, type and spacing stay (DESIGN.md's law); reduced motion
untouched."

## The diagnosis (measured in the clone before a word of the cure; the logs under `~/.tmp-ci/docs-mobile-logs/`)

The built site of `main` (`ffdb38b2`; the live site carries the same
stylesheet, `styles.ece39439.css`) served on loopback, loaded with
Playwright's Chromium at device scale 2, mobile, light and dark.

1. **THE LANDING IS THE PANNER, AND `/guides/` IS NOT.** At 412, 390,
   360 and 320 the landing's document is 520 wide while the screen is
   412, 390, 360, 320 — and `window.innerWidth` reads 520 too: the
   phone's layout viewport GROWS to the overflow, so the whole page
   lays out 520 wide and pans; panned right, the hero's left edge and
   the buttons clip — the clipped words in the owner's screenshot
   ("...ults that", "...he CI job.") are the landing's own title, "Test
   results that outlive the CI job." `/guides/` fits at every width
   (`03-probe-landing-guides-light.log`, `12-probe-live-site.log`: the
   live site, the same numbers).
2. **THE CAUSE IS ONE RULE.** The quick-start band's comment line —
   `.proofComment` in `docs-site/src/pages/index.module.css`, a block
   with `white-space: pre` and no `overflow-x` — holds "# 2 wrap your
   test command; results stream in while it runs": 480px of text in a
   331px box at 412. The overflow chain reads it off
   (`04-probe-mincontent-landing-412.log`): `section.proof` 520 →
   `.proofGrid` 520 → `.proofRight` 504 → `.proofCodeBlock` 504 →
   `.proofCmd` 480 → `span.proofComment` (`white-space: pre`). The
   commands beside it scroll inside their boxes as designed
   (`.proofCode`: `overflow-x: auto`, `min-width: 0`); the comment is
   prose set as code and cannot wrap.
3. **PROVEN BY REMOVAL.** The comment allowed to wrap: the landing fits
   at all four widths (innerWidth = scrollWidth = the device);
   `section.proof` hidden: the same (`05-ab-landing-comment.log`,
   `04-probe-mincontent-landing-412.log`).
4. **THE HANDBOOK HOLDS TODAY BY THE THEME'S DEFAULTS, NOT BY OURS.**
   The 54 pages outside `api/` and the two API entries, 4 widths, 228
   loads: outside the landing, zero panners — the only other red is the
   static server's answer to `/404.html`, which is the landing's own SPA
   route (`06-sweep-all-light.log`, `06b-sweep-developers-api.log`).
   Infima gives `table` `display: block;
   overflow-x: auto`, `pre` `overflow-x: auto`, `img` `max-width: 100%`
   and `body` `word-wrap: break-word` (computed `overflow-wrap:
   break-word`, inherited by `.markdown`); a 120-character token
   in prose, in a link or in inline code wraps and does not pan
   (`09-probe-styles-js-detectors.log`). The three defaults are
   load-bearing: a `pre` without its overflow pans to 1832, an image
   forced to 1440 pans to 1456, a table stripped of its block wrapper
   pans to 4805 (`09-probe-styles-js-detectors.log`, the synthetic
   escapes). The widest pages — `/reference/cli/` (1325 elements past
   the viewport at 390, every one clipped by its scrolling box) and
   `/reference/query-language/` (133) — fit because of them.
5. **THE STATES A PHONE REACHES FIT TOO.** The hamburger's sidebar open
   (342, 324, 299 and 266 wide at 412 to 320) and the lightbox open on a
   figure page (the capture 379 to 288 wide): no pan at any width
   (`11-probe-states.log`). The tablet and desktop tiers, 640 to 1440,
   fit; the hero's twelve `1fr` tracks are not held open by the 1440px
   capture (the grid's min-content is 328; a capture FORCED to 1920
   overflows as an image, not as a track: `10-probe-hero-grid.log`).
6. **NOTHING PINS ANY OF IT.** No gate loads the built site at a phone
   width; the comment rule is a one-line regression any page can
   repeat, and the three defaults belong to the theme.
7. **THE OWNER'S SECOND SCREENSHOT IS THE FIRST ONE, CARRIED.** The
   handbook page fits on a fresh load before any change (`/guides/` and
   `/quick-start/`, the page with the code blocks and Copy buttons:
   412/412/412 at 412). Its clipped left edge is the landing's pan carried
   across a client-side route: the layout viewport returns to the screen's
   width (measured: innerWidth 412 after the walk), the visual viewport's
   offset does not (pageLeft 203 at zoom 1.3, clamped to 95 on the new
   page); at zoom 1 it snaps back and nothing clips. One cause, one cure:
   with the comment wrapped there is no pan to carry.
   Measured on the owner's own route, the landing's "Guides" door link to
   `/guides/` (`r2-07-owners-path-before.log`; the two screenshots
   `owners-path/before-412-*.png` — the hero's title and buttons cut at
   the left, then the guides page's left edge cut the same way, its
   freshness note among the clipped lines): pageLeft 203 after the wheel,
   94.6 after the route (412 − 316.9, the clamp). The device's zoom is the
   review's inference; the emulation takes it as a parameter (CDP), and a
   wheel is the pan — `scrollTo` cannot make it. A deliberate pinch pans
   any page under the reader's zoom (95 at 1.3 on the cured tree too,
   `r2-07-owners-path-after-preview.log`); the owner's path needs no
   pinch once nothing overflows: at zoom 1 every step reads pageLeft 0
   (`r2-07b-*.log`).

## The cure (three sentences)

1. **The comment wraps.** `.proofComment` drops `white-space: pre` for
   `pre-wrap` with `overflow-wrap: anywhere`: a comment is prose and
   wraps inside its box; a command is code and keeps scrolling inside
   its own (the owner's "wrap or scrollable", answered per kind).
2. **The law is written in OUR stylesheet.** One block in
   `docs-site/src/css/custom.css` restates the theme's three load-bearing
   defaults for the handbook's boxes — `.markdown pre` and `.markdown
   table` scroll inside themselves, `.markdown table` as the block the
   theme makes it, `.markdown img` within its column — pixel-identical
   today at every tier (`r2-03-belt-T1-pixel-identity.log`,
   `r2-06-settle-viewport-height.log`: 390, 360, 1280, 1440, light and
   dark), ours tomorrow, and proven by a mutant that deletes the theme's
   own rules, on both halves.
3. **The built site proves it before it deploys.** `scripts/docs-mobile-check.mjs`
   serves the built tree on loopback, loads its pages at 412, 390, 360
   and 320, judges each against the SCREEN's width (never
   `window.innerWidth`, which grows with the overflow), fails naming
   the page, the width and the element at the end of the overflow chain,
   and runs through `just docs mobile-check` after the build in the
   docs workflow and by hand.

## What does NOT change

- **TOKENS, TYPE AND SPACING** (DESIGN.md's law; hard rule 8): the belt
  is pixel-identical on the handbook pages at every tier; the comment
  rule moves pixels on the landing alone — the comment takes a second
  line at phone widths, a third at 320, the intended change. No
  breakpoint is added (640 and 1023 only, `web/STYLEGUIDE.md`'s L8);
  reduced motion untouched; no component changes (no width is set
  inline: `Shot.tsx` and `Tour.tsx` carry none).
- **THE HANDBOOK'S INLINE CODE** keeps the theme's `overflow-wrap:
  break-word`. `anywhere` there is not a belt: it re-flowed six of seven
  table pages at 390 and 360 (heights +200 to +2172px, tokens breaking
  inside the tables instead of the tables scrolling —
  `15-pixel-ab-inline-code.log`), a redesign, returned for the owner's
  ruling below.
- **THE FIGURE CAP**: `figure.shot { max-width: min(100%, 720px) }` is
  the site's own rule and stays — out of the belt (the review's D2: a
  `max-width: 100%` on the figure ties its specificity and, appended
  after it, lifted the handbook's figures from 720 to the 823px column
  at 1440).
- **`min-width: 0`**: nothing new — the proof band's chain
  (`.proofRight`, `.proofCmd`, `.proofCmdRow`, `.proofCode`) already
  carries it, and the hero grid needs none (measured, item 5).
- **THE BUILD**: `just docs build` and its lock stay as they are; the
  check runs AFTER the build, never inside it.
- **THE OTHER DEPLOYS**: ci.yaml's `ci-checks` and release.yml's `docs`
  job are not wired (returned, below).
- **THE SCREENSHOTS AND THEIR FRESHNESS NOTE**: `add-docs-screenshots-ci`'s
  (the sibling change; the seam is in the design §7).
- **THE SCALAR STANDALONE** (`/api-reference/`): a vendored page
  outside the Docusaurus shell; it fits today (`06-sweep`) and its
  mobile layout is upstream's.

## What the owner rules (two items — the master's ruling of round 1; everything else below is the master's or the lane's)

1. **THE COMMENT WRAPS, THE COMMAND SCROLLS — RULED.** The owner's own
   words ("Comment should wrap or scrollable"), applied per kind: prose
   wraps; code keeps its box's sideways scroll ("long commands scroll,
   never wrap mid-flag", the landing design's own law).
2. **A LONG TOKEN INSIDE A TABLE CELL — TO RULE, NOT PRE-DECIDED.** In
   this change the table scrolls inside its box and the token does not
   wrap: the docs letter says exactly that, until the owner rules
   (`overflow-wrap: anywhere` on the handbook's inline code re-flowed six
   table pages, +200 to +2172px at 390 — `15-pixel-ab-inline-code.log`;
   the measurement goes with the question).

## The master's and the lane's decisions (the former items 3–8; correct to list, none the owner's to rule)

3. **THE PIN JUDGES AGAINST THE SCREEN'S WIDTH.** `innerWidth` grows
   with the overflow (520 at every phone width on today's landing); the
   pin's law is `scrollWidth === innerWidth === the viewport's width`.
4. **THE PIN'S SET.** Every page outside `api/` at the four widths;
   inside `api/`, per version, the entry page, every tag page and one
   operation page per tag (the generated pages share one template);
   `--all` sweeps every API page by hand.
5. **THE PIN READS LIGHT ALONE.** The theme swaps an image of the same
   size; the layout is theme-independent (measured, item 1), and the
   evidence pair carries dark.
6. **THE DOCS WORKFLOW IS THE GATE** (the brief's ask). The cost on
   every `main` push — the web install, chromium and the check, ≈ 5–8
   minutes on the docs job (measured: 0.43–0.46 s per load here; the job
   lands at ≈ 8–17 min under its 30) — is the master's economy; the PR
   gate and the release deploy are returned with their cost.
7. **THE BELT IS KEPT — THREE RULES, EXACT, PIXEL-IDENTICAL AT EVERY
   TIER, MUTANT-PROVEN ON BOTH HALVES.** The theme's table default is
   TWO rules (`pre, table { overflow: auto }` and `table { display:
   block }`); the review's D1 found the two-rule belt could hold no
   table (under the deletion the pages read 1064, 472, 922 with it);
   the three rules hold all five pages (`r2-02-belt-M2-deletion.log`).
   `figure.shot` is out of the belt (D2: its 720px cap is ours). A theme
   upgrade cannot drop the three defaults silently.
8. **THE MISSING ROUTE IS PROBED AS A ROUTE.** What a server answers at
   `/404.html` is the server's: `docusaurus serve` answered the landing's
   SPA route (the sweep's trap), a plain static server the NotFound page,
   which fits; the pin asks a path that does not exist.

## Queued (returned to the master, not absorbed — A16)

- **release.yml's `docs` job**: the same two steps before its upload
  (not enforced today: the release job runs no mobile check and deploys
  the tag's build whether or not that commit's `docs` run on `main` is
  expected to have passed it; a dispatch on an arbitrary ref is the one
  gap). One hunk, its own micro item.
- **ci.yaml's `ci-checks`**: the pin at PR time — `just web install`,
  chromium and the check on that runner (about three minutes warm); the
  deploy gate is this change's, the PR gate is the owner's economy.
- **The handbook's inline code under `anywhere`**: owner item 2.
- **Text zoom above 1** (Android's font scale): not emulated by the
  pin; a page that holds at 320 holds under a wider glyph run only by
  the wrap laws above.
- **The 320 command box**: at 320 the commands clip to "$ testorama run
  -a htt" in a 175px box beside the Copy button — the designed scroll;
  a stacked Copy button at phone widths is a redesign (the review's
  observation, the owner's queue).

## The gates this spec owes (evidence under `~/.tmp-ci/docs-mobile-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost
words, two MODIFIED requirements, four pure insertion spans;
`openspec validate fix-docs-mobile-overflow --strict`; `bash
scripts/check-vocabulary.sh` over the tracked tree and the banned word's
grep over this change's untracked files; `./devtool typos`; the design
400 lines or fewer — recorded in `tasks.md` §7.
