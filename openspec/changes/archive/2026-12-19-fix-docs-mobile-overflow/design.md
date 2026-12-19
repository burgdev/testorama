# Design: fix-docs-mobile-overflow

The law is in `proposal.md` (the owner's words, the master's law, the
owner list). This file is the mechanism: what was measured, the two CSS
edits, the pin and its wiring, the mutants, the evidence pair, the zone
map and the risks. Symbols, never line numbers.

## 1. What was measured (the clone's build of `ffdb38b2`, served on loopback; Chromium, device scale 2, mobile)

| Load | innerWidth | clientWidth | scrollWidth | Reads |
| --- | --- | --- | --- | --- |
| `/` at 412, 390, 360, 320 (light and dark) | 520 | 412, 390, 360, 320 | 520 | the phone's layout viewport grows to the overflow; the page pans (+108, +130, +160, +200) |
| `/guides/` at the four widths | the screen's | the screen's | the screen's | fits; 0 elements past the viewport |
| the 54 pages outside `api/` (the two rows above among them) × 4 widths | the screen's | the screen's | the screen's | fit; `/reference/cli/` 1325 and `/reference/query-language/` 133 elements past the viewport at 390, every one clipped by its own scrolling box |
| the sidebar open, the lightbox open (four widths) | the screen's | the screen's | the screen's | fit (`11-probe-states.log`) |
| `/` at 640, 768, 1000, 1024, 1100, 1280, 1440 (desktop) | the screen's | the screen's | the screen's | fit; the hero grid's min-content 328 at 1024 and 1280 |
| the live site, `/` at 412 and 390 | 520 | 412, 390 | 520 | the same stylesheet (`styles.ece39439.css`), the same numbers |

THE OVERFLOW CHAIN at 412 (`04-probe-mincontent-landing-412.log`):
`section.proof` 520 → `.container.proofGrid` 520 → `.proofRight` 504 →
`.proofCodeBlock` 504 → `.proofCmd` 480 → `span.proofComment`
(`display: block`, `white-space: pre`, `min-width: auto`, box 331.1,
scrollWidth 480, no child). The three numbers that matter: the
comment's text is 480 wide, its box 331, the document 520 — at every
phone width, because the text does not reflow.

THE REMOVALS (`05-ab-landing-comment.log`, `04-…`): the comment allowed
to wrap (`white-space: normal` injected) → innerWidth = scrollWidth =
412, 390, 360, 320; `section.proof` hidden → the same. Nothing else on
the landing overflows the document: the tour's tab row is a scroll
container (its tabs past the viewport at 390 and below are clipped by
it), the commands are scroll containers.

