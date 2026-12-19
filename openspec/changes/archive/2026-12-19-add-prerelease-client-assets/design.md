# Design: add-prerelease-client-assets

One change, three parts, one zone map (§6). Every fact below was read on
`main` at `2095ffa2`; the assembler and its logs are under
`/home/tobias/.tmp-ci/prerelease-assets-logs/`.

## 1. The facts, as the tree holds them

- **Two shapes, one gate.** `release.yml`'s `tag-guard` accepts stable
  `vX.Y.Z` and prerelease `vX.Y.Z-(rc|beta|alpha).N` and exports `shape`;
  the sharded `ci` aggregator re-exports it. `goreleaser` (stable only:
  `if: needs.ci.outputs.shape == 'stable'`, `permissions.contents: write`,
  `fetch-depth: 0`, `persist-credentials: false`) extracts the folded
  section with `changelog-prerelease.py extract --version
  "${GITHUB_REF_NAME#v}"` and runs `goreleaser release --clean
  --release-notes release-notes.md`. `prerelease` (`contents: read`) runs
  `goreleaser build --clean`, stages the binaries under `dist-cli/`, writes
  `checksums.txt`, uploads it as `testorama-<ref>` for 14 days and echoes
  `gh run download`. `docker` pushes three images (the promotion tags
  gated on `PROMOTE`, stable only; `timeout-minutes: 50`); `docs` is
  stable only.
- **The archives' names.** `.goreleaser.yml` builds `testorama` and
  `testo-client` for linux/darwin × amd64/arm64 and windows/amd64 (five
  targets each; `project_name: testorama`). The `testo-client` archive's
  `name_template` is `testo-client_{{ .Version }}_{{ title .Os }}_<x86_64
  or arch>` (`.tar.gz`, `.zip` on windows): `.Version` is the tag without
  its `v` (the ldflags re-add it), `title` gives `Linux`, `Darwin`,
  `Windows`. So for `v0.1.0-alpha.3`:
  `testo-client_0.1.0-alpha.3_Linux_x86_64.tar.gz`,
  `…_Linux_arm64.tar.gz`, `…_Darwin_x86_64.tar.gz`,
  `…_Darwin_arm64.tar.gz`, `…_Windows_x86_64.zip`; the `testorama_` five
  by the same shape (that archive carries `scripts/testo.sh`); and
  `checksum`'s `checksums.txt` over the ten. The report's `testo-client_*`
  is this family.
- **goreleaser 2.19** (`GORELEASER_VERSION`), read in its docs and, for
  the draft, in its source by round 1: `release.prerelease: auto` "will
  mark the release as not ready for production in case there is an
  indicator for this in the tag e.g. v1.0.0-rc1" — the key is already in
  the file. `release.mode` governs the NOTES when the release already
  exists (`keep-existing` the default, `append`, `prepend`, `replace`).
  `release.replace_existing_artifacts` deletes and retries an asset whose
  upload "fails because it already exists … a 422 on GitHub" — without
  it a re-run stops on that 422. All GitHub releases "start as drafts
  while artifacts are uploaded" (created `Draft: true`, undrafted only
  after every upload), and the lookup for an existing one,
  `GetReleaseByTag` ("Get a published release with the specified tag"),
  never answers a draft; `use_existing_draft` searches drafts by NAME
  alone and would miss the published case.
- **GitHub's model.** One release per tag (a second is `already_exists`).
  `releases/download/<tag>/<asset>` serves any release's asset,
  prereleases included. `/releases/latest` answers the newest
  non-prerelease, non-draft release — a prerelease never becomes it,
  whatever goreleaser's `make_latest` says. `gh release download` with no
  tag "skips pre-releases" too (cli/cli discussion 5131): the GitHub
  Actions recipe is as broken as the GitLab one while only prereleases
  exist.
- **The changelog's note.** `changelog-prerelease.py`'s `note_line` writes
  "> Pre-release ({channel}) — not the stable cut; artifacts on the CI run,
  image tagged v{version}"; `ensure_note` re-notes every kept section of
  the target version at EVERY cut (cliff re-renders without notes), so the
  alpha.1 and alpha.2 sections take the current text at the alpha.3 cut.
  `extract` prints a prerelease section as it prints a stable one.
