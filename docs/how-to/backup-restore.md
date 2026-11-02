# Back up and restore project state

Testorama's disaster-recovery contract: **the database must be fully
recreatable from the blob store.** Raw results and attachments already
live in storage, and machine-derived data (cases, aggregates, history)
rebuilds from them — but the human-entered half (mutes, defect
classifications, issue links, saved filters, project settings, template
variables, API-managed link templates, plugin state) exists only in the
DB. State snapshots close that gap.

- **What's snapshotted** (`meta/{project}/state-v{n}.json` in the same
  blob store as results): non-secret runtime `settings`, resolved
  attachment `patterns`, the case-layer `windows` override, `defects`
  with their case links and scopes, `mutes`, saved `filters`,
  `plugin_state`, the editable `template_vars`, and the API-managed run
  `link_templates` (both config-sized — no size cap applies to them).
- **What's never snapshotted**: API keys (hashed secrets), users,
  sessions, identities, the audit log, the event outbox, and every
  results/aggregate table (rebuilt by re-ingest + reconcile).
- Snapshots carry a `schema_version`; importing an older snapshot runs it
  through the v1→vN transformer chain. A snapshot from a **newer**
  testorama is rejected with a clear error — upgrade first.

## How snapshots get written

Two lanes, one serializer:

1. **Debounced job (automatic).** The `state-snapshot` job (see
   `testorama job list` on a worker-role process) watches the
   settings/triage/defect/mute/filter mutation surface. Mutations arm a
   30-second debounce; once state settles, the next version lands at
   `meta/{project}/state-v{n}.json` and the `state-latest.json` pointer
   advances. A burst of triage edits coalesces into one version. The job
   runs behind the jobs-registry DB lease, so multiple worker processes
   never double-write.
2. **Explicit export (operator).** Same serializer, on demand:

```sh
# Fresh serialization, persisted as the next meta version (checkpoint
# before maintenance):
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/projects/myproj/snapshot?store=1"

# Or stream it to a file without storing a version:
curl -H "Authorization: Bearer $TOKEN" \
  -o myproj-state.json \
  "http://localhost:8080/api/v1/projects/myproj/snapshot"
```

An over-cap section (filters > 1000, defects > 50 000) fails the export
with an explicit error — a snapshot is never silently incomplete.

Keep a copy of the export **outside** the server's storage volume: the
snapshot lives in the same blob store as the results, so it protects
against DB loss but not against storage loss.

## The full restore path

The documented order matters — machine-derived data rebuilds from raw
results, then the snapshot re-attaches the human half:

```text
1. fresh DB        → testorama admin migrate
2. re-ingest raw   → restore/replay uploads, or point the server at the
                     surviving storage root and let the storage-scan
                     reconcile rebuild cases + aggregates from raw/
3. import snapshot → POST /api/v1/projects/{p}/snapshot/import
4. reconcile       → testorama admin reconcile --repair
```

Concretely:

```sh
# 1. Fresh database at the current schema
testorama admin migrate

# 2. Raw results: re-upload from CI history, or reuse the surviving
#    storage root — cases and aggregates rebuild from the raw objects.

# 3. Restore the human state from your snapshot copy
curl -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  --data-binary @myproj-state.json \
  "http://localhost:8080/api/v1/projects/myproj/snapshot/import"

# 4. Repair aggregates (occurrence counters etc. re-converge)
testorama admin reconcile --repair
```

The import is **idempotent** — upserts by stable ids (defect ids, filter
ids, mute ids, setting names) — so re-running it after more re-ingested
runs is safe and heals rows whose test cases did not exist yet on the
first pass (links/mutes for unknown cases are skipped and counted in the
import report, then picked up by the re-run).

Importing straight from the surviving storage also works when no export
file was kept:

```sh
# latest stored snapshot via the pointer:
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/projects/myproj/snapshot?stored=1" \
  -o myproj-state.json
# or one explicit version:
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/projects/myproj/snapshot?version=7" \
  -o myproj-state.json
```

## What you must re-create by hand

- **API keys** — mint new ones (`POST /api/v1/admin/keys`); old tokens
  are invalid the moment their hashed rows are gone, which is the safe
  direction.
- **Users and sessions** — re-provision logins.
- **Config dir** (`testorama.toml`, `projects/*.yaml` including
  attachment pattern rules, the locked half of template variables and
  the `links.yaml` layer of run links) — a deployment artifact; back it
  up with your normal file backup. The snapshot records the resolved
  pattern rules for auditing, but they deploy with the config dir, not
  through import. (The API-managed halves — editable template variables
  and API link templates — DO restore through the snapshot; a name the
  deployment pins or ships in `links.yaml` keeps winning after restore,
  which is the deployment-owns rule.)
- **Secret settings** — secrets are write-only and never leave the DB;
  re-set them from your secret manager.

## Verify a restore

- `GET /api/v1/projects/{p}/snapshot` (fresh export) before and after the
  drill — the sections should match except for timestamps.
- The import response reports per-section counts; investigate any
  `*_skipped_*` counters that do not heal after the re-ingest + re-import.
- `testorama admin reconcile` (without `--repair`) reports drift only;
  run the repair after import so counters converge.