THE THEME'S DEFAULTS the handbook stands on (`09-probe-styles-js-detectors.log`,
computed): `table` `display: block; overflow-x: auto` — TWO rules in
the compiled sheet, `pre,table{overflow:auto}` and `table{…display:block…}`
(the review's D1); `pre` `overflow-x: auto`; `img` `max-width: 100%`;
`body` `word-wrap: break-word` (computed `overflow-wrap: break-word`,
inherited by `.markdown`; a 120-character token in prose, in a link, in
inline code: no pan). THE ESCAPES (the same log, injected): a `pre` with
`overflow: visible` → innerWidth 1560, scrollWidth 1832; an image
forced to 1440 without `max-width` → 1456; a table with `display:
table` → 4805. Three defaults, load-bearing, none of them ours.

THE RULE REJECTED BY MEASUREMENT, AND THE BELT THAT MOVES NOTHING:
`overflow-wrap: anywhere` on the handbook's inline code moves pixels on
six of seven table pages at 390 and 360 (`15-pixel-ab-inline-code.log`:
`/self-hosting/configuration/` 6353 → 8526 tall at 390); the three-rule
belt of §2.2 moves none at any tier (`r2-03-belt-T1-pixel-identity.log`,
`r2-06-settle-viewport-height.log`: sha256-equal captures, light and
dark, on `/self-hosting/configuration/`, `/guides/js-detectors/`,
`/reference/cli/`, `/guides/testruns/`, `/quick-start/` at 390, 360,
1280 and 1440 — `/guides/testruns/`'s figures 720 at 1440 before and
after). The two-rule belt of round 1 did move: under the M2 deletion it
held no table (`/self-hosting/configuration/` 1064,
`/reference/query-language/` 472, `/guides/js-detectors/` 922 —
`r2-02-belt-M2-deletion.log`), and its figure rule lifted the site's
own 720px cap to the 823px column at 1440 (the review's D1, D2).

THE OWNER'S SECOND SCREENSHOT, MEASURED (`r2-07-owners-path-before.log`,
`owners-path/before-412-*.png`): the landing at 412 reads 520; the
reader's pinch (CDP page scale 1.3: the visual viewport 316.9 wide) and
one wheel of the overflow pan it to `pageLeft` 203 (= 520 − 316.9); the
landing's "Guides" door link routes client-side to `/guides/`, which
reads innerWidth 412, scrollWidth 412 and `pageLeft` 94.6 — the layout
viewport returned to the screen's width, the visual viewport's offset
came along and was clamped (412 − 316.9). The screenshot shows the
guides page's left edge cut, the freshness note among the clipped
lines: the owner's second picture. At zoom 1 every step reads
`pageLeft` 0 (`r2-07b-*.log`); the device's zoom is the review's
inference, the emulation's a parameter, and `scrollTo` cannot make the
pan (`14-shot-panned.log`). On the cured tree (the cure injected) the
walk has nothing of the page's own to pan: a deliberate pinch still
pans the zoomed view by 95, the browser's behaviour on any page
(`r2-07-owners-path-after-preview.log`).

## 2. The cure — two edits, no redesign (DESIGN.md's law: the tokens, the type and the spacing stay)

**2.1 THE CAUSE — `docs-site/src/pages/index.module.css`, `.proofComment`.**
`white-space: pre` becomes `white-space: pre-wrap` and the rule gains
`overflow-wrap: anywhere`. The comment is prose: it wraps inside
`.proofCmd`'s width (the `pre-wrap` keeps the "# " prefix and any
aligned spaces a comment may carry; `anywhere` lets a token with no
break — a long flag name in a comment — break instead of inflating the
flex column's content minimum). The commands keep `.proofCode` as it
is: `white-space: pre`, `overflow-x: auto`, `flex: 1`, `min-width: 0`
("long commands scroll, never wrap mid-flag" — the landing design's
own law). The rule's comment says so in one line. A pixel moves here,
and only here: at phone widths the second comment takes a second line,
a third at 320 (47.6px at 412, 390 and 360; 71.4 at 320).

**2.2 THE BELT — `docs-site/src/css/custom.css`, one new block, "the no-pan law".**
Three rules restating the three defaults the escapes proved
load-bearing, scoped to the handbook's prose so nothing else moves:

```
.markdown pre, .markdown table { overflow-x: auto; max-width: 100%; }
.markdown table { display: block; }
.markdown img { max-width: 100%; }
```

The theme's table default is TWO rules — `pre, table { overflow: auto }`
and `table { display: block }` — and the belt restates both: `overflow-x`
does nothing on a `display: table` box (the review's D1: under M2's
deletion the round-1 two-rule belt let `/self-hosting/configuration/`
pan to 1064, `/reference/query-language/` 472, `/guides/js-detectors/`
922 — `r2-02-belt-M2-deletion.log`; these three rules hold all five
pages at 390). Pixel-identical today at every tier (the theme already
says the same), ours tomorrow: a theme upgrade cannot drop the defaults
silently, and the mutant M2 (§5) proves the belt holds when the theme's
rules are deleted, on both halves. The block's comment carries the law
and the measurement in three lines. NOT in the belt, by measurement:
`figure.shot` and its trigger — `figure.shot { max-width: min(100%,
720px) }` is OUR rule, not a theme default, and a `max-width: 100%` on
the figure ties its specificity and, appended after it, lifted the
handbook's figures from 720 to the 823px column at 1440 (the review's
D2; nothing at 390 or 360 can see a figure rule move): the cap stays;
`overflow-wrap: anywhere` on inline code (§1), a `min-width: 0` on the
hero grid's children (the grid's min-content is 328: the capture's
percentage width holds no track open), any breakpoint (640 and 1023
only, `web/STYLEGUIDE.md` L8), any motion (reduced motion untouched).

