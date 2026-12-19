# Proposal: add-mcp-session-store

## Why

THE SOURCE: the docs micro's Kubernetes page (landed as PR #41, updated by PR #47) states the
code's truth — its replica section, verbatim: "with session affinity for the hosted MCP endpoint
alone — a deployment requirement of two or more replicas until its own change lands — while single
sign-on needs none, its state being a database row." The sign-in state's change
(`openspec/changes/archive/2026-12-19-add-oidc-state-store/`, design §7) named this sibling and
ruled it: "RULED (§11.2): a SIBLING, `add-mcp-session-store`; until it lands the pages say that at
two or more replicas single sign-on needs no session affinity while the hosted MCP endpoint still
does." The same section recorded the fact it had: "`internal/mcp/hosted.go` builds the transport
with `WithStateful(true)`: mcp-go's session registry is in-process (only its `EventStore` is
pluggable)". THIS SPEC CORRECTS THAT FACT: the registry is in process today because
`WithStateful(true)` installs the library's in-process manager, not because the library has no
seam — mcp-go v1.10.0 offers `SessionIdManager` and `SessionIdManagerResolver` as public options
(`server/streamable_http.go`: `WithSessionIdManager`, `WithSessionIdManagerResolver`; design §1,
§2), and the database implements them.

THE BRIEF: "the hosted MCP endpoint's stateful session in the database, the sibling of the landed
sign-in state". "`internal/mcp/hosted.go` runs `mcpserver.WithStateful(true)`: mcp-go v1.10.0
keeps its session registry IN PROCESS (a session id stops validating, 404, past the process; idle
sessions are swept there)." An ACCESS change (security design, read as such): "The spec review's
verdict follows (read as a security review)."

THE FACT TODAY (`internal/mcp/hosted.go`, `NewHosted`): the transport is built
`WithStateful(true)` and `WithSessionIdleTTL(ttl)`. The first option installs mcp-go's
`InsecureStatefulSessionIdManager` — two process-local maps (`sessions`, `terminated`): an id
minted by one process validates nowhere else (404 "Invalid session ID" on the next replica), and
the library's sweeper (`startSessionSweeper`, every half TTL over its own `sessionLastActive` map)
calls the same manager's `Terminate` and frees the transport's memory. The header comment records
the decision: "Stateless ids (the library default, built for multi-instance load balancers) would
survive termination; Testorama is a single binary — one instance, real termination. Multi-instance
scale-out would revisit this." This change is that revisit: the session registry moves into the
database, and real termination survives it.

## What changes

- **THE SEAM IS THE LIBRARY'S OWN** (design §1, §2): `WithStateful(true)` is replaced by
  `WithSessionIdManagerResolver` over a store that implements mcp-go's `SessionIdManager`
  (`Generate`, `Validate`, `Terminate`) — cited from the library's source, not inferred. The
  transport keeps its ephemeral per-request session objects and its own memory sweep
  (`WithSessionIdleTTL` stays): a session object in mcp-go is ephemeral by construction and always
  "initialized", so a validated id with no local state is served — the in-process maps were the
  only stateful thing `WithStateful(true)` contributed.
- **THE RESOLVER'S TWO ANSWERS** (design §2): a request-bound manager (the mint, the read, the
  client's `DELETE`) touches the database; the transport's own memory sweep asks with NO request —
  the library's documented contract — and gets a manager that deletes no row, so a replica's sweep
  never ends a session that is live on another replica.
- **ONE TABLE, ONE MIGRATION** (`00064_mcp_sessions.sql`, one portable file, the next free
  number): `mcp_sessions` keyed by the SHA-256 digest of the session id, holding that digest, the
  created time and the last-seen time — three columns, nothing else; one index on the last-seen
  time (the sweep). `sqlc` regenerated. No config key, so `SchemaMinor` stays 8 (design §6).
