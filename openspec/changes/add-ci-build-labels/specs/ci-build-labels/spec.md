## ADDED Requirements

### Requirement: Label-gated PR builds
PRs labeled BUILD:cli SHALL produce CLI binary artifacts attached to the run and
a marker-based PR comment with download instructions, and PRs labeled
BUILD:docker SHALL produce a docker build check; edge images on main SHALL be
built only when the merged PR carried BUILD:docker.

#### Scenario: BUILD:cli on a PR
- **WHEN** a reviewer adds BUILD:cli to an open PR
- **THEN** the build workflow produces the 5-target snapshot + checksums as a
  14-day artifact and upserts a single PR comment listing the latest of the last
  5 builds with the artifact link and commit

#### Scenario: Main merge without the label
- **WHEN** a PR without BUILD:docker merges to main
- **THEN** no edge image is built or pushed

### Requirement: Prerelease flow
`just release --pre <channel>` SHALL create the next semver prerelease tag with
its own changelog section, and CI SHALL publish prerelease artifacts and a
pre-release-marked GitHub Release without promotion tags or docs deploys.

#### Scenario: RC cut
- **WHEN** `just release --pre rc minor` runs with no existing vX.Y.Z-rc tags
- **THEN** v0.3.0-rc.1 is tagged, its changelog section exists, and pushing it
  publishes binaries + ghcr v0.3.0-rc.1 as a pre-release with no X.Y/latest tags
