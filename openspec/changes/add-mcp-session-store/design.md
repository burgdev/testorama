# Design: add-mcp-session-store

An access change, read from the code at `main` `9c0f69d3`: the hosted transport
(`internal/mcp/hosted.go`: `NewHosted`, `HostedConfig`, `DefaultIdleTTL`), its mount
(`internal/server/routes_mcp.go`: `routesMCP`, `handleMCP`, `mcpAuthorize`), the assembly it serves
(`internal/mcp/server.go`: `assemble`), mcp-go v1.10.0 in the module cache (`server/streamable_http.go`,
`streamable_http_handle.go`, `session.go`, `server.go`, `protocol.go` — every claim below read from
that source), the landed sign-in state as the house idiom (`internal/auth/oidc_state.go`, migration
`00063`, `stampExempt`, `scripts/check-org-scope.sh`), the sessions store's touch
(`(*SessionStore).touchLastUsed`), the org census (`(*Store).DeleteOrg`, `internal/orgs/orgs.go`) and
the pages that state the truth. No server was started for this spec. The brief's asks are carried in
the proposal; this design decides what they left silent and says why (§6, §10).

## 1. The state as it stands, and the library's real seams

THE MOUNT'S GATE ORDER (`handleMCP`): the auth probe (`mcpAuthorize`) FIRST — the middleware resolves
the credential through `GET /api/v1/me` in process and its own response is replayed byte-for-byte on
failure — then the rate bucket (keyed `session:<id>` once the client carries one, `ip:` before), then
the transport with the caller bound into the context; the transport reads the session id only inside
its handlers. A fabricated id is 404'd by the transport; an unauthenticated request never reaches it.

WHAT `WithStateful(true)` DOES: it installs mcp-go's `InsecureStatefulSessionIdManager` — two
process-local `sync.Map`s (`sessions`, `terminated`) behind the library's `SessionIdManager` interface
(`Generate`, `Validate`, `Terminate` — the proposal carries the signatures). An id minted by one
process is "session not found" on another. THE LIBRARY HAS THE SEAM: `WithSessionIdManager(manager)`
and `WithSessionIdManagerResolver(resolver)` are public `StreamableHTTPOption`s; the sibling's §7
recorded it in-process ("only its `EventStore` is pluggable") — corrected here and in §8.

THE RESOLVER'S CONTRACT (`SessionIdManagerResolver`): "resolves a SessionIdManager based on the HTTP
request. Implementations must handle a nil r, which may be passed from non-request contexts such as
the session idle TTL sweeper." `resolveSessionIdManager` (`streamable_http_handle.go`) returns the
cached `s.sessionIdManager` when the resolver is the library's `*DefaultSessionIdManagerResolver`,
and `NewStreamableHTTPServer` sets that cache ONLY for that type; with any other resolver every
handler asks it with the request (`asHTTPRequest` returns the ORIGINAL `*http.Request` through
`ServeHTTP`, context included), and `sweepExpiredSessions` and `CloseSessions` ask it with nil — a
documented, typed distinction between a client's request and this replica's own bookkeeping.

