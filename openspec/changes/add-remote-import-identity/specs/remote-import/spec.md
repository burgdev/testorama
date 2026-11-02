## ADDED Requirements

### Requirement: Project-scoped import identity

`POST /api/v1/projects/{p}/remote-import` SHALL accept an import with no run named and resolve the testrun identity server-side in tier order: an explicit body `ref` (resolve-or-create, the batch-lane ref semantics), else the report's executor context (`buildName`+`buildOrder` → `job#buildOrder`, probed from the classified source before the stream so a late-batch executor cannot be missed), else a server-assigned ref `UP-<8hex>` = hex(sha256(normalized-url))[:8]. The `UP-` prefix SHALL mark server-assigned provenance as a convention, not a reserved namespace.

#### Scenario: Explicit ref resolve-or-create

- **WHEN** the body carries `ref` on a project-scoped import and no run with that external_ref exists in the project
- **THEN** the first ingest batch creates the run under exactly that ref and the import lands there

#### Scenario: Executor-derived identity wins over assignment

- **WHEN** a report over one streaming batch (executor context rides a late batch) is imported with no ref
- **THEN** the job still resolves the executor-derived `job#buildOrder` — never the `UP-` fallback

#### Scenario: Transient probe failure is not absence

- **WHEN** the pre-stream executor probe meets a merely unavailable source (5xx/timeout — a definitive 404 is genuine absence) and ONE bounded retry recovers it
- **THEN** the executor tier still wins; when the retry also fails, the job demotes to the assigned ref and RECORDS the demotion (an `import.progress` frame with the tier and the unreadable paths, `probe_unavailable` in the audit summary) — a transient hiccup must never silently mint a second identity for one source

#### Scenario: Same URL converges

- **WHEN** the same executor-less URL is imported twice with no ref
- **THEN** both jobs resolve the same `UP-<8hex>` ref and land on ONE run, the second import deduping every file

### Requirement: Returned-ref contract

The project-scoped job status GET (`GET /api/v1/projects/{p}/remote-import/{id}`, ownership bound by project — the run id is not knowable before the first batch resolves it) and the final SSE `import.progress` done frame SHALL carry the resolved-or-assigned `ref` explicitly; the 202 SHALL carry it when the explicit tier made it known at enqueue. The CLI ref-less URL upload SHALL print the completion line naming the ref and the `--testrun-ref` reuse.

#### Scenario: Status and done frame carry the ref

- **WHEN** a project-scoped import reaches done
- **THEN** the project-scoped status GET and the done frame both answer the same `ref` (and `testrunId`), and a wrong-project status read answers the same 404 envelope as an unknown job id

### Requirement: URL normalization for assigned identity

The assigned-ref hash input SHALL normalize the URL: scheme and host lowercased, default ports (`:80`/`:443`) dropped and non-default ports kept, the path kept as-is (case-sensitive, never slash-folded), the query re-encoded with sorted keys and values, and the fragment dropped.

#### Scenario: Mirror URLs converge, path variants do not

- **WHEN** two URLs differ only by host case, default port, or query parameter order
- **THEN** they mint the same `UP-` ref; URLs differing by path case, trailing slash, or query values mint different refs

### Requirement: Ref-optional CLI URL uploads

`testo upload <URL>` SHALL accept the omission of `--testrun-ref` by enqueueing the project-scoped server job and polling it to completion (gentle poll backoff; the overall wait bounded by `--job-timeout`, default 30m, `0` = unbounded), printing the resolved ref; `--testrun-ref` SHALL remain required for `--results-dir` uploads. Client-held request headers — `--header` flags and `TESTORAMA_IMPORT_HEADER_<NAME>` env entries alike — SHALL be refused on the ref-less lane (the server fetches; secrets never cross the API); on interrupt or timeout the CLI SHALL say the server job continues and that re-running the same command converges on the same run.

#### Scenario: Ref-less upload prints the identity back

- **WHEN** `testo upload --project P <URL>` runs without `--testrun-ref`
- **THEN** the completion line prints `Imported as ref <ref> — reuse --testrun-ref <ref> to add further imports to the same testrun.` and a re-run of the same URL converges on the same run

#### Scenario: A stuck job does not hang the CLI forever

- **WHEN** the server job stays `running` past `--job-timeout`
- **THEN** the CLI exits naming the job id and the status route to re-check, stating that the server job continues — never implying the import died

## MODIFIED Requirements

### Requirement: Server-side remote import job

The run-scoped route (`POST /api/v1/projects/{p}/testruns/{ref}/remote-import`, `{ref}` = external_ref of an existing run) SHALL keep its existing behavior; both routes SHALL share the enqueue validation, the job machinery (late `TestRunID` binding), and the finish semantics (default finish, reason implicit-batch; `finish:false` keeps the run live — the job, never a mid-stream batch, owns the finish).

#### Scenario: Run-scoped route binds the named run

- **WHEN** a remote import is enqueued on the run-scoped route
- **THEN** the job binds the named run exactly as before (explicit-bind path), and its status answers on both the run-scoped and project-scoped status routes while the serving process owns the job in memory
