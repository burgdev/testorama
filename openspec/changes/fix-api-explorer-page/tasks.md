# Tasks: fix-api-explorer-page

## 1. One API page, full-bleed Scalar (no docs chrome)

- [x] 1.1 Investigate the zensical page-level layout mechanism: per-page
       custom template via `template:` front matter + `overrides/`
       (zensical ≥ 0.0.5x, MiniJinja) — chosen mechanism.
- [x] 1.2 `docs/reference/api/index.md` becomes the hand-written Scalar
       embed landing page (title "HTTP API", `template: api-explorer.html`),
       rendered full-bleed: no docs left nav, no tabs bar, no page TOC, no
       footer, no back-to-top, no injected H1, no edit/source buttons —
       the docs header stays as the thin top bar.
- [x] 1.3 `docs/overrides/api-explorer.html`: the full-bleed template
       (empty `site_nav`/`tabs`/`footer` blocks, bare `page.content`,
       page-scoped app-shell CSS feeding Scalar its own
       `--scalar-custom-header-height` hook: 48px < 76.25em ≤ 54px).
- [x] 1.4 The separate `explorer.md` nav entry and page are gone; nav
       restructured with `navigation.indexes` (index.md attached to the
       HTTP API section; the 18 tag pages stay as section children).
- [x] 1.5 The telemetry-off Scalar config block carries over
       byte-identical; the spec-URL derivation script carries over
       verbatim; the vendored bundle is untouched (SHA256SUMS unchanged).
- [x] 1.6 The retired index's unique content is not lost: the `?dims=`
       filtered-datasets grammar moved onto the generated `reports` tag
       page (its endpoints' surface); the tag table is redundant (nav +
       Scalar's sidebar both carry it).
- [x] 1.7 Link sweep: `reference/index.md`, `developers/api.md` repointed
       (explorer.md no longer exists; `developers/index.md` already
       pointed at index.md and its wording still reads correctly).

## 2. Short operation names (the data fix)

- [x] 2.1 All 319 operations in `internal/server/openapi.go`: Summary is
       now a short imperative verb phrase (max 40 chars; the proposal's
       estimate of 257 was an undercount).
- [x] 2.2 Nothing lost: every removed detail moved VERBATIM into a new
       `Desc` field → the OpenAPI `description` (310 routes carry one;
       the 9 whose original summary was already the short phrase needed
       no description).
- [x] 2.3 `api/openapi-v1.json` regenerated (`just openapi`); golden +
       table-drift tests green.
- [x] 2.4 `cmd/gendocs-api` renders descriptions on the tag pages; its
       tests assert descriptions land and summaries stay ≤ 44 chars.
- [x] 2.5 The Scalar explorer's spec copy regenerated (`just docs api`).

## 3. Gates + evidence

- [x] 3.1 `go build ./...`, `go vet`, `just fmt`, `just lint`,
       `just build`, vocabulary gate: green.
- [x] 3.2 `go test ./internal/server/ -run TestOpenAPIGolden -count=1`
       and `go test ./cmd/gendocs-api/ -count=1`: green.
- [x] 3.3 `just docs build` strict: green (byte-stable reruns).
- [x] 3.4 Explorer page verified on the built site: DOM audit + live
       geometry at 1440×900 and 375×812 (Scalar mounted, config intact,
       no docs chrome, sidebar sticky under the 54/48px header, content
       column 1137px at 1440, no horizontal scroll at 375, deep-link
       click-through works, moved descriptions render in the operation
       panel).
- [ ] 3.5 `just check` full suite: BLOCKED, environmental — see the lane
       report (host /home at 91% > the TUI real-route test's hardcoded
       0.90 disk cap → 507 disk-full; concurrent lane batteries cause
       20m timeouts in untouched packages when the host is
       oversubscribed). First `just check` run: every package green
       except that one disk-cap test.
