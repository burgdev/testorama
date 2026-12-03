# testorama docs (Docusaurus 3)

Toolchain is pnpm-managed (Node — the same runtime the `web/` workspace
uses): `pnpm install` once, then `just docs` (preview server) and
`just docs build` (the strict gate — broken links, broken markdown
links, and duplicate routes all throw; snippet/includes that miss their
file or section fail the build). Never raw `npm`/`pnpm` inside lanes —
the justfile recipes carry the conventions.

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
