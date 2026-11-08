## auth-tenancy: the RBAC model (three planes)

### ADDED: Org membership roles (plane 1)

The system SHALL keep an `org_members(user_id, org_id, role, disabled,
created_at)` table — UNIQUE(user_id, org_id), role CHECK in
(owner|admin|maintainer|developer|viewer) — where every user carries a
row in their home org (`users.org_id` stays the default-org pointer).
The membership role SHALL be the user's default role across EVERY
project of the org; per-project overrides (user_/group_project_roles)
SHALL only raise it: effective role = max(org role, override) on the
content ladder viewer→developer→maintainer→(project-admin star), with
`admin` folding to org-governance semantics and `service` staying
scope-based.

- **Scenario: org viewer floor** — WHEN a member with no overrides
  reads any org project — THEN viewer reads succeed and writes refuse
  (the org role is the default across all org projects).
- **Scenario: governance blind** — WHEN an org admin reads runs,
  results, dashboards or the project list of their own org — THEN the
  routes refuse with 403 (the content-blind ruling); member/group
  management answers 200.
- **Scenario: instance flag is not a content pass** — WHEN an
  instance_admin user without an active membership calls a content
  route — THEN the refusal is the same no-leak shape as for any
  non-member (org data is reachable only through visible, audited
  membership).

### ADDED: Org-role assignment ladder

Org-role writes (`PUT /api/v1/admin/users/{id}/org-role`) SHALL
enforce: only owners and the instance plane assign admin/owner; org
admins assign viewer/developer/maintainer; every membership write
SHALL land in the audit log (action `user.orgrole.set`, before/after
role and suspended state) — an instance-admin mint is never silent.
The last active owner of an org SHALL NOT be demotable (409).

- **Scenario: developer self-promotion** — WHEN a developer calls the
  org-role write — THEN the middleware refuses with 403 (missing
  users:write) before any ladder logic runs.
- **Scenario: audited instance mint** — WHEN an instance admin assigns
  an org role — THEN the write succeeds and a `user.orgrole.set` audit
  row naming the target exists.

### ADDED: Membership is the door (login + resolution)

Login SHALL require an active home-org membership: a wrong-org hint, a
missing row, or a suspended (disabled) row all fail byte-identically
to no-such-user (status, body and timing — the no-enumeration law).
A suspended member's principal resolves without any org reach while
the instance_admin flag (if set) keeps the operations plane.

- **Scenario: suspended membership** — WHEN a suspended member
  attempts login (right or wrong password) — THEN the response is
  byte-identical to the no-such-user login.

### ADDED: Instance plane (plane 2)

`users.is_admin` SHALL be renamed `instance_admin` (same column
semantics, honest name) and its principal scope set SHALL be the
explicit operations scopes (settings, config, keys, audit, plugins,
usage, status, virtual-projects, notify, projects:write, users/groups
for global user operations) — never a star, never content. The
first user of an EMPTY install SHALL be forced to instance_admin +
owner of the default org (pinned by test; the second user onwards is
created exactly as requested, default org role viewer). Org-role
governance scopes (members/groups/org-settings) SHALL come from the
org role only (admin/owner) — content scopes, stars included, never
open membership management, and an org owner's content star never
opens the instance plane.

- **Scenario: first user** — WHEN the first user is created on an
  empty install (whatever the request said) — THEN the record answers
  instance_admin=true and org_role=owner, backed by an owner
  org_members row.
- **Scenario: owner vs instance plane** — WHEN an org owner without
  the flag reads /api/v1/settings — THEN 403 (the star is org-bound);
  the instance-admin flag reaches it.

### ADDED: Org settings storage (sharing.public)

Org-governed settings SHALL live in a per-org `org_settings(org_id,
key, value, updated_at, updated_by)` KV. The `sharing.public` key
gates the public-dashboard tier (dashboard slice E consumes) and
SHALL default OFF — absence is off; nothing seeds it. (The org
settings ROUTE surface ships with the orgs slice 3.)

### MODIFIED: Project role vocabulary (editor → developer)

The per-project override vocabulary SHALL say `developer` where it
said `editor` (the user-approved GitLab naming; the same bundle), in
the 00019/00028 CHECK constraints, the API surface and the docs. The
API-KEY role sugar (spec 08 key table: viewer/triager/editor/admin)
SHALL keep its pre-RBAC spelling — plane 3 is unchanged.

### ADDED: Route-table role columns (battery law)

For every project route in the mounted table: reads answer non-403
for viewer/developer/maintainer/owner org members and 403 for the
content-blind org admin; writes answer 403 exactly when the route's
resource is outside the role's write set (the GitLab-style table);
the owner answers non-403 everywhere. The battery SHALL walk the real
route table (mux patterns), never a hand-picked list.
