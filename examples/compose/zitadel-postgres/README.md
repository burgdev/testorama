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
docker compose up --build
```

Testorama comes up with single sign-on **off** — an OIDC client must
be registered at Zitadel first, and Zitadel mints its (random) client
id only when you create it.

## 2. One-time Zitadel setup

Open http://localhost:8080 and sign in to the Console as
`zitadel-admin@zitadel.localhost` / `Password1!` (Zitadel's documented
default; change it in the Console for anything non-demo).

1. **Projects → New** — name it `Testorama`.
2. In the project: **New Application → Web**, name it `testorama`.
3. Authentication method: **PKCE** — a public client, no secret,
   which is exactly what Testorama expects.
4. Redirect URI (the browser returns here after login):

   ```
   http://localhost:8081/api/v1/auth/oidc/callback
   ```

5. Enable **Development Mode** for the application — it permits
   plain `http://` redirect URIs, which localhost needs (a real
   deployment runs https and leaves it off).
6. **Create**, then copy the generated **Client ID**.

Then create the human who will log in: **Users → Add Human** — a
username (e.g. `dev`), a password, and **Email verified** checked
(Testorama's first SSO login refuses unverified emails by design).

## 3. Wire Testorama to Zitadel

Next to the compose file, create `.env` with both single sign-on
knobs — they are a both-or-neither pair at boot:

```sh
cat > .env <<'EOF'
TESTORAMA_OIDC_ISSUER_URL=http://localhost:8080
TESTORAMA_OIDC_CLIENT_ID=<paste the Client ID here>
EOF
docker compose up -d testorama   # recreate with SSO on
```

## 4. Create the matching Testorama user

SSO maps onto an **existing** account, pinned by verified email —
there is no auto-provisioning. On the empty install the first user
you create becomes `instance_admin` and owner of the default org, so
one account is all the setup needs (no password: this principal only
ever acts through the identity provider):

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

## 5. Log in

Open http://localhost:8081 → **Continue with single sign-on** →
Zitadel's login page (the Zitadel username + password; a one-time
two-factor offer may appear — **Skip** is fine for the demo) → back
in Testorama, signed in. Local password login stays available for
users that have one.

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
- Every password/token in the stack is a demo value: the Postgres
  roles (`initdb/01-roles.sql` + compose), `TESTORAMA_ADMIN_TOKEN`,
  `TESTORAMA_KEY_PEPPER`, and the Zitadel admin login.
- Serve both origins over **https** (set `ZITADEL_EXTERNALDOMAIN` /
  `ZITADEL_EXTERNALSECURE`, drop Development Mode, use an https
  issuer) — `http` issuers are accepted on loopback hosts only.
- Pinned to Zitadel **v3**: from v4 on, the login UI ships as a
  separate container and the minimal single-container setup shown
  here no longer applies.
