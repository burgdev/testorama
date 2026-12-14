# RBAC model: org roles, instance admin, public dashboard tier

Status: Proposed (user approved all rulings 2026-11-07: "Agree on all.
Start implementing.")

## User rulings (verbatim context)

The user approved, on each open question, the recommended answer:

1. Role naming: **Developer** (GitLab muscle memory; today's code says
   editor — the rename lands with this model).
2. Org Admin sees test content? **No** — governance blind by default;
   grant a project role if diagnosis is needed. "Cleaner tenant
   story."
3. Multi-org per user in v1? **No, single-org now** — schema ready
   (org_members table), contractor flows later.

The originating feedback (verbatim) lives in the conversation record:
dashboard public/private permissions; the Owner/Maintainer/Developer/
Viewer/Public (GitLab-like) org tier; an Admin for operational settings
only (groups, org email — "but e.g. not dashboards or projects and so
on"); possibly someone who manages orgs without touching org content;
possibly a Superuser; "Propose me something which fits enterprise SaaS
setup as well as selfhosted simple setup".

## The model (three planes)

### Plane 1 — Org membership roles (org_members.role)

| Role | Can | Cannot |
|---|---|---|
| Owner | Assign admins/owners, rename/delete org, billing (SaaS). Everything below. | — |
| Admin | Members, groups, org settings (org email, OIDC, retention, analytics toggle, sharing.public toggle) | Touch test content: projects, dashboards, runs |
| Maintainer | Create/archive projects, project settings, publish org-shared dashboards, org-level policies (verdicts, resolution policies) | Manage members, org settings |
| Developer | Upload runs, triage, edit cases/defects/requirements, personal dashboards, comments | Publish shared dashboards, project settings |
| Viewer | Read everything visible | Write anything |

Project roles become OVERRIDES on the org role: the org role is the
default across all org projects; a per-project grant can raise
(viewer→developer for one project). Today's user_project_roles/
group_project_roles stay as the exception mechanism.

Effective role = max(org role, project override) — mapping:
viewer→Viewer, editor→Developer, maintainer→Maintainer, admin→
(org Owner/Admin semantics), service stays scope-based (never a role).

### Plane 2 — Instance roles (outside orgs)

| Role | Can | Cannot |
|---|---|---|
| Instance Admin (today's users.is_admin, renamed instance_admin) | Create/suspend orgs, instance config (SMTP, storage, license), global user operations | Read org test content — unless also an org member (audited) |

NO separate Superuser: Instance Admin IS the operational superuser;
org data access always goes through visible, audited membership.
Self-hosted: the first user = Instance Admin + default-org Owner
("can do everything", zero ceremony).

### Plane 3 — Scopes (PATs/API keys) — unchanged

The resource:action grammar stays, keys are org-bound (orgs slices
1-2). Service identities stay scope-based.

## Public dashboards (visibility tier, not a role)

Per-dashboard visibility: private (default) → org → public.

- Publish to org = Maintainer (the dashboard design's SharedWrite).
- Publish to public = org Admin or Owner (exposure is governance, not
  content) AND the org setting sharing.public enabled (default OFF).
- Public access = anonymous read-only principal, server-evaluated
  dashboards ONLY (the share-link security posture: no client RSQL,
  never the query API), rate-limited, audited. Rides dashboard slice E.

## Schema (alpha-friendly, SaaS-ready)

- org_members(user_id, org_id, role, created_at) — real membership
  table; users.org_id stays as the default-org pointer; single-org in
  v1 (UI shows one org), multi-org later without schema change.
- users.is_admin → instance_admin (rename; same behavior).
- org settings gain sharing.public (default off).
- Fresh-schema ruling applies (user law): edit base migrations
  directly, no delta migrations; dev DBs regenerate.

## Sequencing

Blocked behind orgs-slice-2 (its zone: internal/server, auth, ingest,
query, model, db). When slice 2 lands: this change implements the
schema + role resolution middleware + login/no-enumeration carry +
the adversarial cross-org battery extension (role-aware), then orgs
slice 3 (org surface UI) builds on it.

## Impact

internal/db/migrations (base edits), internal/auth (role model,
instance_admin), internal/server (role middleware + public surface
gating), internal/model (org role types), docs, openspec deltas.
