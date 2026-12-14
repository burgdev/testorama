# Proposal: fix-lint-gate-fresh-cache

## Why

The lint gate's reading depends on the state of the linter's cache. On
the same tree (`e7d94975`, 2026-12-02) `golangci-lint` counted 1618
findings through the day's warm cache and 1626 through a fresh one,
five fresh runs agreeing. The 8 the warm cache hides are
`contextcheck`, an interprocedural linter whose per-package results
the cache reuses after a callee's body changed: 6 in `internal/server`
(the baseline records 1) and 2 in `internal/triage` (recorded 48). A
reading without the reused cache (a fresh box, a fresh lane) is red at
HEAD on those two keys while every lane's `just lint` on this box is
green; CI's own lint step is a separate matter, BLOCKED and out of
scope here (design 4, the tasks' BLOCKED line). The master's
baseline writes of the day were warm readings too, so the file carries
the two under-counts.

The fix-api-version-gate lane found it: its `just lint` was red on the
two keys on a fresh private cache and green on the shared warm one,
with an A/B under cold caches proving its own tree and pristine HEAD
read identically.

## What changes

- `scripts/lint-baseline.sh` runs the linter with `GOLANGCI_LINT_CACHE`
  pointing at a directory it creates empty for that one run and
  removes with its other scratch (a fresh, private cache). A run costs
  about 45 s instead of 4 s.
- The baseline's two keys are corrected upward to the fresh reading at
  the landing (`internal/server contextcheck` 1 to 7,
  `internal/triage contextcheck` 48 to 50, and `internal/ingest gosec`
  68 to 66 by R-C4's rule (downward)), the one upward write in the
  file's life, recorded here with the proof.
- The 8 findings become the context class's residue, by file and line,
  paid by `fix-lint-context` (its Z1 revisit and its Z5 wave); the
  baseline shelters them until then and no longer.
- The G701 variance is proven (fourteen fresh readings of one tree:
  `internal/ingest gosec` 68 or 105, G701 2 or 39) and ruled: one
  path-scoped exclusion of G701 in `internal/ingest` (design R-C4),
  the key 68 to 66, the 39 read by hand under fix-lint-gosec.

## Capabilities

### New capabilities

None.

### Modified capabilities

- `ci-release`: "The lint gate is honest" gains the fresh-private-cache
  paragraph (two sentences) and its scenario.

## Impact

- Code: `scripts/lint-baseline.sh` (the run line's cache prefix, the
  cleanup's `rm -rf`, the header's step 2 wording).
- Config: `.golangci.yml`, R-C4's rule and its header sentence.
- Baseline: `scripts/lint-baseline.txt`, three lines.
- Specs: `fix-lint-context/tasks.md` gains the residue task line;
  `fix-lint-gosec/tasks.md` gains the hand-review line.
- Docs: the script's own header is the gate's documentation and is
  updated with the change.
- Lanes: every lane's `just lint` reads fresh from the landing on; a
  lane's reading taken before it through a reused cache is not evidence,
  and the master re-reads fresh at each landing.
