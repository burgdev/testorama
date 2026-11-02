# Requirements & traceability

## Why

Test teams must answer "is every requirement tested, and did it pass?" —
Allure TestOps ships it natively (requirement entities + case links +
coverage), the Jira family via issue links + matrices, and regulated
domains mandate bidirectional traceability. Testorama has the pieces
(labels, the case plane, defect links, link templates, trackers) but no
requirement entity. (User request; research 2026-11 — see proposal
sources in the archive of this change.)

## What changes (slice 1 — entities + links + coverage)

### Requirement entities

- Per project: `key` (free-form, e.g. REQ-42 / SRS001 / PROJ-123),
  title, description (markdown), status (draft|active|deprecated),
  source (manual|label|import), external_url (optional; rendered
  through link templates when it matches one).
- API: CRUD + list/detail + RSQL (`status==active`, `key==REQ-42`).
  Audit rows on every mutation (the triage-plane pattern).

### Links: case-level, three ingestion tiers (like run refs)

1. **Source-code (automatic)**: results carrying a `requirement` label
   (`@allure.label("requirement", "REQ-42")` — any adapter that emits
   labels works, zero new client code) auto-create/refresh the
   case↔requirement link at ingest (idempotent; the defect-occurrence
   pattern — a label is an assertion "this case covers REQ-42").
   Requirements themselves are auto-provisioned stubs (key + source
   =label) on first sighting, enrichable later.
2. **Manual**: UI (case detail + requirement detail) + API.
3. **External**: plugin/script via the API (and later: tracker-sync
   import lane on the existing GitHub/Jira plane — a Jira filter can
   provision requirements).

### Properties vs labels — decided: LABELS

Labels are the Allure-native, already-flowing path (kind+value on
results; multi-valued — one test can cover many requirements).
Properties stay what they are (metadata k/v). No property parsing.

### Coverage & traceability outputs

- Per-requirement view: linked cases, their LATEST verdicts, % passed,
  never-run count; run-context coverage (requirement rows on a testrun
  detail: covered-by-this-run + verdict per requirement).
- Untested-requirements list (active, zero cases) — the compliance gap.
- Traceability matrix: requirement × testrun grid (verdict cell), CSV
  export (the auditor artifact).
- Metrics history: coverage % over time per project (rides the metric
  slices' infrastructure).

## Impact

- Backend: requirement store + link table (migration 00014), ingest
  label promotion, query/RSQL surface, coverage aggregations, matrix
  CSV, SSE/events on mutations, OpenAPI.
- UI: Requirements nav entry + detail + case-link affordances + run
  coverage block (rides the web lane when spec'd there).
- Out of scope slice 1: tracker auto-sync import (slice 2), requirement
  hierarchies/parent-child (later, demand-driven).
