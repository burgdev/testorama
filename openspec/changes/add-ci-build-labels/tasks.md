## 1. Labels + workflows

- [x] 1.1 labels.yml: BUILD:docker, BUILD:cli (descriptions + colors)
- [x] 1.2 docker.yml: PR build-only check on label; main edge gated on merged
      PR label (+ workflow_dispatch fallback with add_edge input)
- [x] 1.3 build.yml (new): BUILD:cli -> goreleaser snapshot 5 targets ->
      upload-artifact (14d) -> github-script comment upsert (marker, last-5);
      closed-event artifact cleanup
- [x] 1.4 release.yml + just release --pre: two tag shapes, prerelease path =
      goreleaser BUILD only (no gh release) + run-artifacts + ghcr rc tag (no
      promotion/docs); next-N computation from existing tags; cliff tag_pattern
      x5 extended; guard updated
- [x] 1.5 changelog fold: stable cut removes same-version rc sections (union,
      dedup by PR #); rc sections carry the auto pre-release note line

## 2. Docs + verify

- [x] 2.1 docs/how-to/release.md: PR build labels + prereleases sections
- [x] 2.2 Verify: cliff renders rc tag section; just --dry-run release --pre rc;
      goreleaser snapshot; actionlint or careful YAML review; SHA-pin any new
      actions (marocchino/sticky-pull-request-comment style approach or
      github-script — prefer github-script like wodore, zero new third-party)
- [x] 2.3 Review, fix, test-verify, commit — review/fix/test done (scratch
      rc1→rc2→stable sequence green); fix round applied (7 findings:
      41-char github-script pin replaced with the API-verified v9.0.0
      commit SHA, ready_for_review added to build.yml+docker.yml, cleanup
      switched from head_branch to this PR's commit SHAs via jq --argjson,
      split_entries raises on malformed sections + blank-line mangle
      test, heredoc transport newline-sanitized via just replace(),
      release.md rebase-merge + unlabeled-staleness caveats, single
      ::error:: annotation in the tag guard); the commit itself is
      deferred: the orchestrator's zone rules forbid committing in the
      shared worktree
