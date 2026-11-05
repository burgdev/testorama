## 1. Entry point + fast gates

- [ ] 1.1 `justfile`: append the `security` section: version variables
      (D2), the `security` aggregate (runs every gate, collects exit
      codes, fails at the end, prints one summary line per gate), and
      private `_sec-*` recipes
- [ ] 1.2 `just setup`: report each missing or wrong-version scanner
      with its install command
- [ ] 1.3 `.github/dependabot.yml`: gomod (root + `sdk/go`), npm
      (`web/`), github-actions, docker; weekly, grouped
- [ ] 1.4 `_sec-secrets` + `.gitleaks.toml`: allowlist only named
      fixture paths, each with a comment. Scan the full history once
      and rotate anything real
- [ ] 1.5 `_sec-go`: govulncheck on the root module and `sdk/go`;
      reachable findings fail, unreachable ones only report
- [ ] 1.6 `_sec-deps`: osv-scanner over go.sum and
      web/pnpm-lock.yaml (npm HIGH+ blocks, Go reports only); ignore
      file entries require a reason and a review-by date, and fail
      once expired
- [ ] 1.7 `_sec-web`: `pnpm audit --audit-level=high`

## 2. Static analysis

- [ ] 2.1 `.golangci.yml`: enable gosec, bodyclose, noctx,
      sqlclosecheck, rowserrcheck, errorlint, contextcheck, nolintlint
      (`require-explanation`, `require-specific`)
- [ ] 2.2 First triage: fix HIGH/CRITICAL findings, put inline
      justified `//nolint` on the rest, no path-wide excludes. Record
      the counts in the lane report
- [ ] 2.3 `web/eslint.config.js`: `vue/no-v-html: error`; triage
      existing uses
- [ ] 2.4 `_sec-semgrep` + `.semgrep/`: the registry packs and the
      repo rules from design D5, each rule with a positive and a
      negative test snippet (`semgrep --test`)
- [ ] 2.5 `_sec-actions`: zizmor over `.github/workflows/`; fix its
      findings in the existing workflows

## 3. CI workflow

- [ ] 3.1 `.github/workflows/security.yml` PR + push tier: `just
      security` and the isolation tests. SHA-pinned actions with
      version comments, `contents: read`,
      `persist-credentials: false`
- [ ] 3.2 CodeQL job (`go`, `javascript-typescript`,
      `security-extended`) on PRs and weekly; `security-events: write`
      for this job only
- [ ] 3.3 Nightly tier: Trivy image scan of the Dockerfile build and
      Trivy config scan (Dockerfiles + compose examples), with SARIF
      upload
- [ ] 3.4 OpenSSF Scorecard, weekly, with SARIF upload
- [ ] 3.5 Check that zizmor passes on `security.yml` itself

## 4. Tenancy isolation

- [ ] 4.1 Confirm whether the OpenAPI emitter carries a required scope
      for each operation; if not, add `x-required-scope` through
      `just openapi` (design D6)
- [ ] 4.2 Two-tenant fixture seeding (project, testrun, testcase,
      attachment, comment, saved filter, dashboard, PAT, group
      membership, notification target) on SQLite and Postgres
- [ ] 4.3 `internal/server/tenancy_matrix_test.go`: OpenAPI-driven,
      every operation × (session, PAT); expects 404 with a body equal to
      a random id's 404; tenant B unchanged after write methods
- [ ] 4.4 Coverage guard: fail on an operation that is neither
      exercised nor allowlisted (with a reason), and on a path
      parameter that has no fixture
- [ ] 4.5 `internal/server/role_matrix_test.go`: five roles plus
      reduced-scope PATs; 403 naming the missing scope
- [ ] 4.6 Sensitivity guard: a test-only bypass of one tenant
      predicate, and a test asserting the matrix fails while it is on
