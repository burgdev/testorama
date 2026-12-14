## Context

wodore-backend precedent (git-cliff ×2 + ghcr docker + local prep, remote release)
adapted to Go: goreleaser replaces the pip/invoke toolchain; no PyPI — our publish
targets are ghcr (docker), GitHub Releases (binaries), Pages (docs).

## Decisions

- git-cliff with `[remote.github]` — commit_parsers match `github.pr_labels`;
  conventional_commits=false (titles are prose); sort newest; strip `(#123)$`.
- One parser set shared by all five configs (cliff.toml + cliff-{api,cli,
  plugin,web}.toml, identical commit_parsers — parser order is the
  multi-type priority); each domain config filters to its domain:X label
  in the template. `INTERNAL` skips. Fallback: unlabeled PRs land in 🌀
  Others via catch-all (never silently dropped).
- goreleaser owns the build matrix + archives + checksums; release notes come from
  git-cliff (`goreleaser release --release-notes <(git-cliff --latest --strip header)`).
- Pure-Go (no cgo) → cross-compile matrix is trivially green (task verified in
  add-agent-publishing 2.9).
- Docker: buildx linux/amd64+arm64; tags vX.Y.Z, X.Y, latest, edge (main); testo
  symlink in image. GHCR (github.repository), GITHUB_TOKEN packages:write.
- `just release` never pushes (approval step = human review of the release commit);
  CI is the only pusher of artifacts.
- Later (explicitly out of scope): homebrew tap, OpenAPI schema auto-diff appended
  to changelogs/API.md, dogfood allure-report workflow, sdk/go module tags.
## Label semantics (user-driven refinements)

- `BREAKING` / `INTERNAL` are UPPERCASE — they are modifiers, not axis values.
- Multiple type labels are tolerated but priority-resolved, never duplicated:
  parser order IS the priority (breaking > feature > bug > deprecation > refactor >
  docs > deps > tooling > others). Rule of thumb: label exactly one; if two feel
  right, the higher-priority one was correct.
- Improvements mapping: user-visible improvement = type:feature; no-behavior-change
  internal work = type:refactor; not changelog-worthy = INTERNAL.
- Per-domain changelogs: cliff runs once per domain with a filter config
  (shared parser base); changelogs/{API,CLI,PLUGIN,WEB}.md written only when the
  section is non-empty — plugin/web stay absent until their first PR.
- Docs site: changelogs/{*}.md snippet-included as pages (Changelog nav section);
  root CHANGELOG.md linked to GitHub only.
