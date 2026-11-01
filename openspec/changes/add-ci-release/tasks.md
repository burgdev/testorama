## 1. Labels + changelog machinery

- [ ] 1.1 .github/labels.yml seed list (8 types, breaking, 7 domains, internal)
- [ ] 1.2 cliff.toml + cliff-api.toml (pr_labels parsers, #N strip, K-a-C header)
      + CHANGELOG.md / CHANGELOG_API.md skeletons
- [ ] 1.3 internal/version: ldflags var (tag wins, build-info fallback)
- [ ] 1.4 justfile `release [major|minor|patch]`: cliff --bump both changelogs,
      breaking-level warning + confirm, commit + annotated tag, no push

## 2. Workflows

- [ ] 2.1 .github/workflows/release.yml (tag v*.*.*): just ci → goreleaser →
      gh release (cliff notes) → docs deploy
- [ ] 2.2 .github/workflows/docker.yml: main → edge; tags → X.Y.Z/X.Y/latest;
      multi-arch buildx, testo symlink
- [ ] 2.3 goreleaser.yml (matrix + archives + checksums; windows zip)
- [ ] 2.4 .goreleaser validation: `goreleaser check` + `--snapshot` build green

## 3. Docs + tests

- [ ] 3.1 docs/how-to/release.md (labels table, just release, what CI does),
      nav entry
- [ ] 3.2 Verify: cliff --unreleased renders from real PR labels (needs a
      labeled PR or fixture); goreleaser --snapshot produces all 5 targets
- [ ] 3.3 Review, fix, test-verify, commit
