---
title: HTTP API
description: Interactive OpenAPI explorer for the Testorama HTTP API (self-hosted, no CDN)
template: api-explorer.html
---

<!-- The HTTP API landing page IS the explorer (fix-api-explorer-page):
     a full-bleed self-hosted Scalar view over the same
     api/openapi-v1.json the generated tag pages (admin, analytics, …)
     are built from. The api-explorer.html template drops the docs
     sidebars, tabs, TOC and footer — the header stays as the thin top
     bar. The per-tag reference pages remain one nav level deeper. -->

<div class="api-explorer-host">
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

<!-- Try-it requests need a running server and a token: point Scalar's
     server URL at your instance (it defaults to the spec's / base) and
     add an Authorization: Bearer <token> header in the request panel.
     The spec the explorer renders is copied at docs-build time from the
     committed api/openapi-v1.json; dark mode follows the theme's
     three-way toggle via your OS preference inside the explorer's own
     settings. -->
