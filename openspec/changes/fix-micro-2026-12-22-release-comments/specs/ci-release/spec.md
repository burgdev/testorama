# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: Label-driven changelogs
Merged-PR titles SHALL populate CHANGELOG.md grouped by type:* labels
with `BREAKING` entries first (domains rendered per entry); PRs labeled
`domain:api`/`domain:cli`/`domain:plugin`/`domain:web` SHALL additionally
populate their per-domain changelog under changelogs/, and `INTERNAL` PRs
SHALL be excluded. A PR with multiple type labels SHALL land in exactly
one group, resolved by parser priority (breaking > feature > bug >
deprecation > refactor > docs > deps > tooling > others). A per-domain
changelog with no matching PRs SHALL NOT be written, and an existing one
that renders empty SHALL be removed.

#### Scenario: Release prep
- **WHEN** a maintainer runs `just release cut minor` with merged PRs labeled
  type:feature and one BREAKING + domain:api
- **THEN** CHANGELOG.md gains a versioned section (breaking entry first,
  domain shown), changelogs/API.md gains the same entry, a
  "Release vX.Y.Z" commit and annotated tag exist, and nothing was pushed

#### Scenario: Untouched domain stays absent
- **WHEN** a release contains no domain:plugin PRs
- **THEN** changelogs/PLUGIN.md is not written (and a previously written
  file that now renders empty is removed)

#### Scenario: Breaking below level warns
- **WHEN** `just release cut patch` runs while a BREAKING-labeled PR is
  unreleased
- **THEN** the command warns and requires confirmation (0.x: suggests
  minor)

#### Scenario: Merge-commit pull requests render once, direct commits never
- **WHEN** a pull request is merged to `main` with a merge commit (its
  inner commits carry no pull-request data) and the release range also
  holds a commit without a pull request (the release commit, the
  initial commit)
- **THEN** CHANGELOG.md renders that pull request once, as its title
  under its group, renders none of its inner commits and no commit
  without a pull request in any group, and prints no heading for a
  group left empty (`cmd/devtool/cliff_template_test.go`,
  fix-micro-2026-12-15-b)

#### Scenario: The configs' comments name the cut as the recipe takes it
- **WHEN** a reader reads a comment in any of the five git-cliff configs
  (`.cliff/cliff.toml`, `cliff-api.toml`, `cliff-cli.toml`,
  `cliff-plugin.toml`, `cliff-web.toml`)
- **THEN** every comment that means the version cut names it as
  `just release cut` (the cut is the only recipe that runs these configs)
  and none names it as the bare `just release`, the Tier-3 battery; "just
  release notes", the adverb, stays as it is; each config parsed as TOML
  is the data it was before (comments alone move); a comment set back to
  the bare form fails the grep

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

The `docs` workflow SHALL run the docs mobile check after its build and
before its upload: the built pages are loaded at the phone widths 412,
390, 360 and 320, and a page whose document is wider than the screen
fails the run naming the page, the width and the element at the end of
the overflow chain, so a page that pans never deploys, as a red build
never does. It SHALL run the docs hit-area check in the same place, after the mobile
check and before the upload (openspec fix-docs-copy-button-floor): every
Copy button's hit area — and every icon-only button beside one's —
measures 44 by 44 under a coarse pointer, at the default font size and at
a root of 14 pixels, and a button under the floor fails the run naming the
page, the width, the button and the measured hit area. The release workflow's `docs` job is unchanged and runs no
mobile check: it deploys the tag's build whether or not that commit's
`docs` run on `main` passed the check — the gap the queue's micro item
closes.
The `docs` workflow SHALL wait for the run's artifact listing before
it deploys: `actions/deploy-pages` lists the run's artifacts once and
retries nothing, and the listing can lag the upload, so the workflow
SHALL wait until the run lists the artifact the attempt uploaded and no
other `github-pages` artifact — at most five minutes — and SHALL fail
with a clear message when it never does. A re-run of a failed deploy
SHALL find one artifact: the workflow SHALL delete the run's stale
`github-pages` artifacts before the attempt's upload, so re-running the
failed job is the remedy for a failed deploy.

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

#### Scenario: A page that pans never deploys
- **WHEN** the strict build succeeds but the mobile check finds a page
  whose document is wider than the screen at a phone width
- **THEN** the `docs` workflow fails after the build, before its upload,
  naming the page, the width and the element at the end of the overflow
  chain, and the site keeps its previous deployment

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

#### Scenario: The workflow's comments name the cut as the recipe takes it
- **WHEN** a reader reads the release workflow's header, its tag-guard
  comment or the publish job's release-notes comment
- **THEN** each names the version cut as `just release cut` and none names
  it as the bare `just release`: the header says the workflow is triggered
  by the push of a tag `just release cut` made (the cut tags and never
  pushes), the tag-guard comment names the mirror of the two tag shapes
  as the configs' `tag_pattern` and `just release cut`, and the
  release-notes comment names the folded `CHANGELOG.md` as the
  `just release cut` commit; the workflow parsed as YAML is the document
  it was before (comments alone move); a comment set back to the bare
  form fails the grep, a directive changed fails the comparison
