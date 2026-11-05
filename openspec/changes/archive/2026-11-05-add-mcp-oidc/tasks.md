# Tasks — add-mcp-oidc

## 1. Implementation (this slice)

- [x] 1.1 Config: the server.auth.oidc_* family (issuer/client/scopes)
      through the house pattern — field + TOML mirror + env overlay +
      export + schema (v1.5.0, golden regenerated). Validated loudly:
      pair (both-or-neither), issuer shape (https, or http on loopback;
      no query/fragment/userinfo), scopes law (non-empty tokens, no
      embedded whitespace, openid required), auth=none refusal.
      — internal/config/config.go, file.go, export.go, schema.go,
      schema_test.go; internal/config/cfgfile/file.go;
      internal/config/config_oidc_test.go (matrix + TOML + exports)
- [x] 1.2 Auth: the minimal OIDC RP — discovery (issuer-equality
      validation, 5-min cache, well-known path forms), PKCE S256
      (RFC 7636 vector pinned), single-use 10-minute state store,
      code exchange + userinfo; GetUserByEmail on the user store.
      — internal/auth/oidc.go, users.go, oidc_test.go
- [x] 1.3 Server: the login-plane flow (status / login / callback /
      claim; KindPublic + the shared per-IP login limiter; ?next=
      hygiene; reason slugs), session mint + tor_session cookie,
      logout clears the cookie; the /mcp cookie lane (OIDC-on only,
      same-origin Origin, same middleware probe) with the fallback
      matrix pinned. — internal/server/routes_oidc.go, routes_mcp.go,
      routes_users.go, middleware_auth.go, server.go, openapi.go
      (golden regenerated); internal/auth/routes.go (route table);
      internal/server/it_oidc_test.go (flow end-to-end, matrix,
      adversarial: fixation, replay, verifier theft, poisoning,
      expired session, cookie-without-OIDC, hygiene)
- [x] 1.4 Web: the login door carries the OIDC option when configured
      (probe /auth/oidc/status; the ?sso=ok claim; ?sso=err reason
      copy), and My tokens carries the MCP URL row (copyable,
      apiBase-aware). — web/src/views/LoginView.vue,
      web/src/components/settings/MyTokens.vue,
      web/src/components/TorIcon.vue (plug),
      web/tests/auth.spec.ts (door matrix, claim, reason copy)
- [x] 1.5 Docs: mcp.md OIDC section (config knobs, flow, credential
      matrix, security properties, deferred note update) +
      configure-server.md knob rows + configuration.md [auth] block.
      — docs/how-to/{mcp,configure-server,configuration}.md

## 2. Fix round (review findings — account-mapping security)

- [x] 2.1 (B1) Email identity key: canonical lowercase at create/update,
      migration 00029 (dedupe keeps the earliest account; partial unique
      index), ErrEmailTaken 409, GetUserByEmail fails CLOSED on >1 row.
      — internal/auth/users.go, internal/db/migrations/00029_…,
      internal/auth/users_email_test.go, routes_users.go (409 mapping)
- [x] 2.2 (B2) Verified-email default + subject binding: explicit false
      always refuses; missing claim refuses unless
      oidc_allow_missing_email_verified (config family, schema golden);
      (issuer, sub) bound on first login — later IdP email changes never
      remap. — internal/auth/oidc.go, users.go (oidc_identities store),
      internal/config/*, oidc_test.go (strictness matrix),
      it_oidc_test.go (binding + missing-claim)
- [x] 2.3 (B3) Secure cookies from the externally visible scheme
      (oidcBase), not r.TLS — proxied https ships Secure on plain-HTTP
      requests. — routes_oidc.go, TestOIDCProxySecureCookies
- [x] 2.4 (B4) Generic 502 + server-side detail; flow-budget refusal is
      its own 503 oidc-busy. — routes_oidc.go, oidc.go (ErrOIDCBusy)
- [x] 2.5 (L5) Outbound redirect law (same-host, no downgrade, ≤3 hops)
      on every issuer call. — oidc.go, TestOIDCRedirectPolicy
- [x] 2.6 (L6) Per-IP flow budget (8 concurrent) beside the rate cap.
      — oidc.go, TestOIDCPerIPFlowCap
- [x] 2.7 (L7) Control characters rejected in ?next= + tests.
      — routes_oidc.go, TestOIDCNextControlChars

## 3. Pipeline (orchestrator-owned)

- [x] 2.1 Review (sonnet-5.5) FIX-FIRST → fix round closed every finding → commit 041e2de → demo (goose 29, status 200) → archive
