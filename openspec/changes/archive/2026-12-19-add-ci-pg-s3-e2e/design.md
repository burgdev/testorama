# Design: add-ci-pg-s3-e2e

Facts first, measured on `main` `a65e02b2` (2026-12-18); every log named
here is under the lane's logs dir `/home/tobias/.tmp-ci/ci-e2e-logs/`.
The rulings of section 2 are the master's, settled (round 1's record).

## 1. The facts

### 1.1 Where the Postgres suites run today

THE SITES. Twenty-seven test sites start a container — `postgres.Run`
twenty-six times, `minio.Run` once — across ten packages (the brief's
"twelve" names ten files by the `_postgres_test.go` suffix; the gates
inside mixed files are the same class):

| package | starts | the files |
|---|---|---|
| `cmd/testorama-srv` | 1 | `startup_test.go` |
| `internal/db` | 7 | `defects_attach_cost`, `orgs_stamp`, `plugin_rules`, `readpaths_index`, `upgrade_00058`, `upgrade_00059`, `upload_registry_index` |
| `internal/db/migrations` | 2 | `outbox_random_id_repair_test`, `virtual_project_space_backfill_test` |
| `internal/ingest` | 1 | `verdict_postgres_test.go` |
| `internal/live` | 3 | `bridge_test`, `finisher_postgres_test`, `tail_cursor_test` |
| `internal/ops` | 2 | `gc_postgres_test`, `oneshot_test` |
| `internal/query` | 4 | `badge_detail_postgres_test`, `conformance_matrix_postgres_test`, `fts_dialect_test`, `props_num_postgres_test` |
| `internal/server` | 1 | `postgres_test.go` (`startPostgres`, shared by `it_security_tenancy_postgres_test`) |
| `internal/storage` | 1 | `s3_minio_test.go` (MinIO) |
| `internal/triage` | 5 | `fingerprint_backfill_test`, `pattern_save_lock_order_postgres_test` (`startSavePostgres`), `plugin_rules_test` (three) |

WHERE THEY RUN. In the Tier-2 pull-request matrix and in Tier 3 (the push
to `main`) alike, in `ci.yaml` and in `release.yml`'s copies of the same
three recipes. PROOF: run `50225469344` (a push to `main`), job `go race
heavy (internal/ingest)` (`154903115775`): its log carries `Connected to
docker`, `🐳 Creating container for image postgres:17-alpine` and
`testcontainers/ryuk:0.14.0` (`ci-50225469344-fail-heavy-ingest.log`).
`ubuntu-latest` carries Docker: the report's "CI clearly does not run
this combination" is true of S3 and of the guard, not of Postgres.

HOW THEY SKIP. Every site calls `postgres.Run` (or `minio.Run`) and on
ANY error runs `t.Skipf("docker/Postgres unavailable — …")`: no daemon,
a denied pull, a failed start and a slow start are one class. The
recipes run `go test` without `-v` or `-json`, and a passing package
prints `ok` alone (probe on go1.27.5: one skipping and one passing test
print `ok  skipprobe 0.002s`; `-v` adds `--- SKIP: TestSkips`); the four
Go job logs of green run `50311680203` carry 0 skip and 0 container lines.

A LIVE INSTANCE. `internal/storage`'s `TestS3ConformanceMinIO` boots
`minio/minio:latest`; today that is `pull access denied … repository does
not exist or may require 'docker login'` (Docker Hub: 404; quay:
unauthorized). The repository's only S3 test can only skip — the move to
Garage is absorbed here (section 7).

WHAT NEVER RUNS. No test and no recipe runs `serve` with S3 storage:
`just e2e` is `cmd/testorama`'s `TestE2E*` on SQLite + FS; the S3 conformance
is the storage package alone; the `serve` branch that leaves `checker`
nil under S3 (`internal/commands/full/serve.go`) has no test.

### 1.2 The two P0 defects reproduce on `main` (the probe)

`probe/p0-probe-4.log`: the binary built as `_build-release` builds it,
against Postgres (C collation) and Garage on the lane's port band (8951,
8952, 8953 the server), with the report's environment (keys auth,
auto-create off, the DSN, the S3 URL with `pathstyle=1`, the tus dir, tokens).

- the admin API: the user, the project (`data.id`) and a key with
  `scopes:["results:write"]` each 201 — the token at the top level today;
