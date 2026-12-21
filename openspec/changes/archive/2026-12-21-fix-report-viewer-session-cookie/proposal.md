# Proposal: fix-report-viewer-session-cookie

## Why

THE OWNER's P0 report on Dec 21, verbatim — the owner's words are spec
content, carried whole:

> ### P0: report viewer ignores the session cookie → SSO login loop
> `GET /testruns/{id}/report/index.html` (and the other mounts in
> `routes_reports.go`: `/testruns/{id}/report/{path…}`,
> `/testruns/{id}/results/{r}/report/{path…}`,
> `/testruns/{id}/attachments/{hash}`) answers 401 `missing API key` for
> a browser with a valid `__Host-session` cookie. The `/api/v1` routes
> answer 200 for the same cookie.
>
> Cause: `viewerAuthenticate` (`internal/server/routes_reports.go`,
> around line 197) uses `auth.TokenFromRequest(r)`, which reads only the
> `Authorization` and `X-Testorama-Key` headers. The cookie lane from
> `internal/auth/middleware.go` (around line 395:
> `sessionCookieToken`, resolved through the session store only,
> principal marked `ViaCookie`) is missing there.
>
> Effect with SSO: the viewer 401 makes the SPA bounce to `/login`,
> Zitadel logs the user in silently, and the loop repeats until the
> per-IP login limit answers 429.
>
> Fix:
> - When no header token is present, `viewerAuthenticate` reads the
>   session cookie the same way the middleware does: session store only,
>   never the API-key lane.
> - Better: share one resolver function between the middleware and the
>   viewer, so the two paths can't drift apart again.
>
> Also:
> - The SPA should not bounce to SSO again right after a successful SSO
>   return: at most one automatic redirect per page load, then show
>   "signed in, but this page refused your session (correlation id …)".
>   That way a server bug can't turn into a redirect loop.
> - Add an end-to-end test for the browser path: log in (password and
>   OIDC), then open a run's report and its iframe assets with only the
>   cookie, and expect 200.

REPRODUCED in the clone `/home/tobias/.tmp-ci/viewer-cookie-spec`
(server pid 760325, port 9200, stopped by its recorded pid; the log is
`~/.tmp-ci/viewer-cookie-logs/repro.log`): a password login with
`Origin: http://127.0.0.1:9200` answers `Set-Cookie: __Host-session=…;
Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax`;
`GET /api/v1/me` with only that cookie answers 200;
`GET /testruns/{id}/report/index.html` with only that cookie answers 401
`{"error":"unauthorized","message":"missing API key",…}`; the same
mount with a header token answers 200; the result-report root and the
bare attachment mount answer 401 with the cookie. No loopback OIDC
login was driven live (see design §1: what stands in for the provider's
return); the SPA half of the loop is read in the code and named below.

## What Changes

- **ONE SHARED RESOLVER (the owner's "better")**: `ResolveCredential`
  in `internal/auth` — the header lanes in the middleware's order
  (admin digest, session store, key store, the OIDC resource-server
  lane where the caller rides it), then, when no header token is
  present, the `__Host-session` cookie through the session store ONLY,
  the principal copied and marked `ViaCookie`. The middleware's
  `resolvePrincipal` and the viewer's `viewerAuthenticate` both call it;
  the precedence and the invariants live in one place (design §2).
- **The viewer's four mounts gain the cookie lane** (report root, its
  paths, a result's report, the bare attachment shell): GET only, tenant
  scoping unchanged (`viewerProjectGate`, `viewerRunVisible`), the
  attachment's content type and `Content-Disposition` unchanged; the
  401 body gains a `correlation_id` (design §3).
- **THE LOOP GUARD in the SPA**: at most one automatic single
  sign-on redirect per page load; after the return landing, a 401 on a
  session `/api/v1/me` says is live renders the refused-session state
  (the exact copy in design §4) with the 401's own correlation id, a
  Retry that re-checks once and a Sign out; the login door's law is
  untouched.
- **The journey cell** the owner asked for (password and OIDC through
  the tree's loopback IdP fixture) and the loop's own cell (a server
  that refuses the mount with the session valid: the reader sees the
  state, not a second redirect). No SQL changes: the SQL dialect cells
  are not owed (design §6).

## Impact

- Spec deltas: `security` (MODIFIED `Cookie sessions for the browser`),
  `auth-tenancy` (MODIFIED `The login door redirects to SSO when
  configured`), `web-ui-reports` (ADDED `The viewer mounts read the
  browser session`), `web-ui-shell` (ADDED `A refused session shows the
  state, never a second redirect`) — assembled by the rooted assembler
  `~/.tmp-ci/viewer-cookie-logs/build-deltas.py` (`--check --root`,
  exit 0, `TOTAL lost words: 0`).
- Code zone in design §7; a security change read as such (design §5).
- The SPA state moves pixels: a UI review in the full form is owed
  (design §8).
