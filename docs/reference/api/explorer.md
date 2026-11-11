# API explorer

Browse the HTTP API interactively — the same OpenAPI document the
[generated reference pages](index.md) are built from, served by a
self-hosted [Scalar](https://scalar.com) explorer (vendored, no CDN).

The markdown pages are the primary reference — searchable, linked, and
readable on any screen. Use the explorer to click through paths, expand
schemas and try requests against a running server.

<div style="position: relative; padding-bottom: 0; height: 0; overflow: hidden;">
  <iframe
    src="../../assets/explorer/index.html"
    title="Scalar API explorer"
    loading="lazy"
    style="position: absolute; top: 0; left: 0; width: 100%; height: 85vh; min-height: 480px; border: 1px solid var(--md-typeset-table-border-color, rgba(0,0,0,.12)); border-radius: 4px; background: #fff;"
  ></iframe>
</div>

Notes:

- **Try-it requests** need a running server and a token: point Scalar's
  server URL at your instance (it defaults to the spec's `/` base) and
  add an `Authorization: Bearer <token>` header in the request panel.
- The spec the explorer renders is copied at docs-build time from the
  committed `api/openapi-v1.json` — it is exactly as fresh as this site.
- Dark mode follows your OS preference (the same three-way toggle as the
  docs theme, inside the explorer's own settings).
