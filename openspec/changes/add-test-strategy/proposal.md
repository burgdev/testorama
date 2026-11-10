# Test strategy: the battery-drift sweep (maintenance round)

## Why (dispatch, verbatim)

"Work a Testorama lane: add-test-strategy - the test harness zone. Read
AGENTS.md + .agents/skills/testorama-lane/SKILL.md first, then
openspec/changes/add-test-strategy/ (proposal.md + tasks.md - the full
spec) and the current harness state (the justfile's test recipes,
internal/testsupport or wherever boot helpers live, the it_* battery
conventions). Implement the change per its own tasks.md scope and
priority order. If tasks reference earlier phases already landed, verify
+ tick; start at the first unticked. ZONE (yours ONLY): the test-harness
files named by the change's tasks (helpers, fixtures infra, just
recipes) + the change's own openspec dir."

The 2026-11-05 layer (journeys, catchup battery, token lint, build
badge, parity capture — archived as 2026-11-05-add-test-strategy) had
every task ticked. This round verifies the landed layers still hold at
HEAD and repairs what the it_* battery itself got wrong. The battery DID
its job: at HEAD it was red, and the sweep split the reds into harness
defects (fixed here) and product regressions (routed to their owning
lanes below — never cross-edited).

## What changed (harness zone, this round)

1. **SSE dual-frame wait** (`it_live_test.go` + `it_gates_test.go`): the
   explicit-finish tx emits gate.outcome then testrun.finished with
   per-event ids (ms prefix + random suffix, NO EventSequencer on that
   path — ids.go documents the contract), so same-ms delivery order is a
   coin flip; the old chained wait() drained-and-discarded whichever
   frame arrived first while hunting the other, reding
   TestGatesFinishReportOnlyOverWire ~50% of runs. New waitBoth() pins
   both frames' CONTENT, order-agnostic. 6/6 green under -race.
2. **Stale ownership-count expectation**
   (`it_triage_signature_test.go`): the A9 absorb-attach fix (8f519e2)
   added +1 occurrence to the whole chain but the final
   "computed fingerprint claims again" leg still expected 4 — passing
   VACUOUSLY until the ingest-time defect stamp (9f93954) made the
   claim land instantly at 5, breaking the poll. Expectation now 5 with
   the count trail pinned in a comment.
3. **Same-millisecond evidence boundary**
   (`it_defectauto_test.go`): the plugin's evidence gate compares
   run-finish vs defect-creation at ms precision with STRICT <; a
   defect created in the same ms da-run-1 finished counts run 1 —
   resolving on [run1, run2] instead of [run2, run3] (observed red under
   the full suite). tickPastRunFinish() pins the distinct-ms world the
   law test means to test.

## Product regressions found by the battery (BLOCKED for this lane — routed)

Each is outside this lane's zone (routes/triage/ingest/plugin product
code) and is delivered to its owner with root cause + exact fix:

- **B1 — internal/triage/matcher.go Postgres break** (defect lane):
  overriddenDefectsTx (matcher.go:275) and activeDefectByMessageKeyTx
  (matcher.go:304) run tx.Query/QueryRow WITHOUT s.db.Rebind — every
  sibling call in the file rebinding. On Postgres the `?` placeholders
  are a syntax error: `load overridden defects: ERROR: syntax error at
  or near "AND" (SQLSTATE 42601)` → the ingest defect stamp 500s EVERY
  upload → TestPostgresParity + TestPostgresConcurrentFirstSighting red.
  Fix: wrap both queries in s.db.Rebind exactly like matcher.go:98.
- **B2 — analytics S4c UI calls three nonexistent endpoints** (analytics
  lane; de63db9 shipped web/ only — no routes, no openapi): GET
  /api/v1/config/milestone-sources, GET /api/v1/projects/{project}
  (single-project read, milestones/api.ts), GET
  /api/v1/projects/{p}/testruns/{t}/failure-groups. Runtime 404s on the
  Settings→Milestones global topic and the Failures tab; the UI-path
  golden (TestUIPathsSubsetOfGolden) correctly reds. Fix: land the
  server routes + openapi.go entries + api/openapi-v1.json regen in the
  analytics change (also predicts a journey zero-failed-fetches trip on
  the Settings page once the seeded server runs that view).
- **B3 — testRun-detail API drift without a version bump** (analytics
  lane): 32629a6 added `"milestone": null` to the detail body;
  TestAPIVersionFixtureGate reds per spec 10 ("cut a dated version (or
  regenerate with -update-golden after review)") — the version cut is
  the owning lane's review call, not this lane's.
