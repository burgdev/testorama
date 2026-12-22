# testorama docs (Docusaurus 3)

Toolchain is pnpm-managed (Node — the same runtime the `web/` workspace
uses): `pnpm install` once, then `just docs` (preview server) and
`just docs build` (the strict gate — broken links, broken markdown
links, and duplicate routes all throw; snippet/includes that miss their
file or section fail the build). Never raw `npm`/`pnpm` inside lanes —
the justfile recipes carry the conventions.

The build is COLD on every run (openspec fix-docs-build-stale-include):
`_docs-build` runs the site's production build with Docusaurus's own
persistent-cache switch (`DOCUSAURUS_NO_PERSISTENT_CACHE=1` on its build
line), so the bundler's cache is neither read nor written, whatever an
earlier build left on disk. Why: a page's snippet include is read by a
plain file read inside the bundler (`remark/snippets.mjs`), and the
bundler's persistent cache keys a compiled page on its markdown alone,
so a warm build showed an include as it was, not as the tree had it.
The price is the cold compile each time: about 80 s to 100 s a build on
this box, against 27 s to 42 s warm. The recipe removes no directory:
the two production packs an earlier build left under
`node_modules/.cache/webpack/` (`client-production-en` and
`server-production-en`, about 1 GB a clone) are dead weight until you
remove them by hand. `just docs serve` is outside the cold law: the
preview server keeps its own pack (`client-development-en`) under the
same parent. The proof that the switch holds is the committed-tree
battery's docs leg, `just battery-docs`, which builds twice: its second
build follows a change to a file a page embeds.

## Shape

- **The handbook** — `docs/`, served at the site root `/` with NATIVE
  versioning under SEMVER names: the rolling docs are the default (the
  apiversion model — `latest` is the canonical edge), every released
  handbook version is a semver cut (`/0.1.0/`-style subpaths and the
  navbar version dropdown). Cut one with `pnpm exec docusaurus
  docs:version <semver>` at each release — the dated 2026-11-09
  snapshot was a category error (no product version ever shipped under
  a date) and is gone; DATED names live on the API axis only. The
  handbook's index page lives at `/docs` (`slug: /docs`); the site
  root `/` is the product landing (`src/pages/index.tsx`).
- **The API reference** — `api/` (all generated), served at `/api` by a
  dedicated plugin-content-docs instance: the trying-pan/PaloAlto
  `docusaurus-plugin-openapi-docs` renders the OpenAPI spec — the
  DEFAULT internal reference. The version set comes from
  `static/openapi-specs/` (one committed DATED artifact per registry
  version + the gitignored `current.json` rolling copy); the sidebar's
  version selector jumps between them.
- **The Scalar standalone** — `static/api-reference/index.html`, the
  linked full-screen external explorer (fix-api-ref), unchanged; linked
  prominently from the API sidebar, the footer, and the handbook's
  reference pages.
- **Theming** — `src/css/custom.css` (the brand.css/fonts.css/shots.css
  port onto Infima variables: teal/olive light, spring/lime dark) +
  `src/css/fonts/` self-hosted. The screenshot figures ride
  `src/components/Shot.tsx` + the generated capture registry.

## Generated trees (gitignored — the just recipes own them)

| Tree | Recipe | Source of truth |
| --- | --- | --- |
| `api/` (330 ops + tags + info + sidebars) | `just docs api` → `pnpm gen:api` | `static/openapi-specs/*.json` ← `api/openapi-v1.json` |
| `docs/changelog/` | `just docs changelogs` | `changelogs/*.md` |
| `static/schemas/` | `just docs schemas` | `schemas/config.*.json` |
| `static/openapi-specs/current.json` | `just docs api` | `api/openapi-v1.json` |
| `static/assets/explorer/openapi-v1.json` | `just docs api` | `api/openapi-v1.json` |
| `src/generated/` + `static/screenshots/` | `just docs screenshots` | the live demo |
| `.generated/docs-cli/` | `just docs cli` | `cmd/gendocs-cli` from the binary |

The hand-written `docs/reference/{cli,config}.md` wrappers embed the
staged `.generated/docs-cli` pages through the snippet plugin (below).

## The snippet/include compat layer

`remark/snippets.mjs` keeps the Zensical embed syntaxes working
verbatim:

- fenced `--8<-- "examples/…:section"` — the code fence's language wins,
  the file's `[start:id]`…`[end:id]` window provides the content;
- `{/* --8<-- ".generated/docs-cli/cli.md" */}` — bare MARKDOWN includes ride
  an MDX comment (a raw `--8<--` line outside a fence can never reach a
  remark plugin: MDX parses `<--` as JSX during parse);
- `{% include "…" %}` paragraphs — kept for included markdown that
  itself carries snippet lines.

Paths resolve against the page dir, `docs-site/`, then the repo root —
the old `base_path = ["..", "."]` contract. Missing file or section ⇒
build failure.

