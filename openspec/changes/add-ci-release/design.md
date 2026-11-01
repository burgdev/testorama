## Context

wodore-backend precedent (git-cliff ×2 + ghcr docker + local prep, remote release)
adapted to Go: goreleaser replaces the pip/invoke toolchain; no PyPI — our publish
targets are ghcr (docker), GitHub Releases (binaries), Pages (docs).

## Decisions

- git-cliff with `[remote.github]` — commit_parsers match `github.pr_labels`;
  conventional_commits=false (titles are prose); sort newest; strip `(#123)$`.
- One parser set shared by both configs; cliff-api.toml adds a domain:api filter.
  `internal` label skips. Fallback: unlabeled PRs land in 🌀 Others via catch-all
  (never silently dropped).
- goreleaser owns the build matrix + archives + checksums; release notes come from
  git-cliff (`goreleaser release --release-notes <(git-cliff --latest --strip header)`).
- Pure-Go (no cgo) → cross-compile matrix is trivially green (task verified in
  add-agent-publishing 2.9).
- Docker: buildx linux/amd64+arm64; tags vX.Y.Z, X.Y, latest, edge (main); testo
  symlink in image. GHCR (github.repository), GITHUB_TOKEN packages:write.
- `just release` never pushes (approval step = human review of the release commit);
  CI is the only pusher of artifacts.
- Later (explicitly out of scope): homebrew tap, OpenAPI schema auto-diff appended
  to CHANGELOG_API.md, dogfood allure-report workflow, sdk/go module tags.
