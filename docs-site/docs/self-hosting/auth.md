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
Issuer access tokens work directly (resource-server mode):
[LLM agents](../developers/mcp.md#single-sign-on-and-issuer-tokens).
