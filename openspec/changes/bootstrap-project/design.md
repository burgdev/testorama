## Context

Greenfield. Authoritative design: docs/architecture.md (v2.6) — Go core, single static
binary, SQLite default / Postgres optional, storage abstraction fs/S3, plugin system.

## Goals / Non-Goals

**Goals:** compile-and-run baseline; every later change is additive; `just` is the single
entry point (build/test/lint/run/docker/docs); CI green from day one; docs skeleton live.
**Non-Goals:** any product behavior (ingest/query land in their own changes); WASM/JS lanes.

## Decisions

- Go 1.27, module `github.com/burgdev/testorama`; CGO-free (modernc.org/sqlite later).
- Layout: `cmd/{testorama}/`, `internal/{server,ingest,storage,query,live,auth,config,
  plugins,reports,obs}/`, `web/` (UI assets, embedded), `plugins/` (bundled plugin homes),
  `sdk/` (plugin SDK, Apache-2.0 header), `docs/` (Zensical).
- `justfile`: build, test (integration-first), lint (golangci-lint), run, docker, docs,
  fmt, ci. Docker: multi-stage golang:alpine → scratch/distroless, ~30MB image.
- Docs: Zensical (Material-for-MkDocs successor; creators' recommendation; Diátaxis nav
  per docs/specs/13) — skeleton only, content in add-documentation-site.
- Versioning: single `internal/version` from build info; AGPL-3.0 headers on core, Apache-2.0
  header policy for sdk/.

## Risks / Trade-offs

- Skeleton dirs may shift once implementation starts — accepted, cheap to move now.
- Zensical Free edition assumed sufficient (OSS) — verified vs feature list in docs change.
