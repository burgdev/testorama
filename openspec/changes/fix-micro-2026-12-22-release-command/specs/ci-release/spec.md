# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: Prerelease flow
`just release cut --pre <channel>` SHALL create the next semver prerelease tag whose
changelog section carries an auto pre-release note, CI SHALL publish a
GitHub prerelease — a release marked `prerelease`, never `releases/latest`
— carrying the archives goreleaser builds for the tag (the
`testo-client_*` archives among them), their `checksums.txt` and the
folded changelog notes, and a ghcr image and the client image, WITHOUT
promotion tags, and the final stable cut SHALL fold all same-version
prerelease sections into one stable section.

#### Scenario: RC cut
- **WHEN** `just release cut minor --pre rc` runs with no existing vX.Y.Z-rc tags
- **THEN** v0.3.0-rc.1 is tagged, its changelog section exists with the
  pre-release note under the header, and pushing it publishes the GitHub
  prerelease `v0.3.0-rc.1` (the ten archives and `checksums.txt`, marked
  prerelease, never `latest`), the ghcr images `v0.3.0-rc.1` and no X.Y/latest
  tags

#### Scenario: rc2 then stable fold
- **WHEN** rc.2 is cut (new section, rc.1 untouched) and later v0.3.0 stable lands
- **THEN** all v0.3.0-rc.* sections are folded into the single `## [0.3.0]`
  section (entries unioned, deduped by PR number) and the auto notes are gone

#### Scenario: The same tag twice
- **WHEN** the release workflow runs again for a tag — after a publish
  that completed, after one that failed midway (its release left as a
  draft), or after the tag was deleted and pushed again (its published
  release turned back into a draft)
- **THEN** before the publish the job's `before-publish` step deletes
  every draft carrying the tag and leaves a published release to the
  publish's replace mode (found by its tag: notes replaced, each asset
  already present deleted and uploaded again), and after the publish the
  check counts every release carrying the tag, drafts included — exactly
  one, marked as the tag's shape says; a draft left in place, a second
  release, or a publish that stops on an already-present asset fails the
  job naming it

#### Scenario: A prerelease is never the latest release
- **WHEN** only prereleases exist and a reader or a recipe resolves
  `releases/latest` — the redirect, or `gh release download` with no tag
- **THEN** it answers no prerelease (today: not found, since no stable
  release exists); a stable cut later takes it; a prerelease's assets are
  reachable under their own tag alone (`releases/download/<tag>/<asset>`),
  and the docs' recipes pin that tag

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
- **WHEN** a maintainer runs `just release cut minor` with merged PRs labeled
  type:feature and one BREAKING + domain:api
- **THEN** CHANGELOG.md gains a versioned section (breaking entry first,
  domain shown), changelogs/API.md gains the same entry, a
  "Release vX.Y.Z" commit and annotated tag exist, and nothing was pushed

#### Scenario: Untouched domain stays absent
- **WHEN** a release contains no domain:plugin PRs
- **THEN** changelogs/PLUGIN.md is not written (and a previously written
  file that now renders empty is removed)

#### Scenario: Breaking below level warns
- **WHEN** `just release cut patch` runs while a BREAKING-labeled PR is
  unreleased
- **THEN** the command warns and requires confirmation (0.x: suggests
  minor)

#### Scenario: Merge-commit pull requests render once, direct commits never
- **WHEN** a pull request is merged to `main` with a merge commit (its
  inner commits carry no pull-request data) and the release range also
  holds a commit without a pull request (the release commit, the
  initial commit)
- **THEN** CHANGELOG.md renders that pull request once, as its title
  under its group, renders none of its inner commits and no commit
  without a pull request in any group, and prints no heading for a
  group left empty (`cmd/devtool/cliff_template_test.go`,
  fix-micro-2026-12-15-b)