- `GET /api/v1/projects`: 500 with the admin token (the log: `query
  internal error … column "sp.name" must appear in the GROUP BY clause or
  be used in an aggregate function (SQLSTATE 42803)`); 403 `missing scope:
  projects:read` with the write-only key — the contract, not a defect;
- `scripts/testo.sh upload` with the key: curl 52 `Empty reply from
  server`; the log: `http: panic serving 127.0.0.1:…: nil pointer
  dereference` (level INFO through the slog bridge: the words are the handle).

### 1.3 The images (the evidence)

POSTGRES. `postgres:17-alpine` (digest `sha256:84962f84…`) with
`POSTGRES_INITDB_ARGS=--locale=C --encoding=UTF8`: `pg_database` reads
`datcollate=C datctype=C encoding=UTF8`, server `17.12` — the
CloudNativePG shape (`--locale` alone leaves SQL_ASCII; Postgres 17 has
no `lc_collate` GUC: read `pg_database`).

MINIO — OUT ON EVIDENCE. Unpullable (1.1); its image would be a job
that can only skip — the defect this change cures.

GARAGE — CHOSEN. `dxflrs/garage:v2.6.0` (the newest release tag,
2026-11-24; digest `sha256:4b5a318f…`; 71 MB; 4 s to pull here): `cmd`
`/garage server`, root; it reads `/etc/garage.toml` and refuses without
one. The file that starts (twelve lines, WRITTEN PER RUN by the script
or the test — R9):
`replication_factor = 1` and `consistency_mode = "consistent"` (the
legacy `replication_mode` is refused), `metadata_dir` and `data_dir`
under `/var/lib/garage`, `db_engine = "sqlite"`, `rpc_bind_addr
"[::]:3901"`, `rpc_public_addr "127.0.0.1:3901"`, an `rpc_secret` of
EXACTLY 32 bytes, hex-encoded (64 hex characters; 65 are refused), `[s3_api]`
`s3_region "garage"` and `api_bind_addr "[::]:3900"`. Ready in about
five seconds: `GET /` answers 403. Key and bucket through the CLI in the
container: `garage key create <name>` (a table on STDOUT — `Key ID:`,
`Secret key:`; its log rides stderr), `garage status` (the node),
`garage layout assign -z dc1 -c 1G <node>` then `garage layout apply
--version 1` (before it `bucket create` answers `Layout not ready`),
`garage bucket create testorama`, `garage bucket allow testorama --key
<id> --read --write --owner`. The API demands `X-Amz-Content-Sha256` (the
SDK sends it; the cURL 7.81 here cannot): the product itself is the proof.

### 1.4 The product's knobs the script drives

- `TESTORAMA_TUS_STAGING_DIR` is real (`internal/server/tus.go`); the
  tus mount is `/api/v1/projects/{project}/testruns/{testRun}/attachments/upload`,
  and a finished tus upload no result references is DROPPED: the arc is
  the client's — tus first, then the batch that references it.
- The client: `testorama upload … --format json --tus-threshold <size>`;
  files STRICTLY above the threshold travel by tus; the NDJSON carries
  `"via":"tus"`, `"event":"tus.done"`, then `event: finish`, its last line
  the `BatchResult` (`lifecycle: finished`) — the words the tus e2e pins.
- The fixtures: `internal/ingest/testdata/junit/junit-basic.xml` (four
  testcases) and `internal/ingest/testdata/allure2/` (three results,
  `screenshot-1-attachment.png` of 67 bytes — the SMALLEST file there, so
  a size threshold cannot route it alone by tus): the tus leg commits its
  own result (`scripts/ci/fixtures/allure-tus/`) and generates
  `big-attachment.txt` (64 KiB) at run time; `--tus-threshold 8kb` sends
  the attachment by tus, the result by the batch.
