# CI build labels: BUILD:docker/BUILD:cli label-gated PR builds + semver prereleases

## Why

Edge docker on every merge and CLI builds only on tags wastes CI and gives
reviewers nothing to try. Label-gated PR builds (wodore-frontend-quasar pattern)
put artifacts in the reviewer's hands, and prereleases let RCs ship before the
stable cut.

## What Changes

- **BUILD:docker** label: PRs carrying it get a docker build check
  (build-only, no push); edge images on main are built only when the merged PR
  carried the label (plus workflow_dispatch fallback).
- **BUILD:cli** label: PR build workflow — goreleaser snapshot matrix
  (5 targets + checksums) uploaded as run artifact + a marker-based PR comment
  upsert (single comment, last-5-builds history, target table + commit sha);
  artifacts retention 14d, deleted on merge/closed.
- **Prereleases**: `just release --pre rc|beta|alpha [level]` computes the next
  vX.Y.Z-rc.N from existing tags, tags it, changelog section rendered as its own
  prerelease version; release.yml splits: stable vX.Y.Z = full flow (X.Y/latest
  promotion, docs deploy, GitHub Release), prerelease = build + run-artifacts +
  ghcr vX.Y.Z-rc.N ONLY — NO GitHub Release object for prereleases, no promotion
  tags, no docs deploy; cliff tag_pattern (x5 configs)
  extended to semver-prerelease shape; strict-tag guard updated to two shapes.
- labels.yml: BUILD:docker, BUILD:cli (uppercase — trigger modifiers like
  BREAKING/INTERNAL); docs/how-to/release.md gains PR-build-labels +
  prereleases sections.

## Capabilities

### New Capabilities
- `ci-build-labels`: label-gated PR builds + prerelease flow