WHAT A SESSION OBJECT IS: `handlePost` comments it — "The session is ephemeral. Its life is the same
as the request." For a non-initialize message it loads `s.server.sessions`, then `activeSessions`,
and failing both CREATES an ephemeral one (`newSession`): a validated id with no local state is served
by design — the library's own default manager (`StatelessGeneratingSessionIdManager`) relies on it.
`(*streamableHttpSession).Initialize` is empty and `Initialized` returns true unconditionally;
`handleInitialize` stores the client info, capabilities and version on the object, and nothing on the
HTTP transport reads them back (the version rides the request HEADER: `rejectUnsupportedProtocolVersion`,
`detectRequestEra`; `RequestProtocolVersion`'s three consumers test only `IsModernProtocol`, "" alike).
Nothing a session object holds needs to survive its request. THE MODERN ERA: a request declaring
protocol version 2026-07-28 or later has no protocol session (`detectRequestEra`,
`streamable_http_modern.go`): nothing is minted, validated or echoed, GET and DELETE answer 405 — no
row, no sweep, no replica question; the pins speak the session era.

WHAT TESTORAMA USES of the session-bearing features: nothing. `assemble` registers a static
inventory (no `list_changed`), prompts, no hooks; a grep over `internal/mcp` and `internal/server` finds
none of the notification, session-tool, sampling, elicitation, roots, log-level, owner or event-store
calls — only the two options in `NewHosted`. The listening GET stream carries nothing (no
server-initiated message exists). The in-process maps were the whole of what the stateful option
contributed; replacing the manager replaces the registry.

THE LIBRARY'S SWEEP TODAY (`startSessionSweeper`, every `max(TTL/2, 1s)`) ends, over its own
`sessionLastActive` map (`touchSession` on each message and GET it serves), every session idle on
THIS replica for the TTL: `closeDone` on a live GET stream, `mgr.Terminate(id)` resolved with nil,
`cleanupSessionState` (the registry, the active map, the per-session stores, the last-active entry).
Its `recover` sits OUTSIDE the loop — a panic inside ends its sweeps for the process's life. A
MEMORY sweep; under `WithStateful(true)` also the registry's terminator, which is why §2 re-points it.

## 2. The seam: the store behind the resolver

THE STORE (`internal/mcp/session_store.go`, `MCPSessionStore` over `dbqueries` on both pools —
`dbqueries.NewRebind(d.Read, d.Rebind)` for the reads, `d.Write` for the writes; built by `routesMCP`
as `NewMCPSessionStore(d, ttl)`, `ttl <= 0` = `DefaultIdleTTL`, the SAME value it hands
`HostedConfig.IdleTTL`, from the new `Options.MCPIdleTTL` beside `MCPSessionRatePerMin` in
`internal/server/middleware_auth.go` — one TTL, both sweepers) implements the library's interface
THROUGH ITS RESOLVER: `(*MCPSessionStore).Resolver()` answers `mcpserver.SessionIdManagerResolver`,
and `NewHosted` passes it as `WithSessionIdManagerResolver` IN PLACE OF `WithStateful(true)`.
`WithSessionIdleTTL(ttl)` STAYS: the transport keeps sweeping its own memory. THE TRANSPORT'S OWN
LOG LINE: its sweeper logs `Sweeping expired session` with the id VALUE at Info through
`slog.Default()` — Testorama's handler — and its sampling-RESPONSE error carries the id INSIDE
`err` for any authenticated client posting a response with its own live id (code review round 1,
D3); `NewHosted` therefore passes `WithStreamableHTTPLogger` a `*slog.Logger` over a `slog.Handler`
that drops the attributes `session` and `sessionID` and scrubs the id's VALUE from every other
attribute's text (an `error` is `KindAny`), every group and the message (the library's other,
`mcp.session.id`, fires only under `WithLogger`, `WithTracer` or the tool rate limiter, none set;
`WithAttrs` and `WithGroup` return the wrapper), and P15 gains its server leg: TTL 2s, a session
swept by the transport and a sampling response posted with a live id, no captured line carries
the id value — M15b the wrapper removed, M15c the value scrub dropped.
THE TWO ANSWERS:

- A REQUEST → a request-bound manager holding the request's context (`r.Context()`), its method and
  session header: `Generate` mints and writes the row — on an initialize; a GET carrying no session
  id is answered "" (§3's MINT, the anonymous stream); `Validate` reads it; `Terminate` deletes it
  unconditionally — this is the client's `DELETE /mcp` (`handleDelete` is the only request path
  that calls it).
- NIL → the BOOKKEEPING MANAGER, never nil: `Terminate` deletes nothing (it answers `(false, nil)`);
  `Generate` and `Validate` are never called on it and answer "" and an error. A nil answer would
  panic the sweeper goroutine on `mgr.Terminate` and, its recover being outside the loop, end the
  replica's memory sweeps for good — P12 pins the non-nil.

