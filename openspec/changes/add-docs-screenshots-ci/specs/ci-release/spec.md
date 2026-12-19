# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: Tag-triggered release automation
A pushed tag matching a strict `vX.Y.Z` shape SHALL produce a GitHub Release with git-cliff notes, goreleaser binaries
for linux/darwin/windows (amd64+arm64 where applicable) with checksums, a
multi-arch ghcr image tagged vX.Y.Z/X.Y/latest reporting its version, and
a docs deploy; pushes to main SHALL update the edge image reporting
`edge-<short sha>` as its version. Non-strict tag shapes (e.g.
`v1.2.3-rc1`) SHALL be rejected early with a clear error.
The docs site SHALL track `main`, as the edge image does. A push to
`main` SHALL deploy the docs built from that commit through the `docs`
workflow — no path filter, since the docs embed the CLI help and the API
spec generated from the code. A manual dispatch SHALL re-deploy the ref
it is given. The deploy SHALL run the same `just docs build` chain
as the release workflow's `docs` job, so a red build never deploys. A
deploy in flight SHALL never be cancelled. A pre-release tag SHALL deploy
no docs. A stable release's own docs deploy SHALL stay as it is — the
same site, built from its tag. It SHALL win by ordering: it runs after
the release's CI, later than the `main` push that carried the release
commit.
The `docs` workflow SHALL wait for the run's artifact listing before
it deploys: `actions/deploy-pages` lists the run's artifacts once and
retries nothing, and the listing can lag the upload, so the workflow
SHALL wait until the run lists the artifact the attempt uploaded and no
other `github-pages` artifact — at most five minutes — and SHALL fail
with a clear message when it never does. A re-run of a failed deploy
SHALL find one artifact: the workflow SHALL delete the run's stale
`github-pages` artifacts before the attempt's upload, so re-running the
failed job is the remedy for a failed deploy.

