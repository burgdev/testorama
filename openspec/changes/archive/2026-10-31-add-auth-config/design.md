## Context

Specs: docs/specs/08 (resource:action grammar + role table, floor policy, audit DB-only),
09 (precedence, boot keys, secrets lifecycle, doctor).

## Goals / Non-Goals

**Goals:** M0 gate = admin token + project keys + middleware everywhere; config dir
authoritative with env/DB overlay; drift visible (audit + doctor basics).
**Non-Goals:** user accounts/SSO UI (schema exists; later), teams/RBAC UI.

Note: the users/sessions/identities TABLES are created by add-core-data-plane's
migrations (single migration owner); this change adds the middleware + key system on top.

## Decisions

- Tokens tor_<32B base62>, sha256+pepper at rest, constant-time compare; key metadata
  last_used best-effort.
- Middleware is the ONLY scope check point; handlers stay scope-free (spec 08).
- Config loader: YAML dir → typed structs; validation-on-load, last-good retention;
  boot-critical keys marked # boot; reload audit-logged.

## Risks / Trade-offs

- `none` mode loopback guard must be loud — covered by a startup test.
