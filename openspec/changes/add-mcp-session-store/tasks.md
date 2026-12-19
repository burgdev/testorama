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

## 1. The migration and sqlc (design §3, §7; P9)

- [ ] 1.1 `internal/db/migrations/00064_mcp_sessions.sql`: ONE portable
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
- [ ] 1.2 `internal/db/queries/mcp_sessions.sql`: the five queries of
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
- [ ] 1.3 `internal/db/upgrade_00064_test.go`: the shape after Up on both
  engines (the table, the index by name, the three columns' NOT NULLs in
  the design's order, the primary key on the digest alone), nothing left
  after Down, the up/down cycle green (`TestMigrationUpDownUpCycle`
  stands); `TestMigrationsCoverAllStaticallyReferencedTables` green with
  the generated queries' references. The Postgres half takes
  `upgrade_00063_test.go`'s container helper (skips without the docker
  socket; CI's R10 guard keeps it honest).
  EVIDENCE: the test file; `./devtool test 'Upgrade00064\|Sqlc\|Migration'
  internal/db` green; M9 red.
- [ ] 1.4 `internal/db/orgs_stamp_test.go`: `mcp_sessions` joins
  `stampExempt` with its reason paragraph in the file's style (design
  §6.4: an operator principal has no org; the row holds no tenant data and
  no authority; a transport handle must not refuse the org census; its
  queries carry the `tenancy: global` marker; its Down drops it whole) —
  PR #47's lesson.
  EVIDENCE: `./devtool test 'TenancySchemaGates' internal/db` green on
  SQLite (and Postgres under docker); M9b red without the entry (the
  gate's own message).

## 2. The store (design §2, §3, §5; P1, P3, P4, P5, P10, P11, P12, P14, P15)

- [ ] 2.1 `internal/mcp/session_store.go` (new): `MCPSessionStore`,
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
- [ ] 2.2 The store pins (`session_store_test.go`, SQLite through a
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
- [ ] 2.3 The Postgres leg (P17): a `startPG`-shaped helper in the mcp
  tests (a copy of `internal/auth/oidc_state_pg_test.go`'s: testcontainers
  `postgres:17-alpine`, `db.Open`, `Migrate`, skip without docker); P1,
  P3, P5 and P10 on it — P1's mint runs through the rebind adapter.
  EVIDENCE: `session_store_pg_test.go`; its skip line when docker is
  absent; CI's leg runs it; M17 (`WithTx` bare) red there.

## 3. The transport and the mount (design §2, §3; P2, P6, P13)

- [ ] 3.1 `internal/mcp/hosted.go`: `HostedConfig` gains the store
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
- [ ] 3.2 `internal/server/middleware_auth.go` (one field) and `routes_mcp.go`:
  `Options.MCPIdleTTL` (the test seam beside `MCPSessionRatePerMin`; `<= 0` =
  `DefaultIdleTTL`) and `routesMCP` builds the store over `s.db`
  (`NewMCPSessionStore(s.db, s.opt.MCPIdleTTL)`) with the SAME value handed
  to `HostedConfig.IdleTTL` — one TTL, both sweepers; the store is handed
  to `NewHosted`; the gate order comment gains one clause (the session is
  read only inside the transport, after the probe and the bucket).
  EVIDENCE: `middleware_auth.go`, `routes_mcp.go`; the server pins (§4) green.
- [ ] 3.3 `internal/mcp/hosted_test.go`: the nil-answer pin (P12's
  transport half: `NewHosted`'s resolver answers a non-nil manager for a
  nil request whose `Terminate` deletes nothing) and the standing pins
  untouched.
  EVIDENCE: `./devtool test 'MCPHosted' internal/mcp` green.

## 4. The server pins (design §4; P2, P3, P6, P7, P8, P13, P14)

- [ ] 4.1 `internal/server/it_mcp_session_test.go` (new): the replica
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

## 5. The docs (design §8; P18; the `docs` delta's scenarios)

- [ ] 5.1 `docs-site/docs/self-hosting/kubernetes.md`: the MCP bullet, the
  count's clause and the reader scenario per the `docs` delta's first
  requirement — no session affinity remains; the page cites
  `(*MCPSessionStore).Generate` and `.Validate` in
  `internal/mcp/session_store.go`.
  EVIDENCE: the page; `grep -rc "keeps its sessions in memory" docs-site/docs/self-hosting`
  is 0; `grep -rc "session affinity for the hosted MCP" docs-site/docs/self-hosting`
  is 0.
- [ ] 5.2 `docs-site/docs/self-hosting/serverless.md`: the MCP clause per
  the delta's second requirement — the sessions are database rows any
  instance serves; neither state needs affinity.
  EVIDENCE: the page; the same greps.
- [ ] 5.3 `docs-site/docs/self-hosting/auth.md`: "The hosted MCP endpoint
  keeps its sessions in the database too" replaces the sentence that
  deferred to this change (design §8).
  EVIDENCE: the page; `grep -rc "until its own change lands" docs-site/docs/self-hosting`
  is 0.
- [ ] 5.4 The docs build: `dev docs` green with the three pages (the
  handbook's link check included).
  EVIDENCE: `dev docs`' log under the logs dir.

## 6. The lane's gates (the lane-worker skill)

- [ ] 6.1 `dev build` green; the focused families green: `./devtool test
  'MCPSessionStore\|MCPHosted' internal/mcp`, `./devtool test 'MCPHosted'
  internal/server`, `./devtool test 'Upgrade00064\|Sqlc\|TenancySchemaGates\|Migration'
  internal/db`; every named mutant of design §4 red with its log.
- [ ] 6.2 `dev check` (the lane gate) green; `./devtool typos` at or under
  the dictionary's count; `bash scripts/check-vocabulary.sh` over the
  tree and the untracked files; `bash scripts/check-org-scope.sh` green.
- [ ] 6.3 `dev lint` ONCE, at the very end; its log under the logs dir.
- [ ] 6.4 The handoff report: the files-touched list COMPLETE, the
  spec-silent decisions recorded for review, the pre-existing failings
  attributed with proof, `web/src`'s diff empty (A18).
