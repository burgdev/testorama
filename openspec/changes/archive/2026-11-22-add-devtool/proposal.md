# devtool: the one dev entry (`just dev`), recipes under the hood, MCP later

## Why (the owner, 2026-11-22)

"How can i run multiple runs? ... a proper cli and maybe mcp could be
much easier" → settled: a Go devtool as THE entry for humans AND
agents; just stays the engine (called in the background) until a task
outgrows recipes — then it moves into pure Go and its recipe becomes
a thin delegate or dies. Phase 2: MCP as another frontend over the
same core.

"It is also to make it easier for humans. I would start with the
devtool, but call just on the background, then we have one entry, the
devtool as `go run devtool`. If something gets more complicated
remove just and run it in pure go."

## The owner's ruling (2026-11-22)

"Apply the changes, supprot just dev and jsut devtool .." — BOTH
recipes ship; the implementation is unheld.

## The entries

- `just dev <anything>` / `just devtool <anything>` — the recipes
  (`go run ./cmd/devtool {{args}}`, the *args passthrough; always
  current source, no binary drift).
- `just dev-build` → `./devtool` at the repo root (instant mode).
- The global alias (the owner's shell rc): `alias dev='just dev'` —
  plain `dev <anything>` anywhere in the repo.

## Phase 1 — the subcommands (just-delegates unless marked NATIVE)

```
dev setup                          toolchain checks (just setup)
dev check [--tier fast|lane|full|committed] [--pkgs a,b]
dev test <Focus> [pkg...]          the focused runner (just testf)
dev build [--release] [--os ...]   dev/release/cross builds
dev web <gate>                     build|test|lint|vitest|e2e|journey
dev docs <action>                  build|serve|serve-prod
dev demo <action> [runs]           serve|stop|restart|rebuild|clean|tests|live
dev examples <shape> [results]     gallery|python|js|c|large|huge
       [--series NAME] [--runs N] [--seed N] [--flags ...]
                                   NATIVE GO from day one (the loops,
                                   the per-run refs/links, the summary)
dev report <runref>                the clickable report/testrun links
dev shots                          the screenshot sweep
dev openapi                        regen the golden
dev release [--cut major|minor|patch]
dev help                           the generated menu (grouped)
```

Common flags: `--quiet` (tails only), `--json` (structured result:
ok/fail, duration, tail, links), `--dry-run` (print the underlying
command). NATIVE promotion law: params/loops/state → pure Go in the
core; the just recipe becomes a delegate or is removed.

## Phase 2 — MCP

A second frontend over the same core (cmd/devmcp or a --mcp flag):
the tools call the Go core directly (no process spawn): check, test,
build, web, demo, examples(+runs/series), report_links, docs. Typed
params, streaming for long runners, structured results. The safety
law: destructive actions (demo clean) carry the force flag mirroring
DEMO_FORCE.

## The oracle

A human runs `dev examples huge 2000 --series nightly --runs 5` via
their alias and gets five uploads, per-run links, one summary; an
agent (phase 2) does the same through one tool call; `just check`
output unchanged for the lanes.
