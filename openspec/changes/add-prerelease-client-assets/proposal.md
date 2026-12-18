# Proposal: add-prerelease-client-assets

## Why

THE USER'S REPORT on `v0.1.0-alpha.2` (forwarded by the owner on Dec 18 with
"Make sure to implement all this. Run multiple lanes if possible .."), item 5
and the definition of done's last line, verbatim:

> **5. The GitLab CI recipe does not work**
> The documented recipe resolves
> `https://github.com/burgdev/testorama/releases/latest`. There are no GitHub
> releases, only the tags `v0.1.0-alpha.1/2`, so the client download fails.
> Fix: publish a GitHub release (marked as prerelease) with the
> `testo-client_*` assets for every alpha tag. Change the docs to use a pinned
> tag, not `latest`. Better still, publish a client image
> (`ghcr.io/burgdev/testo-client:<tag>`) to use as the CI job image.
>
> *Definition of done for alpha.3, last line:* Changelog entry, tag
> `v0.1.0-alpha.3`, images pushed
> (`ghcr.io/burgdev/testorama:v0.1.0-alpha.3`), GitHub prerelease with the
> client assets.

The owner's word of Dec 18: "Make sure to implement all this." One change,
three parts of one class — the client's reachable install paths for an
alpha tag: the release object, the client image, the docs that name them
(A16). The facts were read on `main` at `2095ffa2` (design §1); the
assembler and its logs are under `/home/tobias/.tmp-ci/prerelease-assets-logs/`.

## The ruling this change reverses

The owner's word of Dec 15 — "3. No pre release" (the ledger's beat of
Dec 16, 03:38) — kept pre-releases to images and tags with NO GitHub
release object: `release.yml`'s `prerelease` job builds the client with
`goreleaser build` and leaves it on the run as a 14-day artifact
(`testorama-<tag>`), DEVELOPMENT.md's "What a prerelease publishes" table
says so in four rows, and the `ci-release` letter `Prerelease flow` says
"WITHOUT creating a GitHub Release".

The report's ask — "a GitHub release (marked as prerelease) with the
`testo-client_*` assets for every alpha tag" — is read by the master as
the NEWER ruling (the ledger's beat of Dec 18, 17:53: the owner's
"implement all this" against the Dec 15 word). This proposal records the
reversal as that: a ruling reversed, not a drift. **The owner may stop it
before the landing** — the docs pin the tag either way (`releases/latest`
never resolves to a prerelease, so a recipe on `latest` is broken whether
or not a release object exists). A prerelease published under this change
is marked `prerelease: true` and NEVER becomes `releases/latest`: GitHub's
latest-release endpoint answers only non-prerelease, non-draft releases.

## What changes

### 1. The GitHub prerelease per alpha tag

- **ONE PUBLISH JOB FOR BOTH SHAPES.** `release.yml`'s `goreleaser` job
  loses its stable-only `if`; the `prerelease` job goes. Both shapes run
  `goreleaser release --clean --release-notes <the folded section>`
  (the notes step the stable path already has: `changelog-prerelease.py
  extract`), and `.goreleaser.yml`'s standing `release.prerelease: auto`
  marks the release by the tag — `vX.Y.Z-<pre>.N` is a prerelease,
  `vX.Y.Z` is not (design §2).
