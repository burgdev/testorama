# Security gates: scanners, tenancy isolation, web hardening, dependency policy

## Why

Testorama holds multi-user, multi-org data (users, groups, PATs, sessions,
OIDC; LDAP planned in add-ldap-auth; orgs landing in add-orgs-tenancy).
Today's gates are `golangci-lint` (standard set), the race suite and the
adversarial `*_pen_test.go`/`*_pentest_test.go` files. What's missing:
- dependency CVE scanning;
- secret scanning;
- SAST beyond the default linters;
- a policy for choosing new dependencies;
- a *mechanical* proof that one project/org cannot read another's
  data.

That last gap is the highest-impact risk, and scanners cannot find it:
a missing `org_id` predicate is valid code. It needs tests designed to
catch it, and they should land alongside add-orgs-tenancy rather than
after it.

The web app has its own risk. Most of what it renders is ingested test
data (names, logs, traces, attachments, links), which is attacker
controllable. Meanwhile, the browser keeps its session token in
`localStorage`, a choice made for single-operator self-hosting that
does not fit multi-org use.

## What Changes

- **`just security`** (new append-only justfile section): one entry
  point that runs every local scanner, so lanes and CI run the same
  thing. It covers:
  - Go dependency CVEs that the code can actually reach (govulncheck,
    root + `sdk/go`);
  - lockfile CVEs (osv-scanner over go.sum + web/pnpm-lock.yaml);
  - secrets (gitleaks);
  - Semgrep (registry packs + repo rules in `.semgrep/`);
  - GitHub Actions hardening (zizmor);
  - the org-scope SQL lint;
  - `pnpm audit`;
  - the license gate.
- **Stricter Go lint**: enable `gosec`, `bodyclose`, `noctx`,
  `sqlclosecheck`, `rowserrcheck`, `errorlint`, `contextcheck`
  in `.golangci.yml`, plus `nolintlint`, so every suppression carries a
  reason.
- **Stricter Vue lint**: `vue/no-v-html` becomes an error, and a rule
  flags `:href`/`:src` bindings that bypass the safe-URL helper.
- **CI**: new `.github/workflows/security.yml` with three tiers:
  - PR (blocking): `just security`, the isolation tests and
    dependency-review;
  - nightly: fuzzing, OWASP ZAP API scan, Trivy;
  - weekly: CodeQL go + javascript-typescript `security-extended`,
    OpenSSF Scorecard.

  SARIF results go to GitHub code scanning. The workflow follows the
  existing conventions: SHA pins, `contents: read`,
  `persist-credentials: false`.
- **Dependabot** for gomod (root + sdk/go), npm (web), github-actions
  and docker. Weekly, grouped.
- **Dependency policy**:
  - Selection criteria for new Go/npm dependencies and GitHub Actions:
    need, license allowlist, maintenance health, footprint, no install
    scripts.
  - Mechanical license gates and the dependency-review action on PRs.
  - Supply-chain install hardening: pnpm `minimumReleaseAge: 2880`
    (48h cooldown — the USER RULING: "48h is good"; most malicious
    versions are yanked within hours), `onlyBuiltDependencies` as a
    curated allowlist (pnpm 10 blocks lifecycle scripts by default —
    esbuild is the one legitimate exception today), `-mod=readonly`,
    no fork `replace` without a justification.
- **Tenancy isolation tests**:
  - A route matrix built from the MOUNTED MUX ∪ `api/openapi-v1.json`
    (routes under `undocumentedAPIPrefixes` are explicitly enumerated
    entries — never silently skipped; a mounted route that is neither
    documented nor listed FAILS the matrix builder, mirroring the
    mux-drift test) that calls every route as tenant A against tenant
    B's ids and expects 404, on SQLite and Postgres.
  - A role/scope matrix inside one tenant.
  - An org-scope SQL lint.
  - A guard proving the matrix can fail.
- **Web hardening**:
  - All ingested content is rendered as text, and HTML/SVG
    attachments are shown only in a sandbox or downloaded. A
    Playwright XSS-payload e2e test checks this.
  - One safe-URL helper for data-driven links.
  - No open redirects through `next`.
  - Security response headers, with a test for each.
  - Browser sessions move from `localStorage` to a host-only
    `__Host-session` httpOnly cookie, with an exact-Origin check on
    writes (`SameSite` doesn't separate `{org}.testorama.io`
    subdomains).
  - Deployment modes: same origin is the default (`__Host-` host-only
    cookie — the per-org subdomain isolation from add-orgs-tenancy
    rides this); same site uses server-emitted credentialed CORS (a
    Domain-scoped cookie is REQUIRED there — host-only `__Host-`
    cannot cross origins; the isolation trade-off is documented);
    cross site needs opt-in bearer mode with the token in memory only.
  - In SaaS, raw HTML/SVG attachment BYTES (the sandboxed-frame
    sources) are served from a separate user-content domain. SCOPE
    LAW (alignment with the parity contract): the synthesized report
    data files, the shell, and everything the vendored awesome viewer
    fetches STAY same-origin — moving those would break the viewer's
    fetch contract and the parity oracle; only attacker-controllable
    document bytes move.
