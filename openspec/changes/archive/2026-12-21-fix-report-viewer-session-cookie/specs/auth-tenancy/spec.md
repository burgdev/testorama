## MODIFIED Requirements

### Requirement: The login door redirects to SSO when configured
When single sign-on is configured, `GET /login` SHALL answer a redirect
into the OIDC flow (issuer + client id, auth mode keys or single-admin;
the same state + PKCE S256 start the SSO button uses) instead
of rendering the local login form first. The redirect chain SHALL be
issuer-config-only: every hop is named by the server, and no request
parameter can bend it anywhere but the configured issuer or the
server's own flow start. `GET /login` SHALL render the SPA login
surface instead when single sign-on is off, when the request carries
an `sso` parameter (the callback landing — a finished or failed flow
must never bounce back to the issuer), or when it explicitly asks for
the local form (`?local=1`) AND local password logins exist; with
only single sign-on available there SHALL be no local-form surface at
all.

#### Scenario: SSO on, plain visit
- **WHEN** an unauthenticated browser loads /login on a server with
  single sign-on configured
- **THEN** the response is a 302 whose chain ends on the CONFIGURED
  issuer's authorize endpoint with an S256 code challenge, a state
  parameter, and no code_verifier on the wire

#### Scenario: The redirect never trusts the request
- **WHEN** /login is requested with any ?next= value from the
  open-redirect attack table (scheme-relative, absolute, backslash,
  control characters) or any other request-supplied URL
- **THEN** no Location in the chain contains the attack value, and
  the only origin named is the configured issuer; a sanitized
  same-origin relative ?next= rides through to the flow start

#### Scenario: The escape hatch and the landing
- **WHEN** /login?local=1 is requested while local password logins
  exist, or /login?sso=… (ok or err) is requested at all
- **THEN** the SPA login surface renders (200), never a redirect to
  the issuer

#### Scenario: SSO off
- **WHEN** /login is requested on a server with no issuer configured
- **THEN** the SPA login surface renders exactly as before

#### Scenario: Client-side navigation honors the same law (task 4)
- **WHEN** the SPA navigates to /login in-app (the auth-guard bounce
  after a 401, the sign-in chip, sign-out) on a server with single
  sign-on configured, without an `sso` parameter or the local hatch
- **THEN** the SPA does not render the local form: it performs a
  full-page pass through the server's /login door so the server's
  redirect chain applies, carrying only a sanitized same-origin
  relative ?next= (the SPA names no issuer and builds no authorize
  URL itself); the same three shapes that spare a full-page load
  (`?sso=…`, `?local=1` while local password logins exist, SSO off)
  render the SPA surface instead, and a failed SSO status probe
  fails open so the password door stays reachable

#### Scenario: One signal decides both halves
- **WHEN** the SPA needs to know whether the door redirects (the
  router guard) or whether the SSO button and the local hatch are
  valid (the login view)
- **THEN** both read the same server-provided signal
  (GET /api/v1/auth/oidc/status), which answers configured only when
  the user login plane is on: the exact condition under which
  local password logins exist and the ?local=1 hatch is honored

#### Scenario: The bounce before the first navigation settles keeps the address
- **WHEN** a hard load of any address meets a 401 before the router's
  first navigation has settled (the shell's own whoami probe answers
  inside that window, the route's chunk still in flight)
- **THEN** the bounce lands on the login door carrying THAT address,
  sanitized by the open-redirect law, in `?next=` — on the SPA's door
  with single sign-on off, and through the full-page pass-through with
  it on — without waiting for the first navigation to settle; and the
  same 401 on the door's own address (`?sso=…`, `?local=1`, a `?next=`
  of its own) bounces nowhere, so that address is kept

#### Scenario: The address the bounce reads passes the open-redirect law
- **WHEN** the address a 401 bounces from is `/` (the landing default)
  or is refused by the open-redirect law (`//host`, `/\host`, a control
  character)
- **THEN** the door opens without `?next=` — the landing default, never
  a hostile ride — exactly as the in-app bounce always has

#### Scenario: One automatic pass per page load
- **WHEN** the current page load already arrived through the
  provider's return (the callback landing `?sso=ok`) and a further
  401 fires in it
- **THEN** the SPA never performs a second automatic pass through
  the /login door: the shell shows the refused-session state (the
  web-ui-shell law) instead, so a server-side refusal cannot turn
  into a single sign-on loop; a fresh page load starts its own
  budget of one
