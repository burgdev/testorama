# State snapshots: versioned DB-state snapshots — the DB fully recreatable from the blob store

## Why

Raw results + attachments already live in the blob store, and machine-derived data
(cases, aggregates) rebuilds via `testorama reconcile` — but human-entered state
(mutes, defect classifications, issue links, saved filters, pattern rules, project
settings, plugin state) exists only in the DB. Losing the DB loses triage history.
The DB must be fully recreatable from the blob store.

## What Changes

Versioned state snapshots written into the same blob store as results:
`meta/{project}/state-v{n}.json` — event-driven debounced job (jobs registry) on
settings/triage mutations, plus explicit `testorama project export [--file]` /
`project import <file>`. Snapshots carry `schema_version`; import upgrades through
v1→vN transformers (the config-side twin of API versioning). Secrets never
snapshotted (keys/sessions/users excluded — keys are hashed anyway).

## Capabilities

### New Capabilities
- `state-snapshots`: versioned DB-state snapshots in blob storage + restore path
