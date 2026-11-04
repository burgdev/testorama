# Tasks — add-settings-ux

## Backend completion (this lane's slice)

### Work item 1 — history rows carry labels

- [x] 1.1 CaseHistory wire: every history item carries `labels:
      [{name, value}]` (name = the label kind), deterministic
      (name, value) order, empty array when none — one bounded
      IN-list read per page (`internal/query/service.go`)
- [x] 1.2 IT pinning the wire shape incl. the label-free entry
      (`TestCaseHistoryLabels`, `internal/server/it_query_test.go`)

### Work item 2 — G1-G4 named multi-source model

- [x] 2.1 Migration 00025: `requirement_sources` (two planes,
      `project_id=''` = global) + `requirement_source_hides`;
      legacy rows → project source named 'requirement'; the implicit
      default → explicit global source seeded ONCE (only when
      projects exist); parity hides for row-projects;
      `requirement_config` dropped (Down reverses best-effort)
- [x] 2.2 Real goose upgrade test: down-to-24 → seed legacy rows →
      up → assert mapping + parity + fresh-install default-empty
      (`internal/db/upgrade_00025_test.go`)
- [x] 2.3 Extraction engine reads the EFFECTIVE list (global minus
      hidden + project, enabled, global-first): claim union with
      first-source template ownership; seams (labels+links,
      reconciliation, scan notes) semantically untouched
      (`internal/ingest/requirements.go`)
- [x] 2.4 Engine tests: union, hide-reconciles-away, disabled skip,
      upgrade parity (migrated single source ≠ row+default)
      (`internal/ingest/requirements_test.go`)
- [x] 2.5 Sources service + API: global CRUD
      (`/api/v1/config/requirements-sources`), project CRUD + hide/
      unhide, effective project view with provenance + hidden flags,
      positions with deterministic collision order, full-replace
      patch semantics (`internal/query/requirements.go`,
      `internal/server/routes_requirements.go`, `internal/auth/routes.go`)
- [x] 2.6 Adversarial ITs: dup name 409 both planes, cross-plane
      same-name OK, never-modify 409 w/ guidance, hide nonexistent
      404 / project source 400 / unknown project 404, negative
      position 400, nameless 400, position collision determinism,
      scope split (requirements:write vs config:write)
      (`internal/server/it_requirements_sources_test.go`)
- [x] 2.7 Compat single-config layer: GET = first effective source
      (zero when empty), PUT owns the project 'requirement' source +
      hides the global default (old "explicit row IS the extraction"
      contract); contract-shift test updated
      (`internal/query/requirements.go`,
      `internal/query/requirements_test.go`)
- [x] 2.8 Settings export/import: `requirement_sources` (portable by
      name) + `requirement_hidden` (names), legacy section mapped
      forward, both-sections warning; IT round-trip incl. legacy +
      name-resolved hides (`internal/query/settings.go`,
      `internal/server/it_settings_test.go`)
- [x] 2.9 OpenAPI: sources routes + schemas + compat summaries +
      SettingsDoc/ImportDiff sections; golden regenerated
      (`internal/server/openapi.go`, `api/openapi-v1.json`)
- [x] 2.10 Spec deltas (requirements-sources capability ADDED,
      query-api labels ADDED) + how-to rewrite
      (`openspec/changes/add-settings-ux/specs/…`,
      `docs/how-to/requirements.md`)

## Remaining (other lanes)

- [x] Web: light the RequirementsSourcesSection gap cards against the
      sources API (named sources, global base list, hide/unhide,
      default-empty affordances); history badge render from
      HistoryItem.labels; drag-and-drop ordering via position PATCH
- [x] Web: functional fixes + settings IA (M1/M2, separate wave)
