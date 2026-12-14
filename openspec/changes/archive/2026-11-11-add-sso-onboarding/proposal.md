# Proposal: add-sso-onboarding (SSO setup automation + login auto-redirect)

## Why (owner asks, verbatim)

> "I tried the zitadel exmples, it is still a lot to setup in zitadel, Is it
> not possible to do this all automatically? Maybe with a setup prompt (asks
> for user name and stuff, but better to just use a default name?)"

> "And with SSO do I see two different logins? Should not the testormana
> login automatically redirect to SSO if enabled?"

## What changes

### 1. Zitadel auto-setup in the compose example

The one-time Zitadel console work (org, project, OIDC application, redirect
URIs, first human user) becomes a one-shot helper in
`examples/compose/zitadel-postgres/`:

- `docker compose run --rm sso-setup` (or equivalent) — logs into the
  Zitadel APIs with the instance admin, then creates everything with FIXED
  DEFAULTS, no prompts: org `testorama`, project `testorama`, OIDC app
  `testorama-web` (PKCE S256, public client), redirect URIs
  `http://localhost:8081/api/v1/auth/oidc/callback` + post-logout, and a
  human user `dev` with a generated password printed ONCE at the end.
- The helper writes/updates the stack `.env` with
  `TESTORAMA_OIDC_ISSUER_URL` + `TESTORAMA_OIDC_CLIENT_ID` (both-or-neither
  law preserved) and prints the restart instruction.
- Known Zitadel API facts (from the compose lane's live verification, use
  them): v1 `AddHumanUser` ignores the password field — set passwords via
  the v2 API; `authMethodType` public is the NUMERIC `2` (the string enum
  silently no-ops into a confidential client and then fails on the empty
  client secret).
- Implementation shape: a self-contained script + one-shot compose service
  (curl/jq style) is preferred; a Go helper command only if the script
  would get ugly. The README's manual setup section shrinks to: run the
  helper, restart, log in.

### 2. Login auto-redirect when SSO is enabled

- When OIDC is configured (issuer + client id set) and the auth mode admits
  it, `GET /login` answers a 302 to the OIDC authorize URL (PKCE) instead
  of rendering the local form first.
- A "use a local account" escape hatch remains reachable (e.g. `/login?local=1`
  or an equivalent link on the error surface) only while local password
  logins are actually enabled. If only SSO is available, no local-form
  surface at all.
- The post-callback flow is unchanged (`/login?sso=ok` → session mint).
- Verify against the existing suffix-attack/redirect tables in the auth
  tests: the auto-redirect target is the CONFIGURED issuer, never a
  request-supplied URL; add the regression there.

## Impact

Examples/self-hosting UX (the SSO front door), plus one server route
behavior. Docs: `docs/self-hosting/auth.md` + the compose README carry the
new one-command flow (docs ship with the change, law 6).