NO STORE, NO SESSION: `NewHosted` built with a nil store passes a REFUSING resolver — never the nil the
library would turn into its `StatelessSessionIdManager` (`WithSessionIdManagerResolver(nil)` installs
it, and it validates EVERY id: a fail-open stateless server) — whose every `Validate` errors and every
`Generate` answers "": no session served, none issued (P14's nil-store leg); NO memory fallback exists.

THE DIVISION OF LABOUR: the library keeps the ephemeral session object per request, the listening stream
per GET, the header's issuance and the 404/400 shapes, and sweeps ITS memory on the TTL per replica;
the store owns the registry — which ids are live, everywhere. A replica's sweep asks with no request
and deletes no row: a session last seen on A an hour ago but in use on B is left alone by A's sweep,
which frees only its own memory (B serves it from B's ephemeral object, P8) — without the split A's
map, which knows only A's traffic, would end it. A `DELETE` on one replica cleans that replica alone:
a listening stream the session holds open on another stays open, inert (no server-initiated message
exists), until that replica's own sweep closes it; and a replica's `Shutdown` deletes no row, so a
full restart keeps live sessions for the rest of their TTL where today it ends them.

`WithSessionOwner` is NOT set (as today): the library's owner records are "process-local;
multi-instance deployments must route a session's requests to the instance that created it" — it would
refuse on B every session A minted; the credential per request is the session's whole authority (§3).

## 3. The row, the id, the lifecycle

THE TABLE `mcp_sessions` (migration `00064`, ONE portable file — SQLite and Postgres; the
fresh-schema policy keeps Down a plain `DROP TABLE`):

| column | shape | holds |
|---|---|---|
| `id_hash` | `TEXT NOT NULL PRIMARY KEY` | the hex SHA-256 of the session id — the id itself is never stored |
| `created_at` | `BIGINT NOT NULL` | unix ms, the mint |
| `last_seen_at` | `BIGINT NOT NULL` | unix ms, the mint and the touches — the idle clock |

One index, `ix_mcp_sessions_last_seen` on `last_seen_at` (the sweep's range). NOT NULL on the key too
(SQLite's non-integer PRIMARY KEY does not imply it). No CHECK constraint (a violation's DETAIL would
print the row). A row is ~110 bytes; a million with their index are in the low hundreds of MB. NO TENANT
COLUMN (§6.4): GLOBAL by ruling — `stampExempt` carries it with its reason
(`internal/db/orgs_stamp_test.go`), every query the `-- tenancy: global -- <reason>` marker
(`check-org-scope.sh`).

WHAT IS NOT IN THE ROW, AND WHY: no credential (it rides every request and the middleware resolves it
— a stored copy would be a stale authority snapshot, the one thing a session must never hold); no
scopes (resolved per request from that credential — `TestMCPHostedCallerScopesEnforced` pins it); no
principal (nothing reads it: the session gates nothing by principal, every call is attributed by the
API's own audit rows with the real peer address through `selfClient`, and a revoked credential already
fails the NEXT `/mcp` request — `TestMCPHostedRevocationIsImmediate`); no client IP (no per-IP cap
exists, §5); no client info or protocol version (the request's header carries the version, §1). THE
SESSION HOLDS NO AUTHORITY: presented with another valid credential it acts as that credential.

THE ID: `mcp-session-` + 32 bytes of `crypto/rand` as base64url (43 chars, 256 bits), minted by the
store — the library's prefix (the transport's convention; the MCP specification calls the id opaque)
at the secrets class's entropy floor (`assertSecretShape`'s 32 bytes). The id is NOT a bearer secret
under the class law — it authenticates nothing (the mount authenticates first; P6) — but it travels
in a header like one and the floor is free. THE DIGEST AT REST is the bare SHA-256 (the shape of
`auth.DigestToken`, the sign-in state's `OIDCStateDigest` precedent): a 256-bit random has no
dictionary, and the pepper guards values that ARE authority. A reader of the table holds no live
handle's preimage; a holder of a handle still needs a credential.

THE LIFECYCLE:
- MINT (`Generate`, on the initialize ALONE — a `GET /mcp` carrying no session id also asks the
  request-bound manager (`handleGet`) and is answered "": its id is never sent to the client, so
  nothing is written; the library serves the anonymous stream it serves a stateless server): ONE
  write transaction on the write pool (`Write.BeginTx`): the batched sweep `DELETE … WHERE id_hash IN
  (SELECT id_hash … WHERE last_seen_at <= now − ttl LIMIT 500)`, then the insert (`created_at =
  last_seen_at = now`), both through a private `DBTX` adapter over the `*sql.Tx` applying `d.Rebind`
  (the sibling's `txRebindDB`, copied; never `(*Queries).WithTx` bare — a `?` would reach pgx
  un-rebound; lifting the adapter to `internal/db` widens the zone). A store failure (or a
  primary-key collision, 2⁻²⁵⁶) logs at Error and answers "" — the transport then issues NO session
  id (the failure shapes below).
- VALIDATE (`Validate`, on every non-initialize message and on a GET that carries an id): an id of
  another shape (prefix, length, alphabet) is refused BEFORE any read — junk never reaches the
  database; then ONE read by primary key on the read pool. Not found → an error (the transport's
  404 "Invalid session ID"). Found and `now − last_seen_at >= ttl` → the 404 is answered at once and
  the row's delete runs DETACHED, the touch's shape (below): never on the request path, which must
  not wait on the single writer for a delete the answer does not need; a failed delete is a Warn,
  the refusal stands. Found and fresh → valid, and if `now − last_seen_at >= ttl/6`, a touch.
- TOUCH: `UPDATE … SET last_seen_at = now WHERE id_hash = ?` on the write pool, DETACHED — a
  goroutine under `context.WithTimeout(context.Background(), 5s)`, not `WithoutCancel(ctx)`: the
  transport's request context carries the caller's bearer (`WithCaller`) and a detached statement
  needs none of its values (`touchLastUsed`'s shape minus its values; a failed touch logs a Warn).
  Best effort: the row is the throttle, so two replicas may touch once each at the boundary and a
  lost touch costs nothing against a TTL six times the interval; no in-memory map, no bound, no
  forget (the row IS the map, shared by every replica).
- TERMINATE (`Terminate`, the client's `DELETE`): the shape check first — the empty id a
  session-less `DELETE /mcp` presents, junk — answers `(false, nil)` with no statement (the
  transport's 200); then ONE delete by primary key, unconditional, idempotent (an unknown id
  affects zero rows and answers `(false, nil)`, as the library's own manager answers). NO
  TOMBSTONE: the library's `terminated` map (never cleaned) is not reproduced; an ended id and a
  never-issued id answer the same 404 — the MCP specification asks 404 and a new initialize for
  both, and no oracle of "was this id ever issued" remains. A failed delete is an error → the
  transport's 500 "Session termination failed", the row kept for the client's retry.

THE FAILURE SHAPES, fail closed: the seam gives `Generate` and `Validate` no error path to a 5xx (the
library maps every `Validate` error to 404, every `Terminate` error to 500, and writes the initialize's
200 itself). A failed mint therefore answers the library's SESSION-LESS shape — a 200 initialize with
no `Mcp-Session-Id` — and the client's next message, carrying no id, is 400 "Missing session ID"; a
failed read is the 404. Both are logged at Error with the store's error class, never a session's value;
nothing is honoured from memory — there is NO fallback (P14). In practice the auth probe reads the same
database first and answers the middleware's own 500 under an outage; the session-less initialize needs
a write-only failure (a read-only replica, a full disk).

## 4. The pins and their mutants (A4: behaviour, not mechanics)

Store pins in `internal/mcp` (`session_store_test.go`, SQLite through a `testDB` helper — the auth
tests' shape); P1, P3, P5 and P10 also on Postgres through the house's container helper (testcontainers,
`Migrate`, skip without the docker socket); P9 in `internal/db` on both engines; the server pins in
`internal/server/it_mcp_session_test.go`. THE REPLICA SIMULATION: at the store, two stores over one
`*db.DB`; at the server, two `server.NewWithOptions` over one `*db.DB` and two `httptest.Server`s —
the honest shape, the second transport's memory empty of the first's sessions.

| # | the pin (where) | reds when |
|---|---|---|
| P1 | THE REPLICA PIN (`internal/mcp`): `Generate` on store A; `Validate` on store B → valid; `Terminate` on B → `Validate` on A refused | M1 the store answering from a process-local map (or writing on first read) |
| P2 | THE SERVER'S REPLICA PIN (`internal/server`): initialize on server A (the header issued, the row present), `tools/list` on B with the id → 200 and the tool list; `GET /mcp` on B with the id → 200 and a text/event-stream content type, closed by the client; the boot line carries `session_store=database` | M2 `WithStateful(true)` kept (B answers 404); M2b the resolver handing the request path the library's own manager |
| P3 | TERMINATED EVERYWHERE: `DELETE` on A → 2xx; the id on B → 404, on A → 404; the row gone; a DELETE of a never-issued id → 2xx (idempotent) | M3 `Terminate` keeping the row (a memory tombstone) |
| P4 | EXPIRY, the store's `Now` seam (a package var in `internal/mcp`, `auth.Now`'s shape — §6.14's no-import ruling kept): a row idle past the TTL → 404 on either store and the row removed by that presentation (the detached delete landed), with no mint since; a row inside the TTL → valid; the refusal comes back at once under a held writer and the delete lands on release (the detached law, round 1's D4) | M4 the expiry check dropped; M4b the expired row left in place; M4c the delete made synchronous on the request path |
| P5 | THE ROW AND THE DIGEST: after an initialize the row's `id_hash` is the 64-hex SHA-256 of the header's value, never the value; no column holds the value; 1,000 mints → 1,000 distinct ids, each `mcp-session-` + 43 base64url chars; an id of another shape is refused by `Validate` and `Terminate` alike with no statement issued; an authenticated `GET /mcp` with no session id answers 200 `text/event-stream` and the row count is unchanged | M5 the id stored in the clear; M5b a uuid or a short id minted; M5c the resolver minting on the GET |
| P6 | THE GATE ORDER (`internal/server`): an unauthenticated POST with a well-formed id → the API's 401 and the store's read counter at zero; a drained pre-auth bucket → 429 and zero reads | M6 a session read added before the auth probe or the limiter |
| P7 | NO AUTHORITY IN THE ROW (`internal/mcp` + the migration pin): the table has exactly three columns (P9's shape leg); a session minted under the admin token and presented on B with a VIEWER PAT → the write tool refused 403 by the API's scope middleware (the standing per-call law, now across the replica boundary) | M7 a principal or scope column added; the standing scope check bypassed |
| P8 | THE MEMORY SWEEP ENDS NO LIVE SESSION (`internal/server`, `Options.MCPIdleTTL` = 2s so the library's sweep runs each second): initialize on A; keep the session in use on B for 3× the TTL; B's calls stay 200, the row stands; control: the same with the bookkeeping manager made unconditional reds | M8 the nil-request manager deleting (the library's `Terminate` semantics kept) |
| P9 | THE MIGRATION (`internal/db`, `upgrade_00064_test.go`): the table, its three NOT NULL columns and its index after Up on both engines; nothing after Down; the up/down cycle; `stampExempt` carries `mcp_sessions` with its reason so `TestTenancySchemaGates*` pass; `TestSqlcSchemaListIsTheSQLiteView`, `TestSqlcGeneratedIsCurrent` and `check-org-scope.sh` green | M9 the index missing; M9b the exemption missing (the tenancy gate reds — PR #47's `ci`) |
| P10 | THE SWEEP RIDES THE MINT: three expired rows and two live; a mint on another store removes the three, keeps the two; 1,100 expired rows and two mints leave at least one hundred behind (the batch bound) | M10 the sweep statement dropped from the mint; M10b the batch bound dropped |
| P11 | THE TOUCH THROTTLE, the store's `Now` seam (a package var in `internal/mcp`, `auth.Now`'s shape — §6.14's no-import ruling kept): within a sixth of the TTL of the last touch, validates leave `last_seen_at` where it was; past it, the next validate advances it to now — on either store; the detached writes run under `context.Background()` (the source names it, never `WithoutCancel(`; a detached closure sees no caller; at the wire the bearer never reaches a log line through a touch — round 1's D5) | M11 a touch per validate; M11b detach on `WithoutCancel(request)`; M11c the request's context threaded into the detached closure |
| P12 | THE NIL ANSWER (`internal/mcp`): `Resolver().ResolveSessionIdManager(nil)` is non-nil and its `Terminate` deletes no row | M12 a nil manager |
| P13 | THE STANDING PINS untouched and green: `TestMCPHostedSessionLifecycle`, `TestMCPHostedHandshakeAndTools`, `TestMCPHostedCallerScopesEnforced`, `TestMCPHostedRevocationIsImmediate`, `TestMCPHostedSessionRateLimit`, `TestMCPHostedPreAuthRateLimitReplay`, `TestMCPHostedSessionHeaderPin`, `TestMCPHostedNewHostedSmoke`, the MCP OIDC family | any default flipped |
| P14 | FAIL CLOSED (a store over a closed `*db.DB`, a transport built with a NIL store, and at the server a mint under a failed write): `Validate` errors (never a valid verdict), `Terminate` errors, `Generate` answers "" — the nil store's transport refuses every id with 404 and issues none; at the server the initialize carries no session header, no row, an Error line; the next message 400 | M14 a memory fallback minting an id; M14b a nil resolver (the library's stateless manager validating any id) |
| P15 | NO LOGS (`log_secrets_law_test.go`'s capturing handler shape): through a mint, a validate, a terminate, an expiry and a failure, no line carries the id VALUE (the digest may); the SERVER leg (`internal/server`): TTL 2s, a session swept by the transport's own sweep, and a sampling response posted with a live id (the id inside `err`), no captured line carries the id value | M15 a log line carrying the id; M15b the wrapper removed; M15c the value scrub dropped |
| P17 | THE POSTGRES LEG: P1, P3, P5 and P10 on Postgres — the mint's transaction through the rebind adapter | a dialect-only defect; `WithTx` bare (the `$n` syntax error) |
| P18 | THE DOCS: the Kubernetes page's bullet, count and scenario and the serverless page's clause read as the `docs` delta letters; `grep -rc "keeps its sessions in memory" docs-site/docs/self-hosting` is 0 | the old truth left on a page |

## 5. The sweep, the bound, the cost

WHO DELETES EXPIRED ROWS: the read (an expired row presented is refused at once and removed by a
DETACHED delete — the sessions' reaped-on-read precedent) and the next mint (a bounded batch inside
its own transaction, before its insert). NO PERIODIC JOB: every mint first removes a batch, so a
deployment that keeps minting never grows with its mints — the live window plus at most one batch;
one that stops minting keeps at most its last window's rows, inert (a digest and two timestamps). An
ops-registry job would cost a lease, an audit class, the CLI's job list and the docs' job table to
delete rows already bounded — the sibling's own argument. The transport's memory sweep deletes
nothing (§2). The batch is 500: the write-lock hold stays short under SQLite however many rows a
burst left, and any mint rate above two a second drains faster than the limiter lets rows accrue.

NO CAP. The sibling capped live flows (human-paced, and its refusal had a shape: 503); here a mint's
refusal has none but the session-less 200 (§3), so a global cap would turn one hostile burst into
EVERY client's degraded initialize until rows expire — a shared outage bought for nothing: an IP
holding the limiter's bound for a TTL window mints 240 × 30 ≈ 7,200 live rows, so 65,536 is ten such
IPs away. The limiter is the law (240/min per session, the pre-auth per-IP bucket first); the
footprint bounds the rest: the burst that today holds kilobytes of transport memory per session in
process (`newStreamableHttpSession` allocates a 100-slot notification channel and three 10-slot request
channels eagerly) holds ~110 bytes in the table. Per-IP caps would need the IP in the row; none is stored.

THE COST. Per initialize: ONE write transaction (a batched DELETE that usually removes nothing, an
INSERT); a session-less GET costs no write (§3's MINT). Per message: ONE indexed read on the read pool
— the brief's "one read per message" — plus at most ONE detached write per session per sixth of the
TTL (five minutes at the default). Per `DELETE`: one delete by primary key. Per expired presentation:
the read, the 404, a detached delete. Every `/mcp` request already crosses the middleware's own reads
(the session or key lookup) and every tool call the API's own writes; the store adds writes at the
mint rate, the touch rate (one per live session per five minutes) and the termination rate.

SQLITE'S SINGLE WRITER. The mint takes the write lock ONCE (`_txlock=immediate` at BEGIN): the batched
sweep and the insert are one acquisition, so an initialize waits its turn behind ingest under
`busy_timeout` once; the touch and the expiry delete are single autocommit statements OFF the request
path (detached), the termination's delete on the client's `DELETE`. The storage spec's single-writer
laws are obeyed, not changed: no statement is issued on the write pool outside the mint's open
transaction ("The write pool's one connection is never awaited twice"), and no read-pool pragma takes
the lock ("A connection opened under a writer does not stall"). THE CLOCKS: `last_seen_at` is compared
across replicas, so their clocks are assumed within a fraction of the TTL — the sign-in state's
ten-minute budget already makes that assumption, more forgiving at thirty minutes.

## 6. What the facts were silent on: the decisions

1. THE LIBRARY HAS A SEAM (§1, §2): `SessionIdManager` through `WithSessionIdManagerResolver` — no
   fork, no wrapper writer; the sibling's "only its `EventStore` is pluggable" is corrected here and in §8.
2. THE NIL REQUEST IS THE SPLIT (§2): the resolver's documented contract keeps the library's memory
   sweep from ending live sessions at two or more replicas; the bookkeeping manager deletes nothing
   and is never nil (P8, P12).
3. THE ID (§3): the library's prefix, the secrets class's 32-byte floor, the store's own
   `crypto/rand`, a bare SHA-256 at rest (the sign-in state's digest law). The library's uuid v4
   (122 bits) would also be unguessable — the floor is free and forecloses the question for any
   future route that reads a session before a credential. The id is not a bearer secret under the
   class law: it authenticates nothing.
4. THE TABLE IS GLOBAL (§3): no tenant column; `stampExempt` with its reason; `tenancy: global` on
   every query. THE REASON, against the brief's "this one may not be": (a) an operator principal —
   the admin token, auth mode none — has NO org (`Principal.OrgID == ""`, the instance scope), so an
   `org_id NOT NULL` column could only lie with the default stamp; (b) the row holds no tenant data
   and no authority — its tenant resolves per request from the credential, with the standing stamps
   and filters; (c) the purge here is `DeleteOrg`, a refuse-don't-destroy census over every
   `org_id`-FK table: a stamped transport handle would REFUSE an org's deletion for up to thirty
   minutes, while the credential's own rows (login session, key, PAT) already stand in the census —
   when they go, the MCP session is dead on its next request and idles out. The purge reaches the
   session's AUTHORITY at once without touching its row.
5. NOTHING ELSE IN THE ROW (§3): no principal, scopes, IP or client info.
6. NO TOMBSTONE (§3): delete on terminate; one 404 shape.
7. NO CAP (§5): the limiter is the law; a cap's refusal has no shape here.
8. THE TTL STAYS COMPILED: thirty minutes (`DefaultIdleTTL`; the new `Options.MCPIdleTTL` is the test
   seam feeding `HostedConfig.IdleTTL` and the store alike — no config key); the touch interval is a
   sixth of it. `SchemaMinor` STAYS 8 (it versions `testorama.toml` alone; no key is added;
   `schemas/config.{latest,v1}.json` untouched); sqlc's snapshot DOES change (`models.go`, `dev sqlc`).
9. THE TOUCH IS DETACHED AND THROTTLED BY THE ROW (§3): `touchLastUsed`'s shape without its map —
   the row is shared by every replica, so none can disagree about the last touch.
10. THE FAILURE SHAPES ARE THE LIBRARY'S (§3): fail closed, logged, no fallback; a 5xx at a failed
    mint would need a transport fork or a response-writer wrapper — out of proportion to a
    write-only failure the auth probe almost always precedes with its own 500.
11. THE MINT'S TRANSACTION KEEPS THE SWEEP (§3, §5): the sibling's idiom, batched (this table has no cap).
12. NO `storage`, `server-ops`, `security` OR `config` DELTA: the single-writer laws are obeyed, not
    changed; no job joins the registry; no MCP-session requirement lives in the security spec; no key
    ships. The table's laws are this change's `mcp` letter's.
13. THE BOOT LINE "mcp hosted endpoint ready" gains `session_store=database`, keeps `session_idle_ttl`.
14. THE STORE LIVES IN `internal/mcp`: the table is the mcp capability's; the digest is three lines of
    `crypto/sha256` and the clock a `Now` package var (`auth.Now`'s shape — the pins' seam, D6):
    importing `internal/auth` for one function or one var would bind the transport to the auth
    package; the tx adapter is the sibling's, copied.
15. A SESSION-LESS GET MINTS NOTHING (§3's MINT — round 1's D1): the resolver reads the method and the
    session header; a `GET /mcp` carrying no id is answered "" — the library's anonymous-stream path;
    no row nobody can present is written.
16. THE TRANSPORT'S SWEEP LINE IS REDACTED, THE LAW NOT NARROWED (§2 — round 1's D2, the master's
    ruling): a `slog.Handler` through `WithStreamableHTTPLogger` drops the attributes `session` and
    `sessionID`; the id value reaches no log on any replica.
17. THE DETACHED WRITES CARRY NO REQUEST VALUES (§3 — round 1's D4, D5) and the shape check guards
    `Terminate` (D3): the touch and the expiry delete run under `context.Background()` with a
    timeout (the request context carries the caller's bearer); the expiry delete leaves the request
    path, which never waits on the single writer for a delete the 404 does not depend on.

## 7. The migration, sqlc, the legs

- `internal/db/migrations/00064_mcp_sessions.sql`: `-- +goose Up` creates the table and its index,
  `-- +goose Down` drops it; the header in the house voice (the change, the superseded decision, the
  columns' meanings, the global ruling). `sqlc.yaml`'s schema list gains its line after `00063`
  (`TestSqlcSchemaListIsTheSQLiteView` reds until it does).
- `internal/db/queries/mcp_sessions.sql`: `InsertMCPSession` (`:exec`), `GetMCPSession` (`:one`),
  `TouchMCPSession` (`:execrows`), `TerminateMCPSession` (`:execrows`), `SweepMCPSessions`
  (`:execrows`, the batch as a parameter) — `?` placeholders, each with a `-- tenancy: global --
  <reason>` line, ASCII ONLY in the comments and no empty-string literal in a comment line (sqlc
  v1.30.0's byte-offset rewrite). `dev sqlc` regenerates `mcp_sessions.sql.go` and `models.go`
  (`TestSqlcGeneratedIsCurrent` pins the output).
- The number 00064 is claimed at the landing: a lane landing it first renumbers this one.
- `internal/db/orgs_stamp_test.go`: the `stampExempt` entry with its reason in the file's style
  (PR #47's lesson: the tenancy gates red on an unlisted global table).
  `internal/db/upgrade_00064_test.go`: the shape on both engines, Down, the cycle; the Postgres half
  takes `upgrade_00063_test.go`'s container helper.
- The Postgres leg of the store pins: a `startPG`-shaped helper in the mcp tests (a copy of
  `internal/auth/oidc_state_pg_test.go`'s).

## 8. The docs and the superseded decision

- `docs-site/docs/self-hosting/kubernetes.md`: the MCP bullet, the count's clause and the reader
  scenario per the `docs` delta — no session affinity remains; the page cites
  `(*MCPSessionStore).Generate` and `.Validate` in `internal/mcp/session_store.go`.
- `docs-site/docs/self-hosting/serverless.md`: the MCP clause per the delta.
- `docs-site/docs/self-hosting/auth.md`: "The hosted MCP endpoint keeps its sessions in the
  database too" replaces the sentence that deferred to this change (the page's SSO prose rides the
  change's docs section, as the sibling's own subsection did).
- `internal/mcp/hosted.go`'s header: the "Multi-instance scale-out would revisit this" paragraph is
  rewritten to the store; `grep -rc "WithStateful" internal/mcp` is 0.
- THE SUPERSEDED DECISIONS, recorded and never edited in place: the hosted transport's in-process
  registry — `2026-11-03-add-mcp-remote`'s (slice 1), carried unchanged by
  `2026-11-11-add-mcp-remote`, as `hosted.go`'s comment carried it ("Multi-instance scale-out
  would revisit this") — and the sibling's design §7 fact
  ("only its `EventStore` is pluggable"): the archive is history; this design's §1 and §2 supersede
  both. Real termination survives: a deleted row is refused everywhere.

## 9. The zone, the shared files, the order

`internal/db/migrations/00064_mcp_sessions.sql`; `sqlc.yaml` (one line);
`internal/db/queries/{mcp_sessions.sql, *.sql.go, models.go}` (regenerated);
`internal/db/{upgrade_00064_test.go, orgs_stamp_test.go (the one entry and its paragraph)}`;
`internal/mcp/{hosted.go, session_store.go, session_store_test.go, session_store_pg_test.go,
hosted_test.go (the nil-answer pin)}`; `internal/server/{middleware_auth.go (the one Options
field), routes_mcp.go (the store's construction, the boot line), it_mcp_session_test.go}`;
`docs-site/docs/self-hosting/{kubernetes.md, serverless.md, auth.md}`. NOT in the zone:
`openspec/specs/**` (archived later), `openspec/FOLLOWUPS.md` (the master strikes the queue entry
at the landing), `web/**` (A18: the empty diff under `web/src` is the proof), `internal/config/**`,
`schemas/**`, `internal/server/server.go`, `internal/ops/**`, `internal/auth/**` (§6.14).

THE SHARED FILES: three lanes in flight from the same `main`:
- `fix-error-copy-by-kind-everywhere` (`web/src/**`, `web/tests/**`, `web/STYLEGUIDE.md`;
  `routes_oidc.go` named OUT of its zone): no code-file collision. REAL overlap BY FILE at archive:
  its `mcp` delta MODIFYING `OIDC single sign-on on the login plane` and this change's `mcp` delta
  ADDING a requirement both land in `openspec/specs/mcp/spec.md` — disjoint blocks; either archive
  order, the second applies on the first's result — never from one stale base; the sibling's
  own `mcp` delta was the same shape.
- `fix-docs-copy-button-floor` (`docs-site/src/**`: the theme and CSS; its clone has no change dir
  yet): no handbook page; its `docs` delta is to be checked BY NAME at the landing against the two
  requirements this change modifies.
- `fix-key-create-returns-its-prefix` (`internal/auth/store.go`, `routes_admin.go`,
  `routes_users.go`, `login.go`, their tests): no file of this zone (`routes_mcp.go`,
  `middleware_auth.go`, `internal/db`, `internal/mcp`, the three pages).

THE ORDER: this change takes `main` at `9c0f69d3` or later; the master lands by pathspec from a clone
on the CURRENT main, re-reading the board at the landing.

## 10. What the owner rules — RULED for now (the owner may overrule)

1. THE TABLE IS GLOBAL (§6.4): no tenant column, the stamp exemption with its reason — against the
   brief's lean, for the three reasons above (operator principals have no org; the row holds no
   tenant data or authority; the org census must not be refused by a transport handle).
2. THE SEAM IS THE LIBRARY'S RESOLVER (§2): no fork, no wrapper; the nil-request bookkeeping manager
   deletes nothing — the sweep's safety at two or more replicas rests on a documented contract.
3. NO CAP, NO TOMBSTONE, NO PRINCIPAL COLUMN (§5, §3, §6.5): the limiter is the law; one 404
   shape; the session holds no authority.
4. THE ID'S SHAPE (§3): the library's prefix at the 32-byte floor, a bare digest at rest; the TTL compiled.
5. THE FAILURE SHAPES (§6.10): the library's own — session-less 200 at a failed mint, 404 at a
   failed read, 500 at a failed delete — logged, fail closed.
6. ROUND 1 (the master, on the reviewer's probes; §6.15–§6.17): the library's contract as verified
   stands and 1–5 STAND; THE LOG LAW IS NOT NARROWED — the transport's sweep line is redacted at the
   handler (D2); a session-less GET mints nothing (D1); the shape check guards `Terminate` (D3); the
   expiry delete is detached and the detached writes carry no request values (D4, D5).
