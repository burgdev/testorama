# security Specification (delta)

## MODIFIED Requirements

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
  The owner may admit ONE named package under the weak-copyleft arm of a
  dual licence (EPL-2.0) by a dated ruling, used unmodified from npm,
  recorded as a NAME-level exception in the license gate
  (`PKG_EXCEPTIONS` in `just _sec-licenses`, its reason carrying the
  ruling, the arm, the unmodified use and the shipped notice) — never by
  widening the licence string; `elkjs` (under
  `@allurereport/web-components` through `mermaid`) is the first (the
  owner's ruling of 2026-12-16).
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

#### Scenario: Owner-admitted package under a dual licence's weak-copyleft arm
- **WHEN** a dependency update pulls a transitive package under
  `EPL-2.0 OR GPL-3.0-or-later` and the owner rules it admissible under
  the EPL-2.0 arm
- **THEN** the license gate carries a NAME-level exception for that
  package whose reason names the ruling, the arm, the unmodified use and
  the notice, the licence string stays closed for every other package, the
  web build ships the third-party notices naming the package under its arm
  with its copyright line and source, and a rejected-licence package
  without a ruling still reds the gate

### Requirement: Mechanical dependency gates
`just security` SHALL include a license gate: `go-licenses` over the
Go modules, and `pnpm licenses list` checked against the allowlist.
PRs SHALL run GitHub's dependency-review action, which fails when a PR
adds a dependency with a HIGH+ advisory or a disallowed license, and
comments with the list of added dependencies. The `licenses/` +
`NOTICE` attribution SHALL be regenerated or checked whenever the
dependency set changes. The web build SHALL also generate its own
third-party notices from the installed production tree (`pnpm licenses
list --prod`), never hand-written: a file in `web/dist` carrying every
production dependency with its version, licence identifier, copyright
line (or the statement that none is stated), source and full licence
text (the package's own file; where it ships none, the repository's text
for that identifier, named as such, or else the identifier alone with a
statement saying so) — an owner-admitted dual-licensed package under
its arm, with its copyright line or that statement and where its source
lives — plus a one-line banner on every built JavaScript and CSS asset
pointing at it. The Go binary SHALL serve that file at its stable URL as
an exact bundle file (text/plain, never the SPA history fallback),
pinned by an integration test that reads the served text.
Before invoking `actions/dependency-review-action`, the
`dependency-review` job SHALL probe
`GET /repos/{owner}/{repo}/dependency-graph/compare/{base}...{head}`
using the job's `GITHUB_TOKEN`: when GitHub answers HTTP 403 or 404
(Dependency graph with GitHub Advanced Security not enabled on a private
repository), the job SHALL emit a named `::notice::` and skip
gracefully (report-only until the repository owner enables the
setting); on HTTP 200 or any unexpected status, the action SHALL run
and gate normally (`openspec fix-ci-gates-alpha`).

#### Scenario: New dependency in a PR
- **WHEN** a PR adds a Go module
- **THEN** the dependency-review job lists it, checks its advisories
  and license, and the PR fails if either is disallowed

#### Scenario: Private repository without Dependency graph enabled skips gracefully
- **WHEN** a PR runs `dependency-review` on a private repository whose
  Dependency graph and Advanced Security setting is off and the compare
  API probe answers HTTP 403 or 404
- **THEN** the probe emits a named notice explaining the disabled
  repository setting and skips `actions/dependency-review-action`
  without failing the PR check

#### Scenario: The notices reach a browser from the running binary
- **WHEN** the built binary serves `GET /third-party-notices.txt`
- **THEN** it answers 200 as text/plain with the admitted package's
  entry (`elkjs`, `EPL-2.0 OR GPL-3.0-or-later`, the Eclipse Public
  License text) and not the SPA shell, and a binary built without the
  bundle takes the counted skip for that pin
