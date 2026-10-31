# Execution order (change-set review approved)

One change = one implementation subagent sitting = one commit (review before commit,
integration tests focused).

 1. bootstrap-project          (done)
 2. add-core-data-plane      (implemented; test-verify in flight)
 3. add-query-live-api
 4. add-api-versioning         (early: endpoints born versioned)
 5. add-auth-config
 6. add-case-layer
 7. add-triage-defects         (M1 daily driver, core — never plugin-gated)
 8. add-reports
 9. add-ui-shell               (adds visual verification to the loop)
10. add-agent-publishing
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
2. Review #1 (complexity-dependent): **claude opus** (or sonnet for small changes)
3. Review #2 (fresh context): **pi / zai glm-5.3**
4. Test agent (integration-first, runs + extends tests): **pi / zai glm-5.3**
5. Orchestrator commits after reviews pass; visual verification (claude, vision) for UI changes
