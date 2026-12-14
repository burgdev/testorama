# ingest Specification (delta)

## MODIFIED Requirements

### Requirement: Server-side remote import job

The run-scoped route (`POST /api/v1/projects/{p}/testruns/{ref}/remote-import`, `{ref}` = external_ref of an existing run) SHALL keep its existing behavior; both routes SHALL share the enqueue validation, the job machinery (late `TestRunID` binding), and the finish semantics (default finish, reason implicit-batch; `finish:false` keeps the run live — the job, never a mid-stream batch, owns the finish). On the run-scoped route
(`POST /api/v1/projects/{p}/testruns/{ref}/remote-import`), local
request validation, target-run resolution (`404 testrun-not-found` for
missing or foreign-project refs), and closed-run refusal
(`409 testrun-closed`) SHALL execute before the destination SSRF
pre-check, so missing, foreign, or closed run refs never trigger
outbound DNS resolution or answer `400 ssrf-refused` ahead of `404` or
`409`; on the project-scoped route
(`POST /api/v1/projects/{p}/remote-import`), local validation and the
`ref` length bound (`400 bad-ref`) SHALL precede the destination SSRF
pre-check, while the SSRF pre-check continues to refuse private or
unresolvable destinations (`400 ssrf-refused:*`) before job enqueue on
every valid target (`fix-test-mechanics-batch-6`).

#### Scenario: Run-scoped route binds the named run

- **WHEN** a remote import is enqueued on the run-scoped route
- **THEN** the job binds the named run exactly as before (explicit-bind path), and its status answers on both the run-scoped and project-scoped status routes while the serving process owns the job in memory

#### Scenario: Target run ownership, closed state, and ref bounds precede destination pre-check

- **WHEN** a caller posts to `POST /api/v1/projects/{p}/testruns/{ref}/remote-import`
  with a missing, foreign-project, or closed `{ref}` and a private IP
  or unresolvable destination URL, or posts to
  `POST /api/v1/projects/{p}/remote-import` with an oversized `ref` and
  a private IP or unresolvable destination URL
- **THEN** a missing or foreign `{ref}` answers `404 testrun-not-found`,
  a closed owned `{ref}` answers `409 testrun-closed`, and an oversized
  project-scoped `ref` answers `400 bad-ref` without performing
  destination DNS resolution or answering `400 ssrf-refused:*`, while
  an existing live owned `{ref}` or valid project-scoped request still
  fails fast with `400 ssrf-refused:*` before job enqueue
