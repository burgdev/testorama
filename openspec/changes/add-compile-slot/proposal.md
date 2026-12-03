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

## The owner's ruling (2026-12-03, verbatim)

The master's proposal: A machine-wide compile slot in the justfile like the race slots (at most two of `testf`, `lint`, `build`, `web build` at once), under fix-race-battery-shape.
The owner: "yes do this"

(Provenance: the proposal as the owner ruled on it is the master's
ledger entry, `openspec/FOLLOWUPS.md:4388-4391`; the owner's answer is
carried by the opus review of record. The advisor's item A11 is a
different sentence; the owner's ruling on A11 is still owed
(`FOLLOWUPS.md:4420`).)

## What changes

- A machine-wide compile slot: at most two compile-heavy gates at once
  (`test`, `lint`, `build`, `web build`), the rest taking whichever
  slot is released first (no FIFO order is promised: flock has none);
  `TESTORAMA_COMPILE_SLOTS=0` turns the slot off (the master's quiet
  window); CI keeps the slot on, since an ephemeral runner's slots are
  always free. The race batteries take no compile slot.
- The devtool caps each command's compile at four workers by default
  (`GOMAXPROCS=4` unless GOMAXPROCS is set; `-p=4` appended to the
  caller's GOFLAGS unless it already holds a `-p` entry), on every
  delegate, `dev check` and `dev release` included; `--uncapped`
  removes the caps, the caller's own exports included (the master's
  quiet window).
- The devtool wraps `lint`, `sqlc`, `visual` and `audit-sheets`, so a
  lane never leaves it.
- The archived law "Tier 1 and the focused run `just testf` SHALL take
  no slot" is MODIFIED: the focused run takes no race slot; it takes a
  compile slot instead.

## Impact

- Code: `scripts/compile-slot.sh` (the slot) and its call sites in the
  `justfile` recipes `testf`, `lint`, `build`, `_web-build`;
  `cmd/devtool` (the cap, four wrappers, their help lines and tests).
- Specs: `ci-release` gains "The compile budget" (ADDED) and MODIFIES
  "The heavy race batteries take a machine-wide slot".
- Docs: AGENTS.md's commands paragraph (the four recipes "stay direct
  until the devtool wraps them", :20-22) and the lane-worker skill's
  export line (:24-26), rewritten by the master at landing.
- Lanes: nothing to remember; the gates hold the rule.
