# Spec 10 — API versioning

Status: draft v1 · Depends on: 04 (endpoints), 08 (key pins) · Model: Stripe (architecture §4.1)

## Scope

How the public HTTP API evolves without breaking integrations: version resolution, release
policy, the upgrader/shaper implementation pattern, golden-fixture discipline, deprecation.

## Version model

* URL major: `/api/v1/…` — changes never (v1 until a semantics reset that warrants v2).
* **Date versions**: `2026-11-14` style, listed in a registry with changelog entries.
* **Effective version resolution (strict order):**
  1. `Testorama-Version` header (preview/testing, any supported version)
  2. **API-key pin** (08 — keys carry `api_version`)
  3. project default (config)
  4. server latest stable
  Unknown/unsupported header or pin → `400` with `Supported-Versions` list; key pinned to a
  **removed** version → 401-class signal `Testorama-Version-Removed` + admin notice.
* Response echoes `Testorama-Version: <effective>` always.

## Release policy

| Change kind | Version bump? | Rules |
|---|---|---|
| Additive (new fields, endpoints, optional params) | **no** | Clients must ignore unknown fields (documented SDK rule) |
| Behavior/shape change (rename, semantics, removing a field) | **new dated version** | Old version keeps old behavior |
| Removal of old behavior | only after **12 months** deprecated | Deprecation headers + changelog + admin dashboard of pinned keys |

Cadence: additive anytime; dated versions cut when needed (no fixed calendar in v1 — Stripe's
monthly/biannual cadence is the aspiration, not the day-one promise).

## Implementation pattern (the few-hundred-lines part)

1. Handlers speak a **canonical model** only (Go structs, latest semantics).
2. **Request upgraders**: per-version `func(oldReq) → canonicalReq` — applied before handlers.
3. **Response shapers**: per-version `func(canonical) → versionedView` — applied after.
4. Semantic forks that can't be shaped at the edge get a `if version.Before(vX)` gate —
   budgeted (≤ a handful per year), each with a fixture pair.
5. Events/webhooks: **webhook endpoints pin their version at registration** (Stripe model);
   the agent/CLI pin their release version. **SSE resolves at connection time** from the
   connecting key/header (same order as §Version model) — it is a live channel, not a
   registered endpoint (05).

**OpenAPI artifact:** generated from the in-code route table (single source) via
`testorama openapi` / `just openapi` → committed `api/openapi-v1.json`, golden + mux-drift
tested. The binary serves the **schema only**: `GET /api/v1/openapi.json` and the CLI
subcommand return JSON — no Swagger UI/Redoc bundled in the server. Interactive rendering
lives in the docs site (13). CI validates the document (kin-openapi `Validate`); the
hand-rolled doc structs can swap to kin-openapi types if richer schema work appears —
optional, not required.

M0 ships only the canonical model + version echo header + registry skeleton — upgraders,
shapers and fixtures carry no load until the first dated version exists (kept cheap by
design, architecture §4.1).

## Golden fixtures (the contract, CI-enforced)

A fixed scenario suite (fixtures: test runs, results, properties, defects) replays against
**every supported version** in CI: expected JSON per endpoint per version, **canonically
compared** (sorted keys, normalized floats, fixture-stable timestamps) — byte comparison
would red-flake on map order. A diff without a new dated version **fails the build**. New version = copy fixtures + changelog
entry + shaper/upgrader + spec-13 docs page.

## Deprecation signals

Response headers: `Testorama-Version-Deprecated: <date>; Sunsets: <date>`; admin view lists
keys per pinned version ("2 keys on 2026-11-14, sunsets 2027-11-14"). Changelog page per
version (13) + migration notes for every breaking delta.

## Failure modes

| Failure | Behavior |
|---|---|
| Fixture drift sneaks in without a version bump | CI red — this is the whole point |
| Shaper bug affects one version only | Fixture suite catches; version-scoped rollout flag as kill-switch |
| Client ignores unknown fields rule, breaks on additive change | Their bug per contract; docs hammer the rule; SDKs do it by construction |
| Version registry corrupted (ops) | Registry is code (Go package); runtime breakage is limited to key pins (08) pointing at removed versions → floor policy (08) |

## Security notes

Version pinning is not an auth boundary (a key with an old version still needs valid scopes);
deprecation headers leak nothing sensitive. Preview headers let admins test upgrades without
changing key pins — audit-logged per request? No — too noisy; per-key version-change events
are audited instead.

## Open questions

1. Auto-migration helper: `testorama keys upgrade-plan` listing per-key breaking deltas —
   v1.x, cheap, big DX win.
2. Do plugin webhook endpoints get the same 12-month sunset? Yes — unify (07 contract=1).
3. Versioned OpenAPI artifacts per dated version (13): generate from shapers or hand-maintain?
   → generate, drift-check against fixtures.