- **Link templates**: the server allows only http/https/mailto
  schemes, both on save and after rendering.
- **Fuzz targets** for untrusted-input parsers.
- **security-audit skill** in `.agents/skills/` — it rides the
  EXISTING single `.claude/skills → ../.agents/skills` directory
  symlink (ruling 362fd17): no per-skill link to create, nothing
  extra to verify — `scripts/check-skill-links.sh` already guards the
  path. The skill holds the threat model and the auth/web/dependency
  checklists. There is no separate security agent: the existing
  fresh-context review (AGENTS.md law #4) loads the skill whenever a
  diff touches security-relevant paths.
- **`SECURITY.md`** (how to report vulnerabilities), plus the how-to
  pages `docs/how-to/security-scanning.md` and
  `docs/how-to/dependencies.md` with their zensical nav entries.

**BREAKING** (narrow):
- Link templates and link values with non-http(s)/mailto schemes are
  rejected or rendered as text.
- Browser sessions move from a bearer token in `localStorage` to a
  cookie, which logs everyone out once. Cross-site `ui-split`
  deployments need the new opt-in bearer mode. PAT/CLI/CI/MCP auth and
  existing `testo login` versions are unchanged.

## Capabilities

### New Capabilities
- `security-scanning`: the `just security` entry point, the scanner set
  with its pass/fail thresholds, the CI cadence, Dependabot, fuzz
  targets, and how suppressions and baselines are justified.
- `tenancy-isolation`: the cross-tenant route matrix, the in-tenant
  role/scope matrix, the org-scope SQL lint, automatic coverage of new
  routes, and the sensitivity guard.
- `dependency-policy`: selection criteria for Go/npm dependencies and
  Actions, the license and dependency-review gates, and supply-chain
  install hardening.
- `web-hardening`: untrusted ingested content, safe URLs, no open
  redirects, cookie sessions, the Origin check, deployment modes and
  CORS, tokens kept out of URLs and logs, the user-content domain, and
  security response headers.
- `security-audit-skill`: the `security-audit` skill (threat model +
  checklists), how it is discovered (`.agents/` canonical, `.claude/`
  symlink), the security pass inside the existing review, and the LDAP
  checklist for add-ldap-auth.

### Modified Capabilities
- `link-templates`: adds a scheme allowlist on save and on render.
- `auth-tenancy`: "Login with bcrypt and long-lived bearer sessions"
  now delivers the session by client type: a cookie for browsers, a
  bearer token in the body for non-browser clients.

## Impact

- **New files**:
  - CI and config: `.github/workflows/security.yml`,
    `.github/dependabot.yml`, `.gitleaks.toml`, `.semgrep/*.yml`;
  - scripts and tests: `scripts/check-org-scope.sh`,
    `internal/server/tenancy_matrix_test.go`,
    `internal/server/role_matrix_test.go`,
    `internal/server/headers_test.go`, `Fuzz*` tests next to their
    parsers, the Playwright XSS e2e spec;
  - the safe-URL helper in `web/src/lib/`;
  - the skill: `.agents/skills/security-audit/SKILL.md`, plus the
    `.claude/skills/security-audit` symlink;
  - docs: `SECURITY.md`, `docs/how-to/security-scanning.md`,
    `docs/how-to/dependencies.md`.
- **Changed code**:
  - link template save/render (`internal/template`);
  - the SPA's link and attachment rendering, the login `next`
    handling, and `web/src/api/client.ts` (depending on the token
    decision);
  - the UI/API header middleware.
- **Shared files (one owner at a time)**: `justfile` (append-only
  `security` section), `.golangci.yml`, `web/eslint.config.js`,
  `web/package.json` (pnpm settings), `docs/zensical.toml`,
  `AGENTS.md`.
- **Tooling**: govulncheck, osv-scanner, gitleaks, semgrep, zizmor,
  go-licenses, trivy and ZAP run as pinned binaries, pinned CI actions
  or pinned images. No runtime dependencies are added.
- **Coordination**:
  - add-orgs-tenancy: whichever lane lands second adds the org
    fixtures to the matrix.
  - add-ldap-auth: its spec takes over the skill's LDAP checklist.
- **Noise**: the first gosec/Semgrep run is expected to report findings
  that `netguard` already covers (mostly G107/G304). They are triaged
  per site with a reason, not excluded wholesale.
