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
      (parser chain verified against REAL labeled merged PRs — clone of
      burgdev/django-admin-runner, which already uses our exact scheme:
      BREAKING ×3 land in Breaking changes (incl. one BREAKING+type:docs+
      type:feature → multi-type priority), INTERNAL ×7 all skipped, type
      groups + PR links + (#N) strip + vX.Y.Z sections render; direct
      commits → 🌀 Others via message catch-all (testorama render); chips
      + BREAKING+domain:db callout template-only via --from-context
      fixture with hand-assigned group/labels — --from-context empirically
      bypasses commit_parsers, but a -x context carries commit.remote when
      PRs link, so labels/chips/callout rendered for real; the domain
      filter renders zero sections on repos without that domain label;
      `just release` itself e2e-tested in a scratch bare-remote clone:
      rc-tag guard aborts, five-file regen, empty domains skipped, stale
      domain file removed + staged, multi-digit tags fine. testorama has
      no merged PRs yet — first-labeled-PR sanity check documented in
      release.md. goreleaser check green; single-target snapshot build
      green — the full 5-target matrix first runs in CI)
- [x] 3.3 Review, fix, test-verify, commit
- [x] 1.5 RESTRUCTURE (user decision): labels.yml BREAKING/INTERNAL uppercase +
      cliff parsers match uppercase; CHANGELOG_API.md deleted → changelogs/API.md
      (+ CLI/PLUGIN/WEB filter configs cliff-{api,cli,plugin,web}.toml, shared
      parser set; empty section = file not written, stale empty file removed —
      `just release` regenerates all five); docs/changelog/*.md pages generated
      by `just docs-changelogs` ({% include %} of ../../changelogs/*.md via the
      include-markdown plugin; placeholder pages until a domain ships — strict
      build fails on includes pointing at missing files, hence generated);
      nav section 'Changelog' (4 pages + full changelog linked to GitHub);
      release.md documents multi-type priority + improvements mapping + layout;
      docs-build --strict green with and without changelogs/ present
