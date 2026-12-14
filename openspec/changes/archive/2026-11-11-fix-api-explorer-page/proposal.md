# Proposal: fix-api-explorer-page

## Why (owner asks, verbatim)

> "The api Explorer is not good (see image)"
>
> "I dont think we need a 'separate' api explorer, replace the HTTP API page
> with the scalar embeded version. Not embed it as content fully (no right
> or left navigation)."
>
> "Should more look like the 2nd image, or even jsut its own page (as
> external link? maybe a short intro and then link to it)"
>
> "What I dont like are the very long names, which look more like
> description. Is this a scalar setting?"

## What changes

### 1. One API page, full-bleed Scalar (no docs chrome around it)

The HTTP API section's landing page IS the Scalar view — not a separate
explorer page embedded as content:

- `docs/reference/api/index.md` becomes the Scalar embed, rendered
  FULL-BLEED: no docs left navigation, no right-side page TOC on this page
  (investigate the zensical page-level layout mechanism: a custom template,
  a full-width layout flag, or the theme's content-block override).
- The separate `docs/reference/api/explorer.md` nav entry goes away (the
  page it pointed to is now the section landing itself).
- Fallback shape (the owner's alternative) if the full-bleed-in-nav renders
  poorly: `index.md` carries a SHORT intro (what the API is, auth/key
  conventions, one paragraph) plus a prominent link to the standalone
  explorer page served full-page without the docs chrome. Pick whichever
  shape matches the 2nd image intent best; the 18 tag-page sub-nav entries
  stay reachable (either as the section's children or linked from the
  intro).

### 2. Short operation names (the data fix, not a Scalar setting)

The long sidebar names come from OUR spec: 257 operations carry
sentence-length `summary` strings. Scalar lists summary + method + path, so
the sidebar reads like descriptions.

- Sweep `internal/server/openapi.go`: every summary becomes a SHORT
  imperative verb phrase (aim <= ~40 chars, e.g. "Export effective
  config"); the removed detail moves verbatim into the operation's
  `description` (nothing is lost).
- Regenerate `api/openapi-v1.json`; the drift tests and the gendocs tag
  pages ride (their headings get shorter too — an improvement).
- The Scalar telemetry-off config block carries over unchanged
  (byte-identical security posture).

## Impact

Docs reference layout + OpenAPI metadata; no behavior change. The API tag
pages' generated content updates at build time from the new summaries.
