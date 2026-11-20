# ci-release Specification

## Purpose
TBD - created by archiving change add-ci-release. Update Purpose after archive.
## Requirements

### Requirement: Label-driven changelogs
Merged-PR titles SHALL populate CHANGELOG.md grouped by type:* labels
with `BREAKING` entries first (domains rendered per entry); PRs labeled
`domain:api`/`domain:cli`/`domain:plugin`/`domain:web` SHALL additionally
populate their per-domain changelog under changelogs/, and `INTERNAL` PRs
SHALL be excluded. A PR with multiple type labels SHALL land in exactly
one group, resolved by parser priority (breaking > feature > bug >
deprecation > refactor > docs > deps > tooling > others). A per-domain
changelog with no matching PRs SHALL NOT be written, and an existing one
that renders empty SHALL be removed.

#### Scenario: Release prep
- **WHEN** a maintainer runs `just release minor` with merged PRs labeled
  type:feature and one BREAKING + domain:api
- **THEN** CHANGELOG.md gains a versioned section (breaking entry first,
  domain shown), changelogs/API.md gains the same entry, a
  "Release vX.Y.Z" commit and annotated tag exist, and nothing was pushed

#### Scenario: Untouched domain stays absent
- **WHEN** a release contains no domain:plugin PRs
- **THEN** changelogs/PLUGIN.md is not written (and a previously written
  file that now renders empty is removed)

#### Scenario: Breaking below level warns
- **WHEN** `just release patch` runs while a BREAKING-labeled PR is
  unreleased
- **THEN** the command warns and requires confirmation (0.x: suggests
  minor)


### Requirement: Tag-triggered release automation
A pushed tag matching a strict `vX.Y.Z` shape SHALL produce a GitHub Release with git-cliff notes, goreleaser binaries
for linux/darwin/windows (amd64+arm64 where applicable) with checksums, a
multi-arch ghcr image tagged vX.Y.Z/X.Y/latest reporting its version, and
a docs deploy; pushes to main SHALL update the edge image reporting
`edge-<short sha>` as its version. Non-strict tag shapes (e.g.
`v1.2.3-rc1`) SHALL be rejected early with a clear error.

#### Scenario: Full release
- **WHEN** v1.2.3 is tagged and pushed
- **THEN** CI runs the full test gate, publishes all artifacts, and the
  GitHub Release body is the changelog section for 1.2.3

#### Scenario: Pre-release tag rejected
- **WHEN** v1.2.3-rc1 is pushed (matches the trigger glob)
- **THEN** the workflow fails its tag-shape guard immediately with a
  clear error and publishes nothing

#### Scenario: Changelog pages on the docs site
- **WHEN** the docs are built
- **THEN** the Changelog section renders one page per domain changelog
  (placeholder pages for domains that have not shipped changes) and links
  the main CHANGELOG.md to GitHub instead of embedding it
