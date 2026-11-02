# Remote import identity: URL + project only

## Why

`testo upload <URL>` currently requires `--testrun-ref` — restating what the
report usually already contains. All four importable format families carry
executor context (results `executor.json`; allure2-report widgets; allure3
shell `allureReportOptions`), so the server can derive run identity itself.
The ref is load-bearing (it is the `(project, external_ref)` converge key:
re-imports, CI retries, and re-publishes dedupe into one run) — but it should
never be a required *caller* parameter. (User decision, session 2026-11.)

## What changes

### Tiers of ref resolution (server-side, in priority order)

1. **Explicit override** — caller passes `ref` (or `--testrun-ref`):
   binds to that run, exactly today's semantics. Deterministic re-imports
   into a chosen run keep working.
2. **Executor-derived** — report carries executor with `buildName` +
   `buildOrder` → `external_ref = job#buildOrder` (the existing ingest
   default; CI retry/re-publish converges on the same run for free).
3. **Server-assigned** — no executor, no ref: the server mints a ref of the
   special form **`UP-<8hex>`** where the hash is
   `sha256(normalized-url)[:8]` (user decision: distinctive prefix, short
   deterministic hash — same URL auto-converges on re-import, no caller
   action needed; passing the returned ref from a different mirror URL also
   converges).

### The returned-ref contract (user decision: "return it and tell the user")

- The import response (job status GET, final SSE `import.progress` done
  frame) carries `ref: <resolved-or-assigned>` explicitly.
- CLI prints the resolved ref on completion and the guidance line:
  *"Imported as ref `UP-a1b2c3d4` — reuse `--testrun-ref UP-a1b2c3d4` to
  add further imports to the same testrun."*
- The `UP-` prefix marks provenance (server-assigned); it is a convention,
  not a reserved namespace (refs stay opaque strings).

## API shape

- New project-scoped route: `POST /api/v1/projects/{p}/remote-import
  {url, format?, ref?, finish?}` (202 + job id; late run binding — the job
  machinery already fills `TestRunID` during the import, not at enqueue).
- Existing run-scoped route `/testruns/{ref}/remote-import` unchanged
  (explicit-bind path).
- CLI: `testo upload <URL> --project P` — `--testrun-ref` becomes optional
  (override); omitted on URL imports → project-scoped lane.

## Impact

- Ingest identity model unchanged (partial unique index on
  `(project_id, external_ref)` already covers assigned refs).
- Sequenced AFTER `add-streaming-import` (same route family; avoids lane
  zone collisions).