- **The image law** (`ci-release` `Container image`; DEVELOPMENT.md's
  `BUILD:docker`): every build stage pins `FROM --platform=$BUILDPLATFORM`
  (`golang:1.27-alpine`, `ARG TARGETARCH`, `GOARCH=${TARGETARCH:-amd64}`);
  every final stage is a base by multi-arch index digest with zero `RUN`
  (base pull, `COPY`, metadata), a non-root `USER` and a `HEALTHCHECK` —
  the two server images on distroless `static-debian13`, the UI image on
  `nginxinc/nginx-unprivileged:1.31-alpine` (the tree's one Alpine base,
  its advisories the owner's desk holds); the
  jobs' bounds are measured time × a named margin (`45m` on `docker.yml`
  `pr`, `50m` on its `edge` and `release.yml`'s `docker`). No job sets an
  emulator up (the buildx step's comment: "no QEMU needed"). Dependabot's
  docker ecosystem watches `/` and `/docker`; the re-pin procedure is
  DEVELOPMENT.md's.
- **A `RUN` on the non-native platform** (Docker's multi-platform docs,
  read): three strategies — emulation (QEMU: "requires no changes to your
  Dockerfile, and BuildKit automatically detects the architectures that
  are available for emulation"; it "can be much slower than native
  builds, especially for compute-heavy tasks"), native nodes, or
  cross-compilation with the stage pinned `--platform=$BUILDPLATFORM` "to
  prevent emulation from kicking in"; on GitHub's runners the emulator is
  `docker/setup-qemu-action` ("registers QEMU emulators with `binfmt_misc`").
- **The three paths.** `docker.yml`: `pr` (the `BUILD:docker` label, push
  false, `VERSION=pr-<sha>`), `edge-gate` (the merged PR's label), `edge`
  (`type=edge`, `VERSION=edge-<sha>`); `release.yml`'s `docker`: the raw
  tag, `X.Y` and `latest` on stable; `security.yml`'s `trivy`: one matrix
  leg per image (`server`, `srv`, `ui`), `exit-code: '0'`, the SARIF under
  a category per leg.
- **What `testo.sh` needs.** bash (a bash shebang, arrays, `local`, a
  `RETURN` trap), `curl` or `wget`, `zip`, and `sed`, `find`, `mktemp`.
  `testo-client --version` prints `version.String()` — the injected value.
  The client's config lookup reads `$XDG_CONFIG_HOME` or `$HOME/.config`
  and falls through to the environment when nothing is there; a numeric
  user has no `HOME` unless the image sets it.
- **GitLab's runner** (docs.gitlab.com, read): a job image must provide
  `sh` or `bash` and `grep`; "the Docker executor doesn't override the
  `ENTRYPOINT`" and passes the script to a shell, so an image whose
  entrypoint is a program is overridden with `image: entrypoint: [""]`;
  "To specify a different, non-root user to run the job, use the `USER`
  directive in the Dockerfile".
- **The docs today, and the micro's end state.** Today the three `run`
  snippets resolve the client through `gh release download` with no tag or
  through `releases/latest`; `ci.md`'s "What a job needs",
  `quick-start.md`'s and `self-hosting/install.md`'s release-binary notes
  say prereleases "attach binaries to their release workflow run rather
  than a GitHub Release object". The docs micro `fix-micro-2026-12-18-docs`
  (its spec, read at `2095ffa2`) lands first and leaves ONE recipe per
  system — `scripts/testo.sh`, fetched by tag through a pinned variable
  (`TESTORAMA_TAG: "v0.1.0-alpha.2"` in GitLab, `TAG` in Jenkins, the
  action at `@v0.1.0-alpha.2`) — having deleted the three `run` snippets
  and the binary-download prose, with one why-sentence ("a prerelease is
  never `releases/latest` (that redirect resolves to the latest full
  release only), so the recipe pins a tag") as the page's ONE
  `releases/latest` line (its P1d) and no "fallback" in it (its P1f);
  this change is named there as the one that "restores a download recipe
  when the assets exist". The `justfile`'s `release` recipe echoes
  "binaries on the run + ghcr image … (no GitHub Release, no X.Y/latest
  promotion)" for a prerelease, and the release recipe's doc comment (§6)
  says the same. No Go test reads `release.yml`, `docker.yml` or
  `security.yml` (`cmd/devtool/ci_fast_path_test.go` reads `ci.yaml`: the
  precedent).

## 2. The release object

ONE JOB FOR BOTH SHAPES. The tag-guard already split the shapes and
goreleaser's `prerelease: auto` reads the tag; two jobs would carry the
notes step and the publish twice and drift. `goreleaser` loses its `if`;
`prerelease` goes; DEVELOPMENT.md's job table follows (one row, both
columns). The notes are the tag's own section, stable or prerelease.
THE DRAFT, RULED (round 1, D1). A first publish that fails mid-upload —
the likeliest reason to re-run — leaves a DRAFT the publish's lookup
cannot see, and the re-run would create a second release beside it; so
does a tag deleted and pushed again (its published release turns back
into a draft). THE LAW: before the publish, the job runs the check's
`before-publish` step — it lists the releases (the list endpoint answers
drafts to a token with `contents: write`), deletes every DRAFT carrying
the tag, names what it removed, and leaves a PUBLISHED release to the
publish's replace mode. After the publish, `after-publish` counts every
release carrying the tag, drafts included: exactly one, not a draft.
THE KEYS: `mode: replace` (a re-run's notes win — the same bytes from the
same tag, so the release is never left with a first run's partial body)
and `replace_existing_artifacts: true` (the 422 path). The stable path
takes the same step and keys: a re-run of a stable cut had the same draft
and the same 422 to fear.

THE ARTIFACT GOES. It was the expiring stand-in; with the release durable
it is a second copy a reader could find after the assets moved on. The
echo of `gh run download` goes with it; the job's summary names the
release's URL instead. THE TOKEN: `secrets.GITHUB_TOKEN`,
`permissions.contents: write` on the job alone (create, update, upload);
the workflow's top level stays `contents: read`. Nothing else: no PAT, no
`packages:` on this job (the images are `docker`'s).

THE CHECK (`scripts/verify-release.sh`; bash with `gh api` and `gh
release`, the `ci-fast-path.sh` precedent), in two steps. Inputs:
`GITHUB_REPOSITORY`, `GITHUB_REF_NAME`, `GH_TOKEN`; the tag's shape from
the guard's regex; `<version>` = the tag without `v`. `before-publish`:
list the releases, delete every draft carrying the tag (naming each),
exit 0; a published release is left alone. `after-publish`: the eleven
expected names; then, each failing with one `::error::` line naming the
cause — (1) every release carrying the tag, drafts included: exactly one,
and not a draft (an empty list: nothing was published; two: a duplicate
or a stale draft); (2) the asset names as a set equal to the expected;
(3) every asset's size above zero; (4) `checksums.txt`'s ten lines name
the ten archives; (5) `prerelease` equals the shape's verdict; (6) the
body's first line is the section's header (`## [<version>]`); (7) for a
prerelease, `/releases/latest` answers 404 or another tag; (8) the
download leg: `curl -fsSL` the public URL of the Linux amd64 client
archive with no token — a bounded retry, the asset CDN's listing lags an
upload by seconds — unpack `testo-client`, run it, compare the printed
version with the tag. Exit 0 when every one holds. The harness for P3: a
stub `gh` and `curl` first on `PATH` reading recorded answers (the
implementer's fixtures: `before-publish` over a draft and a published
release, a draft alone, a published release alone, none; `after-publish`'s
sets); the download leg's recorded archive is a real `tar.gz` of a binary
built from the tree at the local tag.

THE FIRST LIVE RUN IS THE CUT. Before it the lane proves the shape
statically (P1), the names locally (P2: a local annotated tag, `goreleaser
release --skip=publish,validate --clean` — `validate` skipped because the
lane's clone carries untracked files, which 2.19 refuses as a dirty state;
the workflow's clean checkout at the tag keeps the validation — the
`dist/` listing), the two steps against recorded answers (P3) and
`goreleaser check`. No test tag is pushed.

## 3. The client image

THE BASE — THE OWNER'S RULING. `testo.sh` is bash and GitLab requires `sh`
or `bash` in a job image; no distroless image carries bash (`static` has
no shell, `debug` adds busybox's `sh` and is no production base). The
owner's standing ruling for this repository's server images is Debian 13
(the server images' distroless line); so the image is built `FROM
debian:13-slim`, pinned by its multi-arch index digest wherever the
Dockerfile names it (the lane records the digest in its handoff).
Dependabot's `/docker` entry already watches the directory; the re-pin
procedure names the file from this change on. Alpine, the lane's first
proposal, is set aside by the ruling: a second base family with its own
advisory stream. Debian serves every requirement of the recipe: `sh`
(dash) and `bash`, `grep`, `sed`, `find`, `mktemp` are in the slim image;
`curl`, `zip` and `ca-certificates` are apt's.

THE NAME — THE OWNER'S RULING (round 1, D5). `ghcr.io/burgdev/testorama-client`:
the repository's naming law, the siblings' template (`${{ env.REGISTRY
}}/${{ github.repository }}-ui`, `-srv`; `Dockerfile.srv`'s header: "the
IMAGE carries the product name, the BINARY the thin-family prefix"). The
user's wording (`ghcr.io/burgdev/testo-client`) is departed from in the
image's name alone; the binary inside is `testo-client`, as asked (the
proposal records the departure). The nightly's local scan tag follows:
`testorama-client:scan`.

THE TOOLS, IN THE FINAL STAGE. One `RUN`: `apt-get update`, `apt-get
install --no-install-recommends bash curl zip ca-certificates`, the lists
removed — the ruling's allowance (`RUN` in the final stage).
`ca-certificates` is listed though the ruling names three tools: the
static binary reads `/etc/ssl/certs/ca-certificates.crt` for an `https`
upload, and the package is the one that writes it. `unzip`, in round 1's
draft, is dropped (D6): nothing in the image reads it — `testo.sh` uses
bash, curl or wget, zip, sed, find and mktemp; the client has Go's own
`archive/zip` — and every package is advisory surface on a scanned image.
The Go build stage stays on `$BUILDPLATFORM` (the cross-compile native, as
`Dockerfile.srv`'s). THE CONSEQUENCE, STATED. The `linux/arm64` leg's
install executes under emulation (§1: a `RUN` on the non-native platform
runs under QEMU unless its stage is pinned to the build platform — pinning
the FINAL stage would install the build platform's packages into the
target's image, so it is not an option). It is the repository's one
emulated step: four small packages, minutes at most, none of Docker's
"compute-heavy tasks". The three docker jobs (`docker.yml`'s `pr` and
`edge`, `release.yml`'s `docker`) set the emulator up before the build
(`docker/setup-qemu-action`, pinned to a commit SHA as its siblings; the
step the three listener images never needed); the nightly's build runs on
the runner's own platform and needs none. The lane measures and records it.
THE USER AND HOME. `USER 65532:65532` (numeric: no passwd entry needed
for Docker, Kubernetes or the runner; the server images' `nonroot` uid,
the deployment the report runs) and `ENV HOME=/tmp` (writable, sticky in
Debian as in every base): the config lookup and the client's temp files
work without root. The build directory of a CI runner is the runner's to
make writable (GitLab: the `USER` directive is its documented way); the
recipe's script writes nothing there. A `docker/Dockerfile.client.dockerignore`
may keep `web/` and `docs-site/` out of the context (the UI's precedent).

THE ENTRYPOINT AND THE DEFAULT COMMAND. `ENTRYPOINT
["/usr/local/bin/testo-client"]`, `CMD ["--version"]`: `docker run <image>`
prints the tag and exits 0 — the smoke test and the proof the image
reports its version; arguments replace the default (`docker run <image>
upload allure-results`); GitLab overrides the entrypoint, Kubernetes the
command. `scripts/testo.sh` ships executable at `/usr/local/bin/testo.sh`
(`COPY --chmod=0755`, the UI image's precedent) for the no-binary path.
NO HEALTHCHECK. The image binds no listener: a job runs one command and
exits; a probe would dial nothing and mark a working job unhealthy, and the
runners and Kubernetes ignore the instruction anyway. The `Container
image` letter's insertion says so; the three listener images keep theirs.

THE PATHS AND THE TAGS. `docker.yml`'s `pr` builds it (push false) beside
the three; `edge` pushes `ghcr.io/burgdev/testorama-client:edge` with
`VERSION=edge-<sha>` under the same `BUILD:docker` gate (the gate is the
law; the image never builds on its own); `release.yml`'s `docker` pushes
it under the raw tag, and `X.Y`/`latest` only on stable. Each job sets
the emulator up first (above). The lane re-reads the jobs' measured times
with the fourth build and the emulator; the bounds stay while the margin
is at or above 2x, else are re-derived by the same rule.

THE NIGHTLY LEG. `security.yml`'s `trivy` matrix gains `client` (the
file, the scan image `testorama-client:scan`, the category
`trivy-image-client`), report-only as its siblings', built on the runner's
own platform. Its advisory count is Debian 13's userland's (glibc, libcurl,
perl-base beside the tools), read at each pin: the distroless server images
sit at zero because they ship none of it; this image ships it on purpose.

## 4. The docs

THE RECIPES, ON THE MICRO'S END STATE (round 1, D2). The micro leaves one
recipe per system, `scripts/testo.sh` by tag, under a tag variable it
names per system. This change RESTORES a download recipe per system beside
it (`run` again in the three example files) and re-pins the page to ONE
value, `v0.1.0-alpha.3` (the first tag that carries both the archives and
the script; until the cut the page names a tag not yet published, and the
cut follows this landing in the same train): GitHub Actions
`gh release download "$TESTORAMA_TAG" --pattern 'testo-client_*_Linux_x86_64.tar.gz'`
with `TESTORAMA_TAG` added to the workflow's `env` (the micro's form there
was the action's ref alone; the GitLab name is carried over) and the
action at `@v0.1.0-alpha.3`; GitLab
`releases/download/${TESTORAMA_TAG}/testo-client_${TESTORAMA_TAG#v}_Linux_x86_64.tar.gz`;
Jenkins the same from `${TAG}` and `${TAG#v}`. The micro's framing stays
(the script recipe is "the `scripts/testo.sh` recipe", never "the
fallback"; no "fallback" returns to `ci.md`), and its why-sentence stays
verbatim — the page's ONE line naming `releases/latest` (its P1d; round
1, D3 and F6: the master's wording ruling of Dec 18, kept). The micro's
snippet markers were renamed by its lane; the implementer reads them at
the landing and adds `run` and `image` beside them. `examples/ci/README.md`
describes the snippets per file again.

THE IMAGE RECIPE. `examples/ci/gitlab-ci.yml` gains the snippet `image`:
an `upload-results` job in the `.post` stage, `image: { name:
ghcr.io/burgdev/testorama-client:v0.1.0-alpha.3, entrypoint: [""] }`, the
connection variables as its siblings', `script: testo-client upload -d
allure-results` (results an earlier job published as artifacts); `ci.md`
embeds it through the snippet seam and says when to use it (an upload job;
a job that runs tests keeps its own tool image and the download recipe);
`ci.md`'s "what a job needs" names the three ways to get the client. No
GitLab runner is in the rig: the recipe is untested under a real one (the
implementer may add `GIT_STRATEGY: none`; the job needs no checkout).
THE DOWNLOAD BY TAG. `cli.md`'s thin-client bullet names the five
archives, `checksums.txt`, the URL's shape and the image, at the pinned
tag. THE TWO CLAUSES. `quick-start.md` and `self-hosting/install.md`: a
prerelease's archives sit on its GitHub prerelease (marked pre-release,
never `latest`) — the Docker tab and the image stay the alternatives.

THE MAINTAINER'S PAGES. The `justfile`'s prerelease line: "release.yml —
GitHub prerelease <tag> (the archives + checksums) + ghcr images <tag>
(server, UI, client; no X.Y/latest promotion)"; the stable line says
images; the release recipe's doc comment's last sentence (§6) says the
prerelease publishes its GitHub prerelease beside the ghcr `<tag>` images.
DEVELOPMENT.md: the prerelease table (binaries: release assets; GitHub
Release: yes, marked prerelease), the "why no object" paragraph becomes
"why a prerelease is an object" (the reversal, dated), the note quote, the
job table (the `goreleaser` row for both shapes, its steps in order —
notes, `before-publish`, publish, `after-publish` — the `docker` row's
fourth image), `BUILD:docker`'s fourth Dockerfile (the Debian 13 line in
the digest list and the re-pin procedure's step 2; the health-check
paragraph names the three listener images). `changelog-prerelease.py`'s
`note_line`: "> Pre-release ({channel}) — not the stable cut; the client's
archives on the GitHub prerelease v{version}, images tagged v{version}".
THE LANDING ORDER (round 1, D2 and D4). TWO landings come first: the docs
micro (`ci.md`, `examples/ci/*`, `quick-start.md`, `install.md`) and the CI
lane `add-ci-pg-s3-e2e` (`release.yml`: `go-sweep`, `go-heavy`, `go-server`
— hunks disjoint from this change's). This change's branch takes both
before its first edit to `release.yml` or to the shared pages (one owner
at a time). The docs delta's anchors are cut from the letter at
`2095ffa2`; at the landing the assembler re-roots (`--base-rev` at the
micro's commit), and the implementer re-reads the micro's `ci.md` and
example files before editing.

## 5. The pins and their mutants

The tables are the proposal's (P1 to P8, M1 to M11). The readings: P1,
P5 and P6 are one static Go test under `cmd/devtool` (the
`ci_fast_path_test.go` precedent: the workflow YAML read as text, the
keys asserted by content — the publish job's steps in their order read as
a list); P2 and P4 are the lane's runs, their listings and logs under the
logs dir (P4's log read for the emulated step: the arm64 install and
nothing else under QEMU); P3 is the stubbed harness, both steps; P7 is
review by grep plus the strict docs build (its `releases/latest` scan
scoped to recipes: `examples/` and `README.md` at zero, `docs-site/docs`
at the one why-line); P8 is a scratch server on a private port; every
mutant is applied alone, its red line recorded in the handoff, and
reverted (M1 to M3 and M6, M7 in the YAML, M5 in the Dockerfile, M4, M10
and M11 in the check, M8 and M9 in the docs), never left in the tree.

## 6. The zone

IN: `.github/workflows/release.yml` — SHARED WITH THE CI LANE
`add-ci-pg-s3-e2e` THIS TRAIN (round 1, D4; hard rule 3): its hunks are
`go-sweep`, `go-heavy` and `go-server`; this change's are the header
comment, the `ci` aggregator's comment, the `goreleaser` job (both
shapes, the two check steps), the `prerelease` job's removal and the
`docker` job (the client image, the emulator setup) — disjoint, one file.
ORDER: the CI lane lands FIRST (it is in its code review); this change's
branch takes that landing before its first edit to `release.yml`. Also
IN: `.goreleaser.yml` (the two keys, the comments); `scripts/verify-release.sh`
(new; the two steps) and its recorded answers under `scripts/testdata/`;
`scripts/changelog-prerelease.py` (`note_line`); `docker/Dockerfile.client`
(new; its `.dockerignore` optional); `.github/workflows/docker.yml` (`pr`
and `edge`: the client image, the emulator setup; the header comment);
`.github/workflows/security.yml` (the `trivy` matrix, the header comment);
`justfile` (the `release` recipe's two "3. CI:" echo lines, and the
`_release-cut` recipe's doc comment's last sentence, "prereleases get
run-artifact binaries + the ghcr <tag> image ONLY — no GitHub Release
object, no promotion, no docs", which the reversal makes false);
`DEVELOPMENT.md` (the prerelease section, the job table, `BUILD:docker`);
`examples/ci/github-actions.yml`, `examples/ci/gitlab-ci.yml`, `examples/ci/Jenkinsfile`,
`examples/ci/README.md`, `docs-site/docs/send-results/ci.md`, `docs-site/docs/quick-start.md`
(one clause) and `docs-site/docs/self-hosting/install.md` (one clause) — SHARED
WITH THE DOCS MICRO: ALL IN THIS ZONE AFTER IT LANDS (one owner at a time;
its why-sentence stays) — (the restored `run` snippets, the re-pinned tag
variable, the `image` snippet, the clauses); `docs-site/docs/send-results/cli.md`
(free); `cmd/devtool/release_workflow_test.go` (new); this change's files.

OUT, named: `openspec/specs/**` (the master archives the deltas);
`CHANGELOG.md` and `changelogs/` (regenerated at the cut);
`.github/workflows/ci.yaml` (the e2e lane's this train, never this
change's); `.github/actions/upload/action.yml`; `scripts/testo.sh`;
`cmd/testo-client`; `Dockerfile`, `Dockerfile.srv`, `docker/Dockerfile.ui`;
`web/**` (no pixel moves: an empty diff under `web/src`); the micro's
other pages (`self-hosting/upgrade.md`, `monitoring.md`, `kubernetes.md`,
`set-up-for-your-team.md`, `auth.md`, `index.md`, `README.md`).

## 7. The letters left as they are

`Label-gated PR builds` (its "a docker build check" names no image; the
ADDED `The client image` carries the fourth). `Tag-triggered release
automation` ("a multi-arch ghcr image" is still one true statement; the
stable release's objects are unchanged; `v1.2.3-rc1` is still refused).
`Container image`'s native-build scenario (it names the three
Dockerfiles; they keep their zero emulated steps — the fourth's one is
the requirement's own insertion). `ci`'s `Thin client binary` (the
binary, not its packaging). The `docs` letter's other requirements: the
snippet seam's own law holds the new sections (`check_paths`), no word of
it changes.
