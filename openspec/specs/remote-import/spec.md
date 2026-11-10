# remote-import Specification

## Purpose
TBD - created by archiving change add-remote-import. Update Purpose after archive.
## Requirements
### Requirement: URL as an upload source
The `testo upload` command MUST accept an HTTP(S) URL as the source. The
client MUST resolve the location shape — single archive (zip/tar.gz),
HTTP directory listing, or published Allure 2/3 report — classify the
format, transform to results, and upload through the existing batch/tus
lanes. Static-report marker probing MUST try `widgets/summary.json`
(allure2, first) and the report root's `summary.json` and
`test-results.json` (allure3) — the root `summary.json` marker
complements the widgets probe, never replaces it. The allure3 result
index (`test-results.json`) MUST be accepted in every shape allure3 CLI
versions emit — the `{byId:{}}` map, `{results:[{id}…]}`, a bare array
of `{id}` objects, and `{testResults:…}` variants — with ids
charset-validated whatever shape delivered them. With `--include-report`
the client uploads the zipped location to the run-level snapshot lane
(`POST …/testruns/{ref}/remote-import/snapshot`, scope `imports:write`)
— the tus lane is result-scoped by contract and cannot carry a run-level
zip.

#### Scenario: Archive URL ingests as raw results

- **WHEN** the URL serves a zip containing `allure-results/*-result.json`
- **THEN** the archive is stream-unzipped, results parse through the
  allure2 lane, and the batch response reports imported/deduped counts

#### Scenario: Published report URL ingests test data

- **WHEN** the URL is an Allure 2 report root (has `data/test-cases/`
  and `widgets/`)
- **THEN** per-test records, attachment bytes, executor, and environment
  properties import as results with attachments
- **AND** history depth beyond the report's aggregates is absent, not
  synthesized

#### Scenario: Owner-shaped allure3 index still classifies

- **WHEN** a static-hosted allure3 report serves a `test-results.json`
  that is not the 3.16.0 `{byId:{}}` map (a `results` wrapper, a bare
  entry array, or a `testResults` variant) and its `widgets/` tree
  carries no `summary.json`
- **THEN** the index parses, ids are charset-validated, and the location
  classifies and imports exactly like the fixture shape (hostile ids in
  any shape are dropped selectively — never a fetch path)

#### Scenario: Root summary.json marks a static report

- **WHEN** a static host serves a published report whose root carries
  `summary.json` but whose `widgets/summary.json` and result index are
  absent or unparsable
- **THEN** the root summary classifies the location as a static report
  tree; the classify-error envelope (when formats still do not match)
  names every probe tried, markers included

#### Scenario: Unrecognized location fails honestly

- **WHEN** the location matches no registered format and none is forced
- **THEN** the command exits non-zero with a classification error naming
  what was probed

### Requirement: Pluggable import formats

Import formats MUST live in a registry keyed by format ID. Core MUST
register `allure-results` and `allure2-report`. The `--format` flag MUST
bypass sniffing. Additional formats (e.g. internal report styles) MUST be
able to register via the plugin extension point without modifying core.

#### Scenario: Forced format skips sniffing

- **WHEN** `--import-format allure2-report` is given
- **THEN** sniffing is skipped and the format imports directly

(Shipped as `--import-format`: `--format` is the CLI's pre-existing
output-format flag text|json — renaming it would break CI scripts. The
API body field stays `format`.)

#### Scenario: Custom format via plugin

- **WHEN** a plugin registers an import format with an ID
- **THEN** `--format <id>` resolves to it and its results ingest like any
  other format

### Requirement: Attachment size gate

Imports MUST accept a max-attachment size in human units (b/kb/mb/gb/tb,
IEC 1024); a bare number MUST mean megabytes. Attachments larger than
the cap MUST be skipped and recorded; the import MUST NOT fail on the
gate alone.

#### Scenario: Oversized attachment skips with a record

- **WHEN** `--max-attachment 512kb` and an attachment is 600 KB
- **THEN** the result imports without that attachment
- **AND** the import report lists it under skipped_attachments with name,
  size, and limit

#### Scenario: Bare number is megabytes

- **WHEN** `--max-attachment 10` is given
- **THEN** the cap is 10 MiB

### Requirement: Report snapshot artifact

`--include-report` MUST preserve the fetched location as a zip artifact
on the target testrun, stored in blob storage, subject to retention and
byte quotas, and linked as the run's report snapshot. The snapshot zips
exactly what the import fetched (static report hosts are not walkable:
the recorded open set is the faithful file list, plus the browsable root
document).

#### Scenario: Snapshot attaches to the run

- **WHEN** an import with `--include-report` completes
- **THEN** the testrun exposes a downloadable report-snapshot artifact
  whose bytes round-trip to the original location

### Requirement: Server-side remote import job

