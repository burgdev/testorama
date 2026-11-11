# Spec 08 — Auth & tenancy

Status: draft v1 · Depends on: 01, 10 (version pins) · Boundary: **schema + middleware now,
full user UI/SSO after first usable version** (user decision, architecture §12)

## Scope

Principals, API keys, auth modes, RBAC model, scoping rules, audit. The M0 deliverable is the
**minimal auth gate**; the rest is designed here so nothing later is a rewrite.

## Principals

```text
Admin         first-boot admin (bootstrap token printed once / TESTORAMA_ADMIN_TOKEN)
User          local users (deferred UI; schema exists) — later OIDC/SAML-federated
API key       project-scoped service credentials (CI, agents, plugins)   ← M0
Plugin token  issued per registered plugin, scope-capped, **same `resource:action` grammar** (07) ← M0/M2
Anonymous     optional read-only mode per project (off by default)
```

## API keys (M0)

* Format: `tor_<random 32 bytes base62>`; **stored hashed** (sha256 + pepper); shown once.
* Fields: name, project(s), scopes, **pinned API version** (spec 10 carrier), expires_at
  (optional), created_by, last_used_at (best effort, throttled writes).
* Scopes: one grammar suite-wide — **`resource:action`** (07's model): `results:write`,
  `read:*`, `defects:write`, `triage:write`, `mutes:write`, `testruns:write`, `filters:write`,
  `config:write`, `keys:write`, `plugins:manage`, `*`. Default new key: `results:write read:*`
  on one project.

**Role→scope mapping (normative; roles are UI sugar over scope sets — middleware checks only
`resource:action`):**

| Role | Scope set |
|---|---|
| viewer | `read:*` |
| triager | viewer + `defects:write triage:write mutes:write` |
| editor | triager + `testruns:write filters:write reruns:write` |
| admin | `*` |

API keys carry explicit scope sets (default `results:write read:*`, one project); plugin
tokens declare subsets of the same grammar (07).
* Rotation: create-new → switch clients → revoke old; revocation effective immediately
  (token cache invalidated by key-version bump).
* Auth: `Authorization: Bearer tor_…` (CI) or `X-Testorama-Key` (query strings never carry keys).

## Auth modes (deployment-time, 09 config)

| Mode | Use |
|---|---|
| `none` | localhost/dev only (refuses to start if bound non-loopback) |
| `single-admin` | one admin token + anonymous read opt — small lab box |
| `keys` (default) | admin + project API keys, no user accounts |
| `users` (later) | local users + OIDC/SAML federation (schema lands now, UI later) |

## RBAC model (roles over projects)

| Role | Rights |
|---|---|
| viewer | read queries/events/reports |
| triager | viewer + defect/mute/triage actions |
| editor | triager + test run metadata, saved filters, rerun triggers |
| admin | editor + keys, config, plugins, retention |

Users↔roles↔projects (M:N tables exist in schema from day one); API keys carry the role-
equivalent scope sets (table above). Project isolation is enforced in one middleware layer —
every request resolves `(principal, project, action)` before handlers; handlers never
scope-check themselves.

## Session/user model (schema now, UI later)

`users`, `sessions` (opaque tokens, server-side revocable), `identities` (OIDC/SAML linkage,
`provider, subject → user`). SSO flow design (OIDC authorization-code + PKCE; SAML via
optional plugin — heavy dep stays out of core) ships with the `users` mode milestone.

## Audit log

Append-only: actor (user/key/plugin), action, target, before/after (bounded), source IP.
Covers: key admin, config changes, triage/mutes/merges, plugin lifecycle, JS action
enable/disable. Queryable by admins; **DB-only with its own retention (default 180 d — 09)**,
deliberately **not** in state snapshots: audit is operational history, not domain state —
rebuild loses it (documented accepted loss, 03).

## Failure modes

| Failure | Behavior |
|---|---|
| Leaked key | Revoke (instant); audit trail shows usage window; per-key rate caps blast radius |
| Brute force | Constant-time compares + exponential backoff per source + alert |
| `none` mode on non-loopback bind | Startup error, loud (no accidental open box) |
| M0 admin auth | **Bootstrap token** (printed once at first boot) or `TESTORAMA_ADMIN_TOKEN` env, sent as `Authorization: Bearer` — roadmap "admin login" means this token, not a session UI |
| Key pinned to removed API version | **Floors to oldest supported version** + `Testorama-Version-Floored` header + admin notice (10) — never a silent brick; only explicit revocation disables a key |
| Session store loss | Sessions are re-establishable (SSO re-auth); API keys unaffected |

## Security notes

No passwords in v1 (keys only) → nothing to hash badly. Rate limits at middleware. CSRF: API
is bearer-token, no cookies in M0; the later user-UI adds SameSite + CSRF tokens. Secrets
never in events, logs, snapshots, or JS-action contexts (checked by lint rule in CI).

## Open questions

1. Team/group layer above projects (TestOps "teams")? Schema hook reserved; not in v1 UI.
2. Per-property visibility policies (hide device serials from viewers)? Defer; audit field
   exists on properties.
3. SCIM provisioning (ReportPortal sells this; TestOps has it)? Far future, plugin.

## Identity federation (decision, post-1.0 — revised)

Authentication is composed from client libraries and externalized flows — never
an embedded IdP. Tiers:

1. **Local users (built-in, Grafana model)**: admin-provisioned only. argon2id
   verify + opaque session tokens (schema 00002). NO self-signup/email-verify/
   reset/MFA flows — those belong to an IdP. Sites needing them run Kratos or
   Zitadel as a companion. (No mature django-allauth equivalent exists in Go;
   composition + sidecars IS the ecosystem answer.)
2. **OIDC relying party** (PRIMARY — most deployments bring their own IdP;
   docs lead with 'point us at yours'): zitadel/oidc v3 (OpenID-certified) or coreos/go-oidc.
   Any IdP: Keycloak, Authentik, Zitadel, Auth0, Entra.
3. **Direct LDAP bind auth** (add-ldap-auth): go-ldap/ldap/v3 as a CLIENT —
   Grafana/Gitea precedent. BindDN search-then-bind and simple-bind modes,
   StartTLS, attribute + group-to-role mapping. Never an LDAP server, never
   directory sync.
4. **SAML**: via companion IdP bridge (Dex/Zitadel/Authentik guides). Direct
   SAML SP (crewjam/saml) is post-1.0 and gated on a dedicated security review
   (XML-signature-wrapping class of vulns).

### Why not embed Zitadel/Kratos "user management only"

Neither ships a library carve-out: Kratos is API-first by design (library mode
requested for years, refused); Zitadel is an application whose login UI is
itself a separate Next.js app — user management is coupled to their
org/session/policy machinery. Zitadel nextgen (2026) dropping event-sourcing
and defaulting to SQLite makes the PAIR deployable on one small VM, which is
the integration depth we ship instead: a turnkey companion bundle
(examples/identity/docker-compose.yml: Testorama + Zitadel SQLite, pre-wired
OIDC — one command). Explicitly rejected: managed sidecar spawn (distro trap:
we'd own supervision + version coupling) and shared-database (goose owns our
schema; Zitadel owns its own even on SQLite).

## Default auth mode (decision)

Default is `auth=none`, safe by construction: the default bind is loopback-only
(127.0.0.1:0) and ValidateLoopbackBind refuses to boot auth=none on any
non-loopback address (including empty-host binds) with an actionable message.
Keys are therefore FORCED at the network boundary (the moment you bind
non-loopback) instead of being a first-run speed bump on a box nobody else can
reach. /metrics keeps its scrape token in all modes. Explicit TESTORAMA_AUTH
always overrides.

### auth=none on non-loopback: explicit opt-in (revised)

The hard refusal blocked legitimate deployments (trusted intranets; proxy-fronted
containers binding 0.0.0.0 where the reverse proxy provides auth). auth=none may
now bind non-loopback ONLY with an explicit opt-in — `testorama serve
--insecure`, auth.insecure_bind=true in TOML, or
TESTORAMA_AUTH_INSECURE_BIND=1 (CLI flag wins): the guard still stops accidental exposure
(the default path cannot silently open a box) while informed operators can opt
in — a WARN is logged at boot, and /metrics keeps its scrape token regardless.

## Security gates (add-security-gates, landed 2026-11-10/11)

The auth surface hardened across four batches: tooling and CI (the
security workflow's three tiers, gitleaks, semgrep, zizmor,
dependabot, the golangci security set); tenancy (the byte-identical
foreign/miss guards, the foreign-id matrix, the sensitivity guard
whose bypass panics outside go-test, the org-scope SQL lint in the
blocking gates); fuzzing (seven importfmt parser targets, the slug and
tus-header targets, _sec-fuzz time-boxed) and DAST (digest-pinned ZAP
over the OpenAPI on a scratch server); the auth checklist shipped as
behavior - bcrypt at cost 12 with the timing dummy at equal cost, the
authz.deny audit rows at every 403 (method+path only), the link
scheme allowlist at save; and the cookie-session plane (login delivery
decided by Origin, the __Host- session, the credentialed CORS from
the UI-origin allowlist, the opt-in memory-only bearer mode) with the
user-content domain as the SaaS defense-in-depth (short-lived signed
URLs, the signature domain-bound, the content plane serving files
only - signed /api is dead). The 9.x skill items await owner
approval.
