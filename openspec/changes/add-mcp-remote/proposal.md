# Remote MCP: hosted /mcp endpoint (no local install) + OIDC login later

## Why

Today MCP = local stdio (`testo mcp` subprocess + pasted token) — needs the
binary installed. The hosted model (Sentry/GitHub style): the server speaks
MCP over Streamable HTTP at /mcp; any MCP client configures a URL. MCP
access ≡ the caller's credential scopes (the MCP layer reimplements no
scope logic — by design). (User asks 2026-11; Zitadel question below.)

## Slice 1 — hosted /mcp + Bearer (NO OAuth required)

- The server mounts a Streamable-HTTP MCP endpoint at /mcp; the 12 tools
  execute IN-PROCESS with the CALLER's principal (session | PAT | key —
  whatever the Authorization: Bearer carries; user-management's model).
- Zero local install; clients configure URL + token header.
- The existing proxy-header path also frontable (forward-auth setups).

## Slice 2 — login (OIDC-delegate shape; Zitadel-compatible by design)

- MCP auth spec = OAuth 2.1: Testorama is the RESOURCE SERVER; the
  AUTHORIZATION SERVER is pluggable:
  - default zero-config: our built-in bcrypt login (authorize endpoint
    backed by sessions — small setups need nothing else);
  - external OIDC issuer (configurable issuer URL, client id, JWKS):
    authorization-code + PKCE delegated to ZITADEL / Keycloak / Authentik /
    Dex — any compliant issuer works BY CONFIGURATION, because we build
    against the OIDC interface, not a hand-rolled island.
- Tokens from the external issuer are validated (JWKS) and claims map to
  users → per-project roles → scopes (the standing-filter law composes).
- OAuth is NEVER required: slice 1 works with a plain PAT; slice 2's
  built-in login works without any external IdP; Zitadel is the scale-up
  answer, adopted by flipping config.

## Impact

- Zones: internal/mcp (transport extraction — stdio + streamable-http),
  internal/server (/mcp mount + auth middleware reuse), slice 2's
  authorize/token endpoints (OIDC delegate), docs.
- Queued behind the user-management commit (consumes sessions/PATs).
