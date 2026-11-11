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
- [x] 7. guides/ (11 pages: testruns compare testcases defects dashboards requirements
      issue-trackers notifications projects-settings tui + index map) - one page per UI
      screen, <=120 lines each, folding the disposition table's guide sources
      (DELIVERED: 11 pages on disk, 22-109 lines each; index.md is the screen->page map;
      every disposition-table guide source deleted (how-to/ dir now fully gone);
      the results-tree UI part lives in testruns.md (two panels, tree, keyboard),
      the tree API itself is the generated reference/api/query.md page; verified by
      this close-out lane, all pages present + strict build green)
- [x] 8. send-results/ (index decision table + cli + ci + import + volume)
      (DELIVERED: 5 pages, 70-118 lines; index.md carries the pick-a-lane decision
      table + the raw HTTP lanes; verified by this close-out lane, strict build green)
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
- [x] 13. web/src/docs-links.ts registry + build check every href resolves; MyTokens.vue
      link re-routed through it
      (DELIVERED: web/src/docs-links.ts (typed UI-surface -> URL map, one entry per
      guides page per the one-page-per-screen contract, trailing-slash directory URLs);
      web/tests/docsLinks.spec.ts is the resolves check (every entry maps to a markdown
      source under docs/, committed include wrappers stand in for gitignored generated
      pages) + the single-door check (no /docs/ literal anywhere in web/src outside the
      registry) + guides bidirectional coverage; MyTokens.vue's agent-guide link is
      :href="DOCS_LINKS.myTokensMcp")
## Gates: just docs build strict; grep openspec=0; launch=0; plugin drift green; the
## link-registry check; quick-start timed on a clean machine
## (close-out state: docs build strict green; vocabulary gate launch=0 green;
##  plugin drift green; link-registry check green (web/tests/docsLinks.spec.ts, part of
##  the vitest suite); tracked docs/+examples/ openspec grep clean EXCEPT one line in
##  examples/compose/zitadel-postgres/sso-setup.sh:3 (never-touch zone of this lane,
##  belongs to the compose owner; gitignored generated copies inherit openspec mentions
##  from internal/config + openapi.go descriptions, also out of this lane's zone);
##  quick-start clean-machine timing remains the owner's verification (design.md
##  Verification section), not runnable from a worktree)

## Close-out (2026-11-11, the docs wave's tail)

The four owner rounds, each with its delivered state:

1. "Review the docu, it is too complicated and too much. Refactor, redo it.
   ... So docu is first for users ... 2nd for self hoster ... then
   developers ... Auto generate api and if possible plugin reference."
   DELIVERED: 52 how-tos + 13 specs + 784-line architecture folded into ~45 pages
   under 7 audience tabs (Get started / Guides / Send results / Self-hosting /
   Developers / Reference / Changelog); specs removed entirely; API reference
   generated per tag from the OpenAPI artifact (319/319 operations asserted), CLI
   from the pflag FlagSets, config from the schema golden, plugins from the Go
   source (drift-tested); embedded Scalar explorer (mobile-friendly, round 3); how-to/
   and tutorials/ gone from disk (this close-out deleted the last page, results-tree,
   after folding its unique ?dims= grammar into the generated reference/api index);
   llms.txt lists every section.
2. "No openspec references in the docu and examples ... Add a simple
   zitadel/testorama/postgres docker compose."
   DELIVERED: tracked docs/ + examples/ grep clean except one compose-file line
   (flagged, out of this lane's zone); examples/compose/zitadel-postgres/ shipped
   with verified end-to-end OIDC login, embedded in install.md + auth.md.
3. "Check also other go projects ... docu needs to be mobile friendly as well
   (swagger is not, but ithers, redoc and more) .."
   DELIVERED: Gitea/MinIO/Zitadel precedents folded into the structure; generated
   markdown pages are the primary reference (responsive by construction), the
   explorer is Scalar vendored self-hosted (no CDN), 375px QA pass in the docs gate.
4. "Add also a lane with a proper review of the architecture, web ui and tui
   (also visually, user friendly, accessibale, ..)"
   DELIVERED: the ux-architecture-audit lane ran (57 Playwright captures + TUI
   walks; 3 CRITICAL / 12 MAJOR / 11 minors / 5 TUI) and its fix wave landed
   (honest verdicts, status contrast, one shell, mobile collapse, readable charts,
   TUI parity); fix-one-shell archived, SSO onboarding archived.

Close-out mechanics (this lane): ?dims= grammar folded into the generated api index
(via cmd/gendocs-api renderIndex; wrappers are drift-pinned so the generator is the
only durable writer); results-tree.md deleted; how-to/ + tutorials/ removed from
zensical exclude_docs; stale refs to deleted pages fixed (web/src/api/types.ts
comment, examples READMEs + pyproject pointer, README.md wording); the web docs-link
registry + its resolves check (task 13); repo-wide dead-link grep clean; strict docs
build green; full vitest suite green (1818/1818; defects-spec toast assertions flake
under parallel load on this box, each green in isolation and green single-worker).
