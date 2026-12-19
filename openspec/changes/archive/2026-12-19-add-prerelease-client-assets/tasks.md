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

- [x] 1.1 `.goreleaser.yml`: `release` gains `mode: replace` and
  `replace_existing_artifacts: true` (design §2), `prerelease: auto`
  stays; the comments name the re-run (the 422 path, the notes replaced).
  Evidence: `goreleaser check` rc 0 (`/home/tobias/.tmp-ci/prerelease-assets-logs/21-goreleaser-check.log`); M1a,
  M1b, M2 red by `TestGoreleaserReleaseKeys` (`/home/tobias/.tmp-ci/prerelease-assets-logs/25-mutants-static-phaseA.log`).
- [x] 1.2 `.github/workflows/release.yml` (after the merge `aaad125b` of main `bd19241d` — #39, #40, #41 landed; no conflict; the patch `apply-release-yml.py` applied on the merged file): the `goreleaser` job loses its
  stable-only `if` and runs for both shapes (`permissions.contents:
  write`, `fetch-depth: 0`, `persist-credentials: false`), its steps in
  this order — the notes (`changelog-prerelease.py extract` on the tag's
  section), `scripts/verify-release.sh before-publish` (deletes every
  draft carrying the tag), the publish, `scripts/verify-release.sh
  after-publish` (`GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}`) — with no
  `upload-artifact`; the `prerelease` job and its 14-day artifact are
  removed; the job's summary names
  the release's URL; the header comment and the `ci` aggregator's comment
  follow (no `prerelease` job). Evidence: actionlint v1.7.12 with the
  integrations off (`-shellcheck='' -pyflakes=''`, the pinned step's
  command) rc 0 over every workflow (`/home/tobias/.tmp-ci/prerelease-assets-logs/38-actionlint.log`); zizmor no
  findings (`/home/tobias/.tmp-ci/prerelease-assets-logs/37-zizmor-final.log`); M3 red
  (`/home/tobias/.tmp-ci/prerelease-assets-logs/25-mutants-static-phaseA.log`: "the publish job carries an if").
- [x] 1.3 `scripts/verify-release.sh` (new, design §2), two steps — curl + python3 against `GITHUB_API_URL` (the ci-fast-path.sh idiom, so a loopback stub can pin it; the spec named `gh`: mechanics, A4), the listing walked page by page, a foreign-tag draft never touched, the token read on both steps:
  `before-publish` lists the releases and deletes every draft carrying
  the tag (naming each; a published release untouched; exit 0);
  `after-publish` — the shape by the
  guard's regex; the eleven expected names; the eight assertions in
  order (the first counts drafts), each failing with one `::error::`
  line naming the cause; the
  download leg with a bounded retry; exit 0 or 1. `bash -n` clean (the
  repo runs no shellcheck). Evidence: `/home/tobias/.tmp-ci/prerelease-assets-logs/22-verify-release-harness.log`.
- [x] 1.4 P1, P5, P6 in a new `cmd/devtool/release_workflow_test.go` (the release.yml halves — P1's job, P6's docker job — go green with 1.2)
  (design §5): the publish job's keys and its steps' order (notes,
  `before-publish`, publish, `after-publish`), no artifact upload; the
  Dockerfile's laws; the three workflows' fourth image.
- [x] 1.5 P2: a local annotated tag `v0.1.0-alpha.3` in the clone (never
  pushed); `goreleaser release --skip=publish,validate --clean` with the
  lane's goreleaser (`validate` skipped: the clone's untracked files read
  as a dirty state; the workflow's clean checkout keeps it);
  `ls dist/` equals the eleven names; `checksums.txt` names
  the ten; the listing under the logs dir (`20-dist-listing.log`);
  `goreleaser check` green (`21-goreleaser-check.log`); the tag deleted
  after. Done (`/home/tobias/.tmp-ci/prerelease-assets-logs/20-dist-build.log`, `20-dist-listing.log`: the eleven
  names equal, the ten checksum lines equal). The first run was UNCAPPED —
  the master's correction of Dec 18 applies to every run after it
  (`GOFLAGS=-p=4 GOMAXPROCS=4`, `--parallelism 2`, under the slot).
- [x] 1.6 P3: the two steps against recorded answers (the implementer's
  stub `gh`/`curl` on `PATH`, fixtures under `scripts/testdata/`):
  `before-publish` over a draft and a published release, a draft alone, a
  published release alone, none — the draft deleted and nothing
  published, exit 0 each; `after-publish`: the complete
  set exits 0; a dropped name, the flag false, a draft beside the
  published release, two releases, `latest`
  naming the tag, an empty asset, a stale header — each exits 1 naming
  the cause; the download leg on a recorded archive of a binary built from
  the tree prints the tag (`/home/tobias/.tmp-ci/prerelease-assets-logs/22-verify-release-harness.log`: 22 legs
  green — 8 before-publish incl. the foreign-tag draft, the two-page
  listing and the missing token; 13 after-publish incl. the dropped name,
  the false flag, the draft beside, the double release, `latest`, the
  empty asset, the stale header, the short checksums, the release on page
  two, the stable shape, the 404 download, the wrong printed version; the
  download request carries no token, every API request does). The
  download leg's recorded archive is a stub `testo-client` printing the
  tag; the real archive's leg is read at P2's `dist/` listing.
- [x] 1.7 The mutants, each alone, each red line recorded, reverted: M1
  (`replace_existing_artifacts` off; `mode` at `keep-existing`), M2
  (`prerelease: false`), M3 (the stable-only `if` back), M4 (the name
  list without the Darwin arm64 archive), M10 (the check ignores
  `latest`), M11 (`before-publish` leaves drafts alone;
  `after-publish` counts published releases alone). M4, M10, M11a, M11b
  red on their legs and reverted byte for byte (`/home/tobias/.tmp-ci/prerelease-assets-logs/23-mutants-script.log`);
  M1, M2 red (`25-mutants-static-phaseA.log`); M3 red after 1.2 (the same
  log). Every mutant reverted byte for byte, its hash read against the
  pre-mutant copy.

## 2. The client image

- [x] 2.1 `docker/Dockerfile.client` (new, design §3) — the digest
  `debian:13-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0`
  (`/home/tobias/.tmp-ci/prerelease-assets-logs/33-debian-13-slim-digest.log`: the index's eight platforms
  include linux/arm64/v8); two optional build args, `GOFLAGS` and
  `GOMAXPROCS`, let a lane's LOCAL build cap the compile inside the stage
  (CI leaves them unset): the `build` stage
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
- [x] 2.2 `.github/workflows/docker.yml` `pr` builds the client image
  (push false, `VERSION=pr-<sha>`) beside the three; `edge` pushes
  `<repo>-client:edge` with `VERSION=edge-<sha>`; both set the emulator
  up before the build (`docker/setup-qemu-action`, pinned to a commit
  SHA as its siblings — the arm64 leg's install is the one emulated
  step); the comments follow (the buildx step's "no QEMU needed" names
  the three listener images alone). M6a, M6b red
  (`/home/tobias/.tmp-ci/prerelease-assets-logs/25-mutants-static-phaseA.log`); zizmor: no findings
  (`/home/tobias/.tmp-ci/prerelease-assets-logs/37-zizmor-docker-security.log`).
- [x] 2.3 `.github/workflows/release.yml`'s `docker` job (in `apply-release-yml.py`, applied after the merge; `TestReleaseWorkflowDockerJobBuildsTheClientImage` green): the client
  image beside the three, the same tag policy (the raw tag; `X.Y` and
  `latest` on stable), `VERSION=${{ github.ref_name }}`, the emulator set
  up before the build.
- [x] 2.4 `.github/workflows/security.yml` the `trivy` matrix's
  `client` leg (`docker/Dockerfile.client`, `testorama-client:scan`,
  `trivy-image-client`), `exit-code: '0'`; the header comment says four.
  M7 red (`/home/tobias/.tmp-ci/prerelease-assets-logs/25-mutants-static-phaseA.log`).
- [x] 2.5 P4 and P8: `docker buildx build --platform linux/amd64,linux/arm64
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
  Done, one platform at a time, alone, under the slot, the inner compile
  capped (`/home/tobias/.tmp-ci/prerelease-assets-logs/30-client-image-build.log`,
  `30-client-image-arm64-steps.log`, `31-client-image-run.log`,
  `32-client-image-upload.log`): amd64 57s (the apt-get step 26.6s
  native); arm64 3m02s — the Go cross-compile 29.2s native, the
  apt-get install 173.7s UNDER EMULATION; both images: uid 65532,
  `HOME=/tmp`, `--version` prints the tag, the tools and the CA bundle
  present, no `HEALTHCHECK`; from the image, `upload` minted the project
  `image-p8` and finished `image#1` (passed=2 total=2) on a scratch
  server at 127.0.0.1:39173, stopped by its recorded pid (exe-checked).
  The emulator was registered on this host for the leg
  (`/home/tobias/.tmp-ci/prerelease-assets-logs/34-qemu-install.log`: `tonistiigi/binfmt --install arm64`, what
  setup-qemu-action does on a runner) — uninstalled at the end
  (`/home/tobias/.tmp-ci/prerelease-assets-logs/50-cleanup.log`). THE MASTER's RULING (Dec 18, phase B): the
  multi-architecture client image stands — 174 s in a job with a wide
  margin (~20m against 45m on the PR check, ~24m against 50m on the
  edge and release jobs); recorded, nothing decided by the lane.
- [x] 2.6 The mutants, each alone, each red line recorded, reverted: M5
  (a second `RUN` in the final stage; the install without `zip`; `USER
  root`; a `HEALTHCHECK`), M6 (`edge` without the client image; a docker
  job without the emulator setup), M7 (the matrix without the leg) — all
  red (`/home/tobias/.tmp-ci/prerelease-assets-logs/25-mutants-static-phaseA.log`; M5b needed its pin corrected
  to read the RUN's own words: the first form passed the mutant).

## 3. The docs and the maintainer's pages

- [x] 3.1 AFTER THE MICRO LANDS (its `scripts/testo.sh` recipe per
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
  snippets per file again. As the micro LANDED: one snippet `upload` per
  file, the variable `TESTORAMA_TAG` in GitLab AND Jenkins (its spec had
  said `env.TAG`; its lane chose the one name), the action `@v0.1.0-alpha.2`.
  This change re-pins every `TESTORAMA_TAG` to `v0.1.0-alpha.3`, adds the
  `run` job beside the micro's in each file (one valid document per
  file: GitLab `test`/`test-client`/`upload-results`; GitHub Actions
  `test`/`test-client`; Jenkins a `run` fragment of the two stages that
  replace the pipeline's), and the GitLab `image` job. The GitHub Actions
  `TESTORAMA_TAG` rides the workflow's `env` (the micro had no variable
  there: its tag rode the action's ref, re-pinned to the same value).
- [x] 3.2 `docs-site/docs/send-results/ci.md`: "what a job needs" names
  the three ways to get the client (the archive by tag, the image,
  `scripts/testo.sh`) and the prerelease truth (a GitHub prerelease,
  never `latest`); the download and image recipes are embedded through
  the snippet seam with their when-to-use; the micro's why-sentence
  stays verbatim (its one `releases/latest` line), its framing stays (no
  "fallback" returns) (design §4). The page's tail from "The test run
  ref" on is byte-identical to the micro's; the one retyped word
  ("Buildkite") was caught and restored before the build
  (`/home/tobias/.tmp-ci/prerelease-assets-logs/40-docs-greps.log`).
- [x] 3.3 `docs-site/docs/send-results/cli.md`: the thin-client bullet
  names the five archives, `checksums.txt`, the URL's shape and the image.
- [x] 3.4 `docs-site/docs/quick-start.md` and
  `docs-site/docs/self-hosting/install.md` — IN THIS ZONE AFTER THE DOCS
  MICRO LANDS (one owner at a time): the release-binary clause says a
  prerelease's archives sit on its GitHub prerelease (marked
  pre-release, never `latest`); nothing else on either page moves.
- [x] 3.5 `justfile`'s `release` recipe the two "3. CI:" echo lines
  (design §4), and the `_release-cut` recipe's doc comment's last sentence says the prerelease publishes its GitHub prerelease beside the ghcr `<tag>` images. `scripts/changelog-prerelease.py`'s `note_line`: the new
  text. `DEVELOPMENT.md`: the prerelease section (the table, the
  reversal paragraph dated, the note quote), the job table (the publish
  job's steps in order: notes, `before-publish`, publish,
  `after-publish`),
  `BUILD:docker`'s fourth Dockerfile (the Debian 13 line in the digest list
  and the re-pin procedure; the health-check paragraph names the three
  listener images). Done (the docs half of 3.5 — the pages — is 3.1 to
  3.4).
- [x] 3.6 P7: the greps — `releases/latest` in no file under `examples/`
  and `README.md`, and under `docs-site/docs` on exactly one line, the
  micro's why-sentence in `ci.md` reading "latest full release"; no
  "fallback" in `ci.md`; every `gh release download` names the tag
  variable; one tag value across the page; `entrypoint: [""]` and
  `ghcr.io/burgdev/testorama-client` in the GitLab example; the five
  names in `cli.md`;
  the old clauses gone; the `justfile`'s line and the release recipe's
  doc comment (`run-artifact binaries` gone); `note_line` — under
  `/home/tobias/.tmp-ci/prerelease-assets-logs/40-docs-greps.log` (every line as wanted: zero `releases/latest`
  under `examples/` and `README.md`, exactly one docs line reading
  "latest full release", no "fallback" in `ci.md`, the one `gh release
  download` command carrying `$TESTORAMA_TAG`, one tag value, the image
  name and the entrypoint, the five archive names, the old clauses gone,
  the seven snippet sections present); the strict docs build green
  (`/home/tobias/.tmp-ci/prerelease-assets-logs/42-docs-build.log`: Docusaurus built in 3m25s, every seam
  resolved, the explorer assets checked).
- [x] 3.7 The mutants M8 (a recipe back on `releases/latest`; a second
  `releases/latest` line in the docs; a second tag value) and M9 (the
  image recipe without `entrypoint: [""]`), each red by the grep,
  reverted byte for byte (`/home/tobias/.tmp-ci/prerelease-assets-logs/41-mutants-docs.log`: M8a the examples
  scan reads 1, M8b the docs scan reads 2, M8c two tag values, M9 the
  entrypoint scan reads 0; the control green before and after). A first
  attempt ran without `TMPDIR` exported and stacked the four mutants;
  reverted by each inverse, then redone — recorded for the review.

## 4. The landing line

- [x] 4.1 The landing's title is the changelog line (no tag, imperative,  
  MASTER, Dec 19: done, merged as PR #42 (05a579e8): the title is the changelog line.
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
- [x] 5.6 At the implementation pass: the focused cell
  `release_workflow_test.go` (`./devtool test 'ReleaseWorkflow'
  'cmd/devtool'`); `scripts/verify-release.sh`'s harness by hand; the
  image builds and runs by hand under the compile slot as the docker
  recipes do; the strict docs build (`./devtool docs build`); `dev lint`
  ONCE at the end.
