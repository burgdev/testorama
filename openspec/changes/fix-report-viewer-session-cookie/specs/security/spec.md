## MODIFIED Requirements

### Requirement: Cookie sessions for the browser
Browser sessions SHALL use a cookie instead of a token in
`localStorage`. The cookie is `__Host-session`, `HttpOnly`, `Secure`,
`SameSite=Lax`, `Path=/`, and it SHALL have no `Domain` attribute, so
it belongs to exactly one host. The SPA SHALL NOT store a session
token in `localStorage`, `sessionStorage` or any other script-readable
place. On upgrade, an existing `localStorage` key is removed.

Personal access tokens stay bearer tokens for the CLI, CI, MCP and API
clients, unchanged. A request carrying an `Authorization` header is
authenticated by that header and not by the cookie.

THE COOKIE LANE IS ONE RESOLUTION, SHARED BY EVERY AUTHENTICATED
SURFACE. The auth middleware and the report viewer's mounts SHALL
resolve a request's credential through the ONE shared resolver
(`ResolveCredential`, `internal/auth`): the header token first (the
bearer or `X-Testorama-Key` carrier: the admin digest, the session
store, the key store, then the OIDC resource-server lane where the
caller rides it; the report viewer keeps its recorded deviation of
taking no OIDC bearers), and ONLY when no header token is present,
the `__Host-session` cookie resolved through the session store
ONLY, never the key lane, with the principal copied and marked
`ViaCookie` per request. The shared resolver owns the copy-and-mark
itself, so the middleware's invariants cannot drift: the user
store's shared principal cache is never mutated (a bearer request
must never cache `ViaCookie`; a cookie-authenticated request's
principal never leaks into a keyed lane). A cookie whose value is
not a live session (expired, revoked, or shaped like an API key)
authenticates nothing and answers 401.

#### Scenario: Script cannot read the session
- **WHEN** a user logs in through the SPA
- **THEN** the session is in an `HttpOnly` cookie, and
  `document.cookie`, `localStorage` and `sessionStorage` contain no
  session token

#### Scenario: Logout
- **WHEN** the user logs out
- **THEN** the server deletes the session row and clears the cookie

#### Scenario: The report viewer reads the cookie
- **WHEN** a browser holding a live `__Host-session` cookie and no
  `Authorization` or `X-Testorama-Key` header asks any report viewer
  mount for a run its session's principal may read
- **THEN** the mount answers 200 exactly as the `/api/v1` tree does
  for the same cookie; with the resolver's cookie lane removed, the
  mount answers 401 and the pin fails

#### Scenario: The header wins over the cookie
- **WHEN** a request carries a header token AND a `__Host-session`
  cookie (the header token an API key, the cookie a stale or foreign
  session)
- **THEN** the request is authenticated by the header token alone,
  never by the cookie; with the precedence inverted (the cookie
  consulted while a header token rides), the pin fails

#### Scenario: A key-shaped cookie value is refused
- **WHEN** the `__Host-session` cookie's value is a syntactically
  valid API key
- **THEN** it authenticates nothing: the cookie lane resolves through
  the session store only, so the answer is 401, never the key
  lane's 200

#### Scenario: An expired or revoked session's cookie is refused
- **WHEN** the cookie's session has expired or was revoked
- **THEN** the mount answers 401 with the viewer's own refusal shape
  (the correlation id in the body, the same id a 5xx carries), never
  a fall-through to any other lane
