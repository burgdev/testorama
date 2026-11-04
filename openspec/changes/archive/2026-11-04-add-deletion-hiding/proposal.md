# Deletion & hiding: runs, results, cases — excluded from all statistics, with resurrection

## Why

User ask 2026-11-04: a delete/hide control at three granularities —
the test run, a single test inside a run (result), and the test case —
where hidden/deleted entities disappear from lists AND from every
statistic (counters, trends, metrics history, dashboards, report
synthesis). Cases resurrect when they appear again in future runs.
Related: surface "removed" tests (a case not seen for N days — the
case layer already tracks last_seen via reconcile; no removed state
exists today).

## What Changes

### 1. The states

- **HIDE** (reversible): `hidden` flag + hidden_by/hidden_at + reason.
  The entity vanishes from lists, statistics, report synthesis, SSE,
  exports; maintainers/admins see it under a `?show=hidden` view and
  can unhide. Default scopes: run/result = maintainer+admin; case =
  editor+ (a case is a triage object).
- **DELETE** = hide + purge-eligible: the blob/row reclamation rides
  the EXISTING retention/GC ladder (hidden_at anchors the grace
  window). No new deletion machinery — hide now, GC later.

### 2. The statistics seam (the hard part, decided explicitly)

Exclusion lives in ONE place per plane, like the standing-filter seam:
- Query plane: the visibility predicate joins the hidden flags
  (lists, RSQL, suggestions, metrics history, dashboards).
- Report synthesis: hidden runs/results excluded from snapshots and
  viewer data.
- **The snapshot-law tension, resolved by user decision (default):**
  hiding a RESULT re-derives the parent run's stored counters via the
  existing RefreshCounters mechanism — the frozen-history law gains an
  explicit, audited human-action exception (delete/hide is the one
  sanctioned counter rewrite; every other freeze rule stays). Hiding a
  RUN does not touch other runs' data; it leaves their frozen
  snapshots alone and only exits aggregates.

### 3. Resurrection & the removed-tests surface

- **Case**: a hidden case that appears in a NEW ingest result is
  auto-unhidden (resurrected) — "added again if it is still there in
  future" (the resurrection is audited, actor=system).
- **Result/run**: stays hidden until a human unhides (historical
  facts do not resurrect).
- **Removed detection**: the reconcile job (already computes last_seen)
  gains a `stale_after_days` project setting (default 30): a case not
  seen in that window surfaces as "not seen in N days" in the case
  list (a facet, not a state change) — answering "does the system
  detect removed tests" (today: only last_seen exists; this makes it
  visible).

### 4. Audit + API

- Every hide/unhide/delete audited (actor, target, reason).
- REST: `POST /testruns/{id}/hide|unhide`, `.../results/{id}/hide`,
  `.../testcases/{id}/hide` (+ DELETE aliases = hide w/ purge flag).
  Migration: hidden flags on three tables (next free number).

## Impact

Zones: migrations, query plane (the visibility seam), ingest
(resurrection + RefreshCounters on result-hide), reports synthesis,
the case reconcile, web (the buttons + the ?show=hidden view), docs.
Sequenced after the current lanes; snapshot-law exception needs the
user's gate (default above).

## Decisions recorded

- **USER-GATED: Option A (re-derive on result-hide)** — matches the
industry: ReportPortal recomputes aggregated launch counters on any
item change; Allure TestOps allows launch deletion but steers toward
retention policies because mass deletes are heavy DB ops (our
hide-now + purge-via-retention matches exactly that pattern).
- **THE REBUILD FIT (why A is the only consistent option)**: the
architecture rebuilds everything from raw artifacts (fresh DB →
migrate → re-ingest raw → import snapshot → reconcile). A rebuild
RECOMPUTES counters from raw by construction — a frozen-but-hidden
counter (option B) would be unreproducible state. Therefore: hidden
flags are DECISIONS, carried in the state-snapshot/backup plane
(survive rebuilds); the rebuild replay is deterministic: re-ingest →
re-apply hidden flags → re-derive counters. PURGE removes the raw
artifacts too, so purged entities are gone from any future rebuild
(irreversible — that is why purge rides the retention ladder with a
grace window).
