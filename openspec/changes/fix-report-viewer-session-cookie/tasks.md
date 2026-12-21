# Tasks: fix-report-viewer-session-cookie

## 1. The shared resolver (server)

- [x] 1.1 Add `ResolveCredential` to `internal/auth` (its own file): the
  EVIDENCE: internal/auth/resolve.go (new) + internal/auth/resolve_test.go — TestResolveCredential* green (devtool test 'TestResolveCredential' ./internal/auth; log ~/.tmp-ci/viewer-cookie-logs/impl/)
  header lanes in the middleware's order (admin digest, session store,
  key store, the OIDC resource-server lane behind a caller opt-in),
  then, when no header token is present, the `__Host-session` cookie
  through the session store only; the result names its lane; the cookie
  branch copies the principal and marks `ViaCookie` on the copy
  (design §2). Focused cells: the precedence, the lane set, the
  copy-and-mark invariant (mutants: cookie lane removed, precedence
  inverted, cached principal mutated).
- [x] 1.2 Delegate the middleware's `resolvePrincipal` to it (the
  EVIDENCE: internal/auth/middleware.go resolvePrincipal delegates; standing pins green ('TestMiddleware|TestSession|TestCookie|TestToken|TestAuth' ./internal/auth, 106.205s ok)
  per-IP cap, the origin gate, org resolution and the per-key caps stay
  in the middleware). The standing middleware pins stay green.
- [x] 1.3 Delegate `viewerAuthenticate` to it (the anonymous-read
  EVIDENCE: internal/server/routes_reports.go delegates (no OIDC lane, the recorded deviation); TestReportViewer* standing pins green (17-22s ok)
  fallback and the query-string key refusal stay with the viewer); the
  viewer keeps no OIDC lane (the recorded deviation).

## 2. The viewer mounts (server)

- [x] 2.1 The cookie reaches all four mount families through
  EVIDENCE: internal/server/it_reports_cookie_test.go — TestViewerCookie* (9 cells) green ('TestViewerCookie' ./internal/server)
  `viewerAuthenticate` (report root, its paths, a result's report, the
  bare attachment shell). Focused cells: 200 where the principal may
  read; 403/404 by kind where it may not; expired/revoked cookie 401;
  key-shaped cookie 401; write method 405 (design §6, cells 1-5, 7).
