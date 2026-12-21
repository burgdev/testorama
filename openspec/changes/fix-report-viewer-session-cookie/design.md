# Design: fix-report-viewer-session-cookie

## 1. The reading, made ours

The viewer tree (`routes_reports.go`) authenticates through
`viewerAuthenticate`: it reads `auth.TokenFromRequest` (the
`Authorization` and `X-Testorama-Key` headers only) and, when no token
rides the request, answers 401 `missing API key` — the cookie lane the
auth middleware resolves (`sessionCookieToken` → the session store →
the principal marked `ViaCookie`) never runs there. The middleware's
`resolvePrincipal` runs it only when no header token is present
(the header wins), resolves the cookie through the session store ONLY
(never the key lane), and copies the principal before marking
`ViaCookie` (the user store's `PrincipalFor` caches and shares one
principal per user; a sticky flag would leak between lanes).

The SPA half of the loop, read in `web/src`:
`TestRunReportView`'s search index and the composed viewer's data fetch
`/testruns/{id}/report/…` through `api` (`web/src/api/client.ts`); a 401
dispatches the `tor:unauthorized` window event BEFORE any caller
catches it (a swallowed fetch still bounces the shell); `App.vue`'s
`onUnauthorized` routes to the login route with a sanitized `?next=`;
`router/loginDoor.ts` turns that into a full-page pass through the
server's `/login` door (`window.location.replace`); the server 302s
into the OIDC flow; the provider returns to `/login?sso=ok`; the login
view exchanges the cookie and `router.replace`s back to `?next`; the
mount 401s again; the shell bounces again — each iteration spends the
per-IP login limiter until it answers 429.

What stands in for the provider's return in the reading: the live
reproduction drove the password lane (a session minted through
`POST /api/v1/auth/login` with `Origin`, the cookie delivered per the
login law); the OIDC round trip was read, not driven — the tree HAS a
full loopback IdP fixture (`idpStub` in the server's OIDC integration
tests: discovery, authorize, PKCE, token), and the journey cell (§3)
drives the browser through it; no browser-flow IdP was driven live
during the spec pass.

## 2. Ruling A — the shared resolver

ONE function, `ResolveCredential`, in `internal/auth` (its own file).
Both the middleware's `resolvePrincipal` and the server's
`viewerAuthenticate` call it; neither keeps a private copy of the lane
order. Its contract:

1. **The header lanes first.** A request with a header token
   (Authorization: Bearer or X-Testorama-Key) NEVER consults the
   cookie. Lane order inside the token: the admin digest
   (constant-time compare), the session store, the key store, then the
   OIDC resource-server lane — the last only where the caller rides it:
   the middleware rides it; the viewer keeps its recorded deviation
   (the mcp capability: the report viewer takes no OIDC bearers).
2. **The cookie lane, only when no header token is present.** The
   `__Host-session` cookie (`SessionCookieToken`: the token-grammar
   pre-filter keeps junk off the hash lookup) resolves through the
   session store ONLY — never the key lane, so a tossed or stale
   cookie holding a key-shaped value cannot ride the key lane.
3. **The result names the lane it came from** (header-admin, session
   bearer, key, OIDC, cookie-session) so each caller keeps its own
   error shapes and wordings; the viewer keeps its 401 `missing API key`
   shape and its 403 key/session wording split (`keyLane`), the
   middleware keeps its RFC 6750 challenge on the OIDC lane.
4. **The invariants live inside the function.** The cookie branch
   copies the resolved principal and marks `ViaCookie` on the copy
   before returning — the shared principal cache is never mutated, so a
   bearer request can never cache `ViaCookie` and a cookie request's
   principal can never leak into a keyed lane. The cookie branch never
   consults the key store, so a cookie-authenticated request's
   principal never resolves as a key. Both invariants are pinned by
   mutants (§3).

The middleware's surroundings (the per-IP cap, the origin gate on
cookie-authenticated writes, org resolution, per-key caps) and the
viewer's (the anonymous-read fallback, the query-string key refusal)
stay with their callers: they are policy, not credential resolution.

## 3. Ruling B — the viewer's own rules

