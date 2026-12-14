## 1. Slice 1 — hosted /mcp + Bearer (done)

- [x] 1.1 Transport extraction: `assemble(env)` core shared by stdio +
      hosted; `env.client(ctx)` resolves the API client per call (stdio
      behavior unchanged, `full.MCP` untouched) — `internal/mcp/server.go`,
      `tools.go`, `prompt.go`
- [x] 1.2 Streamable HTTP transport: `NewHosted` (POST /mcp JSON-RPC + SSE
      responses, Mcp-Session-Id handshake, GET listening stream, DELETE
      termination; stateful sessions + 30-min idle sweeper) —
      `internal/mcp/hosted.go`
- [x] 1.3 In-process tool execution with the caller's principal:
      `selfClient` self-round-trips apiclient-shaped calls through the
      server's root handler with the /mcp caller's Bearer + peer address —
      `internal/mcp/clientapi.go`
- [x] 1.4 Auth at the mount: middleware probe (GET /api/v1/me shape, no
      scope check) resolves admin/session/PAT/key BEFORE the handshake;
      failures replay the middleware's own 401/400/429 byte-for-byte —
      `internal/server/routes_mcp.go`
- [x] 1.5 Rate limit: 240/min per session (session id, client IP
      pre-handshake), Retry-After on 429 — `internal/server/routes_mcp.go`
- [x] 1.6 Tests: unit (selfClient passthrough/envelope/caller contract,
      header pin) + IT (auth gate incl. WWW-Authenticate + query-string
      rejection, handshake + SSE framing + session id, tools/list ==
      inventory, tools/call with viewer PAT → scope 403 vs admin →
      resource 404, revocation mid-session, DELETE lifecycle, session
      rate limit) — `internal/mcp/hosted_test.go`,
      `internal/server/it_mcp_test.go`
- [x] 1.7 Docs: remote section (URL + Bearer for pi / Claude Code / Cursor,
      session behavior, limits, proxy notes) — `docs/how-to/mcp.md`
- [x] 1.8 OpenAPI golden: verified NO change (—/mcp is not REST and lives
      outside /api/v1; mux-drift direction untouched by the mount)

## 2. Slice 2 — login (open)

- [ ] 2.1 Built-in authorize endpoint (bcrypt login backing OAuth 2.1  <!-- deferred: slice 2 (OAuth/OIDC) — queued -->
      authorize; PKCE), token issuance for MCP clients
- [ ] 2.2 External OIDC issuer support (issuer URL / client id / JWKS  <!-- deferred: slice 2 (OAuth/OIDC) — queued -->
      config; claims → users → per-project roles → scopes)
- [ ] 2.3 WWW-Authenticate resource-metadata advertising on 401 (per MCP  <!-- deferred: slice 2 (OAuth/OIDC) — queued -->
      auth spec), composing with slice 1's mirrored 401 shape
- [ ] 2.4 Docs: login flow chapter (Zitadel/Keycloak configuration guide)  <!-- deferred: slice 2 (OAuth/OIDC) — queued -->
