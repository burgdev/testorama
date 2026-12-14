# Tasks

## 1. Tier 1.1 — the 7-bug regression baseline map

- [x] The MAP in internal/server/it_regression_baseline_test.go: each bug of the week's taxonomy → its pinning test (name + file)
- [x] Bug 4 (requirements-missing-table class) pinned: internal/db/migrations_complete_test.go — static SQL table refs ⊆ migration-created tables (CTE-aware, comment-stripping lexer)
- [x] Bug 5 (KPI latest-run zero-result gap) pinned: TestKpiLatestRunSkipsZeroResultRuns — written against DESIRED behavior, skips with the FOLLOWUPS.md ledger reference while the query-plane fix is open
- [x] Bug 7 (sortedKeys cross-file build break) pinned: TestModulePackagesCompileStandalone — whole-module build inside the test suite (the focused inner loop sees package-level breakage)
- [x] Bugs 1/2/3/6 verified already pinned by earlier changes (it_hiding/it_visibility, TestDiskCapAlarmRejectsIngest, busy_retry_test.go, it_remoteimport_*); map references audited against the tree (one stale name fixed: TestUploadDiskCapRefusesWith507 → TestDiskCapAlarmRejectsIngest)

## 2. Tier 1.2 — UI-path ⊆ golden contract test

- [x] internal/server/it_ui_paths_golden_test.go: extract every /api/v1-bearing literal from web/src (.ts/.js/.vue, script + template attrs) with a comment/template-aware lexer (no grep false positives; ternary interpolations expand to concrete alternatives)
- [x] Verb resolution from call sites (method: 'VERB' within the call expression; attribute contract for href/src/export-path/import-path)
- [x] Set-diff against api/openapi-v1.json paths: every UI-emittable (method, shape) must exist in the golden
- [x] Self-cleaning in-flight allowlist (stale entries fail the test — the list only shrinks)
- [x] Reverse smoke: TestUIPathsCoverConsumerSurfaces — the dispatch-named surfaces each keep a live UI call site

## 3. Tier 1.3 — foreign-id ownership matrix IT

- [x] internal/server/it_foreign_id_matrix_test.go: table-driven off server.OpenAPIRoutes() — every parameterized /projects/{p}/… route, resource seeded under fm-beta, fired against empty fm-alpha
- [x] 404 contract + leak markers (body never carries the foreign project's names) on every probe; documented non-404 accepts (upserts, idempotent purges, honest empty lists) carry their reason
- [x] Completeness can't shrink: unresolved params fail the matrix run
- [x] TestForeignIDHiddenAndDeletedSweeps: hidden B-resource 404s from foreign AND own project (reads); deleted resource dead everywhere
- [x] KNOWN GAP (fix-first candidate): POST /requirements/sources/{id}/hide classifies source kind BEFORE the ownership check — a foreign project learns existence + kind (400 vs 404 oracle). Accepted in the matrix with the reason; remove the acceptance when the handler checks ownership first. (CLOSED by add-review-hygiene task 10: HideGlobalRequirementSource checks ownership BEFORE the source-not-global classification — foreign project sources 404 exactly like missing ids; the matrix acceptance removed; TestReqSourceHideForeignNoOracle pins the indistinguishable 404 shape + the preserved owning-project guidance.)

## 4. Tier 1.4 — conservation invariants at ingest→synthesis

- [x] internal/server/it_conservation_test.go: stored cnt_* == independent recomputation from raw rows (last visible attempt per case wins; hidden attempts never happened) == API-served counters, asserted at the seam after EVERY mutation path (batch upload, changed-content re-upload, explicit create+post+finish, result hide/unhide/delete, run hide/unhide, run delete, snapshot export→corrupt→import replay)
- [x] History time-fields invariant: TestHistoryEntriesRenderDates (internal/reports/synthesize_history_test.go — landed earlier with the "Unknown date" fix; verified as the Tier 1.4 pin)
- [x] Step-nested attachment conservation: internal/reports/conformance_attachments_test.go — fixture for EVERY documented attachment field class (top-level, classic step-nested at depth 1+2, staged before/test/after at stage- AND step-level, same-bytes alias dedup); forward invariant (every ingested ref surfaces in the doc, step-scoped ones fold inline into their step) + backward invariant (every surfaced link id resolves to byte-exact ingested content, missed=false)
- [x] The conformance corpus vacuity (its only attachment is result-level) documented in the new test's header

## 5. Spec + report

- [x] specs/integration-hardening/spec.md delta (this change's requirements)
- [x] Milestone report per battery in the lane handoff

## 5. Review round (sonnet-5.5, GREEN + 4 items)

- [x] 5.1 Table test for extractFromFile: commented-out path ignored, nested ternary expands, unknown path emitted
- [x] 5.2 Attachment dedup: count blob keys, assert one per distinct content (alias must not double-blob)
- [x] 5.3 Pin exact step contexts: deep log = two levels, step log = one
- [x] 5.4 Matrix shape-only rows labeled/dropped; remove unused import suppressors
- [x] 5.5 FIXED (drift-fix lane): TestForeignIDMatrixIT/HiddenAndDeletedSweeps flaked ~50% — root cause was NOT test_results/case linkage (both synchronous, instrumented 12/12 immediate) but the seed's one-shot read of `triage_suggestions`: match-on-ingest runs in the async outbox consumer (internal/triage Consumer tail loop, spec 12) 50–150ms behind the finish response, and every `q()` miss prints the same `seed query: no rows` line — masking the real query. Fix: bounded poll via the package `eventually` helper (it_foreign_id_matrix_test.go, seedForeignBundle) for the suggestion row only. Evidence: instrumented capture 12/12 (triage_suggestions only, recovered 50–150ms); tree 6/6 green; fresh HEAD archive + fix 6/6 green
