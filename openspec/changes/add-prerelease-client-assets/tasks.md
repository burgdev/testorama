# Tasks: add-prerelease-client-assets

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `2095ffa2`); TWO LANDINGS COME FIRST (round 1, D2 and D4;
hard rule 3, one owner at a time): the docs micro
`fix-micro-2026-12-18-docs` (`ci.md`, `examples/ci/*`, `quick-start.md`,
`install.md`) and the CI lane `add-ci-pg-s3-e2e` (its `release.yml`
hunks: `go-sweep`, `go-heavy`, `go-server`; this change's are disjoint:
the header, the `ci` aggregator's comment, `goreleaser`, `prerelease`,
`docker`) — the branch takes both before its first edit to
`release.yml` or to the shared pages; the worktree READ-ONLY (`git --no-optional-locks`); logs under
`~/.tmp-ci/prerelease-assets-logs/`; `TMPDIR=~/.tmp-ci`; every Go test
through `./devtool test '<Focus>' '<pkg>'` under `scripts/compile-slot.sh`;
`dev lint` ONCE, at the very end; private ports, never 8670 or 8694; every
server started in the background, its pid recorded, stopped at the end; no
test tag is ever pushed. A4: the specs state what a test pins and which
mutants red; the mechanics are the implementer's. The user's item 5 is in
the proposal, verbatim. The design is `design.md` (seven sections).

## 1. The GitHub prerelease per tag

- [ ] 1.1 `.goreleaser.yml`: `release` gains `mode: replace` and
  `replace_existing_artifacts: true` (design §2), `prerelease: auto`
  stays; the comments name the re-run (the 422 path, the notes replaced).
- [ ] 1.2 `.github/workflows/release.yml`: the `goreleaser` job loses its
  stable-only `if` and runs for both shapes (`permissions.contents:
  write`, `fetch-depth: 0`, `persist-credentials: false`), its steps in
  this order — the notes (`changelog-prerelease.py extract` on the tag's
  section), `scripts/verify-release.sh before-publish` (deletes every
  draft carrying the tag), the publish, `scripts/verify-release.sh
  after-publish` (`GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}`) — with no
  `upload-artifact`; the `prerelease` job and its 14-day artifact are
  removed; the job's summary names
  the release's URL; the header comment and the `ci` aggregator's comment
  follow (no `prerelease` job).
- [ ] 1.3 `scripts/verify-release.sh` (new, design §2), two steps:
  `before-publish` lists the releases and deletes every draft carrying
  the tag (naming each; a published release untouched; exit 0);
  `after-publish` — the shape by the
  guard's regex; the eleven expected names; the eight assertions in
  order (the first counts drafts), each failing with one `::error::`
  line naming the cause; the
  download leg with a bounded retry; exit 0 or 1. `shellcheck`-clean
  under the lint the repo runs on scripts.
- [ ] 1.4 P1, P5, P6 in a new `cmd/devtool/release_workflow_test.go`
  (design §5): the publish job's keys and its steps' order (notes,
  `before-publish`, publish, `after-publish`), no artifact upload; the
  Dockerfile's laws; the three workflows' fourth image.
- [ ] 1.5 P2: a local annotated tag `v0.1.0-alpha.3` in the clone (never
  pushed); `goreleaser release --skip=publish,validate --clean` with the
  lane's goreleaser (`validate` skipped: the clone's untracked files read
  as a dirty state; the workflow's clean checkout keeps it);
  `ls dist/` equals the eleven names; `checksums.txt` names
  the ten; the listing under the logs dir (`20-dist-listing.log`);
  `goreleaser check` green (`21-goreleaser-check.log`); the tag deleted
  after.
- [ ] 1.6 P3: the two steps against recorded answers (the implementer's
  stub `gh`/`curl` on `PATH`, fixtures under `scripts/testdata/`):
  `before-publish` over a draft and a published release, a draft alone, a
  published release alone, none — the draft deleted and nothing
  published, exit 0 each; `after-publish`: the complete
  set exits 0; a dropped name, the flag false, a draft beside the
  published release, two releases, `latest`
  naming the tag, an empty asset, a stale header — each exits 1 naming
  the cause; the download leg on a recorded archive of a binary built from
  the tree prints the tag (`22-verify-release-harness.log`).
