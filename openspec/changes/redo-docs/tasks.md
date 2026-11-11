# Tasks (the Opus-reviewed structure is design.md - the blueprint)

## Phase 1: structure + foundation
- [x] 1. The tree: create guides/ send-results/ self-hosting/ developers/ reference/api/;
      delete explanation/ (all 13 specs + plugins + architecture + storage-and-rebuild after
      folding); move maintainer pages (demo dogfood verification security-scanning dependencies)
      to DEVELOPMENT.md sections; rewrite zensical nav to the seven tabs; llmstxt sections
- [x] 2. index.md (3 audience doors) + quick-start.md (<=5min: binary/docker -> testo run on
      the embedded example -> open the report; 3 steps, next-steps links) + concepts.md
      (the vocabulary, one diagram)
- [x] 3. pymdownx.snippets base_path=.. + check_paths; section markers in examples/ files
      (--8<-- [start:x]); embeds not whole files
## Phase 2: generators
- [x] 4. cmd/gendocs-api: OpenAPI -> one MD page per tag (18), curl examples; build-time
      gitignored _docs-api dependency of docs build; asserts path count vs the spec
- [x] 5. CLI reference from the pflag FlagSets via usage_render; config reference from
      schemas/config.latest.json; re-home the plugin gendocs to reference/plugins.md (update
      the drift test path)
- [x] 6. The vendored explorer (Scalar or Swagger UI in docs/assets/, no CDN) at
      reference/api/explorer.md
## Phase 3: the pages
- [ ] 7. guides/ (11 pages: testruns compare testcases defects dashboards requirements
      issue-trackers notifications projects-settings tui + index map) - one page per UI
      screen, <=120 lines each, folding the disposition table's guide sources
- [ ] 8. send-results/ (index decision table + cli + ci + import + volume)
- [x] 9. self-hosting/ (install configuration database-storage auth organizations
      reverse-proxy serverless plugins monitoring upgrade how-it-works troubleshooting)
      (DELIVERED: 12 pages, all <=120 lines (how-it-works 136 of its 200); folded
      tutorials/self-host (deleted), configure-server+configuration, backup-restore+
      storage-analytics, users+roles-permissions, org-url-routing, tls-reverse-proxy+
      static-ui, serverless, plugins, seed-and-inspect+analytics; compose stack embedded
      (testorama + sso sections) in install/auth; ui-proxy compose embedded in
      reverse-proxy; demo toml layering/analytics slices embedded in configuration/
      monitoring; examples/ stale doc refs fixed where the fold created them)
- [x] 10. developers/ (index api write-a-plugin mcp) + reference extras (query-language
      formats glossary)
      (DELIVERED: 4 pages <=120 lines; write-a-plugin embeds examples/plugins/hello
      (manifest + version-law + transform sections added) with ai-verdict as the
      advanced example; mcp folds how-to/mcp (deleted) with auth.md owning the OIDC
      operator walkthrough; reference extras query-language + glossary were already
      written by the reference lane and are outside this lane's zone)
## Phase 4: round-2 asks + wiring
- [x] 11. examples/compose/zitadel-postgres/ (the simple 3-service stack); embed in
      install.md + auth.md; docker compose up verified: OIDC login works
      (DELIVERED: 3 app services + one-shot volume-perms helper; zitadel pinned v3 —
      v4 needs a separate login container; testorama on host networking because the
      http-issuer law is loopback-hostname-only; client id lands via .env after the
      one-time console setup — zitadel mints random ids. FULL OIDC LOGIN VERIFIED
      end-to-end: login door -> PKCE authorize -> zitadel login wizard -> code ->
      callback -> tor_session -> session-claim token tor_… for user mapped by
      verified email. The docs embed is the docs lane's step.)
- [x] 12. ZERO openspec references in docs/ + examples/ (grep gate = 0 excluding _site);
      update/add/remove examples as the sweep demands
      (DELIVERED for examples/: grep -ri openspec examples/ = 0 — 20 text refs reworded
      across plugins/, config/, demo/ comments; no file existed only as spec
      scaffolding, so nothing removed; examples/README.md gallery row added for
      compose/. docs/ refs belong to the docs lanes.)
- [ ] 13. web/src/docs-links.ts registry + build check every href resolves; MyTokens.vue
      link re-routed through it
## Gates: just docs build strict; grep openspec=0; launch=0; plugin drift green; the
## link-registry check; quick-start timed on a clean machine
