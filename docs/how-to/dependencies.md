# Choose and manage dependencies

Testorama is self-hosted infrastructure people run inside their trust
boundary - every dependency is code their servers execute. This page is
the *policy*: the criteria for adding a dependency, the mechanical
gates that enforce what can be automated, and the supply-chain hardening
that makes the rest hard to attack.

## Selection criteria (the checklist a lane fills in)

Every new dependency - Go module, npm package, or GitHub Action -
answers all five before it lands. The lane's report records the check;
a "no" on any line means it doesn't ship without an explicit owner
decision.

1. **Need** - What does it do that we can't do in ~100 lines of our own
   code? Wrappers around one stdlib call don't qualify. Is it a
   *runtime* dependency or build-time only? (Runtime deps execute on
   the operator's server forever; build-time deps only execute here.)
2. **License** - Is it in the allowlist below? (The gates enforce this
   mechanically; the review answers *should we*, not just *may we*.)
3. **Maintenance health** - Recent releases? Issues triaged? A single
   burned-out maintainer with 200 open PRs is a risk even if the code
   is good. For GitHub Actions: is the org reputable, is the action
   widely used?
4. **Footprint** - What does it pull in transitively? Check
   `go-licenses report ./cmd/...` (or `pnpm-licenses` for web) before
   and after the proposed bump. A 40KB helper that drags in 60 modules
   loses to 100 lines of our own code.
5. **Reach & install behavior** - Does it run code at install time
   (npm lifecycle scripts - see `onlyBuiltDependencies`)? Does it phone
   home? What surfaces of ours can it touch?

The **first dependency reviewed under this policy** is recorded in the
change that introduced it (`openspec/changes/add-security-gates`).

## The license allowlist

Enforced mechanically by `just _sec-licenses` (go-licenses over the
shipped binaries' closures, root module + `sdk/go`, plus pnpm licenses
over the web workspace):

- **Allowed**: MIT, MIT-0, Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC,
  0BSD, Unlicense, CC0-1.0, BlueOak-1.0.0, PSF-2.0, OFL-1.1 (fonts),
  MPL-2.0 (weak copyleft, file-scoped - acceptable for leaf
  dependencies), dual `(MPL-2.0 OR Apache-2.0)`.
- **Not allowed**: anything strong-copyleft (GPL/AGPL/LGPL/SSPL) as a
  *dependency*. Testorama's own core is AGPL-3.0 by choice; mixing
  other strong-copyleft code in creates one-way license doors.
  The `dependency-review` action blocks new ones on PRs.
- **Known classification gaps** (allowed by name, with reasons):
  - `modernc.org/mathutil` - ships a BSD-3-Clause LICENSE that
    go-licenses fails to classify (verified in the module cache).
  - `khroma` (web, via echarts) - MIT per its repository; pnpm metadata
    declares none.
- Adding an allowlist entry means editing `_sec-licenses` in the
  `justfile` security section **with a comment** - the allowlist is
  code-reviewed like code.

`licenses/` and `NOTICE` carry the attribution texts. When the
dependency set changes, regenerate/update them in the same change - the
review checklist includes it (the mechanical gate checks the *set*, the
*prose* is the lane's responsibility).

## Mechanical gates

What automation enforces (all inside `just security`, see
[Run the security gates](security-scanning.md)):

- `go-licenses check` + `pnpm licenses list` against the allowlist;
- the GitHub `dependency-review` action on every PR: fails on **HIGH+**
  advisories in the added/changed dependency diff and on denied
  licenses, and comments the list of added dependencies;
- `_sec-go` (govulncheck): a dependency CVE your code actually calls
  **blocks the gate** - bump the dependency, don't baseline reachable
  vulnerabilities;
- Dependabot (`.github/dependabot.yml`) keeps gomod (root + `sdk/go`),
  npm (`web/`), Actions and Docker fresh - weekly, grouped, with a
  2-day release cooldown.

## Supply-chain install hardening

The settings that make *installing* dependencies hard to attack:

- **pnpm release cooldown** - `web/pnpm-workspace.yaml` sets
  `minimumReleaseAge: 2880` (48 hours; the user ruling: *"48h is good"*).
  A package must have existed for two days before pnpm will resolve to
  it. Most malicious versions are yanked within hours - the cooldown
  rides that window. Frozen-lockfile installs (CI, lanes) are
  unaffected; it applies when a lane resolves something *new*.
  - `minimumReleaseAgeExclude` stays **empty**: an exception needs a
    named package and a written reason (typically: a security fix
    published less than 48h ago). Each entry is reviewed and expires.
- **No install scripts** - pnpm 10 blocks npm lifecycle scripts by
  default; `onlyBuiltDependencies` is the curated allowlist of packages
  allowed to run them (esbuild is the one legitimate entry today). Add
  to it only with a written reason.
- **`GOFLAGS=-mod=readonly`** - every go command in the security
  recipes runs with `-mod=readonly` so no gate can quietly mutate
  `go.mod`.
- **No fork `replace` directives** - `_sec-licenses` fails if `go.mod`
  or `sdk/go/go.mod` carries *any* `replace` directive. If you truly
  need one (upstream is broken, you carry a patch), that needs a
  written justification in this page and the owner's sign-off - then a
  named-path exception in the recipe.
- **Pinned scanners** - every scanner version is pinned in the justfile
  security section, CI Actions are SHA-pinned (Dependabot keeps the
  pins fresh), and the security workflow sets `persist-credentials:
  false` with minimal permissions throughout.

## Adding a dependency - the recipe

1. Fill in the five-point checklist above (in the lane report).
2. Add the dependency; run `just security` - the license and CVE gates
   vet it.
3. For npm: check whether it demands a lifecycle script (pnpm's error
   tells you); only then discuss `onlyBuiltDependencies`.
4. Update `licenses/` + `NOTICE` if the attribution set changed.
5. For GitHub Actions: pin to the commit SHA with a version comment,
   `zizmor` must stay green.
