# security-scanning Specification

## Purpose
TBD - created by archiving change add-security-gates. Update Purpose after archive.

## Requirements

### Requirement: Single local security entry point
`just security` SHALL run every local security scanner and exit
non-zero when any of them fails. The scanners are: govulncheck (root
module and `sdk/go`), osv-scanner (go.sum and web/pnpm-lock.yaml),
gitleaks, Semgrep (registry packs plus `.semgrep/` repo rules), zizmor
over `.github/workflows/`, the org-scope SQL lint, and
`pnpm audit --audit-level=high`. Each scanner SHALL also be runnable on
its own through a private `_sec-*` recipe. CI SHALL invoke the same
recipes rather than re-implementing their flags. `just setup` SHALL
report every scanner binary that is missing, naming the install command.

#### Scenario: Clean tree passes
- **WHEN** `just security` runs on a tree with no unbaselined findings
- **THEN** it exits 0 and prints one summary line per scanner

#### Scenario: One scanner fails
- **WHEN** gitleaks detects a secret but every other scanner is clean
- **THEN** `just security` still runs the remaining scanners, then exits
  non-zero naming gitleaks as the failing gate

#### Scenario: Missing tool
- **WHEN** `osv-scanner` is not installed and `just setup` runs
- **THEN** setup reports it as missing, with its install command

### Requirement: Reachability-based Go vulnerability gate
Go dependency vulnerabilities SHALL be gated with govulncheck in
symbol-reachability mode. A vulnerability whose vulnerable symbol is
reachable from Testorama code SHALL fail the PR gate. One that is
present in the module graph but unreachable SHALL be reported without
failing it.

#### Scenario: Reachable CVE
- **WHEN** a dependency bump introduces a CVE whose vulnerable function
  is called from `internal/`
- **THEN** the PR security job fails and names the CVE id and the call
  path

#### Scenario: Unreachable CVE
- **WHEN** a vulnerable package is in go.sum but none of its vulnerable
  symbols is called
- **THEN** the job passes and the finding appears in the job output

### Requirement: Hardened static analysis
`.golangci.yml` SHALL enable `gosec`, `bodyclose`, `noctx`,
`sqlclosecheck`, `rowserrcheck`, `errorlint` and `contextcheck` on top
of the standard set. `web/eslint.config.js` SHALL set `vue/no-v-html`
to `error`. A finding SHALL be suppressed only inline, on the offending
line, with a reason (`//nolint:gosec // <reason>`, or the
eslint-disable equivalent with a description). Path-wide or
linter-wide excludes for these security linters SHALL NOT be added.

#### Scenario: Unjustified suppression
- **WHEN** a change adds `//nolint:gosec` with no reason text
- **THEN** `just lint` fails (golangci `nolintlint` with
  `require-explanation`)

#### Scenario: Raw HTML in a Vue template
- **WHEN** a component adds `v-html` without a justified disable comment
- **THEN** `just web test` fails at the eslint step

### Requirement: Secret scanning
Secret scanning SHALL run on every PR over the PR's commits, and
locally through `just security` over the working tree.
`.gitleaks.toml` SHALL allowlist only named demo/fixture paths (for
example `.demo*/` and test fixtures carrying obviously fake tokens),
and each allowlist entry SHALL carry a comment saying why.

#### Scenario: Leaked credential
- **WHEN** a PR commit contains an AWS access key or a Testorama PAT
  outside an allowlisted fixture path
- **THEN** the PR security job fails and identifies the file and the
  rule id, without printing the secret value

### Requirement: CI security workflow and cadence
`.github/workflows/security.yml` SHALL follow the repo's workflow
conventions: every action pinned to a commit SHA with a version
comment, top-level `permissions: contents: read`, `security-events:
write` granted only to the jobs that upload SARIF, and
`persist-credentials: false` on checkout. It SHALL run three tiers:
- **PR + push to main** (blocking): `just security` and the
  tenancy-isolation tests.
- **Nightly** (reporting): Go fuzz targets (time-boxed), OWASP ZAP API
  scan against a demo server driven by `api/openapi-v1.json` and
  authenticated with a PAT, Trivy image scan of the Dockerfile build,
  and Trivy config scan of the Dockerfiles and compose examples.
- **Weekly + PR** (reporting to code scanning): CodeQL for `go` and
  `javascript-typescript` with the `security-extended` suite, and
  OpenSSF Scorecard (weekly only).
Results from Trivy, CodeQL, ZAP and Scorecard SHALL be uploaded as
SARIF to GitHub code scanning wherever the tool produces SARIF.

#### Scenario: Workflow self-check
- **WHEN** zizmor runs over `security.yml`
- **THEN** it reports no unpinned actions, no template injection and no
  excessive permissions

#### Scenario: Nightly finding
- **WHEN** the nightly Trivy scan finds a HIGH CVE in the base image
- **THEN** the job fails, the finding appears in the repo's code
  scanning alerts, and PR jobs are unaffected

### Requirement: Automated dependency updates
`.github/dependabot.yml` SHALL open weekly, grouped update PRs for the
gomod ecosystem (root and `sdk/go`), npm (`web/`), github-actions and
docker. Security updates SHALL NOT wait for the weekly window.

#### Scenario: Actions bump keeps pins
- **WHEN** Dependabot updates a SHA-pinned action
- **THEN** the PR updates both the SHA and the trailing version comment

### Requirement: Fuzz targets for untrusted-input parsers
Go native fuzz targets (`FuzzXxx`) SHALL exist for: scope parsing
(`auth.ParseScope`, `auth.ParseScopeSet`), every `internal/importfmt`
result parser, slug and URL segment resolution, and upload/tus header
parsing. Each target SHALL seed its corpus from existing test inputs.
A crasher SHALL be committed under `testdata/fuzz/` alongside its fix.

#### Scenario: Nightly fuzz
- **WHEN** the nightly job runs each fuzz target for its time box
- **THEN** a panic or hang fails the job, and the failing input is
  uploaded as an artifact

### Requirement: Triaged baselines
Any finding that is accepted rather than fixed SHALL be recorded where
the tool expects it: an inline suppression with a reason, a
`.semgrepignore`/`.gitleaks.toml` entry with a comment, an
osv-scanner/govulncheck ignore entry with a reason and a review-by
date, or a CodeQL dismissal with a reason. `docs/how-to/security-scanning.md`
SHALL describe this policy.

#### Scenario: Expired accepted vulnerability
- **WHEN** an osv-scanner ignore entry passes its review-by date
- **THEN** `just security` fails until the entry is renewed with a new
  reason or removed
