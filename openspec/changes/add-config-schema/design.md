## Decisions

- Schema source of truth: the loader's mirror struct (reflect walk) — generation
  task + golden test, OpenAPI discipline.
- Canonical public URL (v1): https://testorama.burgdev.ch/schemas/config.v1.json
  — served by the DOCS site (GitHub Pages) as a static file at /schemas/, no nav
  entry. The URL lives in ONE constant (export directive emitter); if a dedicated
  domain is bought later, burgdev.ch redirects preserve old exported files (Taplo
  follows redirects; the versioned filename config.v1.json lets v2+ coexist).
- just docs-build copies schemas/testorama-config.schema.json to the site output
  at schemas/config.v1.json; release.yml docs job (and docs pass 2) inherit.
  Same pattern can later serve openapi-v1.json at /schemas/openapi.v1.json.
- Custom domain (testorama.burgdev.ch) is operator-side: DNS CNAME + GitHub
  Pages custom-domain setting; a docs note records it.
