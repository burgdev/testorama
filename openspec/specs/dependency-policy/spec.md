# dependency-policy Specification

## Purpose
TBD - created by archiving change add-security-gates. Update Purpose after archive.

## Requirements

### Requirement: Selection criteria for new dependencies
Every new dependency SHALL meet the criteria below. Before a change adds a dependency (Go module or npm package, direct or
as a new transitive subtree) or a GitHub Action, the lane SHALL check
it against these criteria and record the result in the change's
design.md or lane report:
- **Need**: the standard library, `golang.org/x/*`, an existing
  dependency or a small amount of own code cannot do the job
  reasonably. A dependency is not added for a function you could write
  in under about 50 lines.
- **License**: on the allowlist in `docs/how-to/dependencies.md`
  (permissive licenses compatible with Apache-2.0: MIT, BSD-2/3,
  Apache-2.0, ISC, MPL-2.0 for unmodified use; OFL for fonts). GPL,
  AGPL, SSPL and licenses that are missing or unclear are rejected.
- **Health**: maintained (a release or meaningful commit in the last
  12 months, issues being answered), more than one maintainer or
  backed by an organization, no unpatched known vulnerabilities, and
  an OpenSSF Scorecard/deps.dev score checked and noted.
- **Footprint**: the size of the transitive tree it pulls in, and
  for npm, no `install`/`postinstall` scripts. An exception must be
  explicitly allowlisted in `pnpm.onlyBuiltDependencies` with a reason.
- **Reach**: for Go, no cgo, `unsafe` or network/exec side effects at
  `init` time unless that is the package's purpose. For npm, runtime
  `dependencies` stay minimal: build and test tools go in
  `devDependencies`.

#### Scenario: Rejected license
- **WHEN** a change adds an npm package under AGPL-3.0
- **THEN** the license check in `just security` fails, naming the
  package and its license

#### Scenario: Trivial dependency
- **WHEN** a lane proposes a package for a single small helper
- **THEN** the review rejects it in favor of own code, citing this
  requirement

### Requirement: Mechanical dependency gates
`just security` SHALL include a license gate: `go-licenses` over the
Go modules, and `pnpm licenses list` checked against the allowlist.
PRs SHALL run GitHub's dependency-review action, which fails when a PR
adds a dependency with a HIGH+ advisory or a disallowed license, and
comments with the list of added dependencies. The `licenses/` +
`NOTICE` attribution SHALL be regenerated or checked whenever the
dependency set changes.

#### Scenario: New dependency in a PR
- **WHEN** a PR adds a Go module
- **THEN** the dependency-review job lists it, checks its advisories
  and license, and the PR fails if either is disallowed

### Requirement: Supply-chain hardening for installs
- **npm**: installs SHALL use the frozen lockfile (already the case).
  pnpm SHALL be configured with `minimumReleaseAge` of at least 3 days
  (except for packages that have a security advisory), so a hijacked
  release published minutes ago is not installed. Build scripts stay
  restricted to `onlyBuiltDependencies`.
- **Go**: builds SHALL run with `-mod=readonly`, the default
  `GOPROXY` and checksum database (`GONOSUMDB`/`GOFLAGS=-insecure` are
  never set). `replace` directives in go.mod SHALL point only to local
  in-repo paths, never to forks, unless the change justifies it.
- **Actions**: GitHub Actions SHALL be pinned by commit SHA (already
  the case) and only taken from the `actions/*`, `github/*` or
  well-known vendor organizations, unless the change justifies it.

#### Scenario: Fresh malicious release
- **WHEN** a dependency publishes a new version one hour before
  `just web install`
- **THEN** pnpm resolves the previous version, and Dependabot proposes
  the new one once it is older than the minimum release age

#### Scenario: Fork replace
- **WHEN** a change adds `replace example.com/x => github.com/someone/x-fork`
- **THEN** review rejects it unless design.md justifies it, and the
  justification names the upstream issue
