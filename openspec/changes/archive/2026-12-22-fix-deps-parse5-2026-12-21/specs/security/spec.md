# security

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
pointing at it. The banner SHALL be added by the build before asset names
are hashed: its bytes SHALL be covered by every bannered asset's hashed
name, so an edited banner ships under new names and the same banner
builds the same names. The notice file itself SHALL keep its stable,
unhashed name and be served as every unhashed bundle file is
(`Cache-Control: no-cache`, revalidated on every use), so its reader
always receives the current text. The Go binary SHALL serve that file at
its stable URL as an exact bundle file (text/plain, never the SPA
history fallback), pinned by an integration test that reads the served
text and by a build-level test that builds a small project through the
real plugin.
Before invoking `actions/dependency-review-action`, the
`dependency-review` job SHALL probe
`GET /repos/{owner}/{repo}/dependency-graph/compare/{base}...{head}`
using the job's `GITHUB_TOKEN`: when GitHub answers HTTP 403 or 404
(Dependency graph with GitHub Advanced Security not enabled on a private
repository), the job SHALL emit a named `::notice::` and skip
gracefully (report-only until the repository owner enables the
setting); on HTTP 200 or any unexpected status, the action SHALL run
and gate normally (`openspec fix-ci-gates-alpha`).
 The Go-embedded static trees are the license gate's third leg.
`just security licenses` SHALL run the vendored viewer's inventory check
(`internal/reports/vendor/**`: the tree's identity, every row's presence
marker and the copyleft family strings against the checked-in inventory)
beside `go-licenses` and the pnpm allowlist. The vendored tree's notice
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

#### Scenario: The banner's bytes are covered by the asset names
- **WHEN** the web build runs twice with the same banner text and once
  more with the text edited
- **THEN** the first two builds name every JavaScript chunk and CSS asset
  identically, the third names every one of them differently (the entry
  page's stylesheet link included), each built JavaScript and CSS asset
  carries the banner exactly once ahead of the application's own code,
  and every asset the built page or a chunk names exists in the build

#### Scenario: The notice file is revalidated, never cached as immutable
- **WHEN** a browser that stored `/third-party-notices.txt` asks for it
  again after a deploy changed its text
- **THEN** the answer carries `Cache-Control: no-cache` (never the
  `immutable` contract of `/assets/`), so the browser asked the server
  first and received the current text under the same URL

#### Scenario: Source maps stay off while the banner's hook returns no map
- **WHEN** the web build is configured with `build.sourcemap` on
- **THEN** the notices plugin refuses the build by name before anything
  is written (its hook prepends a line and returns no map: a silent
  one-line shift otherwise)

#### Scenario: A high advisory on a development-only dependency blocks the gate
- **WHEN** the dependency audit finds a HIGH or CRITICAL advisory in the web
  lockfile on a package that only a development chain imports (a test
  environment's parser, a build tool)
- **THEN** the gate blocks exactly as for a production dependency until the
  lockfile names the fixed version, and the bump changes the lockfile's
  version and integrity alone (no edit to `package.json` when the importer's
  range admits the fix)
