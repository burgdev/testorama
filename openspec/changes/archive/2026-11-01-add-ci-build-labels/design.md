## Decisions

- Label axis is UPPERCASE (BUILD:*) — triggers/modifiers, consistent with
  BREAKING/INTERNAL; they never appear in changelogs (add to all cliff parser
  skip lists? no — BUILD:* PRs still carry a type:*; the labels are orthogonal).
- Edge gating: main-push job resolves the merged PR via the (#N) suffix ->
  PR labels -> skip unless BUILD:docker (wodore docker.yml pattern line ~67);
  workflow_dispatch with add_edge input as fallback. PRs: build-only check
  (docker build, no registry auth) — reviewers get a green/failed check without
  registry pollution.
- BUILD:cli: goreleaser build --snapshot (all 5 targets, ~2-3 min) ->
  upload-artifact 'cli-<sha>' (retention-days: 14) -> github-script comment
  upsert keyed on an HTML marker comment (single comment per PR; append newest
  of last 5 entries: sha short, targets, artifact link, `gh run download`
  command); 'closed' event deletes the run artifacts (wodore cleanup pattern).
- Prerelease numbering: `just release --pre rc` = level arg still explicit;
  next N = max(existing vX.Y.Z-rc.*)+1 within the TARGET version.
- Prereleases NEVER create a GitHub Release object: no gh release for rc/beta/alpha
  tags — binaries attach to the workflow run (gh run download, like BUILD:cli) and
  the ghcr vX.Y.Z-rc.N image is the install path. goreleaser runs BUILD only for
  prerelease shapes (release step skipped); release notes for the RC are the
  changelog section, nowhere else.
- CHANGELOG lifecycle: each rc gets its own transient section
  `## [X.Y.Z-rc.N] - date` with an auto-note line directly under the header:
  `> Pre-release (rc) — not the stable cut; artifacts on the CI run, image tagged
  vX.Y.Z-rc.N`. rc.N+1 gets a NEW section (diff since rc.N — reviewers see what
  changed between RCs); nothing is overwritten. The FINAL stable cut FOLDS all
  same-version rc sections into the single `## [X.Y.Z]` section (union of entries,
  dedup by PR number, rc sections removed) — the long-run changelog shows stable
  sections only; rc sections exist transiently while RCs iterate.
- release.yml guard: two accepted shapes ^v\d+\.\d+\.\d+$ and
  ^v\d+\.\d+\.\d+-(rc|beta|alpha)\.\d+$; prerelease path skips
  X.Y/latest/edge promotion + docs deploy; release notes via cliff --tag <tag>.
