# security Specification (delta)

## MODIFIED Requirements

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
 The Go-embedded static trees are the licence gate's third leg: `just
security licenses` SHALL run the vendored viewer's inventory check
(`internal/reports/vendor/**`: the tree's identity, every row's presence
marker and the copyleft family strings against the checked-in inventory)
beside `go-licenses` and the pnpm allowlist, and the vendored tree's notice
SHALL be generated from that inventory and served by the binary as this
requirement's web-build notice is.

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

#### Scenario: A new embedded library without a row
- **WHEN** a re-vendor changes the vendored tree and no inventory row is
  added for a library it embeds
- **THEN** `just security licenses` fails on the changed tree identity, and
  stays red until the inventory is re-made and the notice regenerated