**2.3 THE A18 PROOF.** Pixels move on the landing (2.1): a UI review is
owed, with the pair of §6. The handbook pages move none at any tier:
the proof is the injected A/B on ONE build (the belt's rules added by
`addStyleTag` after load, the captures sha256-equal at 390, 360, 1280
and 1440, light and dark, on the five pages of §1 — the desktop widths
are where a figure rule would show, the site's 720px cap binding
against the 823px column) — re-run by the implementer with the belt's
final text; my run is `r2-03-belt-T1-pixel-identity.log` and
`r2-06-settle-viewport-height.log`. THE STABLE CAPTURE (measured): a
`fullPage` capture of a 28,790-device-pixel page is not stable under
`captureBeyondViewport` — consecutive captures of one state differed
over the first screen (`r2-04b-flake-stability.log`: the sticky navbar
and TOC) — so the proof sets the viewport to the document's height and
takes a plain viewport capture, twice, until two consecutive captures
are sha256-equal, before the belt is injected and after.

## 3. The pin — `scripts/docs-mobile-check.mjs` (new; the docs site's repo-level checks live beside it: `docs-versions-check.mjs`, `docs-screenshots.mjs`)

**3.1 WHAT IT JUDGES.** A page FITS at a width when, after `load` and
`document.fonts.ready` (the mono font decides the comment's width) and
a short settle: `document.documentElement.scrollWidth ===
window.innerWidth === the viewport's width` (the width the context
sets — the SCREEN's, never read back from the page: on today's landing
`innerWidth` itself reads 520). A page PANS otherwise. Both numbers are
read because the layout viewport's growth is itself the symptom.

**3.2 WHAT IT NAMES.** The element at the END of the overflow chain:
from `html`, descend into the child that carries the overflow — its
box's right edge past the screen, or its content's (a box that fits
while its `scrollWidth` runs past its `clientWidth` under
`overflow-x: visible`) — skipping `position: fixed`
followers of the wider layout viewport (`.navbar-sidebar__backdrop`)
and boxes parked off-canvas by design (`left` at or past the screen
width: the skip link); the first element with no such child is named:
tag, its classes, its box's or its content's right edge, its overflow
past the screen, and up to three ancestors with their computed
`display`, `overflow-x`, `min-width` and `white-space` — the chain that
finds the rule. A pan with no such element names `html` and says so.

**3.3 THE EMULATION.** Chromium (the one engine the repo installs;
Playwright resolves from `web/node_modules`, the
`docs-screenshots.mjs` import pattern), device scale 2, `isMobile:
true`, no touch, light (`colorScheme: 'light'`), reduced motion, a
phone's portrait height. One context per load; localStorage empty.

**3.4 THE SET.** Walked from the BUILT tree (`docs-site/build`): every
`index.html` is a route (the root's is `/`; `api-reference/index.html`
is a page like any other — it deploys); `404.html` is not a route
(what a server answers there is the server's: `docusaurus serve`
answered the SPA's landing — the sweep's trap, `06-sweep`; a plain
static server the NotFound page, which fits) — one probe of a path that
does not exist stands for the missing-route page. The widths 412, 390, 360 and 320. Under `api/`,
per version: the entry page, every tag page (the nine category intros:
`ingest`, `query`, `live`, `ops`, `triage`, `metrics`, `uploads`,
`imports`, `detectors`) and the first operation page of each tag, read
from the generated sidebar the build consumed (`docs-site/api/sidebar.ts`
and `api/<version>/sidebar.ts`: a category per tag, its items the
operations; the built pages' sidebar markup carries the operation
links only inside its collapsed menu) — the generated operation pages
share one template. Flags: `--all` (every API page
too; the by-hand sweep), `--pages` (a comma list; by hand), `--widths`,
`--base <url>` (an already-served site: nothing is started), `--json
<file>` (the manifest: per load the route, the theme, the width, the
three numbers, the named element — the UI review reads it), `--shots
<dir>` with `--themes light,dark` (the pair's captures: the viewport a
phone sees and the full page, named `<route>-<theme>-<width>-{viewport,full}.png`;
the page is scrolled through first so lazy figures load), `--quiet`
(the two result lines alone). The default set is about 93 pages × 4
widths, about 370 loads, ~0.9 s each sequential on this box (measured,
`06-sweep`); the implementer may run contexts concurrently; the
workflow bounds the step at twenty minutes.

**3.5 THE SERVER AND ITS END.** Without `--base` the pin serves the
built tree on a free LOOPBACK port under the site's base URL, waits for
its first 200, runs, and tears the server down on every exit path —
success, failure, a signal — its pid recorded, nothing left listening
(the lane law: the master's sweep finds no server from it). It never
builds (the build is the lock's and the minutes): a missing `build/`
exits 2 naming `just docs build`. The recipe refuses a build older than
`docs-site/src` or `docusaurus.config.ts` the same way. The server's
shape (the site's own `serve` command on `127.0.0.1`, or the directory
served from the script) is the implementer's; `_docs-serve-prod` binds
every interface and is NOT the shape — a gate binds loopback.

**3.6 THE VERDICT.** Exit 0 when every load fits; exit 1 when any pans,
one line per pan — `390px /: the document is wider than the screen — scrollWidth 520, window.innerWidth 520, the screen 390; element at the end of the overflow chain: span.proofComment (content right 520, +130)` then its ancestors — and a summary line either way (`docs-mobile-check: OK — 368 loads fit` / `docs-mobile-check: 3 of 368 loads pan`). Every load is judged; the run does not stop at the first red (one run shows the whole picture).

## 4. The wiring

**4.1 THE RECIPE.** `justfile`: the `docs` dispatcher gains the `mobile-check` case (and its usage line names it); the recipe `_docs-mobile-check` runs `node scripts/docs-mobile-check.mjs` with the flags through (`just docs mobile-check --all`). Not inside `_docs-build`: the build is the lock's, the check is its own gate after it.

**4.2 THE DEVTOOL.** `cmd/devtool/delegates.go`: `docsActions` gains `mobile-check` and the usage line names it (`dev docs mobile-check` → `just docs mobile-check`); `delegates_test.go`'s `TestDocsActions` lists it among the wants. `registry.go`'s help ("build | serve | serve-prod | …") already elides.

**4.3 THE DOCS WORKFLOW** — `.github/workflows/docs.yml`, the `docs` job, three steps AFTER "Build docs (strict Docusaurus build)" and before the artifact work (actionlint-clean; the sibling change's capture lives in its own workflow file, `docs-screenshots.yml` — no file shared):

```yaml
      - name: Install web deps (the mobile check's Playwright)
        run: just web install
      - name: Install chromium (the mobile check's engine)
        run: cd web && pnpm exec playwright install --with-deps chromium
      - name: Check the built docs at phone widths (no page pans)
        timeout-minutes: 20
        run: just docs mobile-check
```

The install lines are ci.yaml's `release-e2e` job's own (the journey
lane's chromium). Cost (the review measured it): `just web install` 6
s on the runner, chromium about a minute, the check 0.43–0.46 s per
load on this box (≈ 3 min; 6–9 on a runner; the standalone
`/api-reference/` ≈ 1.9 s a load) — the docs job (3.3–7.5 min today)
lands at ≈ 8–17 min under its thirty; the step is bounded at twenty
(fifteen left 1.6–2.5× headroom; concurrency is the implementer's). A
red check fails the job before its upload: the site keeps its previous
deployment (the ci-release delta's letter).

**4.4 THE VOCABULARY GATE.** `scripts/check-vocabulary.sh`: the pin's
browser-start call is Playwright's API (the `docs-screenshots.mjs`
class); the allowlist gains the pin's entry — path, the call's text,
the reason — as its siblings did at their landing, and in the SAME
commit as the pin (the gate reads tracked files only: a pin without its
entry is a red gate). The entry's exact text is the implementer's copy
of the class's.

**4.5 THE DOCS.** `docs-site/README.md`: a short "The mobile check"
section (the law in one sentence, the command, `--all`, `--base`, the
mutant's name). `DEVELOPMENT.md`: one sentence in the docs-deploy
paragraph (after the build, the mobile check; a red check never
uploads). The sibling change edits DEVELOPMENT.md's screenshot section
— disjoint.

## 5. The pins and the mutants (A4: what reds; the harness is the implementer's, the logs under the lane's dir)

- **G1 — the cured build is green.** `just docs build` then `just docs
  mobile-check`: exit 0, every load `innerWidth === scrollWidth === the
  width`; the landing at 412, 390, 360, 320 reads 412, 390, 360, 320
  (the before read 520 at each).
- **G2 — the belt moves no pixel.** The injected A/B of §2.3 with the
  belt's final text: sha256-equal captures on the five pages at 390 and
  360, light and dark, and `/guides/testruns/` at 1440, light and dark
  (the column is 823 px there: the site's 720 px figure cap binds and
  nothing at 390 or 360 can see a figure rule move).
- **M1 — THE CAUSE'S MUTANT (the brief's).** `.proofComment` restored
  to `white-space: pre` (the `pre-wrap` and the `overflow-wrap`
  removed), rebuilt: the pin reds on `/` at 390 — and at 412, 360 and
  320 — naming `span.proofComment` with its ancestors; every other
  page of the default set green. The restore is sha256-verified against
  the cured file.
- **M2 — THE BELT'S MUTANT.** The theme's own rules deleted at load
  (the CSSOM rules `pre, table { overflow: auto }` and the table's
  `display: block`, by an init script — the simulation of a theme
  upgrade that drops them): WITH the belt the five pages of §1 and
  `/reference/query-language/` still read the screen's width at 390;
  with the belt's `pre, table` rule
  removed (rebuilt) under the same deletion the pin reds on
  `/reference/cli/` at 390 naming the element at the end of the chain
  (a Prism token inside the `pre`), the `pre` among its ancestors; with
  the belt's `.markdown table { display: block }` removed (rebuilt)
  under the same deletion the pin reds on `/self-hosting/configuration/`
  at 390, the `table` among its ancestors (1064 without, 390 with). The
  belt is not dead CSS: this is its reason.
- **G3 — the registration.** `TestDocsActions` green with `mobile-check`
  among the wants; `just docs` with no action prints the usage line
  naming it; `./devtool docs mobile-check --dry-run` names the recipe.
- **G4 — the workflow.** `actionlint -shellcheck='' -pyflakes=''` green
  on `docs.yml`; the step's order read: after the build, before the
  upload.
- **G5 — the gates.** `bash scripts/check-vocabulary.sh` green with the
  entry (red without it: the pin's own browser-start call is the hit —
  the entry's pin); `./devtool typos` at the recorded count.

## 6. The evidence pair (A18 — pixels move on the landing)

BEFORE: the HEAD build, captured in this pass
(`~/.tmp-ci/docs-mobile-logs/before/`): `/`, `/guides/`,
`/reference/cli/`, `/reference/query-language/` × 390 and 360 × light
and dark × the viewport and the full page (32 PNGs), plus the
quick-start band in the viewport at 412
(`index-light-412-proof.png`: the comment running past the right edge).
The landing's full-page capture is 1040 device pixels wide at both
widths — 520 CSS pixels, the pan made visible.
`/guides/testruns/` at 1440, light and dark, is captured too (its
figures 720 wide: the cap the belt must not lift). AFTER: the
implementation lane's `just docs mobile-check --shots <dir> --themes
light,dark --json <file>` on the cured build, the same names, the same
four pages at 390 and 360 and `/guides/testruns/` at 1440; the landing's
full-page capture reads 780 and 720 device pixels (390 and 360 CSS).
THE OWNER'S PATH, by hand (`--shots` cannot pan; a ~40-line script:
CDP `Emulation.setPageScaleFactor` 1.3 is the reader's pinch, one wheel
of the overflow is the pan — `scrollTo` is not; mine is
`r2-owners-path.mjs`): BEFORE the landing panned right by the overflow
at 412 (the hero's title and buttons cut at the left: the owner's first
screenshot) and the walk landing → the "Guides" door link → `/guides/`
at zoom 1.3 (the guides page's left edge clipped, `pageLeft` 94.6: the
second); AFTER the same walk at zoom 1 — nothing of the page's own to
pan, every step `pageLeft` 0, the guides page whole after the route —
and at 1.3, where a deliberate pinch pans the zoomed view by 95 as it
does on any page (the browser's zoom, not the landing's: said on the
capture's label). Plus a fresh load of `/guides/` at 412 before and
after, labelled "fits both times: the handbook was never the panner".
THE ORDER: if `add-docs-screenshots-ci` lands first and rewrites
`/guides/testruns/`, BEFORE is re-captured from the new `main` (the
pair must stay comparable). The pair and the manifest go to the UI
review (GLM-5.3 by A19; the captures at device scale 2, reduced motion,
localStorage empty); the wrapped comment's continuation lines start
flush left under the "#" — a hanging indent is the UI review's call.

## 7. The zone map (one owner per file; the master sequences the shared ones)

| File | This change's hunk | Shared with |
| --- | --- | --- |
| `docs-site/src/pages/index.module.css` | `.proofComment` (one rule) | — |
| `docs-site/src/css/custom.css` | one new block (§2.2) | — |
| `scripts/docs-mobile-check.mjs` | new | — |
| `justfile` | the `docs` dispatcher's case and usage line; `_docs-mobile-check` | `add-docs-screenshots-ci` (its `_docs-screenshots` message, a possible recipe): disjoint hunks; the second to land rebases its own |
| `cmd/devtool/delegates.go`, `delegates_test.go` | `docsActions`, the usage line, the test's wants | none textual: the sibling adds a new file (`docs_shots_test.go`) there |
| `.github/workflows/docs.yml` | the `docs` job's three steps (§4.3) | none now: `add-docs-screenshots-ci`'s capture lives in its own workflow file (`docs-screenshots.yml`) — the collision is dissolved; the pair's comparability order stays in §6 |
| `scripts/check-vocabulary.sh` | one allowlist entry | any change adding a Playwright script: append-only |
| `docs-site/README.md` | one section | — |
| `DEVELOPMENT.md` | one sentence in the docs-deploy paragraph | `add-docs-screenshots-ci` (the screenshot section): disjoint |
| `openspec/changes/fix-docs-mobile-overflow/**` | this spec | — |
| `openspec/specs/{docs,ci-release}/spec.md` | the archive step applies the deltas | the master's |

NOT in the zone: `web/` (an empty diff — the A18 proof for the app is
the empty diff under `web/src`), `ci.yaml`, `release.yml`,
`scripts/docs-screenshots.mjs`, `FreshnessNote.tsx`. The pin's default
set judges `docs-site/docs/self-hosting/{auth,kubernetes,serverless}.md`
at the landing train: `add-oidc-state-store` landed on `main`
(`c510005e`) while this lane sat at `ffdb38b2` — no textual collision,
the pages are the pin's to judge.

## 8. Risks, and what the spec leaves to the implementer (the code review reads it)

- **A STALE BUILD** passes a stale pin: the recipe's staleness refusal
  (§3.5) is the guard; the workflow builds and checks in one job.
- **THE SAMPLE UNDER `api/`** can miss a page: the tag pages are
  discovered (a new tag is covered by construction); `--all` is the
  by-hand sweep; a red `--all` is a red gate at the next sample fix.
- **ONE ENGINE.** The layout viewport's growth is Chromium's mobile
  behaviour, measured in its emulation; Firefox and WebKit are not run
  (the repo installs chromium alone, as the journey lane does).
- **THE TABLET AND DESKTOP TIERS** are measured once by hand (640
  to 1440 fit, `08-`, `10-`) and not in the pin: the law's 'every viewport
  from 320 up' is proven at the four phone widths; a tablet-only regression
  is caught only by a by-hand `--widths 768,1280`.
- **LAZY FIGURES** in the full-page captures: `--shots` scrolls the
  page through first; a figure that never loads is a capture the UI
  review sees and names.
- **THE MECHANICS** are the implementer's (A4): the server's shape, the
  port pick, the concurrency, the output's wording beyond §3.2 and
  §3.6's required fields, the mutant harness, the JSON's exact keys.

## 9. The deltas and the archive

`specs/docs/spec.md` MODIFIES "The landing carries the product" (the
nearest whole requirement: none under `docs` speaks of the layout; the
whole letter carried, two pure insertion spans: the law, three
scenarios). `specs/ci-release/spec.md` MODIFIES "Tag-triggered release
automation" (two spans: the docs workflow runs the check between its
build and its upload; the scenario "A page that pans never deploys").
The rooted assembler `~/.tmp-ci/docs-mobile-logs/build-deltas.py`
derives both from the letter at `ffdb38b2` (`--check --root` rc 0, 0
lost words).
