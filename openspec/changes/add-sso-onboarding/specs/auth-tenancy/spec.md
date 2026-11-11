# auth-tenancy Specification (delta)

## ADDED Requirements

### Requirement: The login door redirects to SSO when configured
When single sign-on is configured (issuer + client id, auth mode keys
or single-admin), `GET /login` SHALL answer a redirect into the OIDC
flow (the same state + PKCE S256 start the SSO button uses) instead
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