- **THE ROW IS GLOBAL BY RULING** (design §3, §6): the table carries no tenant column — an
  operator principal (the admin token, auth mode none) has no org, the row holds no tenant data
  and no authority, and the org census (`DeleteOrg`) must not be refused by a thirty-minute
  transport handle; the schema gate's exemption list carries it with its reason, and every query
  carries the `tenancy: global` marker (the lesson of the sign-in state's PR #47, whose `ci` found
  the missing exemption).
- **THE SESSION ID**: `mcp-session-` plus 32 bytes of `crypto/rand` (base64url, 256 bits), minted
  by the store; the id value is never stored (a bare SHA-256 — a random value has no dictionary;
  the sign-in state's digest law) and never logged on any replica — the transport's own sweep
  line redacted through `WithStreamableHTTPLogger`, the log law not narrowed (design §2, §3).
- **THE LIFECYCLE** (design §3, §5): WRITTEN at the initialize alone (one write transaction: a
  bounded batch sweep of expired rows, then the insert — the sign-in state's idiom; a `GET /mcp`
  carrying no session id mints nothing); READ once per message (one indexed read on the read pool);
  its last-seen time advanced at most once per sixth of the TTL per session through a detached
  best-effort write on a bare context (`touchLastUsed`'s shape — the row is the throttle, no
  in-memory map, no request value carried); DELETED by the client's `DELETE` on any replica (the
  shape check first: an id-less DELETE issues no statement); EXPIRED by idleness (thirty minutes,
  compiled — the same TTL the transport's memory sweep keeps): refused with 404 when next
  presented, its row removed by a detached delete.
- **THE REPLICA LAW**: any replica serves a session another replica minted; a terminated id is
  refused on every replica with the same 404 as an id never issued (no tombstone); no replica
  keeps a session in memory as a fallback. A store failure fails closed and is logged (design §3):
  a failed mint issues no session id, a failed read refuses the session, a failed termination is a
  500.
- **THE GATE ORDER IS UNTOUCHED**: the auth middleware's probe and the rate limiter run before any
  session read; a session carries no authority — every request is authenticated from its own
  credential and every tool call runs as it.
- **THE DOCS**: the Kubernetes page's MCP bullet, its count and its reader scenario; the
  serverless page's clause; `auth.md`'s sentence that deferred to this change; the `hosted.go`
  header that recorded the in-process decision — rewritten, and the decision recorded as
  superseded (design §8).
- **THE DELTAS**: `mcp` ADDED (the store's law, ten scenarios); `docs` MODIFIED (the two
  requirements that name the hosted MCP sessions: five declared spans). No `storage`,
  `server-ops`, `security` or `config` delta (design §6): the storage spec's single-writer laws
  are obeyed, not changed; no job joins the registry.

## What does NOT change

- **THE PROTOCOL SURFACE**: POST carries JSON-RPC, GET opens the listening stream, DELETE
  terminates, HEAD answers 200; the initialize handshake issues `Mcp-Session-Id`; a request with
  no session id after the handshake is 400; an unknown or ended id is 404; the library's error
  texts on those paths.
- **THE MOUNT** (`internal/server/routes_mcp.go`): the auth probe through the middleware, the
  cookie lane's Origin gate, the per-session and pre-auth rate buckets and their order, the caller
  binding into the context — the store is built beside them and read only after them.
- **THE IDLE TTL**: thirty minutes, compiled (`DefaultIdleTTL`; the new
  `Options.MCPIdleTTL` is the test seam, beside `MCPSessionRatePerMin`, feeding the
  transport and the store alike).
- **THE STANDING PINS**: `TestMCPHostedSessionLifecycle` (DELETE then 404 — the status it pins is
  kept), the handshake, scopes, revocation, rate-limit, cookie and bearer pins — unchanged and
  green.
- **THE TRANSPORT'S MEMORY**: each replica still holds an ephemeral session object per request and
  a listening stream per GET, and sweeps its own memory on the TTL — as today. Testorama uses none
  of the session-bearing features mcp-go offers (no sampling, elicitation or roots, no
  server-initiated notifications, no session-scoped tools, a static inventory: `assemble`,
  `internal/mcp/server.go`), so nothing a session holds needs to survive a request.
- **`WithSessionOwner` STAYS UNSET**: the library's owner records are process-local by its own
  documentation and would refuse every session on the replica that did not mint it; the credential
  per request is the session's whole authority.
- **NO PIXEL**: the diff under `web/src` is empty (A18's proof); the change owes the code review
  alone.

## The acceptance (A4: behaviour, never mechanics; design §4)

| the ask, verbatim | carried by | pinned by |
|---|---|---|
| "mcp-go's session registry behind an interface the database implements (if the library has one: cite it)" | design §1, §2 (the citation: `SessionIdManager`, `WithSessionIdManagerResolver`, the resolver's nil-request contract) | P2, P8, P12; M2, M8, M12 |
| "a session minted on one replica honoured on another" | mcp: "A session minted on one replica is served on another" | P1, P2; M1, M2 |
| "a terminated session refused on every replica" | mcp: "A terminated session is refused on every replica" | P3; M3 |
| "an expired session refused and removed" | mcp: "An expired session is refused and removed" | P4; M4, M4b |
| "the session id's entropy and its digest at rest (the sign-in state's digest law)" | mcp: the id sentence; "The row is a digest and two timestamps" | P5; M5, M5b |
| "no secret in a session's row beyond what mcp-go needs (the principal, the scopes: say what is stored and why)" | mcp: "no credential, no principal, no scope, no tenant"; design §6 | P7, P9; M7 |
| "the limiter and the auth middleware before the session read" | mcp: "The gate order holds" | P6; M6 |
| "the tenancy purge's reach (... the marker and the stamp: the sign-in state was global by design; this one may not be: say which, with the reason)" | design §3, §6 (ruled: global, with the reason); the exemption entry and the markers | P9; M9b |
| "its TTL and sweep (the next start, a periodic sweep in the ops registry, or both ... say what the library's sweep does today and what the store must do)" | mcp: "The sweep rides the next mint", "A replica's own memory sweep ends no live session"; design §2, §5 | P8, P10; M8, M10 |
| "one read per message, one write per state change" and "SQLite's single writer" | mcp: "one indexed read is all a message costs otherwise"; design §5 | P11; M11 |
| "The migration (NEW, the next free number, `sqlc` regenerated, `SchemaMinor` only if a config key ships)" | design §7 | P9; M9 |
| "the docs (the Kubernetes page's replica statement and the serverless page's clause: the hosted MCP endpoint needs no session affinity after this)" | docs: the two MODIFIED requirements and their scenarios | the `docs` delta's scenarios (task 5.1–5.3) |
| "the record of the reversed in-process decision" | design §8 | tasks 3.1 (the header), 5.1–5.3 (the greps) |

## Queued (returned to the master, not absorbed)

- A TTL KEY (`mcp.session_idle_ttl`): ruled compiled for now (design §6); its shape is one
  `Options`/config field already feeding both the store and the transport, should the owner
  overrule.
- A PRINCIPAL COLUMN FOR FORENSICS: no reader exists today — the API's own audit rows attribute
  every tool call the session makes, with the real peer address (design §6).
- A SESSION-BOUND PRINCIPAL CHECK (the library's `WithSessionOwner` made durable): the
  credential's rotation mid-session is a pinned scenario today (`TestMCPOIDCRotationMidSession`);
  a durable binding would be its own change.
- AN OPS-REGISTRY SWEEP: the mint's sweep bounds the table for every deployment that keeps
  minting; a deployment that stops keeps at most its last window's rows — inert (design §5).

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/mcp-session-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0 (0 lost words); `openspec validate
add-mcp-session-store --strict`; the vocabulary gate over the untracked files; `./devtool typos` —
recorded in `tasks.md` and the lane's report.
