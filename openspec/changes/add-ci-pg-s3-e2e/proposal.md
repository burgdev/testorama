<change type="add" scope="ci, test-strategy, storage">A Postgres + S3 end-to-end CI job, a positive skip guard over the docker-gated suites, and the S3 conformance suite moved to Garage</change>

# Proposal: add-ci-pg-s3-e2e

## Why

Item 3 of the alpha.3 report (`_work/briefs/user-report-alpha3-1218.md`,
P0), the user's words carried verbatim:

> ### 3. A test that would have caught both: Postgres + S3 end to end in CI
> CI clearly does not run this combination. Add a job with Postgres (C collation) and MinIO or Garage (path style) that:
> - starts `testorama serve` with `TESTORAMA_AUTH=keys` and auto-create of projects off;
> - creates a user, a project and a key with only `results:write` through the admin API;
> - uploads JUnit and Allure results with `scripts/testo.sh upload`, and with tus;
> - calls the read endpoints the UI uses (project list, runs, results, attachments) and fails on any 5xx;
> - fails on any `panic serving` in the log.
>
> Run the existing `*_postgres_test.go` suites in CI for every merge request, not only SQLite.

The deployment the report describes (Postgres under CloudNativePG with
`LC_COLLATE`/`LC_CTYPE` `C`, Garage with path style, `TESTORAMA_AUTH=keys`,
`TESTORAMA_AUTO_CREATE_PROJECTS=false`, a tus staging directory, the admin
token and the key pepper from secrets, the S3 credentials in the ambient
`AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`) is the environment the job
reproduces. Two P0 defects reached `v0.1.0-alpha.2` under it: the project
list's 500 (`SQLSTATE 42803`, `(*Service).Projects` groups by `p.id` alone
while selecting `sp.*`) and every upload's `http: panic serving` (a nil
`*ops.Checker` stored in the `ingest.Options.Disk` interface under S3
storage). The sibling change `fix-pg-s3-blockers` cures both; this change
pins the combination so neither class returns unnoticed.

The design records the measured facts first (design section 1): the
Postgres suites DO run in the pull-request matrix today (the runner's
Docker starts their containers), but every one of them turns any container
error into `t.Skipf`, no recipe prints a skip, and no gate counts one; the
repository's only S3 test boots an image tag Docker Hub no longer serves
and can therefore only skip. Both P0 defects reproduce on `main`
`a65e02b2` against a C-collation Postgres and a path-style Garage
(design 1.2). The master's rulings of the spec review's round 1 are
settled in the design's section 2 (R1–R14).

## What Changes

### 1. THE JOB `e2e-pg-s3` (`.github/workflows/ci.yaml`)

A job on `ubuntu-latest` (job-default `bash`; the script resolves its own
work directory) that builds the binary and runs ONE script,
`scripts/ci/e2e-pg-s3.sh`. The script owns its two containers on its own
network and port band (R1): Postgres `postgres:17-alpine` with
`POSTGRES_INITDB_ARGS=--locale=C --encoding=UTF8` (measured
`datcollate=C datctype=C encoding=UTF8`), and Garage `dxflrs/garage:v2.6.0`
pinned by digest (R2: MinIO's image is no longer pullable). Every
credential is generated per run (R9): the RPC secret, the admin token and
the key pepper from the system's randomness, the S3 key from Garage's own
CLI; the configuration is written by the script and nothing secret is
committed. Every step asserts; no step is silent:

- starts `testorama serve` with the report's environment, the pid recorded
  the way `scripts/stress-run.sh` records one, the port asserted free
  first (R7, R8);
- creates a user and a project, a key carrying ONLY `results:write` for the
  uploads, and the UI's own key (`read:*`); every token asserted non-empty
  (R5);
- uploads the committed JUnit fixture and the committed Allure fixture
  with `scripts/testo.sh upload`, each exit asserted and each run read back;
- uploads an Allure fixture whose attachment travels by tus through the
  product's own client, the tus events asserted in its output (R6);
- calls the ten read endpoints the UI's project, run, result and
  attachment views use: 2xx with the UI's key, 403 with the write-only key
  (R5);
- fails on any `panic serving` line in the server's log;
- removes the server by its recorded pid (`scripts/stop-recorded-pid.sh`)
  and the containers and network by name, on every exit path.

The job joins the `ci` aggregator's `needs` and the fast path
(`plan.run == 'true'`) like the Go legs. Its trigger is ruled: every pull
request and every push to `main` (design R4, with the cost and the
path-filter alternative it set aside).

### 2. THE POSTGRES SUITES PER PULL REQUEST, NEVER SILENTLY SKIPPED

The suites already run in every full pull-request run and every push to
`main` (design 1.1); what is missing is a guard. The three Go legs
(`go-sweep`, `go-heavy`, `go-server`) of `ci.yaml` and of `release.yml`
run with `GOFLAGS=-v` and `shell: bash`, each leg's output kept in a file
(the step's verdict the recipe's own exit, R14), and a guard step
(`scripts/ci/pg-skip-guard.sh`, R10) FAILS the leg when a skip's message
carries the docker vocabulary (`docker/<service> unavailable`), when a leg
whose own package list — or whose slice of the server battery's partition,
reproduced from the recipe's test list, the event's slow filter and its
round-robin — holds a docker-gated test (computed from the sources, never
a committed shard set) and started no service container, or when the list
or log it was promised is missing. A server shard whose slice holds none
is green at zero containers. Without the flag
the same script prints the counts and exits zero. The guard carries a
committed pin in the devtool's own style (`cmd/devtool/pg_skip_guard_test.go`,
named mutants). The `justfile` is untouched (R3, R12).

### 3. THE S3 CONFORMANCE SUITE MOVES TO GARAGE (absorbed, R11)

`internal/storage/s3_minio_test.go` becomes `s3_garage_test.go` with
`TestS3ConformanceGarage`: a generic testcontainers container over the
pinned Garage image and a configuration generated for the run, the key,
the layout and the bucket through its CLI, then the existing `openS3`
and `runConformance` untouched. Any failure of that flow fails the suite,
never skips; the only skip is a container that could not start, worded
`docker/Garage unavailable`. With the guard on, this is the shard that
would otherwise be red the day it lands (design 7).

### 4. RETURNED (not absorbed)

The Postgres suites' own containers use the image's default collation, not
`C`; moving them is a change to 26 test sites across ten packages (not
this zone) — queued as its own item.

The shell findings in the workflows' run scripts — five that shellcheck
reports through actionlint on `main` already (SC2086 at `build.yml`'s and
`release.yml`'s two "Install …" curl pipes, SC2129 at `ci.yaml`'s plan
step, SC2034 at `dogfood.yml`'s loop) — are a separate class from the
workflow-syntax gate, which runs with the shellcheck integration off;
queued as the micro `fix-micro-2026-12-19-workflow-shellfindings`.

## Capabilities

- `ci-release` (delta, `specs/ci-release/spec.md`): one MODIFIED
  requirement — `Three-tier verify ladder`, cut from `main`'s bytes with
  three pure additions at declared anchors (`e2e-pg-s3` among the
  parallel legs, among the legs the fast path skips; `~190–195` beside
  `~185–190`), 0 lost words — and two ADDED requirements, true additions:
  `Postgres + S3 end to end in CI` and `Docker-gated suites never skip
  silently`. Assembled by `build-deltas.py` under the lane's logs dir
  (`--check --root` rc 0).
- No file under `web/src/` changes (A18: no pixel moves; the proof is the
  empty diff under `web/src`).
