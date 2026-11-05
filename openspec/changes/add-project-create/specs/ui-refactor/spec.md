# ui-refactor Specification

## ADDED Requirements

### Requirement: New-project action on the projects landing

The projects landing SHALL offer a New project action, visible only to
principals that may create projects (the global-admin flag, the admin
key, auth=none's everyone-admin, an unrestricted key, or a key carrying
`projects:write` — a project-scoped wildcard principal does NOT see it).
The action opens a dialog with a required name and an optional
description; submitting creates the project through
`POST /api/v1/projects` and navigates into the (empty) project. The
dialog SHALL show the id the server will derive from the name, keep
focus management honest (focus starts in the name field, Esc closes, a
create in flight owns the dialog), and surface failures inline with
what-happened + what-to-do-next copy (a `409` names the taken name;
submitting without a name never reaches the API).

#### Scenario: Create and navigate

- **WHEN** an entitled principal submits the dialog with a name
- **THEN** the project is created through the API, the landing's project
  list refreshes, and the app navigates to the new project's Test runs
  section

#### Scenario: Hidden without the right

- **WHEN** a viewer key or a project-scoped wildcard principal renders
  the landing
- **THEN** no New project action appears (a dead button is never shown)

#### Scenario: Collision is inline and honest

- **WHEN** the create answers `409 project-name-taken`
- **THEN** the dialog stays open with an inline error naming the
  collision, and no navigation happens
