# Proposal: fix-test-dedup (server IT consolidation + unit-trim)

## Why (owner rulings, verbatim — carried from add-ci-speed §5)

> "We should not have multiple tests which do the same. Try to
> simplify it."

> "Integration tests should cover most, unit tests are less
> important."

TARGET: reduce the server IT count from ~900 to ~500 WITHOUT losing
assertion coverage. Every candidate deletion must prove its assertions
survive in a kept test — doing it blind trades coverage for a number.

## The worklist (from the archived add-ci-speed profiling table)

Candidates flagged by the data:
- **RemoteImport** — 49 ITs, avg 0.37s, grown organically per-fix; the
  biggest single family and the top consolidation target
- **OIDC** — 13 ITs
- **MCP** — 17 ITs
- **SecuritySweep probes vs the per-finding orgs ITs** — the overlap
  class the ruling names (same invariant asserted twice)
- **Unit tests in non-server packages whose paths ITs already
  exercise** — ruling 5's shadow class

## Method (per family)

1. Enumerate the family's ITs; group by invariant (what each test
   PROVES, not what it does)
2. Same-invariant clusters → keep the strongest, fold the others'
   unique assertions into it, delete the redundant shells
3. Security-critical families (SSRF, auth, CSP, attachments) get
   adversarial depth — consolidation must not weaken adversarial
   cases, only merge happy-path duplication
4. Unit-trim: drop unit tests whose assertions are subsumed by an IT
   exercising the same path end-to-end
5. After each family: run the family's focused suite (just testf) +
   the smoke manifest drift-guard (no smoke-listed test deleted)

## What this is NOT

- No product-code changes (test files only; a product change found
  mid-lane is a reported finding, not a drive-by fix)
- No web/ changes (the vitest suite is out of scope)
- No baseline-DB or manifest changes (smoke/slow manifests stay
  consistent: a deleted smoke entry is replaced by its merged target)

## Gates

- `just test` stays green and under 5 minutes
- The smoke manifest drift-guard passes
- Coverage (just check) must not drop below the recorded 79.9% bar
