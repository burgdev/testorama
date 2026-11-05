## MODIFIED Requirements

### Requirement: Login with bcrypt and long-lived bearer sessions
Users SHALL log in with login + bcrypt-verified password. Sessions are
minted once, hashed at rest like API keys, and revocable. How the
session is delivered depends on the client:
- **Browser (SPA)**: the session SHALL be delivered only as a
  `__Host-session` cookie (`HttpOnly`, `Secure`, `SameSite=Lax`,
  `Path=/`, no `Domain`), and the response body SHALL NOT contain the
  token. Cookie-authenticated state-changing requests are subject to
  the Origin check (web-hardening "Origin check on cookie-authenticated
  writes"). In the opt-in cross-site bearer mode, the token is returned
  in the body for in-memory use, with a short idle timeout.
- **Non-browser clients** (`testo login`, scripts) are login requests
  that carry no `Origin` header. They SHALL receive the bearer token in
  the body as today, and no cookie, so existing CLI versions keep
  working. A request that carries an `Origin` header SHALL always get
  the browser delivery. The only exception is opt-in bearer mode with
  an allowlisted origin.

Login SHALL be rate-capped per client IP (per instance, in-memory) and
SHALL answer one honest 401 for unknown login, wrong password,
disabled account, and no-password accounts — every refusal shape
costing one bcrypt-shaped comparison (timing-equalized). Passwords
longer than bcrypt's 72-BYTE input limit SHALL be refused at
validation with a clear error. In auth mode none the login surface
SHALL refuse (503) — the anonymous/proxy-header path stays unchanged.

#### Scenario: Wrong password, no oracle
- **WHEN** a login attempt uses an unknown login, a wrong password, a disabled account, or an account with no password set
- **THEN** the response is an identical 401 (timing-equalized), audited as a failed login with a bounded actor

#### Scenario: Browser login sets a cookie, not a token
- **WHEN** the SPA logs in
- **THEN** the response sets `__Host-session` and its body contains no
  session token

#### Scenario: CLI login gets a bearer token
- **WHEN** `testo login` logs in (no `Origin` header)
- **THEN** the response body carries the bearer session token and no
  cookie is set

#### Scenario: Browser cannot ask for a bearer token
- **WHEN** a request with `Origin: https://acme.testorama.io` logs in
  while bearer mode is off
- **THEN** it gets the cookie, and the body contains no token

#### Scenario: Password change revokes other devices
- **WHEN** a user changes their password (current password required)
- **THEN** the presenting session survives and every other session of that user is revoked

#### Scenario: Admin reset and disable kill sessions
- **WHEN** an admin resets a user's password or disables the account
- **THEN** every live session of that user stops authenticating

#### Scenario: Disable and delete kill the machine credentials too
- **WHEN** an admin disables or deletes a user who holds personal access tokens
- **THEN** every PAT of that user stops authenticating immediately, with a pat.revoke audit row per key naming the cause (revocation is terminal — re-enabling resurrects nothing)
