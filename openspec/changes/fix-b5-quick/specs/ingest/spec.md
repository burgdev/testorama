## ADDED Requirements

### Requirement: SQLite lock contention surfaces as 503 Retry-After, never 500
The ingest plane SHALL classify SQLite lock contention (SQLITE_BUSY, the
517 snapshot form) distinctly from internal errors: a busy-class failure
that survives bounded retry answers **503** with a `Retry-After` header and
a stable machine code — never an opaque 500 — because contention under
ordinary sharded-CI upload concurrency is a normal, retryable state, not a
server fault.

#### Scenario: The post-commit attachment lane retries busy
- **WHEN** the post-commit attachment store hits SQLITE_BUSY (the single
  SQLite writer is held by a concurrent batch)
- **THEN** the lane restarts with the same bounded busy-retry the batch
  commit seam uses before any error surfaces

#### Scenario: Residual busy answers 503 with Retry-After
- **WHEN** a busy-class error survives the bounded retry and reaches the
  client
- **THEN** the response is 503, carries `Retry-After`, and names the
  storage-busy class — any non-CLI client (curl, CI plugin, reporter)
  can retry honestly

#### Scenario: Background jobs retry busy without error outcomes
- **WHEN** a registry job (state-snapshot, analytics rollup, GC, quota)
  hits SQLITE_BUSY during its pass
- **THEN** the pass retries in place, and a residual busy records a
  `busy` outcome (warn-level, counted) rather than `error` — the next
  tick retries naturally and operators do not page on lock contention
