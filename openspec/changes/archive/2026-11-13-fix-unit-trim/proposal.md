# Proposal: fix-unit-trim (drop unit tests ITs subsume)

## Why (owner ruling, verbatim)

> "1a, do unit drops"

Option 1a accepted: 578 server ITs is the healthy floor; no
scope-test merges. The unit-trim pass (the original ruling 5:
"Integration tests should cover most, unit tests are less important")
is now unblocked.

## The work

Drop unit tests in NON-server packages whose assertions integration
tests already exercise end-to-end — with per-assertion subsumption
proof for every deletion:

1. Enumerate unit tests in internal/** (excluding internal/server,
   already consolidated) and cmd/**
2. For each, map it to the IT that exercises the same code path
   (search internal/server/*_test.go for the same handler/flow)
3. Drop ONLY when every assertion (checks, edge cases, error paths) is
   covered by the IT; a unit test pinning an assertion NO IT pins
   stays
4. KEEP unit tests for pure functions without IT reachability
   (parsers' edge cases, rsql grammar, key derivation, compression
   round-trips) — unit locality there is a feature, not duplication

## What this is NOT

- No product-code changes (test files only)
- No internal/server consolidation (done at 578; option 1a)
- No web/ changes

## Gates

- `just test` green, under 5 minutes
- Coverage (just check) must not drop below the 79.9% bar — run once
  at the end
- Record the drop table (package: before → after, each deletion's
  subsuming IT)
