# Authentication

Auth modes, user login, the role model for what people see, and
optional single sign-on (OIDC) on top. The fastest path from a fresh
install to a working team setup (auth on, first user, a CI key) is
[Set up for your team](set-up-for-your-team.md); this page is the
full reference.

## Server auth modes

- `none`: the loopback default (the anonymous visitor carries
  everything)
- `single-admin`: one bearer token (`TESTORAMA_ADMIN_TOKEN`), with an
  optional anonymous viewer
- `keys`: named API keys with scopes, per project or org-wide

`none` on a non-loopback bind is refused at boot. In order of
preference: enable real auth; keep the bind loopback behind a proxy;
or opt in explicitly (`TESTORAMA_AUTH_INSECURE_BIND=1`, boot warning)
for trusted networks. Agents and CI use keys or PATs in every mode:
[Use the API](../developers/api.md).

## Users and login

Named users log in with a password (bcrypt at rest) and get a bearer
token (30 days default; sessions listable and revocable):

```sh
curl -s -X POST "$API/api/v1/auth/login" -H "Content-Type: application/json" \
  -d '{"login":"dev.one","password":"…","session_name":"laptop"}'
```

Unknown login, wrong password, and disabled account answer the same
401 at the same cost; no oracle which part failed. The CLI wraps the
flow (`testo login` / `logout` / `whoami`). A user with no active org
membership cannot log in: membership is required.
Personal access tokens (`POST /api/v1/me/tokens`) are capped at
mint to your own scopes (a viewer's PAT is read-only, always) and
are the natural agent credential ([MCP](../developers/mcp.md)).

Every mint (`POST /api/v1/admin/keys`, `POST /api/v1/me/tokens`)
answers the new key under `data` with its plaintext token beside it, as
`data.token`; the top-level `token` carries the same value for older
clients and is removed in the first release cut on or after 2027-02-15.
The token is shown exactly once: store it now ([Set up for your
team](set-up-for-your-team.md#3-mint-a-key-for-ci)).

## The three permission layers

| Layer | Carried by | Decides |
| --- | --- | --- |
| Org membership role | every user | your default role across every org project |
| Instance admin flag | some users | instance config, keys, audit; never org content |
| Scopes | API keys and PATs | exactly what a token may call |

**Org roles**, most to least (per-project overrides, direct or via a
group, can only raise the floor): **owner** (everything, including
assigning admins/owners); **admin** (members, groups, org settings;
reads no test content by default); **maintainer** (create projects,
project settings, shared dashboards); **developer** (triage, defects,
requirements, cases, personal views); **viewer** (read only).

Project overrides: `viewer → developer → maintainer → admin` (the
everything-rung within that project only); `service` is a narrow
write bundle for machines. Effective role = max(org role, overrides).
A **standing filter** (an RSQL predicate on a group's or user's
project assignment) bounds what a member *sees*: ANDed onto every
read, fail-closed, bypassed by maintainers and owners.

**The instance admin flag** is the operations layer, never a content
pass. On an empty install, the first `POST /api/v1/admin/users` you
make is forced to instance admin and owner of the default org
(`instance_admin: true, org_role: "owner"`). Users, groups, and assignments are managed through the admin API
(`users:` / `groups:` scopes, every mutation audited); promotion
checks the target's rank, and an org never loses its last active
owner. `GET /api/v1/me` answers profile, groups, and per-project
access.

## Single sign-on (OIDC)

Any OIDC issuer (Zitadel, Keycloak, Authentik, Dex, Okta, Entra) works
by configuration: public client, PKCE, no client secret anywhere, off
by default. Both knobs together or neither:

- `TESTORAMA_OIDC_ISSUER_URL` / `oidc_issuer_url`: the issuer base
  URL (realm paths fine)
- `TESTORAMA_OIDC_CLIENT_ID` / `oidc_client_id`: the client id at the
  issuer
- `TESTORAMA_OIDC_SCOPES` / `oidc_scopes`: requested scopes
  (default `openid,profile,email`)

Register a web app with **authorization code + PKCE** and the
redirect URI `https://your-host/api/v1/auth/oidc/callback`. Identity
maps onto **existing accounts, pinned by subject**: the first login
binds the issuer's subject to the account whose verified email
matched; later logins follow that binding (an email change at the
IdP can never silently remap SSO).

With SSO configured, the login page **redirects to the issuer
automatically**: `GET /login` answers a 302 into the OIDC flow
(state + PKCE) instead of rendering the local form first. The
redirect target comes from the configured issuer only, never from
the request. The local password form stays reachable at `/login?local=1`
while local password logins exist; with only SSO available there is
no local form at all.

**The sign-in state.** Each sign-in round-trip — the PKCE verifier, the
redirect URI, the next path, the issuer — is a row in the database,
written when the sign-in starts and deleted when the issuer's callback
consumes it (single-use by deletion, so a replay is refused). Any replica
finishes a sign-in another replica started: **single sign-on needs no
session affinity** at two or more replicas. A flow is redeemable for ten
minutes at most; a row no callback consumed is swept by the next start. The
verifier is sealed at rest with a key derived from `TESTORAMA_KEY_PEPPER`
and never logged — with more than one replica every replica runs the
same pepper, already the sessions' law ([Kubernetes](kubernetes.md#replicas)).
The hosted MCP endpoint keeps its sessions in the database too, so
neither needs session affinity at two or more replicas.

### The Zitadel walkthrough

The compose stack in `examples/compose/zitadel-postgres/` is this
section, runnable. The server's single sign-on block:

```yaml
--8<-- "examples/compose/zitadel-postgres/compose.yaml:sso"
```

1. `docker compose up --build`; SSO comes up off (Zitadel mints its
   client id only when you create it).
2. One-shot setup, no Console clicking:
   `docker compose run --rm sso-setup` (from the stack directory,
   `sh sso-setup.sh` also writes `.env` with both knobs). The helper
   registers org/project/app with fixed defaults (public client,
   PKCE, development mode for the plain-http redirect) and the first
   human user with a generated password printed once; it
   authenticates as a first-boot service user whose token Zitadel
   provisioned into a volume; re-runs reuse whatever exists.
3. Recreate testorama with SSO on (`docker compose up -d testorama`;
   the helper wrote `.env` with `TESTORAMA_OIDC_ISSUER_URL=http://localhost:8080`
   plus the minted Client ID).
4. Create the matching Testorama user with the same admin call, email
   identical to the Zitadel user's verified email, no password:
   `-d '{"login":"dev","email":"dev@example.test"}'` (the first user
   on an empty install becomes instance admin).
5. Open `http://localhost:8081`: the login page **redirects to
   Zitadel automatically** when SSO is on; the Zitadel credentials
   sign you straight back in (the local password form stays at
   `/login?local=1` while local password logins exist).

Host networking exists because plain-http issuers are accepted on
loopback hostnames only; a real https deployment needs none of it.
Demo credentials throughout; the README lists what to change.

### Accounts created at first sign-in, roles from claims

Off by default: with none of the keys below set, a login still needs
an administrator's account (the law above). Turn on just-in-time
creation and the identity provider becomes the source of accounts —
and, with the role map, of the home-org role:

| `[auth]` key | Environment | Default | What it does |
| --- | --- | --- | --- |
| `oidc_auto_create_users` | `TESTORAMA_OIDC_AUTO_CREATE_USERS` | `false` | create the account at a subject's first sign-in, when a **verified** email no account carries |
| `oidc_roles_claim` | `TESTORAMA_OIDC_ROLES_CLAIM` | *(off)* | the userinfo claim holding roles or groups (a flat list of strings) |
| `oidc_org_role_map` | `TESTORAMA_OIDC_ORG_ROLE_MAP` | *(off)* | `pattern=role` entries, globs allowed (`*`, `?`), **first match wins**; setting it turns the role sync on |
| `oidc_default_role` | `TESTORAMA_OIDC_DEFAULT_ROLE` | `viewer` | the role when no entry matches, and of a created account while the map is off |
| `oidc_require_claim` | `TESTORAMA_OIDC_REQUIRE_CLAIM` | *(off)* | only subjects whose claim carries this exact value may sign in |
| `oidc_takeover_existing` | `TESTORAMA_OIDC_TAKEOVER_EXISTING` | `false` | apply the map to accounts that existed before it was turned on |

Every key is checked at boot: a malformed map (an entry without `=`, an
unknown role, an empty entry — a trailing comma is one — or a pattern
written twice) fails the start naming the key and the entry, never a
sign-in; each key needs the single sign-on pair; the map and the
required value need the claim; the take-over flag needs the map.

**What a first sign-in creates.** The login comes from
`preferred_username` (lowercased; when that is not a login handle —
Zitadel's is often email-shaped — the email's local part is used; when
neither is a handle, or the login is taken, no account is made: an
administrator pre-creates it with that verified email and the email
binding above links it). The display name comes from `name` (cut at 128
characters), the email is stored in its canonical form, the account
joins the default organization with the default role or the mapped one,
carries **no password** and **never the instance-admin flag**. An empty
install never gets its first account this way: the first account is the
administrator's (`POST /api/v1/admin/users`, see
[Set up for your team](set-up-for-your-team.md)). A disabled account, a
duplicate email and an unverified email are refused exactly as before;
an issuer allowed to omit `email_verified` (the opt-in above) may
create accounts too — a creation-time trust as much as a mapping-time
one.

**The role sync.** With the map set, every sign-in — a creation, a
first binding, a returning subject — derives the role from the claim:
the entries in the order written, the first whose pattern matches any
value wins (`*` spans any characters, `?` one; the match is
case-sensitive); no match gives the default role. Three laws keep an
administrator's decisions safe:

- **The hand is sticky.** Once an administrator changes an account's
  org role by hand, the map leaves that role alone — whatever it derives
  — until an administrator sets it back to the role the map last
  applied (the last `user.oidc.role` audit row's value). Both steps are
  audited (`user.oidc.role.released`, `user.oidc.role.resumed`).
- **Pre-existing accounts are named, not changed.** An account that
  existed before the map was turned on gets one
  `user.oidc.role.deferred` audit row per sign-in naming what the map
  would give; `oidc_takeover_existing=true` applies it. Accounts the
  first sign-in itself created follow the map at once. **Give your
  administrators their mapped group before you turn the map on.**
- **An absent claim changes nothing.** When the claim is missing from
  the identity provider's answer (a mistyped claim name, a failed
  Zitadel action — and, with the action script below, a user left with
  no role at all: it sends no claim), no role moves and one
  `user.oidc.role.absent` row names it; only an explicitly empty list gives the
  default role. Gate such users with `oidc_require_claim` — a restriction
  that stands on its own: it never depends on the role map, and only
  unsetting the key turns it off.

The map never writes the instance-admin flag, never lifts a suspended
membership, never demotes the organization's last owner (that sign-in
succeeds with the role unchanged and a `user.oidc.role.refused` row,
repeated until a second owner exists), and never touches project roles,
groups, space grants or the subject binding. The required claim is a
login gate: a removed group refuses the next sign-in; live sessions are
not revoked.

**The audit actions:** `user.oidc.create` (a created account),
`user.oidc.role` (a role the map changed), `user.oidc.role.refused`,
`.released`, `.resumed`, `.deferred`, `.adopted` (a pre-existing account
whose role already matched, under the take-over flag) and `.absent`.
Every refusal lands the browser on the same `no-account` message (no
account oracle); the cause is in the server log and in the reason on the
`user.login.failed` audit row.

#### The Zitadel walkthrough with roles

1. **Roles as the claim's values.** In the project (Console → the
   project → *Roles*), create the role keys `platform-admin`,
   `team-<name>-admin` and `team-<name>-dev` — the role's *Key* is the
   value the claim carries. Under the project's settings check *Assert
   roles on Authentication*.
