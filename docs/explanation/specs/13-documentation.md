# Spec 13 — Documentation (Zensical)

Status: draft v1 · Depends on: 10 (versioned API), 07 (plugin contract) · Site: **Zensical**
(the Material-for-MkDocs creators' successor — Markdown static site, built-in plugins where
MkDocs needed third-party ones, projects, i18n, Studio preview; Free edition suffices for OSS)

## Scope & principles

Public-facing docs as a product surface, not an afterthought:

1. **Diátaxis structure** (the best-practice frame): *Tutorial → How-to → Reference →
   Explanation*, strictly separated — no mixed pages.
2. **Guides first** (user's priority): the how-to layer is the biggest and most maintained
   quadrant; the reference layer is **generated** where possible; explanation is curated.
3. Docs-as-code: `docs/` in the repo, reviewed in PRs, built in CI, versioned with releases.
4. Every page answers one job; task-oriented headings ("Upload results from Jenkins", not
   "The Upload API and Jenkins").

## Information architecture

```text
docs/
  index.md                       what/why, 10-min value prop, quickstart CTA
  tutorials/
    quickstart.md                10 minutes: docker run → upload → query → see launch (happy path ONLY)
    self-host.md                 from zero to a production-ish single box (T0)
  how-to/                        ← the important layer
    ci-integrations/             jenkins.md, github-actions.md, gitlab-ci.md, generic-cli.md
    upload-results.md            batch vs agent vs volume-watch; allure2/junit specifics
    write-live-grid-links.md     deep links, saved filters, shareable views
    configure-properties.md      discovery, curation, columns, metric promotion
    deploy-tiers.md              T1 compose (PG+S3+sidecar), T2 notes
    retention-and-rebuild.md     TTLs, GC, rebuild, snapshots, restore
    write-js-action.md           first transform/action (guards, ctx API, conditions)
    build-tracker-plugin.md      adapter contract walkthrough (GitLab example from spec 12)
    use-issue-tracking.md        prefill links → triage → tracker sync
    migrate-from/                allure-docker-service.md, reportportal-lite.md (honest scoping)
  reference/
    api/                         HTTP API — GENERATED from OpenAPI per API version (10)
    cli/                         serve, agent, publish, rebuild, config, doctor
    config/                      every setting: name, precedence, default, effect (from spec 09 table)
    plugin-contract/             manifest, hooks, payloads, lanes, tokens (from spec 07; SDK types rendered)
    js-actions/                  ctx API, guards, examples (from spec 07 §JS)
    metrics/                     /metrics series + cardinality rules (from spec 11)
    formats/                     allure2 & junit field mapping tables
  explanation/
    architecture.md              distilled spec 00 (public cut)
    storage-and-rebuild.md       why S3-first / DB-as-cache (spec 03)
    api-versioning.md            Stripe model, pins, sunsets (spec 10)
    plugins-philosophy.md        lanes, security model, core-stays-simple
    license-faq.md               AGPL + plugin exception, internal use, SaaS, trademark
```

## Zensical setup

* `docs/zensical.yml` (mkdocs-compatible schema): material-look theme, search, nav,
  version selector (see below), social cards, repo link w/ edit-URI per page.
* **Projects feature**: one Zensical *project* per docs audience cut if needed later
  (public site vs. admin handbook); start single-site, split on real need.
* Plugins (built-in equivalents where Material needed add-ons): search, git-revision-date,
  redirects (for moved pages), minify/SEO in CI. Blog deferred (changelog lives in repo +
  changelog page, not a blog).
* API reference: **generate markdown pages from the versioned OpenAPI artifacts** (spec 10
  open question resolves to: generate, fixture-drift-checked) — hand-written API docs rot;
  the generator is a small Go tool in-repo (`tools/docgen`). The page set includes the raw
  JSON download (and llms.txt covers AI agents). The Go binary serves **schema only** — no
  Swagger UI anywhere in it; an interactive Redoc/Swagger embed is an optional docs-site CDN
  include, added only if users ask.
* Plugin reference: manifest schema + hook payload types rendered from the SDK packages
  (godoc-anchored snippets); handwritten narrative around them.

## Versioning & hosting

* Docs version selector mirrors **API date versions** for reference pages ("API 2026-11-14")
  — reference pages are per-version, guides reference the current stable.
* Release flow: tag → CI builds site → artifact attached to release; site hosted as static
  (GitHub Pages or the container's `/docs` static route — same binary serves docs at
  `/docs/` for air-gapped installs; **this matters for self-hosters**). `/docs` is
  **unauthenticated static** in all auth modes (contains no instance data); disable via
  config for strict installs.
* PR previews on the docs CI (branch-built site artifact linked in the PR).
* Redirects ledger for moved URLs (`redirects` plugin config) — no dead inbound links.

## Brand tokens (single source — docs + web UI)

Derived from the logo's gradient spectrum; status colors follow Allure semantics and stay
deliberately distinct from brand greens:

| Token | Hex | Use |
|---|---|---|
| `brand.teal` | `#046C73` | light-scheme primary, links, social-card bg |
| `brand.spring` | `#27CA85` | dark-scheme primary, dark-scheme links |
| `brand.lime` | `#BDF62E` | dark-scheme accent, highlights on dark |
| `brand.olive` | `#86b709` | light-scheme accent |
| `status.passed` | `#16a34a` | result status only |
| `status.failed` | `#dc2626` | result status only |
| `status.broken` | `#d97706` | result status only |
| `status.skipped` | `#6b7280` | result status only |

Logo usage rules: the **mono mark (currentColor)** is the default in adaptive UI chrome
(headers, drawers); the **color mark** appears on controlled surfaces only — favicon
(`assets/favicon.svg`, self-adapting via an in-SVG `prefers-color-scheme` query that lifts
the deep-teal stop to spring green on dark), social cards, login/about pages with known
backgrounds.

## Style guide (enforced in review checklist)

* Diátaxis placement check per PR ("is this a how-to or reference? move if mixed").
* Minimal happy path first; edge cases into collapsibles or reference.
* Every how-to: prerequisites, steps with **copy-pasteable** commands, expected result,
  "next step" link. No screenshot-only instructions (a11y + i18n + maintenance).
* Code samples: tested where feasible (CLI snippets run in CI smoke job; API snippets
  generated from fixtures — same golden fixtures as spec 10!).
* Terminology glossary page — including the suite's hard-won vocabulary: `lifecycle` vs
  `verdict` vs result `status` vs defect `state`, launch ≠ run ≠ job, property vs label,
  case vs result — the architecture doc's table, public cut.

## Failure modes

| Failure | Behavior |
|---|---|
| Docs drift from API | API pages generated from OpenAPI once `tools/docgen` ships; M0 may ship a hand-maintained single-version reference (10) — release-checklist-gated until then; guides drift caught by the same checklist |
| Version selector explosion (many API versions) | Reference pages only for **supported** versions; sunset pages consolidated |
| Stale guides after rename (e.g. endpoint change) | Redirects + grep-gate in CI (banned old paths list) |
| Air-gapped users without internet docs | `/docs` static route from the binary (above) |

## Security notes

Docs build in CI (no tokens in site output); no user data in examples (fixtures only);
edit-URI points to repo — public issue tracker is the feedback loop.

## Open questions

1. Multi-language (Zensical i18n): EN-first, DE candidate later — structure ready, no promise.
2. Community guides (user-contributed recipes) — `how-to/community/` with lighter review bar?
3. Interactive API playground (try-it) embedded in reference — needs a public demo instance;
   revisit post-1.0.
