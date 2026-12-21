# Tasks: fix-report-viewer-session-cookie

## 1. The shared resolver (server)

- [ ] 1.1 Add `ResolveCredential` to `internal/auth` (its own file): the
  header lanes in the middleware's order (admin digest, session store,
  key store, the OIDC resource-server lane behind a caller opt-in),
  then, when no header token is present, the `__Host-session` cookie
  through the session store only; the result names its lane; the cookie
  branch copies the principal and marks `ViaCookie` on the copy
  (design §2). Focused cells: the precedence, the lane set, the
  copy-and-mark invariant (mutants: cookie lane removed, precedence
  inverted, cached principal mutated).
- [ ] 1.2 Delegate the middleware's `resolvePrincipal` to it (the
  per-IP cap, the origin gate, org resolution and the per-key caps stay
  in the middleware). The standing middleware pins stay green.
- [ ] 1.3 Delegate `viewerAuthenticate` to it (the anonymous-read
  fallback and the query-string key refusal stay with the viewer); the
  viewer keeps no OIDC lane (the recorded deviation).

## 2. The viewer mounts (server)

- [ ] 2.1 The cookie reaches all four mount families through
  `viewerAuthenticate` (report root, its paths, a result's report, the
  bare attachment shell). Focused cells: 200 where the principal may
  read; 403/404 by kind where it may not; expired/revoked cookie 401;
  key-shaped cookie 401; write method 405 (design §6, cells 1-5, 7).
- [ ] 2.2 The 401 body gains `correlation_id` (fresh per refusal,
  logged with the refusal's audit row); the SPA quotes it whole.
- [ ] 2.3 The attachment's content type and `Content-Disposition`
  unchanged — a regression cell pins them.

## 3. The loop guard (SPA)

- [ ] 3.1 The guard module (module-level flag; design §4): set by the
  login view's `?sso=ok` handler, read by `App.vue`'s 401 bounce; the
  bounce probes `/api/v1/me` once when the flag is set (200 → the
  refused-session state; 401 → the door as before).
- [ ] 3.2 The refused-session state on the report view's error surface
  through `TorErrorState`: the exact copy (design §4), the
  correlation-id line (no id, no line), Retry (probe once, re-run the
  failed loads, never a redirect) and Sign out.
- [ ] 3.3 Component cells: after one automatic redirect a second 401
  shows the state (no second redirect); a fresh page load allows one; a
  dead session still reaches the door; the copy by kind with the id.

## 4. The journey and the loop cells

- [ ] 4.1 The journey cell (the owner's end-to-end): password login;
  OIDC login through the loopback IdP fixture; then the run's report,
  its data paths and an attachment with ONLY the cookie: 200 on every
  mount, the iframe assets included.
- [ ] 4.2 The loop's own cell: a server that refuses the mount while
  `/api/v1/me` answers 200 → the reader sees the state, not a second
  redirect.

## 5. The gates

- [ ] 5.1 `dev build` and the focused cells (`dev test '<Focus>'
  '<pkg>'`) per the box; `dev lint` once at the end.
- [ ] 5.2 The web gates at landing: `scripts/token-lint.sh`, the law
  specs (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); the journey battery names the new cells.
- [ ] 5.3 The UI review's evidence pair (design §8) through the
  committed recipe (390 and 1440, light and dark, before/after; the
  login door pixel-identical).
- [ ] 5.4 No SQL changes: nothing under `internal/db/` moves; the SQL
  dialect cells are not owed.

## 6. Records

- [ ] 6.1 The handoff report: the files-touched list complete, the
  pinned mutants named, the logs under `~/.tmp-ci/viewer-cookie-logs/`,
  the repro server stopped by its recorded pid.
