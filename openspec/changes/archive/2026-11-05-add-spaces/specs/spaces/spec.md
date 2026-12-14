# spaces

## ADDED Requirements

### Requirement: Single-level project containers
The platform SHALL keep spaces as single-level shared containers for
projects: a project belongs to AT MOST one space (a nullable
`space_id`; NULL = ungrouped, the root bucket), assignment to another
space MOVES the project (no nesting, no inheritance chains — one hop
everywhere), and project URLs SHALL stay flat — a space is an index,
never a path prefix, so moving a project never breaks links. Deleting a
space SHALL ungroup its member projects (nothing else changes); space
role grants and settings cascade with the row.

#### Scenario: One space per project
- **WHEN** a project that already sits in space A is assigned to space B
- **THEN** the project's membership is B (the previous space is replaced — there is never a second membership)

#### Scenario: Delete ungroups
- **WHEN** an operator deletes a space holding member projects
- **THEN** every member project survives ungrouped, its runs and links untouched, and the space's role grants vanish from every effective resolution

### Requirement: One-grant-covers-many roles, explicit beats inherited
A user or user-group SHALL be able to hold one role ON A SPACE (the
same five-role vocabulary as project grants, with the same standing
filter semantics). The effective role in a member project SHALL be the
project's explicit grant for that principal when present, ELSE the
space grant — an explicit project role always wins over the space role.
Space grants SHALL never widen powers beyond member projects (the
resolution joins on `projects.space_id`, so ungrouped projects are out
of reach by construction); only `users.is_admin` stays global.

#### Scenario: The grant fills the gap
- **WHEN** a group carries an editor grant on a space and a member project has no explicit grant for a member of that group
- **THEN** that user's effective access in the project is the space grant's editor bundle (with the space standing predicates), and the project's effective-access answer names the filling space

#### Scenario: Explicit beats inherited
- **WHEN** the same principal also holds an explicit viewer role in the member project
- **THEN** the project role answers (viewer) — the space grant stops mattering there, and clearing the space grant changes nothing for that project

#### Scenario: Ungrouped is unreachable
- **WHEN** a principal's only grants are space grants
- **THEN** ungrouped projects answer 404 for that principal (no existence leak) regardless of the role strength on the space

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
