# remote-import Specification

## MODIFIED Requirements

### Requirement: Project-scoped import identity

`POST /api/v1/projects/{p}/remote-import` SHALL accept an import with no run named and resolve the testrun identity server-side in tier order: an explicit body `ref` (resolve-or-create, the batch-lane ref semantics), else the report's executor context (`buildName`+`buildOrder` → `job#buildOrder`, probed from the classified source before the stream so a late-batch executor cannot be missed), else a server-assigned ref `UP-<8hex>` = hex(sha256(normalized-url))[:8]. The `UP-` prefix SHALL mark server-assigned provenance as a convention, not a reserved namespace.

The enqueue's project gate SHALL carry the same auto-create awareness the batch-upload lane has (resolve-or-create provisioning): with auto-create on, an enqueue for a not-yet-seen project name SHALL answer `202` and the job's first ingest batch SHALL provision the project row; with auto-create off, it SHALL answer `404 project-not-found` with guidance naming the explicit-create door. The project-scoped STATUS route SHALL ride the same gate so a poll in the window between enqueue and first batch answers the job rather than a project 404. The run-scoped enqueue keeps the plain existence gate (an import targets an existing run).

#### Scenario: Explicit ref resolve-or-create

- **WHEN** the body carries `ref` on a project-scoped import and no run with that external_ref exists in the project
- **THEN** the first ingest batch creates the run under exactly that ref and the import lands there

#### Scenario: URL import into a NEW project (the auto-create seam)

- **WHEN** auto-create is on and a project-scoped import is enqueued for a project that does not exist yet
- **THEN** the enqueue answers `202`, the first ingest batch provisions the project row, and the import lands there — exactly like a `--results-dir` upload to the same name
- **WHEN** auto-create is off and the project was not created explicitly
- **THEN** the enqueue answers `404 project-not-found` with guidance pointing at `POST /api/v1/projects` or the auto-create flag, and no job state is minted

#### Scenario: Executor-derived identity wins over assignment

- **WHEN** a report over one streaming batch (executor context rides a late batch) is imported with no ref
- **THEN** the job still resolves the executor-derived `job#buildOrder` — never the `UP-` fallback

#### Scenario: Transient probe failure is not absence

- **WHEN** the pre-stream executor probe meets a merely unavailable source (5xx/timeout — a definitive 404 is genuine absence) and ONE bounded retry recovers it
- **THEN** the executor tier still wins; when the retry also fails, the job demotes to the assigned ref and RECORDS the demotion (an `import.progress` frame with the tier and the unreadable paths, `probe_unavailable` in the audit summary) — a transient hiccup must never silently mint a second identity for one source

#### Scenario: Same URL converges

- **WHEN** the same executor-less URL is imported twice with no ref
- **THEN** both jobs resolve the same `UP-<8hex>` ref and land on ONE run, the second import deduping every file
