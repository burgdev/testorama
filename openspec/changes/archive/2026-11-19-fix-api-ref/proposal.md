# Proposal: fix-api-ref

## Why (owner asks, verbatim)

> "The api ref doc is not good. No generated api ref is needed, but open
> the scalar api ref externally, full screen. Can you adopt style colors
> and stuff to ours and add logo?"

## What changes

### 1. The explorer opens externally, full screen

The API reference is no longer a docs page with the explorer embedded:
it is a standalone page outside the docs shell, and the docs nav's
HTTP API entry links to it.

- `docs/api-reference/index.html`: a raw static file (zensical copies
  it verbatim to `/api-reference/`), full viewport owned by the Scalar
  explorer under one slim Testorama brand bar — no docs header, no
  nav, no footer, no TOC.
- The nav entry is a URL item (`{ "HTTP API" = "api-reference/" }`);
  zensical resolves per-page relative hrefs for non-markdown nav
  strings (verified: `./api-reference/` at the site root,
  `../../api-reference/` from nested pages).
- Self-hosted end to end (air-gap): the vendored bundle, the spec
  copy, and the woff2 fonts all ride `docs/assets/`; no CDN fetch.

### 2. Ours, not Scalar-default (the brand pass)

DESIGN.md tokens applied to Scalar through its supported hooks:

- Colors: `--scalar-*` custom properties re-bound to the semantic
  palette on `body.light-mode` / `body.dark-mode`. Scalar 1.78's
  presets live in `@layer`, so unlayered page CSS wins the cascade —
  no `!important`, no specificity games. Method/status hues keep
  Scalar's dialect (data vocabulary, not brand territory).
- Type: `withDefaultFonts: false` + `--scalar-font` /
  `--scalar-font-code` re-bound to IBM Plex Sans / JetBrains Mono
  (the docs site's own woff2 faces via `assets/fonts.css`).
- Logo: the mono mark inlined in the brand bar (currentColor, 1.5rem,
  per the logo system's adaptive-chrome rule).
- Header hook: the brand bar is the `--scalar-custom-header-height`
  consumer; Scalar's sticky/sidebar/mobile-drawer math accounts for it.
- Theme: a three-way toggle (system → light → dark, the docs palette
  cycle) in the brand bar; Scalar's own toggle is hidden. Explicit
  choices are pinned through `forceDarkModeState` so Scalar's internal
  OS-following store never re-asserts over the visitor's choice; dark
  follows the palette's dark variant (spring accent, tinted ramps).

### 3. The generated pages go away

- The 18 committed pages under `docs/reference/api/` (17 per-tag
  wrappers + the hand-written explorer landing) are deleted; the
  `api-explorer.html` override template is retired with them.
- `just _docs-api` no longer runs `cmd/gendocs-api`; it only refreshes
  the explorer's spec copy (`api/openapi-v1.json` stays the committed
  source of truth, `testo admin openapi` / `just openapi` regenerate).
- The last unique content of the generated pages — the `?dims=`
  filtered-datasets grammar — relocates verbatim to
  `reference/query-language.md`.
- Cross-references repointed (developers/, guides/, reference/index,
  README).

## Impact

Docs-only: the docs tree, the build wiring (justfile `_docs-api`), and
the openspec documentation spec. One known cross-zone follow-up:
`cmd/gendocs-api` (Go) is now dead code whose committed-wrapper drift
test fails once the pages are gone — its removal belongs to the Go
zone, flagged to the orchestrator (this lane must not touch Go files).