- [ ] 1.7 The mutants, each alone, each red line recorded, reverted: M1
  (`replace_existing_artifacts` off; `mode` at `keep-existing`), M2
  (`prerelease: false`), M3 (the stable-only `if` back), M4 (the name
  list without the Darwin arm64 archive), M10 (the check ignores
  `latest`), M11 (`before-publish` leaves drafts alone;
  `after-publish` counts published releases alone).

## 2. The client image

- [ ] 2.1 `docker/Dockerfile.client` (new, design §3): the `build` stage
  on `$BUILDPLATFORM` (`golang:1.27-alpine`, `ARG TARGETARCH`, `-tags
  nostyle`, the `VERSION` ldflags as `Dockerfile.srv`'s); the final stage
  `FROM debian:13-slim@sha256:<the multi-arch index digest>` (the
  owner's standing base; the digest in the handoff) with ONE `RUN`:
  `apt-get update`, `apt-get install --no-install-recommends bash curl
  zip ca-certificates`, the lists removed; then
  `COPY --from=build` the binary to `/usr/local/bin/testo-client`,
  `scripts/testo.sh` to `/usr/local/bin/testo.sh` (`--chmod=0755`),
  `ENV HOME=/tmp`, `USER 65532:65532`, `ENTRYPOINT` the binary, `CMD
  ["--version"]`, no second `RUN`, no `HEALTHCHECK`; the labels as the
  siblings' (`org.opencontainers.image.*`, the version; the title
  `testorama-client`, the naming law).
  `docker/Dockerfile.client.dockerignore` optional.
- [ ] 2.2 `.github/workflows/docker.yml`: `pr` builds the client image
  (push false, `VERSION=pr-<sha>`) beside the three; `edge` pushes
  `<repo>-client:edge` with `VERSION=edge-<sha>`; both set the emulator
  up before the build (`docker/setup-qemu-action`, pinned to a commit
  SHA as its siblings — the arm64 leg's install is the one emulated
  step); the comments follow (the buildx step's "no QEMU needed" names
  the three listener images alone).
- [ ] 2.3 `.github/workflows/release.yml`'s `docker` job: the client
  image beside the three, the same tag policy (the raw tag; `X.Y` and
  `latest` on stable), `VERSION=${{ github.ref_name }}`, the emulator set
  up before the build.
- [ ] 2.4 `.github/workflows/security.yml`: the `trivy` matrix's
  `client` leg (`docker/Dockerfile.client`, `testorama-client:scan`,
  `trivy-image-client`), `exit-code: '0'`; the header comment says four.
- [ ] 2.5 P4 and P8: `docker buildx build --platform linux/amd64,linux/arm64
  --progress=plain` with the emulator registered (the log shows the
  arm64 install as the ONLY emulated step, its wall time recorded;
  `30-client-image-build.log`); `--version`, `id -u`, `testo.sh`'s usage,
  `curl --version`, `zip -v`, `docker inspect` (no
  `HEALTHCHECK`) on the amd64 image (`31-client-image-run.log`); from the
  image, `testo-client upload -d <dir>` against a scratch server on a
  private port lands a finished test run (`32-client-image-upload.log`).
  The docker jobs' measured times re-read from the lane's build with the
  emulator and the fourth build; the bounds stay or are re-derived by the
  same rule (the handoff says which, with the emulated install's time).
- [ ] 2.6 The mutants, each alone, each red line recorded, reverted: M5
  (a second `RUN` in the final stage; the install without `zip`; `USER
  root`; a `HEALTHCHECK`), M6 (`edge` without the client image; a docker
  job without the emulator setup), M7 (the matrix without the leg).

## 3. The docs and the maintainer's pages

- [ ] 3.1 AFTER THE MICRO LANDS (its `scripts/testo.sh` recipe per
  system stays; its marker names are read at the landing):
  `examples/ci/github-actions.yml`, `gitlab-ci.yml`, `Jenkinsfile` each
  REGAIN a `run` snippet — the download by tag — reading the micro's tag
  variable under its name: GitLab `TESTORAMA_TAG` (`"v0.1.0-alpha.3"`,
  re-pinned from `v0.1.0-alpha.2` in the script recipe too), Jenkins
  `TAG` (`'v0.1.0-alpha.3'`), GitHub Actions `TESTORAMA_TAG` in the
  workflow's `env` (the one addition; the action moves to
  `@v0.1.0-alpha.3`) — never resolving `releases/latest`, never calling
  `gh release download` without a tag; one value across the page;
  `examples/ci/gitlab-ci.yml` gains the `image` snippet
  (the `.post` upload job on `ghcr.io/burgdev/testorama-client:v0.1.0-alpha.3`
  with `entrypoint: [""]`); `examples/ci/README.md` describes the
  snippets per file again.
- [ ] 3.2 `docs-site/docs/send-results/ci.md`: "what a job needs" names
  the three ways to get the client (the archive by tag, the image,
  `scripts/testo.sh`) and the prerelease truth (a GitHub prerelease,
  never `latest`); the download and image recipes are embedded through
  the snippet seam with their when-to-use; the micro's why-sentence
  stays verbatim (its one `releases/latest` line), its framing stays (no
  "fallback" returns) (design §4).
- [ ] 3.3 `docs-site/docs/send-results/cli.md`: the thin-client bullet
  names the five archives, `checksums.txt`, the URL's shape and the image.
- [ ] 3.4 `docs-site/docs/quick-start.md` and
  `docs-site/docs/self-hosting/install.md` — IN THIS ZONE AFTER THE DOCS
  MICRO LANDS (one owner at a time): the release-binary clause says a
  prerelease's archives sit on its GitHub prerelease (marked
  pre-release, never `latest`); nothing else on either page moves.
