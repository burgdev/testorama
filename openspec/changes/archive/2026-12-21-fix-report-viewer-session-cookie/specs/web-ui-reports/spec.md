## ADDED Requirements

### Requirement: The viewer mounts read the browser session
Every report viewer mount SHALL authenticate a browser through the
`__Host-session` cookie when no header token rides the request — the
run's report root (`GET /testruns/{testRun}/report`), its paths
(`GET /testruns/{testRun}/report/{path...}`), a result's report
(`GET /testruns/{testRun}/results/{result}/report` and its paths),
and the bare attachment shell
(`GET /testruns/{testRun}/attachments/{hash}`) — by the ONE shared
resolver the auth middleware uses (the security capability's `Cookie
sessions for the browser`): the session store only, the principal
marked `ViaCookie`, the header lanes untouched. The mounts stay
GET-only: a state-changing method on a mount is refused by the router's
method law exactly as today (405), so the cookie-authenticated origin
gate never has a surface there and the cookie lane stays read-only.

The 401 the mounts answer for a missing or dead credential SHALL carry a
`correlation_id` field in the body (a fresh id per refusal, the same id
shape a 5xx mints, logged with the refusal's audit row), and the SPA
quotes that id whole as sent, never one it invents.

Tenant scoping is unchanged and stays where it is: the session principal
rides the same project gates as every other principal
(`viewerProjectGate` after the run lookup: `AllowedProject`, the org
gate, then the per-project scope; `viewerRunVisible` for the
standing-filter boundary). A principal that may not read the run's
project gets the same byte-identical no-leak 404 as any other lane; a
principal that may read the project but lacks `testRuns:read` gets the
session lane's 403 wording (ask an admin for a role with read access).
An attachment served by hash keeps its content type and
`Content-Disposition` unchanged.

#### Scenario: The browser path with only the cookie
- **WHEN** a user logs in (password, or OIDC through the loopback IdP
  fixture), then opens a run's report, its data paths and an attachment
  with only the `__Host-session` cookie
- **THEN** every mount answers 200 for a run the session's principal may
  read; with the viewer's cookie lane removed, each answers 401 `missing
  API key` and the pin fails

#### Scenario: Refused where the principal may not read
- **WHEN** the cookie's principal may not read the run's project
- **THEN** the mount answers the no-leak 404, and with read access to the
  project but no `testRuns:read` in it, the session lane's 403; both by
  kind, byte-identical to the header-token lanes' answers

#### Scenario: The 401 names a correlation id
- **WHEN** a mount refuses a request whose cookie does not resolve
- **THEN** the body carries `correlation_id`, and the SPA state that
  follows quotes that same id
