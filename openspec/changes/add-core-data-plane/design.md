## Context

Specs: docs/specs/01 (entities, vocabulary), 02 (ingest), 03 (storage). PoC lessons
(multipart limits, malformed labels, NULL build_order) are normative there.

## Goals / Non-Goals

**Goals:** all normative behavior of specs 01–03 incl. failure tables; serialized SQLite
writer; Postgres runs the same migrations; rebuild == incremental golden test.
**Non-Goals:** live SSE fanout (query/live change), transforms beyond the no-op interface,
WASM/JS lanes, agent binary (its own change).

## Decisions

- sqlc for static queries + squirrel for RSQL-generated dynamic SQL (later change); goose
  migrations, portable SQL only.
- modernc.org/sqlite (CGO-free); pgx/v5 stdlib adapter; single serialized writer + WAL.
- Storage interface per spec 03; local fs first, S3 via aws-sdk-go-v3; put-if-absent dedup.
- Parsers ported from the PoC's Python semantics (junit dialect tolerance, label hardening).
- event_outbox table = persistence for SSE resume (spec 05) — written here, consumed later.

## Risks / Trade-offs

- Postgres parity tested via testcontainers integration tests only (no CI matrix yet).
- Rebuild replay of sidecar transforms stays deterministic-first per spec 03 (derived/ first).
