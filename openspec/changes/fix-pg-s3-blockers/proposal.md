<change type="fix" scope="api-query, server-ops, serve">A `v0.1.0-alpha.2` deployment on Postgres (C collation) and S3 cannot be used: the project list fails with SQLSTATE 42803 and every upload panics; its boot banner also lies about the bind address. Three defects of two classes — SQL that only SQLite forgives, and a nil pointer carried in an interface — cured in one change with one lane: (1) the project listing and the single-project read group by the project's primary key alone while selecting and ordering by the joined space's columns; (2) both serve wirings hand the ingest service a typed nil `*ops.Checker` under S3 storage, and the next batch dereferences it; (3) the banner prints a loopback for a wildcard bind and never names `TESTORAMA_BASE_URL`. One law per defect; no pixel moves.</change>

## Why

### The findings, and their evidence (measured on `main` `a65e02b2` before any edit; the logs under `/home/tobias/.tmp-ci/fix-pg-s3-logs/`)

| Item | Found by | What the code does today | Measured here | The cure |
| --- | --- | --- | --- | --- |
| 1 | the user's report of Dec 18, item 1 (P0) | `(*query.Service).Projects` selects `sp.name, sp.slug, sp.icon_hash, sp.id`, orders by `sp.position, sp.name`, and groups by `p.id` alone | the NEW Postgres leg, run on the UNMODIFIED query: `ERROR: column "sp.name" must appear in the GROUP BY clause or be used in an aggregate function (SQLSTATE 42803)` — the report's own line (`10-red-proof-projects-postgres.log`) | `GROUP BY p.id, sp.id` — the space's primary key makes every `sp.*` column functionally dependent (`design.md` §2) |
| 1b | this spec's audit (the brief's "every other GROUP BY") | `(*query.Service).GetProject` — the single-project read — carries the same join, the same `GROUP BY p.id` and selects `sp.name` | the same leg reds on it the moment the listing is cured (one statement below in the same file) | the same cure, pinned by the same leg (§3) |
| 2 | the user's report, item 2 (P0) | both serve wirings declare `var checker *ops.Checker`, leave it nil under S3, and pass it into `ingest.Options{Disk: checker}` — an interface field; the service's `s.opt.Disk != nil` is true for a typed nil, and `CheckDisk` locks a nil receiver's mutex | read from the source: `diskcap.go`'s `c.mu.Lock()` is the frame the report printed; `cmd/testorama-srv/serve.go` (the `Dockerfile.srv` build path) carries the same lines (§5) | a nil-safe `CheckDisk` AND a wiring that stores a true nil (§4) |
| 3 | the user's report, item 10 (P2, taken here: the same file, three lines) | `listenerURL` replaces an unspecified host with `127.0.0.1`; the banner never reads `BaseURL` | read from the source: a `0.0.0.0:8080` bind prints `http://127.0.0.1:8080`; the docs' own team example already shows the `0.0.0.0` line the code does not print | the listener's own address, and `base_url=` when set (§6) |

The owner's standing word, carried verbatim: **"Make sure to
implement all this. Run multiple lanes if possible .."** and, earlier
the same day, **"User oidc create issue is highers prio. If it is
landed create a new alpha release build .."** Its reading here: the
report's P0 items 1 and 2 block the deployment outright and are this
change; item 3 (the end-to-end job) is its own lane
(`add-ci-pg-s3-e2e`), the OIDC item its own; item 10 rides here because
it lives in the file item 2 cures and moves no pixel.

### The asks, verbatim (the user's report, items 1, 2 and 10 — spec content, carried whole; the deployment's hostnames are NOT carried into the repository, by the master's word)

**Item 1.** "The UI shows "Projects unavailable: internal error; quote
correlation id 4895250ed57b". Log:
`"query internal error","correlationId":"4895250ed57b", "err":"ERROR: column \"sp.name\" must appear in the GROUP BY clause or be used in an aggregate function (SQLSTATE 42803)"`
Cause: `internal/query/service.go`, `(*Service).Projects`: the query
selects `sp.name, sp.slug, sp.icon_hash, sp.id` and orders by
`sp.position, sp.name`, but only has `GROUP BY p.id`. SQLite accepts
this; Postgres only accepts columns that depend on the grouped primary
key. Fix: `GROUP BY p.id, sp.id` (`sp.id` is the primary key of
`spaces`, so all `sp.*` columns become valid). Then check every other
`GROUP BY` that selects columns of a joined table, especially queries
that join `spaces`. In `internal/query/virtual.go` the queries near
lines 433, 475 and 676 also select `sp.name` and are suspects."

