## Why

Releases need to be one command locally (`just release`) and fully automated in CI
(tag push → binaries + docker + release notes + docs). Changelog entries are PR
titles — already changelog-ready by PR convention — grouped by labels, wodore-style
(git-cliff with GitHub remote), adapted to our 3-axis label scheme.

## What Changes

- **Labels** (3 orthogonal axes, seeded via .github/labels.yml): type:* (required,
  one of feature|bug|refactor|deprecation|docs|deps|tooling|others), `breaking`
  (optional flag), domain:* (optional multiple: api|cli|web|plugin|core|db|infra),
  `internal` (skip). CHANGELOG.md groups by type, breaking first with domains on
  entries; CHANGELOG_API.md = same run filtered to domain:api; breaking+domain:db
  renders an operator callout (backup/no-rollback).
- **`just release [major|minor|patch]`**: git-cliff --bump writes both changelogs,
  warns if `breaking`-labeled PRs exist below the chosen level, commits "Release
  vX.Y.Z" + annotated tag. Manual push — CI does the rest. Bump rules: 0.x →
  breaking means MINOR; 1.0+ → MAJOR.
- **CI on tag v*.\*.\*** (release.yml): just ci → goreleaser (linux/darwin ×
  amd64/arm64 incl. windows/amd64, tar.gz+zip+checksums) → docker buildx
  multi-arch → ghcr.io (vX.Y.Z, X.Y, latest, testo symlink) → GitHub Release with
  git-cliff notes + artifacts → docs deploy (Zensical → Pages).
- **docker.yml on main**: edge tag (like wodore's add_edge_tag).
- **Version**: ldflags `-X` into internal/version (extend the build-info pkg; tag
  wins, dev fallback unchanged).
- cliff.toml + cliff-api.toml: conventional_commits=false, github.pr_labels
  parsers, (#N) title-suffix strip, Keep-a-Changelog header, CHANGELOG skeletons.

## Capabilities

### New Capabilities
- `ci-release`: label-driven changelogs + tag-triggered release automation
