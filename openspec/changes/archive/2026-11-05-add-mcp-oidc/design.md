# Design — add-mcp-oidc (slice 2: OIDC login for remote MCP)

## The flow

```
browser                 Testorama                          issuer (operator-configured IdP)
   │  "Continue with single sign-on"          │
   ├────── GET /api/v1/auth/oidc/login ──────▶│  discovery: GET <issuer>/.well-known/openid-configuration
   │ ◀─ 302 ──────────────────────────────────┤  VALIDATED: doc.issuer == configured issuer (poisoning guard)
   │      tor_oidc_state cookie (httpOnly,    │  state (256-bit) + PKCE verifier (server-side store,
   │      Lax, 10m) set                       │  10-min TTL, single-use) minted
   ├───────────────── authorize ─────────────▶│  ?response_type=code&client_id&redirect_uri&scope
   │ ◀─ 302 ?code&state ──────────────────────┤  &state&code_challenge=S256(sha256(verifier))
   │                                          │  (the VERIFIER never leaves the server)
   ├──── GET /api/v1/auth/oidc/callback ─────▶│  state param == state cookie == live store entry
   │ ◀─ 302 /login?sso=ok&next=… ─────────────┤  code + verifier → token endpoint (PKCE enforced there)
   │      tor_session cookie (httpOnly,       │  access_token → userinfo → {sub, email, email_verified}
   │      Lax, Path=/)                        │  email → EXISTING user (no auto-provision) → session mint
   ├──── POST /api/v1/auth/oidc/session ─────▶│  SPA claim (same-origin only): cookie → Bearer slot
   │ ◀─ {token, expires_at, user} ────────────┤
   │                                          │
   ├──── POST /mcp  Cookie: tor_session ─────▶│  the hosted MCP mount accepts the cookie alongside
   │ ◀─ MCP initialize/session-id ────────────┤  Bearer PATs (the matrix below); per-request resolution
```

Failures never dead-end: the callback lands on `/login?sso=err&reason=<slug>`
(`state | exchange | no-account | email-unverified | idp`) and the SPA maps
each slug to honest copy.

## The credential matrix (the contract, pinned by tests)

