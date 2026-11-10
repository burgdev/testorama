# Tasks

(Migrated verbatim from the proposal's embedded task list 2026-11-10 so
openspec tracks it. Sequencing note from the proposal: after
add-security-gates SG-2 — SG-2 landed at 46140a8, so this change is
UNBLOCKED and queued.)

- [ ] 1. The srv build flavor: cmd/testorama-srv + tags (no UI embed,
      no TUI deps)
- [ ] 2. ui.external_url redirect + the JSON notice; env-only config
- [ ] 3. LISTEN/NOTIFY SSE bridge from the outbox (fast-path single
      listener)
- [x] 4. RULING: jobs = one-shot mode (serve disables the in-process
      scheduler; testorama-srv jobs runs one pass for any platform
      scheduler; advisory lock = overlap guard)
- [ ] 4b. Implement the jobs one-shot mode + serve-mode scheduler-off +
      the lock guard
- [ ] 5. Live-run/tus state audit; DB-backed where in-memory
- [ ] 6. SSE heartbeats; startup-budget test (< 500 ms to readyz)
- [ ] 7. Dockerfile.srv (distroless static) to
      ghcr.io/burgdev/testorama-srv (the -ui suffixed-repo precedent;
      same vX.Y.Z/X.Y/latest/edge tags) + docs/how-to/serverless.md
- [ ] 8. Review (sonnet-5.5), fix round, commit, archive
