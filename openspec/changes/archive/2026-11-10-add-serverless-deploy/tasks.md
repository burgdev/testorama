# Tasks

(Migrated verbatim from the proposal's embedded task list 2026-11-10 so
openspec tracks it. Sequencing note from the proposal: after
add-security-gates SG-2 — SG-2 landed at 46140a8, so this change is
UNBLOCKED and queued.)

- [x] 1. The srv build flavor: cmd/testorama-srv + tags (no UI embed,
      no TUI deps)
- [x] 2. ui.external_url redirect + the JSON notice; env-only config
- [x] 3. LISTEN/NOTIFY SSE bridge from the outbox (fast-path single
      listener)
- [x] 4. RULING: jobs = one-shot mode (serve disables the in-process
      scheduler; testorama-srv jobs runs one pass for any platform
      scheduler; advisory lock = overlap guard)
- [x] 4b. Implement the jobs one-shot mode + serve-mode scheduler-off +
      the lock guard
- [x] 5. Live-run/tus state audit; DB-backed where in-memory
- [x] 6. SSE heartbeats; startup-budget test (< 500 ms to readyz)
- [x] 7. Dockerfile.srv (distroless static) to
      ghcr.io/burgdev/testorama-srv (the -ui suffixed-repo precedent;
      same vX.Y.Z/X.Y/latest/edge tags) + docs/how-to/serverless.md
- [x] 8. Review (sonnet-5.5 adversarial): FIX-FIRST 2 musts - the CI/release wiring + the bridge-law pins - both fixed with a local docker dry-run and 15 green race runs; the DDL-degrade + oversized-payload + wake-not-transport tests all on real PG
