## MODIFIED Requirements

### Requirement: Tag-triggered release automation
A pushed tag matching a strict `vX.Y.Z` shape SHALL produce a GitHub Release with git-cliff notes, goreleaser binaries
for linux/darwin/windows (amd64+arm64 where applicable) with checksums, a
multi-arch ghcr image tagged vX.Y.Z/X.Y/latest reporting its version, and
a docs deploy; pushes to main SHALL update the edge image reporting
`edge-<short sha>` as its version. Non-strict tag shapes (e.g.
`v1.2.3-rc1`) SHALL be rejected early with a clear error.
The docs site SHALL be built from `main`. A push to `main` that changes a
file under `docs-site/` SHALL deploy the docs built from that commit
through the `docs` workflow, and no other push SHALL: the CLI help and the
API spec the docs embed are generated from the code, so a change to those
alone reaches the site with the next push under `docs-site/` or by a
manual dispatch. A push that changes only `openspec/FOLLOWUPS.md` SHALL
start no `main`-tracking workflow: the `push` trigger of each of the four
that track every other change of `main` (`ci`, `security`, `dogfood` and
`docker`) SHALL ignore that one path and nothing else, the `docs` trigger
names `docs-site/` alone, and GitHub's skip reads the whole push (the
workflow does not run only when EVERY changed file matches the ignore
list; a push with one file outside it runs), so a landing pushed together
with its ledger, as the landing law has it, runs those four. The
`schedule` and `workflow_dispatch` triggers are untouched, and so is
`release` (tag-triggered). A manual dispatch
SHALL re-deploy the ref it is given. The deploy SHALL run the same
`just docs build` chain
as the release workflow's `docs` job, so a red build never deploys. A
deploy in flight SHALL never be cancelled. A pre-release tag SHALL deploy
no docs. A stable release's own docs deploy SHALL stay as it is — the
same site, built from its tag. It SHALL win by ordering: it runs after
the release's CI, later than any deploy the `main` push that carried the
release commit started.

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
- **WHEN** a commit lands on `main` that changes a page under `docs-site/`
- **THEN** the `docs` workflow builds the docs from that commit through
  `just docs build` and deploys `docs-site/build` to the `github-pages`
  environment

#### Scenario: A push outside the docs starts no docs run
- **WHEN** a commit lands on `main` that changes nothing under
  `docs-site/`, a CLI flag or the API spec included
- **THEN** neither the `docs` nor the `docs-screenshots` workflow starts,
  and a manual dispatch of either still runs it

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
  the stable shape, and the `docs` workflow triggers on `main` pushes
  that change `docs-site/` and on manual dispatches only

#### Scenario: A stable release's deploy wins by ordering
- **WHEN** `vX.Y.Z` is cut — its release commit lands on `main` and the
  tag is pushed with it (`git push origin main vX.Y.Z`)
- **THEN** release.yml's `docs` job deploys the tag's build after the
  release's CI; where the release commit changes `docs-site/`, the `main`
  push deploys through the `docs` workflow first, and neither cancels the
  other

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

#### Scenario: A ledger-only push starts nothing
- **WHEN** a push to `main` changes only `openspec/FOLLOWUPS.md`
- **THEN** no `main`-tracking workflow starts a run: the `ci`,
  `security`, `dogfood` and `docker` workflows' `push` triggers each
  ignore that one path, the `docs` trigger does not name it, their
  `schedule` and `workflow_dispatch` triggers are untouched, and a
  landing pushed together with its ledger starts those four as before,
  since GitHub's skip needs every changed file of the push to match the
  ignore list
