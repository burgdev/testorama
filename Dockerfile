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

# pinned digest; HEALTHCHECK deferred — K8s probes preferred (no shell in distroless)
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/ /usr/local/bin/
USER nonroot
ENTRYPOINT ["/usr/local/bin/testorama"]
