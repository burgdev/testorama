# ci-release Specification (delta)

## ADDED Requirements

### Requirement: The client image
The repository SHALL ship a fourth image, `ghcr.io/<repository>-client`
(`ghcr.io/burgdev/testorama-client`, the siblings' template: `-ui`,
`-srv`), built from `docker/Dockerfile.client`:
the thin client (`testo-client`, built with the `nostyle` tag, its version
injected as the server images' is) at `/usr/local/bin/testo-client`,
`scripts/testo.sh` at `/usr/local/bin/testo.sh`, and what that script
needs — bash, curl, zip — beside the CA bundle a static Go binary reads
for an `https` upload. It binds no listener, so it carries no
`HEALTHCHECK` (the exemption is stated under `Container image`). The image
SHALL run as a non-root user (uid 65532, the server images' `nonroot`)
with `HOME` on a writable path, SHALL take the binary as its `ENTRYPOINT`
and `--version` as its default command (`docker run <image> --version`
prints the tag; a job's arguments replace the default), and SHALL be
built for `linux/amd64` and `linux/arm64`: its build stage on
`$BUILDPLATFORM` (the cross-compile native), its final stage on
`debian:13-slim` — the owner's standing base for the repository's server
images — pinned by its multi-arch index digest wherever the Dockerfile
names it and re-pinned by DEVELOPMENT.md's `BUILD:docker` procedure,
carrying ONE `RUN` there, the tools' install (bash, curl, zip and the CA
bundle),
which runs under emulation on the non-native platform — the repository's
one emulated step; the jobs set the emulator up before the build. It
SHALL be built by the same jobs as its three
siblings under the same tag policy: on a pull request carrying
`BUILD:docker` (build only), on the `main` pushes that build the `:edge`
images (`:edge`, reporting `edge-<short sha>`), and on every release tag
(`vX.Y.Z-<pre>.N` alone on a prerelease; `vX.Y.Z`, `X.Y` and `latest` on a
stable cut). The nightly security tier SHALL scan it as it scans the
others: report-only, under its own code-scanning category.

#### Scenario: The image runs one command and exits, unprivileged
- **WHEN** the built image runs `--version`; runs `id -u` by its
  entrypoint overridden; runs `/usr/local/bin/testo.sh` by its entrypoint
  overridden with no mode; and `docker inspect` reads it
- **THEN** the first prints the injected tag, the second `65532`, the
  third the script's usage (bash, curl and zip are present), and the
  inspection shows no `HEALTHCHECK`; a final stage with a second `RUN`
  beyond the install, an install missing a package, a root `USER`, or a
  `HEALTHCHECK` fails the pin

#### Scenario: The image is built on every path its siblings are
- **WHEN** `docker.yml` runs for a pull request labelled `BUILD:docker`
  and for a `main` push whose merged pull request carried the label, and
  `release.yml` runs for a tag of either shape
- **THEN** each job builds `docker/Dockerfile.client` for both platforms
  beside the three, the emulator set up first (build only on the pull
  request; pushed as
  `ghcr.io/burgdev/testorama-client:edge` on the `main` push; pushed under
  the release tag, and under `X.Y` and `latest` only on a stable cut),
  the `VERSION` build-arg carrying the tag or `edge-<short sha>`; a job
  that skips the fourth image, or the emulator, fails the pin

#### Scenario: The nightly scan reads four images
- **WHEN** the nightly tier, or its manual dispatch, runs
- **THEN** the `trivy` matrix carries a `client` leg (the file
  `docker/Dockerfile.client`, the category `trivy-image-client`) whose
  SARIF uploads under that category, report-only as its siblings'
  (`exit-code` `0`); a matrix without the leg fails the pin

### Requirement: A published release is verified by the job that published it
The job that publishes a release through goreleaser SHALL run the release
check (`scripts/verify-release.sh`) in two steps, stable or prerelease
alike. BEFORE the publish, `before-publish` SHALL list the releases,
delete every DRAFT carrying the tag (a first publish that failed midway
leaves one — the release is created as a draft and published only after
every upload — and so does a tag deleted and pushed again) and leave a
PUBLISHED release to the publish's replace mode. AFTER the publish,
`after-publish` SHALL read the published state through the GitHub API
with the job's own token and fail the job, naming the cause, unless
every one of these holds: exactly one release carries the tag, drafts
included, and it is not a draft; its assets are exactly the
eleven goreleaser builds — for `<version>`, the tag without its `v`:
`testo-client_<version>_Linux_x86_64.tar.gz`,
`testo-client_<version>_Linux_arm64.tar.gz`,
`testo-client_<version>_Darwin_x86_64.tar.gz`,
`testo-client_<version>_Darwin_arm64.tar.gz`,
`testo-client_<version>_Windows_x86_64.zip`, the five `testorama_`
archives of the same shape, and `checksums.txt` — none of them empty;
`checksums.txt` names exactly the ten archives; the release's
`prerelease` flag is true for a prerelease tag and false for a stable
one; the release notes carry the folded changelog section's header; and,
for a prerelease, `GET /repos/{owner}/{repo}/releases/latest` does not
name the tag. The check SHALL also prove the documented download: with no
token, it fetches
`https://github.com/<owner>/<repo>/releases/download/<tag>/testo-client_<version>_Linux_x86_64.tar.gz`,
extracts `testo-client`, runs it, and reads the tag as its version. The
run's own artifact SHALL NOT be uploaded: the release is the one durable
copy.

#### Scenario: The prerelease carries the client's archives
- **WHEN** `after-publish` runs after a prerelease tag's publish
- **THEN** the release exists once, marked `prerelease`, with the eleven
  assets by name and the notes' header, and `releases/latest` names
  another tag or nothing; an asset missing, an asset empty, the flag
  false, a draft beside it, a second release for the tag, or `latest`
  naming the tag fails the job naming it

#### Scenario: A draft left by a failed publish
- **WHEN** the workflow runs again after a publish that failed midway (its
  release left as a draft), or after the tag was deleted and pushed again
- **THEN** `before-publish` deletes the draft carrying the tag and names
  it, the publish creates the release afresh, and `after-publish` counts
  one release for the tag, not a draft; a `before-publish` that leaves the
  draft, or an `after-publish` that counts published releases alone,
  fails the pin

#### Scenario: A published release is updated, never duplicated
- **WHEN** the workflow runs again after a publish that completed
- **THEN** `before-publish` finds the published release and deletes
  nothing, the publish replaces its notes and its assets by its replace
  mode, and `after-publish` counts the one release; a second release for
  the tag fails the check

#### Scenario: The documented download works
- **WHEN** the check fetches the Linux amd64 client archive from the
  release's download URL with no credentials
- **THEN** the archive unpacks a `testo-client` that prints the tag; a
  fetch that answers nothing, an archive without the binary, or another
  printed version fails the job

#### Scenario: The check reads recorded answers
- **WHEN** the two steps run against recorded API answers —
  `before-publish` over a set holding a draft and a published release,
  over a draft alone, over a published release alone, over none;
  `after-publish` over the complete set, then the set with one asset name
  dropped, the flag false, a draft beside the published release, two
  releases for the tag, and `latest` naming the tag
- **THEN** `before-publish` deletes the draft and nothing published and
  exits 0 each time; `after-publish` exits 0 on the complete set and 1 on
  each other, naming the cause; a step that passes a dropped name, the
  false flag, the draft, the double release or the `latest` hit fails the
  pin

## MODIFIED Requirements

### Requirement: Container image
The project SHALL ship a multi-stage Dockerfile producing a CGO-free static binary in a
minimal base (scratch or distroless), built by `just docker`.

Across all three multi-arch Dockerfiles (`Dockerfile`, `Dockerfile.srv`,
and `docker/Dockerfile.ui`), every build stage — Node SPA builds
(`webdist` / `build`), Go compilation stages (`build`), and
`docker/Dockerfile.ui`'s `nginx -t` ship-check stage (`nginx-check`) —
SHALL pin `FROM --platform=$BUILDPLATFORM` so `linux/amd64,linux/arm64`
builds execute natively on the builder without QEMU emulation
(`openspec fix-ci-gates-alpha` item F). Go build stages SHALL
cross-compile natively via `GOARCH=${TARGETARCH:-amd64}` (with
`ARG TARGETARCH` and `ARG VERSION` declared after shared download/copy
layers so `go mod download` runs once per build), the built web SPA
bundle (`web/dist`) SHALL remain arch-independent with zero native
binaries, and every final stage — the two server images on
`distroless/static-debian13:nonroot`, the UI image on the newest numbered
minor line of `nginxinc/nginx-unprivileged` (today `1.31-alpine`, nginx's
mainline), each pinned by its
multi-arch index digest — SHALL remain on the target platform with zero
`RUN` instructions (base pull, `COPY` and image metadata — `LABEL`,
`USER`, `EXPOSE`, `HEALTHCHECK` — only, including `COPY --chmod=0755`
for `docker/ui-init.sh` and copying the validated configs from
`nginx-check` so BuildKit always executes the `nginx -t` ship-check).
Each of the three images SHALL carry a `HEALTHCHECK`. The two server
images' check SHALL run the binary's own `healthcheck` subcommand — one
GET to the listener `serve` binds, at `/healthz`, the first answer being
the verdict (a redirect is not followed); exit 0 on a 200, exit 1 on any
other outcome of the probe, exit 2 on a usage error; the shell-less
image has no curl.
The one exception is a role that binds no HTTP listener
(`TESTORAMA_ROLES=worker`): the check SHALL dial nothing, exit 0 and
print one line naming that the role has no listener to probe (a usage
error still exits 2).
A wildcard listen address (`0.0.0.0`, `::`, an empty host) SHALL be
probed on the loopback of its own family first and, when that probe
yields no HTTP answer, on the loopback of the other family.
An address the check cannot dial — not a TCP host and port, the config
default's kernel-picked port (`0`), or any other port that is not a
number from 1 to 65535 — SHALL be refused before any dial, the refusal
naming which it is.
Over TLS, the check SHALL verify the listener against the server's own
configured certificate (`server.tls.cert_file`, the leaf as its own
root) and fail when it cannot.
The name the listener is verified under SHALL be taken from that
certificate's DNS names and IP addresses alone, in this order: its first
DNS name that is not a wildcard, its first IP address, its first
wildcard DNS name; a certificate naming none of these SHALL be refused
before the dial, the refusal naming the file, the lack and — when a
common name is there — that a common name is no verification name.
The UI image's check SHALL run busybox `wget` against
its own `location = /healthz` — `200` with the body `ok` and
`Cache-Control: no-store`, in both nginx variants. The start period
SHALL cover a server that binds in under two seconds, probed every
second inside it. The check SHALL be a liveness check only: `/readyz`
is the platform's readiness probe, never the image's check. `docker
run`, Compose and Swarm run the image's `HEALTHCHECK`; Kubernetes
ignores it and dials its own liveness probe at `/healthz` and its own
readiness probe at `/readyz` — the self-hosting documentation states
both. Every CI multi-arch docker build job SHALL carry
an explicit `timeout-minutes` derived from measured native multi-arch
build time times a named safety margin rather than the 360-minute
GitHub Actions default: `timeout-minutes: 45` on `.github/workflows/docker.yml`'s
`pr` build-only job and `timeout-minutes: 50` on `.github/workflows/docker.yml`'s
`edge` and `.github/workflows/release.yml`'s `docker` push jobs.

THE CLIENT IMAGE IS THE FOURTH (`docker/Dockerfile.client`,
`add-prerelease-client-assets`): its build stage pins
`FROM --platform=$BUILDPLATFORM` as the three do, and its final stage
sits on `debian:13-slim` by digest — the owner's standing
base for the repository's server images — with a non-root `USER` and
ONE `RUN`, the tools'
install, which runs under emulation on the non-native platform (the
repository's one emulated step; the jobs set the emulator up first);
it carries NO `HEALTHCHECK`: it binds
no listener (a job image runs one command and exits; a probe would have
nothing to dial, and the CI runners that use the image ignore the
instruction). The health-check law above is the three listener images'
and stays theirs.

#### Scenario: Image builds and runs
- **WHEN** `just docker` completes
- **THEN** `docker run <image> testorama --version` prints the version without a shell

#### Scenario: Multi-arch container builds run natively without target emulation and stay bounded
- **WHEN** `docker buildx build --platform linux/amd64,linux/arm64`
  builds `Dockerfile`, `Dockerfile.srv`, and `docker/Dockerfile.ui` on
  an `amd64` host or CI runner (`.github/workflows/docker.yml` `pr` /
  `edge` and `.github/workflows/release.yml` `docker`)
- **THEN** every build stage runs natively on `$BUILDPLATFORM` with
  zero `linux/arm64` `RUN` steps (Node builds the arch-independent SPA
  once, `nginx -t` validates both UI configs natively in `nginx-check`
  and fails the build on invalid config, and Go cross-compiles natively
  via `GOARCH=${TARGETARCH:-amd64}`), the `linux/arm64` OCI manifests
  record `architecture: arm64` carrying genuine `ARM aarch64` static Go
  binaries (and the `linux/arm64/v8`
  `nginxinc/nginx-unprivileged:1.31-alpine` base for the UI image), and each CI docker job enforces its explicit
  `timeout-minutes` bound (`45m` PR build-only, `50m` edge and release
  push) so any emulation regression or registry hang fails red well
  below the 360-minute default

#### Scenario: The UI image runs unprivileged from start to finish
- **WHEN** the UI image (`docker/Dockerfile.ui`) starts in either
  variant, `static` or `proxy`
- **THEN** its entrypoint script, `nginx -t`, the nginx master and every
  worker run as uid 101 — nginx's unprivileged build, `USER 101` — and
  no process runs as root; the SPA and the rewritten `env.js` are
  served on container port `8080`; the shipped templates and the bundle
  stay read-only, so a restart re-derives the installed variant and
  `env.js` from them; and a URL value the SPA would silently ignore
  still stops the container

#### Scenario: Every image reports its health
- **WHEN** a container of any of the three images starts with its
  listener configured (`TESTORAMA_ADDR`, or the platform's `PORT` for
  `testorama-srv`)
- **THEN** `docker ps` reports `(healthy)` within the start period (the
  server binds in under two seconds) and `docker inspect` shows each
  image's `HEALTHCHECK` configuration; `testorama healthcheck` and
  `testo-server healthcheck` exit 0 on a 200 from `/healthz`, 1 on any
  other answer of the listener (a 503, a redirect, a refused dial) and
  2 on a usage error; a check that cannot reach its listener — a dead
  port, a UI image whose `/healthz` location is gone (the SPA fallback
  must not answer for it) — turns its container `(unhealthy)`

#### Scenario: The address's refusal prints before the certificate file's
- **WHEN** the check is asked with an address it cannot dial (a port
  without a host) AND a certificate file it cannot read
- **THEN** the one line it prints is the address's refusal (`invalid
  listen address`, naming the address), never the certificate file's
  (`read the configured certificate`): the order of the verdicts is the
  flags, the role, the address, the certificate file, the dial; the pin
  holds both causes present, and the mutant that reads the certificate
  file first reds naming the certificate's words
  (`fix-test-mechanics-batch-8`, `internal/healthcheck`)

### Requirement: Prerelease flow
`just release --pre <channel>` SHALL create the next semver prerelease tag whose
changelog section carries an auto pre-release note, CI SHALL publish a
GitHub prerelease — a release marked `prerelease`, never `releases/latest`
— carrying the archives goreleaser builds for the tag (the
`testo-client_*` archives among them), their `checksums.txt` and the
folded changelog notes, and a ghcr image and the client image, WITHOUT
promotion tags, and the final stable cut SHALL fold all same-version
prerelease sections into one stable section.

#### Scenario: RC cut
- **WHEN** `just release --pre rc minor` runs with no existing vX.Y.Z-rc tags
- **THEN** v0.3.0-rc.1 is tagged, its changelog section exists with the
  pre-release note under the header, and pushing it publishes the GitHub
  prerelease `v0.3.0-rc.1` (the ten archives and `checksums.txt`, marked
  prerelease, never `latest`), the ghcr images `v0.3.0-rc.1` and no X.Y/latest
  tags

#### Scenario: rc2 then stable fold
- **WHEN** rc.2 is cut (new section, rc.1 untouched) and later v0.3.0 stable lands
- **THEN** all v0.3.0-rc.* sections are folded into the single `## [0.3.0]`
  section (entries unioned, deduped by PR number) and the auto notes are gone

#### Scenario: The same tag twice
- **WHEN** the release workflow runs again for a tag — after a publish
  that completed, after one that failed midway (its release left as a
  draft), or after the tag was deleted and pushed again (its published
  release turned back into a draft)
- **THEN** before the publish the job's `before-publish` step deletes
  every draft carrying the tag and leaves a published release to the
  publish's replace mode (found by its tag: notes replaced, each asset
  already present deleted and uploaded again), and after the publish the
  check counts every release carrying the tag, drafts included — exactly
  one, marked as the tag's shape says; a draft left in place, a second
  release, or a publish that stops on an already-present asset fails the
  job naming it

#### Scenario: A prerelease is never the latest release
- **WHEN** only prereleases exist and a reader or a recipe resolves
  `releases/latest` — the redirect, or `gh release download` with no tag
- **THEN** it answers no prerelease (today: not found, since no stable
  release exists); a stable cut later takes it; a prerelease's assets are
  reachable under their own tag alone (`releases/download/<tag>/<asset>`),
  and the docs' recipes pin that tag
