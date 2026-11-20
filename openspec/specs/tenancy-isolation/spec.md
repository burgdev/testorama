# tenancy-isolation Specification

## Purpose
TBD - created by archiving change add-security-gates. Update Purpose after archive.

## Requirements

### Requirement: Cross-tenant route matrix
A test SHALL enumerate every operation in `api/openapi-v1.json` and
call each one as tenant A against resource ids that belong to tenant B.
Tenant B's resources SHALL include at least a project, a testrun, a
testcase, an attachment, a comment, a saved filter, a dashboard, a PAT,
a user/group membership, and a webhook/notification target where those
resources exist. Every such call SHALL return 404. The response body
SHALL NOT reveal whether B's resource exists, and B's data SHALL be
byte-identical after the run. The tenant boundary is the project today
(auth-tenancy "Single middleware enforcement") and SHALL become the org
when add-orgs-tenancy lands, with the org fixtures added in that same
lane. The matrix SHALL be authenticated both as a user session and as
a PAT.

#### Scenario: Cross-tenant read
- **WHEN** tenant A's admin calls `GET` on tenant B's testrun id
- **THEN** the response is 404 with the same body shape as a request
  for a random non-existent id

#### Scenario: Cross-tenant write
- **WHEN** tenant A's admin calls `POST`/`PATCH`/`DELETE` on tenant B's
  project, comment or attachment
- **THEN** the response is 404 and tenant B's rows, blobs and audit log
  are unchanged

#### Scenario: Run on both stores
- **WHEN** the matrix runs in CI
- **THEN** it runs against SQLite and against Postgres (testcontainers),
  and both must pass

### Requirement: New routes are covered automatically
The route matrix SHALL be driven by the OpenAPI document rather than a
hand-maintained list. An operation SHALL be excluded only through an
explicit allowlist entry in the test file, with a reason (for example
an unauthenticated health endpoint or global-admin-only routes tested
elsewhere). The test SHALL fail when the OpenAPI document has an
operation that is neither exercised nor allowlisted.

#### Scenario: Unlisted new endpoint
- **WHEN** a change adds a route to the OpenAPI document and adds no
  fixture or allowlist entry for it
- **THEN** the matrix test fails, naming the operation

#### Scenario: Path parameter without a fixture
- **WHEN** a new route uses a path parameter type the matrix has no
  tenant-B fixture for
- **THEN** the test fails naming the parameter rather than skipping the
  route

### Requirement: In-tenant role and scope matrix
A second matrix SHALL verify privilege boundaries inside one tenant.
For each role (viewer, editor, maintainer, admin, service) and for
PATs minted with reduced scope sets, every operation SHALL be allowed
or denied as `auth.RoleScopes`/`auth.ProjectRoleScopes` and the
operation's required scope dictate. A denied call SHALL return 403
naming the missing scope (in-tenant), while cross-tenant calls stay
404.

#### Scenario: Viewer writes
- **WHEN** a viewer calls an operation that requires `results:write`
- **THEN** the response is 403 naming `results:write`

#### Scenario: PAT above its minter
- **WHEN** a PAT is used for an operation outside its scope set, even
  though its minter's role would allow it
- **THEN** the response is 403

### Requirement: Org-scope SQL lint
`scripts/check-org-scope.sh` (run by `just security` and CI) SHALL
fail when an sqlc query or migration-defined view that reads or writes
a tenant-owned table has no tenant predicate (`project_id`, and
`org_id` once orgs land). The exception is a query annotated with a
`-- tenancy: global — <reason>` comment. The list of tenant-owned
tables SHALL be derived from the schema (the tables that carry the
tenant column), not maintained by hand.

#### Scenario: Missing predicate
- **WHEN** a new query `SELECT * FROM test_results WHERE id = $1` is
  added
- **THEN** the lint fails, naming the query and the missing tenant
  column

#### Scenario: Justified global query
- **WHEN** a retention job's query carries
  `-- tenancy: global — retention sweeps all tenants`
- **THEN** the lint passes and lists it in its "global queries" summary

### Requirement: Matrix proves its own sensitivity
The isolation suite SHALL contain a guard test proving the matrix can
fail: with a tenant predicate deliberately bypassed (through a
test-only hook, not by editing production SQL), at least one matrix
case SHALL fail.

#### Scenario: Mutation check
- **WHEN** the test-only bypass is enabled for one store function
- **THEN** the matrix reports a cross-tenant 200, and the guard test
  asserts that failure
