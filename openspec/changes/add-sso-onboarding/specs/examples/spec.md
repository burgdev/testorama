# examples Specification (delta)

## ADDED Requirements

### Requirement: The zitadel stack ships a one-shot SSO setup
`examples/compose/zitadel-postgres/` SHALL provide a one-shot helper
(`docker compose run --rm sso-setup`, host wrapper `sh sso-setup.sh`)
that registers the single sign-on client at Zitadel through its APIs
with FIXED DEFAULTS and no prompts: org `testorama`, project
`testorama`, OIDC app `testorama-web` (public client, PKCE,
development mode for the plain-http localhost redirect, redirect URI
`http://localhost:8081/api/v1/auth/oidc/callback` + post-logout), and
the human user `dev` with a generated password printed ONCE. The
helper SHALL authenticate as a service user whose personal access
token Zitadel provisions at first start into a shared volume (no
admin password on the wire, no Console interaction), it SHALL be
idempotent (existing org/project/app/user reused, an existing user's
password never changed), and the host wrapper SHALL write/update the
stack `.env` with issuer + client id together (the both-or-neither
law) and print the recreate-testorama step plus the matching
Testorama user creation call.

#### Scenario: One command replaces the Console walkthrough
- **WHEN** the stack is up (postgres + zitadel healthy) and
  `docker compose run --rm sso-setup` runs against a fresh Zitadel
- **THEN** org, project, OIDC application and the dev user exist at
  Zitadel, the client id and the generated password are printed, and
  re-running the helper reuses everything without changing the
  password

#### Scenario: A stack that predates the helper says so
- **WHEN** the helper runs against a Zitadel first started without
  the setup token provisioning (no /setup/pat in the shared volume)
- **THEN** it fails with an explanation naming the recreate step
  instead of a stack trace
