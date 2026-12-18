# Set up for your team

You ran the server once (see [Install](install.md)) and it works. This
page turns that trial into a server a team can share: real login for
people, a key for CI, and one checked upload so you know the whole
chain works before a pipeline depends on it.

Every command below hits the public API, so you can follow along with
curl. The same steps are in the UI under Settings once the first user
exists.

## 1. Turn auth on

Set two environment variables and restart the server:

```console
$ TESTORAMA_AUTH=keys TESTORAMA_KEY_PEPPER=<32+ random chars> \
    ./testorama serve --addr 0.0.0.0:8080
testorama: bootstrap admin token (shown ONCE - store it now): 01M7…AxF3
testorama: serving on http://0.0.0.0:8080 (db=sqlite storage=fs auth=keys)
```

The banner prints the address the listener reports, so on a dual-stack
host the same bind prints `http://[::]:8080` instead of the
`http://0.0.0.0:8080` shown here.

What each part does:

- `TESTORAMA_AUTH=keys` switches from the no-auth trial mode to named
  API keys plus user login. Loopback binds without auth stay fine; a
  network bind without auth is refused at boot.
- `TESTORAMA_KEY_PEPPER` is the secret that protects API keys at rest.
  Without it the server makes one up at boot and keys stop working
  after the next restart (the log says so loudly). Set it once, keep
  it in your secret store, and it never changes again.
- The **bootstrap admin token** is printed to the server log exactly
  once, at the first boot. Copy it now; the server stores only a hash
  and cannot show it again. If you would rather pick the token
  yourself, set `TESTORAMA_ADMIN_TOKEN` before the first boot instead;
  the printed token and that variable are the same thing.

The admin token is a temporary credential for the setup calls below.
It carries full rights, so once users and keys exist you can stop
using it (keep it in a safe place for break-glass access).

## 2. Create the first user

The first user on a fresh install automatically becomes the instance
admin and the owner of the default organization, whatever the request
body says. Make that first user yours:

```console
$ curl -s -X POST "$API/api/v1/admin/users" \
    -H "Authorization: Bearer $ADMIN_TOKEN" -H "Content-Type: application/json" \
    -d '{"login":"alex","email":"alex@example.test","password":"a-long-passphrase"}'
{"data":{"id":"usr_01M7…","login":"alex","instance_admin":true,"org_role":"owner",…}}
```

Log in as that user in the web UI, or from the CLI:

```console
$ testo login
server URL: https://testorama.example.test
login: alex
password: …
logged in as alex
stored a login session "laptop" (kind: session, expires 2026-12-19)
```

From here on, add teammates with the same admin call (later users get
the role you send: `viewer` is the default, `developer` can triage,
`maintainer` can create projects; the full ladder is in
[Authentication](auth.md)). Users can also arrive through single
sign-on instead of passwords.

## 3. Mint a key for CI

CI jobs should not use a person's login. Give the pipeline its own
named key with the one scope an uploader needs, `results:write`:

```console
$ curl -s -X POST "$API/api/v1/admin/keys" \
    -H "Authorization: Bearer $ADMIN_TOKEN" -H "Content-Type: application/json" \
    -d '{"name":"ci-acme","projects":["acme"],"scopes":["results:write"]}'
{"data":{"id":"5089975c…","name":"ci-acme","projects":["acme"],
 "scopes":["results:write"],…,"token":"tor_Eufe…"},
 "token":"tor_Eufe…"}
```

The token appears exactly once, in this response, in two places with
the same value: `data.token` and the top-level `token` (kept for older
clients; it is removed in the first release cut on or after
2027-02-15). Read `data.token`. Store it, then confirm it works before
anything else depends on it.

Notes on the body:

- `projects` pins the key to those projects. An empty list means
  org-wide; a per-project key is the smaller grant, so prefer it for
  CI.
- `scopes` is what the key may do. `results:write` alone lets a job
  create test runs and upload results, nothing else. The read side
  needs `read:*` (for a key that pulls reports) or nothing (if only
  the web UI reads). The full grammar is in
  [Authentication](auth.md#the-three-permission-layers).
- `expires_at` (RFC3339) gives a key a lifetime, useful for keys you
  re-mint on a schedule.

## 4. Check the key with one upload

Still at your terminal, prove the key can reach the server and write
results. Create a throwaway test run with it:

```console
$ curl -s -X POST "$API/api/v1/projects/acme/testruns" \
    -H "Authorization: Bearer $CI_KEY" -H "Content-Type: application/json" \
    -d '{"external_ref":"key-check"}'
{"id":"run_01M7…","projectId":"acme","externalRef":"key-check","lifecycle":"live",…}
```

A `201` with a run id means the key, the project, and the upload path
all work. Delete the run (or hide it) from the UI, and reuse the
project for real results: the first upload to a new project id creates
the project automatically.

## 5. Put the key in your CI secrets

Store the token as a secret in your CI system (for example
`TESTORAMA_API_KEY` in GitHub Actions secrets) and pass it to the job
as an environment variable. The full recipes, one per CI system, are
in [Send results from CI](../send-results/ci.md):

```yaml
env:
  TESTORAMA_API_URL: https://testorama.example.test
  TESTORAMA_API_KEY: ${{ secrets.TESTORAMA_API_KEY }}
```

That closes the loop: people log in, CI uploads with its own key, and
a lost or leaked key is one revoke away (`DELETE
/api/v1/admin/keys/{id}`, also in the UI).

## Advanced

- **Auth modes**: `keys` is the team default. `single-admin` is one
  shared admin token and nothing else, useful for a server only CI
  talks to. `none` is the loopback trial mode. Comparison:
  [Authentication](auth.md#server-auth-modes).
- **Lost the bootstrap token?** Set `TESTORAMA_ADMIN_TOKEN` to a
  value you choose and restart: from then on the env variable IS the
  admin token. It overrides the stored one, so the lost token stops
  working. Keep the variable set from then on: unsetting it brings
  the stored token back (the one you lost), and no fresh token is
  minted or printed on any later boot. To retire the lost token
  without keeping the env variable, rotate the stored one over the
  API as an instance-admin user:
  `PUT /api/v1/settings` with `{"name":"auth.admin_token",
  "value":"tor_…"}` (a fresh `tor_` token; mint one through the
  keys API and use its token string). The call is refused with `409
  locked-by-env` while `TESTORAMA_ADMIN_TOKEN` is set, so unset it
  first and authenticate as the admin user you created in step 2.
- **Personal access tokens** are per-user keys a developer or an
  agent mints for themselves (`POST /api/v1/me/tokens`, `testo login
  --pat`), capped at their own permissions. See
  [Authentication](auth.md#users-and-login) and
  [LLM agents](../developers/mcp.md).
- **Keys and Postgres**: everything above is the same whatever the
  database; only the connection string differs
  ([Database and storage](database-storage.md)).
- **Reverse proxy and TLS**: put the server behind your usual proxy
  before exposing it beyond localhost: [Reverse
  proxies](reverse-proxy.md). Single sign-on (OIDC) can replace
  passwords entirely: [Authentication](auth.md#single-sign-on-oidc).
