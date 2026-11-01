## ADDED Requirements

### Requirement: Label-driven changelogs
Merged-PR titles SHALL populate CHANGELOG.md grouped by type:* labels with
`breaking` entries first (domains rendered per entry), and domain:api PRs SHALL
additionally populate CHANGELOG_API.md; `internal` PRs SHALL be excluded.

#### Scenario: Release prep
- **WHEN** a maintainer runs `just release minor` with merged PRs labeled
  type:feature and one breaking + domain:api
- **THEN** CHANGELOG.md gains a versioned section (breaking entry first, domain
  shown), CHANGELOG_API.md gains the same entry, a "Release vX.Y.Z" commit and
  annotated tag exist, and nothing was pushed

#### Scenario: Breaking below level warns
- **WHEN** `just release patch` runs while a `breaking`-labeled PR is unreleased
- **THEN** the command warns and requires confirmation (0.x: suggests minor)

### Requirement: Tag-triggered release automation
A pushed tag matching v*.*.* SHALL produce a GitHub Release with git-cliff notes,
goreleaser binaries for linux/darwin/windows (amd64+arm64 where applicable) with
checksums, a multi-arch ghcr image tagged vX.Y.Z/X.Y/latest, and a docs deploy;
pushes to main SHALL update the edge image.

#### Scenario: Full release
- **WHEN** v1.2.3 is tagged and pushed
- **THEN** CI runs the full test gate, publishes all artifacts, and the GitHub
  Release body is the changelog section for 1.2.3
