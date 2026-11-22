# devmcp: the dev/tasks MCP server (typed tools over the recipes)

## Why (the owner, 2026-11-22)

"How can i run multiple runs? Can we use proper just paramsters or
would it be better to just build our own cli to manage all task...
With a proper cli and maybe mcp this could be much easier?" —
settled: Go, as a sibling of internal/mcp (the SDK already vendored,
zero new deps); the justfile STAYS the engine + the lane interface;
devmcp is the typed, chat-driven surface over it.

## What Changes

1. `cmd/devmcp` — a Go MCP server (stdio) reusing internal/mcp's
   patterns. Tools (typed params, structured results: ok/fail + the
   tail + durations; long runners stream progress):
   - `check(tier: fast|lane|full|committed)` → just check tiers
   - `build(mode?)`, `web(gate: vitest|e2e|journey|lint|build)`
   - `docs(action: build|serve|prod)`
   - `demo(action: serve|stop|rebuild|clean|tests|live, runs?)`
   - `examples(shape: gallery|large|huge, results?, series?, runs?)`
     — THE sugar: runs=N loops the generator+upload with -run 1..N
     on one series (stable recurring core), returning the report
     links per run
   - `report_links(run)` — the clickable URLs
2. Safety: destructive tools (demo clean) require the force flag
   mirroring DEMO_FORCE; nothing bypasses the recipes.
3. Docs: a short how-to (the tools list + wiring into a chat).

## Not changing

The justfile as the engine/lane law; testo (product CLI) stays
separate; no scheduling/state (that's phase 2 if ever needed).

## The oracle

From a chat: "run the fast check" / "5 nightly runs of 2000 against
the demo" → structured results + links; the lane-facing just output
unchanged.