- The admin API: `POST /api/v1/admin/users`, `POST /api/v1/projects`
  (`data.id`), `POST /api/v1/admin/keys` (`name`, `projects`, `scopes`;
  the token once — `.token` today, `data.token` too once
  `fix-alpha3-key-and-error-contract` lands: the script reads `.token //
  .data.token` and asserts the result non-empty). `read:*` is the viewer
  alias (`Scope.Grants`: every non-admin read, `projects:read` included)
  — the scope the UI's own token page suggests (`MyTokens.vue`: `read:*,
  defects:write`).
- The reads the UI's views open (ten): `GET /api/v1/projects`, the
  project, its `testruns`, a `testruns/{testRun}`, its `results`,
  `results/tree`, `failure-groups`, `results/groupings`, `testcases`
  (`routes_query.go`), and `results/{result}/attachments/{hash}`
  (`routes_documents.go`).
- The runner: `TMPDIR` is unset on `ubuntu-latest` (runner-images #3064);
  the justfile pins ITS recipes' to `$HOME/.tmp-ci`, where the server
  battery writes `server-shard-*.log`; the unspecified step shell is
  `bash -e {0}` — no `pipefail`; `shell: bash` gives `-eo pipefail`.

### 1.5 The server's start, measured

Three probes recorded a pid with no exe: `setsid` forks when the caller
is already a group leader, so `$!` names a process that exits at once —
`scripts/stress-run.sh` documents the same and uses job control (`set
-m`, `"$@" &`, `cmd=$!`): probe 4 so held its listener and `exited on
TERM`; an exe check (`scripts/stop-recorded-pid.sh`'s) refused the wrong
pid twice; a stray server on the port misled a later probe: the free-port
assertion is a step.

## 2. The rulings (the master's, settled)

- R1 THE SCRIPT OWNS ITS CONTAINERS: `services:` carries neither a
  command nor a file, and Garage refuses to start without its config;
  one code path serves the job and the local proof; the names carry the
  change's prefix, so the trap removes only its own.
- R2 GARAGE, PINNED (1.3): tag AND digest pinned in the script and in
  the moved test, Postgres the same; a bump is a deliberate edit.
- R3 THE SUITES STAY IN THE MATRIX; THE GUARD READS THEIR OUTPUT. They
  already run there at -race (1.1); a second run would duplicate 8-10
  billed minutes per PR and need a manifest. `GOFLAGS=-v` on the Go leg
  jobs makes every skip a `--- SKIP` line and every container start a
  logged line (probe: under `GOFLAGS=-v` the console carries both,
  without it neither;
  `go list`, `go list -m`, `go test -list`, `go tool cover` and `go vet`
  ignore the flag; `go build` prints the compiled packages' names on stderr,
  harmless), the justfile untouched; a guard step reads each leg's file
  after its test step (section 5).
- R4 THE TRIGGER (ruled by the master). Every pull request and every
  push to `main`, behind the fast path as the Go legs are (`needs:
  plan`, `if: needs.plan.outputs.run == 'true'`), no path filter,
  `timeout-minutes: 15`: about +5 billed minutes on a full run, nothing
  on a docs-only push. A path filter was set aside: the panic line passed
  through `internal/obs`'s slog bridge and the server's first Postgres
  log line is `internal/live`'s LISTEN/NOTIFY bridge.
- R5 THE READ SWEEP'S CREDENTIALS: the UI's own key (`read:*`, created
  beside the write-only key) reads every endpoint of 1.4 and every answer
  SHALL be 2xx; with the write-only key the same reads SHALL answer 403
  (the probe's scope gate), never a 401; both tokens are asserted
  non-empty with their lengths in S4 — an empty bearer is red by construction.
- R6 THE TUS LEG IS THE PRODUCT'S OWN CLIENT (1.4): its choreography
  is not re-written in bash; its own events prove the lane was taken.
- R7 THE SERVER'S START AND STOP (1.5): job control, `$!`, the exe and
  the listener checked against it, `scripts/stop-recorded-pid.sh` in the
  trap. R8 THE PORT BAND: 8951, 8952, 8953 (Postgres, S3, the server) —
  the brief's 8951-8959; the same three locally and in the job, each
  asserted free before its container starts.
- R9 CREDENTIALS ARE GENERATED PER RUN, NEVER COMMITTED: the RPC secret
  (32 random bytes, hex-encoded), the admin token and the key pepper are
  drawn from the system's randomness into the work directory; the S3
  access key is the service's own; the configuration is written by the
  script (a heredoc) and mounted read-only; the log carries identifiers
  and lengths alone. No committed file carries a secret-shaped literal —
  `security.yml`'s blocking gitleaks would flag one; the moved test
  keeps the law inside `t.TempDir()`.
- R10 THE GUARD IS POSITIVE, WITH A COMMITTED PIN (section 5).
- R11 THE S3 CONFORMANCE SUITE MOVES TO GARAGE — absorbed (section 7).
- R12 `release.yml`'s THREE GO LEGS take the same guard (section 5).
- R13 THE LADDER IS A MODIFIED REQUIREMENT: `Three-tier verify ladder`
  is cut from `main`'s bytes with three pure additions at declared
  anchors, each asserted unique — `e2e-pg-s3` among the parallel legs,
  among the legs the fast path skips, `~190–195` beside `~185–190`;
  lost words 0 (the assembler).
- R14 `shell: bash` AND THE TEMPORARY DIRECTORY: every job this change
  touches declares its default run shell (`defaults: {run: {shell: bash}}`), so a `tee`'d step answers the
  recipe's exit, never the file writer's (round 1's simulation: default
  shell exit 0, `-eo pipefail` exit 1); the e2e job sets NO `TMPDIR` — the
  `runner` context is step-level only, and a job-level `env:` naming it
  makes GitHub refuse the file (PR #39: zero jobs) — the script resolves
  its work directory itself, `${TMPDIR:-${RUNNER_TEMP:-/tmp}}`: one line
  for the runner (`RUNNER_TEMP` is `runner.temp`, no dot-directory, so
  `upload-artifact` needs no hidden files) and the local proof; the Go
  legs' files under `${{ runner.temp }}` at step level, the server legs'
  under the justfile's `$HOME/.tmp-ci`; `ci-checks` lints every workflow
  file with actionlint's own checks at a pinned version, shellcheck and
  pyflakes off (machine-independent; the shell findings are a queued micro).

## 3. The script's shape (`scripts/ci/e2e-pg-s3.sh`)

`set -euo pipefail`; a trap on EXIT stops the server (by its recorded
pid, exe-checked), removes both containers and the network by name and
deletes the work directory's credentials; every step prints one line
`e2e-pg-s3: <step>: <fact>`, a failed one the fact and a non-zero exit.
`E2E_BIN` names the binary; the work directory is `${TMPDIR:-${RUNNER_TEMP:-/tmp}}/e2e-pg-s3`.

- S0 PREFLIGHT: `docker info` succeeds; the three ports are free (R8); the
  tools present; the admin token and the pepper drawn (R9).
- S1 POSTGRES: `docker run -d` the pinned image with the initdb args,
  `testorama`/`testorama`/`testorama`, port 8951; `pg_isready` polled
  under a deadline; then `pg_database` asserted `C`, `C`, `UTF8` — else
  the step FAILS (the collation is the point).
- S2 GARAGE: the RPC secret drawn; the config written into the work
  directory from the heredoc; `docker run -d` the pinned image with it
  mounted read-only, port 8952; `GET /` polled to 403 under a deadline;
  the key created (both fields of its table non-empty), the layout
  assigned and applied, the bucket created, the key allowed RWO — each
  `docker exec` exit asserted; the log carries the key id, the length.
- S3 SERVE: the report's environment exported (ADDR `127.0.0.1:8953`,
  BASE_URL, AUTH `keys`, the DB DSN with `sslmode=disable`, the STORAGE
  URL with `pathstyle=1`, TUS_STAGING_DIR under the work directory,
  AUTO_CREATE_PROJECTS `false`, the drawn ADMIN_TOKEN and KEY_PEPPER,
  the S3 key in `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`); started
  per R7; `/readyz` polled to 200; the log asserted to carry `serving on
  … (db=postgresql storage=s3 auth=keys)` and neither tus warning.
- S4 ADMIN (R5): the user and the project, each 201 asserted, `data.id`
  captured; the write-only key (`scopes: ["results:write"]`) and the
  UI's key (`scopes: ["read:*"]`), each 201, each token asserted
  non-empty with its length, each key read back with exactly its scopes.
- S5 JUNIT BY `scripts/testo.sh upload` over a directory holding
  `junit-basic.xml`, with `TESTORAMA_API_URL`, `TESTORAMA_PROJECT`,
  `TESTORAMA_TESTRUN_REF`, `TESTORAMA_API_KEY` (the write-only key): exit 0.
- S6 ALLURE BY `scripts/testo.sh upload` over `testdata/allure2/`: exit 0.
- S7 TUS: the fixture directory assembled (the committed result, the
  generated attachment); `testorama upload … --format json
  --tus-threshold 8kb`: exit 0, `"via":"tus"` and `"event":"tus.done"`
  in the output, the last line a `BatchResult` with `lifecycle` `finished`.
- S8 THE READ SWEEP (R5): the ten reads of 1.4 with the UI's key, each
  2xx; the same ten with the write-only key, each exactly 403. Then the
  facts read back: four JUnit testcases, three Allure results, the tus
  result; every attachment a result names answers 200 with the hash's bytes.
- S9 THE LOG: `panic serving` count asserted 0 (on `main` today: 1).
- S10 CLEANUP: the server stopped by its recorded pid (TERM, a deadline,
  KILL as the last resort), the containers and the network removed, each exit asserted.

## 4. The job (`.github/workflows/ci.yaml`)

```yaml
  e2e-pg-s3:
    name: e2e (Postgres C + Garage, keys auth, tus)
    needs: plan
    if: needs.plan.outputs.run == 'true'
    runs-on: ubuntu-latest
    defaults: {run: {shell: bash}}
    timeout-minutes: 15
    steps:
      - uses: actions/checkout@<the workflow's pin>   # persist-credentials: false
      - uses: actions/setup-go@<the workflow's pin>   # go-version: '1.27.5'
      - name: Build the binary (the release flags)
        run: go build -trimpath -ldflags="-s -w" -o "$RUNNER_TEMP/testorama" ./cmd/testorama
      - name: Postgres + S3 end to end
        run: E2E_BIN="$RUNNER_TEMP/testorama" bash scripts/ci/e2e-pg-s3.sh
      - {name: The logs of the run (on failure), if: failure(), uses: 'actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2', with: {name: e2e-pg-s3-logs, path: '${{ runner.temp }}/e2e-pg-s3/'}}