- **B4 — explicit-finish tx violates the EventSequencer contract**
  (ingest/gates owner): internal/ingest/service.go ~2204-2212 emits
  gate.outcome + testrun.finished via events.New (per-event ids);
  ids.go: "Transactions that emit several events use an EventSequencer
  instead". Same-ms ids order randomly → SSE/webhook consumers can see
  finished before gate.outcome (each frame self-contained today, so no
  data loss — but the documented replay-order guarantee is broken).
  Fix: evSeq := ids.NewEventSequencer() threading both emits (the
  timeout path already does: live/finisher.go:121). waitBoth keeps the
  battery green either way.
  **DELIVERED (this follow-up lane)**: the sequencer now threads both
  emissions; TestGatesFinishEventsSequenced pins it deterministically
  (shared nonce + seq order — a coin-flip-free regression pin).
- **B5 — defect-automation evidence gate same-ms semantics** (plugin
  owner): engine.go:161's strict `<` counts a run that finished in the
  same ms the defect was created (B5's flip side of fix 3 above).
  Decide: `<=` (conservative — under-count ambiguous evidence) or keep
  `<` and document that a same-ms run counts. The battery now tests the
  distinct-ms world deterministically.
  **DECIDED + DELIVERED (this lane): `<=`** — same-ms runs are NOT
  evidence. Both timestamps are ms precision, so a same-ms finish is
  genuinely unordered against the defect's creation; counting one risks
  a FALSE auto-resolve (defect closed while broken — silent, unbounded
  cost), skipping it risks only a DELAYED resolve (the next distinct-ms
  run counts). Same-ms failing runs are skipped too: at creation the
  streak is necessarily zero, and late-delivered mid-streak they sit
  temporally at the defect's origin — before the greens that warmed the
  streak — so no legitimate reset is lost. Evidence: the adversarial
  battery (3 tests, boundary both sides + no-double-fire/replay + the
  observed flip unit-pinned) in engine_test.go; the E2E gate pattern
  `Gates|Plugin|DefectAuto` green.
- **B6 — load-sensitive perf threshold** (importfmt lane):
  TestImportPerfSmoke2000Files budget is 8s for 2000×20ms across a
  5-worker pool — zero headroom; breaches at 8.57s when ≥3 lanes run
  race suites concurrently on one box. Consider a GOMAXPROCS-aware
  budget or a load-factor slack.

## Also observed, not acted on

- The concurrent MCP-OIDC lane's in-flight edits (internal/auth,
  internal/config, internal/server/middleware_auth.go, its untracked
  oidc_rs tests) share this worktree; its own test flaked mid-sweep
  (TestRSJWTValidationMatrix leeway leg) — theirs, untouched.
- Verified still landed and green: just check committed /
  committed-full recipes, token lint in just web test, build badge
  (scripts/gen-web-buildinfo.sh → BuildBadge), just parity-capture;
  journey harness files intact (18 journeys + hiding ledger).
- The archived round's BLOCKED remainder stands: the in-report UNHIDE
  journey leg — RunVisible (internal/query/visibility.go:289) still
  hard-codes hiddenRunPred with no showHidden param; server plane, not
  this lane's.

## Capability: verification

### Requirement: the battery itself must be order- and boundary-deterministic

- **WHEN** the it_* battery asserts multi-event SSE frames or
  ms-precision evidence windows
- **THEN** no assertion may depend on same-millisecond id ordering or
  same-millisecond timestamp boundaries

## The B-items follow-up round (2026-11-12, dispatch verbatim)

"Work a Testorama lane: add-test-strategy's remaining B-items
(openspec/changes/add-test-strategy/tasks.md - B1, B2, B3, B6 open,
4.1 is the review/archive ritual the orchestrator owns). Read AGENTS.md
+ .agents/skills/testorama-lane/SKILL.md + the change's proposal
first. SCOPE (read each task's wording in tasks.md for the exact ask):
B1 (the matcher Rebind): the Postgres rebind sweep pattern applied to
the matcher's queries (the 51-query sweep precedent from the
fingerprint round). B2 (S4c endpoints): the milestone-sources
analytics endpoints' test coverage gap (the battery-reds B2 work).
B3 (milestone field drift): the milestone field-drift test the ledger
describes. B6 (importfmt perf budget): the zero-headroom budget -
either widen the budget honestly (measure, document the real ceiling)
or optimize the hot path; the task notes it had zero headroom, so
MEASURE FIRST and decide with numbers. ZONE (yours ONLY): the test
files these tasks name (it_* tests in internal/server,
internal/importfmt tests), internal/importfmt/ (ONLY if B6
optimizes). GATES: build + vet + the B-item test files; NEVER commit -
report per-B delivered state + the B6 measurement table + gate tails."