- [ ] 3.5 `justfile`'s `release` recipe: the two "3. CI:" echo lines
  (design §4), and the `_release-cut` recipe's doc comment's last sentence says the prerelease publishes its GitHub prerelease beside the ghcr `<tag>` images. `scripts/changelog-prerelease.py`'s `note_line`: the new
  text. `DEVELOPMENT.md`: the prerelease section (the table, the
  reversal paragraph dated, the note quote), the job table (the publish
  job's steps in order: notes, `before-publish`, publish,
  `after-publish`),
  `BUILD:docker`'s fourth Dockerfile (the Debian 13 line in the digest list
  and the re-pin procedure; the health-check paragraph names the three
  listener images).
- [ ] 3.6 P7: the greps — `releases/latest` in no file under `examples/`
  and `README.md`, and under `docs-site/docs` on exactly one line, the
  micro's why-sentence in `ci.md` reading "latest full release"; no
  "fallback" in `ci.md`; every `gh release download` names the tag
  variable; one tag value across the page; `entrypoint: [""]` and
  `ghcr.io/burgdev/testorama-client` in the GitLab example; the five
  names in `cli.md`;
  the old clauses gone; the `justfile`'s line and the release recipe's
  doc comment (`run-artifact binaries` gone); `note_line` — under
  `40-docs-greps.log`; the strict docs build green (`41-docs-build.log`).
- [ ] 3.7 The mutants M8 (a recipe back on `releases/latest`; a second
  `releases/latest` line in the docs; a second tag value) and M9 (the
  image recipe without `entrypoint: [""]`), each red by the grep,
  reverted.

## 4. The landing line

- [ ] 4.1 The landing's title is the changelog line (no tag, imperative,
  pasteable verbatim): **Publish a GitHub prerelease with the client
  assets and a client image for every prerelease tag, and pin the docs'
  recipes by tag**.

## 5. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 5.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL replaced words (declared): 19`, `TOTAL lost words: 0`
  (`10-deltas-build.log`, `11-deltas-check.log`).
- [x] 5.2 `openspec validate add-prerelease-client-assets --strict`
  (`gate-validate.log`).
- [x] 5.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`) and the
  same grep over the change's own files, untracked until the landing
  (`gate-vocab-own-files.log`).
- [x] 5.4 `./devtool typos` (`gate-typos.log`).
- [x] 5.5 The design at 400 lines or fewer; no line-number citation in
  the change's files.
- [ ] 5.6 At the implementation pass: the focused cell
  `release_workflow_test.go` (`./devtool test 'ReleaseWorkflow'
  'cmd/devtool'`); `scripts/verify-release.sh`'s harness by hand; the
  image builds and runs by hand under the compile slot as the docker
  recipes do; the strict docs build (`./devtool docs build`); `dev lint`
  ONCE at the end.
