## 1. Content

- [ ] 1.1 Tutorials: quickstart (10-min happy path), self-host guide  <!-- deferred: add-docs-pass-2 — queued -->
- [ ] 1.2 How-tos: CI integrations (Jenkins, GH Actions, GitLab CI, generic CLI), live  <!-- deferred: add-docs-pass-2 — queued -->
      modes, properties/filters, retention/rebuild/restore, JS actions, tracker setup,
      deploy tiers, migration-from guides
- [ ] 1.3 Reference: CLI, config (from spec 09 table), formats mapping, metrics, JS ctx API,  <!-- deferred: add-docs-pass-2 — queued -->
      plugin contract (from sdk types), glossary (suite vocabulary), license FAQ
- [ ] 1.4 Explanation: architecture, storage/rebuild model, versioning, plugins philosophy  <!-- deferred: add-docs-pass-2 — queued -->

## 2. Generation & serving

- [ ] 2.1 tools/docgen: reference/api pages rendered from api/openapi-v1.json (per-endpoint  <!-- deferred: add-docs-pass-2 — queued -->
      markdown — params, responses, examples), raw JSON download link, drift check in CI;
      binary/CLI remain schema-only (no swagger UI); optional Redoc CDN embed deferred until
      user demand
- [ ] 2.2 /docs static route in binary (unauthenticated, config-disable)  <!-- deferred: add-docs-pass-2 — queued -->
- [ ] 2.3 PR preview + release docs build; snippet smoke tests in CI  <!-- deferred: add-docs-pass-2 — queued -->

## 2b. Design pass (impeccable, after all feature changes ship)

- [ ] 2b.1 Full impeccable gates (context loader, product register, shape brief confirmed  <!-- deferred: add-docs-pass-2 — queued -->
      by user) over the whole site: index hero refinement, page rhythm, admonition usage,
      code-block styling, link affordances
- [ ] 2b.2 Visual verification: screenshots (light + dark) of index, tutorial, reference  <!-- deferred: add-docs-pass-2 — queued -->
      pages reviewed by a vision-capable reviewer against DESIGN.md tokens
- [ ] 2b.3 Check bans (no hero-metric template, no identical card grids, no gradient  <!-- deferred: add-docs-pass-2 — queued -->
      text), typography scale, and 65–75ch measure on prose pages

## 3. Review & commit

- [ ] 3.1 Docs review pass (Diátaxis placement checklist) + link checker  <!-- deferred: add-docs-pass-2 — queued -->
- [x] 3.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
