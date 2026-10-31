## 1. Content

- [ ] 1.1 Tutorials: quickstart (10-min happy path), self-host guide
- [ ] 1.2 How-tos: CI integrations (Jenkins, GH Actions, GitLab CI, generic CLI), live
      modes, properties/filters, retention/rebuild/restore, JS actions, tracker setup,
      deploy tiers, migration-from guides
- [ ] 1.3 Reference: CLI, config (from spec 09 table), formats mapping, metrics, JS ctx API,
      plugin contract (from sdk types), glossary (suite vocabulary), license FAQ
- [ ] 1.4 Explanation: architecture, storage/rebuild model, versioning, plugins philosophy

## 2. Generation & serving

- [ ] 2.1 tools/docgen: reference/api pages rendered from api/openapi-v1.json (per-endpoint
      markdown — params, responses, examples), raw JSON download link, drift check in CI;
      binary/CLI remain schema-only (no swagger UI); optional Redoc CDN embed deferred until
      user demand
- [ ] 2.2 /docs static route in binary (unauthenticated, config-disable)
- [ ] 2.3 PR preview + release docs build; snippet smoke tests in CI

## 3. Review & commit

- [ ] 3.1 Docs review pass (Diátaxis placement checklist) + link checker
- [ ] 3.2 Dual review, fix, commit