- **THE ASSETS ARE GORELEASER'S OWN.** Every archive goreleaser builds
  for the tag, their checksums file and the notes: for `<version>` (the tag
  without its `v`) the client's five —
  `testo-client_<version>_Linux_x86_64.tar.gz`,
  `testo-client_<version>_Linux_arm64.tar.gz`,
  `testo-client_<version>_Darwin_x86_64.tar.gz`,
  `testo-client_<version>_Darwin_arm64.tar.gz`,
  `testo-client_<version>_Windows_x86_64.zip` — the five `testorama_`
  archives of the same shape (the fat one carries `scripts/testo.sh`), and
  `checksums.txt`: eleven assets, the same bytes the stable cut publishes.
  The report's `testo-client_*` is the archive family's name as
  `.goreleaser.yml` renders it (`{{ .ProjectName }}` is `testorama`; the
  client's archive names its own `testo-client_` prefix).
- **THE RUN'S ARTIFACT GOES.** The 14-day `testorama-<tag>` artifact was
  the expiring stand-in for a release object; with the release durable,
  a second, expiring copy is one more thing for a reader to find by
  mistake. The `BUILD:cli` PR artifacts are another flow and stay.
- **THE SAME TAG TWICE — THE DRAFT RULED (the master, round 1).**
  goreleaser creates the release as a DRAFT and publishes it only after
  every upload; the call it uses to find an existing release answers a
  PUBLISHED one alone. So a first publish that fails midway — the
  likeliest reason to re-run — leaves a draft the publish cannot see, and
  a re-run would create a second release beside it; so does a tag
  deleted and pushed again (its published release turns back into a
  draft). THE LAW: before the publish, the job's `before-publish` step
  lists the releases, DELETES every draft carrying the tag (naming what
  it removed) and leaves a published release to the publish's replace
  mode — `.goreleaser.yml` gains `release.mode: replace` (the notes are
  replaced by the re-run's) and `release.replace_existing_artifacts: true`
  (an asset already present is deleted and uploaded again — without it
  the re-run stops on GitHub's 422); after the publish, `after-publish`
  counts every release carrying the tag, drafts included: exactly one,
  not a draft. The stable path gets the same steps and keys (design §2).
- **THE TOKEN AND PERMISSIONS.** The built-in `secrets.GITHUB_TOKEN`; the
  job's `permissions.contents: write` (it creates and updates the
  release), nothing more — the workflow's top level stays `contents:
  read`, checkout stays `persist-credentials: false`, `fetch-depth: 0`
  (goreleaser versions from the tag's history).
- **THE PIN: THE RELEASE CHECK, IN TWO STEPS.** The same job runs
  `scripts/verify-release.sh before-publish` (the draft law above) and,
  after the publish, `scripts/verify-release.sh after-publish`, which
  reads the published state through the GitHub API with the job's token
  and fails the job, naming the cause, unless: exactly one release
  carries the tag, drafts included, and it is not a draft; its assets are
  exactly the eleven names above, none empty; `checksums.txt` names the
  ten archives; `prerelease` is true for a prerelease tag and false for
  a stable one; the notes carry the folded section's header; and, for a
  prerelease, `releases/latest` does not name the tag. It also proves the
  documented download with no token: it fetches
  `releases/download/<tag>/testo-client_<version>_Linux_x86_64.tar.gz`
  from the public URL, unpacks `testo-client` and reads the tag as its
  `--version` (design §2).

### 2. The client image

- **`ghcr.io/burgdev/testorama-client`** — the repository's naming law,
  the siblings' template (`-ui`, `-srv`: the image carries the product
  name, the binary inside it the thin-family prefix; the master's ruling
  of round 1, D5) — from a new `docker/Dockerfile.client`:
  the thin binary (`testo-client`, built with the `nostyle` tag, the
  version injected as the server images') at `/usr/local/bin/testo-client`,
  `scripts/testo.sh` at `/usr/local/bin/testo.sh`, and what the script
  needs — bash, curl, zip — beside the CA bundle a static Go binary reads
  for an `https` upload.
- **THE BASE: DEBIAN 13 SLIM, BY DIGEST — THE OWNER'S RULING.** The
  owner's standing ruling for this repository's server images is Debian 13
  (the two server images on distroless `static-debian13`); the client
  image is built `FROM debian:13-slim`, pinned by its multi-arch index
  digest wherever the Dockerfile names it. Alpine was this lane's first
  proposal and is set aside by the master's ruling before round 1: it
  would add a second base family with its own advisory stream (the UI
  base's Alpine advisories are open on the owner's desk). Dependabot's
  `/docker` entry already watches the directory; the re-pin procedure is
  DEVELOPMENT.md's `BUILD:docker`.
- **THE TOOLS, IN THE FINAL STAGE — ONE `RUN`, THE RULING'S ALLOWANCE.**
  `bash`, `curl`, `zip` and `ca-certificates` (the bundle a
  static Go binary reads for an `https` upload) by `apt-get`, the lists
  cleaned after — four packages, each with a named reader (`testo.sh`'s
  bash, curl and zip; the binary's CA file); `unzip`, proposed in round
  1's draft, is dropped: nothing in the image reads it (round 1, D6). The
  Go build stage stays on `$BUILDPLATFORM` (the
  cross-compile is native). THE CONSEQUENCE, STATED: a `RUN` on the
  non-native platform runs under emulation unless its stage is pinned to
  the build platform (Docker's multi-platform docs), so the `linux/arm64`
  leg's install runs emulated — the repository's one emulated step, four
  small packages, not a compute-heavy task — and the three docker jobs
  set the emulator up first (`docker/setup-qemu-action`, pinned to a
  commit SHA as its siblings). The three listener images keep their
  zero emulated steps.
- **UNPRIVILEGED.** `USER 65532:65532` (the server images' `nonroot` uid,
  the deployment the report runs), `HOME` on a writable path.
- **THE ENTRYPOINT AND THE DEFAULT COMMAND.** `ENTRYPOINT` the binary;
  `CMD ["--version"]`: `docker run <image>` prints the tag and exits 0
  (the image's own smoke test), a job's arguments replace the default
  (`docker run <image> upload allure-results`).
- **NO HEALTHCHECK, AND WHY.** The image binds no listener: a job image
  runs one command and exits. A probe would have nothing to dial and
  would mark a working job unhealthy; GitLab's runner and Kubernetes
  ignore the instruction anyway. The three listener images' health-check
  law is unchanged; the `Container image` letter states the exemption.
- **THE SAME THREE PATHS AS ITS SIBLINGS, THE SAME TAG POLICY.** On a
  pull request labelled `BUILD:docker` (`docker.yml`'s `pr`: build only);
  on the `main` pushes that build the `:edge` images (`:edge`, reporting
  `edge-<short sha>`); on every release tag in `release.yml`'s `docker`
  job (`vX.Y.Z-<pre>.N` alone on a prerelease; `vX.Y.Z`, `X.Y`, `latest`
  on a stable cut). The jobs' measured times are re-read; the bounds
  stay while the margin holds at or above 2x.
- **SCANNED BY THE NIGHTLY.** A fourth `trivy` matrix leg in
  `security.yml` (name `client`, file `docker/Dockerfile.client`, category
  `trivy-image-client`), report-only as its siblings' (`exit-code: 0`),
  its SARIF under its own code-scanning category, built on the runner's
  own platform (no emulator needed). Its advisory count is Debian 13's
  userland's (glibc, libcurl, perl-base beside the tools), read at each
  pin, never blocking.

### 3. The docs

- **THE DOCS PLAN, ON THE MICRO'S END STATE.** The docs micro
  `fix-micro-2026-12-18-docs` lands first and leaves, per system, ONE
  recipe — `scripts/testo.sh`, fetched by tag through a pinned tag
  variable (`TESTORAMA_TAG: "v0.1.0-alpha.2"` in GitLab, `TAG` in
  Jenkins, `@v0.1.0-alpha.2` on the GitHub Actions action) — having
  deleted the three `run` snippets and `ci.md`'s binary-download prose,
  with one why-sentence that stays ("a prerelease is never
  `releases/latest` (that redirect resolves to the latest full release
  only), so the recipe pins a tag"). This change then RESTORES a
  download recipe per system beside the script's (`run` again in
  `examples/ci/github-actions.yml`, `gitlab-ci.yml`, `Jenkinsfile`),
  reading the SAME tag variable under the name the micro gave it —
  `TESTORAMA_TAG` in GitLab, `TAG` in Jenkins, and `TESTORAMA_TAG` in the
  GitHub Actions workflow's `env` (the micro's form there was the
  action's `@<tag>` alone; this change adds the variable beside it, under
  the micro's GitLab name) — at ONE value across the page,
  `v0.1.0-alpha.3` (the micro's `v0.1.0-alpha.2` re-pinned to it: the
  first tag that carries both the archives and the script): GitHub
  Actions passes it to
  `gh release download "$TESTORAMA_TAG" --pattern 'testo-client_*_Linux_x86_64.tar.gz'`;
  GitLab and Jenkins build
  `releases/download/${TESTORAMA_TAG}/testo-client_${TESTORAMA_TAG#v}_Linux_x86_64.tar.gz`
  from it (Jenkins `${TAG}` and `${TAG#v}`); the action moves to
  `@v0.1.0-alpha.3`. No recipe resolves `releases/latest` or calls
  `gh release download` without a tag: both answer the latest STABLE
  release, which does not exist while only prereleases do (design §1);
  the micro's one why-sentence is kept verbatim. The micro's framing and
  vocabulary stay (the script recipe is "the `scripts/testo.sh` recipe",
  never "the fallback"); `examples/ci/README.md` describes the snippets
  per file again.
- **THE IMAGE RECIPE.** `ci.md` gains a GitLab job whose `image:` is
  `ghcr.io/burgdev/testorama-client:<tag>` with `entrypoint: [""]` (the
  runner passes the job's script to a shell; the image's entrypoint is
  the client — GitLab's documented override), an upload job on results an
  earlier job published; it is the example file's third snippet through
  the snippet seam. The page's "What a job needs" names the three ways to
  get the client (the archive by tag, the image, `testo.sh`).
- **THE DOWNLOAD BY TAG.** `cli.md`'s thin-client section names the five
  archives, `checksums.txt`, the download URL's shape and the image.
- **TWO CLAUSES THAT STATE THE OLD RULING.** `quick-start.md`'s and
  `self-hosting/install.md`'s release-binary notes ("binaries attach to
  the release workflow run instead" / "ship as tagged container images
  and workflow-run artifacts instead") say instead that a prerelease's
  archives sit on its GitHub prerelease, never on `latest`. BOTH PAGES
  ARE IN THIS ZONE AFTER THE MICRO LANDS (one owner at a time): the
  micro pins the quick-start's image tag first; this change edits the
  one clause on each page after that landing, never before.
- **THE MAINTAINER'S PAGES.** `just release cut`'s "Next steps" line for
  a prerelease (the `justfile`'s `release` recipe) names the prerelease
  and the images; the stable line says images; the `_release-cut`
  recipe's doc comment no longer says "prereleases get run-artifact
  binaries + the ghcr <tag> image ONLY — no GitHub Release object".
  DEVELOPMENT.md's prerelease section, its job table (the publish job's
  steps in order: notes, `before-publish`, publish, `after-publish`) and
  its `BUILD:docker` section follow
  the tree. The changelog's auto note (`changelog-prerelease.py`'s
  `note_line`) names the prerelease as the client's install path, no
  longer "artifacts on the CI run".
- **LANDING ORDER — TWO LANDINGS FIRST.** The docs micro
  `fix-micro-2026-12-18-docs` (it rewrites `ci.md`, `examples/ci/*`,
  `quick-start.md`, `install.md`) and the CI lane `add-ci-pg-s3-e2e`,
  which edits `release.yml` this train (its hunks: `go-sweep`,
  `go-heavy`, `go-server`; this change's: the header, the `ci`
  aggregator's comment, `goreleaser`, `prerelease`, `docker` — disjoint,
  one file). This change's branch takes BOTH landings before its first
  edit to `release.yml` or to the shared pages — one owner at a time
  (design §6). The docs delta re-roots at the micro's landing commit (the
  assembler's `--base-rev`), its anchors re-read then (design §4).

### 4. The alpha.3 definition of done

"Changelog entry, tag `v0.1.0-alpha.3`, images pushed
(`ghcr.io/burgdev/testorama:v0.1.0-alpha.3`), GitHub prerelease with the
client assets": the first three are the cut's; the last is FALSE on the
tree today (no job creates a release for a prerelease tag). This change is
what makes it true — it lands before the cut, and the cut's run is the
publish path's first live run.

## What does NOT change

- **THE STABLE CUT'S OBJECTS.** The GitHub Release with the folded notes,
  the `X.Y` and `latest` promotion, the docs deploy, the three images.
  The stable path gains only the two steps, the two keys and the check.
- **THE TAG GUARD** (stable `vX.Y.Z` and prerelease `vX.Y.Z-(rc|beta|alpha).N`
  alone; `v1.2.3-rc1` is still refused) and the rule that a prerelease
  deploys no docs.
- **PROMOTION TAGS.** A prerelease never takes `X.Y` or `latest`, for the
  images or the release: `releases/latest` is the stable cut's.
- **THE THREE IMAGES** (`Dockerfile`, `Dockerfile.srv`, `docker/Dockerfile.ui`):
  their Dockerfiles, their bases, their health checks, their jobs' bounds.
- **`BUILD:cli`'s PR ARTIFACTS AND COMMENT** (a different flow: snapshots
  of an unmerged head, deleted at the close).
- **`scripts/testo.sh`** (it ships in the image and the fat archive as it
  is), `cmd/testo-client`, the client's flags and exit codes.
- **NO PIXEL MOVES.** The diff under `web/src` is empty: the docs site is
  Docusaurus pages, not the SPA. The code review alone is owed (A18).

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | the publish job: `release.yml`'s `goreleaser` job carries no `if` (it runs for both shapes; `docs` keeps its stable-only `if`); the job carries `permissions.contents: write`, `fetch-depth: 0`, `persist-credentials: false`, and its steps in this order — the notes, `before-publish`, the publish, `after-publish` — with no `upload-artifact`; `.goreleaser.yml` carries `prerelease: auto`, `mode: replace`, `replace_existing_artifacts: true` | a static read in `cmd/devtool` (the `ci_fast_path_test.go` precedent) | the stable-only `if` back on the publish job; a key absent or false; an artifact upload back in the job; a step missing or out of order |
| P2 | the eleven names: at a local annotated tag (`v0.1.0-alpha.3`, never pushed) `goreleaser release --skip=publish,validate --clean` (`validate` skipped because the lane's clone carries untracked files, which 2.19 refuses; the workflow's clean checkout at the tag keeps it) writes exactly the eleven names the check expects — the client's five, the fat five, `checksums.txt` — and `checksums.txt` names the ten | the lane's run, the listing under the logs dir | a name the check expects that goreleaser does not write, or the reverse |
| P3 | the two steps against recorded answers: `before-publish` over a set holding a draft and a published release, a draft alone, a published release alone, none — deletes the draft and nothing published, exit 0 each time; `after-publish`: the complete set exits 0; one asset name dropped, the flag false, a draft beside the published release, two releases for the tag, `latest` naming the tag, an empty asset, a stale notes header — each exits 1 naming the cause; the download leg: a recorded archive unpacks a `testo-client` printing the tag | `scripts/verify-release.sh` with a stubbed `gh` and `curl` (the implementer's harness) | a mutant a step passes |
| P4 | the image runs: `docker run --rm <image> --version` prints the injected tag; `--entrypoint id … -u` prints `65532`; `--entrypoint /usr/local/bin/testo.sh <image>` prints the usage; `docker inspect` shows no `HEALTHCHECK`; the multi-arch build's log shows the tools' install as the ONLY step under emulation (the `linux/arm64` leg's `RUN`), every other step native | the lane's build of `docker/Dockerfile.client` for both platforms, the log under the logs dir | a second emulated step; root; a `HEALTHCHECK`; a missing tool |
| P5 | the Dockerfile's letter: the build stage on `$BUILDPLATFORM`; the final stage's base is `debian:13-slim` and carries `@sha256:`; exactly one `RUN` there, installing `bash`, `curl`, `zip` and `ca-certificates`; `USER` is not root; no `HEALTHCHECK`; `ENTRYPOINT` the binary, `CMD` `--version`; the labels name `testorama-client` | the same static read | each law broken |
| P6 | the three workflows: `docker.yml` names `docker/Dockerfile.client` in `pr` (push false) and in `edge` (`type=edge` on `<repo>-client`, `VERSION=edge-<sha>`), the emulator set up before the build in both; `release.yml`'s `docker` job names it with the siblings' tag policy and the emulator set up; `security.yml`'s `trivy` matrix carries the `client` leg with its category, `exit-code: 0` | the same static read | a job that skips the fourth image or the emulator; a leg missing |
| P7 | the docs, by grep: `releases/latest` occurs in no file under `examples/` and `README.md`, and under `docs-site/docs` on exactly one line — the micro's why-sentence in `ci.md`, reading "latest full release" (its P1d, kept); every `gh release download` names the tag variable; the page's tag variables carry one value, `v0.1.0-alpha.3`; the word "fallback" stays out of `ci.md` (its P1f); `examples/ci/gitlab-ci.yml` carries the image section with `entrypoint: [""]` and names `ghcr.io/burgdev/testorama-client`; `cli.md` names the five archives, `checksums.txt` and the image; `quick-start.md` and `install.md` no longer say the binaries attach to the workflow run; the `justfile`'s prerelease "Next steps" line names the prerelease and its `_release-cut` doc comment no longer says "run-artifact binaries"; `note_line` no longer says "on the CI run"; the strict docs build is green (the snippet seam resolves) | review by grep; `./devtool docs build` | any of the old words left; a second `releases/latest` line; a second tag value |
| P8 | the image uploads: from the built image, `testo-client upload -d <dir>` against a scratch server lands a finished test run (the user's exact path) | the lane's run, a scratch server on a private port | the upload failing from the image |

| # | the mutant | reds |
|---|---|---|
| M1 | `replace_existing_artifacts` off, or `mode` left at `keep-existing` | P1 |
| M2 | `prerelease: auto` becomes `false` | P1 (the key), P3's flag-false leg |
| M3 | the publish job gated on the stable shape again | P1 |
| M4 | the check's name list drops a target (the Darwin arm64 archive) | P2, P3's complete set |
| M5 | a second `RUN` in the final stage, or the install missing a package, or `USER root`, or a `HEALTHCHECK` | P4, P5 |
| M6 | `docker.yml`'s `edge` job skips the client image, or a docker job skips the emulator setup | P6 |
| M7 | `security.yml` without the `client` leg | P6 |
| M8 | a recipe back on `releases/latest`, or `gh release download` without a tag, or a second `releases/latest` line in the docs, or a second tag value on the page | P7 |
| M9 | the GitLab image recipe without `entrypoint: [""]` | P7 |
| M10 | the check ignores `latest` | P3's `latest` leg |
| M11 | `before-publish` leaves drafts alone, or `after-publish` counts published releases alone | P1 (the step's order); P3's draft legs |

## What the owner rules

- **THE REVERSAL.** The Dec 15 word ("3. No pre release") is reversed by
  the Dec 18 word as the master reads it. The owner may stop this change
  before the landing; the docs' pin-by-tag part (§3, first bullet) is
  right either way and may land alone if the rest is stopped.
- **THE IMAGE'S BASE — RULED before round 1 (the master, for the
  owner): Debian 13 slim.** The owner's standing ruling for this
  repository's server images is Debian 13; Alpine, this lane's first
  proposal,
  is set aside (a second base family, its own advisory stream). The
  ruling allows the `RUN` in the final stage; its consequence — the
  `linux/arm64` leg's install under emulation, the emulator set up in the
  three docker jobs — is named in §2 for the record. The lane measures
  the emulated install at the implementation; should its cost read too
  high at the cut, a single-arch client image is the owner's to rule,
  never the lane's.
- **THE DRAFT LEFT BY A FAILED PUBLISH — RULED (round 1, D1).** A first
  publish that fails midway, or a tag deleted and pushed again, leaves a
  DRAFT goreleaser's lookup cannot see. The job's `before-publish` step
  removes every draft carrying the tag before the publish; a published
  release is left to the publish's replace mode; `after-publish` counts
  drafts and fails on any beside the one release. Pinned by P3's draft
  legs and M11.
- **THE IMAGE'S NAME — RULED (round 1, D5): `ghcr.io/burgdev/testorama-client`.**
  The repository's naming law wins — the siblings' template (`-ui`,
  `-srv`: the image carries the product name, the binary inside it the
  thin-family prefix). The departure from the user's wording, recorded:
  the user asked for `ghcr.io/burgdev/testo-client:<tag>`; the image is
  published as `ghcr.io/burgdev/testorama-client:<tag>`, and the binary
  inside it is `testo-client`, as asked.
- **`unzip` — DROPPED (round 1, D6).** Nothing in the image reads it
  (`testo.sh` uses bash, curl-or-wget, zip, sed, find, mktemp; the client
  has Go's own `archive/zip`); every package is advisory surface on a
  scanned image.
- **THE TWO EARLIER ALPHA TAGS.** `v0.1.0-alpha.1` and `-alpha.2` get no
  release object by this change: a tag's workflow run reads the workflow
  as it stood at the tag's commit. Publishing them by hand
  (`goreleaser release` at those tags from a checkout, or
  `gh release create --prerelease`) is the owner's call, not taken here;
  the changelog's auto note is re-rendered on those sections at the next
  cut and will name a prerelease they do not have unless the owner
  publishes them.
- **STATED, FOR AWARENESS.** From this landing to the cut the public
  docs name `v0.1.0-alpha.3` before the tag exists (the docs workflow
  deploys every `main` push); the cut follows in the same train, and the
  micro's existence pin for its tag (its P1c: the tag carries the file)
  is true again at the cut.

## Queued (returned to the master, not absorbed)

- **THE SECURITY LETTER'S PRE-EXISTING DRIFT** (out of this zone): its
  scenario "Nightly finding" says "the job fails" while the workflow is
  report-only (`exit-code: '0'`, "Trivy never blocks"). This change
  modifies that requirement by one declared span (three images → four)
  and touches no other word of it; the drift is the security lane's.
- **THE DOCS MICRO'S "WHY" SENTENCE — RULED, kept for the record.** The micro's spec carries the master's wording ruling of Dec 18 ("a prerelease is never `releases/latest` … so the recipe pins a tag"), true before and after this landing; this change leaves it in place (design §4).

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/prerelease-assets-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words
(`10-deltas-build.log`, `11-deltas-check.log`); `openspec validate
add-prerelease-client-assets --strict`; `bash scripts/check-vocabulary.sh`
(and the same grep over the change's own untracked files);
`./devtool typos`; the design 400 lines or fewer. No UI review is owed
(A18: the diff under `web/src` is empty at the implementation too).
