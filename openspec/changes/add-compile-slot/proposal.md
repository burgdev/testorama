# Proposal: add-compile-slot

## Why

Five lanes each ran a compile-heavy gate at once today (two
race-instrumented test binaries, a `go compile`, a `vue-tsc -b`, a
`golangci-lint`): load 52 on a 28 W laptop's 20 logical cores, and the
box reset twice. Nothing coordinates the lanes' compiles: each `go test`
builds with 20 workers, so six lanes ask for about 120 threads on 14
real cores. Since this evening every lane exports `GOFLAGS=-p=4
GOMAXPROCS=4` by rule (AGENTS.md, the lane-worker skill); a rule in a
brief is not a gate.

The devtool (`just dev`, the one entry since today's law) covers
`test`, `build`, `check`, `web`, `docs`, `demo`; the lanes still go to
`just` for `lint`, `sqlc`, `visual` and `audit-sheets`.

## What changes

- A machine-wide compile slot: at most two compile-heavy gates at once
  (`test`, `lint`, `build`, `web build`), the rest queue in order; the
  battery and the quiet window opt out with one variable.
- The devtool caps each command's compile at four workers by default
  (`GOFLAGS=-p=4`, `GOMAXPROCS=4`), overridable; `just testf` and the
  battery recipes stay uncapped (the master's quiet window).
- The devtool wraps `lint`, `sqlc`, `visual` and `audit-sheets`, so a
  lane never leaves it.

## Impact

- Code: `justfile` (the slot wrapper around four recipes), `cmd/devtool`
  (the cap, four wrappers, their help lines and tests).
- Specs: `ci-release` gains "The compile budget".
- Lanes: nothing to remember; the gates hold the rule.
