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

## Serving (revised: GitHub-first)

Canonical (user insight): the DOCS SITE serves the committed versioned files —
https://burgdev.github.io/testorama/schemas/config.v1.json. GitHub Pages IS a
real CDN (Fastly) with correct content types, and versioned FILENAMES provide
range semantics without URL magic: the float files ARE the ranges. testorama.app
(~$9, optional) CNAMEs to Pages later — one-constant flip; no third party in the
critical path. jsDelivr + raw.githubusercontent demoted to optional fallbacks
(same committed files, still work).

## Why jsDelivr (not raw.githubusercontent)

GitHub's raw file endpoint is NOT a CDN — GitHub's own docs recommend a CDN in
front for production use: raw serves .json as text/plain, short cache windows
(~5 min), rate limits, and NO version-range resolution. GitHub Pages (Fastly)
is a real CDN but serves the built site, not repo files. jsDelivr over the repo
gives: semver RANGES in URLs (@v1 floats, @v1.2.3 pins — impossible with raw),
immutable long-cache pins, correct content types, multi-region edges.

## All versions live in the repo (user decision)

schemas/ keeps BOTH spellings committed:
- config.v{major}.json — MAJOR float (always latest of that major; maintained
  by just config-schema while that major is current; drift-golden-tested)
- config.v{major.minor}.json — MINOR float (always latest of that minor; updated
  on patch releases within the minor)
- config.v{major.minor.patch}.json — exact snapshots: `just release` snapshots
  the current schema under the release tag before tagging (every schema state
  that ever shipped is in git history forever; raw.githubusercontent and jsDelivr
  @exact URLs stay valid even decades later)
- config.latest.json — ALWAYS the current generated schema regardless of major
  (updated by just config-schema; equals the current major float during v1).
  For development/exploration and pre-release testing ONLY — a major bump can
  invalidate it against older configs, so exported files keep pinning
  config.v{major}.json. Dev loop: point editors at
  raw.githubusercontent.com/burgdev/testorama/main/schemas/config.latest.json
  (raw is fine for single-user dev; Pages/Fastly is the canonical serving)
- Consumers: @v1 = float file via range resolution (or read the committed major
  file directly), @v1.2.3 = exact snapshot, plus the Pages /schemas/ copy.
