# Tasks: add-mcp-session-store

THE LAWS: a private self-contained clone on a lane branch from `main`
(this spec was written at `9c0f69d3`); the worktree READ-ONLY (reads take
`git --no-optional-locks`); logs under `~/.tmp-ci/mcp-session-logs/`;
`TMPDIR=~/.tmp-ci`; every test through the devtool (`./devtool test
'<Focus>' '<pkg>'` focused, `dev build`, `dev check`), `dev lint` ONCE at
the very end of the implementation pass; never two compile-heavy gates at
once in the lane; never an install through the symlinked `web/node_modules`.
A4: the specs state what a test pins and which mutants red (design §4);
the mechanics are the implementer's. The brief's asks are in the proposal,
verbatim; the design is `design.md` (ten sections); the deltas are under
`specs/` (two capabilities — `mcp` ADDED, `docs` MODIFIED with five
declared spans; `build-deltas.py --check --root` under the logs dir is
their proof). THE ORDER (design §9): the implementation pass starts from
the current `main`; the migration number 00064 is claimed at the landing.

## 0. The spec passes (this document's own gates)

- [x] 0.1 The spec written: `proposal.md`, `design.md` (399 lines — 400 or
  fewer), `tasks.md`, the two deltas; the assembler
  `~/.tmp-ci/mcp-session-logs/build-deltas.py --check --root` rc 0 (0 lost
  words; 88 replaced inside the declared docs spans); `openspec validate
  add-mcp-session-store --strict` valid; the vocabulary gate over the
  untracked files; `./devtool typos`.
  EVIDENCE: `~/.tmp-ci/mcp-session-logs/{10-build-deltas,11-check-deltas,12-openspec-validate}.log`,
  `20-gate-vocab.log`, `21-gate-typos.log`.
