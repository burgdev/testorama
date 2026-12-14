# Design — add-mcp-remote

Slice 1 decisions (hosted `/mcp` + Bearer). Slice 2 (OIDC login) is not
designed here beyond the constraints below.

## D1 — The mount owns auth; the middleware owns resolution

`/mcp` lives outside `/api/v1`, so the auth middleware's route table cannot
cover it (the same position as `/metrics`). The mount
(`internal/server/routes_mcp.go`) does NOT re-implement credential
resolution: it re-enters `s.authmw.Wrap` with an in-process **probe request**
shaped as `GET /api/v1/me` — a KindSelf route (no scope check) that every
credential kind passes — carrying the original request's headers, query
string and peer address. The middleware resolves the principal (resolution
order unchanged: none-mode admin → admin token → session → PAT/key), and
its own failure responses (401 + `WWW-Authenticate`, 400 key-in-query-string,
429 pre-auth per-IP) are replayed byte-for-byte: the `/mcp` failure shape IS
the API's. The pre-auth per-IP bucket and the key-in-query-string rejection
therefore cover `/mcp` automatically.

Every `tools/call` then re-authenticates through the full stack in-process
(see D2), so revocation is immediate — a revoked token fails the NEXT `/mcp`
request, mid-session (pinned by test).

## D2 — In-process tool execution = self-round-trip through the root handler

The tools stay thin REST wrappers (the slice-1 law: the MCP layer
re-implements no scope logic and duplicates no business logic). Instead of a
socket, the hosted `env` binds a `selfClient` that serves each
apiclient-shaped request straight into the server's own root handler
(`versioned(authed(mux))`) with the `/mcp` caller's Bearer and peer address.
The auth middleware enforces scopes per call exactly as for REST; response
bodies and error envelopes are byte-identical to the stdio transport's.
`internal/apiclient` gained no constructor (outside this change's zone); the
wire-behavior parity is pinned by unit tests instead.

## D3 — Transport extraction shape

`internal/mcp` now has: `assemble(env)` — the transport-agnostic core
(capabilities + tool/prompt registration) shared by both transports; `New`
(stdio, unchanged surface — `full.MCP` in the CLI is untouched); `NewHosted`
(Streamable HTTP via mcp-go, `WithHTTPContextFunc` re-binding the mount's
caller into tool contexts). The tool layer's only transport-facing change:
`env.client(ctx)` resolves the API client per call (stdio: the pinned
client; hosted: the caller's). `ToolInventory`/`PromptInventory` unchanged.

## D4 — Session lifecycle

mcp-go's **stateful** session manager (`WithStateful(true)`), not the
default stateless-generating one: a terminated/swept session id stops
validating (404), and DELETE really terminates. Idle TTL 30 min (sweeper
goroutine per server process). Rationale: Testorama is a single binary —
one instance; the stateless default exists for multi-instance LBs and would
make DELETE a no-op. Multi-instance scale-out (Postgres mode behind several
nodes) would revisit this (sticky routing or a shared session store).
Session termination is hygiene, not a security boundary — the credential
per request (D1/D2) is the gate.

## D5 — Rate limiting

Per-session bucket (`auth.IPRateLimiter`, 240/min) keyed on `Mcp-Session-Id`
once issued, client IP before the handshake — the scrape/login discipline.
Each tools/call additionally consumes the API's own per-key/per-IP buckets
in-process, so the data plane keeps its existing caps.

**Effective rate (post-review truthing):** in default config the plane
bucket is NOT the binding cap — every `/mcp` request crosses the auth
middleware once (the probe) and every tools/call a second time (its
in-process round-trip), so the pre-auth per-IP bucket
(`auth.DefaultIPPerMin`, 120/min) trips first: sustained ceiling ≈60
tool-calls/min/IP. The plane bucket binds only where the pre-auth
allowance is raised or disabled. **Slice-2 option (recorded, not taken):**
lift the pre-auth allowance for `/mcp` (e.g. exempt the probe or budget
it separately) if agents genuinely need >60 sustained tool-calls/min/IP;
the doc fix was chosen instead — the honest numbers are cheaper than a
new bypass surface.

## D6 — Reverse proxies and DNS-rebinding protection

The transport keeps mcp-go's default loopback DNS-rebinding protection
(403 on loopback connections with non-loopback Host). Same-host
proxy→loopback setups with a forwarded external Host need a loopback Host
or a non-loopback bind (documented in the how-to). `/mcp` auth is pure
Bearer (no cookies), so browser-rebinding attacks have nothing to ride:
the 401 gate (D1) already refuses them.

## Slice 2 constraints (not designed yet)

- OAuth is NEVER required: slice 1 works with a plain PAT; slice 2's
  built-in authorize endpoint must not change the Bearer semantics above.
- The `selfClient` and the mount's probe are credential-agnostic — external
  OIDC tokens (validated via JWKS → mapped principals) would flow through
  the same seams; only the middleware's resolution grows a branch.

### Slice-2 / upstream notes (recorded at slice-1 review)

- **mcp-go v1.5.0 `InsecureStatefulSessionIdManager.terminated`** is a
  `sync.Map` that only ever gains entries (one per terminated session id,
  never evicted) — unbounded growth over process lifetime, library-level.
  Harmless at slice-1 scale; revisit upstream or wrap with an evicting
  `SessionIdManager` if session churn gets large.
- **Idle listening GET streams linger:** the 30-min idle sweep terminates
  the session server-side, but an already-open `GET` SSE stream stays open
  until the client closes it (the next `POST` 404s honestly). No cap on
  concurrent authenticated `GET` streams either — both are slice-2
  hardening candidates.
