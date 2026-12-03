## MODIFIED Requirements

### Requirement: Single local security entry point
`just security` SHALL run every local security scanner and exit
non-zero when any of them fails. The scanners are: govulncheck (root
module), osv-scanner (go.sum and web/pnpm-lock.yaml),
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

### Requirement: Automated dependency updates
`.github/dependabot.yml` SHALL open weekly, grouped update PRs for the
gomod ecosystem (root), npm (`web/`), github-actions and
docker. Security updates SHALL NOT wait for the weekly window.

#### Scenario: Actions bump keeps pins
- **WHEN** Dependabot updates a SHA-pinned action
- **THEN** the PR updates both the SHA and the trailing version comment