```

`ci.needs` gains `e2e-pg-s3`; its env gains `RES_E2E_PG_S3: ${{
needs.e2e-pg-s3.result }}` (`RES_E2E` is `release-e2e`'s); the fast path
accepts it `skipped` with the Go legs, a full run requires `success`.

## 5. The guard (`scripts/ci/pg-skip-guard.sh`)

`set -euo pipefail`; `pg-skip-guard.sh --repo <dir> --packages <pkg…>
[--test-list <file> --server-shard N --server-shards 4 --skip-slow 0|1]
<log>…`; under the workflow's `PG_SKIP_GUARD=1` a docker-skip, a missing
list or log, or an expected leg at zero containers exits 1 — absent the
flag the counts print and the exit is 0 (a local run learns).

- THE SKIP RULE. Counts `--- SKIP` lines; one whose message (the line
  above it under `-v`) carries the prefix `docker/<service> unavailable`
  is a docker-skip; anything else another skip — reported, never fatal.
- THE EXPECTATION, COMPUTED AT RUN TIME (D10; never a committed shard
  set). The gated tests of a package come from its `_test.go` sources:
  the roots are the functions whose body calls `postgres.Run` or
  `minio.Run`, a function or test is gated when its body calls a gated
  one, to a fixed point; its gated tests are its `^func Test` names so
  reached (seven in `internal/server` today). A sweep or heavy leg is
  expected when a package of its own list (`scripts/go-sweep-shard.sh
  <shard> <total>`, the heavy row) holds one — today shards 1, 2, 3, 4 and
  the rows `ingest`, `ops`, `query`, `db` (the pin's fixtures live under
  `cmd/devtool/testdata/`, never in a `_test.go`: the reader is line-based,
  and a self-case reads the real checkout). A server leg is expected when
  its SLICE of the battery's partition holds one — the recipe's own list
  (`go test -list`, the recipe's own command re-run and handed to the guard
  as a file), the event's slow filter (`TESTORAMA_SKIP_SLOW` over
  `scripts/server-slow-it.txt`) and the round-robin (`SERVER_SHARDS=4`,
  the shard index), reproduced by the guard: on the push today shards
  1, 3 and 4, the second shard none (measured at the tip: 838 tests).
- THE VERDICT. An expected leg whose log shows no service container
  (`Creating container for image postgres:` or the Garage image; ryuk's
  line is the reaper's, never counted) is red; a leg not expected is
  green at zero; a missing list or log is named and red under the flag;
  `pg-suites: <leg>: service containers N, docker-skips P, other skips Q`.
- THE PIN (R10; `cmd/devtool/ci_fast_path_test.go` the precedent):
  `cmd/devtool/pg_skip_guard_test.go` runs the script directly inside
  temp repositories over synthetic lists and sources, no Docker, in
  Tier 1, Tier 2 and the sweep: one vocabulary skip (`--- SKIP:
  TestS3ConformanceGarage` over `docker/Garage unavailable`) red under
  the flag; the same log unflagged, green with its counts; another
  wording reported and green; a missing list or file named and red; a
  package, and a server shard whose slice, that should hold a gated test
  with zero containers red, a shard whose slice should hold none green;
  NAMED MUTANT: a docker-skip match widened to every skip turns the
  another-wording case red.
- THE WORKFLOWS (R12, R14). `GOFLAGS: '-v'` and the job-default shell `bash` on
  `go-sweep`, `go-heavy` and `go-server` of `ci.yaml` AND `release.yml`;
  the sweep and heavy test steps of both keep their output in a file
  (`just _test-tier2-sweep "$SHARD" 6 2>&1 | tee "${{ runner.temp }}/leg.log"`,
  the verdict the recipe's); the guard step (`if: always()`,
  `PG_SKIP_GUARD=1`, the recipe's own `go test -list` written to a file
  for the server legs) follows each; the server legs read the battery's logs.
- WHAT IT CANNOT SEE, in one sentence: a gated suite deleted together
  with its file's import (the package stops being gated, the leg stops
  expecting it), and a `-short` skip of one gated test in a package whose
  other tests started containers.

THE VOCABULARY IS THE CONTRACT: every gated site's
skip text carries `docker/<service> unavailable` (24 `docker/Postgres
unavailable` lines and 1 `docker/MinIO unavailable` line by grep serve the
27 sites: `skipPostgresLane` the four `internal/query` sites, `startPostgres`
the server's, `startSavePostgres` the triage lock-order pin; the rest skip
inline). A
new site worded otherwise escapes the skip rule — the spec pins the
words and the code review reads them; the absorbed move re-words the
storage site to `docker/Garage unavailable`.

## 6. The cost (2-vCPU `ubuntu-latest`)

`e2e-pg-s3`: checkout ~5 s; setup-go ~12 s; the build under a minute
warm and 1-2 min cold (the runner's whole `_ci-checks` step takes 2m18s
in run `50311680203`); the pulls (Postgres 310 MB uncompressed, 14 s
here; Garage 71 MB, 4 s here); the script ~1 min (9 s measured locally,
warm). ABOUT 5 BILLED MINUTES per run; `timeout-minutes: 15`. The guard:
`GOFLAGS=-v` costs no time; its step is about a second on the sweep and
heavy legs, and a non-race compile of the server test binary on each of the
four server legs (its `go test -list` is not the battery's -race build).

## 7. The zone, the absorbed move, and what returns

THE ZONE: `.github/workflows/ci.yaml`; `.github/workflows/release.yml`
(the three Go legs' `GOFLAGS`, the default shell, two run lines, three
guard steps); `scripts/ci/` (new: the two scripts, `fixtures/`);
`internal/storage/s3_garage_test.go` (the renamed `s3_minio_test.go`);
`cmd/devtool/pg_skip_guard_test.go`; `openspec/changes/add-ci-pg-s3-e2e/**`.
NOT touched: the `justfile`, any other file under `internal/`, `web/` (A18).

R11, THE ABSORBED MOVE — its acceptance: `internal/storage/s3_garage_test.go`
carries `TestS3ConformanceGarage`: a generic testcontainers container
over the pinned Garage image, its configuration generated into
`t.TempDir()` (R9) and mounted read-only at `/etc/garage.toml`, port
`3900/tcp` mapped, `GET /` awaited to its 403; then the CLI through
`Exec` — the key (its table parsed), `status`, `layout assign`, `layout
apply --version 1`, `bucket create testorama`,
`bucket allow … --read --write --owner`; then the existing
`openS3("testorama?endpoint=…&region=garage&pathstyle=1")` and
`runConformance(t, st)` UNTOUCHED. Any failure of that flow FAILS the
suite (`t.Fatalf`), never a skip; the only skip is a container that
could not start, worded `docker/Garage unavailable`; the pin's first
case names this suite's line. With it the sweep shard holding
`internal/storage` (shard 4 today) stays green the day the guard lands.

RETURNS: the Postgres suites' own containers use the default collation,
not `C` — 26 sites across ten packages (not this zone), queued as its own item.

## 8. What this change needs from `fix-pg-s3-blockers`

NOTHING STRUCTURAL: the same routes, environment and fixtures; the token
read as `.token // .data.token`. ORDER: this change lands AFTER
`fix-pg-s3-blockers`; until then the job is red by design — the
implementation pass runs the script against `main`'s binary and
keeps that log; the probe of 1.2 is its preview. The pull request's own run
is judged only on a base that carries the cure — a rebase, or the two landing
as one train (A15).
