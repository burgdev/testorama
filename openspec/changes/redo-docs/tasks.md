# Tasks (the Opus-reviewed structure is design.md - the blueprint)

## Phase 1: structure + foundation
- [ ] 1. The tree: create guides/ send-results/ self-hosting/ developers/ reference/api/;
      delete explanation/ (all 13 specs + plugins + architecture + storage-and-rebuild after
      folding); move maintainer pages (demo dogfood verification security-scanning dependencies)
      to DEVELOPMENT.md sections; rewrite zensical nav to the seven tabs; llmstxt sections
- [ ] 2. index.md (3 audience doors) + quick-start.md (<=5min: binary/docker -> testo run on
      the embedded example -> open the report; 3 steps, next-steps links) + concepts.md
      (the vocabulary, one diagram)
- [ ] 3. pymdownx.snippets base_path=.. + check_paths; section markers in examples/ files
      (--8<-- [start:x]); embeds not whole files
## Phase 2: generators
- [ ] 4. cmd/gendocs-api: OpenAPI -> one MD page per tag (18), curl examples; build-time
      gitignored _docs-api dependency of docs build; asserts path count vs the spec
- [ ] 5. CLI reference from the pflag FlagSets via usage_render; config reference from
      schemas/config.latest.json; re-home the plugin gendocs to reference/plugins.md (update
      the drift test path)
- [ ] 6. The vendored explorer (Scalar or Swagger UI in docs/assets/, no CDN) at
      reference/api/explorer.md
## Phase 3: the pages
- [ ] 7. guides/ (11 pages: testruns compare testcases defects dashboards requirements
      issue-trackers notifications projects-settings tui + index map) - one page per UI
      screen, <=120 lines each, folding the disposition table's guide sources
- [ ] 8. send-results/ (index decision table + cli + ci + import + volume)
- [ ] 9. self-hosting/ (install configuration database-storage auth organizations
      reverse-proxy serverless plugins monitoring upgrade how-it-works troubleshooting)
- [ ] 10. developers/ (index api write-a-plugin mcp) + reference extras (query-language
      formats glossary)
## Phase 4: round-2 asks + wiring
- [ ] 11. examples/compose/zitadel-postgres/ (the simple 3-service stack); embed in
      install.md + auth.md; docker compose up verified: OIDC login works
- [ ] 12. ZERO openspec references in docs/ + examples/ (grep gate = 0 excluding _site);
      update/add/remove examples as the sweep demands
- [ ] 13. web/src/docs-links.ts registry + build check every href resolves; MyTokens.vue
      link re-routed through it
## Gates: just docs build strict; grep openspec=0; launch=0; plugin drift green; the
## link-registry check; quick-start timed on a clean machine