2. **Authorizations.** Grant each user their role(s) (*Authorizations* →
   *New* → the user → the role). Put your administrators into
   `platform-admin` **before** you turn the map on (the take-over law
   above).
3. **The claim.** *Actions* → *New action* named `groupsClaim`, with
   Zitadel's own example below; check **Allowed To Fail** (a user
   without a role must still sign in). Then *Actions* → *Flows* →
   *Complement Token* → *Add trigger* on **both** *Pre userinfo
   creation* and *Pre access token creation*, attaching `groupsClaim`.
   Testorama reads the claim from the userinfo endpoint.

   ```js
   function groupsClaim(ctx, api) {
     if (ctx.v1.user.grants === undefined || ctx.v1.user.grants.count == 0) {
       return;
     }
     let grants = [];
     ctx.v1.user.grants.grants.forEach((claim) => {
       claim.roles.forEach((role) => {
         grants.push(role);
       });
     });
     api.v1.claims.setClaim("groups", grants);
   }
   ```

4. **The server.** Beside the pair from the walkthrough above:

   ```sh
   TESTORAMA_OIDC_AUTO_CREATE_USERS=true
   TESTORAMA_OIDC_ROLES_CLAIM=groups
   TESTORAMA_OIDC_ORG_ROLE_MAP=platform-admin=owner,team-*-admin=maintainer,team-*-dev=developer
   TESTORAMA_OIDC_DEFAULT_ROLE=viewer
   # TESTORAMA_OIDC_REQUIRE_CLAIM=testorama-users   # only that group may sign in
   ```

   Restart. The boot line `oidc role sync on` says whom the map reaches;
   the administration area's audit log shows every creation and every
   role change.
5. **Sign in.** A colleague's first sign-in creates their account with
   the mapped role. Remove them from a team at Zitadel and their next
   sign-in drops the role — unless that was their last role (the third
   law above). Accounts you made by hand before are only
   named in the audit until you set `TESTORAMA_OIDC_TAKEOVER_EXISTING=true`
   — or set each role by hand to the map's value, which hands it back.

The action script is Zitadel's example as its Actions documentation and
the Argo CD guide reproduce it (read on 2026-12-18); check your Zitadel
version's Actions reference for the names it exposes.
Issuer access tokens work directly (resource-server mode):
[LLM agents](../developers/mcp.md#single-sign-on-and-issuer-tokens).
