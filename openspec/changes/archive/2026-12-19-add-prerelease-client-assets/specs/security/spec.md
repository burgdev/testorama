# security Specification (delta)

## MODIFIED Requirements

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
  authenticated with a PAT, Trivy image scans of the four shipped image
  builds (`Dockerfile`, `Dockerfile.srv`, `docker/Dockerfile.ui`,
  `docker/Dockerfile.client`), and
  Trivy config scan of the Dockerfiles and compose examples.
- **Weekly + PR** (reporting to code scanning): CodeQL for `go` and
  `javascript-typescript` with the `security-extended` suite, and
  OpenSSF Scorecard (weekly only).
Each scheduled tier SHALL also run on a manual dispatch of the workflow
that names it, on the ref it is given. A dispatch SHALL queue behind a
run in flight on that ref instead of cancelling it. The PR/push tier
SHALL NOT be dispatchable.
Results from Trivy, CodeQL, ZAP and Scorecard SHALL be uploaded as
SARIF to GitHub code scanning wherever the tool produces SARIF.
The `codeql` job SHALL additionally grant `actions: read` alongside
`contents: read` and `security-events: write` so
`github/codeql-action/analyze` can query workflow-run metadata
(`get-a-workflow-run`) on private repositories, and SHALL probe
`GET /repos/{owner}/{repo}/code-scanning/alerts?per_page=1` through
env-passed values before initializing CodeQL: when GitHub answers HTTP
403 or 404 (except HTTP 404 `"no analysis found"`, which indicates code
scanning is enabled with zero prior analyses uploaded), the job SHALL
emit a named `::notice::` and skip gracefully (report-only until the
repository owner enables GitHub Advanced Security / code scanning); on
HTTP 200 or any unexpected status or transport failure, the job SHALL
proceed and fail closed (`openspec fix-ci-gates-alpha`).

#### Scenario: Workflow self-check
- **WHEN** zizmor runs over `security.yml`
- **THEN** it reports no unpinned actions, no template injection and no
  excessive permissions

#### Scenario: Nightly finding
- **WHEN** the nightly Trivy scan finds a HIGH CVE in the base image
- **THEN** the job fails, the finding appears in the repo's code
  scanning alerts, and PR jobs are unaffected

#### Scenario: CodeQL job carries actions: read and probes code scanning
- **WHEN** `security.yml` runs the `codeql` matrix on a private
  repository pull request
- **THEN** the job's `permissions` block grants `actions: read`,
  `contents: read` and `security-events: write`, zizmor reports zero
  excessive-permission or template-injection findings, and when GitHub
  Advanced Security / code scanning is disabled (HTTP 403 or non-empty
  disabled 404) the pre-step emits a named notice and skips CodeQL
  gracefully while proceeding fail-closed on HTTP 200, 404 `"no analysis
  found"`, or unexpected errors
