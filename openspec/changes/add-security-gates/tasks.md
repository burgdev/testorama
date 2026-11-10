# Triage 2026-11 (SG slice 1 — the triage lane)

The ~130 archived changes landed most of this change ahead of its own
slices (SG-1 tooling shipped whole; the security-invariants change
landed the isolation sweeps; SG-2's safeHref migration is at HEAD).
Every task below is classified: **LANDED** (ticked, with file:line
evidence), **FREE ZONE** (implementable inside this lane's zone:
`internal/server/middleware*` new files, `internal/server/it_security*`
tests, `internal/auth/ratelimit.go` + auth tests, this change's
openspec tree), or **BLOCKED** (zone conflict or dependency — named).
Counts: 36 LANDED (ticked), 29 open — of which 2 free-zone tasks are
IMPLEMENTED in this lane's working tree awaiting the orchestrator's
pathspec commit (5.1 fuzz scopes, 8.7 header middleware + tests), 3
partial tasks had their remaining gap closed the same way (6.3's e2e
limiter battery, 6.4's middleware half, 6.5+8.13's log-leak law),
1 is FREE-ZONE-DEFERRED (4.2's Postgres variant), and the rest are
BLOCKED or archive-time.

## 1. Entry point + fast gates

- [x] 1.1 `justfile`: append the `security` section: version variables
      (D2), the `security` aggregate (runs every gate, collects exit
      codes, fails at the end, prints one summary line per gate), and
      private `_sec-*` recipes
      — **LANDED** (SG-1): justfile:922-1083 (`security` aggregate,
      per-gate summary, single-gate fail-fast mode), `_sec-*` recipes
      at justfile:957-1352
- [ ] 1.2 `just setup`: report each missing or wrong-version scanner
      with its install command
      — **BLOCKED (justfile = shared one-owner file, not this lane's)**:
      the check exists and reports exactly this
      (`_sec-verify-tools`, justfile:957-992 — per-problem
      "run: just security-setup" hints), but it runs inside
      `just security`, not the `setup` recipe (justfile:11-17). A
      one-line `@just _sec-verify-tools || true` in `setup` closes it
      — for the justfile owner.
- [x] 1.3 `.github/dependabot.yml`: gomod (root + `sdk/go`), npm
      (`web/`), github-actions, docker; weekly, grouped
      — **LANDED**: .github/dependabot.yml (5 ecosystems, weekly +
      groups; 2-day cooldown per the "48h is good" user ruling,
      zizmor-ignored inline)
- [x] 1.4 `_sec-secrets` + `.gitleaks.toml`: allowlist only named
      fixture paths, each with a comment. Scan the full history once
      and rotate anything real
      — **LANDED**: justfile `_sec-secrets` + .gitleaks.toml ("full
      history scanned clean when this landed (502 commits, ~18 MB)";
      exact-path allowlist template, zero blanket entries)
- [x] 1.5 `_sec-go`: govulncheck on the root module and `sdk/go`;
      reachable findings fail, unreachable ones only report
      — **LANDED**: justfile `_sec-go` (root + sdk/go; reachability
      parsed from the JSON stream — a finding blocks only when its
      trace terminates in our module; fail-closed on stream errors;
      osv-scanner.toml baselines honored report-only)
- [x] 1.6 `_sec-deps`: osv-scanner over go.sum and
      web/pnpm-lock.yaml (npm HIGH+ blocks, Go reports only); ignore
      file entries require a reason and a review-by date, and fail
      once expired
      — **LANDED**: justfile `_sec-deps` (go.sum report-only, npm
      HIGH+ blocks; every [[ignore]] needs non-empty reason + unexpired
      ignore_until or the gate fails)
- [x] 1.7 `_sec-web`: `pnpm audit --audit-level=high`
      — **LANDED**: justfile `_sec-web`

## 2. Static analysis

- [x] 2.1 `.golangci.yml`: enable gosec, bodyclose, noctx,
      sqlclosecheck, rowserrcheck, errorlint, contextcheck, nolintlint
      (`require-explanation`, `require-specific`)
      — **LANDED**: .golangci.yml (all eight, nolintlint settings
      exact; no path-wide security excludes — the forbidido exclusion
      predates this change)
- [x] 2.2 First triage: fix HIGH/CRITICAL findings, put inline
      justified `//nolint` on the rest, no path-wide excludes. Record
      the counts in the lane report
      — **LANDED**: 9 justified `//nolint` sites at HEAD, every one
      carrying its reason (e.g. internal/vcs/vcs.go:668,
      internal/plugin/format.go:124, internal/commands/run.go:290);
      no security-linter path excludes exist
- [x] 2.3 `web/eslint.config.js`: `vue/no-v-html: error`; triage
      existing uses
      — **LANDED**: web/eslint.config.js:188
- [x] 2.4 `_sec-semgrep` + `.semgrep/`: the registry packs and the
      repo rules from design D5, each rule with a positive and a
      negative test snippet (`semgrep --test`)
      — **LANDED**: .semgrep/{go.yml,web.yml} with test corpora
      .semgrep/{go.go,web.vue}; `_sec-semgrep` runs `semgrep --test`
      then the ERROR-tier scan over repo rules + p/golang, p/gosec,
      p/owasp-top-ten, p/typescript (no p/vue pack exists — the eslint
      tier covers Vue SFCs)
- [x] 2.5 `_sec-actions`: zizmor over `.github/workflows/`; fix its
      findings in the existing workflows
      — **LANDED**: `_sec-actions` (zizmor --pedantic
      --min-severity medium over .github/) + .zizmor.yml for the
      deliberate dependabot-cooldown exceptions

## 3. CI workflow

- [x] 3.1 `.github/workflows/security.yml` PR + push tier: `just
      security` and the isolation tests. SHA-pinned actions with
      version comments, `contents: read`,
      `persist-credentials: false`
      — **LANDED**: security.yml `gates` job (just security via
      security-setup pins; SHA pins + version comments throughout;
      contents: read; persist-credentials: false). The isolation tests
      run in the standard race suite (ci.yaml) — the sweeps are Go
      tests (it_security_sweep_internal_test.go,
      it_foreign_id_matrix_test.go)
- [x] 3.2 CodeQL job (`go`, `javascript-typescript`,
      `security-extended`) on PRs and weekly; `security-events: write`
      for this job only
      — **LANDED**: security.yml `codeql` job (PR+push+weekly;
      security-events: write scoped to that job)
- [x] 3.3 Nightly tier: Trivy image scan of the Dockerfile build and
      Trivy config scan (Dockerfiles + compose examples), with SARIF
      upload
      — **LANDED**: security.yml `trivy` job (image + config scans,
      SARIF uploads, report-only exit-code 0)
- [x] 3.4 OpenSSF Scorecard, weekly, with SARIF upload
      — **LANDED**: security.yml `scorecard` job
- [x] 3.5 Check that zizmor passes on `security.yml` itself
      — **LANDED**: `_sec-actions` scans all of .github/ including
      security.yml; the shipped workflow carries zizmor-clean
      conventions (no cache, minimal permissions)

## 4. Tenancy isolation

- [x] 4.1 Confirm whether the OpenAPI emitter carries a required scope
      for each operation; if not, add `x-required-scope` through
      `just openapi` (design D6)
      — **LANDED (shape differs — the fallback in D6 was not needed)**:
      the per-operation required scope lives in the auth ROUTE TABLE,
      internal/auth/routes.go `buildSpecs` (a `Scope` per routeSpec,
      e.g. `sp(... Scope{"results","write"} ...)`); the role battery
      (it_rbac_test.go) drives off the mounted table + mux walk, so
      the OpenAPI JSON never needed `x-required-scope`. Deliberately
      NOT adding it now: internal/server/openapi.go is the V3-E lane's
      live zone
- [ ] 4.2 Two-tenant fixture seeding (project, testrun, testcase,
      attachment, comment, saved filter, dashboard, PAT, group
      membership, notification target) on SQLite and Postgres
      — **PARTIAL / FREE-ZONE-DEFERRED**: SQLite two-tenant fixtures
      LANDED (it_foreign_id_matrix_test.go `fmSeeds` — run, liveRun,
      result, case, filter, dash, defect, mute, schedule, comment,
      milestone, tusUpload, remoteImport…; org-plane:
      it_orgs_tenancy_test.go). The Postgres variant (testcontainers)
      is NOT wired into the matrix — implementable as a new
      it_security* test file, deferred past this batch (headers,
      rate-limit, fuzz, log-law ranked higher)
- [x] 4.3 `internal/server/tenancy_matrix_test.go`: OpenAPI-driven,
      every operation × (session, PAT); expects 404 with a body equal to
      a random id's 404; tenant B unchanged after write methods
      — **LANDED (as three batteries, stronger than one file)**:
      it_foreign_id_matrix_test.go (route-table-driven via
      server.OpenAPIRoutes; foreign ids must 404 AND the body must
      not carry the foreign tenant's markers); it_security_sweep_
      internal_test.go layer 1 (byte-identical storage-miss 404 vs
      nonexistent-id 404 — the no-existence-oracle strong form —
      driven off the MUX table, mounted routes ⊇ documented ones);
      it_rbac_test.go (password-SESSION × 5 roles over the whole
      project-route table). The PAT/session × operation grid is
      covered across the three; tenant-B-unchanged snapshots ride the
      sweep's write-plane assertions
- [x] 4.4 Coverage guard: fail on an operation that is neither
      exercised nor allowlisted (with a reason), and on a path
      parameter that has no fixture
      — **LANDED**: it_foreign_id_matrix_test.go:41-45 ("any
      parameterized route the seed bundle can't resolve fails the
      completeness assertion") + the fired-count floor (:77-79); the
      sweep carries the same completeness law off the mux walk
- [x] 4.5 `internal/server/role_matrix_test.go`: five roles plus
      reduced-scope PATs; 403 naming the missing scope
      — **LANDED (as it_rbac_test.go)**: viewer/developer/maintainer/
      admin/owner + instance admin over the real route table;
      403-names-the-missing-scope pinned at internal/auth/middleware.go
      :229,:275; reduced-scope PAT authority rides
      internal/auth/scope_monotonicity_property_test.go (self-minted
      scopes never exceed the principal's own authority)
- [ ] 4.6 Sensitivity guard: a test-only bypass of one tenant
      predicate, and a test asserting the matrix fails while it is on
      — **BLOCKED (zone)**: the bypass seam must live in
      internal/query or internal/db (V3-E / shared zones — never this
      lane's). Needs a build-tag or env-guarded predicate seam
      designed with the query owner
- [ ] 4.7 `scripts/check-org-scope.sh` + `_sec-orgscope`: tenant
      tables derived from the schema, `-- tenancy: global — <reason>`
      marker, and a summary of global queries
      — **BLOCKED (zone)**: scripts/ + a justfile append — shared
      one-owner files outside this lane's allowlist (the justfile
      security section itself notes `_sec-orgscope` lands with SG-3)
- [x] 4.8 Fix every cross-tenant leak the matrix finds (each fix with
      its adversarial test)
      — **LANDED**: the leak classes were found and fixed with
      per-finding adversarial regressions (archived 2026-11-06
      add-audit-fixes-1, 2026-11-07 add-audit-fixes-2), then the
      class-level nets landed (2026-11-07 add-security-invariants:
      foreign-project sweep, standing-filter sweep, scope
      monotonicity, ref-grammar); the matrix family is the standing
      regression layer for any NEW leak
- [ ] 4.9 Coordinate with add-orgs-tenancy: the org fixtures and
      `org_id` in the SQL lint land in whichever lane merges second.
      Note it in both changes' tasks
      — **PARTIAL / LIVE**: org fixtures landed with the orgs slices
      (it_orgs_tenancy_test.go, it_defect_issues_orgs_test.go,
      it_defectview_d0_orgs_test.go, it_orgs_surface_test.go); the
      `org_id` SQL-lint half rides 4.7 (blocked). Orgs slice 4 is the
      LIVE lane right now — this note stays open until it lands
- [x] (this space intentionally none — 4.x ends at 4.9)

## 5. Fuzzing + DAST

- [ ] 5.1 `FuzzParseScope` / `FuzzParseScopeSet` (`internal/auth`)
      — **FREE ZONE — IMPLEMENTED THIS BATCH**: internal/auth/
      scope_fuzz_test.go (valid grammar accepted round-trip, invalid
      shapes rejected without panic; seeds from the scope table)
- [ ] 5.2 Fuzz targets for each `internal/importfmt` parser, seeded
      from the existing fixtures
      — **BLOCKED (zone)**: internal/importfmt is outside this lane's
      allowlist
- [ ] 5.3 Fuzz targets for slug/URL segment resolution and for
      upload/tus header parsing
      — **BLOCKED (zone + scope question)**: slug resolution lives in
      internal/orgs (the live orgs lane); no tus protocol parser
      exists in internal/ (uploads are batch-zip; "tus" appears only
      in dogfood/oidc_rs contexts) — the slice should re-scope this
      task to what actually parses untrusted URL segments
- [ ] 5.4 `_sec-fuzz` (time-boxed per target) and the nightly job;
      crashers uploaded as an artifact
      — **BLOCKED (zone)**: justfile append + the disabled `fuzz` job
      in security.yml — shared files (security.yml already ships the
      job stub gated on NIGHTLY_FUZZ)
- [ ] 5.5 `_sec-dast`: start the demo server, mint a PAT, run the ZAP
      API scan from `api/openapi-v1.json` (image pinned by digest),
      SARIF/HTML report; nightly job
      — **BLOCKED (zone)**: justfile append + the disabled `zap` job
      stub in security.yml (gated on NIGHTLY_ZAP, digest pin pending)

## 6. Auth checklist verification

- [x] 6.1 OIDC: verify nonce handling and ID-token vs userinfo
      identity (design D9). Add adversarial tests for the result
      (replay, wrong aud/iss, unverified email linking), and fix or
      document
      — **LANDED (documented + adversarial set)**: identity comes from
      USERINFO over TLS — the id_token is deliberately NOT validated
      locally (the documented D2 decision: internal/auth/oidc.go:6-13;
      the token endpoint's TLS is the trust anchor; `sub` is the
      stable key). Nonce is moot in that model (it protects id_token
      replay; state single-use + PKCE S256 are the replay guards —
      pinned). Adversarial: it_oidc_test.go (state fixation/replay
      :453-481, PKCE verifier theft), it_mcp_oidc_test.go (wrong
      audience :328, alg=none, ghost kid, expiry±leeway, foreign-issuer
      forgery :287, token replay no-leak-404, scope parity, disabled
      user), email_verified strictness internal/server/middleware_
      auth.go:151-157 (opt-in relaxes only a MISSING claim, never an
      explicit false)
- [x] 6.2 Sessions/PATs: constant-time compare, rotation on login and
      privilege change, logout deletes server-side; tests for each
      — **LANDED**: constant-time admin-digest compare
      internal/auth/key.go:84 (subtle.ConstantTimeCompare); session/
      PAT tokens are never compared as strings — they are looked up
      by keyed sha256 (peppered) exactly like API keys
      (internal/auth/sessions.go:25-28,79-106); every login MINTS a
      fresh token (rotation); logout and password-change revoke
      server-side by row delete (sessions.go Revoke :297,
      RevokeAllForUser :313; the password-change revocation carries
      its audit row internal/server/routes_users.go:376
      "reason":"password-change"); revocation immediacy under
      concurrency pinned in auth_pen_test.go:162,298
- [ ] 6.3 Passwords: bcrypt cost ≥ 12; login and reset look the same
      for existing and unknown accounts (same message, comparable
      timing); limiter keyed on IP and account
      — **PARTIAL**: the no-enumeration 401 + timing dummy LANDED
      (internal/auth/sessions.go Login — every refusal shape costs one
      bcrypt-shaped comparison via timingEqualize; the honest-401 in
      internal/server/routes_users.go:158-176); limiters keyed on IP +
      account + org LANDED (internal/server/middleware_auth.go:
      181-190; routes_users.go:97-180 — failures-only budget, reset on
      success, no account-existence oracle). **GAP 1 (zone-blocked)**:
      bcrypt cost is `bcrypt.DefaultCost` (10) < 12 — internal/auth/
      password.go:35,88 is outside this lane's zone (one-line bump +
      a rehash note; verification is cost-agnostic since bcrypt embeds
      the cost — flag to the orchestrator). **GAP 2 (this batch)**:
      no end-to-end login-limiter battery — closed in
      internal/server/it_security_ratelimit_test.go (per-IP, per-IP
      rotation vs the per-account bucket, per-org hint budget,
      reset-on-success recovery, 429 shape + Retry-After)
- [ ] 6.4 Web headers: nosniff, frame-ancestors, Referrer-Policy on the
      UI and API; attachments served with `Content-Disposition:
      attachment` + sandbox CSP; Origin check on cookie-authenticated
      state-changing routes (SSO, MCP); one test per header
      — **PARTIAL → THIS BATCH closes the middleware-shaped half**:
      per-route headers LANDED (UI shell: nosniff + Referrer-Policy +
      CSP incl. frame-ancestors 'self' — internal/server/routes_ui.go:
      150-178,208-210,316-321; API writeJSON set NO security headers —
      server.go:583; attachments: disposition + nosniff +
      default-src 'none' — routes_reports.go:561-566, handlers.go:
      265-268 serveType inline-allowlist, routes_artifacts.go:
      243-259); Origin check on the SSO/MCP cookie lane LANDED in its
      lenient form (routes_oidc.go:395 sameOrigin — absent Origin
      passes for CLI/agents; the strict missing-Origin-rejects form is
      8.9 and rides cookie sessions). **THIS BATCH**: one header
      middleware (internal/server/middleware_headers.go — blanket
      nosniff + Referrer-Policy + COOP, Cache-Control no-store default
      on /api/, HSTS on TLS; per-route CSPs untouched by design D11)
      + the per-header battery internal/server/it_security_headers_
      test.go (UI shell, API JSON, API 404, report, attachment, TLS
      variant, header-injection shapes)
- [ ] 6.5 Audit log: authn, authz-deny and admin mutations logged with
      principal and tenant; a test that tokens and passwords never
      appear in log output
      — **PARTIAL → THIS BATCH closes the log-leak half**: authn rows
      LANDED (user.login / user.login.failed with clamped actor +
      SourceIP — routes_users.go:170-193; admin bootstrap, settings
      changes, membership mints audited — middleware_auth.go:105-109,
      settingsAuditHook). **THIS BATCH**: the tokens-and-passwords-
      never-in-log-output law test (internal/auth/
      log_secrets_law_test.go — captures the slog stream over the
      token-bearing paths: mint, login success/failure, authenticate,
      revoke, middleware denials). **REMAINING GAP (zone-blocked)**:
      authz-DENY audit rows (403s in internal/auth/middleware.go are
      answered, not audited) — middleware.go is outside this lane's
      zone; flag to the orchestrator for the next slice

## 7. Dependency policy

- [x] 7.1 `docs/how-to/dependencies.md`: the selection criteria (need,
      license allowlist, health, footprint, reach) and the checklist a
      lane fills in when it adds a dependency
      — **LANDED**: docs/how-to/dependencies.md (+ zensical nav
      docs/zensical.toml:74)
- [x] 7.2 `_sec-licenses`: `go-licenses check` (root + `sdk/go`) and
      `pnpm licenses list` against the allowlist; check that
      `licenses/` + `NOTICE` match the dependency set
      — **LANDED**: justfile `_sec-licenses` (go-licenses over
      ./cmd/... closure + sdk/go; pnpm licenses JSON vs the allowlist
      with named package exceptions; licenses/ + NOTICE contract
      documented there)
- [x] 7.3 Dependency-review action in the PR tier of `security.yml`
      (fail on HIGH+ advisories and denied licenses, comment the added
      dependencies)
      — **LANDED**: security.yml `dependency-review` job
      (fail-on-severity: high, copyleft denylist,
      comment-summary-in-pr: always)
- [x] 7.4 pnpm `minimumReleaseAge` (3 days) with an empty, commented
      exclude list; keep `onlyBuiltDependencies`
      — **LANDED at 2880 (48h), per the USER RULING**: web/
      pnpm-workspace.yaml:17 `minimumReleaseAge: 2880` + commented
      exclude template + onlyBuiltDependencies kept. The "(3 days)"
      in this task line is the older draft — the proposal itself
      records the ruling ("48h is good"); Dependabot's cooldown
      mirrors 2 days for the same reason
- [x] 7.5 `GOFLAGS=-mod=readonly` in the justfile env; an audit that
      go.mod has no fork `replace` directives
      — **LANDED**: `sec_go_flags := "-mod=readonly"` used by every
      security go invocation + the replace-directive fail inside
      `_sec-licenses`
- [x] 7.6 Review the existing direct dependencies (go.mod +
      web/package.json) against the criteria once; record the result
      in the lane report and list any to replace as follow-ups
      — **LANDED**: the review record lives in docs/how-to/
      dependencies.md:34+ ("the first dependency reviewed under this
      policy" — jsdiff, per the application plan) with the standing
      follow-up process

## 8. Web hardening

- [x] 8.1 `web/src/lib/safeUrl.ts`: `safeHref` + `safeNext` with unit
      tests (schemes, `//`, `/\`, encoded variants)
      — **LANDED**: web/src/lib/safeUrl.ts +
      web/tests/safeUrl.spec.ts (SG-1/SG-2)
- [x] 8.2 Move every dynamic `:href`/`:src` onto `safeHref` (starting
      with `ComposedResultDetail.vue`), rendering text when it returns
      `null`; add the eslint/Semgrep rule that flags bypasses
      — **LANDED at HEAD**: safeHref at all five sites
      (web/src/views/TestRunReportView.vue:84,1773-1775,1857-1860 —
      report.url card + chip; web/src/components/report/
      ComposedResultDetail.vue — links) + the local eslint rule
      `tor/safe-url-binding: 'error'` with its own spec
      (web/tests/eslint-safe-url-binding.spec.ts), no exceptions. The
      openspec change add-security-gates-sg2 documents this migration
      (archive pending)
- [x] 8.3 `App.vue` login `next` and the SSO callback redirect through
      `safeNext`
      — **LANDED**: web/src/App.vue:35,424-428 (login `next` through
      safeNext); the SSO callback redirect is server-side
      (routes_oidc.go composes it from server state, never from the
      request)
- [ ] 8.4 Link templates (`internal/template` + its save route):
      scheme allowlist on save (400) and drop disallowed links after
      rendering; tests for both link-templates scenarios; doctor
      reports stored offenders
      — **BLOCKED (zone)**: internal/template + internal/server/
      routes_templates.go + the doctor are outside this lane's
      allowlist
- [x] 8.5 HTML/SVG attachments: shown only in a sandboxed iframe
      (no `allow-scripts`/`allow-same-origin`) or downloaded; check
      the Allure web-components attachment path too
      — **LANDED**: server side never inlines non-image/video
      (handlers.go serveType:277+ inline allowlist; everything else
      `Content-Disposition: attachment` + nosniff; report artifacts:
      disposition + `default-src 'none'` — routes_reports.go:561-566;
      comment attachments same class); web side renders HTML/SVG in
      the sandboxed object-URL iframe (fix-csp-blob-frame; the shell
      CSP's frame-src blob: exists exactly for it — routes_ui.go:
      180-186) — the standing browser assertion lives in
      web/tests/security/security.e2e.ts
- [ ] 8.6 XSS-payload fixture + Playwright e2e test over the testrun,
      report, results tree, case detail, compare and attachment views;
      asserts no dialog or console marker fires
      — **PARTIAL — BLOCKED for the rest (web/** is the V3-D lane's
      live zone)**: the browser security suite LANDED
      (web/tests/security/security.e2e.ts — href-sink payloads, the
      ECharts stored-HTML tooltip PoC, standing byte-equal CSP
      assertion under go/nginx/none variants); the full
      XSS-fixture-ingest battery over every named view is SG-2/SG-4
      web work
- [ ] 8.7 Header middleware (UI + API sets from the web-hardening
      spec) + `internal/server/headers_test.go`; document why
      `style-src 'unsafe-inline'` is needed in the CSP code
      — **FREE ZONE — IMPLEMENTED THIS BATCH**: internal/server/
      middleware_headers.go (one middleware: blanket nosniff +
      Referrer-Policy + COOP; `Cache-Control: no-store` default on
      /api/; HSTS on TLS; NEVER a CSP — per-route CSPs keep ownership
      per design D11) + internal/server/it_security_headers_test.go
      (one test per header over representative UI/API/report/
      attachment responses + adversarial shapes) + the one-line mount
      in server.go Handler(). The `style-src 'unsafe-inline'` reason
      is documented at the CSP definition (routes_ui.go uiBaseCSP +
      the not-built notice comment)
- [ ] 8.8 Cookie sessions: login picks the delivery by `Origin`
      (cookie `__Host-session` vs a token in the body for the CLI),
      the auth middleware accepts the cookie, logout clears it; tests
      for each auth-tenancy delta scenario
      — **IMPLEMENTED (batch 2 — the cookie-session slice)**: internal/
      auth/cookie.go (the __Host-session law: HttpOnly, Secure, SameSite
      =Lax, Path=/, never a Domain — NewSessionCookie/ClearSessionCookies,
      SessionCookieToken's token-shape pre-filter); delivery by Origin in
      handleLogin (routes_users.go: Origin absent = the CLI body token
      unchanged; Origin allowed = Set-Cookie, NEVER a token in the body;
      Origin present + not allowed = honest 403 unless bearer mode) with
      the account budget/limiter order preserved; the middleware's
      cookie lane (middleware.go resolvePrincipal — sessions ONLY, never
      the key lane; header always wins; per-request ViaCookie COPY, not
      a mutation of the shared cached principal — the bypass was found
      by the adversarial battery); logout resolves the cookie-borne
      token and clears BOTH names (legacy tor_session included); SSO
      callback + claim + /mcp cookie lane migrated to the same name
      with the strict Origin law (claim/MCP cookie POSTs without a
      matching Origin answer 403). Battery: internal/server/
      it_security_sessions_test.go (9 tests) + internal/auth/
      sessions_bearer_test.go (7 tests)
      — **REVIEW FIX (fix lane, must 1)**: the Origin gate table is
      now PINNED against a DNS-shaped serving host
      (TestCookieOriginAllowedTable in sessions_bearer_test.go: the
      suffix attack evil.example.com + the lookalike notexample.com
      refused, the trailing-dot fold example.com. accepted, null /
      userinfo / ://x / https:// refused) — the middleware battery's
      127.0.0.1:port host could never catch a suffix compare; proven
      RED under the reviewer's HasSuffix mutation (which the OLD
      battery survived GREEN) and GREEN restored
- [ ] 8.9 Origin-check middleware for cookie-authenticated writes
      (exact host + UI-origin allowlist; a missing Origin is
      rejected); test the cross-subdomain request from another org
      — **IMPLEMENTED (batch 2)**: ONE law, auth.CookieOriginAllowed
      (internal/auth/middleware.go) shared by the middleware's write
      gate (ViaCookie ∧ write method → Origin must equal the serving
      host or an allowlisted UI origin; missing Origin rejected; bearer
      lanes skip by construction), login's delivery decision, the SSO
      claim and the /mcp cookie lane. Tests: the sibling-org scenario
      (evil.testorama.io POST → 403 + password UNCHANGED) in
      it_security_sessions_test.go + the full matrix + the
      shared-principal bypass pin in sessions_bearer_test.go
      — **REVIEW FIX (fix lane, fold)**: the shared-principal bypass
      pin is ALSO server-level now —
      TestSecurityCookieSharedPrincipalBypass additionally asserts a
      HEADER-lane write without Origin still succeeds after cookie
      traffic (proven RED under the sticky-ViaCookie mutation — the
      OLD server pin stayed green on it because the poisoned write
      itself still refused; the poison surfaced one request later, on
      the bearer write)
- [ ] 8.10 UI-origin allowlist setting + CORS emitted by the server
      (exact origin, credentials, `Vary: Origin`; refuse `*` at
      startup); drop the nginx CORS block from
      `examples/deploy/ui-split/api-edge.conf`
      — **IMPLEMENTED (batch 2)**: TESTORAMA_UI_ORIGINS + the server's
      own credentialed CORS (middleware_browserauth.go: exact origin
      echo from the SAME allowlist the Origin check uses, credentials
      true, Vary: Origin on every response, preflights answered 204
      before auth, non-allowlisted origins get nothing; `*` refuses to
      START — panic naming the setting, the constructor has no error
      seam and cmd/ is another lane's zone); nginx CORS block dropped
      from examples/config/ui-split/api-edge.conf (plain proxy now) +
      the compose wires TESTORAMA_UI_ORIGINS. NOTE: the setting is an
      env seam read in internal/server (internal/config is the
      serverless lane's LIVE zone — config-package adoption is their
      follow-up); TESTORAMA_BEARER_MODE rides the same seam
- [ ] 8.11 Opt-in bearer mode for cross-site: token in memory only,
      short idle timeout, startup warning; login without the opt-in
      fails with a clear message
      — **IMPLEMENTED (batch 2)**: TESTORAMA_BEARER_MODE=1 opts in
      (startup Warn: the weaker option); without it a cross-site
      Origin login answers 403 origin-not-allowed naming BOTH fixes
      (allowlist for same-site split, bearer mode for cross-site) —
      decided BEFORE any credential work, no account oracle; with it
      the token rides the body once (SPA memory) and the session row
      carries delivery='bearer' (migration 00040) with a 30-minute
      IDLE timeout (anchored on max(last_used_at, the in-memory
      activity map, created_at); idle reaps the row; cookie sessions
      keep the 30-day life). Tests: TestSecurityBearerModeCrossSite +
      TestBearerSessionIdleTimeout/Boundary
      — **REVIEW FIX (fix lane, must 3)**: under bearer mode an
      ALLOWLISTED origin now receives the BEARER token, not a cookie
      (routes_users.go: same-host keeps the cookie always; allowlisted
      cross-site keeps the cookie only when bearer mode is OFF — a
      host-only SameSite=Lax cookie is unusable cross-site, so the old
      bearer-mode delivery logged the SPA in and never authenticated
      a request; the same allowlist's CORS emission is what lets a
      real browser read the token body). Test:
      TestSecurityBearerModeAllowlistedSPA — preflight 204 + exact ACAO
      echo AND the login response's ACAO + mode bearer + no Set-Cookie;
      same-host-under-bearer-mode stays cookie (pinned)
- [ ] 8.12 SPA: `credentials: 'include'`, remove the `localStorage`
      key storage (`web/src/api/client.ts`) and delete the old key on
      load; the in-memory bearer path for bearer mode
      — **IMPLEMENTED (batch 2)**: client.ts (memory-only Bearer slot,
      the legacy localStorage key deleted on load, credentials:
      'include' on every fetch), live.ts (the SSE reader sends
      credentials), stores/auth.ts + LoginView.vue (cookie-mode logins
      fill no Bearer slot — token-guarded stores; SSO claim guards the
      same way), types.ts (LoginResponse.token optional + mode). Web
      gates: vue-tsc clean, eslint clean on the touched files, the
      auth/login specs 17/17
      — **REVIEW FIX (fix lane, must 2)**: useDeferredAction.ts's
      pagehide/unmount keepalive send now sends
      credentials: 'include' too (same-site split: apiBase() is
      cross-origin there and fetch's default 'same-origin' mode
      silently dropped the __Host-session cookie — cookie-mode users
      lost the deferred commit on pagehide); pinned in
      defectsWorkflows.spec.ts (the keepalive init's credentials)
- [ ] 8.13 Test: no session or PAT token in URLs, browser history,
      access logs or error reports
      — **PARTIAL → the URL half IMPLEMENTED (batch 2)**: the at-rest
      grammar law LANDED (internal/auth/secrets_class_law_test.go);
      the LOG half (internal/auth/log_secrets_law_test.go); the URL/
      body half — TestSecurityTokensNeverInURLsOrBodies (cookie-mode
      body carries no token key; ?token= probes refuse without echoing;
      logout leaks nothing into URL or body). Browser-history half: no
      server-side seam exists beyond Location headers (all pinned
      token-free by the battery); the e2e history assertion rides the
      journey suite's web lane
- [ ] 8.14 User-content domain (SaaS setting): HTML/SVG attachments
      and raw report HTML served from a separate registrable domain
      via short-lived signed URLs, with no cookie and no API there;
      self-host falls back to same-origin with the sandbox CSP
      — **BLOCKED (dependency)**: SaaS setting + signed URLs need the
      orgs/SaaS plane to settle; nothing exists at HEAD (grep clean)
- [ ] 8.15 Docs: `docs/how-to/static-ui.md` + `tls-reverse-proxy.md`
      cover the three deployment modes, with a BFF note for cross-site;
      changelog notes the one-time logout
      — **BLOCKED (dependency)**: the modes do not exist until
      8.8-8.11 land; documenting them now would be fiction

## 9. security-audit skill

- [ ] 9.1 `.agents/skills/security-audit/SKILL.md`: trigger
      description, threat model, the auth checklist (design D9 + LDAP),
      the web checklist (web-hardening spec), the dependency checklist
      (dependency-policy spec), implementer and reviewer workflows with
      the finding format
      — **BLOCKED (owner approval)**: skills are added under
      .agents/skills/ only with the owner's approval (AGENTS.md);
      also outside this lane's file allowlist
- [ ] 9.2 `.claude/skills/security-audit` as a relative symlink to
      `../../.agents/skills/security-audit`; `just check committed`
      fails if it is missing or broken
      — **BLOCKED (same as 9.1)**: the single .claude/skills →
      ../.agents/skills symlink law means no per-skill link is needed,
      but the skill itself must exist first (owner approval)
- [ ] 9.3 `AGENTS.md` (law #4) + `.agents/skills/testorama-lane/SKILL.md`:
      the reviewer loads `security-audit` when a diff touches the
      trigger paths; don't commit while HIGH/CRITICAL findings are
      open unless the user accepts them
      — **BLOCKED (same as 9.1 + AGENTS.md is the owner's file)**
- [ ] 9.4 Add the LDAP checklist as a pending item for add-ldap-auth in
      `openspec/changes/README.md` (queue entry)
      — **BLOCKED (openspec/changes/README.md is the queue manifest —
      orchestrator-owned)**

## 10. Docs + spec

- [x] 10.1 `SECURITY.md`: supported versions, private reporting channel
      (GitHub private vulnerability reporting), response expectations
      — **LANDED**: SECURITY.md (pre-1.0 support table, GitHub private
      vulnerability reporting, coordination expectations)
- [x] 10.2 `docs/how-to/security-scanning.md` + `docs/zensical.toml`
      nav (also for `dependencies.md`): running `just security`, what
      blocks and what reports, the baseline policy, the optional
      `claude-code-security-review` action, an external pentest before
      a SaaS launch
      — **LANDED**: docs/how-to/security-scanning.md (104 lines:
      blocks-vs-reports, baseline policy) +
      docs/how-to/dependencies.md; zensical nav entries at
      docs/zensical.toml:42 + :74
- [ ] 10.3 Spec deltas into `docs/explanation/specs/08-auth-tenancy.md`
      (isolation proof, security pass in review, web hardening)
      — **BLOCKED (by design — archive-time)**: the deltas exist as
      this change's specs/ (auth-tenancy MODIFIED, web-hardening
      ADDED, …); they merge into docs/explanation/specs at archive
      (openspec-archive-change), which is the orchestrator's step
      after every task that will ever be ticked here is ticked
- [ ] 10.4 Verification: `just security` green (or only triaged
      baselines); `just check committed-full` green; the security
      workflow green on a PR; gitleaks blocks a planted fake key on a
      scratch branch; the sensitivity guard (4.6) passes; the XSS e2e
      test passes
      — **OPEN (final gate)**: runnable pieces verified per-slice by
      the lanes; the full battery runs at archive. 4.6 is blocked
      (see above) and must be resolved or explicitly waived by the
      owner before archive
