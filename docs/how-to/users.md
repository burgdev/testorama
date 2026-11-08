# Users, groups, and roles

Testorama's people layer: named users log in with a password (bcrypt at
rest) and carry an **org membership role** (the default across every
org project — see [Roles and permissions](roles-permissions.md)) plus
optional **per-project overrides** — assigned either directly or
through a **group**. A role is a scope bundle; the server enforces
resource:action scopes in one middleware for every request, exactly like
it does for API keys.

| Project-override role | Gets (scope bundle) |
| --- | --- |
| `viewer` | all `*:read` within the project |
| `developer` | viewer + triage (defects, links, requirement links) + personal saved filters (the pre-1.0 `editor`, renamed) |
| `maintainer` | developer + project settings (imports, requirements config, trackers, label registry, group/project saved filters) — bypasses standing visibility filters (managers must see what they configure) |
| `admin` | maintainer + every scope **within the assigned projects** — the wildcard covers project routes only; the no-project admin plane needs the `instance_admin` flag |
| `service` | narrow write scopes for machine principals (`results:write`, `testruns:write`, `imports:write`, `uploads:read` for the batch-status poll) — the API-key model formalized; no read wildcard |

Effective access in a project = **max(org role, union of the user's
groups' roles there plus their direct role)** — the org role is the
default floor (every member is at least a viewer of their org's
projects), overrides only raise. A user with **no active membership**
sees nothing and cannot log in (membership is the door — suspensions
fail login byte-identically to *no such user*). The `instance_admin`
user flag (renamed from `is_admin`) is the operations plane — instance
config, keys, audit, global user operations — and is **never** a
content pass: org data is reachable only through visible, audited
membership. The project `admin` **override** is not that flag: its
wildcard is bounded by the assignment — full power on project routes
inside the assigned projects, never the no-project admin plane
(`/api/v1/admin/*`, `/api/v1/settings`, …), which only the flag (or an
admin-issued global key) opens. A PAT minted by a project-admin
inherits the same boundary.

Standing filters (what a member *sees* in a project, e.g. group
`im910` → `label.platform == im910`) are stored with the assignment rows
and land with the visibility change — the columns and the API field exist
today, validated as RSQL at write time; enforcement is not wired yet.

## Log in

Login is a bearer-token flow — no cookies, no CSRF surface, consistent
with the key model. The token is minted once, hashed at rest like an API
key, and lives 30 days by default (logout and password changes revoke
early):

```sh
curl -s -X POST "$API/api/v1/auth/login" -H "Content-Type: application/json" \
  -d '{"login":"dev.one","password":"…","session_name":"laptop"}'
# → {"token":"tor_…","expires_at":1796295389591,"user":{…}}
```

Send it as `Authorization: Bearer tor_…` on every call. Brute force is
bounded by a per-IP login cap (10/min) plus the bcrypt cost; unknown
login, wrong password, disabled account, and no-password-set all answer
the same 401 at the same bcrypt-shaped cost — no oracle which part
failed. The cap is per instance (an in-memory bucket, the tracker-webhook
posture): a multi-replica deployment effectively allows N×10/min per
client IP — it is a flood guard, not a lockout policy.

The CLI wraps the whole flow — `testo login` prompts, exchanges and
stores URL + token (`--pat NAME` mints a long-lived personal token
instead); every command then resolves flag > env > `[cli]` > the stored
login, `testo logout` clears it, `testo whoami` shows the resolved
identity. See [the CLI how-to](cli.md#log-in-once-testo-login).

Self service:

```sh
curl -s "$API/api/v1/me" -H "Authorization: Bearer $TOKEN"
#   → your profile, groups, and effective per-project access
#     (roles, scopes, and whether a visibility boundary applies)
curl -s "$API/api/v1/auth/sessions" -H "Authorization: Bearer $TOKEN"
curl -X DELETE "$API/api/v1/auth/sessions/{id}" -H "Authorization: Bearer $TOKEN"
curl -X POST "$API/api/v1/auth/logout" -H "Authorization: Bearer $TOKEN"
curl -X PUT "$API/api/v1/me/password" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"current_password":"…","new_password":"…"}'
```

A password change keeps the session you used to change it and revokes
every other device. An admin reset (below) revokes all of them.

In `auth.mode none` there is no login surface (503): the loopback-guarded
anonymous principal already carries everything. Deployments that keep
auth in the proxy (forward-auth / OIDC ahead of Testorama) keep using
that mode — unchanged by this change.

## Manage users and groups (admin)

The management API needs `users:` / `groups:` scopes — the admin token
carries them; `read:*` never unlocks them:

```sh
ADMIN="Authorization: Bearer $ADMIN_TOKEN"

# Users
curl -X POST "$API/api/v1/admin/users" -H "$ADMIN" -H "Content-Type: application/json" \
  -d '{"login":"dev.one","display_name":"Dev One","email":"dev@example.test","password":"…"}'
curl -X PUT "$API/api/v1/admin/users/{id}" -H "$ADMIN" -H "Content-Type: application/json" \
  -d '{"disabled":true}'        # or is_admin, email, display_name,
                                # or "password" for an admin reset
                                # (reset revokes all sessions; disable
                                # revokes sessions AND the user's PATs;
                                # delete revokes both too; revocation
                                # is terminal, re-enabling resurrects
                                # nothing)

# Groups + membership
curl -X POST "$API/api/v1/admin/groups" -H "$ADMIN" -H "Content-Type: application/json" \
  -d '{"name":"platform","description":"the platform crew"}'
curl -X POST "$API/api/v1/admin/groups/{gid}/members/{uid}" -H "$ADMIN"

# Per-project role assignment (group lane and direct user lane)
curl -X PUT "$API/api/v1/admin/groups/{gid}/roles/{project}" -H "$ADMIN" \
  -H "Content-Type: application/json" \
  -d '{"role":"developer","standing_filter":"label.platform == im910"}'
curl -X PUT "$API/api/v1/admin/users/{uid}/roles/{project}" -H "$ADMIN" \
  -H "Content-Type: application/json" -d '{"role":"maintainer"}'
```

Logins normalize to lowercase (`Dev.One` → `dev.one`); a user created
without a password cannot log in at all (service accounts, or principals
that only ever act through an identity provider in front of the server).

Every management action is audited (`user.create`, `group.role.set`,
`user.login`, …) in the admin audit log, including failed logins.

## Roles in practice

- A **viewer** in project `alpha` reads everything in `alpha`; project
  `beta` answers 404 — "no access" and "does not exist" are
  indistinguishable, same as for keys.
- A **developer** files defects and links requirement coverage but cannot
  touch project settings — the write answers 403 *naming the missing
  scope*.
- A **service** user runs the whole CI lane — create testRun, post
  results, remote imports, poll the batch status
  (`GET /api/v1/uploads/{id}`), finish — but reads nothing else: the
  bundle's only read scope is that poll. Own-run reads arrive with the
  visibility change; until then use a key or a viewer role for reads.
- A **maintainer** configures the project (imports, trackers, label
  registry) and **bypasses standing filters** — managers must see
  everything they configure.
- API keys are unchanged: same scopes, same middleware, same project
  isolation. Users and keys coexist; keys remain the machine default.

## Standing filters (row-level visibility)

A standing filter is an RSQL predicate stored on a group's (or user's)
project-role assignment that defines what its members **see** in that
project — enforced server-side inside the query plane, never as UI
prefill. Crafted RSQL cannot escape it: the boundary ANDs onto every
compiled read (an AND on a WHERE cannot be widened by the
user-supplied branch).

```sh
# The im910 crew sees only their platform in alpha
curl -X PUT "$API/api/v1/admin/groups/$GID/roles/alpha" \
  -H "Authorization: Bearer $ADMIN" -H "Content-Type: application/json" \
  -d '{"role":"viewer","standing_filter":"label.platform == im910"}'

# A member of im910 AND elara groups sees the UNION; a DIRECT user
# predicate ANDs on top (label.platform == im910 AND lifecycle == finished)
curl -X PUT "$API/api/v1/admin/users/$UID/roles/alpha" \
  -H "Authorization: Bearer $ADMIN" -H "Content-Type: application/json" \
  -d '{"role":"viewer","standing_filter":"lifecycle == finished"}'
```

Effective visibility for a non-maintainer = `(OR of the user's groups'
standing predicates) AND (the user's own predicate) AND (the explicit
query)`. No predicates stored → no restriction (the default).

- **Enforced surfaces**: testrun lists/groups, detail reads, results,
  the results tree, cases + case history, facets, properties,
  suggestions (autocomplete), CSV exports, the triage queue and
  defects, SSE event streams (per frame, re-resolved within the 15 s
  standing-cache window — a boundary granted or tightened mid-stream
  takes effect without a reconnect), the report viewers and attachment
  listings, requirements coverage (counts, linked-case lists, the
  traceability matrix and its CSV, and link writes — an invisible
  case answers like a missing one), the metric registry/series/charts
  (per-run points, run summaries and run-level deltas stay inside the
  boundary), notification delivery (a subscription's audience must see
  the event's run — invisible events skip with a `notify.skipped`
  audit row), and fresh state-snapshot exports. An invisible row
  answers the same 404 as a missing one — no existence oracle.
- **Fail-closed**: a stored predicate that no longer parses or compiles
  refuses reads with a named `visibility-invalid` error — the boundary
  never degrades to "no boundary". Write-time validation makes this a
  should-never; enforcement refuses regardless.
- **Bypass**: any effective maintainer/admin role (or the global-admin
  flag) in the project sees everything; API keys, PATs and the admin
  token carry no boundary by design (machine principals have no
  group/user identity).
- **Honest UI**: list envelopes carry `page.visibility_active: true`
  when a boundary shaped the response (totals are always post-AND);
  `GET /api/v1/me` lists each project's standing filters and bypass
  flag; the autocomplete surfaces your boundary read-only
  (`standing-filter` suggestions — visible, never editable).
- **Snapshot exports are views under a boundary**: a fresh
  `GET …/snapshot` from a bounded viewer ships only the state their
  boundary admits (defects + links + scopes, mutes and tracker issues
  tie to visible runs/cases, matching the gated list endpoints), while
  the config-plane sections (settings, filters, templates, trackers)
  stay whole — they carry no run rows by design. The stored lanes
  (`?stored=1`, `?version=N`) and `?store=1` refuse (403) under a
  boundary: stored documents are complete DR artifacts, and persisting
  a bounded view would write a silently partial state version — ask a
  maintainer for state documents.
- **Failures that are honest holes by design**: `/files/{ref}` object
  reads stay capability-scoped (refs are unguessable storage hashes,
  not run-linked paths) and the Prometheus metrics plane stays
  token-scoped ops data. Standing-filter predicates themselves
  are RSQL over the testRun grammar (`label.*`, `lifecycle`, `verdict`,
  `start`, counters — same vocabulary as `?filter=`).

## Saved filters: personal, group, project — and your own favorites

Saved filters carry a **scope**: `personal` (owner only), `group`
(members of one group), `project` (everyone in the project). Existing
rows stay project-visible; new saves default to **personal**.

```sh
# Anyone with filters:write (developer+) saves personal filters
curl -X POST "$API/api/v1/projects/alpha/filters" -H "Authorization: Bearer $EDITOR" \
  -H "Content-Type: application/json" \
  -d '{"name":"my flaky view","filter":"flaky=ge=1","scope":"personal"}'

# Group/project scopes are maintainer+ (refused 403 for developers,
# never silently downgraded)
curl -X POST "$API/api/v1/projects/alpha/filters" -H "Authorization: Bearer $MAINT" \
  -H "Content-Type: application/json" \
  -d '{"name":"crew view","scope":"group","groupId":"'$GID'","filter":"lifecycle == finished"}'
```

- **Favorites are per viewer** — favoriting a shared filter is a
  personal act: your `favorite` toggle writes your own row, everyone
  else's view is untouched.
- Editors edit/delete their own personal filters; group/project
  filters (and re-scoping) are maintainer-curated. Invisible filters
  answer 404 — never an oracle on what others saved.
- Autocomplete surfaces YOUR favorites inline (kind `saved-filter`).

## Personal access tokens (PATs)

Any login session can mint its own API key — for `testo mcp`, scripts,
CI jobs that shouldn't hold your session. A PAT is an ordinary API key
(hashed at rest, revocable, rate-capped, pinned-version support) with
one rule enforced **at mint time**: its scope set can never exceed your
own effective scopes in every project the token reaches.

```sh
TOKEN=$(curl -s -X POST "$API/api/v1/me/tokens" \
  -H "Authorization: Bearer $SESSION" -H "Content-Type: application/json" \
  -d '{"name":"my laptop"}' | jq -r .token)
curl -s "$API/api/v1/me/tokens" -H "Authorization: Bearer $SESSION"
curl -X DELETE "$API/api/v1/me/tokens/{id}" -H "Authorization: Bearer $SESSION"
```

- Omitted `scopes` = *exactly as capable as you* across the token's
  projects (the intersection of your roles there — a viewer's PAT is a
  read-only key by construction).
- Named `scopes` beyond your own access refuse with a 400 naming the
  scope — never a silent clamp.
- `projects` narrows to a subset of your assigned projects; foreign
  projects refuse.

A later role demotion narrows YOU immediately; the PAT never held more
than you did when you minted it. Disabling or deleting your account
revokes your PATs outright (each with a `pat.revoke` audit row naming
the cause) — a dead account's machine credentials do not outlive it. Admins see every PAT in the ordinary
keys admin list (created_by `user:<id>` — never the key material), and
every mint/revoke is audited.

**MCP note:** `testo mcp` takes the same Bearer as everything else —
use your login session or a PAT; a read-only PAT is the natural agent
credential (it cannot mutate, by construction).

## Endpoint summary

| Method + path | What |
| --- | --- |
| `POST /api/v1/auth/login` | mint a session (token returned once) |
| `POST /api/v1/auth/logout` | revoke the presenting session |
| `GET/DELETE /api/v1/auth/sessions[/{id}]` | list / revoke own sessions |
| `GET /api/v1/me` | who am I: profile, groups, effective access |
| `PUT /api/v1/me/password` | change own password |
| `POST/GET/DELETE /api/v1/me/tokens[/{id}]` | personal access tokens (capped at your own scopes) |
| `POST/GET/PUT/DELETE /api/v1/admin/users[/{id}]` | user CRUD (admin) |
| `PUT/DELETE /api/v1/admin/users/{id}/roles/{project}` | direct per-project role |
| `POST/GET/PUT/DELETE /api/v1/admin/groups[/{id}]` | group CRUD (admin) |
| `POST/DELETE /api/v1/admin/groups/{id}/members/{uid}` | membership |
| `PUT/DELETE /api/v1/admin/groups/{id}/roles/{project}` | group per-project role + standing filter |
| `GET/POST/PUT/DELETE /api/v1/projects/{p}/filters[/{id}]` | saved filters — `scope`: personal \| group \| project; `favorite` per viewer |
