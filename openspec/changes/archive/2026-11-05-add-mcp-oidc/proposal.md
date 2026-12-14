# MCP slice 2: OIDC login for remote MCP

## Why

Queue item (user-approved program): the remote MCP server (slice 1
shipped) authenticates via PATs; OIDC lets enterprise SSO front the
MCP surface without minting per-user tokens.

## What Changes

- OIDC discovery + PKCE flow reusing the auth package's login-plane
  machinery (session store, limiter) — no new identity provider code,
  config-driven issuer/client-id scopes (server.auth.oidc_* family,
  env + TOML spellings per the house config pattern)
- The MCP hosted endpoint accepts the session cookie alongside PATs;
  unauthenticated requests keep the existing 401 contract
- Login door + settings row for the MCP URL; docs section in mcp.md
- Tests: discovery stub, PKCE round-trip, the PAT-fallback matrix

## Tasks

- [ ] 1.1 Config: oidc issuer/client/id scopes (env+TOML, validated; schema bump if the settings plane carries it)
- [ ] 1.2 Auth: discovery client + PKCE flow on the login plane; session cookie accepted by the MCP endpoint (PAT fallback pinned)
- [ ] 1.3 Web: login door + settings row for the MCP URL
- [ ] 1.4 Docs: mcp.md OIDC section + configure-server row
- [ ] 1.5 Review (sonnet-5.5), fix round, commit, push, demo rebuild, archive
