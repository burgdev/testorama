# Migrate the docs from Zensical to Docusaurus

## Why (the owner, 2026-11-18, verbatim)

"Move docu from zensical to docusaurus, which has good api support:
https://docusaurus-openapi.tryingpan.dev/
Also add version support.
Keep scalar as external api viewer (only linked, but default internal api)"

## What Changes

1. THE PLATFORM: docs/ moves to Docusaurus 3 (Node toolchain — the web/
   workspace already carries it) with the trying-pan OpenAPI plugin. The
   internal plugin-rendered API reference is the DEFAULT; the external
   full-screen Scalar page (the api-ref lane's standalone) stays as the
   linked alternative from a prominent "Open full-screen explorer" link.
   Both read the same committed api/openapi-v1.json.
2. VERSIONING: Docusaurus native docs versioning (/docs/ + /docs/<v>/)
   with the apiversion registry as the truth — each dated version's spec
   artifact (the existing shaper machinery) feeds the OpenAPI plugin's
   version set. The first dated version (2026-11-09) lands as v1.
3. THE MIGRATION: all ~85 pages remapped (zensical nav -> sidebars.ts;
   frontmatter tweaks; the 9 MDX-strict pages fixed: md_in_html figures
   -> valid JSX); brand.css/fonts.css/shots.css -> Infima theme
   variables + swizzled layout; the screenshots pipeline's --ensure
   fragments JSX-safe; the overrides/ retired.
4. THE WIRING: justfile docs recipes, the CI docs gate, and the release
   docs leg re-pointed at the Docusaurus build (pnpm, strict).

## Capabilities

### documentation

- The docs build on Docusaurus with the OpenAPI plugin (internal API
  default, Scalar linked external), native versioning fed by the API
  version registry, and the brand theming carried over.
