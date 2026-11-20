# ci-build-labels Specification

## Purpose
TBD - created by archiving change add-ci-build-labels. Update Purpose after archive.
## Requirements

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
`just release --pre <channel>` SHALL create the next semver prerelease tag whose
changelog section carries an auto pre-release note, CI SHALL publish prerelease
artifacts on the workflow run and a ghcr image WITHOUT creating a GitHub Release
or promotion tags, and the final stable cut SHALL fold all same-version
prerelease sections into one stable section.

#### Scenario: RC cut
- **WHEN** `just release --pre rc minor` runs with no existing vX.Y.Z-rc tags
- **THEN** v0.3.0-rc.1 is tagged, its changelog section exists with the
  pre-release note under the header, and pushing it publishes run-artifact
  binaries + ghcr v0.3.0-rc.1 with NO GitHub Release and no X.Y/latest tags

#### Scenario: rc2 then stable fold
- **WHEN** rc.2 is cut (new section, rc.1 untouched) and later v0.3.0 stable lands
- **THEN** all v0.3.0-rc.* sections are folded into the single `## [0.3.0]`
  section (entries unioned, deduped by PR number) and the auto notes are gone
