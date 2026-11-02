# AGENTS.md — Testorama

Self-hosted, Allure-native test-results platform. Go single static binary,
SQLite default / Postgres optional, embedded Allure viewer, Vue 3 SPA in
`web/`. Architecture context: `DESIGN.md`, `PRODUCT.md`, `DEVELOPMENT.md`,
`openspec/`.

**Working a lane (implement / fix / review / continue)? Read
`.agents/skills/testorama-lane/SKILL.md` first.** Skills live under
`.agents/skills/` and are added only with the owner's approval. There is
no `.claude/` and no `CLAUDE.md` — never create them.

## Commands — always through just

```sh
just setup             # once per worktree: TMPDIR + toolchain checks
just build             # -> bin/testorama
just fast PKG          # cached tests on touched packages (~30-90s; inner loop)
just test              # full race suite (TMPDIR baked into every recipe)
just testf RUN PKG     # focused race suite: just testf TestE2ETus ./cmd/testorama
just lint / just fmt / just vet
just ci                # fmt + lint + full suite + build (pre-handoff gate)
just ci-full           # ci + web + docs + committed-tree (catch-up/release)
just check-committed   # build + vet the COMMITTED tree (post-commit gate)
just docs-build        # Zensical strict docs build
```

Raw `go test` / `npm` / `pnpm` invocations are forbidden in lanes — the
recipes carry the TMPDIR/disk-cap and toolchain conventions.

## Hard rules

1. **Vocabulary**: `testrun` / `testcase` everywhere; the word "launch"
   does not exist (gate: `grep -ri launch` minus `archive/ _work/
   node_modules/ _site/ vendor/` = 0).
2. Implementers never commit. The orchestrator commits with pathspecs,
   then runs `just check-committed`.
3. Parallel lanes own disjoint file zones; `go.mod`, `web/package.json`
   and shared wiring files have exactly one owner at a time.
4. One fresh-context review per change, fix-first. Security-critical code
   (SSRF, auth, CSP, attachments) gets adversarial tests, not happy paths.
5. Raw portable SQL + sqlc migrations only (`internal/db/migrations/`),
   no ORM; dev DBs regenerate.
6. Docs ship with the change: how-to page + `docs/zensical.toml` nav +
   spec deltas; a change archives only with tasks ticked and specs updated.
