# cli-login Specification

## ADDED Requirements

### Requirement: Interactive CLI login
`testo login` SHALL prompt for the server URL when neither `--api-url`
nor `TESTORAMA_API_URL` names one (an explicit value is the answer, not
a pre-fill to re-confirm), then the login, and the password (never
echoed), exchange the password for a session token via the auth/login
endpoint, and store the URL and token — never the password — in a
per-user credential file with owner-only permissions. A corrupt
credential file SHALL be ignored with a note on stderr (naming the
file) at every seam that consults it — once per invocation.

#### Scenario: One-trip password
- **WHEN** `testo login` completes
- **THEN** the password traveled in exactly one request and the store
  contains a token, not the password

#### Scenario: Long-lived personal token
- **WHEN** `testo login --pat NAME` completes
- **THEN** a personal access token named NAME was minted through the
  fresh session, THAT token is stored instead of the session token, and
  the bootstrap session is dropped server-side on EVERY exit of the
  mint lane (success, mint failure, empty key material)

#### Scenario: Mint failure drops the bootstrap session
- **WHEN** the personal-token mint fails after a successful login
- **THEN** the CLI still attempts to drop the bootstrap session
  server-side before returning the mint error (best-effort: a failed
  drop is noted, never masking the mint error)

#### Scenario: Auth mode none refuses honestly
- **WHEN** the target server runs auth mode none
- **THEN** `testo login` fails with the server's own no-login-surface
  message and stores nothing

### Requirement: Stored-credential precedence
Every API-speaking CLI command (run, watch, upload, the read groups,
tui, mcp) SHALL resolve the server URL and API key as flag > env >
[cli] settings > stored login, and a stored token SHALL only be sent to
the server it was minted for.

#### Scenario: Login fills the connection
- **WHEN** a stored login exists and no flag/env names a server or key
- **THEN** the command uses the stored URL and token

#### Scenario: Token never crosses servers
- **WHEN** the resolved URL differs from the stored login's server
- **THEN** the stored token is not sent, and a note names both servers
  and how to obtain a credential for the target

### Requirement: Logout and identity
`testo logout` SHALL revoke a stored session server-side and clear the
store (a stored personal token is cleared locally with a note that it
remains valid until revoked). `testo whoami` SHALL resolve the
connection through the same precedence chain, report where each value
came from, and render the me endpoint's identity and effective
per-project roles (with `--json` passing the me document through
verbatim).

#### Scenario: Whoami after login
- **WHEN** `testo whoami` runs with a stored login
- **THEN** it shows the user, groups and effective project roles using
  the stored token, and names the stored login as the credential source
