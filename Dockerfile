# syntax=docker/dockerfile:1
# Multi-stage, CGO-free static binary → distroless (openspec: bootstrap-project)
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/testorama ./cmd/testorama

# pinned digest; HEALTHCHECK deferred — K8s probes preferred (no shell in distroless)
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/testorama /usr/local/bin/testorama
USER nonroot
ENTRYPOINT ["/usr/local/bin/testorama"]
