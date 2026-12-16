# ci-release Specification (delta)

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
binaries, and every final stage (`distroless/static-debian12:nonroot`
and the multi-arch `nginxinc/nginx-unprivileged:1.28-alpine`) SHALL
remain on the target platform with zero `RUN` instructions (base pull, `COPY` and
image metadata — `LABEL`, `USER`, `EXPOSE` — only, including
`COPY --chmod=0755` for `docker/ui-init.sh` and copying the
validated configs from `nginx-check` so BuildKit always executes the
`nginx -t` ship-check). Every CI multi-arch docker build job SHALL carry
an explicit `timeout-minutes` derived from measured native multi-arch
build time times a named safety margin rather than the 360-minute
GitHub Actions default: `timeout-minutes: 45` on `.github/workflows/docker.yml`'s
`pr` build-only job and `timeout-minutes: 50` on `.github/workflows/docker.yml`'s
`edge` and `.github/workflows/release.yml`'s `docker` push jobs.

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
  `nginxinc/nginx-unprivileged:1.28-alpine` base for the UI image), and
  each CI docker job enforces its explicit `timeout-minutes` bound (`45m`
  PR build-only, `50m` edge and release push) so any emulation regression
  or registry hang fails red well below the 360-minute default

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
