# auth-tenancy Specification (delta)

## MODIFIED Requirements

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

#### Scenario: A declared project is created by the same law
- **WHEN** the config dir declares a project the database does not carry
- **THEN** the application creates the row as this route would (the id the slug, the name, the description), emits the same `project.created` event with actor `system` and audits `project.create` naming the file; this route itself is unchanged

### Requirement: Admin-bundled space surface, audited
Space CRUD, project membership and the space-grant role lanes SHALL be
admin-plane routes guarded by the `spaces:read` / `spaces:write`
scopes; the resource SHALL be admin-bundled so the viewer wildcard
`read:*` and project-bounded role wildcards never unlock it. Project
membership changes (assign/unassign) SHALL be audit-logged; space
create/update/delete SHALL be audit-logged with the delete naming the
ungrouped member projects.

#### Scenario: read:* never unlocks spaces
- **WHEN** a key holding only `read:*` calls any admin spaces route
- **THEN** the call refuses with 403 while the same key reads projects fine

#### Scenario: Assignments are audited
- **WHEN** a project is assigned to or ungrouped from a space
- **THEN** the audit log carries the actor, the space and the project for that mutation

#### Scenario: A declared move is audited the same way
- **WHEN** an application moves a declared project into its declared space, or ungroups it
- **THEN** the audit log carries `space.project.assign` or `space.project.unassign` with actor `system`, the space and the project, as this surface's own move does; the membership goes through the same store calls, so the virtual bindings restamp and the grant cache drops

## ADDED Requirements

### Requirement: Projects declared in the config dir

The platform SHALL apply the projects declared by `projects.yaml` in
the config dir (`TESTORAMA_CONFIG_DIR`) to the database: each
declaration (`id`, `name`, `description`, `space`; the file's
law is the config capability's) SHALL exist, after an application, as
a REAL project of the default org whose row carries exactly the
declaration — created when absent (the id the slug, `kind` real, the
same `project.created` outbox event and `project.create` audit the
explicit create writes, actor `system`), otherwise updated in the
declared fields and left alone where nothing differs. THE DECLARATION
IS WHOLE: an omitted `description` is empty, an omitted `space` (or
`general`) is ungrouped. A project in the
database and not in the file SHALL be left alone (never deleted, never
reset). ONE TRANSACTION SHALL carry an application: every entry or
none, in the default org. A declaration that cannot be honoured SHALL
refuse the whole application — nothing written — naming the file, the
line and the entry: an id another org's project carries, a virtual
project's id, a name another project carries, a slug another row
holds where the declared row would sit, a `space` that names no space
of the org. A space move SHALL go through the project membership
calls' own transaction cores (`(*UserStore).AssignProject` and
`UnassignProject`), so the virtual bindings restamp and the grant
cache drops exactly as the admin route's move does; the application
SHALL never update `space_id` by a statement of its own. The file
SHALL win at each application over a hand-made change of a declared
field; between applications the hand-made value SHALL stand.
Applications SHALL run at boot before the listener binds (a refusal
fails the boot) and at each reload of the config dir at which the
loaded declarations differ, as a set, from those of the last
application (a reload that changes another file, or reorders the
list, applies nothing), and at every reload whose load succeeds while
a refused application stands — the operator mends the database (the
space created, the file unchanged) and the reload route runs the
application again. The application SHALL be idempotent and
convergent: the same
declarations applied twice, in either order or concurrently on one
database, leave the rows equal to the declarations with nothing
written the second time, and a lost create race reads as present and
equal, never as a refusal. Every application SHALL leave its record:
`project.create` for a created project, `project.declare.update` with
before and after for an updated one, the standing
`space.project.assign` or `space.project.unassign` row for a move,
and `project.declare.rejected` for a refused application; an
application that changes nothing writes no row. On a running server a
refused application SHALL change nothing: the error line in the log,
the alarm `projects.apply_rejected` on the outbox, `projects_error`
on `GET /api/v1/admin/config/status` until the next successful
application, and `409 projects-not-applied` from
`POST /api/v1/admin/config/reload` while it stands. No route SHALL be
added and none changed: the explicit create and the space membership
routes keep their scopes, their refusals and their audits.

#### Scenario: Three declared projects exist before the first request
- **WHEN** the config dir carries a `projects.yaml` declaring three projects (one ungrouped, one by a space's slug, one by a space's id) and the server boots
- **THEN** the projects listing answers the three ids, names, descriptions and spaces from the first request, the outbox carries one `project.created` per project with actor `system`, the audit log one `project.create` per project naming the file, and the boot log's applied line precedes its serving line
- **AND** moving the application after the bind flips the log order and reds the pin; dropping the outbox row or the audit row reds it

#### Scenario: A changed declaration applies on reload
- **WHEN** the server runs and the file changes a declared project's name, description or space
- **THEN** within the watcher's window the project read answers the declaration, the audit log carries `project.declare.update` with the fields before and after, a move carries its `space.project.assign` row with actor `system`, a virtual project counting the moved member reads the member's new space, and a space-granted principal's reach follows the membership
- **AND** unregistering the hook, writing `space_id` by a statement that skips the restamp or the grant-cache drop, or swapping before and after, reds the pin

#### Scenario: An undeclared project is untouched
- **WHEN** an application runs while the database holds a project the file does not declare
- **THEN** that project keeps its name, description and space, and no audit row names it

#### Scenario: The file wins at the next application, not between
- **WHEN** an administrator moves a declared project to another space by the admin route, then another file of the config dir changes, then the declarations change
- **THEN** the hand-made move stands through the unrelated reload and is written back to the declaration at the reload that changed the declarations

#### Scenario: A declaration that cannot be honoured refuses the whole application
- **WHEN** a well-formed file declares a valid new project and then one whose id belongs to another org's project, or whose name another project carries, or whose space names no space of the org
- **THEN** at boot the boot fails naming the file, the line and the entry and no listener answers; on a running server the listing is unchanged and the valid entry uncreated, the log carries the error line, the audit log `project.declare.rejected`, the outbox the `projects.apply_rejected` alarm, the status route `projects_error` and the API reload `409 projects-not-applied`, each until a fixed file applies clean or the database is mended and the reload route is called — that application runs and clears them

#### Scenario: Two nodes converge
- **WHEN** two servers boot with the same file against one database and one of them later reloads a changed file first
- **THEN** both leave the rows equal to the declarations, the second application of the same declarations writes nothing, and a create race lost by one node reads as present and equal

#### Scenario: RBAC is unchanged
- **WHEN** the role walk runs over every project route after this change
- **THEN** its columns are those of before: no route added, the create route's scope, collision answer and audit as before, the status and reload routes behind the instance-plane gate
