# The docs site is the product page: the landing, the lightbox, the version axis

## Why (the owner, 2026-11-19, verbatim)

"In the docu: Image should be clickable and open large (the preview
images can be a bit smaller). Add a proper landing page which looks
fancy, but still professional. The docu is not just the docu, it is
the main testorama page, and docu is a part of it. Try to improve
design a bit (use ux designer and impeccable skills). Why is the
version a date? It should be a sem version, isnt it? Only api has
dates, but this is a different version, only relevant for the api
docu?"

## What Changes

1. THE LIGHTBOX: every screenshot pair (the <Shot/> component) is
   clickable — opens the full-size capture (light box, Esc/click-out
   close, keyboard + focus, reduced-motion respected); the inline
   previews render a bit smaller.
2. THE LANDING: the root page becomes the PRODUCT landing (Testorama's
   main page), not a docs index — designed by the UX designer
   (claude-opus-5-5) under the impeccable skill with DESIGN.md +
   PRODUCT.md as the references; the docs become a part of it (the
   three doors stay: use it / host it / build on it).
3. THE VERSION AXIS: the HANDBOOK versioning is SEMVER (the dated
   2026-11-09 snapshot was a category error — no product version ever
   shipped under a date). The dated axis stays ONLY on the API docs
   instance (the apiversion registry's dated views). The handbook's
   machinery stays ready (the documented docs:version <semver> cut at
   the first release); the dated handbook snapshot + its versions.json
   entry go.

## Capabilities

documentation: the landing carries the product, the captures open
large, the handbook versions are semver while the API keeps its dated
views.
