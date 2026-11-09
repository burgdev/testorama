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
