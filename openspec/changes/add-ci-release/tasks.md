## 1. Labels + changelog machinery

- [x] 1.1 .github/labels.yml seed list (8 types, breaking, 7 domains, internal)
- [x] 1.2 cliff.toml + cliff-api.toml (pr_labels parsers, #N strip, K-a-C header)
      + CHANGELOG.md / CHANGELOG_API.md skeletons
- [x] 1.3 internal/version: ldflags var (tag wins, build-info fallback)
- [x] 1.4 justfile `release [major|minor|patch]`: cliff --bump both changelogs,
      breaking-level warning + confirm, commit + annotated tag, no push
      (explicit-level `--tag vX.Y.Z` instead of auto `--bump` — the recipe
      owns the level; both changelogs are regenerated per release)

## 2. Workflows

- [x] 2.1 .github/workflows/release.yml (tag v*.*.*): just ci → goreleaser →
      gh release (cliff notes) → docs deploy
- [x] 2.2 .github/workflows/docker.yml: main → edge; tags → X.Y.Z/X.Y/latest;
      multi-arch buildx, testo symlink
      (tag images come from release.yml's docker job; docker.yml is main→edge)
- [x] 2.3 goreleaser.yml (matrix + archives + checksums; windows zip)
- [x] 2.4 .goreleaser validation: `goreleaser check` + `--snapshot` build green

## 3. Docs + tests

- [x] 3.1 docs/how-to/release.md (labels table, just release, what CI does),
      nav entry
- [x] 3.2 Verify: cliff --unreleased renders from real PR labels (needs a
      labeled PR or fixture); goreleaser --snapshot produces all 5 targets
      (validated via git-cliff --from-context with a synthetic labeled-PR
      fixture — groups, PR links, domain chips, domain:api gate, breaking+db
      operator callout all render; single-target snapshot build green — the
      full 5-target matrix first runs in CI)
- [x] 3.3 Review, fix, test-verify, commit
- [ ] 1.5 RESTRUCTURE (user decision): labels.yml BREAKING/INTERNAL uppercase +
      cliff parsers match uppercase; move CHANGELOG_API.md -> changelogs/API.md,
      add CLI/PLUGIN/WEB filter configs (empty section = skip write); `just release`
      regenerates all; docs pages snippet-include changelogs/* (nav section
      Changelog), main CHANGELOG linked to GitHub; release.md documents
      multi-type priority + improvements mapping
