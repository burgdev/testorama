# Remote MCP slice 2: OIDC bearer authentication on the hosted /mcp endpoint

Continuation of the archived add-mcp-remote change (2026-11-03; slice 1 —
the hosted Streamable-HTTP /mcp endpoint — shipped). This change is slice 2
as refined by the dispatch: **OIDC bearer-token auth on the hosted MCP
endpoint**. The earlier "built-in OAuth authorize endpoint" idea (archived
task 2.1) is NOT in scope — Testorama stays the resource server; the
authorization server is always the operator's issuer (or no OAuth at all:
PATs keep working forever).

## Why

Slice 1 authenticates /mcp with operator-issued credentials (admin token,
login session, PAT, API key — plus the SSO session cookie from the
add-mcp-oidc lane). Enterprise SSO fronting wants more: MCP agents already
hold access tokens from the org's OIDC issuer (Zitadel / Keycloak /
Authentik / Dex); the server should accept them as first-class Bearer
credentials — validated locally, mapped onto the existing identity model,
with zero new permission machinery.

## What Changes

- **Resource-server validation** (`internal/auth/oidc_rs.go`, new): when an
  operator configures an issuer + audience, the auth middleware (its single
  enforcement point) grows one more credential lane, LAST in resolution
  order: a non-Testorama-shaped Bearer is validated against the issuer —
  JWTs locally (discovery → JWKS → signature; iss/aud/exp/nbf checks with
  an explicit 60s clock-skew leeway; asymmetric algs only, `alg=none` and
  HMAC refused), opaque tokens via RFC 7662 introspection when a client id
  is configured (the introspection fallback).
- **Principal mapping — NO new permission model**: identity maps onto
  EXISTING users through the SAME `(issuer, sub)` binding table the SSO
  login flow maintains (`oidc_identities`; first sight bootstraps through a
  verified email exactly like the SSO callback), then resolves to the
  user's ordinary principal (`UserStore.PrincipalFor` — org membership,
  per-project roles, standing filters). A token for org A therefore cannot
  read org B (the middleware's byte-identical no-leak 404), and scope
  enforcement is the API's own — a viewer's token gets the same 403 a
  viewer's PAT gets.
- **Config surface** (boot-time, env + TOML): `auth.mcp_oidc_issuer_url` /
  `TESTORAMA_MCP_OIDC_ISSUER_URL`, `auth.mcp_oidc_audience` /
  `TESTORAMA_MCP_OIDC_AUDIENCE` (both-or-neither, validated loudly),
  optional `auth.mcp_oidc_client_id` / `TESTORAMA_MCP_OIDC_CLIENT_ID`
  (enables the introspection fallback). Requires auth.mode keys or
  single-admin (mode none has no user plane to map onto — the login-plane
  OIDC law, mirrored).
- **Posture law**: unconfigured = today's behavior everywhere (loopback /
  demo stays open in none mode — pinned by test). Configured = a missing
  token keeps the existing 401 + `WWW-Authenticate`; an invalid token is a
  401 + `WWW-Authenticate: Bearer … error="invalid_token"` (RFC 6750). The
  /mcp failure shape stays the API's mirrored JSON envelope — never an
  HTML page; authorized protocol failures stay JSON-RPC errors.
- **Security battery** (adversarial, httptest stub issuer — never real
  network): forged signatures, wrong audience, expired tokens (leeway
  tolerance pinned both sides of the line), `alg=none`/HMAC refusals, JWKS
  rotation mid-session (forced refresh), kid-not-found, the discovery
  document lying (issuer mismatch), cross-org replay, disabled-user
  revocation, Testorama-shaped tokens never crossing to the issuer.

## Impact

- Zones: `internal/auth/oidc_rs.go` (+ tests), the minimal middleware hook
  in `internal/auth/middleware.go`, config plumbing
  (`internal/config/cfgfile/file.go`, `config.go`, `file.go`, `schema.go`,
  `export.go`), wiring in `internal/server/middleware_auth.go`, the IT
  battery in `internal/server/it_mcp_oidc_test.go`, docs
  (`docs/how-to/mcp.md`). No migration (reuses `oidc_identities`), no web
  files, no cmd flags.

## Review round (slice 2) - deferred MINORs, ledgered verbatim
- M3: no budget when the cache is cold/stale and the issuer fails; no
  stale-while-error; opaque introspection has no negative cache.
- M4: a mistyped admin token (non-tor_ prefix) goes to the issuer.
- M5: looksLikeJWT vs docs disagreement on dotted tokens (a.b, 4-seg).
- M6: bootstrap lacks the login callback's disabled-user check and the
  same-issuer different-subject binding refusal (re-issued email can
  adopt an offboarded account); link writes no audit row.
- M7: JWK alg/key_ops ignored (RS256-published key verifies PS256).
- M8: strictly-typed claims break interop (email_verified as string).
- M9: docs overclaim (rotation latency = JWKS TTL; iat/typ/scope not
  enforced; audience=client-id collision guidance; tasks 2.2 wording).
- M10: validIssuerEndpoint allows http-loopback endpoints from https
  issuers (shared with the login plane).
- M11: the report-viewer resolver does not take OIDC bearers (contradicts
d  design D1's server-wide claim - secure, but document).

### Disposition — review-round lane (M3–M11)

M3 fixed: failure-path budgets (FAILED discovery/JWKS fetches arm a 30s
hold — fail fast cold, stale-while-error warm) plus a 30s per-token-hash
negative cache for FAILED introspections (transport failures only).
M4 documented: the tor_-prefix routing expectation in the how-to and the
config comments; code untouched, per the dispatch. M5 fixed: any-dot JWT
routing with the compact-JWS shape enforced locally; dotted tokens never
introspect. M6 fixed: disabled-account and first-subject-only-per-issuer
bootstrap guards (the re-issued-email adoption hole); the link audit-row
gap stays design D4's recorded limitation. M7 fixed: a published JWK alg
binds its key; key_ops without verify is never used. M8 fixed: tolerant
email/email_verified parsing that fails closed. M9 fixed in docs:
rotation latency stated as the JWKS TTL (≤5 min) at both claim sites,
iat/typ/scope non-enforcement noted, distinct-audience (≠ login client
id) guidance added, tasks 2.2 wording precision. M10 fixed for the RS
lane (validRSEndpoint: endpoint scheme ≥ issuer scheme); the login plane
keeps the shared base law — mirroring it there is queued for its own
lane (zone conflict). M11 ledgered: the report viewer's guard takes no
OIDC bearers (fail closed, secure by omission) — documented in the
how-to and design D1; widening the viewer guard is outside this lane's
zone (internal/server routes).
