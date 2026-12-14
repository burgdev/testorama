# Integration hardening: catch system-level failures without more unit tests

## Why

User ask 2026-11-04, confirmed by this week's bug taxonomy: every
user-found bug was integration-level while unit suites stayed green.
Advisor analysis (Claude Opus) reframed the strategy: the server's
openapi golden is ALREADY bidirectionally enforced (table->mux and
mux->table by reflection) — the escape route is that the WEB side is
unanchored to that contract (hand-written path strings, manual type
mirrors, mocks matching by .includes()).

## Tier 1 — do first (CI, cheap, highest catch-per-effort)

1. **The 7-bug regression baseline**: each of this week's user-found
   bugs becomes a regression test in the cheapest tier that reproduces
   it (foreign-id PATCH IT via newAuthEnv; the hidden-kind leak as a
   focused vitest; the step-attachment + history-time fixtures below).
2. **UI-path ⊆ golden contract test** (the right version of generated
   mocks — do NOT generate the mocks): extract every /api/v1/... literal
   the UI can emit (grep web/src, normalize ${...} -> {param}), set-diff
   against openapi-v1.json's paths. Durable variant: centralize path
   construction in one typed route module, lint raw literals to it, diff
   the module against the golden. Unit speed, deterministic, no server.
3. **Foreign-id ownership matrix IT**: table-driven off OpenAPIRoutes()
   — for every parameterized /projects/{p}/.../{id} route, seed the
   resource under project B, hit the A-scoped URL with B's id across
   verbs -> assert 404 AND the body never carries B's data (the bug was
   a lying 200). Real keys (newAuthEnv), never auth=none.
4. **Conservation invariants at ingest->synthesis + corpus expansion**:
   the conformance suite passed VACUOUSLY for step-nested attachments
   and history time-fields (no fixture exercised them). Add fixtures
   for every documented field class + invariant assertions (every
   ingested attachment ref appears in the synthesized doc; every history
   entry carries renderable time).

## Tier 2 — next (CI or nightly)

5. **Boot smoke in CI**: build, start with a scratch config, healthz,
   one authed round-trip (catches registration panics class).
6. **Demo-up smoke**: the rebuild flow + shell + one hashed asset fetch
   (catches embedded-asset staleness).
7. **Migration parity generalization**: every new migration gets the
   seeded-upgrade-parity treatment (the 00025 pattern becomes the rule).
8. **Executor/props-at-creation e2e** (rides the queued upload fix):
   executor + environment.properties attach at run creation/first batch;
   pinned through ALL THREE finish paths.

## Tier 3 — nightly / on-demand

9. **Playwright browser smoke** over the demo server (the never-landed
   dogfood 2.1): login-less nav, one run detail, one settings page per
   plane; asserts no console errors + no 404s.

## Impact

Zones: web/tests (contract test), internal/server ITs (matrix),
internal/reports corpus, CI workflows, docs. Sequenced behind the
in-flight lanes; Tier 1 first as one lane.
