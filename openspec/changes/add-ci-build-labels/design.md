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
  next N = max(existing vX.Y.Z-rc.*)+1 within the TARGET version; cliff section
  header shows the prerelease tag verbatim; stable cut later re-sections
  everything since the last STABLE tag into vX.Y.Z (prerelease sections remain
  in history — Keep-a-Changelog-compatible).
- release.yml guard: two accepted shapes ^v\d+\.\d+\.\d+$ and
  ^v\d+\.\d+\.\d+-(rc|beta|alpha)\.\d+$; prerelease path skips
  X.Y/latest/edge promotion + docs deploy; release notes via cliff --tag <tag>.
