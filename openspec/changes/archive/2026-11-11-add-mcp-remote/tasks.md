# Tasks — add-mcp-remote slice 2 (OIDC bearer on /mcp)

Slice 1 (hosted /mcp + Bearer) shipped and archived (2026-11-03); its
tasks are not repeated here.

## 1. Resource-server core (internal/auth)

- [x] 1.1 `oidc_rs.go`: OIDCResourceServer — discovery (issuer-equality
      poisoning guard, endpoint shape law, 5-min cache), JWKS cache with
      kid-keyed keys + forced refresh (30s process-wide rate limit),
      JWT validation (asymmetric-alg allowlist, alg=none/HS* refused, kid
      required, crit refused; iss/aud/sub/exp/nbf with the explicit 60s
      leeway; stdlib signature verification RS*/PS*/ES*/EdDSA with
      kty/crv family matching), opaque-token introspection fallback
      (RFC 7662, client_id form param, active/iss/aud/sub/exp)
- [x] 1.2 Identity mapping: (issuer, sub) binding → verified-email
      bootstrap → PrincipalFor; tor_-shaped tokens never validated; no
      new permission model
- [x] 1.3 Middleware hook: `MiddlewareConfig.OIDCBearer` resolved LAST;
      invalid-token 401 + RFC 6750 `error="invalid_token"` challenge;
      nil OIDCBearer = byte-identical pre-slice-2 behavior
- [x] 1.4 Adversarial unit battery (`oidc_rs_test.go`, httptest stub
      issuer only): forged signature, wrong audience (string + array),
      expired within/beyond leeway, alg=none + HS256, kid-not-found
      (with and without a refresh that would fix it), JWKS rotation
      mid-session, lying discovery (issuer mismatch), missing
      exp/sub/jwks_uri, future nbf, RS256+PS256+ES256+EdDSA positive
      paths, kty/crv confusion, introspection active/inactive/wrong-aud/
      no-client-id, tor_ token never crosses outbound, binding precedence
      over email claims, disabled user, unverified email no-binding

## 2. Config surface

- [x] 2.1 `auth.mcp_oidc_issuer_url` / `mcp_oidc_audience` /
      `mcp_oidc_client_id` (TOML) + `TESTORAMA_MCP_OIDC_*` (env):
      cfgfile struct + validators, merged-view validation (pair, issuer
      shape, audience shape, auth-mode none refusal), file overlay,
      schema hints + minor bump + golden regen, export surfaces
      (TOML/JSON/diff)
- [x] 2.2 Config tests: both-or-neither, bad shapes, none-mode refusal,
      env-over-file overlay, export round-trip (the no-client-id
      empty-line hazard)

## 3. Server wiring + /mcp battery

- [x] 3.1 Wire the resource server in `initAuth` (boot log line; inert
      when unconfigured)
- [x] 3.2 `it_mcp_oidc_test.go` (httptest stub issuer with JWKS +
      signing): happy path (initialize JSON-RPC 200 → tools/list →
      tools/call as the mapped user), missing token → 401 +
      WWW-Authenticate JSON envelope, forged token → 401 +
      error="invalid_token", wrong audience, leeway both sides, JWKS
      rotation mid-session, kid-not-found, lying discovery, cross-org
      replay (org-A token vs org-B project = no-leak 404), scope
      enforcement (viewer token 403 = PAT parity), disabled-user
      revocation on the next request, PAT still works with the RS on,
      introspection fallback IT (active + wrong-aud + opaque),
      unconfigured loopback posture stays open
- [x] 3.3 The focused four-package suite green under -race (2026-11-11: mcp+auth+config ok 32s; the internal/server full package green in halves - 3449s + 412s at the 100m budget the suite outgrew; the rate-limit battery deterministic under -race since fd07be3)
      ./internal/config/ ./internal/server/ -count=1 -race`

## 4. Docs + spec

- [x] 4.1 `docs/how-to/mcp.md`: the OIDC bearer section (config knobs,
      audience choice, key rotation notes, introspection fallback +
      its no-cache tradeoff, the 60s leeway, failure shapes) — no new
      nav entry (existing page)
- [x] 4.2 Spec delta (this change's specs/) + tasks ticked

## 5. Review round (slice 2) — the deferred minors M3–M11

- [x] 5.1 M3 failure-path budgets: FAILED discovery/JWKS fetches arm a
      30s hold (fail fast cold, stale-while-error warm); opaque
      introspection gains a 30s per-token-hash negative cache
      (transport failures only — active:false is an answer, never a
      failure); adversarial tests pin the windows
- [x] 5.2 M4 admin-token prefix expectation documented (how-to
      validation-laws bullet + config.go/cfgfile comments; code
      untouched, per the dispatch)
- [x] 5.3 M5 any-dot JWT routing: looksLikeJWT = contains-dot, the
      three-non-empty-segment compact-JWS shape enforced inside
      validateJWT; dotted tokens never introspect (matches the docs)
- [x] 5.4 M6 bootstrap guards: disabled-account refusal + first-subject
      -only binding per issuer (re-issued-email adoption hole closed);
      both leave no binding; the link audit-row gap stays D4's recorded
      limitation
- [x] 5.5 M7 JWK alg/key_ops honored: a published alg binds the key,
      key_ops without verify is never used
- [x] 5.6 M8 tolerant email/email_verified parsing, fail closed
      (stringified booleans; non-string email = absent)
- [x] 5.7 M9 doc truths: rotation latency = JWKS TTL (≤5 min) at both
      claim sites, iat/typ/scope non-enforcement noted, distinct-audience
      (≠ login client id) guidance in the operator notes, task 2.2
      wording precision
- [x] 5.8 M10 validRSEndpoint: endpoint scheme ≥ issuer scheme (an
      https issuer never names http, loopback included) — RS lane only;
      the login plane keeps the shared base law (mirror queued for its
      own lane; zone conflict recorded in the lane report)
- [x] 5.9 M11 report-viewer OIDC gap ledgered with rationale: the
      viewer's guard takes no OIDC bearers (fail closed — secure by
      omission); documented in the how-to + design D1 addendum; widening
      the viewer guard is outside this lane's zone (internal/server
      routes)
