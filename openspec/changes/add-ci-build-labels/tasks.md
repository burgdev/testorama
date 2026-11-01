## 1. Labels + workflows

- [ ] 1.1 labels.yml: BUILD:docker, BUILD:cli (descriptions + colors)
- [ ] 1.2 docker.yml: PR build-only check on label; main edge gated on merged
      PR label (+ workflow_dispatch fallback with add_edge input)
- [ ] 1.3 build.yml (new): BUILD:cli -> goreleaser snapshot 5 targets ->
      upload-artifact (14d) -> github-script comment upsert (marker, last-5);
      closed-event artifact cleanup
- [ ] 1.4 release.yml + just release --pre: two tag shapes, prerelease path
      (no promotion/docs), next-N computation from existing tags; cliff
      tag_pattern x5 extended; guard updated

## 2. Docs + verify

- [ ] 2.1 docs/how-to/release.md: PR build labels + prereleases sections
- [ ] 2.2 Verify: cliff renders rc tag section; just --dry-run release --pre rc;
      goreleaser snapshot; actionlint or careful YAML review; SHA-pin any new
      actions (marocchino/sticky-pull-request-comment style approach or
      github-script — prefer github-script like wodore, zero new third-party)
- [ ] 2.3 Review, fix, test-verify, commit
