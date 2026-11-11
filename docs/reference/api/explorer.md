# API explorer

Browse the HTTP API interactively: the same OpenAPI document the
[generated reference pages](index.md) are built from, rendered by a
self-hosted [Scalar](https://scalar.com) explorer (vendored, no CDN)
embedded directly on this page.

The markdown pages are the primary reference: searchable, linked, and
readable on any screen. Use the explorer to click through paths, expand
schemas and try requests against a running server.

<style>
  .explorer-host { position: relative; height: 85vh; min-height: 480px; }
  .explorer-host #api-reference { height: 100%; }
</style>
<div class="explorer-host">
  <script
    id="api-reference"
    data-configuration='{"telemetry":false,"withDefaultFonts":false,"proxyUrl":"","hideClientButton":true,"agent":{"disabled":true},"showDeveloperTools":"never"}'
    src="../../assets/explorer/scalar-standalone.js"
    defer
  ></script>
  <script id="explorer-spec-url">
    // The builder rewrites the bundle's src for the output tree but
    // cannot know data-url semantics: derive the spec URL from the
    // (rewritten) script src so the spec always sits next to the
    // bundle, under any base path. Runs before the deferred bundle.
    (function () {
      var el = document.getElementById("api-reference");
      el.setAttribute("data-url", el.getAttribute("src").replace(/scalar-standalone\.js$/, "openapi-v1.json"));
    })();
  </script>
</div>

Notes:

- **Try-it requests** need a running server and a token: point Scalar's
  server URL at your instance (it defaults to the spec's `/` base) and
  add an `Authorization: Bearer <token>` header in the request panel.
- The spec the explorer renders is copied at docs-build time from the
  committed `api/openapi-v1.json`; it is exactly as fresh as this site.
- Dark mode follows your OS preference (the same three-way toggle as the
  docs theme, inside the explorer's own settings).
