# Add review hygiene (the FOLLOWUPS ledger, specced)

## Why

openspec/FOLLOWUPS.md accumulated review findings as an unspecced
side-channel — violating the every-change-has-a-spec law. This change
absorbs every runnable item; the ledger is then closed. Items were
kept verbatim from the ledger (reconstructed by catch-up review #2,
2026-11-06).

## What changes

> **Delivery state (2026-11-06, lane report)**: items 1-7 + 12-13 delivered
> and verified (see tasks.md per-item notes); item 8 (space landing page)
> delivered; item 9 RE-SPECIFIED into `openspec/changes/add-space-scope/`
> (the addressing-shape design decision needs the user — nothing dropped);
> item 10's three remainders verified/closed (import-parallel was already
> landed, the KNOWN GAP oracle fixed with an adversarial test); item 11 is
> the orchestrator's review/commit/archive pass. Carried requirements and
> their delivered states are restated in tasks.md.

### Server plane

1. **Tracker leak** — initTracker background loops vs closed test DBs
   (internal/server/server.go:377): the "sql: database is closed" spam
   in full suites; also implicated in 20m timeouts under load. The
   tracker must stop with the server / own its DB lifetime.
2. **CSP-test mystery** — TestReportStyleSPAsShellCSP fails in clean
   archives back to 2c8e89c, but the demo serves the correct CSP.
   Diagnose (test-harness artifact vs real drift), then fix the test
   or the code — root-cause, not a suppression.
3. **isShellPath drift-law guard** — every new client route must add
   itself (fixed for /storage at faef2ac). The LAW needs a guard: a
   router-table ⇄ allowlist test that fails when a route exists in
   one and not the other.

### Web plane

4. **"launch" vocabulary gate** — not exactly 0: playwright
   chromium.launch (legitimate) + docs/spec explanations. Either
   allowlist the legitimate uses in the gate script or reword the
   prose — the gate goes back to a hard 0.

### Product data (the N-bugs)

5. **N3 flaky-data ingest bug** — cnt_flaky=1 but no row flagged.
6. **N6 dashboards count hidden runs** — dashboard aggregates include
   hidden/deleted runs.
7. **KPI latest-run empty-run targeting** — KPI latest-run widgets
   target empty runs.

### Archived remainders (check: deferred or half-done, then complete)

8. **add-spaces 6.1** — space landing page (member projects +
   aggregate health).
9. **add-spaces 6.2** — space scope for dashboards, metrics and
   exports (rides the scoping work).
10. **add-import-parallel** — 3 unticked items: verify state,
    complete or re-spec.
11. **add-report-redesign + add-integration-hardening** — 1 unticked
    each: verify state, complete or re-spec.

## BLOCKED (user ruling required — not silently dropped)

- **Em-dash placeholder sweep**: ~25 sites render bare —/– as
  empty-value glyphs (CompareResultsView, DashboardView, DefectsView,
  TestRunTable, CompareSection, RequirementsSourcesSection,
  CasesView) — awaiting the user's decision: glyph carve-out or sweep.
- **add-case-collaboration 3.3b**: manual authoring — user-blocked by
  design (expected).

## Zone

internal/server (tracker, CSP, shell-path test), internal/query
(dashboards N6), internal/ingest (N3), web/src (N-bug surfaces,
spaces landing page), scripts/ (launch gate), openspec archive
tasks. Shares zones with the analytics-tail lane — DISPATCH AFTER
analytics-tail LANDS.
