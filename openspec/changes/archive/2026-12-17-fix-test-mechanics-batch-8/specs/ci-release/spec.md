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
binaries, and every final stage — the two server images on
`distroless/static-debian13:nonroot`, the UI image on the multi-arch
`nginxinc/nginx-unprivileged:1.30-alpine`, each pinned by its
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
  `nginxinc/nginx-unprivileged:1.30-alpine` base for the UI image), and each CI docker job enforces its explicit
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