- [ ] 4.7 `scripts/check-org-scope.sh` + `_sec-orgscope`: tenant
      tables derived from the schema, `-- tenancy: global — <reason>`
      marker, and a summary of global queries
- [ ] 4.8 Fix every cross-tenant leak the matrix finds (each fix with
      its adversarial test)
- [ ] 4.9 Coordinate with add-orgs-tenancy: the org fixtures and
      `org_id` in the SQL lint land in whichever lane merges second.
      Note it in both changes' tasks

## 5. Fuzzing + DAST

- [ ] 5.1 `FuzzParseScope` / `FuzzParseScopeSet` (`internal/auth`)
- [ ] 5.2 Fuzz targets for each `internal/importfmt` parser, seeded
      from the existing fixtures
- [ ] 5.3 Fuzz targets for slug/URL segment resolution and for
      upload/tus header parsing
- [ ] 5.4 `_sec-fuzz` (time-boxed per target) and the nightly job;
      crashers uploaded as an artifact
- [ ] 5.5 `_sec-dast`: start the demo server, mint a PAT, run the ZAP
      API scan from `api/openapi-v1.json` (image pinned by digest),
      SARIF/HTML report; nightly job

## 6. Auth checklist verification

- [ ] 6.1 OIDC: verify nonce handling and ID-token vs userinfo
      identity (design D9). Add adversarial tests for the result
      (replay, wrong aud/iss, unverified email linking), and fix or
      document
- [ ] 6.2 Sessions/PATs: constant-time compare, rotation on login and
      privilege change, logout deletes server-side; tests for each
- [ ] 6.3 Passwords: bcrypt cost ≥ 12; login and reset look the same
      for existing and unknown accounts (same message, comparable
      timing); limiter keyed on IP and account
- [ ] 6.4 Web headers: nosniff, frame-ancestors, Referrer-Policy on the
      UI and API; attachments served with `Content-Disposition:
      attachment` + sandbox CSP; Origin check on cookie-authenticated
      state-changing routes (SSO, MCP); one test per header
- [ ] 6.5 Audit log: authn, authz-deny and admin mutations logged with
      principal and tenant; a test that tokens and passwords never
      appear in log output

## 7. Dependency policy

- [ ] 7.1 `docs/how-to/dependencies.md`: the selection criteria (need,
      license allowlist, health, footprint, reach) and the checklist a
      lane fills in when it adds a dependency
- [ ] 7.2 `_sec-licenses`: `go-licenses check` (root + `sdk/go`) and
      `pnpm licenses list` against the allowlist; check that
      `licenses/` + `NOTICE` match the dependency set
- [ ] 7.3 Dependency-review action in the PR tier of `security.yml`
      (fail on HIGH+ advisories and denied licenses, comment the added
      dependencies)
- [ ] 7.4 pnpm `minimumReleaseAge` (3 days) with an empty, commented
      exclude list; keep `onlyBuiltDependencies`
- [ ] 7.5 `GOFLAGS=-mod=readonly` in the justfile env; an audit that
      go.mod has no fork `replace` directives
- [ ] 7.6 Review the existing direct dependencies (go.mod +
      web/package.json) against the criteria once; record the result
      in the lane report and list any to replace as follow-ups

## 8. Web hardening

