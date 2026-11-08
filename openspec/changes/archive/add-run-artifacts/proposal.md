# Add run-level artifacts: global errors and attachments

## Why

Allure-parity check (2026-11-06, the four-docs review): quality gate
and performance metrics are at full parity (including reading
Allure's exact *-perf.json conventions); configure-variables is
mechanically covered by TOML+env+settings inheritance. The one REAL
gap: **global errors and global attachments** — Allure 3's run-level
plane (stdout/stderr capture, process errors and exit codes, custom
globals, `globalAttachments` glob config, dedicated report tabs).
Testorama has no run-level errors/attachments surface at all: a
suite that crashes before/after tests loses that context entirely.

## What changes

### 1. Model + storage

- `run_artifacts` table: run-scoped rows — kind
  (stdout|stderr|error|attachment), name, content ref (blob plane
  for attachments; inline TEXT for capped stdout/stderr/error
  bodies), source (ingested|api|cli), created_at. Alpha drop-DB
  migration (next number, portable DDL).
- Run summary/detail envelopes carry a globals section (counts +
  preview); full bodies via the artifact endpoints (same access
  rules as attachments).

### 2. Ingest parity

- Allure 3 convention: global errors/attachments from results dirs
  (their reader's shapes) → run_artifacts rows, anchored to the run
  the batch belongs to (same journal discipline as executor.json).
- The Emitter's shell-file pass extends to the globals files.

### 3. API + surfaces

- `POST /api/v1/projects/{p}/testruns/{r}/artifacts` (admin/writer:
  upload a global attachment or register a global error body; the
  plane the CLI and plugins write to).
- Run detail (web + TUI): a Global errors / Global attachments fold
  (the CollapsibleSection C2 grammar), stdout/stderr capped previews
  with full-body open, attachments through the existing attachment
  viewer.
- `testo` CLI: `testo upload --global-stderr FILE --global-stdout
  FILE --global-error "message"` (the CI crash-capture lane), plus
  automatic exit-code+tail capture on `testo run` failures.

### 4. Parity evidence

- Fixture pairs: an allure3 results dir with globals vs our run
  detail (same tabs, same content); screenshot pair vs the Allure
  globals tabs (allure-parity skill).

## Out of scope

- Environment profiles (configure-#variables matchers) — separate
  optional idea, awaiting the owner's call
- categories.json → defect-signature wiring — separate change,
  awaiting the owner's call

## Zone

internal/db/migrations (next), internal/model, internal/importfmt
(globals pass), internal/ingest (journal anchoring), internal/server
(routes + envelopes), internal/commands (upload/run flags),
internal/tui (fold), web/src run detail. NOTE: overlaps the platform
lane's importfmt/ingest files — DISPATCH AFTER add-plugin-platform
LANDS.

## Depends on

nothing hard; sequencing per zone only.
