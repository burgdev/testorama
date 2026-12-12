# security Specification (delta)

## MODIFIED Requirements

### Requirement: Ingested content is untrusted
Everything that comes from uploads and imports SHALL be rendered as
text and never as HTML or script: test names, parameters, labels,
messages, traces, logs, step titles, links and attachment names.
Attachments whose type is HTML or SVG SHALL only be shown in a
sandboxed iframe (`sandbox` with no `allow-scripts`/`allow-same-origin`)
or as a download with `Content-Disposition: attachment`. They SHALL
never be inlined into the SPA's DOM. A Playwright e2e test SHALL ingest
a fixture full of XSS payloads (script tags, event-handler attributes,
`javascript:` URLs, SVG with script, Markdown/HTML injection in every
text field) and assert that no payload runs and no `dialog`/console
marker fires on the testrun, report, results tree, case detail,
compare and attachment views.

Human-authored markdown in Testorama surfaces (case comments, defect
notes) mounted exclusively through
`web/src/components/markdown/TorMarkdown.vue` SHALL be the sole
sanctioned `v-html` exception to design D11 alongside the sandboxed
attachment frame (`openspec fix-ci-gates-alpha`): its output SHALL come
exclusively from the safe-by-construction renderer
`web/src/lib/markdown/renderer.ts` (`esc()` on every literal text run
and attribute value, `safeSchemeHref()` on every URL, strict tag and
attribute allowlists in `scanHtmlTag()`, no raw user bytes emitted),
pinned by the adversarial suite `web/tests/markdownXss.spec.ts`.
`.semgrep/web.yml` (`web-no-v-html`) SHALL exclude only that exact
single file path while continuing to block `v-html` in every other file
under `web/src/**`, and `TorMarkdown.vue` SHALL keep its justified
inline `eslint-disable vue/no-v-html` comment. Report-surface ingested
descriptions SHALL remain outside `TorMarkdown`.

#### Scenario: Script in a test name
- **WHEN** a result named `<img src=x onerror=alert(1)>` is ingested and
  viewed
- **THEN** the name shows as literal text and no script runs

#### Scenario: HTML attachment
- **WHEN** a user opens an HTML attachment containing `<script>`
- **THEN** it renders in a sandboxed frame with scripts disabled, or
  downloads

#### Scenario: Human-authored markdown in TorMarkdown stays safe by construction
- **WHEN** `just _sec-semgrep` scans `web/src` and `web/tests/markdownXss.spec.ts` runs
- **THEN** `TorMarkdown.vue`'s single `v-html="render.html"` binding
  passes under its exact-path D11 rule exception while any `v-html`
  added to any other file under `web/src/**` fails `semgrep.web-no-v-html`,
  and every adversarial XSS payload in `markdownXss.spec.ts` renders
  inert

### Requirement: CI security workflow and cadence
`.github/workflows/security.yml` SHALL follow the repo's workflow
conventions: every action pinned to a commit SHA with a version
comment, top-level `permissions: contents: read`, `security-events:
write` granted only to the jobs that upload SARIF, and
`persist-credentials: false` on checkout. It SHALL run three tiers:
- **PR + push to main** (blocking): `just security` and the
  tenancy-isolation tests.
- **Nightly** (reporting): Go fuzz targets (time-boxed), OWASP ZAP API
  scan against a demo server driven by `api/openapi-v1.json` and
  authenticated with a PAT, Trivy image scan of the Dockerfile build,
  and Trivy config scan of the Dockerfiles and compose examples.
- **Weekly + PR** (reporting to code scanning): CodeQL for `go` and
  `javascript-typescript` with the `security-extended` suite, and
  OpenSSF Scorecard (weekly only).
Results from Trivy, CodeQL, ZAP and Scorecard SHALL be uploaded as
SARIF to GitHub code scanning wherever the tool produces SARIF.
The `codeql` job SHALL additionally grant `actions: read` alongside
`contents: read` and `security-events: write` so
`github/codeql-action/analyze` can query workflow-run metadata
(`get-a-workflow-run`) on private repositories (`openspec
fix-ci-gates-alpha`).

#### Scenario: Workflow self-check
- **WHEN** zizmor runs over `security.yml`
- **THEN** it reports no unpinned actions, no template injection and no
  excessive permissions

#### Scenario: Nightly finding
- **WHEN** the nightly Trivy scan finds a HIGH CVE in the base image
- **THEN** the job fails, the finding appears in the repo's code
  scanning alerts, and PR jobs are unaffected

#### Scenario: CodeQL job carries actions: read
- **WHEN** `security.yml` runs the `codeql` matrix on a private
  repository pull request
- **THEN** the job's `permissions` block grants `actions: read`,
  `contents: read` and `security-events: write` so `codeql-action/analyze`
  does not fail with HTTP 403 on `get-a-workflow-run`, and zizmor still
  reports zero excessive-permission findings

### Requirement: Mechanical dependency gates
`just security` SHALL include a license gate: `go-licenses` over the
Go modules, and `pnpm licenses list` checked against the allowlist.
PRs SHALL run GitHub's dependency-review action, which fails when a PR
adds a dependency with a HIGH+ advisory or a disallowed license, and
comments with the list of added dependencies. The `licenses/` +
`NOTICE` attribution SHALL be regenerated or checked whenever the
dependency set changes.
Before invoking `actions/dependency-review-action`, the
`dependency-review` job SHALL probe
`GET /repos/{owner}/{repo}/dependency-graph/compare/{base}...{head}`
using the job's `GITHUB_TOKEN`: when GitHub answers HTTP 403 or 404
(Dependency graph with GitHub Advanced Security not enabled on a private
repository), the job SHALL emit a named `::notice::` and skip
gracefully (report-only until the repository owner enables the
setting); on HTTP 200 or any unexpected status, the action SHALL run
and gate normally (`openspec fix-ci-gates-alpha`).

#### Scenario: New dependency in a PR
- **WHEN** a PR adds a Go module
- **THEN** the dependency-review job lists it, checks its advisories
  and license, and the PR fails if either is disallowed

#### Scenario: Private repository without Dependency graph enabled skips gracefully
- **WHEN** a PR runs `dependency-review` on a private repository whose
  Dependency graph and Advanced Security setting is off and the compare
  API probe answers HTTP 403 or 404
- **THEN** the probe emits a named notice explaining the disabled
  repository setting and skips `actions/dependency-review-action`
  without failing the PR check
