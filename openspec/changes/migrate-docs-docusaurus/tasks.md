# Tasks

- [ ] 1. THE SCAFFOLD: the Docusaurus workspace (docs-site/ or docs/
      rebuilt — pick the shape that keeps the screenshots pipeline
      working), Docusaurus 3 + the trying-pan OpenAPI plugin, pnpm
- [ ] 2. THE MIGRATION: all pages remapped (sidebars.ts, frontmatter);
      the 9 MDX-strict pages fixed; the screenshots --ensure fragments
      JSX-safe; no content rewrites
- [ ] 3. THE THEMING: brand tokens -> Infima variables + the swizzled
      bits; both themes; the logo
- [ ] 4. THE API DEFAULT: the plugin's internal reference from
      api/openapi-v1.json; the external Scalar linked prominently;
      both verified from a fresh build
- [ ] 5. VERSIONING: the native versioning wired to the apiversion
      registry (2026-11-09 as the first dated version); a version
      switcher; the versioned spec artifacts feeding the plugin
- [ ] 6. THE WIRING: justfile recipes (docs build/serve strict), the
      CI gate, the release leg; zensical retired (the config + uv
      dependency gone); VACUUM note n/a but the old _site cleaned
- [ ] 7. Gates: just docs build strict-equivalent; all 85 pages
      present in the new nav; the screenshots render; vocabulary
