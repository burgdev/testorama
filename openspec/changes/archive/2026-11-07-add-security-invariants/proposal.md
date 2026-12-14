# Add security invariants suite (the systemic layer)

## Why

Six audit runs confirmed a SYSTEMIC pattern: nearly every finding is
the SAME two invariants failing on a different surface (nine
foreign-project isolation findings; four standing-filter boundary
seams) plus two property classes (scope monotonicity at mint time;
ref-grammar attacks). Per-finding regressions ship with each fix;
this change adds the CLASS-level layer that would have caught each
at introduction. Proposed by the audit program (runs 2-6 source
material, READ-ONLY: /home/tobias/git/burgdev/audit-runner/out/).

## The layers (priority order)

1. **FOREIGN-PROJECT ISOLATION SWEEP** (the compounding win):
   table-driven walk of the ENTIRE pinned route table (reuse the
   drift tests' mux table as the driver); for every route carrying a
   {project} path or derived ref, a proj-a-scoped principal gets a
   byte-identical storage-miss 404 (or 401 pre-auth) against proj-b
   resources - never data, never a distinguishable 400/500.
2. **STANDING-FILTER VISIBILITY SWEEP, read AND write planes**:
   same driver for the boundary - out-of-boundary rows invisible on
   reads AND unreachable on writes (transitions/links/scopes/
   overrides/mutes, export downloads, StandingResolver kindkeys).
3. **SCOPE MONOTONICITY PROPERTY** (PAT/token minting): for every
   role/scope combination, self-minted scopes NEVER exceed the
   principal's own authority - incl. the project-admin wildcard
   flattening and global-plane partial wildcards (the twice-found
   escalation family).
4. **REF-GRAMMAR PROPERTY TESTS**: for every user-influenced
   storage ref (files refs, snapshot ids/sections, tracker defs,
   widget options), the allowlist grammar holds under
   %-encodings, ServeMux normalization, suffix tricks, backslashes,
   unicode folds (the a125f34 review's attack shapes as permanent
   fixtures).
5. **HOSTILE-SNAPSHOT CORPUS**: malicious snapshot bundles
   (cross-project upserts, global-section escapes, credentialed
   egress-lane refs) as a standing import test.
6. **BROWSER-DRIVEN SECURITY REGRESSIONS**: lift run-6's preserved
   toolchain (store-import.cjs / mini-serve / probe blueprints,
   chromium-only per the run's CSP analysis) into CI: the href
   sinks (keep the rejected lead REJECTED), the ECharts tooltip
   stored-HTML PoC (a regression for task 8 of audit-fixes-2), and
   a standing CSP assertion (both shipped variants, script-src
   'self').
7. **PRE-AUTH RATE-LIMITER PROPERTIES**: bucket cardinality bound +
   no O(n) sweep past threshold (bounded-assert under synthetic IP
   cardinality).

## Sequencing law

Dispatch AFTER add-audit-fixes-2 lands (the sweeps must walk the
FIXED route table). HTTP-level assertions survive the orgs slices
(the orgID threading is internal; the URL grammar changes in orgs
slice 4 will need the sweep's route list extended, not rewritten).
Runs PARALLEL to orgs slice 1 (disjoint zones: this change touches
test files + a browser harness; orgs slice 1 touches model/
migrations/identity).

## Zone

internal/server (test files + the drift-table driver),
internal/auth (property tests), internal/snapshot (corpus),
web/tests or a new e2e harness dir (browser layer), _ci wiring for
the browser harness. NOT: internal/query, internal/model,
migrations (orgs slice 1's zone).

## Out of scope

- The account-limiter lockout hardening (separate follow-up,
  already recorded)
- Fixing new findings the sweeps surface (they route to the normal
  lane pipeline)