- **GET only.** The four mount families stay GET-registered (the
  router's method law answers 405 for anything else, exactly as today).
  A cookie-authenticated write to a mount does not exist, so the
  cookie-write origin gate has no surface there; nothing changes for
  it. The origin gate where the middleware applies it (the `/api/v1`
  writes) is unchanged.
- **Which mounts gain the cookie**: the run's report root
  (`handleReportViewerRoot`), its paths (`handleReportViewer`), a
  result's report (`handleResultViewerRoot` / `handleResultViewer`),
  and the bare attachment shell (`handleBareAttachmentShell`) — the
  owner's list; they all authenticate through `viewerAuthenticate`, so
  the shared resolver reaches all four at once.
- **Tenant scoping unchanged.** The session principal rides the gates
  that stand today: `viewerProjectGate` after the run lookup
  (`AllowedProject`, the org gate, then `GrantsIn(project,
  testRuns:read)` — the session lane's 403 wording), and
  `viewerRunVisible` for the standing-filter boundary. A foreign
  project keeps its byte-identical no-leak 404.
- **The 401 body gains `correlation_id`**: a fresh id per refusal (the
  same id shape the 5xx writer mints), logged with the refusal's audit
  row, so support can join a reader's report to the refusal. The SPA
  quotes that id whole; it never invents one.
- **The attachment by hash keeps its content type and
  `Content-Disposition` unchanged** — the cookie changes WHO
  authenticates, not what the mount serves.

## 4. Ruling C — the loop guard in the SPA

**At most ONE automatic single sign-on redirect per page load.** The
guard's state is a module-level flag (`web/src/lib/` guard module) set
by the single sign-on return landing itself — the login view's
`?sso=ok` handler — and read by `App.vue`'s 401 bounce. Why a module
flag and not history state or a persistent store: the provider's round
trip is a FULL-PAGE load (the door pass is `window.location.replace`),
which RESETS the module — the flag is unset at boot and set only when
the return lands in the new document. That reset is the mechanism: the
pre-return document spent the one automatic redirect; the post-return
document never spends another (its flag is set), so the loop cannot
form, and a fresh page load (a new document without the `?sso=ok`
landing) starts its own budget of one. History state cannot carry it
(the full-page replace wipes history state; the issuer chain never
reads our origin's state) and a persistent store (local/sessionStorage)
would survive the reader's own fresh load and wedge the second visit.

When the flag is set and a 401 fires, the shell probes `/api/v1/me`
ONCE before anything else:

- the probe says 200 → the 401 is its own failure kind — a session the
  server says is live but the page refuses — and the page renders the
  refused-session state instead of any redirect;
- the probe says 401 → the session is dead; the honest door applies as
  before (the guard never blocks re-authentication, only the loop).

**The exact copy** (the error-copy law: by failure kind, never a
literal hint, never the API-key hint — the session is valid):

- title: `Signed in, but this page refused your session`
- the id line: the 401 body's `correlation_id`, whole as sent (no id,
  no line)
- guidance: `This looks like a server fault. Retry re-checks your
  session once; sign out and back in if it persists. Quote the
  correlation id when reporting this.`

Two actions only: **Retry** (probe once, then re-run the page's failed
loads; a further 401 with a live session re-shows the state, never a
redirect) and **Sign out** (the logout route, then the login door
explicitly). Sentence case, no em-dash.

**The login door's own sentence stays true**: the door law
(auth-tenancy) is untouched — a plain visit still redirects, `?sso=…`
and `?local=1` still render the SPA surface, and the client-side
navigation law keeps its three spare shapes; the guard only stops the
second AUTOMATIC pass.

## 5. Security, read as such

- The cookie on a report mount is a GET with `SameSite=Lax` and the
  `__Host-` prefix (`internal/auth/cookie.go`): HttpOnly, Secure,
  Path=/, no Domain. A cross-site page cannot read a report through the
  visitor's cookie: the mounts are GET-only and send no
  `Access-Control-Allow-Origin` (no CORP header is sent today either —
  recorded), so a cross-site script's credentialed fetch is refused by
  the browser's same-origin policy and its response is unreadable; Lax
  keeps the cookie off cross-site subresource requests (iframe, fetch,
  XHR) entirely. A top-level link navigation is the visitor's own
  visible navigation — the cookie's intent — not an exfiltration
  channel. Where an operator allowlists a UI origin (the credentialed
  CORS split mode) the browser-auth middleware's CORS echo applies as
  it does on `/api/v1` — an audited operator decision, unchanged here.
- The attachment by hash: its authz today is the run's tenant (the
  mount serves under the same chain: auth demand → run resolve →
  project gates → run visibility), unchanged.
- The correlation id in the new sentence is the same id the 401's body
  carries (§3) — the SPA quotes, the server mints.

## 6. Acceptance and its mutants

Server pins (the focused cells, each with ITS named mutant):

1. A cookie-authenticated GET on each mount answers 200 where the
   session's principal may read it. MUTANT: the resolver's cookie lane
   removed → every cell reds (the owner's 401).
2. 403/404 where it may not, by kind: a foreign project (no-leak 404),
   read access without the scope (the session wording 403).
   MUTANT: the cookie lane short-circuiting the project gates → red.
3. With a header token AND a cookie, the header wins (a valid key on a
   request with a foreign cookie answers by the key). MUTANT: the
   precedence inverted (the cookie consulted while a header rides) →
   red.
4. An expired or revoked session's cookie answers 401 (the refusal
   shape with `correlation_id`). MUTANT: a dead cookie falling through
   to another lane → red.
5. An API key never resolves through the cookie lane: a key-shaped
   cookie value answers 401. MUTANT: the cookie lane consulting the key
   store → red.
6. The sticky-cache invariant: a bearer request never caches
   `ViaCookie`; a cookie request's principal never leaks into a keyed
   lane. MUTANT: the shared resolver mutating the cached principal →
   red (the middleware's existing pin).
7. A write method on a mount with a cookie is refused (405, the
   router's method law) — unchanged, pinned as a regression guard. MUTANT: a mount re-registered for a write method → red.

SPA pins: the loop guard (after one automatic redirect a second 401
shows the state, no second redirect; a fresh page load allows one; a
dead session still reaches the door); the state's copy by kind with the
   correlation id. MUTANT: the id line dropped or the id invented (not the 401's own) → red. MUTANT: the guard removed → the loop's own cell reds
(a second full-page redirect fires).

**The journey cell** (the owner's end-to-end): log in by password; log
in by OIDC through the tree's loopback IdP fixture (`idpStub`: the
journey harness boots the server with the stub issuer); then open a
run's report, its data paths and an attachment with ONLY the cookie:
200 on every mount, the iframe assets included.

**The loop's own cell**: a server that refuses the mount with the
session valid (the fixture answers the mount 401 while `/api/v1/me`
answers 200) — the reader sees the state, not a second redirect.

**SQL dialect cells are not owed**: no query, migration or schema
changes (say so: nothing under `internal/db/` moves).

## 7. Zone

- `internal/auth/resolve.go` (new, the shared resolver) and
  `internal/auth/middleware.go` (delegating) + their focused tests.
- `internal/server/routes_reports.go` (`viewerAuthenticate` delegates;
  the 401 body's `correlation_id`) + the viewer's focused tests.
- `web/src/lib/` (the guard module), `web/src/App.vue` (the bounce
  reads the guard, the probe), `web/src/views/LoginView.vue` (the
  `?sso=ok` handler sets the flag), the refused-session state's host
  (the report view's error surface through `TorErrorState`).
- `web/tests/journey/` (the journey cell, the loop cell) and the visual
  pair under `web/tests/visual/__screenshots__/`.
- Spec deltas: four (the proposal's Impact list); no files under
  `openspec/specs/`.

## 8. The screen (UI review, full form)

The SPA gains a state: the refused-session sentence. The UI review is
owed in the FULL form (markup and copy). The evidence pair by ONE
committed recipe: the run's report view with the state at 390 and 1440,
light and dark, before/after, localStorage cleared, fresh timestamps;
the login door unchanged (a pixel-identical pair for it). The recipe's
home: the journey/visual harness (`just journey` cells under
`web/tests/journey/`, the visual suite `just visual` with its
baselines under `web/tests/visual/__screenshots__/`).

## 9. What the spec leaves open (named for the reviewer)

1. The `correlation_id` field's exact name in the JSON body
   (`correlation_id`, snake_case like the API's other wire fields) —
   ruled here, confirmable in review.
2. Whether the guard module also marks the door pass before it fires
   (belt-and-braces for non-SSO bounces) — not ruled: the return
   landing's flag is sufficient for the owner's loop; the reviewer may
   ask for both.