| Credential on `/mcp` | OIDC off (default) | OIDC on |
| --- | --- | --- |
| `Authorization: Bearer` PAT / API key / session token | ✅ 200 | ✅ 200 (never depends on OIDC) |
| `tor_session` SSO cookie | ❌ 401 | ✅ 200 (live session, same-origin Origin) |
| no credential | 401 + `WWW-Authenticate` (byte-identical to the API's) | same |

Pinned by `TestMCPHostedCredentialMatrix` (internal/server/it_oidc_test.go):
PAT minted and exercised with OIDC off AND on; a GENUINE password-minted
session token in the cookie with OIDC off stays 401; unauthenticated keeps
the 401 contract.

## Decisions (where the spec was silent)

- **D1 — public client, PKCE only.** No client-secret knob exists at all:
  authorization-code + PKCE S256 against any compliant issuer. A secret
  would have to live in env/TOML anyway (the file layer refuses
  secret-shaped keys by law); PKCE removes the need. Side benefit: the
  `oidc_client_secret` key is a tested refused-as-secret case.
- **D2 — userinfo over id-token validation.** The minimal RP validates
  discovery (issuer equality), exchanges the code, and reads userinfo with
  the access token. Locally validating id tokens would pull in JWKS
  fetch/rotation + RS256/ES256 verification — exactly the vendored
  heavyweight the change refuses. The whole chain is TLS-bound to the
  operator-pinned issuer, so possession carries the issuer's authority.
  Documented as a limitation in mcp.md.
- **D3 — identity maps onto EXISTING accounts, pinned by subject.**
  FIX ROUND (finding 1+2): emails are UNIQUE identity keys — stored
  canonical (trimmed+lowercased) at every write seam, unique partial
  index (migration 00029: dedupe keeps the earliest-created account's
  email, later duplicates are cleared, never merged), collisions refuse
  (ErrEmailTaken 409 — the existing account wins), and the lookup FAILS
  CLOSED on duplicate rows. The FIRST SSO login binds (issuer, sub) →
  user in oidc_identities (unique, cascade-deleted); every later login
  maps through the binding, so an IdP email change can never remap onto
  another account. First-login bootstrap: verified email required —
  explicit email_verified=false ALWAYS refuses; a MISSING claim refuses
  unless the deployment opts in (oidc_allow_missing_email_verified,
  default false — a self-registering issuer must not mint arbitrary
  emails onto accounts). No auto-provisioning; roles/scopes/filters stay
  in the admin surface. Unknown and disabled answer the same honest
  reason (no account oracle).
- **D11 — cookies' Secure derives from the externally visible scheme**
  (fix round finding 3): `oidcBase(r)` (base_url when set, else the
  request scheme+host) decides Secure — behind a TLS-terminating proxy
  the request is plain HTTP while the browser sees https, and the
  tor_session bearer cookie must never ship without Secure there.
- **D12 — upstream error detail never crosses to the client** (finding
  4): /oidc/login failures log the detail server-side and answer a
  generic 502 (operator pointer in the guidance); the flow-budget
  refusal is its own 503 oidc-busy shape (never mislabeled discovery).
- **D13 — outbound redirect law** (finding 5): discovery/token/userinfo
  calls follow at most 3 redirects, same host only, no https→http
  downgrade — the code_verifier and access token never cross origins.
- **D14 — per-IP flow budget** (finding 6): at most 8 concurrent flows
  per client IP (a browser holds 1–2) beside the per-IP login rate cap;
  the global 4096 store bound remains the backstop. Distributed floods
  need 9 concurrent flows from ONE IP before anyone else notices.
- **D4 — in-memory flow state.** State + verifier live in a bounded
  (4096), swept, 10-minute store on the server — the same single-binary
  decision the hosted MCP transport's stateful sessions make. Cookies
  carry only public values (the state itself), httpOnly + SameSite=Lax.
- **D5 — the cookie lane is opt-in and double-gated.** `/mcp` reads
  `tor_session` ONLY when the OIDC provider is constructed (issuer
  configured) AND the Origin header (when present) is same-origin — on
  top of SameSite=Lax. The lane resolves through the SAME auth-middleware
  probe (cookie injected as the probe's bearer), so expiry, revocation
  and disabled users fail the next request, exactly like PATs.
- **D6 — the SPA claim endpoint.** `POST /api/v1/auth/oidc/session`
  exchanges the cookie for the login response shape (the cookie's own
  credential — the holder already holds it). This keeps the SPA's
  bearer-slot model unchanged (localStorage) and the REST API
  cookie-free; only `/mcp` (and this claim) read the cookie.
- **D7 — logout clears the cookie.** `/auth/logout` sets `tor_session`
  MaxAge=-1 beside revoking the session row (the row's death already
  kills the lane server-side; the clear is browser hygiene).
- **D8 — flow endpoints share the login limiter.** The four OIDC routes
  are KindPublic (the auth/login precedent) but draw from the same
  per-IP 10/min bucket as password login: one SSO = start + callback +
  claim = three draws, brute-force-equivalent across the doors.
- **D9 — operator-facing vs user-facing errors.** `/oidc/login` failures
  (limiter, discovery, config) answer JSON — the operator curls this
  while wiring SSO; the callback's failures redirect to the SPA with
  reason slugs — a human just came back from their IdP.
- **D10 — redirect base.** `server.base_url` when set (the proxied
  deployment story), else the request's scheme+host. `?next=` accepts
  same-origin relative paths only (server filters, SPA re-checks).

## Config surface (the house pattern)

Field + TOML mirror + env overlay + export + schema — all five layers:

- `internal/config/config.go`: `OIDCIssuerURL/OIDCClientID/OIDCScopes`,
  `OIDCConfigured()`, `DefaultOIDCScopes`, merged-view validation
  (pair, issuer shape, scopes law, `auth=none` refusal).
- `internal/config/cfgfile`: `[auth] oidc_issuer_url / oidc_client_id /
  oidc_scopes` + KeySet + file-context validation (shared validators:
  `ValidateOIDCPair`, `ValidateOIDCIssuer`, `ValidateOIDCScopes`).
- Export: TOML (values when on; a commented block when off — never an
  empty line that would fail boot), JSON (`auth.oidc` object), env
  lines, YAML, DiffSummary.
- Schema: v1.5.0 (minor bump), hints + the conditional scopes default;
  golden regenerated (`just config-schema`).

## What stays out (deferred, named in mcp.md)

- Built-in authorize endpoint (Testorama as the OAuth AS for MCP
  clients) and `WWW-Authenticate` resource-metadata advertising.
- JWKS-based issuer-token validation as an API credential (external
  tokens as API bearers).
- Auto-provisioning/JIT account creation from SSO claims.
