# Zitadel + Postgres: external login for Testorama

The complete self-hosting stack in three services: [Zitadel](https://zitadel.com)
as the OIDC identity provider, one Postgres shared by both, and
Testorama logging in through single sign-on instead of local
passwords. It demonstrates the two things a real deployment wires
together — **external OIDC login** and **Postgres as the database** —
on localhost, with demo credentials.

| Service | Where | What |
|---|---|---|
| testorama | http://localhost:8081 | the UI + API (built from the repository Dockerfile) |
| zitadel | http://localhost:8080 | the identity provider, its Console included |
| postgres | — (internal) | one login role + database per service (`initdb/`) |

Linux Docker is assumed (the testorama service uses host networking —
see the note at the end).

## 1. Start the stack

```sh
docker compose up --build -d
```

Testorama comes up with single sign-on **off** — an OIDC client must
be registered at Zitadel first, and Zitadel mints its (random) client
id only when you create it. That registration is the helper's job:

## 2. One-shot SSO setup

```sh
docker compose run --rm sso-setup
```

(or, equivalently: `sh sso-setup.sh` from this directory — it wraps
the same service and additionally writes `.env`)

The helper does the one-time Zitadel setup through the API with fixed
defaults, no prompts: org `testorama`, project `testorama`, OIDC app
`testorama-web` (public client, PKCE, development mode for the
plain-http localhost redirect), and the human user `dev` — with a
generated password **printed once**. It authenticates as the
`testorama-setup` service user that Zitadel provisioned on its first
start (`zitadel-steps.yaml` sets that up; its personal access token
lands in the `zitadel-setup` volume — no Console clicking, no admin
password on the wire). Re-runs are idempotent: everything that exists
is reused, and an existing user's password is never changed.

`sh sso-setup.sh` also writes `.env` next to the compose file with
both single sign-on knobs (the both-or-neither pair from boot):

```sh
TESTORAMA_OIDC_ISSUER_URL=http://localhost:8080
TESTORAMA_OIDC_CLIENT_ID=<the helper printed it>
```

Then recreate testorama so it boots with SSO on:

```sh
docker compose up -d testorama
```

## 3. Create the matching Testorama user

SSO maps onto an **existing** account, pinned by verified email —
there is no auto-provisioning (unless `TESTORAMA_OIDC_AUTO_CREATE_USERS=true`
is set; an empty install still never gets its first account that way).
On the empty install the first user
you create becomes `instance_admin` and owner of the default org, so
one account is all the setup needs (no password: this principal only
ever acts through the identity provider). The helper prints this
ready to paste:

```sh
curl -X POST http://localhost:8081/api/v1/admin/users \
  -H "Authorization: Bearer change-me-before-anything-real" \
  -H "Content-Type: application/json" \
  -d '{"login":"dev","email":"dev@example.test"}'
```

The email must match the Zitadel user's verified email exactly (the
first login binds the issuer's subject to this account; later logins
follow that binding, so an email change at the IdP can never silently
remap SSO onto another account).

## 4. Log in

Open http://localhost:8081 — with single sign-on on, the login page
**redirects to Zitadel automatically**. Sign in as the helper's user
(`dev` + the password it printed; a one-time two-factor offer may
appear — **Skip** is fine for the demo) → back in Testorama, signed
in. The Zitadel login (its own page, asking the IdP's credentials)
and the Testorama session (a Testorama bearer) are two different
things — you only see the Zitadel form during the redirect; inside
Testorama you are just signed in. A local password form stays
reachable at `http://localhost:8081/login?local=1` while local
password logins exist.

### If your stack predates the helper

The `testorama-setup` service user and its token are provisioned at
Zitadel's FIRST start only. A stack first started before this helper
existed has no token; the helper will say so. For a demo stack,
recreate it fresh: `docker compose down -v && docker compose up --build -d`
(this wipes the demo stack's data), then run the helper.

## Why testorama uses host networking

The single sign-on issuer is `http://localhost:8080`, and Testorama's
config law accepts plain-`http` issuers **only on loopback hosts** —
so the issuer hostname must stay `localhost`. But a container on a
compose bridge network resolves `localhost` to *itself*, never to the
published Zitadel port, while the server process must reach the
issuer's discovery, token and userinfo endpoints itself. Host
networking resolves that: the server binds the host loopback
directly (`127.0.0.1:8081` — tighter than a published 0.0.0.0 port),
and `localhost:8080` reaches Zitadel's loopback-published port. The
cost: Linux-only in practice (Docker Desktop host networking differs),
and one published port for Postgres (`127.0.0.1:5433`, chosen to not
fight a local postgres on 5432).

A real deployment on a domain runs https, uses the issuer
`https://sso.example.com`, keeps every service on the compose
network, and needs none of this.

## Before anything real

- `ZITADEL_MASTERKEY` (in the compose `command`) — generate your own
  32 characters **before first start**; it cannot be changed later.
- **Revoke the setup token**: the `testorama-setup` service user's
  personal access token (in the `zitadel-setup` volume) is an
  IAM_OWNER credential — fine for a demo, not for a real deployment.
  Revoke it in the Console (testorama-setup → Tokens) or remove the
  user once the setup ran, and drop the `--steps` flag + `sso-setup`
  service from the compose file.
- Every password/token in the stack is a demo value: the Postgres
  roles (`initdb/01-roles.sql` + compose), `TESTORAMA_ADMIN_TOKEN`,
  `TESTORAMA_KEY_PEPPER`, and the Zitadel admin login.
- Serve both origins over **https** (set `ZITADEL_EXTERNALDOMAIN` /
  `ZITADEL_EXTERNALSECURE`, drop the app's Development Mode, use an
  https issuer) — `http` issuers are accepted on loopback hosts only.
- Pinned to Zitadel **v3**: from v4 on, the login UI ships as a
  separate container and the minimal single-container setup shown
  here no longer applies.
