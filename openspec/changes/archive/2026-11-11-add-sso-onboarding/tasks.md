# Tasks: add-sso-onboarding

- [x] 1. Zitadel auto-setup helper in examples/compose/zitadel-postgres/: one-shot service/script, fixed defaults (org/project/app testorama, testorama-web; user dev + generated password printed once), v2 API for the password, numeric authMethodType 2, writes .env (issuer + client id), prints restart step; live-verified end-to-end against the running stack (docker compose up, run helper, restart testorama, SSO login works)
- [x] 2. README: the manual console section replaced by the one-command flow; auth.md's OIDC walkthrough points at the helper
- [x] 3. Login auto-redirect: GET /login 302s to the configured OIDC authorize URL (PKCE) when OIDC is on; local-form escape hatch only while local password logins are enabled; issuer-only target (never request-supplied), regression beside the existing suffix-attack/redirect tables
- [x] 4. Web: LoginView/SSO button surface adjusted for the redirect world (no dead button when auto-redirect is on; ?local=1 path renders the form when local logins exist); SPA-side navigations to /login (auth-guard bounce, sign-in chip, sign-out) pass through the server door on the same signal (router/loginDoor.ts + lib/ssoDoor.ts)
- [x] 5. Gates: export TMPDIR=$HOME/.tmp-ci; go build ./... + focused auth/login ITs + the OIDC suite green; docker compose config green; web pnpm vue-tsc -b + vitest run green; docs: just docs build strict; em-dash/vocabulary scans on touched docs
- [x] 6. Report: each owner ask restated with its delivered state; the two logins question answered concretely (before/after behavior)