**Item 2.** "`POST /api/v1/projects/{p}/uploads` → Traefik answers 502;
the log shows a nil pointer panic: `internal/ops.(*Checker).CheckDisk(0x0,
…) internal/ops/diskcap.go:38` / `internal/ingest.(*Service).IngestBatch(…)
internal/ingest/service.go:649` / `internal/server.(*Server).handleProjectUpload
internal/server/handlers.go:63`. Cause: `internal/commands/full/serve.go:133`
declares `var checker *ops.Checker`. With S3 storage it stays nil but is
passed as `ingest.Options{Disk: checker}`. A nil pointer stored in an
interface is not equal to nil, so `if s.opt.Disk != nil` is true and
`CheckDisk` dereferences nil. Fix: `var checker ingest.DiskChecker` (an
interface, nil unless the storage is fs), or set `Disk` only when the
checker is not nil. Also make `(*Checker).CheckDisk` safe on a nil
receiver. Check other options that pass a nil pointer into an interface
in the same way, for example the serverless flavor in `Dockerfile.srv`."

**Item 10.** "**Startup log:** it says `serving on http://127.0.0.1:8080`
even when bound to `0.0.0.0:8080`. Print the real bind address and
`TESTORAMA_BASE_URL`."

The master's brief, its rulings verbatim: "The proposed cure
`GROUP BY p.id, sp.id` (the `spaces` primary key makes the `sp.*`
columns valid). AUDIT every other `GROUP BY` that selects or orders by
columns of a joined table …: list each in the design with its verdict."
"Cure both ways: the variable typed as the interface (nil unless the
storage is fs) AND `(*Checker).CheckDisk` safe on a nil receiver (say
what it answers: no cap). Audit the other option fields that take a
pointer into an interface (the serverless flavor under
`internal/commands/` and `Dockerfile.srv`'s build path included): list
each with its verdict." "print the REAL bind address and
`TESTORAMA_BASE_URL`, never a hardcoded loopback."

## What changes

**C1 — the two project reads group by both primary keys.** In
`internal/query/service.go`, `Projects` and `GetProject` read
`GROUP BY p.id, sp.id`. On Postgres the grouping set now contains the
whole primary key of each joined table whose columns the statement
selects or orders by outside an aggregate (`p.*` and `sp.*` alike); on
SQLite the groups are the same rows they were (a project has at most
one space, so the extra key splits nothing). The audit of every other
`GROUP BY` in the tree — thirty-six statements over sixteen files —
finds no other in default: each groups the columns it selects, or
selects from a grouped subquery with no outer GROUP BY
(`design.md` §3). The report's three `virtual.go` suspects are plain
joins with no aggregation: not the class.

**C2 — the disk checker is a true nil without a filesystem.** One
function, `ops.WireDisk(storage.Storage)`, derives the pair both
constructors take — the server's `*ops.Checker` (compared as a pointer)
and the ingest service's `ingest.DiskChecker` (an interface, left a
true nil unless the backend is a filesystem). Both serves call it —
`internal/commands/full/serve.go` and `cmd/testorama-srv/serve.go` — so
the serverless flavor is cured by the same line. And
`(*ops.Checker).CheckDisk` on a nil receiver answers no cap: the zero
`DiskUsage` and no error. The audit of every option field and every
interface parameter at the two wiring sites finds this one shape alone
(§5).

**C3 — the banner states the real bind address.** The banner's content
is one record — the listener's own address under its scheme, the db,
storage and auth schemes, and `base_url=` when `TESTORAMA_BASE_URL` is
set — rendered styled on a terminal and as the same greppable line when
piped. `listenerURL` loses its loopback substitution. A wildcard bind
prints the listener's own report — `http://0.0.0.0:8080`, or
`http://[::]:8080` on a dual-stack host — and the e2e banner reader still
extracts the first token after `serving on`.

## What does NOT change

- **The SQLite pins of the listing** (`spaces_test.go`): their seed,
  their order and their space fields are the Postgres leg's seed and
  assertions; the cure moves no SQLite row.
