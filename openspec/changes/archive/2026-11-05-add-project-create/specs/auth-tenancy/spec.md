# auth-tenancy Specification

## ADDED Requirements

### Requirement: Explicit project creation

`POST /api/v1/projects` `{name, description?}` SHALL create a project
explicitly — the admin-scoped alternative to first-ingest auto-create for
CI-locked installs (`TESTORAMA_AUTO_CREATE_PROJECTS=false`). The route
SHALL require the `projects:write` scope on the no-project admin plane
(the admin token, a global-admin user, an unrestricted key, or a key
issued that explicit scope; a viewer wildcard or a project-scoped
wildcard SHALL be refused 403). The id SHALL derive from the name through
the slug grammar (lowercase letters, digits, dashes). A taken name or
derived id SHALL answer `409 project-name-taken`. The creation SHALL be
audited (`project.create`) and SHALL emit the same `project.created`
outbox event the auto-create path emits, with the creating principal as
actor.

#### Scenario: Create, then ingest into a locked install

- **WHEN** auto-create is off and an admin creates a project, then a CI
  key uploads results to that project id
- **THEN** the upload succeeds against the explicitly created row — the
  unknown-project 404 only answers ids that were never created

#### Scenario: Collision is honest

- **WHEN** a project is created with a name (or derived id) that already
  exists
- **THEN** the answer is `409 project-name-taken` naming the collision —
  never a second row shadowing one addressable id

#### Scenario: Viewer key never creates

- **WHEN** a key carrying only `read:*` calls the route
- **THEN** the answer is `403` naming the missing `projects:write` scope
- **WHEN** a key carrying a project-scoped wildcard calls the route
- **THEN** the answer is `403` naming the unrestricted-principal boundary
  (the admin plane never opens to a project-bounded wildcard)
