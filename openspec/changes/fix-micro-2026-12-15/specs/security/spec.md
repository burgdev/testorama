# security Specification (delta)

## MODIFIED Requirements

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
  the new one once it is older than the minimum release age (a minor
  or a patch: `dependabot.yml` ignores `version-update:semver-major`
  for npm, so a major is a deliberate change; a security update is
  never held back)

#### Scenario: Fork replace
- **WHEN** a change adds `replace example.com/x => github.com/someone/x-fork`
- **THEN** review rejects it unless design.md justifies it, and the
  justification names the upstream issue
