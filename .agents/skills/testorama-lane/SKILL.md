---
name: testorama-lane
description: Protocol for working a Testorama lane as an implementer or fixer agent — setup, just-only commands, zone discipline, verify gates, handoff format. Use when dispatched to implement, fix, or continue a change in the testorama repo.
---

# Testorama lane protocol

## Setup (first actions)

1. Read your dispatch brief fully — your ZONE is a strict file allowlist.
2. Read `AGENTS.md` (repo facts) and `openspec/changes/<your-change>/`
   (proposal, design, specs, tasks).
3. Run `just setup` — creates the mandated TMPDIR, checks toolchains.

## Working loop

- ALL commands through `just`: `just testf RUN PKG` for the inner loop,
  plus `just build`, `just lint`, `just fmt`, `just vet`. Never raw
  `go test` / `npm` / `pnpm` — the recipes carry the conventions
  (TMPDIR on /home: the root filesystem sits under a ~90% disk cap that
  go test's default /tmp usage trips).
- Stay inside your zone. Shared wiring (`server.go`, `openapi.go`, auth
  tables, append-only `justfile` sections): flag it in your final
  message instead of silent edits. `go.mod` / `web/package.json`: one
  owner at a time, named in the dispatch brief.
- Do NOT commit, push, or touch git state. The orchestrator commits
  with pathspecs after verification, then runs `just check committed`
  (build+vet) AND the catchup battery `just check committed-full`
  (full race suite + web gates + token lint on a clean git archive of
  HEAD — openspec add-test-strategy layer 2) before the commit counts
  as done.

## Verify gates (all, before handoff)

1. Focused suites for every package you touched (`just testf`).
2. `just build` and `just lint` clean.
3. Full lane: `just check` (fmt + lint + full race suite + build).
4. Journey suite green when UI reachability is touched:
   `just journey` (Playwright against a seeded scratch server — port
   8891, .journey/ state, never the demo's 8670; zero-failed-fetches
   asserted on every page — openspec add-test-strategy layer 1).
5. List EVERY file you created or modified in the final message — the
   orchestrator commits by pathspec; an unlisted file is an unshipped
   file (this has broken committed main twice).

## Final message format

- Per-task / per-finding: what changed, where (file:line).
- Files touched: the COMPLETE list.
- Tests added or extended, with green tails (last lines).
- `just check` tail. Decisions made where the spec was silent.
- Zone conflicts noticed (files you needed but left to another lane).

## Continuation agents (taking over a stalled lane)

- Inventory `git status` + the prior agent's final message if present;
  check the change's `tasks.md` for what's already done.
- "What exists, finish it": do not restart, do not re-architect what is
  already green.
- Re-run the verify gates; everything already green must stay green.
