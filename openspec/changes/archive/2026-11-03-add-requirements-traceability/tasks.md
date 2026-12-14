# Requirements & traceability — tasks

Slice 1 (DB + API, GUI steered to the web lane). Spec source: proposal.md
(user-approved decisions 2026-11: BOTH labels and in-code links are
sources; links anchor at the test CASE; code removal removes the link;
per-project pattern config; DB+API first).

## 1. Data plane

- [x] 1.1 Migration 00014: `requirements`, `requirement_links`
      (PK req+case+source), `requirement_config`,
      `requirement_scan_notes` (idempotent occurrence counting via
      last_result_id)
- [x] 1.2 Model types: requirement entity + link + extraction config,
      event type names (registry-style, defined locally — zero-touch on
      internal/events)

## 2. Extraction & reconciliation (ingest)

- [x] 2.1 Per-project config loader (absent row = defaults:
      label+link type `requirement`, whole value = key; invalid stored
      pattern degrades to whole-match, loud, never fatal)
- [x] 2.2 Both sources: result labels (kind == label_name) AND result
      links (type == link_type; key from name, URL fallback)
- [x] 2.3 key_pattern semantics (g1 when groups, else whole match;
      non-matching values recorded in scan notes, never fatal)
- [x] 2.4 Reconciliation at case-commit: present → upsert source=code
      link + auto-provision stub (external_url via template, enrichable,
      manual edits preserved); removed → delete the code link; manual/
      import never touched; idempotent re-ingest = no-op
- [x] 2.5 Coverage % snapshots into metric_rows at testRun finish
      (per-requirement + project aggregate; deterministic ids, upsert on
      straggler replays)

## 3. Template engine

- [x] 3.1 Group vars: `{gN}` shorthand (g0 = whole match) normalized to
      the `{g.N}` namespace form — additive, Render/Validate/Placeholders
      all see through it

## 4. Query & API surface

- [x] 4.1 Requirement CRUD + list/detail (RSQL: key/title/status/source/
      created/updated/cases/passed/coverage/untested; order + offset
      paging) + untested list via `untested==true`
- [x] 4.2 Manual/import link API; code links read-only (409/400 guards
      both directions)
- [x] 4.3 Traceability matrix (requirement × testrun, in-run latest
      verdicts) + CSV export riding the export-cap/streaming path
- [x] 4.4 Per-project extraction config surface (GET/PUT, save-time
      validation) + scan-notes listing
- [x] 4.5 SSE on mutations: requirement.* outbox events written in the
      mutation transaction (rides the existing stream)

## 5. Wiring & docs

- [x] 5.1 Routes mounted; auth route specs (`requirements:read` rides
      `read:*`; `requirements:write` minted explicitly — tracker-scope
      posture)
- [x] 5.2 OpenAPI table + schemas; api/openapi-v1.json regenerated
- [x] 5.3 Docs: how-to page + zensical nav

## 6. Later slices (out of scope here)

- [ ] 6.1 GUI (web lane)  <!-- deferred: M4 web wave / slice-2 tracker sync — queued -->
- [ ] 6.2 Tracker-sync import tier (slice 2)  <!-- deferred: M4 web wave / slice-2 tracker sync — queued -->
- [ ] 6.3 Requirement hierarchies  <!-- deferred: M4 web wave / slice-2 tracker sync — queued -->
- [ ] 6.4 Retroactive reconciliation backfill on config change  <!-- deferred: M4 web wave / slice-2 tracker sync — queued -->
      (a `reconcile --repair`-style CLI pass; today a config change
      applies at the next ingest touching each case)