A second workflow, `docs-screenshots`, SHALL run on every push to
`main` that touches the capture's inputs — the web's source (`web/src/`,
`web/public/`, `web/index.html`) and build inputs (`web/package.json`,
`web/pnpm-lock.yaml`, `web/pnpm-workspace.yaml`, `web/vite.config.ts`),
the UI image (`docker/Dockerfile.ui`, `docker/ui-init.sh`) and the
capture's own files (the shot table `scripts/docs-shots.table.json`, the
capture `scripts/docs-screenshots.mjs`, the two seeds, the large suite,
the justfile, the workflow itself, the freshness note) — through its own
`paths` filter (GitHub's, which runs the workflow when it cannot diff)
and on a manual dispatch; it SHALL NOT share the docs deploy's
concurrency group (the deploy never queues behind a capture), and one
capture SHALL run at a time (a workflow-level group, never cancelled in
progress). The workflow SHALL build the web and the binary from the tree,
serve a scratch demo on a free port under a fresh state directory, and
run `just docs screenshots`; it SHALL FAIL when any shot fails or is
skipped, naming the kind, the selector or the entity. On green it SHALL
commit the pairs and the manifest on ONE branch `docs/screenshots-refresh`
(recreated from the push's commit at every run) and open or update ONE
pull request labelled `type:docs` and `INTERNAL` — only
`docs-site/static/screenshots/` rides it — its body carrying the per-kind
states and the run; on red it SHALL write the run and the failed kinds
into that pull request's body when one is open, and move no pair. The
workflow SHALL run under the run's own token and no secret, and SHALL
publish its verdict as ONE check run on the pull request's head (`checks:
write`; on red, on the open pull request's current head): a pull request
a workflow opens with `GITHUB_TOKEN` would otherwise leave `pull_request`
runs awaiting approval, so the five `pull_request` workflows (`build`,
`ci`, `docker`, `dogfood`, `security`) SHALL carry `paths-ignore` for
`docs-site/static/screenshots/**` alone (the pairs and the manifest;
never the shot table, which is code and must run CI), the refresh
creates no such run, and a workflow with no run because its paths are
ignored SHALL read as skipped by the master's merge rule — the rule's one
documented exception; the master merges the refresh on the capture's
check run and the landing's committed-tree check. The workflow SHALL
never push to `main`.

#### Scenario: Full release
- **WHEN** v1.2.3 is tagged and pushed
- **THEN** CI runs the full test gate, publishes all artifacts, and the
  GitHub Release body is the changelog section for 1.2.3

#### Scenario: Pre-release tag rejected
- **WHEN** v1.2.3-rc1 is pushed (matches the trigger glob)
- **THEN** the workflow fails its tag-shape guard immediately with a
  clear error and publishes nothing

#### Scenario: Changelog pages on the docs site
- **WHEN** the docs are built
- **THEN** the Changelog section renders one page per domain changelog
  (placeholder pages for domains that have not shipped changes) and links
  the main CHANGELOG.md to GitHub instead of embedding it

#### Scenario: A push to `main` deploys the docs
- **WHEN** a commit lands on `main` that touches nothing under `docs-site/`
- **THEN** the `docs` workflow builds the docs from that commit through
  `just docs build` (no path filter: the CLI help and the API spec are
  generated from the code) and deploys `docs-site/build` to the
  `github-pages` environment

#### Scenario: A red build never deploys
- **WHEN** the strict build fails — a broken link, a missing include, a
  versions drift the versions check refuses, a missing explorer asset
- **THEN** the `docs` workflow fails before its upload and the site keeps
  its previous deployment

#### Scenario: A deploy in flight is never cancelled
- **WHEN** a second push to `main` arrives while a docs deploy runs
- **THEN** the second waits (the `pages` concurrency group) and the first
  completes

#### Scenario: A pre-release deploys no docs
- **WHEN** `vX.Y.Z-rc.N` is pushed
- **THEN** no docs deploy runs: release.yml's `docs` job stays gated on
  the stable shape, and the `docs` workflow triggers on `main` pushes and
  manual dispatches only

#### Scenario: A stable release's deploy wins by ordering
- **WHEN** `vX.Y.Z` is cut — its release commit lands on `main` and the
  tag is pushed with it (`git push origin main vX.Y.Z`)
- **THEN** the `main` push deploys through the `docs` workflow at once,
  release.yml's `docs` job deploys the tag's build after the release's CI
  (later than that push), and neither cancels the other

#### Scenario: A failed deploy is fixed by re-running the job
- **WHEN** a `docs` deploy fails — the run's artifact listing lagged the
  upload, or the artifact never listed — and the failed job is re-run
- **THEN** the re-run deletes the run's stale `github-pages` artifact
  before uploading its own, waits until the run lists the new artifact
  and no other `github-pages` artifact (at most five minutes), and
  deploys it

#### Scenario: A push touches the web
- **WHEN** a push to `main` touches `web/src/`
- **THEN** the `docs-screenshots` workflow runs beside the docs deploy
  (never behind it), builds the tree's web and binary, seeds a scratch
  demo fresh and complete, captures every kind in both themes, opens or
  updates the one refresh pull request with the pairs and the manifest,
  and publishes its verdict as a check run on that pull request's head

#### Scenario: A push touches none of the capture's inputs
- **WHEN** a push to `main` touches nothing in the trigger's path set
- **THEN** the `docs-screenshots` workflow does not run, and the docs
  deploy's note states honestly whether the pairs still match the web
  source of that build

#### Scenario: A selector or an entity drifted
- **WHEN** a kind's ready selector no longer exists under `web/src`, or
  the complete seed leaves a kind without its entity
- **THEN** the workflow fails naming the kind and the selector or the
  entity, no pair moves, a failure check run lands on the open refresh
  pull request's current head (or on the pushed commit when none is
  open), and the pull request's body carries the red run and the kinds

#### Scenario: Two pushes in quick succession
- **WHEN** a second push to `main` touches the web while a capture runs
- **THEN** the second waits (the `docs-screenshots` concurrency group),
  then captures its own commit and rewrites the branch from it; neither
  is cancelled, and neither push's docs deploy waits behind a capture

#### Scenario: The refresh pull request carries no pull-request run
- **WHEN** the capture opens or updates `docs/screenshots-refresh` with
  the run's own token
- **THEN** the `build`, `ci`, `docker`, `dogfood` and `security`
  workflows create no `pull_request` run (their `paths-ignore` names the
  refresh's paths, which are the only paths on the pull request), the
  `docs screenshots capture` check run on its head is the verdict, and
  the master's merge rule reads each absent run as skipped

#### Scenario: The change's own landing
- **WHEN** the change that adds the workflow lands on `main` with the
  lane's locally captured pairs and manifest in the tree
- **THEN** the push touches the workflow, the first run re-captures the
  same web source and opens a pull request the master merges or
  closes, and the deployed note reads fresh either way