- [ ] 8.1 `web/src/lib/safeUrl.ts`: `safeHref` + `safeNext` with unit
      tests (schemes, `//`, `/\`, encoded variants)
- [ ] 8.2 Move every dynamic `:href`/`:src` onto `safeHref` (starting
      with `ComposedResultDetail.vue`), rendering text when it returns
      `null`; add the eslint/Semgrep rule that flags bypasses
- [ ] 8.3 `App.vue` login `next` and the SSO callback redirect through
      `safeNext`
- [ ] 8.4 Link templates (`internal/template` + its save route):
      scheme allowlist on save (400) and drop disallowed links after
      rendering; tests for both link-templates scenarios; doctor
      reports stored offenders
- [ ] 8.5 HTML/SVG attachments: shown only in a sandboxed iframe
      (no `allow-scripts`/`allow-same-origin`) or downloaded; check
      the Allure web-components attachment path too
- [ ] 8.6 XSS-payload fixture + Playwright e2e test over the testrun,
      report, results tree, case detail, compare and attachment views;
      asserts no dialog or console marker fires
- [ ] 8.7 Header middleware (UI + API sets from the web-hardening
      spec) + `internal/server/headers_test.go`; document why
      `style-src 'unsafe-inline'` is needed in the CSP code
- [ ] 8.8 Cookie sessions: login picks the delivery by `Origin`
      (cookie `__Host-session` vs a token in the body for the CLI),
      the auth middleware accepts the cookie, logout clears it; tests
      for each auth-tenancy delta scenario
- [ ] 8.9 Origin-check middleware for cookie-authenticated writes
      (exact host + UI-origin allowlist; a missing Origin is
      rejected); test the cross-subdomain request from another org
- [ ] 8.10 UI-origin allowlist setting + CORS emitted by the server
      (exact origin, credentials, `Vary: Origin`; refuse `*` at
      startup); drop the nginx CORS block from
      `examples/deploy/ui-split/api-edge.conf`
- [ ] 8.11 Opt-in bearer mode for cross-site: token in memory only,
      short idle timeout, startup warning; login without the opt-in
      fails with a clear message
- [ ] 8.12 SPA: `credentials: 'include'`, remove the `localStorage`
      key storage (`web/src/api/client.ts`) and delete the old key on
      load; the in-memory bearer path for bearer mode
- [ ] 8.13 Test: no session or PAT token in URLs, browser history,
      access logs or error reports
- [ ] 8.14 User-content domain (SaaS setting): HTML/SVG attachments
      and raw report HTML served from a separate registrable domain
      via short-lived signed URLs, with no cookie and no API there;
      self-host falls back to same-origin with the sandbox CSP
- [ ] 8.15 Docs: `docs/how-to/static-ui.md` + `tls-reverse-proxy.md`
      cover the three deployment modes, with a BFF note for cross-site;
      changelog notes the one-time logout

## 9. security-audit skill

- [ ] 9.1 `.agents/skills/security-audit/SKILL.md`: trigger
      description, threat model, the auth checklist (design D9 + LDAP),
      the web checklist (web-hardening spec), the dependency checklist
      (dependency-policy spec), implementer and reviewer workflows with
      the finding format
- [ ] 9.2 `.claude/skills/security-audit` as a relative symlink to
      `../../.agents/skills/security-audit`; `just check committed`
      fails if it is missing or broken
- [ ] 9.3 `AGENTS.md` (law #4) + `.agents/skills/testorama-lane/SKILL.md`:
      the reviewer loads `security-audit` when a diff touches the
      trigger paths; don't commit while HIGH/CRITICAL findings are
      open unless the user accepts them
- [ ] 9.4 Add the LDAP checklist as a pending item for add-ldap-auth in
      `openspec/changes/README.md` (queue entry)

## 10. Docs + spec

- [ ] 10.1 `SECURITY.md`: supported versions, private reporting channel
      (GitHub private vulnerability reporting), response expectations
- [ ] 10.2 `docs/how-to/security-scanning.md` + `docs/zensical.toml`
      nav (also for `dependencies.md`): running `just security`, what
      blocks and what reports, the baseline policy, the optional
      `claude-code-security-review` action, an external pentest before
      a SaaS launch
- [ ] 10.3 Spec deltas into `docs/explanation/specs/08-auth-tenancy.md`
      (isolation proof, security pass in review, web hardening)
- [ ] 10.4 Verification: `just security` green (or only triaged
      baselines); `just check committed-full` green; the security
      workflow green on a PR; gitleaks blocks a planted fake key on a
      scratch branch; the sensitivity guard (4.6) passes; the XSS e2e
      test passes
