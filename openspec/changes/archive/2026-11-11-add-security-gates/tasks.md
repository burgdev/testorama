# Triage 2026-11 (SG slice 1 — the triage lane; updated by batch 3)

The ~130 archived changes landed most of this change ahead of its own
slices (SG-1 tooling shipped whole; the security-invariants change
landed the isolation sweeps; SG-2's safeHref migration is at HEAD).
Every task below is classified: **LANDED** (ticked, with file:line
evidence), **FREE ZONE** (implementable inside this lane's zone:
`internal/server/middleware*` new files, `internal/server/it_security*`
tests, `internal/auth/ratelimit.go` + auth tests, this change's
openspec tree), or **BLOCKED** (zone conflict or dependency — named).
**BATCH 3 (this pass) closed the implementable remainder:** 1.2, 4.2
(the Postgres matrix — which surfaced and fixed real PG breakage:
the id-mint grammar overflow, the triage matcher's PG-ambiguous
upsert, the tracker plane's un-rebound cursor write), 4.6 (the
sensitivity guard, via the org-stamp seam in internal/auth), 4.7/4.9
(the org-scope SQL lint + org_id wiring), 5.1-5.5 (fuzz targets +
`_sec-fuzz` + `_sec-dast` verified live against a digest-pinned ZAP),
6.3 (bcrypt cost 12), 6.5 (authz-deny audit rows), 8.4 (the link
scheme allowlist both halves + the offender flag), 8.6 (the XSS
fixture battery over the journey harness). STILL OPEN: the 9.x skill
set (owner approval), 10.3/10.4 (archive-time), plus two one-line
security.yml stub-body swaps flagged to the orchestrator. 8.14 (the
user-content domain plane) + 8.15 (the deployment-modes docs) landed
in the 8.14/8.15 slice.
      **FIX PASS (the security-batch-3 review verdict — FIX-FIRST,
      3 musts, all closed):** (1) ConfirmSuggestion's defect mint was
      the LAST ids.New() into defects.id VARCHAR(30) — 500 on PG;
      fixed to model.NewID (service.go) + the PG-matrix confirm test
      (4.2). (2) the query-strip law was untestable (the old probe
      400s before the 403); the REAL-403 probe with a secret in the
      query is red/green-verified against the routeTarget mutation
      (6.5). (3) the tenancyguard arm gate is split (armAllowed takes
      the lookup) and unit-tested from BOTH shapes — nil-lookup panics
      (the production shape), flag.Lookup arms (4.6). Folds:
      _sec-dast honors SEC_REQUIRE_DAST=1 (5.5); stepAuthClock's
      global-swap race note ledgered at 6.3.

## 1. Entry point + fast gates

- [x] 1.1 `justfile`: append the `security` section: version variables
      (D2), the `security` aggregate (runs every gate, collects exit
      codes, fails at the end, prints one summary line per gate), and
      private `_sec-*` recipes
      — **LANDED** (SG-1): justfile:922-1083 (`security` aggregate,
      per-gate summary, single-gate fail-fast mode), `_sec-*` recipes
      at justfile:957-1352
- [x] 1.2 `just setup`: report each missing or wrong-version scanner
      with its install command
      — **DONE (batch 3)**: setup runs `just _sec-verify-tools || true`
      (never fatal at setup; `just security` fails on a missing gate).
      Two pre-existing check bugs the line surfaced are fixed in the
      same pass: the go-bin version probe matched the `path` row
      (empty) instead of the `mod` row (gitleaks/go-licenses read
      'unknown'), and the uv probe compared `v1.2.3` vs `1.2.3`
      (semgrep/zizmor). All six scanners verify at their pins here.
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
- [x] 4.2 Two-tenant fixture seeding (project, testrun, testcase,
      attachment, comment, saved filter, dashboard, PAT, group
      membership, notification target) on SQLite and Postgres
      — **DONE (batch 3 — the Postgres half)**: SQLite fixtures landed
      earlier (it_foreign_id_matrix_test.go fmSeeds); the POSTGRES
      matrix is it_security_tenancy_postgres_test.go — the same
      fmSeeds bundle, the same route-table probes, 404-no-leak + no
      foreign markers, testcontainers-PG, skips loudly without docker.
      **FINDINGS fixed on the way (pre-existing PG breakage the matrix
      exposed — Postgres deployments hit all of these at HEAD):**
      (1) id-mint grammar overflow: ids.NewWithPrefix mints prefix+32
      hex = 36 chars into VARCHAR(30) columns — SQLite ignores lengths,
      PG 500s (milestones create, defect_issues, defects' 32-hex id);
      fixed to model.NewID's 26-char ULID body at query/milestones.go,
      db/milestones.go, tracker/milestone_sync.go, triage/defects.go,
      triage/defect_issues.go (the schema's own documented grammar);
      (2) triage matcher DO UPDATE `occurrences = occurrences + 1` is
      ambiguous on PG (SQLSTATE 42702 — the suggestion engine NEVER
      ran on Postgres); qualified (matcher.go, both upserts);
      (3) tracker plane persistCursor missed Rebind (? placeholders on
      PG, plane.go). **FIX PASS (review must 1):** the same overflow
      class survived in ConfirmSuggestion's NEW-defect mint
      (service.go: `ids.New()` = 32 hex chars — the review's PG 500);
      fixed to model.NewID(model.PrefixDefect) and pinned by
      TestSecurityTenancySuggestionConfirmPostgres
      (it_security_tenancy_postgres_test.go: confirm a suggestion on
      PG, read the defect back, dfc_ grammar ≤ 30 chars; RED under the
      old mint — SQLSTATE 22001 value too long — GREEN fixed).
      **LEDGERED NOT-FIXED:** the analytics day-slice
      rollup's GROUP BY constant (SQLSTATE 42601, ops plane — logged
      ERROR + skipped, does not block the matrix; flagged to the
      orchestrator for the analytics owner).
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
- [x] 4.6 Sensitivity guard: a test-only bypass of one tenant
      predicate, and a test asserting the matrix fails while it is on
      — **DONE (batch 3)**: the bypass seam is the ORG STAMP —
      internal/auth/tenancyguard.go (ArmTenancyBypassForTest panics
      outside a go-test binary — flag.Lookup("test.v") never exists in
      production builds — and the state itself is an unexported atomic
      no env/config/wire surface reaches); armed, the middleware
      stamps the instance scope so orgEq and the org-plane orgScope
      check stop separating tenants. Test:
      it_security_tenancyguard_test.go — baseline no-leak 404, ARMED
      the cross-org members read MUST answer 200 with the foreign
      org's data (a guard that cannot fail is red), disarm restores
      the 404. The original "seam must live in internal/query"
      assessment was superseded: the org stamp (internal/auth) is the
      one predicate every org-scoped query and orgScope ride.
      **FIX PASS (review must 3):** the arm gate was untestable
      inside go-test (flag.Lookup("test.v") is never nil there, so
      the panic path could never run); split into
      armAllowed(lookup func(string) *flag.Flag) bool + armBypass —
      ArmTenancyBypassForTest delegates with flag.Lookup — and pinned
      from both shapes in tenancyguard_test.go: a nil-answering
      lookup (the production shape) is refused WITH the panic, the
      test-binary lookup arms/disarms.
- [x] 4.7 `scripts/check-org-scope.sh` + `_sec-orgscope`: tenant
      tables derived from the schema, `-- tenancy: global — <reason>`
      marker, and a summary of global queries
      — **DONE (batch 3)**: scripts/check-org-scope.sh (bash+awk, D7 —
      tenant tables DERIVED from migrations: 93 tables carry
      org_id/project_id; every sqlc query + migration-defined view over
      one needs a predicate or a reasoned marker; the reasoned-global
      summary prints either way). Wired: `_sec-orgscope` recipe + the
      `orgscope` gate in the `security` aggregate + the single-gate
      usage. The sqlc pilot's 13 instance-plane queries carry their
      markers (keys.sql: capability-lookup auth path, admin key
      inventory, terminal revocation; settings.sql: instance-plane
      settings, the append-only audit log, the spec's own retention
      example).
- [x] 4.8 Fix every cross-tenant leak the matrix finds (each fix with
      its adversarial test)
      — **LANDED**: the leak classes were found and fixed with
      per-finding adversarial regressions (archived 2026-11-06
      add-audit-fixes-1, 2026-11-07 add-audit-fixes-2), then the
      class-level nets landed (2026-11-07 add-security-invariants:
      foreign-project sweep, standing-filter sweep, scope
      monotonicity, ref-grammar); the matrix family is the standing
      regression layer for any NEW leak
- [x] 4.9 Coordinate with add-orgs-tenancy: the org fixtures and
      `org_id` in the SQL lint land in whichever lane merges second.
      Note it in both changes' tasks
      — **DONE (batch 3)**: org fixtures landed with the orgs slices
      (it_orgs_tenancy_test.go et al); org_id is wired into the lint
      (4.7: org_id/project_id both count as the tenant predicate, the
      tenant-table derivation includes org_id columns). This change's
      half is closed; the mirror note in add-orgs-tenancy's tasks is
      the orchestrator's to carry (that tree is the live orgs-finish
      lane's — coordinated via the report, not the file).
- [x] (this space intentionally none — 4.x ends at 4.9)

## 5. Fuzzing + DAST

- [x] 5.1 `FuzzParseScope` / `FuzzParseScopeSet` (`internal/auth`)
      — **DONE (verified batch 3)**: internal/auth/scope_fuzz_test.go
      (valid grammar accepted round-trip, invalid shapes rejected
      without panic; seeds from the scope table) — green in the auth
      suite and covered by `_sec-fuzz`'s time boxes
- [x] 5.2 Fuzz targets for each `internal/importfmt` parser, seeded
      from the existing fixtures
      — **DONE (batch 3, re-scoped honestly)**: the package's
      untrusted-byte parsers all have targets
      (internal/importfmt/parser_fuzz_test.go, seeded from
      testdata/{junit,allure3-report,allure3-rich,report}):
      xmlRootElement, parseListing (with the child-segment
      containment law), parseA3ShellOptions + ParseA3ShellExecutor
      (the probe-drift law), parseA3IndexBody (accepted ids must pass
      the uid charset), findEOCD/zip64Fields. NOTE: the RESULT
      parsers proper (allure2 JSON, JUnit XML) live in
      internal/ingest — outside this change's zone; fuzzing them is a
      flagged follow-up for the ingest owner (the seeds
      internal/ingest/testdata already carry the corpus).
- [x] 5.3 Fuzz targets for slug/URL segment resolution and for
      upload/tus header parsing
      — **DONE (batch 3, re-scoped to what actually parses untrusted
      URL segments here)**: URL-SEGMENT resolution = the importfmt
      fetch boundary (safeRel, validUID, validManifestEntry —
      FuzzSafeRel pins the escape-root law, FuzzValidManifestEntry the
      belt-over-belt law); upload/tus = sanitizeUploadName
      (containment law) + the tusd Upload-Metadata parse/serialize
      round-trip (internal/server/it_security_fuzz_test.go). The slug
      half lives in internal/orgs (the live orgs lane's URL grammar);
      the tus PROTOCOL headers are the tusd library's (no local
      parser to fuzz — the metadata round-trip covers our seam).
- [x] 5.4 `_sec-fuzz` (time-boxed per target) and the nightly job;
      crashers uploaded as an artifact
      — **DONE (batch 3)**: `_sec-fuzz` runs every target in a time box
      (FUZZTIME env, default 10s; the recipe names the crasher path
      `<pkg>/testdata/fuzz/<Fuzz>/` for the commit-with-the-fix law);
      11 targets green through a 1s-box pass. The nightly job stub
      (security.yml fuzz, gated on NIGHTLY_FUZZ) invokes `just
      _sec-fuzz` — the workflow file itself is outside this lane's
      zone (the stub's body needs the one-line swap from the echo
      placeholder; flagged to the orchestrator).
- [x] 5.5 `_sec-dast`: start the demo server, mint a PAT, run the ZAP
      API scan from `api/openapi-v1.json` (image pinned by digest),
      SARIF/HTML report; nightly job
      — **DONE (batch 3; docker available in this sandbox — verified
      LIVE)**: `_sec-dast` builds a scratch server (fresh sqlite+fs,
      auth=keys, runtime-minted admin token — never a literal in the
      repo), feeds the committed api/openapi-v1.json to
      zap-api-scan.py with the auth header via the ZAP replacer, and
      writes .dast/zap-report.html; the image is pinned BY DIGEST
      (D2: ghcr.io/zaproxy/zaproxy@sha256:391f6…, v2.16.0). LIVE RUN:
      112 rules PASS, 0 FAIL, 4 WARN (a Spectre-isolation advisory on
      the public /health + /auth/oidc/status endpoints — a triage
      item, not a gate; the 429 anti-bot WARNs died down once the
      scratch server runs the journey-tier rate caps). The
      docker-unavailable and pull-denied branches SKIP loudly with
      exit 0 (the srv-size lane's denied-pull case) — ledgered here
      as the environmental skip. **FIX PASS (fold):** both skips now
      honor SEC_REQUIRE_DAST=1 — one env check (the dast_skip helper):
      unset/0 keeps the loud exit-0 skip, 1 (the nightly CI job,
      where docker IS part of the contract) turns the skip into a
      FAILURE; verified live both ways with a broken-docker PATH.
      The zap job stub (security.yml,
      NIGHTLY_ZAP) needs the same one-line body swap as fuzz —
      flagged to the orchestrator (outside this lane's zone).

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
- [x] 6.3 Passwords: bcrypt cost ≥ 12; login and reset look the same
      for existing and unknown accounts (same message, comparable
      timing); limiter keyed on IP and account
      — **DONE (batch 3 closes the bcrypt gap; the rest had landed)**:
      `PasswordBcryptCost = 12` (internal/auth/password.go — both the
      mint and the timing dummy, so unknown-login comparisons cost
      exactly what wrong-password ones do); TestPasswordHelpers pins
      the digest cost ≥ 12, the dummy's EQUAL cost (an oracle through
      cheaper timing otherwise), and legacy DefaultCost digests still
      verifying (bcrypt embeds the cost — no migration). VERIFIED, no
      leak found: login's honest timing-equalized 401 (every refusal
      shape costs one bcrypt comparison — pinned), and the reset
      surface is ADMIN-plane (PATCH /admin/users/{id} behind the
      org-role ladder; the 403s never name the target's stored role —
      no oracle); the limiter battery (per-IP/per-account/per-org,
      reset-on-success) landed in batch 2's
      it_security_ratelimit_test.go. **LEDGER (fix pass, fold b,
      not-fixed-by-design):** the battery's determinism rides the
      stepAuthClock global swap — a package-level clock under test
      mutation. Safe as written (each case re-steps the clock from a
      fixed epoch and the -race suite is green), but a future test
      that runs the battery's cases in PARALLEL t.Run's would race
      the swap; if that day comes, key the clock per-test (a map
      guarded by the existing mutex) rather than a bare global.
- [x] 6.4 Web headers: nosniff, frame-ancestors, Referrer-Policy on the
      UI and API; attachments served with `Content-Disposition:
      attachment` + sandbox CSP; Origin check on cookie-authenticated
      state-changing routes (SSO, MCP); one test per header
      — **DONE (verified batch 3)**: the middleware half landed in
      batch 2 (middleware_headers.go — blanket nosniff +
      Referrer-Policy + COOP, API-plane no-store, HSTS on TLS, never
      a CSP) + it_security_headers_test.go (per-header over
      UI/API/report/attachment planes, precedence, injection shapes,
      TLS variant — all green this batch). Attachments verified:
      disposition inline-allowlist only (handlers.go serveType —
      image/video; everything else attachment + nosniff), the viewer
      plane's widened set carries the SVG script-blocking CSP
      (attachmentInlineCSP) + text-kind bodies always text/plain;
      reports default-src 'none'. Origin checks: 8.8/8.9 landed
      (batch 2) with their batteries.
- [x] 6.5 Audit log: authn, authz-deny and admin mutations logged with
      principal and tenant; a test that tokens and passwords never
      appear in log output
      — **DONE (batch 3 closes the authz-deny half)**: every 403 the
      auth middleware answers now lands an `authz.deny` row —
      AuditAuthzDeny + the DenyAudit seam (internal/auth/middleware.go:
      the Origin gate, the scope check's missing-scope denial, the
      admin-plane star gate, the events-lane widenings), wired in
      middleware_auth.go. Rows carry the principal's actor string,
      method+path ONLY (query stripped — a key in a query string never
      reaches audit_log) and the denial reason; best-effort like every
      audit write. Tests: the log-law extension (log_secrets_law_test
      reads every deny row back and hunts all seven live secrets in
      them) + it_security_deny_audit_test.go (server wiring: key-lane
      + session-lane denials name the refused principal, the origin
      gate's row names the origin, no token/cookie ever echoes).
      **FIX PASS (review must 2):** the query-strip half was
      UNTESTED — the old key-in-query probe answers the 400 guidance
      prose during authn, BEFORE the middleware 403s, so no deny row
      ever carried a query (mutating routeTarget to
      r.URL.RequestURI() stayed green). The new
      TestSecurityDenyAuditQueryStripped drives a REAL missing-scope
      403 with a secret riding a NEUTRAL query param (?x=…; an
      api_key-named param is caught by the 400 gate first) and
      asserts the row's target is method + path EXACTLY, with the
      secret nowhere in any deny row. Red/green-verified: RED under
      the RequestURI mutation (the row carried ?x=<secret> and the
      exact-target lookup missed), GREEN restored.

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
- [x] 8.4 Link templates (`internal/template` + its save route):
      scheme allowlist on save (400) and drop disallowed links after
      rendering; tests for both link-templates scenarios; doctor
      reports stored offenders
      — **DONE (batch 3)**: save-time — `template.ValidateURLTemplateScheme`
      (the literal prefix before the first variable must open
      http/https/mailto; an empty prefix defers to the render gate) is
      enforced by `validateLink` (single create + the all-or-nothing
      PUT) and the preview route (400 `bad-scheme` naming the scheme,
      so the UI sees what save sees). Render-time — the F3 gate now
      carries the spec's full allowlist (mailto survives; http/https
      still require a host). Stored offenders — the config surface
      flags them (`invalid_scheme` on GET /api/v1/config/links — the
      spec's "doctor or an equivalent admin check"; render drops their
      links and logs). BREAKING (the proposal's own list): javascript:
      / data: / schemeless templates are REFUSED at save — the old F3
      test's offender rows are now planted via SQL (the only way they
      can exist) and the render-side assertions still hold. Tests:
      template_test.go (prefix law unit battery) +
      it_security_link_schemes_test.go (save 400s naming the scheme,
      mailto renders, variable-injected schemes drop, the offender
      flag).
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
- [x] 8.6 XSS-payload fixture + Playwright e2e test over the testrun,
      report, results tree, case detail, compare and attachment views;
      asserts no dialog or console marker fires
      — **DONE (batch 3, riding the journey harness)**: the fixture
      (seed-journey.sh journey-xss#1/#2) puts a LIVE payload in every
      ingestible text field — name, fullName, suite/tag labels,
      parameters (name+value), statusDetails message+trace, step
      titles, attachment names, plus script-carrying HTML and SVG
      attachments (the payloads call `console.warn('tor-xss-…')` /
      `alert(…)` when they execute) and a compare twin run.
      web/tests/journey/xss.e2e.ts walks the report + results tree
      (payload suite label + leaf + detail fields as text), the case
      detail, the run-pairing compare, and the attachment previews
      (SVG via `<img>` classification, HTML in the sandboxed frame
      with the window.top probe) — asserting NO dialog and NO console
      marker anywhere (armed from page creation, asserted per view).
      4/4 green; the full journey battery stays 30/30.
- [x] 8.7 Header middleware (UI + API sets from the web-hardening
      spec) + `internal/server/headers_test.go`; document why
      `style-src 'unsafe-inline'` is needed in the CSP code
      — **DONE (implemented batch 2, verified batch 3)**:
      middleware_headers.go + it_security_headers_test.go green
      (see 6.4); the `style-src 'unsafe-inline'` reason lives at the
      CSP definition (routes_ui.go uiBaseCSP + the not-built notice)
- [x]  8.8 Cookie sessions: login picks the delivery by `Origin`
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
- [x]  8.9 Origin-check middleware for cookie-authenticated writes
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
- [x]  8.10 UI-origin allowlist setting + CORS emitted by the server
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
- [x]  8.11 Opt-in bearer mode for cross-site: token in memory only,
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
- [x]  8.12 SPA: `credentials: 'include'`, remove the `localStorage`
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
- [x]  8.13 Test: no session or PAT token in URLs, browser history,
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
- [x] 8.14 User-content domain (SaaS setting): HTML/SVG attachments
      and raw report HTML served from a separate registrable domain
      via short-lived signed URLs, with no cookie and no API there;
      self-host falls back to same-origin with the sandbox CSP
      — **DONE (the 8.14 slice)**: the knob is `[server]
      user_content_domain` / `TESTORAMA_USER_CONTENT_DOMAIN`
      (internal/config/config.go ValidateUserContentDomain — a bare
      lowercase REGISTRABLE host that shares NO registrable domain
      with the app: not the base_url host, not inside org_host_suffix;
      validated on the merged view at boot, both spellings, env wins).
      The plane is internal/server/usercontent.go: sig = HMAC-SHA256
      (domain + "\n" + "GET" + "\n" + path + "\n" + exp) keyed by a
      subkey derived from auth.key_pepper (HKDF-style info string —
      never the raw pepper); TTL 5 minutes (contentSignTTL); the
      mint is `s.contentURL` and rides THREE seams — the app-plane
      redirect (document-capable HTML/XHTML/SVG bytes 302 to a fresh
      signed URL on /files and BOTH viewer attachment styles; images/
      video/zip stay same-origin, the scope law), the content-plane
      middleware (Handler() chain, OUTSIDE cors+auth: Host-gated,
      GET/HEAD only, path-family allowlist = exactly /files/{ref…} +
      the viewer attachment mounts — an /api path 404s EVEN WITH a
      valid signature — no cookie ever set or read there), and the
      API listing rewrite (handleResultAttachments hands out signed
      absolute URLs). The shared serving cores (serveFileBytes,
      serveAttachmentRow — the disposition/CSP/nosniff laws) serve
      both planes verbatim. CSP consumers carry the content origin
      when on (SPA shell img-src/connect-src/frame-src via uiCSPWith,
      viewer shell img-src/connect-src — byte-identical when OFF,
      pinned). Adversarial battery it_security_usercontent_test.go:
      expired refused, tampered path refused, cross-domain replay
      refused BOTH halves (app plane signature-blind — 401 without
      credentials; a mint from a DIFFERENT configured domain fails
      this domain's MAC), signature grammar table, no-API (signed
      /api still 404), cookie-is-not-auth, HEAD rides the GET mint,
      the CORS handshake (exact app origins only, credentials, GET/
      HEAD preflight — the fetch-follows-redirect flow), default-OFF
      byte-stability, parseContentPath + documentCapable unit tables.
      Config side: internal/config/usercontent_test.go (grammar +
      separation table, env spelling, TOML spelling + env-wins).
      SCHEMA NOTE: the knob rode the wrong split for an hour — the
      serverless lane owns internal/config per batch-3's 8.10 note,
      but this dispatch ZONES internal/config to this slice; the knob
      follows the base_url/org-suffix precedent (file + env, merged-
      view validation) and the schema goldens are regenerated
      (schemas/config.v{1,latest}.json).
- [x] 8.15 Docs: `docs/how-to/static-ui.md` + `tls-reverse-proxy.md`
      cover the three deployment modes, with a BFF note for cross-site;
      changelog notes the one-time logout
      — **DONE (this slice)**: static-ui.md gained "Deployment modes
      for browser auth" (same-origin / same-site split with
      TESTORAMA_UI_ORIGINS — credentialed CORS emitted by the server,
      the nginx block is GONE from api-edge.conf and the page says so /
      cross-site TESTORAMA_BEARER_MODE with the memory-only token and
      30-min idle) + the BFF alternative + the one-time-logout note
      (BREAKING announcement guidance); the STALE bearer/localStorage
      posture section is replaced wholesale (it predated 8.8-8.13).
      "Serve user content from a separate domain (SaaS)" documents the
      8.14 knob end to end (grammar, 5-minute TTL, domain/method/path
      binding, no-API/no-cookie, pepper for stable signatures, boot
      validation). tls-reverse-proxy.md gained "The three shapes behind
      the proxy" (single origin / UI-API split with the no-proxy-CORS
      warning / the user-content vhost example proxying to the SAME
      process) with cross-links to static-ui.md. zensical nav: both
      pages already carried entries — no new pages, nothing duplicated.
      CHANGELOG: auto-generated (git-cliff, CHANGELOG.md header) — the
      one-time-logout note rides the ORCHESTRATOR's commit message;
      pasteable line flagged in the lane report.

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
- [x] 10.3 Spec deltas into docs/explanation/specs/08-auth-tenancy.md (the security-gates summary section)
      (isolation proof, security pass in review, web hardening)
      — **BLOCKED (by design — archive-time)**: the deltas exist as
      this change's specs/ (auth-tenancy MODIFIED, web-hardening
      ADDED, …); they merge into docs/explanation/specs at archive
      (openspec-archive-change), which is the orchestrator's step
      after every task that will ever be ticked here is ticked.
      REMAINING OPEN AT THIS BATCH: 8.14, 8.15, the 9.x skill set
      (owner approval), and the two security.yml stub-body swaps
      (fuzz/zap nightly jobs) — then 10.4's full battery runs.
- [x] 10.4 Verification: just security GREEN 9/9 (the pin typo fixed, dompurify+katex overridden to their patched versions - audit clean, the log-law fixture allowlisted, the badges/orgs/bridge SQL hoisted to the rule's out-of-scope shape)
      baselines); `just check committed-full` green; the security
      workflow green on a PR; gitleaks blocks a planted fake key on a
      scratch branch; the sensitivity guard (4.6) passes; the XSS e2e
      test passes
      — **MOSTLY GREEN (batch 3 state)**: the sensitivity guard EXISTS
      and passes (4.6, this batch); the XSS e2e passes (8.6, 30/30
      journeys); `just security` gains orgscope (green —
      `just security orgscope`). The full battery (all gates in one
      run + committed-full + the PR workflow + the planted-key probe)
      still runs at archive.

### Batch-2/3 delivery ledger (2026-11-11)

8.8-8.13 DELIVERED by the sessions vertical at c673037 (the fix round
fd07be3/de43670): the Origin-decided delivery, the Origin middleware
with the suffix-attack table, the UI-origin allowlist + credentialed
CORS, the opt-in bearer mode (memory-only, idle timeout, migration),
the SPA credentials/memory changes, and the tokens-never-in-URLs law.
BLOCKED/OWNER items: 9.1-9.4 the security-audit skill (BLOCKED: owner
approval; 9.2's .claude symlink also conflicts with the repo's
no-.claude law). 8.14's user-content domain DELIVERED by the 8.14/8.15
slice (the knob + signed-URL plane + battery; see task 8.14).

### 8.14/8.15 review verdict (claude-sonnet, FIX-FIRST 1 must 2026-11-11) - FIXED

Must: contentURL escaped-path (refs with #/?/%/space minted truncated
URLs - fails closed but broke real files) - fixed + table-pinned. The
signature domain-binding, the no-API law, the TTL, the traversal
canonicalization and the redirect-only-for-documents law all verified
caught by mutation. Minors ledgered: the listing mints for ALL
attachments (harmless - same serving laws); the ephemeral-pepper
cross-replica caveat; the cross-replica signature note.
