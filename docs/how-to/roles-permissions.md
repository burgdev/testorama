# Roles and permissions

Testorama's authorization model has **three planes** — org membership
(who you are in your org), the instance flag (who runs the box), and
scopes (what a token may do). Every request is checked in one
middleware against this model; handlers never decide access.

## The three planes

| Plane | Carried by | Decides |
| --- | --- | --- |
| **1. Org membership** — `org_members.role` | every user (login requires an active membership) | your default role across EVERY project of your org; governance powers |
| **2. Instance admin** — `users.instance_admin` | zero or more users (the operations flag) | instance config (SMTP, storage, license), API keys, audit, global user operations — **never** org test content |
| **3. Scopes** — `resource:action` | API keys and PATs | exactly what a token may call; keys are org-bound and never work across orgs |

## Plane 1 — the org roles (the GitLab-style ladder)

Every user is a member of exactly one org (multi-org lands later; the
schema is ready). The membership role is the **default across all org
projects**; a per-project override (the `user_/group_project_roles`
tables) can only **raise** it:

> Effective role = max(org role, project override)

| Org role | Can | Cannot |
| --- | --- | --- |
| **Owner** | everything: assign admins/owners, all content, all governance | touch the instance plane (SMTP, keys, license) |
| **Admin** | members, groups, org settings (org email, OIDC, retention, analytics, the `sharing.public` toggle) | read ANY test content — **governance blind by default**; grant a project role when diagnosis is needed |
| **Maintainer** | create projects, project settings, imports, schedules, publish org-shared dashboards and filters | manage members or org settings |
| **Developer** | upload-run lanes aside: triage, defects, requirements, cases, comments, personal dashboards and filters | project settings, shared publishes |
| **Viewer** | read everything visible | write anything |

Notes on the ladder:

- **Admin and Maintainer are different planes, not rungs.** An admin is
  not "above" a maintainer in content terms — the admin reads *nothing*;
  the maintainer governs nothing.
- The content ladder for overrides: `viewer → developer → maintainer`;
  a project-`admin` override is the everything-rung **within that one
  project** (its wildcard covers project routes only, never the
  instance plane); `service` is scope-based and never joins the ladder.
- `developer` is the rename of the pre-1.0 `editor` role (GitLab muscle
  memory — same bundle, honest name).
- **Standing filters** apply to managed viewers; org maintainers and
  owners bypass them (managers must see what they configure). A
  content-blind org admin never bypasses anything.

### Who may assign org roles

| Caller | May assign |
| --- | --- |
| Instance admin (operator token or the flag) | anything — **every membership write lands in the audit log** (`user.orgrole.set`); nothing mints silently |
| Org owner | anything |
| Org admin | `viewer`, `developer`, `maintainer` |
| Anyone else | nothing (the route refuses before the ladder runs) |

An org never loses its last active owner: the final self-demotion
refuses with 409. Suspending a membership (`disabled`) closes the
member's org reach and their login — see below.

The same ladder governs EVERY user-management mutation, not just the
role write — and it weighs the TARGET's current rank as well as the
value being written: an org admin can never patch (password reset,
disable, rename), suspend or delete an owner, an admin-level member or
an `instance_admin` user; those are owner/instance-plane operations.
Creating a user is an org-role assignment in disguise (admins mint ≤
maintainer; the `instance_admin` flag is the instance plane's alone),
and the last-owner 409 covers every owner-removing path: role
demotion, membership suspension, user disable and delete. Machine
tokens (PATs, API keys) act at their CREATOR's ladder — a token never
exceeds its minter; operator-issued keys are the instance plane.

### Membership is the door

- Every user carries a membership row in their home org (created with
  the user; pinned by the migration-stamp gates).
- **Login requires an active membership**: a wrong-org hint, a missing
  row or a suspended row all fail byte-identically to *no such user* —
  no enumeration oracle, body or timing.
- The `instance_admin` flag survives a suspension (the operations plane
  keeps working) but reads no org content — org data is reachable only
  through visible, audited membership.

## Plane 2 — the instance admin

The renamed `users.instance_admin` flag (was `is_admin`) is the
operational superuser: instance settings, config, keys, audit, plugins,
storage usage, and global user operations. There is **no separate
superuser** above it. It is explicitly *not* a content pass:

- An instance admin without org membership reads no projects, runs or
  dashboards (the routes answer the same no-leak refusals as for any
  non-member).
- With a membership, they read exactly what that role reads — visibly,
  through the membership everyone can audit.

### The self-hosted first-user story

On an **empty install**, the first user you create is forced to
`instance_admin` **and** owner of the default org — one account, zero
ceremony, everything on. The second user onwards is created exactly as
requested (default org role: `viewer`).

```sh
# first boot: create the boss (the admin token also works, but this
# account is YOURS: a login, a password, an audit identity)
curl -X POST http://localhost:8080/api/v1/admin/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{"login":"tobias","password":"…"}'
# → instance_admin: true, org_role: "owner"
```

## Plane 3 — scopes (keys and PATs)

Unchanged: keys carry explicit `resource:action` sets, are minted
org-bound, and never work across orgs. Personal access tokens are
capped at mint to the minter's own effective access — now including
their org bundles (an org-wide PAT of a viewer is a read-only agent key
by construction). The API-key role names (`viewer`, `triager`,
`editor`, `admin`) are UI sugar over scope sets and keep their
pre-RBAC spelling; the *project/org* ladders say `developer`.

## Org settings and the public-dashboard tier

Org-governed settings (org email, OIDC binding, retention, the
analytics toggle) live in the per-org `org_settings` KV. The
`sharing.public` org setting gates the **public dashboard tier**
(per-dashboard visibility private → org → public): publishing to public
additionally requires an org admin or owner and the setting enabled —
it defaults **off**; absence means off. The public tier itself ships
with the dashboards slice E; this page documents the setting that
gates it.

## API surface

- `POST /api/v1/admin/users` — takes `org_role` (default `viewer`) and
  `instance_admin`
- `GET /api/v1/me` — answers `instance_admin`, `org_role` and the org
  bundles (the deprecated `global_admin`/`is_admin` mirrors remain
  until the web UI migrates)
- `PUT /api/v1/admin/users/{id}/org-role` — the membership seam:
  `{"role": "…"}` and/or `{"disabled": true}`; ladder-enforced, always
  audited