What the round found at HEAD: the fingerprint round (1ad33f6) had
already landed the PRODUCT side of B1 (the 51-query rebind sweep,
matcher included), B2 (the 10 source routes + project GET +
failure-groups + openapi regen) and B3's version cut (2026-11-09 +
goldens) — this round delivered the TEST side each item still lacked,
plus B6's measured budget. Per-B delivered state:

- **B1 — the standing rebind sweep.**
  TestTriageQueriesRebindSweep (internal/server/
  it_postgres_rebind_sweep_test.go): AST-walks every SQL execution
  call site in internal/triage's non-test files (142 at census: 129
  s.db.Rebind + 13 threaded `rebind` + 2 placeholder-free literals),
  accepts only Rebind-wrapped or provably placeholder-free-literal
  queries, names the Postgres failure mode + fix in every violation
  message, pins the B1 pair (overriddenDefectsTx +
  activeDefectByMessageKeyTx) BY NAME, and guards its own walk with a
  sites floor (120) — the vacuous-pass class this battery keeps
  fixing. Red-probed with the exact historical defect (un-wrapped
  activeDefectByMessageKeyTx reds it by name); Postgres parity green
  on docker (TestPostgresParity + TestPostgresConcurrentFirstSighting
  — the runtime leg). Zero-allowlist by design: any new query shape
  reds. Sibling packages census-verified clean (query 245/245, auth
  74/74, reports 13/13 wrapped; metrics/ingest route through local
  Rebind closures a static walk cannot prove) — widening beyond
  triage is a future round's call, recorded in the sweep's header.
- **B2 — the S4c coverage gaps.** Three tests added to
  internal/server/it_milestone_sources_test.go: the global PATCH
  success leg (never exercised — only its 400 refusals) + the
  disabled-flag's inheritance into the project view + the validation
  family over the wire (bad-source-name, bad-milestone-source, bad
  kind, bad position, bad json; PATCH-side regex bar; unknown-id
  404s; unhide-not-hidden 404); the ownership backstops (a foreign
  project-plane rule answers the unknown-id 404 on PATCH/DELETE/hide,
  byte-shape-identical, while the owning project still patches fine);
  and the failure-groups legs the census happy-path skipped (the
  EMPTY census answers 200 `[]`, and a viewer asking ?show=hidden
  gets the ordinary view — ignored, never an error, never a
  hidden-run leak).
- **B3 — the milestone field-drift pin.** The gate scenario now
  exercises BOTH wire legs: milestone-create → milestone-assign →
  testRun-detail-assigned (the gate's first bare 204: empty bodies
  now pin as null; step bodies gained {var} substitution). Goldens
  regenerated for 2026-11-09 + latest — purely additive diff. The new
  TestMilestoneFieldCutPinned (internal/server/
  it_milestone_field_drift_test.go) pins the cut itself: the registry
  entry exists, its changelog documents the testRun-detail milestone
  block, and every supported version's golden carries BOTH the
  explicit null and the assigned block's {name, source} — red-probed
  on all three drift shapes (registry drop, null-leg drop, rename
  inside the block).
- **B6 — the measured budget (MEASURE FIRST: measured).**
  Decomposition on the lane box (i7-1280P, 20c): delivered service
  time is stable at ~41s ±2% across idle, 3-lane race load,
  full-battery shape and compile storms; ALL inflation is client-side
  scheduler residual (norace 0.24s idle → ~1.8s storm; race 1.6s →
  5.9s; GOMAXPROCS 2/4 identical to 20 at idle — the work is
  sleep-bound, CPU contention from other processes is the entire load
  factor). Decision: widen HONESTLY with a measured-delivered budget
  — delivered/workers × overhead + slack (norace 1.15× + 2s, race
  1.25× + 6s, hard-capped at 2.5/6 of delivered so a ≤2-worker
  collapse always reds) — no hot-path optimization exists to make
  (the pool already runs at 1.07× the delivered/6 floor idle). The
  pool-shape net sharpened instead of weakened: max in-flight ≥
  workers-1 (load-immune). Teeth proven by
  TestPerfSmokeBudgetRedsOnSerialWalk. Full table in
  internal/importfmt/parallel_perf_test.go's header.
