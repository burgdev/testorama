# syntax=docker/dockerfile:1
# Multi-stage, CGO-free static binary → distroless (openspec: bootstrap-project).
# Release builds pass --build-arg VERSION=vX.Y.Z (release.yml), edge builds
# VERSION=edge-<short sha> (docker.yml) — both so `testorama --version` never
# reports a bare "dev" from a published image. Build stages pin
# --platform=$BUILDPLATFORM and buildx sets TARGETARCH so Node and the Go
# toolchain run natively on the builder instead of under QEMU (openspec:
# add-ci-release, fix-ci-gates-alpha). /out/testo is a symlink → the testo CLI alias.
#
# The SPA is built in-image (webdist stage): web/dist is gitignored, so a
# fresh checkout cannot satisfy the go:embed all:dist pattern — compose
# examples, edge images, and release images all build from this one file.
FROM --platform=$BUILDPLATFORM node:24-alpine AS webdist
WORKDIR /web
RUN corepack enable
# layer-cacheable install, then sources + the fresh build + the embed bridge
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ .
RUN apk add --no-cache bash \
    && pnpm build \
    && bash scripts/gen-embed.sh

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
# the in-image SPA build overlays the (ignored, absent-on-fresh-clones) dist
COPY --from=webdist /web/dist ./web/dist
COPY --from=webdist /web/distembed_gen.go ./web/distembed_gen.go
ARG VERSION=""
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH:-amd64} go build -trimpath \
    -ldflags="-s -w -X github.com/burgdev/testorama/internal/version.Version=${VERSION}" \
    -o /out/testorama ./cmd/testorama \
    && ln -s /usr/local/bin/testorama /out/testo

# The supported distroless line, pinned by digest — the same line in
# Dockerfile.srv (openspec fix-image-hardening-2026-12-16: the debian12
# line is frozen upstream and its last advisories unfixable; the re-pin
# procedure is DEVELOPMENT.md's BUILD:docker).
#
# The in-image health check: the shell-less image has no curl, so the
# binary is its own HTTP client — `testorama healthcheck` dials the
# listener serve binds (TESTORAMA_ADDR, the same config layers) at
# /healthz and exits 0 on 200, 1 otherwise. The cadence suits a server
# that binds in under two seconds: a 10s start period probed every
# second inside it (docker ps reads (healthy) within seconds, and a
# compose depends_on: service_healthy unblocks as fast), then every
# 30s; three consecutive failures after the start period mark the
# container unhealthy; the 5s timeout sits above the check's own 3s
# budget, so it exits with its own line before the runtime kills it.
# Kubernetes ignores HEALTHCHECK — its probes dial the same /healthz
# (liveness) and /readyz (readiness); docs/self-hosting/monitoring/.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/ /usr/local/bin/
USER nonroot
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --start-interval=1s --retries=3 CMD ["/usr/local/bin/testorama", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/testorama"]
