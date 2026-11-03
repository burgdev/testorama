# CI release: one-command releases, tag-push automation, label-driven changelogs

## Why

Releases need to be one command locally (`just release`) and fully automated in CI
(tag push → binaries + docker + release notes + docs). Changelog entries are PR
titles — already changelog-ready by PR convention — grouped by labels, wodore-style
(git-cliff with GitHub remote), adapted to our 3-axis label scheme.

## What Changes

- **Labels** (3 orthogonal axes, seeded via .github/labels.yml): type:* (required,
  one of feature|bug|refactor|deprecation|docs|deps|tooling|others), `BREAKING`
  (optional flag — UPPERCASE: modifiers, not axis values), domain:* (optional multiple: api|cli|web|plugin|core|db|infra),
  `INTERNAL` (skip — uppercase). CHANGELOG.md groups by type, breaking first with domains on
  entries; per-domain changelogs under changelogs/ = same run filtered by domain (API.md, CLI.md, PLUGIN.md, WEB.md — written only when non-empty); breaking+domain:db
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
- cliff.toml + per-domain filter configs: conventional_commits=false, github.pr_labels
  parsers, (#N) title-suffix strip, Keep-a-Changelog header. Layout: root CHANGELOG.md
  (everything) + changelogs/{API,CLI,PLUGIN,WEB}.md (domain-filtered; empty = not
  written). Docs: domain changelogs snippet-included as pages under a Changelog nav
  section; main changelog linked to GitHub, not embedded.

## Capabilities

### New Capabilities
- `ci-release`: label-driven changelogs + tag-triggered release automation
