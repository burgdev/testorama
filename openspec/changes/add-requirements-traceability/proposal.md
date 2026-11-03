# Requirements & traceability

## Why

Test teams must answer "is every requirement tested, and did it pass?" —
Allure TestOps ships it natively, the Jira family via issue links +
matrices, and regulated domains mandate bidirectional traceability.
Testorama has the pieces (labels, result links, the case plane, defect
links, link templates, trackers) but no requirement entity. (User
decisions 2026-11, this round: BOTH labels and in-code links are
sources; links anchor at the test CASE; code removal removes the link;
per-project pattern config; DB+API first, GUI later.)

## What changes (slice 1 — entities + links + coverage; DB + API)

### Requirement entities

- Per project: `key` (free-form, e.g. REQ-42 / S001 / PROJ-123), title,
  description (markdown), status (draft|active|deprecated), source
  (manual|code|import), external_url (optional).
- CRUD + list/detail + RSQL; audit rows on every mutation (triage-plane
  pattern).

### Per-project requirement extraction config (settings plane, DB+API)

```json
{
  "label_name": "requirement",        // which result label kind is a req
  "link_type":  "requirement",        // which result link type is a req
  "key_pattern": "S(\\d+)",           // capture-group regex; whole match or g1 = key
  "url_template": "https://req.example.test/{g1}"  // builds external_url
}
```

- `label_name` and `link_type` are INDEPENDENT toggles — support either
  or both (`@allure.label("requirement","S001")` and/or
  `@allure.link("S001", url=..., type="requirement")`; pytest reference:
  allurereport.org/docs/pytest-reference/#link).
- `key_pattern` validates/normalizes matched values (values that don't
  match are ignored + recorded, never fatal). If the pattern has capture
  groups, g1 is the key; else the whole match.
- `url_template` reuses the link-template engine's renderer; `{g1}`
  syntax maps capture groups (engine extension: group vars — small,
  additive).

### Links: case-level, three ingestion tiers

1. **Source-code (automatic, the source of truth for its own links)**:
   at ingest, per case, the LATEST result's matching labels + links
   reconcile the case↔requirement links with `source=code`:
   - present in code → upsert link (+ auto-provision the requirement
     stub: key, source=code, external_url from the template);
   - **removed from code → the source=code link is removed from the
     case** (the label/link absent in the case's latest result means the
     code no longer claims coverage). Manual/import links are NEVER
     touched by reconciliation.
2. **Manual**: API (UI later).
3. **External**: plugin/script via API; tracker-sync import = slice 2.

### Coverage & traceability outputs

- Per-requirement: linked cases, latest verdicts, % passed, never-run;
  run-context coverage (requirement rows on a testrun).
- Untested-requirements list (active, zero cases).
- Traceability matrix: requirement × testrun grid, CSV export.
- Metrics history: coverage % over time (rides the existing infra).

## Impact

- Migration 00014 (requirements + requirement_links w/ source), ingest
  reconciliation (label/link scan at case-commit, is_latest semantics),
  query/RSQL, coverage aggregations, matrix CSV, SSE on mutations,
  OpenAPI + settings surface; docs. UI = later slice (steered to the
  web lane). Out of scope: tracker auto-sync (slice 2), hierarchies.