- **The server's own checker.** `server.New`'s fifth parameter stays
  `*ops.Checker`, the `Server.checker` field stays a pointer, and
  `handleHealth`'s `s.checker != nil` stays a pointer compare — it was
  never wrong. `(*Checker).State` is not made nil-safe: no interface
  carries a `*Checker` anywhere but `ingest.DiskChecker`, whose one
  method is `CheckDisk` (`design.md` §8).
- **The banner's prefix and fields.** `testorama: serving on ` stays
  the line's anchor (`serve_stop_test.go`, `cmd/testorama/e2e_test.go`'s
  reader); `db=`, `storage=` and `auth=` stay; the styled rendering
  stays styled. The docs' example lines stay as printed — the team
  example already shows `http://0.0.0.0:8080` and becomes true on a host
  whose listener reports the IPv4 wildcard (a dual-stack host prints
  `[::]:8080` for the same bind); the others bind loopback and are
  unchanged.
- **The serverless flavor's own log records** (`testo-server: listener
  up`, `ready`): they already print `ln.Addr().String()`. Their
  `ui_external_url` boolean is another knob (`TESTORAMA_UI_EXTERNAL_URL`)
  and another change's.
- **No pixel moves**: `web/` is untouched (an empty diff under it is
  the A18 proof; no UI review is owed). No migration, no API shape, no
  document.

## The acceptance (A4: behaviour, never mechanics)

- **P1 — the Postgres leg of the two project reads**
  (`internal/query/projects_postgres_test.go`, in the tree with this
  spec; it IS the red proof): on a C-collated database the listing
  answers in bucket order with the space fields, the run count and the
  last-run stamp; the single read answers the same row and the honest
  404. **RED on the code as it reads** (logged); GREEN on the cure (a
  scratch probe, logged and reverted). Mutant **M1** — `GROUP BY p.id`
  restored on either read — red.
- **P2 — the wiring built with S3 storage yields no checker**
  (`internal/ops`): over a backend opened from an `s3://` URL as serve
  opens it, the service's checker compares equal to nil and the
  server's is nil; over a filesystem both are set to one checker.
  Mutant **M2** — the typed pointer stored into the interface — red.
- **P2b — both call sites take the pair from the one function**: one
  leg per serve (`internal/commands/full` for `Serve`,
  `cmd/testorama-srv` for `serve`), each judged alone and each READING
  its own assembled options — the nil-safe receiver makes a typed nil
  inert at runtime, so no boot can see it. Mutant **M2c** — the
  pre-change lines restored at ONE site — reds that site's leg alone.
- **P3 — a nil checker answers no cap** (`internal/ops`):
  `CheckDisk` on a nil `*Checker` in the interface returns the zero
  usage and no error, and the usage is over no positive cap. Mutant
  **M2b** — the nil guard removed — red (a panic).
- **P4 — the banner's fields** (`internal/commands/full`): a wildcard
  bind with a base URL reads `testorama: serving on http://0.0.0.0:8080
  (db=postgres storage=s3 auth=keys base_url=https://testo.example)`
  piped, the same fields styled; a loopback bind without one reads the
  pre-change shape with the bound port and no `base_url` token.
  Mutant **M3** — the loopback substitution restored — red; mutant
  **M3b** — the `base_url` field dropped — red.

## Queued (returned to the master, not absorbed — A16)

- **The end-to-end job** (the report's item 3): Postgres (C collation)
  + S3, `testorama serve` under `auth=keys`, upload by batch and by
  tus, the UI's read endpoints, a fail on any 5xx and on any `panic
  serving` — its own lane, `add-ci-pg-s3-e2e`; this change's pins are
  the unit legs it would rest on.
- **A static sweep for the GROUP BY class**, the sibling of the rebind
  sweep (`internal/server/it_postgres_rebind_sweep_test.go`): a
  Go-expression walker over the SQL literals that judges every grouped
  statement's select and order list against its grouping set. The
  audit here is by reading (§3) and holds for today's tree; a sweep
  would hold for the next statement. The owner's call, its own change.
- **`SELECT DISTINCT … ORDER BY` on a joined column** — Postgres's
  sibling refusal (42P10) — was not audited here; the brief scoped the
  audit to GROUP BY. One line in the queue, with the sweep above.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/fix-pg-s3-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost
words; `openspec validate fix-pg-s3-blockers --strict`; `bash
scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md` §6.