- [x] 0.2 Round 1's fix pass (the author, A7; the record
  `_work/briefs/spec-review-add-mcp-session-store.round1-prereview-glm54.md`,
  FIX-FIRST): D1 — a session-less `GET /mcp` mints nothing (design §2's
  request bullet, §3's MINT, §5's cost, P5's M5c, §6.15; the `mcp` letter's
  first paragraph); D2 — the transport's sweep line redacted through
  `WithStreamableHTTPLogger`, the log law NOT narrowed (the master's
  ruling; design §2, P15's server leg with M15b, §6.16, §10.6; the letter's
  log scenario names the sweep); D3 — the shape check on `Terminate` too
  (design §3's TERMINATE, P5, §6.17); D4 — the expiry delete detached
  (design §3's VALIDATE, §5, §6.17; the letter's expiry scenario); D5 — the
  detached goroutines on `context.Background()` (design §3's TOUCH, §6.17);
  D6 — the store's own `Now` seam, no `internal/auth` import (design §4's
  P4 and P11, §6.14; tasks 2.1, 2.2); F1–F7 verbatim (design §9's three
  lanes with the master's archive note; the proposal's last acceptance row;
  §8's `2026-11-03` home; the six directory greps with `-r`; P2's
  `server.NewWithOptions`; §1's modern era; §2's DELETE and `Shutdown`
  sentence). The design at 399 lines, no decision lost.
  EVIDENCE: `~/.tmp-ci/mcp-session-logs/30-fix-round1-greps.log`.
- [x] 0.3 The code review's fix round (the author, A7; the record
  `_work/briefs/code-review-add-mcp-session-store.prereview-glm54.md`,
  FIX-FIRST on tip `292107aa`): D1 — a server built without a database
  mounted no store and panicked at the mount (`routesMCP` built the store
  unconditionally; three standing pins of `main` red): a nil database now
  means NO store — the refusing resolver, `session_store=none` on the boot
  line, `mcpPlane.sessions` nil and meaningful (`internal/server/routes_mcp.go`,
  `routesMCP`); the three standing pins green by name
  (`fixround/01-d1-after.log`, `12-standing-pins.log`) and the whole
  `internal/server` `TestMCP|TestOIDC` family 60 PASS, 0 panics
  (`11-server-mcp-oidc-all.log`). D2 — the detached laws pinned:
  `TestMCPSessionStoreExpiryDeleteIsDetached` (the refusal at once under a
  held writer; M4c red: "the refusal took 1.001s behind the held writer"),
  `TestMCPSessionStoreDetachedWritesCarryNoRequestValues` (the source
  names `context.Background()`, never `WithoutCancel(`; a detached closure
  sees no caller; M11b red), `TestMCPHostedDetachedWritesCarryNoBearer`
  (the wire: the bearer never reaches a log line through a touch; M11c
  red with the caller in the captured log) — `session_store_test.go`,
  `it_mcp_session_test.go`; `fixround/02-new-store-pins*.log`,
  `03-new-server-pins.log`, `fixround/mutants/{M4c,M11b,M11c}.log`. D3 —
  the log law on ANY path: the transport's sampling-response error carried
  the id INSIDE `err` (an `error`, `KindAny`); the redaction now scrubs the
  VALUE — every attribute's text, groups, the message, baked attrs —
  besides dropping the two names (`redactSessionAttrs`, `scrubSessionIDs`,
  `scrubSessionAttr` in `internal/mcp/hosted.go`; its comment and design
  §2 rewritten to the truth); `TestMCPHostedLoggerRedactsSessionId`
  extended, `TestMCPHostedTransportLogsScrubTheSessionIdValue` walks both
  branches (the minting replica's 400 "no pending request", another's 404
  "no active session"); M15c red at both levels
  (`fixround/mutants/M15c.log`). F1–F3 verbatim (the two comments in
  `session_store.go`; design §2's `WithTracer`). The design at 400 lines.
  EVIDENCE: `~/.tmp-ci/mcp-session-logs/fixround/` — `10-mcp-all.log`
  (23 PASS, the Postgres leg on docker), `11-server-mcp-oidc-all.log`,
  `12-standing-pins.log`, `13-db-pins.log` (9 PASS, both Postgres legs),
  `20-gofmt.log`, `21-dev-lint.log` (0 issues — the lane's third lint run
  in all: two in the implementation pass, one here), `mutants/`.

## 1. The migration and sqlc (design §3, §7; P9)

- [x] 1.1 `internal/db/migrations/00064_mcp_sessions.sql`: ONE portable
  file, a header in the house voice (the change, the superseded in-process
  decision, the three columns' meanings, the global ruling and its reason),
  `-- +goose Up` creating `mcp_sessions` with the three columns of design
  §3's table (`id_hash TEXT NOT NULL PRIMARY KEY`, `created_at BIGINT NOT
  NULL`, `last_seen_at BIGINT NOT NULL`) and `ix_mcp_sessions_last_seen`
  on `last_seen_at`, `-- +goose Down` dropping the table. No CHECK
  constraint, no tenant column. Append the file to `sqlc.yaml`'s schema
  list after the `00063` line — `TestSqlcSchemaListIsTheSQLiteView` reds
  until it does.
  EVIDENCE: the migration file; `sqlc.yaml`'s line;
  `./devtool test 'SqlcSchemaList' internal/db` green; M9 red (an index
  missing).
  IMPL (1.1): `internal/db/migrations/00064_mcp_sessions.sql` (ONE portable file: the header in the house voice, the three columns NOT NULL, the one index, Down a plain DROP); `sqlc.yaml`'s line after `00063`. `~/.tmp-ci/mcp-session-logs/impl/72-final-db.log`: `TestSqlcSchemaListIsTheSQLiteView` PASS; M9 red (`~/.tmp-ci/mcp-session-logs/mutants/M9.log`: "sqlite_master: ix_mcp_sessions_last_seen count=0, want 1").
- [x] 1.2 `internal/db/queries/mcp_sessions.sql`: the five queries of
  design §7 (`InsertMCPSession :exec`, `GetMCPSession :one`,
  `TouchMCPSession :execrows`, `TerminateMCPSession :execrows`,
  `SweepMCPSessions :execrows` with the batch as a parameter), `?`
  placeholders, each with a `-- tenancy: global -- <reason>` line (design
  §7's sentence), ASCII ONLY in the comments and no empty-string literal in
  a comment line (sqlc v1.30.0). Regenerate through `dev sqlc` (never by
  hand): `mcp_sessions.sql.go` and `models.go` (the `McpSession` row).
  EVIDENCE: the query file; `dev sqlc`'s log; `./devtool test
  'SqlcGeneratedIsCurrent' internal/db` green; `bash scripts/check-org-scope.sh`
  green with the five markers in its summary.
  IMPL (1.2): `internal/db/queries/mcp_sessions.sql` (the five queries, `?` placeholders, five `tenancy: global` markers) — TWO LEXER TRAPS FOUND AND RECORDED in its header: two apostrophes on one comment line tokenize as the empty-string literal when sqlc re-reads the star expansion, and one `§` shifts it; the file is ASCII with no apostrophes; the sweep's subquery aliases its table (sqlc calls the bare column ambiguous). `dev sqlc` (`~/.tmp-ci/mcp-session-logs/impl/10-dev-sqlc.log`, rc 0): `mcp_sessions.sql.go` + `models.go` regenerated. `72-final-db.log`: `TestSqlcGeneratedIsCurrent` PASS; `82-sqlc-diff.log` rc 0; `81-org-scope.log` PASS (its summary lists tenant-table statements only — this table has none; the five markers are in the file).
- [x] 1.3 `internal/db/upgrade_00064_test.go`: the shape after Up on both
  engines (the table, the index by name, the three columns' NOT NULLs in
  the design's order, the primary key on the digest alone), nothing left
  after Down, the up/down cycle green (`TestMigrationUpDownUpCycle`
  stands); `TestMigrationsCoverAllStaticallyReferencedTables` green with
  the generated queries' references. The Postgres half takes
  `upgrade_00063_test.go`'s container helper (skips without the docker
  socket; CI's R10 guard keeps it honest).
  EVIDENCE: the test file; `./devtool test 'Upgrade00064\|Sqlc\|Migration'
  internal/db` green; M9 red.
  IMPL (1.3): `internal/db/upgrade_00064_test.go` (both engines: the table, the three NOT NULL columns, the index, the key alone, no tenant column, Down, the cycle; the Postgres leg also runs the five statement shapes under `$n`). `~/.tmp-ci/mcp-session-logs/impl/72-final-db.log`: `TestUpgrade00064Shape` PASS, `TestUpgrade00064Postgres` PASS (docker, 3.24s), `TestMigrationUpDownUpCycle` PASS, `TestMigrationsCoverAllStaticallyReferencedTables` PASS; M9 and M7 (a `principal` column) red (`mutants/M9.log`, `mutants/M7.log`).
- [x] 1.4 `internal/db/orgs_stamp_test.go`: `mcp_sessions` joins
  `stampExempt` with its reason paragraph in the file's style (design
  §6.4: an operator principal has no org; the row holds no tenant data and
  no authority; a transport handle must not refuse the org census; its
  queries carry the `tenancy: global` marker; its Down drops it whole) —
  PR #47's lesson.
  EVIDENCE: `./devtool test 'TenancySchemaGates' internal/db` green on
  SQLite (and Postgres under docker); M9b red without the entry (the
  gate's own message).
  IMPL (1.4): `internal/db/orgs_stamp_test.go`: the `mcp_sessions` entry and its reason paragraph (an operator principal has no org; the row holds no tenant data and no authority; the org census must not be refused by a transport handle; the marker; the Down). `72-final-db.log`: `TestTenancySchemaGatesSQLite` PASS, `TestTenancySchemaGatesPostgres` PASS (docker, 3.81s); M9b red without the entry (`mutants/M9b.log`: "mcp_sessions: org_id missing or nullable").
## 2. The store (design §2, §3, §5; P1, P3, P4, P5, P10, P11, P12, P14, P15)

- [x] 2.1 `internal/mcp/session_store.go` (new): `MCPSessionStore`,
  `NewMCPSessionStore(d *db.DB, ttl time.Duration)` (`ttl <= 0` =
  `DefaultIdleTTL`), `ErrMCPSessionStore`, and a `Now` package var
  (`auth.Now`'s shape — the pins' seam; the package imports no auth
  package, design §6.14); the digest (bare SHA-256 hex, `crypto/sha256` in
  the package); the id (`mcp-session-` + 32 bytes of `crypto/rand` as
  base64url, its shape check shared by `Validate` and `Terminate`);
  `Resolver()` answering `mcpserver.SessionIdManagerResolver` — a
  request-bound manager carrying `r.Context()`, the request's method and
  session header (a GET carrying no session id gets a `Generate` that
  answers `""` — the library's anonymous-stream path, D1; every other
  request mints) and the BOOKKEEPING manager for a nil request (`Terminate`
  a no-op, never nil); `Generate(ctx)` — ONE transaction on the write pool
  (`Write.BeginTx`): the batched sweep (`SweepMCPSessions(now − ttl, 500)`),
  then the insert, through a PRIVATE `DBTX` adapter over the `*sql.Tx`
  applying `d.Rebind` (the sibling's `txRebindDB`, copied — never `WithTx`
  bare); a failure logs at Error and answers `""`; `Validate(ctx, id)` —
  the shape check before any read, ONE read by primary key on the read
  pool, the expiry (`now − last_seen_at >= ttl` → the 404 answered at once,
  the row's delete DETACHED), the touch (`now − last_seen_at >= ttl/6` → a
  DETACHED write); every DETACHED write: a goroutine under
  `context.WithTimeout(context.Background(), 5s)` — never the request's
  context, which carries the caller's bearer (D5) — a failure a Warn;
  `Terminate(ctx, id)` — the shape check first (the empty id, junk →
  `(false, nil)`, no statement — D3), then ONE unconditional delete by
  primary key, idempotent (zero rows = no error), a failure an error. The
  id VALUE is never logged (the digest may).
  EVIDENCE: `session_store.go`; the store pins green (`session_store_test.go`).
  IMPL (2.1): `internal/mcp/session_store.go`: `MCPSessionStore`, `NewMCPSessionStore(d, ttl)`, `ErrMCPSessionStore`, the `Now` package var (no `internal/auth` import), `SessionReads`/the read counter (P6's seam), the digest, `newSessionID` + `ValidSessionID`, `Resolver()` → `sessionResolver` (a request → `requestManager` with `r.Context()`, the method and the session header; a GET with an empty header → `Generate` answers ""; nil → `bookkeepingManager`, never nil), `refusingResolver` (the nil store), `Generate(ctx)` (ONE `Write.BeginTx`: the batched sweep, the insert, through the private `txRebindDB`), `Validate` (the shape check, one read, the expiry with the DETACHED delete, the touch at a sixth of the TTL, DETACHED), `Terminate` (the shape check, then the unconditional idempotent delete), `detach` (`context.WithTimeout(context.Background(), 5s)`, never the request's context — two reasoned `//nolint:contextcheck` directives, the house's offline.go precedent), `flush` (the pins' seam). The store's mint is named `Generate` as the docs letter cites it.
- [x] 2.2 The store pins (`session_store_test.go`, SQLite through a
  `testDB` helper of the package's own — the auth tests' shape): P1 THE
  REPLICA PIN (two stores over one `*db.DB`) — M1 red; P3 TERMINATED
  EVERYWHERE — M3 red; P4 EXPIRY (the store's `Now` seam — a package var in
  `internal/mcp`, `auth.Now`'s shape, §6.14's no-import ruling kept; the
  row removed by that presentation, the detached delete awaited) — M4, M4b
  red; P5 THE ROW AND THE DIGEST (the 64-hex digest, never the value; 1,000
  distinct ids of the `mcp-session-` + 43-char shape; a malformed id
  refused by `Validate` and `Terminate` alike with no statement issued; an
  authenticated `GET /mcp` with no session id answers 200
  `text/event-stream` and the row count is unchanged) — M5, M5b, M5c red;
  P10 THE SWEEP RIDES THE MINT (three expired and two live; 1,100 expired
  and two mints leave at least one hundred) — M10, M10b red; P11 THE TOUCH
  THROTTLE (the store's `Now` seam, on either store) — M11 red; P12 THE NIL
  ANSWER — M12 red; P14 FAIL CLOSED (a store over a closed `*db.DB`; a
  transport built with a NIL store refuses every id and issues none) —
  M14, M14b red; P15 NO LOGS, the store's half (a capturing handler) — M15
  red.
  EVIDENCE: `./devtool test 'MCPSessionStore' internal/mcp` green; each
  named mutant red under `~/.tmp-ci/mcp-session-logs/mutants/M*.log`.
  IMPL (2.2): `internal/mcp/session_store_test.go` (its own `TestMain` + the dbtemplate copy — the auth tests' fixture shape): `TestMCPSessionStoreReplicaPin` (P1), `…TerminateEverywhere` (P3), `…Expiry` (P4), `…RowAndDigest` (P5 — the no-statement legs proved on a store over closed pools: a refused shape answers its refusal, a well-formed id the store's failure), `…SweepRidesTheMint` (P10), `…TouchThrottle` (P11), `…NilAnswer` (P12 + D1's id-less GET), `…FailClosed` (P14), `…NoLogs` (P15 — STRENGTHENED at M15's survival: every store line a session id could ride, the unknown and malformed refusals included). `~/.tmp-ci/mcp-session-logs/impl/70-final-mcp.log`: the whole package 21 PASS, 0 FAIL, 0 SKIP. Mutants red on their pins' own lines (`~/.tmp-ci/mcp-session-logs/mutants/00-summary-all.log`): M1, M3, M4, M4b, M5, M5b, M5c, M8, M10, M10b, M11, M12, M14, M15.
- [x] 2.3 The Postgres leg (P17): a `startPG`-shaped helper in the mcp
  tests (a copy of `internal/auth/oidc_state_pg_test.go`'s: testcontainers
  `postgres:17-alpine`, `db.Open`, `Migrate`, skip without docker); P1,
  P3, P5 and P10 on it — P1's mint runs through the rebind adapter.
  EVIDENCE: `session_store_pg_test.go`; its skip line when docker is
  absent; CI's leg runs it; M17 (`WithTx` bare) red there.
  IMPL (2.3): `internal/mcp/session_store_pg_test.go` (`startPG`, the auth helper copied): `TestMCPSessionStorePostgres` — P1, P3, P5, P10 (the total removed by one batch of 500 is the pin, which 500 the engine picks is not) — PASS on docker (`70-final-mcp.log`, 3.57s); M17 (`WithTx` bare) red there (`mutants/M17.log`: "syntax error at or near"). This leg also caught the test helpers' own hand SQL: `insertSession`/`sessionRow` now go through `d.Rebind`, as every hand-written query in the house.
## 3. The transport and the mount (design §2, §3; P2, P6, P13)

- [x] 3.1 `internal/mcp/hosted.go`: `HostedConfig` gains the store
  (`Sessions *MCPSessionStore`; a NIL store passes a REFUSING resolver —
  never a nil resolver, which the library turns into its stateless manager
  that validates every id: design §2); `NewHosted` passes
  `mcpserver.WithSessionIdManagerResolver(store.Resolver())`
  IN PLACE OF `WithStateful(true)` and keeps `WithSessionIdleTTL(ttl)`;
  THE REDACTING LOGGER (D2): `mcpserver.WithStreamableHTTPLogger(slog.New(...))`
  over `cfg.Log` (or `slog.Default()`) with a `slog.Handler` whose `Handle`
  drops the attributes `session` and `sessionID` and whose `WithAttrs` and
  `WithGroup` return the wrapper — the transport's sweeper logs `Sweeping
  expired session` with the id VALUE, and no line may carry it; the
  header's "Session lifecycle" paragraph and the file comment's
  "Multi-instance scale-out would revisit this" are rewritten to the
  store (design §8); the boot line gains `session_store=database`.
  `grep -rc "WithStateful" internal/mcp` is 0.
  EVIDENCE: `hosted.go`; `TestMCPHostedNewHostedSmoke` green;
  `TestMCPHostedBootLineNamesTheStore` (the key);
  `TestMCPHostedLoggerRedactsSessionId` (the handler drops both names).
  IMPL (3.1): `internal/mcp/hosted.go`: `HostedConfig.Sessions`; `WithSessionIdManagerResolver` in place of the stateful option (`grep -rc "WithStateful" internal/mcp` = 0 — the two comments that named it reworded); `WithSessionIdleTTL` kept; the REDACTING LOGGER — `redactSessionAttrs` over `cfg.Log`'s handler through `WithStreamableHTTPLogger` (`session`/`sessionID` dropped at the top level, in groups, through WithAttrs — dropped before baking — and after WithGroup), its unit pin `TestMCPHostedLoggerRedactsSessionId`; the header rewritten (the superseded decision recorded); the boot line `session_store=database` (`none` without a store), `TestMCPHostedBootLineNamesTheStore`. `70-final-mcp.log`: PASS.
- [x] 3.2 `internal/server/middleware_auth.go` (one field) and `routes_mcp.go`:
  `Options.MCPIdleTTL` (the test seam beside `MCPSessionRatePerMin`; `<= 0` =
  `DefaultIdleTTL`) and `routesMCP` builds the store over `s.db`
  (`NewMCPSessionStore(s.db, s.opt.MCPIdleTTL)`) with the SAME value handed
  to `HostedConfig.IdleTTL` — one TTL, both sweepers; the store is handed
  to `NewHosted`; the gate order comment gains one clause (the session is
  read only inside the transport, after the probe and the bucket).
  EVIDENCE: `middleware_auth.go`, `routes_mcp.go`; the server pins (§4) green.
  IMPL (3.2): `internal/server/middleware_auth.go` (`Options.MCPIdleTTL`, the one field) and `routes_mcp.go` (`NewMCPSessionStore(s.db, s.opt.MCPIdleTTL)` handed to `NewHosted` with the same `IdleTTL`; the gate-order comment's clause; the header's session paragraph). `71-final-server-mcp.log`: the server pins green.
- [x] 3.3 `internal/mcp/hosted_test.go`: the nil-answer pin (P12's
  transport half: `NewHosted`'s resolver answers a non-nil manager for a
  nil request whose `Terminate` deletes nothing) and the standing pins
  untouched.
  EVIDENCE: `./devtool test 'MCPHosted' internal/mcp` green.
  IMPL (3.3): `internal/mcp/hosted_test.go`: `TestMCPHostedTransportSweepDeletesNoRow` (the transport's own sweep asks the bookkeeping manager, the row stands, its line carries no id — the unit shape of P8 and P15) and `TestMCPHostedNilStoreRefusesEverySession` (P14's transport half: no id issued, every id 404, never the stateless manager); the standing pins untouched. `70-final-mcp.log`: PASS.
## 4. The server pins (design §4; P2, P3, P6, P7, P8, P13, P14)

- [x] 4.1 `internal/server/it_mcp_session_test.go` (new): the replica
  rig — two `server.NewWithOptions` over one `*db.DB` and two
  `httptest.Server`s from the `newMCPEnvOpts` shape; P2 THE SERVER'S
  REPLICA PIN (initialize on A; `tools/list` on B with the id; `GET /mcp`
  on B with the id → 200 `text/event-stream`) — M2, M2b red; P3 TERMINATED
  EVERYWHERE (DELETE on A; 404 on B and A; the row gone; a never-issued id
  → 2xx) — M3 red at the wire; P6 THE GATE ORDER (an unauthenticated POST
  with a well-formed id → the API's 401 and zero store reads; a drained
  pre-auth bucket → 429 and zero reads — the store's read counter seam) —
  M6 red; P7 NO AUTHORITY IN THE ROW (a session minted under the admin
  token, presented on B with a viewer PAT → `mute_case` refused 403) — M7
  red; P8 THE MEMORY SWEEP ENDS NO LIVE SESSION (`IdleTTL` = 2s; the
  session kept in use on B for 3× the TTL; B's calls 200, the row stands)
  — M8 red; P13 THE STANDING PINS green unchanged; P14's server leg (a
  mint under a failed write pool: no session header, no row, an Error
  line; the next message 400) — M14 red; P15's SERVER leg (`IdleTTL` 2s, a
  session swept by the transport's own sweep, the capturing handler sees
  no line carrying the id value) — M15b (the wrapper removed) red; D1 at
  the wire (an authenticated session-less `GET /mcp` → 200
  `text/event-stream`, the row count unchanged) — M5c red.
  EVIDENCE: `./devtool test 'MCPHosted' internal/server` green; each named
  mutant red under the logs dir.
  IMPL (4.1): `internal/server/it_mcp_session_test.go`: the two-server rig `newMCPReplicaEnv` (two `server.NewWithOptions` over one `*db.DB`, two `httptest.Server`s, the capturing default logger installed before construction, the bootstrap absorber; the pins speak the session era, `2025-11-25`): `TestMCPHostedSessionServedAcrossReplicas` (P2 + D1's id-less GET at the wire + the boot line), `…TerminatedEverywhere` (P3, the never-issued and session-less DELETEs 2xx), `…GateOrder` (P6: the 401 and the authenticated 429 with zero reads), `…CarriesNoAuthority` (P7), `…ReplicaSweepEndsNoLiveSession` (P8), `…MintFailsClosed` (P14's server leg), `…TransportSweepLogsNoSessionId` (P15's server leg). `~/.tmp-ci/mcp-session-logs/impl/71-final-server-mcp.log`: 23 PASS (7 new + the 16 standing MCP and OIDC pins of P13). Mutants red at the wire: M2, M2b, M5c, M6 ("store reads after the 401 = 1"), M8 ("tools/list on B = 404 at call 11"), M14, M15b.
## 5. The docs (design §8; P18; the `docs` delta's scenarios)

- [x] 5.1 `docs-site/docs/self-hosting/kubernetes.md`: the MCP bullet, the
  count's clause and the reader scenario per the `docs` delta's first
  requirement — no session affinity remains; the page cites
  `(*MCPSessionStore).Generate` and `.Validate` in
  `internal/mcp/session_store.go`.
  EVIDENCE: the page; `grep -rc "keeps its sessions in memory" docs-site/docs/self-hosting`
  is 0; `grep -rc "session affinity for the hosted MCP" docs-site/docs/self-hosting`
  is 0.
  IMPL (5.1): `docs-site/docs/self-hosting/kubernetes.md`: the MCP bullet, the count's clause per the delta; `grep -rc "keeps its sessions in memory" docs-site/docs/self-hosting` = 0; `grep -rc "session affinity for the hosted MCP" …` = 0; `WithStateful` = 0 under `docs-site/docs`.
- [x] 5.2 `docs-site/docs/self-hosting/serverless.md`: the MCP clause per
  the delta's second requirement — the sessions are database rows any
  instance serves; neither state needs affinity.
  EVIDENCE: the page; the same greps.
  IMPL (5.2): `docs-site/docs/self-hosting/serverless.md`: the MCP clause per the delta (no session affinity, for it or for single sign-on); the same greps = 0.
- [x] 5.3 `docs-site/docs/self-hosting/auth.md`: "The hosted MCP endpoint
  keeps its sessions in the database too" replaces the sentence that
  deferred to this change (design §8).
  EVIDENCE: the page; `grep -rc "until its own change lands" docs-site/docs/self-hosting`
  is 0.
  IMPL (5.3): `docs-site/docs/self-hosting/auth.md`: the sentence replaced ("keeps its sessions in the database too, so neither needs session affinity"); `grep -rc "until its own change lands" docs-site/docs/self-hosting` = 0. `developers/mcp.md`'s session sentence (30 minutes, DELETE) stays true.
- [x] 5.4 The docs build: `dev docs` green with the three pages (the
  handbook's link check included).
  EVIDENCE: `dev docs`' log under the logs dir.
  IMPL (5.4): `~/.tmp-ci/mcp-session-logs/impl/50-dev-docs-build.log`: `dev docs build` rc 0 (a PRIVATE `docs-site/node_modules` install — the recipe's own guard refuses a symlink; the docs build lock, not the compile slot; the generated artifacts are ignored, the tree stays inside the zone).
## 6. The lane's gates (the lane-worker skill)

- [x] 6.1 `dev build` green; the focused families green: `./devtool test
  'MCPSessionStore\|MCPHosted' internal/mcp`, `./devtool test 'MCPHosted'
  internal/server`, `./devtool test 'Upgrade00064\|Sqlc\|TenancySchemaGates\|Migration'
  internal/db`; every named mutant of design §4 red with its log.
  IMPL (6.1): `~/.tmp-ci/mcp-session-logs/impl/60-dev-build.log`: `dev build` rc 0 (slot 1). The focused families on the finished tree: `70-final-mcp.log` (internal/mcp, 21 PASS), `71-final-server-mcp.log` (internal/server's MCP + OIDC family, 23 PASS), `72-final-db.log` (internal/db, 9 PASS, both Postgres legs on docker). Every named mutant red on its pin's own assertion, none on the compiler, each reverted byte for byte with a sha256 check: `~/.tmp-ci/mcp-session-logs/mutants/00-summary-all.log` (M1–M17, 23 runs; `run_mutants.py` is the runner). Two mutants were first red for the WRONG reason (a build failure: M2, M2b, M5, M15b on the way) and were rewritten to compile; M15 SURVIVED its first run and the pin was strengthened — the reviewer's law, applied to my own pin.
- [x] 6.2 `dev check` (the lane gate) green; `./devtool typos` at or under
  the dictionary's count; `bash scripts/check-vocabulary.sh` over the
  tree and the untracked files; `bash scripts/check-org-scope.sh` green.
  IMPL (6.2): NOT `dev check` wholesale: its lane tier is the whole `_ci` gate (fmt's tree-wide `gofmt -w`, the web vitest suite, tier-2 tests, the thin build) — the committed-tree check the master runs once after the final review (A17; the lane-worker BOX: whole-package runs are the quiet window's), and `web/src`'s diff is empty (A18). The lane's gates instead: gofmt over the zone (`80-gofmt.log`, clean), `check-org-scope.sh` (`81-org-scope.log`, PASS), `sqlc diff` (`82-sqlc-diff.log`, rc 0), `./devtool typos` (`83-typos.log`, OK at the dictionary's 2), the vocabulary gate over the tree and the untracked files (`84-vocab.log`, clean).
- [x] 6.3 `dev lint` ONCE, at the very end; its log under the logs dir.
  IMPL (6.3): `dev lint`, the first run at the very end: 6 issues, all on the lane's own files (`~/.tmp-ci/mcp-session-logs/impl/90-dev-lint.log`: bodyclose ×2, rowserrcheck, sqlclosecheck in the tests; contextcheck ×2 on the two `detach` call sites — the design's own D5 ruling, marked with reasoned `//nolint:contextcheck` directives in the house's offline.go style, the directive guard green); the second run after the fixes: 0 issues (`91-dev-lint-rerun.log`).
- [x] 6.4 The handoff report: the files-touched list COMPLETE, the
  spec-silent decisions recorded for review, the pre-existing failings
  attributed with proof, `web/src`'s diff empty (A18).
  IMPL (6.4): The handoff report (the lane's message): the files-touched list COMPLETE, the spec-silent decisions recorded, `web/src`'s diff empty (A18), no pre-existing failing met in the touched families.