## The mobile check (the document never scrolls sideways)

`just docs mobile-check` (openspec fix-docs-mobile-overflow;
`scripts/docs-mobile-check.mjs`) proves the BUILT site at the phone
widths 412, 390, 360 and 320: on every page the document's width is the
screen's (`scrollWidth === window.innerWidth === the viewport's width` —
never `innerWidth` alone: a phone's layout viewport grows to a page's
overflow, so it reads "fits" on the very page that pans). It serves
`build/` on a free loopback port of its own, judges every route the
build writes plus the API reference's per-version sample (`--all`
sweeps every API page), names the element at the end of the overflow
chain when a page pans, and exits 1. The docs workflow runs it between
its build and its upload; a missing or stale build exits 2 (`just docs
build` first). By hand: `just docs mobile-check --pages /,/guides/`,
`--widths 768,1280` for the tablet and desktop tiers, `--base <url>`
against an already-served site, `--shots <dir> --themes light,dark
--json <file>` for the evidence pair (through `just docs mobile-check`:
`./devtool` keeps `--json` for its own result). Playwright is read from
`web/node_modules` — the check installs nothing. The law it pins lives
in `src/css/custom.css` ("the no-pan law": code blocks, tables and
images scroll or shrink inside their box, never the page) and in the
landing's `.proofComment` (a comment is prose and wraps; a command is
code and keeps its sideways scroll).

## The hit-area check (every Copy button's hit area is 44 by 44 on a coarse pointer)

`just docs hit-check` (openspec fix-docs-copy-button-floor;
`scripts/docs-hit-check.mjs`) proves the BUILT site's Copy buttons: the
quick-start band's three on the landing, and every code block's on
`/quick-start/` and on the first API operation page, at 390 and 1440.
Under a coarse pointer (`hasTouch`) each rendered button's hit area is
swept from its centre with `document.elementFromPoint` — the reach read
to the FIRST miss, 22 px or farther on every side — and the eight points
of a centred 44 px square (its edge midpoints and corners, 1 px inside)
must each land on the button: the judges; the same eight points are
tapped for real, the target recorded (the events are stopped, so nothing
fires): a witness, because Chromium's touch adjustment pulls a near-miss
onto a clickable target. A
second browser at a 14 px root font size (Blink's own setting) re-judges
the code-block pages, where the theme's rem gap once let the earlier
sibling's square be eaten. A fine pointer must read the same boxes and no
`::before` band. A button in a hidden tab item is counted, not judged.
It serves `build/` on a free loopback port of its own and exits 1 naming
the page, the width, the button and the measured hit area; 2 is a harness
fault (no or stale build, a false tier or root, a page without a rendered
button, a page that never signals hydration, a scroller's edge over a square). The docs workflow runs it right after the mobile check. By hand:
`just docs hit-check --pages /,/quick-start/`, `--base <url>`, `--json
<file>` for the manifest (through `./devtool`: `--json` is its own, and the check's own flags are refused — pass them through `just`). The
law lives in `src/css/custom.css` ("the Copy buttons' floor") and the
landing's `.proofCopy` coarse block. Its mutants: the band's block
removed, the custom block removed, the margin removed (a sibling's square
eaten), both blocks on a width line, the margin's floor leg removed (red
at the 14 px root). Playwright is read from `web/node_modules` — the
check installs nothing.

## API version artifacts — the shaper gap

`internal/apiversion`'s registry is the truth; `just docs build` runs
`scripts/docs-versions-check.mjs` to keep `static/openapi-specs/`
(the API axis, DATED names) and the handbook's `versions.json` +
`versioned_docs/` (SEMVER names only) each in lockstep with its own
axis. The registry's dated versions will carry response shapers for
non-canonical views, but NO CLI emits a versioned spec artifact through
them today (`testorama openapi` emits only the canonical rolling spec).
While that is true, every dated artifact IS THE CANONICAL SPEC AS OF
ITS CUT DATE — not necessarily the release-date commit's file (the
2026-11-09 artifact was cut after later canonical additions landed, so
it carries more paths than the 2026-11-09 commit did; its dated VIEW is
unaffected — 2026-11-09 registers no shapers, so the dated view and the
canonical view coincide). The check therefore content-compares each
dated artifact against `api/openapi-v1.json` and fails on drift. When a
shaper-carrying version lands, cut its artifact through the shaper —
never by copying the rolling spec — and replace the content-compare in
docs-versions-check.mjs.

## Retired with Zensical

The old `docs/` tree (zensical.toml, overrides/, the uv toolchain at
pyproject/uv.lock) is gone. Two built-in Zensical niceties did not
carry a Docusaurus equivalent: the llms.txt/llms-full.txt index (a
community plugin can bring it back if missed) and social OG cards
(og:image metadata per page). Search is served offline by
`@easyops-cn/docusaurus-search-local`.
