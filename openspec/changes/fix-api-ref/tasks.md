# Tasks: fix-api-ref

## 1. The standalone full-screen explorer

- [x] 1.1 Study the toolchain's static-asset paths: zensical copies raw
       files from `docs_dir` verbatim (verified: `docs/api-reference/`
       lands at `_site/api-reference/`), and nav strings that are not
       markdown pages resolve as per-page relative URLs (verified at
       the site root and from nested pages).
- [x] 1.2 `docs/api-reference/index.html`: the standalone page — no
       docs header/nav/footer/TOC, the explorer owns the viewport under
       one 52px brand bar; the spec URL derives from the bundle's own
       src (base-path-proof); `<noscript>` fallback names the raw JSON.
- [x] 1.3 The docs nav's HTTP API entry links to it
       (`{ "HTTP API" = "api-reference/" }`); the 18-entry tag
       sub-section is gone.
- [x] 1.4 `just _docs-api` keeps only the spec copy
       (`api/openapi-v1.json` → `docs/assets/explorer/openapi-v1.json`);
       `cmd/gendocs-api` is out of the docs build (its deletion is the
       flagged Go-zone follow-up).

## 2. The brand pass

- [x] 2.1 Palette: `--scalar-background-*` / `--scalar-color-*` /
       `--scalar-border-color` / `--scalar-button-1*` /
       `--scalar-link-*` re-bound to the DESIGN.md semantic values,
       light and dark; method/status hues keep Scalar's dialect.
- [x] 2.2 Type: `withDefaultFonts: false`, `--scalar-font` /
       `--scalar-font-code` → IBM Plex Sans / JetBrains Mono (docs
       woff2 faces).
- [x] 2.3 Logo: mono mark inlined in the brand bar (currentColor,
       1.5rem); favicon from `assets/favicon.svg`.
- [x] 2.4 Header hook: `--scalar-custom-header-height: 52px`; the bar
       collapses its "HTTP API" label under 640px.
- [x] 2.5 Three-way theme toggle (system → light → dark) in the brand
       bar, persisted (`tor-api-theme`), system follows the OS live,
       explicit choices pinned via `forceDarkModeState`; Scalar's own
       toggle hidden; pre-boot class resolution (no FOUC).

## 3. Drop the generated pages

- [x] 3.1 The 17 per-tag wrappers and the hand-written
       `reference/api/index.md` deleted; `overrides/api-explorer.html`
       retired.
- [x] 3.2 The `?dims=` filtered-datasets grammar relocated verbatim to
       `reference/query-language.md` (its third home: retired how-to
       page → generated reports page → the query reference).
- [x] 3.3 Link sweep: `developers/api.md`, `developers/index.md`,
       `developers/mcp.md`, `guides/defects.md`, `guides/testruns.md`,
       `reference/index.md`, `docs/README.md`, `zensical.toml` (nav +
       llmstxt globs), `.gitignore` comment.

## 4. Verification

- [x] 4.1 `just docs build` strict-clean (no dangling nav entries, no
       broken links to the dropped pages).
- [x] 4.2 Browser pass against a fresh build serve: explorer renders
       the spec, console clean, nav click-through from a docs page
       lands with zero docs chrome.
- [x] 4.3 Capture pair (light + dark) + mobile reviewed by a
       vision-capable reviewer (token check: tinted ramps, teal/spring
       accents, logo, no default Scalar surfaces).
- [x] 4.4 Theme matrix: boot follows stored/OS; explicit choice
       survives OS flips; system mode follows the OS live.
