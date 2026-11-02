# Execution order (change-set review approved)

One change = one implementation subagent sitting = one commit (review before commit,
integration tests focused).

 1. bootstrap-project          (done)
 2. add-core-data-plane      (done, archived)
 3. add-query-live-api       (done, archived)
 4. add-api-versioning         (done, archived; key-pin tier lands with add-auth-config)
 5. add-auth-config           (done, archived)
 6. add-case-layer             (done, archived)
 7. add-triage-defects         (done, archived)
 8. ~~add-reports~~ (done)
 9. add-ui-shell               (adds visual verification to the loop)
10. add-cli-logging            (small; slots when a lane frees)
10b. add-config-file          (unblocks demo task 4 + quickstart)
11. add-mcp-server            (fast-follow after cli-logging)
12. add-agent-publishing
11. add-observability
12. add-storage-ops
13. add-plugin-system
14. add-js-actions-ui
15. add-tracker-integrations
16. add-documentation-site     (consumes OpenAPI emitter from #4)

Splits and sequencing per the Opus change-set review (2026-10-31); authoritative design:
docs/explanation/architecture.md + docs/explanation/specs/.

## Per-change pipeline (model assignments)

1. Implementation agent: **pi / zai glm-5.3** (high thinking)
2. Review (single): **pi / zai glm-5.3 with MAX thinking** (fresh context)
3. Fix round for review findings: **pi / zai glm-5.3**
4. Test agent (integration-first, runs + extends tests): **pi / zai glm-5.3**
5. Orchestrator commits + archives the change
6. **Final catch-up review: claude opus/sonnet** — one pass over the accumulated
   changes once quota allows (no per-change claude reviews; glm-5.2 retired)
7. Visual verification (claude with vision) for UI changes

Post-1.0 explorations (specced, not scheduled): add-tui-dashboard (terminal
dashboard over the API; Bubble Tea; SSH-serve as follow-up).

Fast-follow queue: add-demo-examples (examples/python + just demo-*; builds in parallel — zone disjoint from all active lanes).

Queue additions (approved):
- add-ci-release            (DISPATCHED — disjoint zone: .github/workflows, cliff*, justfile release, version ldflags)
- add-state-snapshots       (after add-storage-ops — shares internal/ops jobs registry)
- add-storage-quotas        (after add-storage-ops — shares internal/storage + migrations 00008)
- add-sso-oidc (post-1.0) — OIDC relying party via coreos/go-oidc; companion
  guides for Dex/Zitadel sidecars; decisions in spec 08; ships turnkey
  identity bundle (examples/identity: Testorama + Zitadel SQLite via compose)
- add-secret-store (post-1.0) — internal/secrets Keeper (envelope AES-GCM,
  env-key default, vault-transit later); needed by add-tracker-integrations;
  decisions in spec 12
- add-ldap-auth (post-1.0) — direct LDAP bind auth via go-ldap/v3 (client only;
  Grafana/Gitea precedent; decisions in spec 08)
- add-metric-history (APPROVED, advisor-reviewed) — slice 1 headless dispatches after
  add-storage-quotas (migration 00009); slice 2 with add-ui-shell. Decisions in the
  change design.md (carrier/dims/retention/viewer tiers)
- add-ci-build-labels (SPECCED) — BUILD:docker/BUILD:cli PR builds + prereleases;
  zone free now (ci-release archived); dispatch next open slot
- add-ui-complete (SPECCED, DISPATCHED) — P0 dropdown fix, per-test report pane, attachments, triage actions, cases view
- add-config-schema (SPECCED) — Taplo/JSON-Schema editor support for testorama.toml, generated from the mirror struct
- add-cli-restructure (SPECCED — absorbs add-cli-flags) — verb groups get/set/triage + admin, two-level help, pflag; dispatch after add-tls frees serve.go
- add-ui-nav (SPECCED — TestOps-informed nav/project flow/chip filters/defects depth) — after ui-complete + cli-restructure
- add-link-templates (SPECCED — PoC port: template engine, {var}/{env} settings, link templates) — before add-tracker-integrations (it consumes the engine)
- add-api-vocabulary (SPECCED, PRIORITY — before ui-nav/cli-restructure so all lanes build on final names) — testrun/testcase rename across API/scopes/events/consumers
- add-fs-sharding (SPECCED — tiny; after api-vocabulary frees internal/storage) — 2-hex fanout for fs blobs, S3 stays flat
- add-tus-uploads (SPECCED — embedded tusd lib + tusgo client; >20MB artifacts resumable, small files stay batched) — after api-vocabulary
- add-volume-watcher (SPECCED — PRIORITY with upload completion; dispatches when api-vocabulary frees internal/) — server-side ingest of mounted results dirs
- add-web-brand (SPECCED — Claude Opus direction doc as design.md; tokens foundation then components) — parallel with upload lanes once api-vocabulary frees web/
