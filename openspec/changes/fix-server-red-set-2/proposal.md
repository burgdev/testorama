# The server battery's reds read to their causes: an inventory grown, an archive-method artifact made honest, a seed, a walk that names a real project, the wall-clock law for liveness tests, two retired expectations, one product fix, and the waits the async planes owed

## Why

THE OWNER'S WORDS (2026-12-06, verbatim): "Do all thd follow-ups." THE
FOLLOW-UP this change is (the ledger `openspec/FOLLOWUPS.md`, "THE OWNER
REOPENS THE BOARD": "(A) `fix-server-red-set-2`: … a spec first, then the
ok lines of the server battery"): the quiet T1 of 2026-12-06
(`_work/briefs/t1-final-2026-12-06.report.md`, its logs under
`~/.tmp-ci/t1-final-logs/`) proved the time oracle — four shards, 4.4 to
6.3 min, no cut, zero fresh boots — and left SEVENTEEN FAILs on the
landed tree `f798dccd`, so no shard prints `ok`. The earlier dispositions
(`_work/briefs/disposition-server-t1-reds-2026-12-05.md`,
`_work/briefs/impl-server-battery-bound-rb3.report.md` section 4) named
nine of them and the causes of five.

This spec lane read every red on the tree `d7ee986f` (design section 1:
each cause by symbol; focused runs by name only, never the whole package;
the scratch probes and logs under `$HOME/.tmp-ci/srs2-logs/`). THE
CLASSES: one inventory gap (two routes unclassified); one ARTIFACT OF THE
ARCHIVE METHOD (a test reads the built SPA's CSP, and a `git archive`
extract has no `web/dist`, so the not-built notice answers); one missing
seed (two matrices); one walk that fired every route at a project that
does not exist; six liveness tests that hold wall-clock windows the
battery's contention exhausts; two expectations that rulings of
2026-11-24 retired (the deadlock hid them until 2026-12-05); ONE PRODUCT
DEFECT (the compare's maintainer view never pairs a hidden result); four
missing waits (a snapshot before the consumer settled, a poll that reads
two later writes in the same instant, a window the finish phase outlives,
a temp dir removed while the pool's opener was still connecting).

## What Changes

1. THE ORG-STAMP INVENTORY (design R1): `GET`/`PUT /api/v1/config/link-types`
   join `stampLaneInventory` as `instance-gate` (both handlers call
   `instancePlaneGate`, the `/config/links` law), and the stamp battery
   probes both lanes with the uniform 403 and a `link_types` census row.
2. THE ARCHIVE-METHOD ARTIFACT'S LAW (design R2): a test that reads the
   BUILT product skips, by a named reason (`web-dist-not-embedded`), when
   its binary was compiled without `web/dist`; the bridge carries a skip
   counter and TestMain FAILS a binary in which the bundle IS embedded
   and a shell-reading test skipped. The committed-tree battery builds
   the bundle in its copy BEFORE any Go step compiles (the embed is a
   compile-time input), and `just test-server` prints whether the bundle
   is embedded before its first shard — the `ci-release` MODIFIED delta.
3. THE FOREIGN-ID MATRIX'S SEED (design R3): `fmSeeds` gains a
   valid-shape plugin id for `PUT …/custom-patterns/plugin-opt-ins/{id}`
   (the `{id}` is a registry key, not an owned row), a body, and a
   documented accept (200: the caller project's own switch row) — one
   seed, both matrices (SQLite and the Postgres twin).
4. THE RBAC WALK (design R4): `TestRBACRouteTableRoleColumns` names the
   battery's own project (the sweep's idiom) and refuses an unexpanded
   pattern; a named table of the product's own handler-level refusals
   pins `POST /dashboards` for the developer (403
   `dashboard-scope-forbidden`, the spec'd law), with a staleness guard.
5. THE WALL-CLOCK LAW FOR LIVENESS TESTS (design R5): the four
   upload-lease tests and the heartbeat test keep no window the battery
   can exhaust — their alive legs run at a timeout of 10 s and their
   lapse legs are driven by the activity data (`ageRunActivity`: the
   finisher's four legs aged past the timeout), never by waiting; the
   export lifecycle's cap leg runs at a 30 s TTL and its expiry leg in a
   short-TTL env polled to 404.
6. TWO RETIRED EXPECTATIONS (design R6): `TestDefectS0MergeAtomic`
   asserts the merge's PIN law (the voided occurrence lands on the
   survivor; nothing re-enters triage); `TestTriagePatternOverrideOwnershipE2E`
   asserts the no-backfill law (`retriageStarted: false`; the count stays
   at 3) with its arithmetic shifted by one.
7. THE COMPARE'S MAINTAINER VIEW (design R7 — the one PRODUCT change):
   under `?show=hidden` the compare pairs a case's newest row whether or
   not it carries `is_latest`, so a hidden final attempt pairs again
   (the hide demotes the flag by its own law). `internal/query/compare.go`
   alone.
8. THE WAITS (design R8 to R11): `d0Settle` (the consumer's cursor at the
   outbox's tail, then a steady snapshot) precedes every `d0Snapshot`
   bracket; the tus recovery waits for the staged file's absence and the
   stored event; the streaming import's window is 180 s; `newEnv`'s temp
   dir is removed with bounded retries. The shared `eventually` bound is
   8 s → 20 s.
9. LEFT AS THEY ARE, named (design section 4): the tracker flood guard's
   token-bucket window (a clock seam is its lever, a product item for the
   ledger); the RBAC walk's sentinel `{id}`s and the real-id walk; the
   import finish's budget under contention; the detectors' blind 403 for a
   project that does not exist.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `ci-release`: MODIFIED, "The committed tree is the last gate": the
  battery builds the web bundle in its copy before any Go step compiles,
  and the server battery's recipe prints the bundle's state before its
  first shard; the requirement's law and its three scenarios verbatim,
  two scenarios added. The one product behaviour change (R7) is the
  spec's own law applied (web-ui-compare: "hidden runs/results excluded
  unless ?show=hidden by a maintainer") and adds no spec sentence.

## Impact

- Tests only, in `internal/server`: `it_orgs_tenancy_test.go`,
  `it_security_usercontent_test.go`, `export_test.go`,
  `baseline_db_test.go`, `it_foreign_id_matrix_test.go`, `it_rbac_test.go`,
  `it_upload_lease_test.go`, `it_live_test.go`, `it_query_test.go`,
  `it_triage_signature_test.go`, `it_defectview_s0_test.go`,
  `it_compare_test.go`, `it_defectview_d0_test.go`, `it_triage_test.go`,
  `it_serverless_test.go`, `it_remoteimport_stream_test.go`, `it_test.go`
  (the zones by file: design section 3).
- ONE product file: `internal/query/compare.go` (R7).
- The recipe: `justfile` (`_check-committed-full`, `test-server`'s
  preamble); the delta `openspec/changes/fix-server-red-set-2/specs/ci-release/spec.md`.
- No migration, no wire, no web source. THE ORACLE (design section 0):
  the server battery's four shards print `ok` on the committed tree with
  the bundle embedded, re-read by T1.
