# Design: fix-docs-copy-button-floor

The law is in `proposal.md`; this file is the mechanism. Symbols, never
line numbers. Logs: `~/.tmp-ci/docs-copy-logs/` (round 1's fix re-measured
everything on the pin's engine, Chromium build 1259, plain browser start).

## 1. What was measured (the clone's build of `9c0f69d3`, served on loopback; Chromium, device scale 2)

| Button | Where | Box today | Hit area today (swept from the centre) | The centred 44 square's edges |
| --- | --- | --- | --- | --- |
| `.proofCopy` (text, "Copy") | the landing's band, three | 53×32 (64 while "Copied") | 53×32 | top → the comment line; bottom → `.proofCodeBlock` |
| the theme's Copy (`button.clean-btn`, icon) | a code block whose code fits | 32.8×32.8 | 33×33 | all four → the code |
| the theme's Copy beside its WordWrap sibling | a code block whose code scrolls | 32.8×34 | 33×34 | all four → the code or the sibling |
| the theme's WordWrap (`button.clean-btn`, icon) | 3.2 px left of that Copy | 34×34 | 34×34 | all four → the code or the Copy beside it |
| the plugin's Copy (`…code-block-copy-btn`) | an API operation page's block | 32.8×32.8 | 33×33 | all four → the code |

The same numbers at 390 and 1440, fine and coarse, light and dark
(`10-measure-before.log`, `12-probe3-api-page.log`; reproduced on build
1259 by round 1's review). COUNTS: on `/quick-start/` 12 buttons
rendered at 390 (six pairs), 9 at 1440 (four lone Copy buttons, three
pairs), two more in a hidden tab item; on `/api/abort-a-tus-upload/` one
at 390 (its Expand in a hidden tab), two at 1440 (Copy, Expand). THE
HOOK: `theme-code-block` sits on both families' container, and every
`button.clean-btn` beneath one is a code block button on every page
kind (`11-probe2.log`).

THE TIER (`05-pointer-probe.log`): `isMobile: true` alone leaves the
pointer FINE at 390 and 1440 (`(pointer: coarse)` false,
`maxTouchPoints` 0); `hasTouch: true` makes it coarse at any width. The
mobile check's contexts are the first row.

THE TAP (`80-probe2-engine1259.log`; a capture-phase listener records
each tap's target): the band's Copy copies from 9 px above its 32 px box,
not from 10; the handbook's from 1 px outside, not from 2 (build 1248:
5 and 1). Chromium's touch adjustment moves a near-miss onto the nearest
clickable target: a tap at an edge passes on today's band (3 of 3 at the
square's top edge) while the sweep reads 32 (`10-measure-before.log`).

THE ROOT FONT SIZE (round 1's D2; `71-`–`78-root-*.log`; the numbers in
the proposal's diagnosis item 9): the theme's padding, glyph and gap are
rem and follow the browser's default font size; the squares are px. With
round 1's margin (`0.55rem`) the later sibling's square eats the
earlier's at a 14 px root (a first miss of 17 on the WordWrap, 16.5 on
the API Copy) and worse at 12. THE MASTER'S RULING: the floor holds under
a reader's font-size setting too. The ruled cure (§2.2), measured at 12,
14 and 16 px: identical to round 1 at 16; every first miss 22 or farther
at 14 and 12, boxes unchanged, document heights identical.

THE CURE, PREVIEWED (the exact rules of §2 injected after load:
`25-preview-final.json`; on build 1259 `71-`–`76-root-*.json`; the other
widths `26-sweep-final.log`): coarse — every hit area 53×44 or 44×44,
every square whole, every tap on the square's top edge copying (3 of 3,
6 of 6, 1 of 1), at 320 to 1440, document heights identical; fine —
every box and hit area unchanged, no band. NEIGHBOURS' CLEARANCE
(`23-neighbours-final.log`): the band's three 33.6 px apart (57.4 where
the comment wraps), a handbook pair 1.3 px, the API pair 0.8 px.

## 2. The cure — two stylesheets, five declarations, no redesign (DESIGN.md's law: tokens, type and spacing stay)