- [x] 2.2 The 401 body gains `correlation_id` (fresh per refusal,
  EVIDENCE: correlation_id (ids.New()[:12]) in the 401 body + the viewer.auth.refuse audit row (auth/audit.go const) — TestViewerCookie401AuditRow green
  logged with the refusal's audit row); the SPA quotes it whole.
- [x] 2.3 The attachment's content type and `Content-Disposition`
  EVIDENCE: TestViewerCookieAttachmentHeaders green (image/png + inline unchanged under the cookie)
  unchanged — a regression cell pins them.

## 3. The loop guard (SPA)

- [x] 3.1 The guard module (module-level flag; design §4): set by the
  EVIDENCE: web/src/lib/refusedSession.ts (the flag, the probe, the latch); App.vue onUnauthorized awaits unauthorizedUnderGuard; LoginView sets the flag at the ?sso=ok LANDING (before the early finish — a live session bypasses claimSso)
  login view's `?sso=ok` handler, read by `App.vue`'s 401 bounce; the
  bounce probes `/api/v1/me` once when the flag is set (200 → the
  refused-session state; 401 → the door as before).
- [x] 3.2 The refused-session state on the report view's error surface
  EVIDENCE: web/src/views/TestRunReportView.vue — TorErrorState (copy+id+Retry) with Sign out composed in the host; web/tests/refusedSession.spec.ts 10 cells green
  through `TorErrorState`: the exact copy (design §4), the
  correlation-id line (no id, no line), Retry (probe once, re-run the
  failed loads, never a redirect) and Sign out.
- [x] 3.3 Component cells: after one automatic redirect a second 401
  EVIDENCE: web/tests/refusedSession.spec.ts — the shell cells (state/no bounce; fresh page load allows one; dead session reaches the door; no id no line) + the state cells (exact copy, the 401's own id, Retry x2, Sign out)
  shows the state (no second redirect); a fresh page load allows one; a
  dead session still reaches the door; the copy by kind with the id.

## 4. The journey and the loop cells

- [x] 4.1 The journey cell (the owner's end-to-end): password login;
  EVIDENCE: web/tests/journey/viewerCookie.e2e.ts — password + OIDC (the loopback IdP stub web/tests/journey/idp-stub.mjs) then every mount 200 with ONLY the cookie; 3/3 cells green (impl/journey-cells.log) through the HAND-RUN recipe web/tests/journey/viewer-cookie-recipe.sh (the seeded journey recipe refuses the clone: its install guard refuses the symlinked node_modules and its server is auth=none with no issuer)
  OIDC login through the loopback IdP fixture; then the run's report,
  its data paths and an attachment with ONLY the cookie: 200 on every
  mount, the iframe assets included.
- [x] 4.2 The loop's own cell: a server that refuses the mount while
  EVIDENCE: web/tests/journey/viewerCookieLoop.e2e.ts — the staged refusing mount under a live /api/v1/me: the state with the 401's OWN correlation id, no second redirect, Retry re-shows; green
  `/api/v1/me` answers 200 → the reader sees the state, not a second
  redirect.

## 5. The gates

- [x] 5.1 `dev build` and the focused cells (`dev test '<Focus>'
  EVIDENCE: dev build green (impl/web-build3.log); dev lint at the end: 0 issues (impl/dev-lint.log)
  '<pkg>'`) per the box; `dev lint` once at the end.
- [x] 5.2 The web gates at landing: `scripts/token-lint.sh`, the law
  EVIDENCE: the WHOLE web unit suite once through `devtool web test` under the slot: ok true, exit 0, 400.284s (impl/web-unit-suite.json — token-lint, vocabulary, quarantine, vue-tsc, vitest incl. the law specs, eslint); the journey battery names the new cells (viewerCookie*.e2e.ts, the recipe)
  specs (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); the journey battery names the new cells.
- [x] 5.3 The UI review's evidence pair (design §8) through the
  EVIDENCE: DONE (the fix round): the committed capture recipe — web/tests/journey/viewer-cookie-capture.mjs (the *-capture.mjs precedent; both sides) + the capture half of web/tests/journey/viewer-cookie-recipe.sh (capture-after, capture-before <clone>, capture-manifest) — and the committed manifest web/tests/journey/viewer-cookie-manifest.json (each side's commit, every shot's sha256, the axe reads, the guard/loop facts); the BEFORE at the change's base on main (c7e4aa26, the real loop to the 429 settle, the O-2 claim staging) reproduces the UI reviewer's pair byte-identically (all four sha256s), the AFTER at the tip (axe zero on all four reads, door count 1 after the landing); the pair's logs under ~/.tmp-ci/viewer-cookie-logs/fixround/capture/ (each names its commit and every shot's sha256)
  committed recipe (390 and 1440, light and dark, before/after; the
  login door pixel-identical).
- [x] 5.4 No SQL changes: nothing under `internal/db/` moves; the SQL
  EVIDENCE: verified: nothing under internal/db/ moves (git status names no internal/db path); no SQL touched
  dialect cells are not owed.

## 6. Records

- [x] 6.1 The handoff report: the files-touched list complete, the
  EVIDENCE: the handoff report (the master's inbox): the files-touched list complete, the mutants NOT yet run (named below), the logs under ~/.tmp-ci/viewer-cookie-logs/impl/, both servers stopped by their recorded pids (the recipe's stop)
  pinned mutants named, the logs under `~/.tmp-ci/viewer-cookie-logs/`,
  the repro server stopped by its recorded pid.
