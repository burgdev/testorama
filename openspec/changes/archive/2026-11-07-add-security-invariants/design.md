# Design — add-security-invariants

The systemic test layer over the audit program's fixed tree. Six audit
runs showed the same invariants failing on different surfaces; this
change pins the INVARIANTS, table-driven, so the next surface drift is
caught at introduction — not by audit run 7.

## Layer shape (what shipped)

| Layer | File | Driver |
| ----- | ---- | ------ |
| 1 foreign-project isolation | `internal/server/it_security_sweep_internal_test.go` `TestSecuritySweepForeignProjectIsolation` | the drift tests' mux table (`muxPatterns` walk — package-server internal so the walk is reusable) |
| 2 standing-filter visibility (read+write) | same file, `TestSecuritySweepStandingBoundary` | the same mux walk, boundary-governed params only |
| 3 scope monotonicity | `internal/auth/scope_monotonicity_property_test.go` | the auth specs table + the REAL middleware; every minter shape × the full scope grammar |
| 4 ref grammar | `internal/server/it_refgrammar_property_test.go` (files/tracker/project segment) + `web/tests/security/sanitize-option-grammar.spec.ts` (widget options) | the standing attack table (encoding / normalization / traversal / suffix / backslash / unicode / null / overlong UTF-8) |
| 5 hostile snapshot corpus | `internal/snapshot/hostile_corpus_test.go` | corpus entries × both authorization postures, byte-identity invariants |
| 6 browser regressions | `web/tests/security/` (serve-src.mjs, probe-init.js, security.e2e.ts) | run-6's toolchain lifted; real chromium, real web/src, shipped CSP variants |
| 7 rate-limiter load | `internal/auth/ratelimit_load_property_test.go` | synthetic cardinality + bounded-assert + concurrency |
| 8 CI wiring | `.github/workflows/ci.yaml` (`web-security` job) + `just security-browser` | chromium-only per run-6's analysis |

## Key decisions

- **Byte-identity is the assertion**, not "is a 404". Foreign and miss
  probes must be byte-identical modulo the request's own echoed tokens
  (`normIds`), which catches classification-order and validation-order
  oracles a plain status check would wave through.
- **The mux table is the driver** (not OpenAPIRoutes): the walk sees
  every MOUNTED route — the bare `/testruns/{run}` report mounts, the
  `/files/{ref...}` plane, `uploads`/`exports` — surfaces the OpenAPI
  table does not carry.
- **Findings ledger, not weakened tests.** The sweeps found four live
  holes (below). Each is pinned as an EXACT known answer: a new
  violation outside the ledger fails red; a ledgered finding that stops
  reproducing fails red (the entry must be dropped when its fix lands).
  The ledger is exact, never aspirational.
- **Exports are capability refs** (documented KindGlobal-adjacent
  `KindCapability`): the foreign-export 200 is waived BY DESIGN with a
  standing premise probe — a random id must 404 (the unguessability
  premise), else the test fails.
- **The browser lift adapts, not copies**: store-import.cjs is
  superseded in-tree (pnpm install provides node_modules); mini-serve
  became serve-src.mjs (paths de-hardened, shipped-CSP read at startup,
  UMD/tslib serve-time neutralizations); probeB became the Playwright
  suite itself. Chromium-only kept.

## Findings the sweeps surfaced (route to the lane pipeline)

| id | surface | shape |
| -- | ------- | ----- |
| INV-1A | `GET /api/v1/uploads/{id}` | the middleware's ResolveUploadProject refusal and the handler's batch-not-found answer differ BYTES (map- vs struct-encoded) — a batch-existence oracle; the middleware comment intended byte-identity |
| INV-1B | bare `/testruns/{run}/report*` + `/attachments/{hash}` mounts | run resolution precedes the auth demand: unauthenticated gets 401-vs-404, an authenticated foreign-project principal gets `project-not-found` NAMING THE RUN'S PROJECT vs the miss's `report-unavailable` — existence + membership oracle on deterministically-minted run ids (the run-4 prefill class, sibling surface) |
| INV-2A | `GET /projects/{p}/mutes` | triage.ListMutes applies NO standing boundary (the run-3 fix bounded the WRITE plane only) — hidden-case mutes, case full names, reasons and creators surface to bounded viewers and their PATs |
| INV-3A | PAT mint (`projects:write`) | patCeiling's grantsInEvery refuses role-wildcard certification for adminResources (the run-4 fix) but `projects` is not in that set although its only route is KindGlobal — a delegated project-admin self-mints instance-wide project creation |

## Sequencing notes

- The orgs slice-1 lane is mid-flight in this tree (spaces tests fail
  its new NOT NULL columns); the monotonicity cast therefore SKIPS the
  space-granted minter with an in-file note — the orgs slice restores it
  (extend, never rewrite).
- HTTP-level assertions survive the orgs URL-grammar change (slice 4):
  the sweeps' route list comes from the mux walk at run time, so new
  patterns join automatically; only the param-seed tables grow.