**2.1 THE BAND — `docs-site/src/pages/index.module.css`, after `.proofCopy:hover`.**
The house's `.tor-hit` technique verbatim, scoped to the module's own class:

```css
@media (pointer: coarse) {
  .proofCopy {
    position: relative;
  }
  .proofCopy::before {
    content: '';
    position: absolute;
    inset: calc(50% - 22px) 0;
  }
}
```

The pseudo is the button's PADDING box wide (51 px inside the 1 px
borders) and exactly 44 tall, centred: a hit area 53 wide and 44 tall
with the box (64 while the label reads "Copied"); a text control keeps
its own width. It needs no room: 6 px reach above into the 2 px gap and
the comment line (no control there), 6 px below into the 12 px gap. Every
value is px: no font-size setting moves it.

**2.2 THE CODE BLOCKS — `docs-site/src/css/custom.css`, one new block after the no-pan law.**

```css
@media (pointer: coarse) {
  .theme-code-block button.clean-btn {
    position: relative;
  }
  .theme-code-block button.clean-btn::before {
    content: '';
    position: absolute;
    inset: calc(50% - 22px) calc(50% - 22px);
  }
  .theme-code-block button.clean-btn + button.clean-btn {
    margin-left: max(0.55rem, calc(45.4px - 2px - 2.1625rem));
  }
}
```