The run-scoped route (`POST /api/v1/projects/{p}/testruns/{ref}/remote-import`, `{ref}` = external_ref of an existing run) SHALL keep its existing behavior; both routes SHALL share the enqueue validation, the job machinery (late `TestRunID` binding), and the finish semantics (default finish, reason implicit-batch; `finish:false` keeps the run live — the job, never a mid-stream batch, owns the finish).

#### Scenario: Run-scoped route binds the named run

- **WHEN** a remote import is enqueued on the run-scoped route
- **THEN** the job binds the named run exactly as before (explicit-bind path), and its status answers on both the run-scoped and project-scoped status routes while the serving process owns the job in memory

### Requirement: SSRF guard on server-side fetches

Server-side imports MUST deny private destinations by default (loopback,
link-local, RFC1918, ULA, IPv6-mapped), MUST re-check the resolved IP
before connecting (DNS rebinding), and MUST follow only same-host
redirects. Credentials MUST be server-held and referenced by name; raw
secret values MUST NOT be accepted in requests. Opt-in via config
explicitly allows private hosts.

#### Scenario: Private destination refused

- **WHEN** a request targets `http://10.0.0.5/report` without the
  allow-private opt-in
- **THEN** the job fails fast with an SSRF-refusal envelope and no
  connection is made

#### Scenario: Cross-host redirect refused

- **WHEN** a public URL redirects to a different host
- **THEN** the fetch stops and the job reports the redirect refusal

#### Scenario: Client-supplied secret rejected

- **WHEN** a request body carries raw credential header values — at any
  nesting depth (maps and arrays; the refusal names the field path)
- **THEN** the API rejects it; only server-held named credentials resolve

#### Scenario: URL-embedded credentials refused

- **WHEN** the request URL carries user info (`user:pass@host`)
- **THEN** the API refuses it with a pointed envelope, no fetch happens,
  and nothing persists (no job row, no event, no audit row) — the HTTP
  client would auto-send user info as Basic auth and the URL persists
  with the job

#### Scenario: Unknown body fields refused

- **WHEN** the request body carries fields outside the remote-import
  schema
- **THEN** the API rejects it with the known-field list instead of
  silently dropping them

### Requirement: Idempotent re-import

Re-importing the same URL MUST re-produce identical result identities;
the existing idempotent upserts MUST dedupe and the import report MUST
state imported/deduped counts.

#### Scenario: Same URL twice

- **WHEN** the same location imports twice
- **THEN** no duplicate results appear and the second report counts them
  as deduped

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

### Requirement: Ref salting opt-in

The server SHALL support a boot-time imports.ref_salt_url (default false) and a per-project override: when active, tier-2 (executor-derived) refs are salted as <job>#<order>@<8hex> (the normalized-URL sha256 prefix - the same hash tier 3 mints). Explicit refs and UP- assignments SHALL NOT be salted. Same-URL imports converge under the salt; distinct artifact URLs split branch collisions.

#### Scenario: salt splits branch collisions, converges same URL
- WHEN two branch jobs share a bare buildName+buildOrder but publish at distinct URLs
- AND ref_salt_url is active
- THEN the two imports land as distinct runs (different salts)
- WHEN the same URL is re-imported
- THEN the runs converge (deterministic salt)

### Requirement: Failed imports finalize landed work

A remote-import job that fails after at least one batch landed SHALL finalize its run (lifecycle finished, reason implicit-batch, honest landed counts). A failure before any batch landed SHALL leave no run. finish:false SHALL be honored on the failure path.

#### Scenario: mid-stream failure finalizes with honest counts
- WHEN a job fails after N batches landed
- THEN the run is finished with those counts and a healed re-import converges to completeness

### Requirement: Static-host known path set
Static report hosts MUST serve a discoverable report vocabulary: the location's listing
surface MUST enumerate the report vocabulary the import formats read:
the widget files (`widgets/executor.json`, `widgets/executors.json`,
`widgets/environment.json`, `widgets/allure_environment.json`,
`widgets/summary.json`) and the known root files (`index.html`,
`summary.json`, `test-results.json`). Enumeration MUST be
existence-checked — a static listing never names a file the host does
not serve — and a Walk from the root MUST cover exactly that set. The
report data directories keep their index-driven enumeration; hash-named
attachment bytes remain reachable by reference only.

#### Scenario: Widget files enumerate on a static host

- **WHEN** a static-hosted Allure 2 report carries
  `widgets/executors.json` and `widgets/environment.json` but no
  `widgets/executor.json`
- **THEN** listing `widgets` names the two served files (and every other
  known name the host serves), never the absent one

#### Scenario: Environment and executor land in the ingested run

- **WHEN** a static-hosted Allure 2 report imports and its batch ingests
- **THEN** the batch carries `executor.json` (from the executor widget,
  array form resolved by latest buildOrder) and `environment.properties`
  (from the environment widget), and the run's property rows carry the
  executor facts (executor source) and the environment keys (file
  source)

