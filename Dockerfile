# syntax=docker/dockerfile:1
# Multi-stage, CGO-free static binary → distroless (openspec: bootstrap-project).
# Release builds pass --build-arg VERSION=vX.Y.Z (release.yml), edge builds
# VERSION=edge-<short sha> (docker.yml) — both so `testorama --version` never
# reports a bare "dev" from a published image. buildx sets TARGETARCH so
# the Go toolchain cross-compiles instead of running under QEMU (openspec:
# add-ci-release). /out/testo is a symlink → the testo CLI alias.
FROM golang:1.27-alpine AS build
ARG VERSION=""
ARG TARGETARCH
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH:-amd64} go build -trimpath \
    -ldflags="-s -w -X github.com/burgdev/testorama/internal/version.Version=${VERSION}" \
    -o /out/testorama ./cmd/testorama \
    && ln -s /usr/local/bin/testorama /out/testo

# pinned digest; HEALTHCHECK deferred — K8s probes preferred (no shell in distroless)
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/ /usr/local/bin/
USER nonroot
ENTRYPOINT ["/usr/local/bin/testorama"]