- `position: relative` makes the button the pseudo's containing block;
  neither family positions its buttons or paints its own `::before` (the
  plugin's rules carry an ID-weight specificity but set neither). The
  square reaches 5.6 px beyond a 32.8 box on each side and stays inside
  the block (the group sits half of `--ifm-pre-padding` in from the
  block's top and right edges). No `min-width`, `min-height` or
  `justify-content`: no box changes.
- The margin: the larger of the theme's own scale and the floor's.
  `0.55rem` makes the theme's `column-gap: 0.2rem` read `0.75rem` — 12
  px at the default root, the design-system's gap for two 44 bands over
  32 controls, on a row instead of a column. The floor keeps the two
  centres 45.4 px apart when a reader's font-size setting shrinks the
  root (the padding, the glyph and the gap are rem, the squares are px:
  at a 14 px root the squares would overlap and the EARLIER sibling —
  the WordWrap on a handbook page, the COPY on an API page — would read
  39 wide): `calc(45.4px - 2px - 2.1625rem)` is that distance less the
  borders and the pair's mean box and gap (1.9625rem + 0.2rem) — 8.8 px
  at the default root, so §2.3's numbers stand. The centres stand
  36.6 px apart today (36.0 on the API page): 45.4 (44.8) under the
  cure — 1.3 px (0.8 px) clear. The sibling combinator needs no class
  name of the theme's group.
- ONE SELECTOR, TWO FAMILIES: `.theme-code-block`
  (`ThemeClassNames.common.codeBlock`, set by both containers) and
  `clean-btn` (Infima's reset class) are inside a code block exactly the
  group's buttons (§1); the pin guards both hooks.

**2.3 WHAT IT COSTS, MEASURED.** No box grows: 53×32, 32.8×32.8, 32.8×34
and 34×34 before and after, at every width, pointer and root. No reflow:
document heights identical (the landing 5128 at 390 and 4149 at 1440;
`/quick-start/` 5888 and 3958; the API page 2696 and 1324 — the last
read at the 844-high viewport of this spec's harness, 1380 at 900: the
only height that follows the viewport), and so are the code lines and
containers. The one box that changes is the theme's absolutely
positioned group: a pair from 69.9 to 78.7 wide, a lone button
unchanged. THE ONE STATE THAT MOVES A PIXEL: the theme paints its
buttons at opacity 0.4 while the block is hovered (on a phone, after the
first tap on it). There the left sibling of a handbook pair stands 8.8
px further left (the Copy does not move: x 333.2 before and after), and
on an API page, where the Expand button is the later sibling, the Copy
stands 8.8 px further left (1330.2 → 1321.4 at 1440). At rest nothing
is painted: sha256-equal captures on the band at 1440 and on every code
block at both widths, both themes; the band at 390 differs in 345 of
1,162,200 pixels (605 hovered) by at most 19 of 255, 285 of them by 1 —
`position: relative` alone reproduces the hash
(`32-ab-band-which-declaration.log`): rounding, not paint.

**2.4 REJECTED BY MEASUREMENT, AND WHY NOT THE PRODUCT'S `min-width`.**
R1, the band's box grown (`min-height: 44px`): the two single-line
command rows 32 → 44, the document +24 px — the reflow the brief rules
out, and a box law. R2, the house's `min-width: 44px` route: no reflow,
but every painted icon button 32.8 → 44 wide and a pair 69.9 → 91.2
(the chosen cure: no box, 78.7). R3, the house's vertical band on the
icon buttons (`inset: calc(50% - 22px) 0`): as wide as the control — a
32.8-wide hit area — and, beside `min-width`, its right corners missed
(the pseudo is the padding box). R4, round 1's margin alone (`0.55rem`:
the earlier sibling eaten at a smaller root, §1). (`33-ab-rejected-cures.log`,
`20-preview-cure.log`, `72-`, `73-root-*`.) The house widens a narrow
icon trigger's box because its `.tor-hit` pseudo "is as wide as the
control" (`TorToolbarMore.vue`'s own comment); the docs stylesheet loads
none of `base.css`, so the limit does not bind, and the house's first
principle stands: "the floor is a HIT-TARGET law, never a box law ... A
button keeps its compact visual and extends its HIT AREA instead".

## 3. The pin — `scripts/docs-hit-check.mjs` (new; beside `docs-mobile-check.mjs`)

**3.1 WHAT IT JUDGES, PER RENDERED BUTTON.** (a) THE SWEEPS: from the
button's centre, `document.elementFromPoint` stepped outward (0.5 px
steps in this pass's harness) in each of the four directions while the
element is the button or inside it. THE REACH IS THE DISTANCE TO THE
FIRST POINT THAT MISSES — never the last point that hit (a true 44.0 px
band whose edge falls on a sample reads 21.5 as its last hit: measured,
22.5 up and 21.5 down on a cured icon button). The first miss must lie
22 px or farther on every side; a clipping ancestor or a later sibling
that eats a band shortens a sweep, which no computed style shows. (b)
THE SQUARE: its four edge midpoints and four corners, 1 px inside each
edge — each `elementFromPoint` the button or inside it. (c) THE TAPS: a
real `touchscreen.tap` on those eight points, a capture-phase listener
on `document` recording each event's target (the button or inside it)
and STOPPING it there, so no copy, wrap or expand action fires: the pin
reads targets, never actions or the clipboard, and the tap is the
witness, never the judge (§1). (d) NO CLIPPING: a button within 22 px
of a scrolling ancestor's visible edge is brought to the middle of that
scroller first (the API page's block lives in the explorer's scrolling
column); a band a scroller cuts is a harness fault to name, never a
pass. (e) NO VACUOUS PASS: a page of the set on which the selector finds
no rendered button is a harness fault (exit 2).

**3.2 THE FINE LEG.** The same pages and widths under a fine pointer:
each button's box equals the coarse leg's (no box grew), and
`getComputedStyle(button, '::before').content` is `none`: the rule is
the pointer's.

**3.3 THE EMULATION.** Chromium through Playwright from `web/node_modules`
(the mobile check's import pattern and plain browser start — §4.4),
device scale 2, light, reduced motion, the viewport 390 × 844 and
1440 × 844 (the height this spec's numbers and captures were read at:
the API page's document height follows the viewport's — 1324 at 844,
1380 at 900). THE TIER AND THE ROOT ARE READ, NOT ASSUMED: each context
reports `matchMedia('(pointer: coarse)').matches` and the root's
computed font size; the coarse leg passes `hasTouch: true` (`isMobile:
true` at 390 only), the fine leg neither; a context whose tier or root
is not the one asked exits 2 naming it. localStorage empty.

**3.4 THE SET.** `/` — the band's three (`[class*="proofCopy"]`, the
module's hashed name matched by its stem); `/quick-start/` — a handbook
page with code blocks, named because the quick start owns it; one API
operation page — the first route under `/api/` in byte order (the listing
sorted: a filesystem's own order is no order) that is neither a dated
version directory nor an entry page (today `/api/abort-a-tus-upload/`);
on both handbook kinds the selector is `.theme-code-block
button.clean-btn`. A button with no box (a hidden tab item) is counted
and not judged; the summary says how many. Flags: `--pages`, `--widths`,
`--base <url>` (an already-served site: nothing started), `--json <file>`
(the manifest the UI review reads: per button the route, width, pointer,
root font size, description, title, box, the four reaches, the eight
square points and what each landed on, the eight tap targets, opacity;
per page the document height), `--quiet`. Twelve loads — 27 s on the
reviewer's box, under a minute here (the lane measures).
A SECOND COARSE PASS: the two code-block pages at 390 once more with the
root font size at 14 px (a second browser started with
`--blink-settings=defaultFontSize=14` — Blink's own setting, the one a
reader's preference changes; a style tag `html { font-size: 14px }` only
if a start argument cannot be passed), the same sweeps and squares; the
landing (px throughout) is not re-judged. Two loads more.

**3.5 THE SERVER AND ITS END.** As the mobile check's: the built tree on
a free LOOPBACK port under the site's base URL, closed on every exit
path; no `build/` or a build older than `docs-site/src` or
`docusaurus.config.ts` exits 2 naming `just docs build`. It never builds.

**3.6 THE VERDICT.** Exit 0: `docs-hit-check: OK — 3 pages × 2 widths × 2 pointers + the 14 px pass, N buttons, every hit area 44 by 44 under a coarse pointer, none under a fine one`. Exit 1, one line per red then a summary, e.g.
`390px /quick-start/ button.clean-btn[title="Copy"] #4: hit 33×34 (up 17.5, down 16.5, left 17, right 16) — under the 44 floor`,
`390px root 14px /quick-start/ button.clean-btn[aria-label="Toggle word wrap"] #1: the square's right edge lands on button.clean-btn — a neighbour's square eats it`. Every load is judged.

## 4. The wiring

**4.1 THE RECIPE.** `justfile`: the `docs` dispatcher gains the
`hit-check` case and its usage line names it; `_docs-hit-check *rest`
runs `node scripts/docs-hit-check.mjs {{ rest }}`, beside
`_docs-mobile-check`. Not inside `_docs-build`.

**4.2 THE DEVTOOL.** `cmd/devtool/delegates.go`: `docsActions` gains
`hit-check` and the usage line names it; `delegates_test.go`'s
`TestDocsActions` lists it among the wants.

**4.3 THE DOCS WORKFLOW** — `.github/workflows/docs.yml`, the `docs` job,
ONE step after "Check the built docs at phone widths (no page pans)" and
before the stale-artifact step; the two install steps above it already
serve both checks and take their names for both (F1):
"Install web deps (the docs checks' Playwright)";
"Install chromium (the docs checks' engine)". The upload and deploy
steps are untouched:

```yaml
      - name: Check the built docs Copy buttons hit area (44 px floor)
        timeout-minutes: 10
        run: just docs hit-check
```

A red fails the job before its upload: the site keeps its previous
deployment.

**4.4 THE VOCABULARY GATE.** `scripts/check-vocabulary.sh`: the pin's
browser-start call is the gate's hit (the Playwright class, as the mobile
check's entry); the allowlist gains the pin's entry — path, the call's
text, the reason — in the SAME commit (the gate reads tracked files).

**4.5 THE DOCS.** `docs-site/README.md`: a short "The hit-area check"
section; `DEVELOPMENT.md`: one sentence in the docs-deploy paragraph,
after the mobile check's.

## 5. The pins and the mutants (A4: what reds; the harness is the implementer's)

- **G1 — the cured build is green.** `./devtool docs build` then `just
  docs hit-check`: exit 0; the landing's three at 53×44; every code block
  button 44×44; the fine leg: no band, the same boxes.
- **G1b — the second pass green on the cured build:** every first miss
  22 or farther at the smaller root.
- **G2 — nothing moves at rest and nothing reflows.** The lane's rest
  captures (task 5.1) are sha256-equal to this spec's `pair/before/`
  (the band at 390 within §2.3's rounding, the difference by declaration
  re-read), and the manifest's document heights equal §2.3's on all three
  pages at those viewports — or a difference is attributed, by name, to a
  landing between `9c0f69d3` and the lane's base.
- **G3 — the registration.** `TestDocsActions` green with `hit-check`
  among the wants; `just docs` alone prints the usage naming it;
  `./devtool docs hit-check --dry-run` names the recipe.
- **G4 — the workflow.** `actionlint -shellcheck='' -pyflakes=''` green
  on `docs.yml`; the step read: after the mobile check, before the upload.
- **G5 — the gates.** `bash scripts/check-vocabulary.sh` green with the
  entry and red without it; `./devtool typos` at the recorded count.
- **M1 — THE BAND'S MUTANT.** The `.proofCopy` coarse block removed,
  rebuilt: reds on `/` at 390 and 1440 coarse (hit 53×32); the other
  pages and the fine leg green. The restore is sha256-verified.
- **M2 — THE CODE BLOCKS' MUTANT.** The `custom.css` block removed,
  rebuilt: reds on `/quick-start/` (every Copy, lone or paired) and on
  the API page at both widths; `/` green.
- **M3 — THE GAP'S MUTANT.** The margin removed (rebuilt): the earlier
  sibling's square is eaten at the DEFAULT root — each WordWrap's right
  first miss about 14 (36 wide) on `/quick-start/`; the Copy's on the
  API page (the earlier sibling there); the landing green.
- **M4 — THE WIDTH LINE.** Both blocks under `(max-width: 640px)`
  (rebuilt): red at 1440 coarse (53×32 and 33×33: no floor on the touch
  plane) AND at 390 fine (a band where the law says none).
- **M5 — THE FLOOR'S LEG REMOVED** (`0.55rem` alone), rebuilt: red at
  the smaller root on `/quick-start/` (each WordWrap's right first miss
  about 17), green at the default root; the API pair, 1440-only, reds at
  the smaller root only in §1's measurement (a cell the pin never runs);
  the restore sha256-equal.
- **THE HARNESS** is the implementer's (A4): rebuilt mutants are the
  honest ones for the module's hashed class; a deletion at load must walk
  the `@media` blocks' `cssRules`; red lines and restores under `impl/`.

## 6. The evidence pair (A18 — a pixel moves in the hover state)

BEFORE (this pass, on build 1259): `~/.tmp-ci/docs-copy-logs/pair/before/`
— 24 clean captures: the landing's band, the first rendered handbook
code block, the API page's block × 390 and 1440 × light and dark × at
rest and with the block hovered; `pair/annotated/` — the same with the
measured boxes drawn (the box solid, the swept hit area dashed with its
size, the centred 44 square dotted); `pair/manifest.json` (each capture's
sha256, the boxes, the opacities at capture). AFTER-PREVIEW for the spec
review: the same names under `pair/after-preview/`, the cure injected.
AFTER: the lane's own build, the same names and recipe (this pass's
`shots.mjs` is the model): Chromium at device scale 2, the viewport
390 × 844 and 1440 × 844, `hasTouch: true` (`isMobile` at 390), the
site's theme by the colour scheme, reduced motion, localStorage empty;
each subject scrolled into view at INTEGER scroll offsets (a fractional
phase re-renders glyph edges); the pointer moved onto the block after
its last scroll for the hover state (the theme paints its buttons then;
the manifest records opacity 0.4); the annotated twins drawn from the
pin's `--json`. READ: at rest equal everywhere but the band at 390
(§2.3's rounding); hovered, ONE button-wide region differs (the sibling
8.8 px left; `31-pair-pixdiff.log`: x 283–326 at 390 on the handbook
block, x 335–377 at 1440 on the API block). The pair goes to the UI
review (GLM-5.3 by A19).

## 7. The zone map (one owner per file; the master sequences the shared ones)

| File | This change's hunk | Shared with |
| --- | --- | --- |
| `docs-site/src/pages/index.module.css` | the `.proofCopy` coarse block | — |
| `docs-site/src/css/custom.css` | one new block (§2.2) | — |
| `scripts/docs-hit-check.mjs` | new | — |
| `justfile` | the `docs` dispatcher's case and usage line; `_docs-hit-check` | none of the three lanes in flight (append-only hunks for any other) |
| `cmd/devtool/delegates.go`, `delegates_test.go` | `docsActions`, the usage line, the test's wants | none textual |
| `.github/workflows/docs.yml` | the `docs` job's one step (§4.3) and the two install steps' names (F1) | none (the screenshots pipeline's workflow is its own file, archived) |
| `scripts/check-vocabulary.sh` | one allowlist entry | any change adding a Playwright script: append-only |
| `docs-site/README.md` | one section | — |
| `DEVELOPMENT.md` | one sentence in the docs-deploy paragraph | none now (the micro edits other paragraphs) |
| `openspec/changes/fix-docs-copy-button-floor/**` | this spec, its two deltas | — |
| `openspec/specs/docs/spec.md`, `openspec/specs/ci-release/spec.md` | the archive step applies the deltas | the master's; `add-mcp-session-store` modifies other requirements of `docs` — disjoint blocks, the second archive applies on the first's result |

The three lanes in flight at the review (`fix-error-copy-by-kind-everywhere`
under `web/`, `add-mcp-session-store` in Go and three handbook pages,
`fix-key-create-returns-its-prefix` in Go) touch none of this zone's
files; no open pull request exists. NOT in the zone: `web/` (an empty
diff under `web/src` is the A18 proof), the mobile check, the theme's
components (no swizzle), `docs-site/package.json` and its lockfile, the
standalone explorer.

## 8. Risks, and what the spec leaves to the implementer

- **A THEME UPGRADE** that renames `theme-code-block` or `clean-btn`, or
  moves the buttons out of the container, leaves the rule unmatched: the
  pin reds on the cured build before anything deploys — its reason; the
  repair is the new hook, never the pin's removal (as for one that
  paints its own `::before` on the buttons, read by the fine leg).
- **THE GAP DEPENDS ON THE THEME'S `0.2rem` AND THE PAIR'S MEAN BOX.** A
  narrower gap or smaller mean box moves the pair under 44 between
  centres at the default root: the earlier sibling's right reach falls
  below 22 and the pin reds (M3's line); a wider one costs nothing.
- **THE ROOT FONT SIZE.** The gap stood on it (round 1's D2): the
  margin's floor leg holds the centres 45.4 px apart at any setting, and
  the pin's second pass reads the root and judges at 14 px (M5 when the
  leg is removed). A reader's LARGER setting scales the theme's leg
  alone: the centres only grow.
- **THE EXPLORER'S SCROLLING COLUMN** clips a band when the button is at
  the column's edge (the button itself is clipped alike): the pin centres
  the button in that scroller first (§3.1d) and names a harness fault.
- **ONE ENGINE, ONE MACHINE.** The pin reads Chromium's coarse-pointer
  media query (WebKit and Firefox are not run); its touch adjustment is
  why the sweep judges (§1). Without the lockfile's browser build it
  prints the remedy and exits 2 (this machine has had 1259 since round
  1; the workflow's install step provides it).
- **THE MECHANICS** are the implementer's (A4): the sweeps' step, the tap
  listener's wording, the second browser's start, the manifest's keys,
  the server's shape, the capture script, the mutant harness.

## 9. The deltas and the archive

`specs/docs/spec.md` MODIFIES "The landing carries the product" — the
nearest whole requirement (the docs site's mobile law already lives
there): the letter carried whole, two pure insertion spans (the law's
paragraph after the no-pan law's; four scenarios after "A page that pans
never deploys"). `specs/ci-release/spec.md` MODIFIES "Tag-triggered
release automation" — one sentence after the mobile check's, as the
mobile check's own archive wrote its sentence in both specs (`e375afe9`).
The rooted assembler `~/.tmp-ci/docs-copy-logs/build-deltas.py` derives
both from the letters at `9c0f69d3` (`--check --root` rc 0, 0 lost words).
