# Design: fix-pg-s3-blockers

Short by intent: three cures, the two audits the brief orders, the pins.
Facts were read from the tree at `a65e02b2` and measured on this box
(Docker 29.10.2, `postgres:17-alpine`); the logs are under
`/home/tobias/.tmp-ci/fix-pg-s3-logs/` (`10-` the red proof, `11-` the
cure's probe).

## 1. The three laws (the delta's sentences, as they will read)

- `api-query :: Grouped reads are valid on every dialect`: "every column
  it selects or orders by outside an aggregate SHALL be a grouping
  column, or belong to a table whose whole primary key is among the
  grouping columns … The project listing (`(*query.Service).Projects`)
  and the single-project read (`(*query.Service).GetProject`) SHALL
  group by the project's primary key together with the space's".
- `server-ops :: The disk checker is a true nil without a filesystem`:
  "The serve wiring SHALL derive the disk-cap pair (the checker the
  server takes, the checker the ingest service takes) from the storage
  backend by ONE function … both set when the backend is, or wraps, a
  filesystem; both NIL otherwise … the ingest service's checker … SHALL
  be a true nil there, never a typed nil pointer … `(*ops.Checker).CheckDisk`
  on a nil receiver SHALL answer no cap — the zero `DiskUsage` and no
  error — and never panic."
- `server-ops :: The boot banner states the real bind address`: "The full
  binary's boot banner SHALL state the address the listener bound as the
  listener reports it … a wildcard bind reads `0.0.0.0:8080` or
  `[::]:8080`, never a loopback substituted for it … the banner SHALL
  carry `base_url=` with `TESTORAMA_BASE_URL` when that is set".

All three are ADDED blocks (the rooted assembler derives both delta
files from them; the root letters are untouched, 0 lost words). No
main spec states the listing's SQL, the checker's wiring or the banner
today (`storage :: Disk hygiene floor` states the alarm's law, not its
absence; `server-ops :: A cancelled serve refuses every TCP listener
bind` states the bind's refusal, not its banner).

## 2. Item 1 — the rule Postgres applies, and the cure

The manual (SELECT, the GROUP BY clause, read on 2026-12-18): "When
`GROUP BY` is present, or any aggregate functions are present, it is
not valid for the `SELECT` list expressions to refer to ungrouped
columns except within aggregate functions or when the ungrouped column
is functionally dependent on the grouped columns … A functional
dependency exists if the grouped columns (or a subset thereof) are the
primary key of the table containing the ungrouped column." SQLite has
no such rule: it picks one row per group for the loose column.

`Projects` and `GetProject` read `FROM projects p LEFT JOIN testruns l
… LEFT JOIN spaces sp … GROUP BY p.id` and select `sp.name` (the
listing also `sp.slug, sp.icon_hash, sp.id`) and order by
`sp.position, sp.name`. `p.id` is the primary key of `projects`
(`00001_core.sql`: `id TEXT PRIMARY KEY`), so every `p.*` column is
dependent and legal; `sp.id` is the primary key of `spaces` (`id
VARCHAR(30) PRIMARY KEY`) and is NOT in the grouping set, so every
`sp.*` column is 42803. The cure adds `sp.id` to both statements'
`GROUP BY`: both tables' whole primary keys are grouped, every `p.*`
and `sp.*` column is dependent, select and order lists alike (the
executor judges the order list by the same rule — the red proof's
statement carries both lists and fails; the probe's green carries both
and passes).

**SQLite is unchanged in result.** A project has at most one space
(`sp.id = p.space_id` on a unique key) and at most its own runs: the
group `p.id` already determined `sp.*`; adding `sp.id` splits nothing.
The probe ran the listing's SQLite pins beside the Postgres leg on the
cured statements: green (`11-probe-cure-green.log`).

## 3. Item 1 — the audit: every GROUP BY in the tree (non-test Go under `internal/` and `cmd/`; no sqlc query file carries one), with its verdict

The rule applied: a statement is in default when it aggregates AND a
column of a joined table appears in its select or order list outside
an aggregate while that table's primary key is not in the grouping set.
"OK" = every such column is grouped, or the statement selects from a
grouped subquery with no outer GROUP BY, or it is single-table.

| # | Symbol — file | Shape | Verdict |
| --- | --- | --- | --- |
| 1 | `(*query.Service).Projects` — `query/service.go` | `projects p LEFT JOIN testruns l LEFT JOIN spaces sp`; selects `sp.*`; orders by `sp.position, sp.name`; `GROUP BY p.id` | **DEFECT** — the report's |
| 2 | `(*query.Service).GetProject` — `query/service.go` | the same join; selects `sp.name`; `GROUP BY p.id` | **DEFECT** — same class, found here |
| 3 | `(*auth.UserStore).restampVirtualBindings` — `auth/spaces.go` | `projects p JOIN virtual_project_members m`; `SELECT p.space_id … GROUP BY p.space_id` | OK: the one selected column is the grouped one |
| 4 | `blobledger.Referrers[…].MissingRows` (attachments, case_comment_attachments+`case_comments cc`, run_artifacts, spaces) — `blobledger/blobledger.go` | `SELECT <cols>, COUNT(*) n … GROUP BY <the same cols>` (the comment-attachments leg joins `cc` and groups `cc.created_at` too) | OK |
| 5 | `blobledger.liveGroupLegs` — `blobledger/blobledger.go` | `SELECT org_id, <hash col> AS hash, COUNT(*) n FROM <one table> … GROUP BY org_id, <hash col>` | OK |
| 6 | `blobledger.reconcileDriftScan`, `reconcileInserts` — `blobledger/blobledger.go` | `FROM (… UNION ALL … ) u GROUP BY org_id, hash` inside a subquery; the outer select joins `blobs b` with no GROUP BY; the inserts' `SELECT org_id, hash, MAX(size) … GROUP BY org_id, hash` | OK |
| 7 | `links.typeUsage` — `links/links.go` | `SELECT type_key, COUNT(*) … GROUP BY type_key` | OK |
| 8 | `(*metrics.QueryService).Registry` — `metrics/query.go` | `metric_rows` alone; `GROUP BY name, type, unit` | OK |
| 9 | `ingest.ResolvedSinceFailsBatch` — `ingest/verdict.go` | `SELECT x.testrun_id, COUNT(*) FROM (…) x GROUP BY x.testrun_id` | OK |
| 10 | `(*ingest.Service).SnapshotRequirementCoverage` — `ingest/requirements.go` | `requirements r JOIN requirement_links rl LEFT JOIN case_aggregates a`; selects `r.id, r.key` + aggregates; `GROUP BY r.id, r.key` | OK |
| 11 | `(*db.DB).RollupProjectDay` — `db/analytics.go` | `testruns t LEFT JOIN (promoted-value subquery) pv`; `GROUP BY COALESCE(t.milestone_id, ''), SUBSTR(COALESCE(pv.value,''),1,n)`; the select list's non-aggregates are bound constants and the same two expressions | OK (same expression in both lists — the file's own "PK law" comment) |
| 12 | `(*query.Service).RequirementMatrix` — `query/requirements.go` | `test_results r JOIN requirement_links rl`; `GROUP BY rl.requirement_id, r.testrun_id` | OK |
| 13 | `(*query.Service).runGroupsCore` — `query/service.go` | `agg AS (SELECT <group cols>, aggregates FROM ranked … GROUP BY <group cols>)`; the outer select has no GROUP BY | OK |
| 14 | `(*query.Service).Properties` — `query/service.go` | the `per_key` CTE (`GROUP BY p2.key`) and the main query (`testrun_properties p JOIN testruns l JOIN per_key`; `GROUP BY p.key, p.value, per_key.testRuns ORDER BY p.key`) | OK |
| 15 | `(*query.Service).Facets` — `query/service.go` | `SELECT <expr>, COUNT(*) … GROUP BY <expr>`; `… JOIN (DISTINCT property subquery) fv … GROUP BY fv.value` | OK |
| 16 | `(*query.Service).suggestValues` — `query/service.go` | `SELECT p.value, COUNT(DISTINCT …) … GROUP BY p.value`; `SELECT <expr>, COUNT(*) … GROUP BY <expr>` | OK |
| 17 | `(*query.Service).CaseStatusCounts` — `query/service.go` | `test_cases c` alone; `GROUP BY <the selected status expression>` | OK |
| 18 | `(*query.Service).compareMajorityBranch` — `query/compare.go` | `SELECT lv.value, COUNT(*) … GROUP BY lv.value ORDER BY n DESC, lv.value` | OK |
| 19 | `(*query.Service).widgetCountsByLabel` — `query/dashboards.go` | `SELECT lv.value, aggregates … GROUP BY lv.value ORDER BY 2 DESC, 1` | OK |
| 20 | `(*query.Service).ResolveRefs` — `query/resolve.go` | `SELECT UPPER(SUBSTR(id,…)), COUNT(*), MIN(id) … GROUP BY UPPER(SUBSTR(id,…))` | OK |
| 21 | `obs.testRunCollector.collectActive`, `.collectRatio` — `obs/collector.go` | `testruns` alone, grouped on `project_id`; a grouped subquery under an ungrouped outer select | OK |
| 22 | `ops.ProjectDBBytes`, `ops.PinnedUsageAll`, `ops.WriteUsageSnapshots` ×2 — `ops/usage.go` | single tables grouped on `project_id`; `(SELECT DISTINCT project_id, hash …) a JOIN blobs b … GROUP BY a.project_id` | OK |
| 23 | `ops.ProjectUsageAll`, `ops.quotaScopeStats` — `ops/quota.go` | `… GROUP BY live.project_id`; `SELECT a.hash, MAX(b.size), COUNT(*) … GROUP BY a.hash` | OK |
| 24 | `(*server.Server).usageRowCounts` ×2 — `server/routes_storage.go` | `test_results`, `attachments` alone; `GROUP BY project_id` | OK |

The report's three `virtual.go` suspects (`v.db.Read.QueryRowContext` in
`VirtualStore`'s member lookups and the definition read): each is a
plain `SELECT … FROM projects p LEFT JOIN spaces sp …` with no
aggregate and no GROUP BY — not the class. The other `spaces` joins
(`(*auth.UserStore).UserSpaces`: `SELECT DISTINCT … ORDER BY sp.slug`,
a selected column; `resolveSpaceAssignments` ×2: plain joins;
`(*auth.UserStore).ListSpaces`: plain) aggregate nothing.

**Verdict: two statements, both in `query/service.go`, both cured.**
The audit is by reading; it holds for this tree (the sweep that would
hold for the next statement is queued in the proposal).

## 4. Item 2 — the typed nil, cured both ways

A nil `*ops.Checker` stored in the `ingest.DiskChecker` interface makes
an interface value whose type word is `*ops.Checker` and whose data
word is nil: `s.opt.Disk != nil` compares the interface to the nil
INTERFACE, which it is not. `IngestBatch`'s disk floor
(`if s.opt.Disk != nil { usage, derr := s.opt.Disk.CheckDisk(ctx) … }`)
therefore calls `CheckDisk(0x0, …)`, whose first receiver touch is
`c.mu.Lock()` — the frame the report printed. The server's own
copy was never wrong: `Server.checker` is a pointer FIELD, compared as
a pointer in `handleHealth`.

**The wiring, once.** `ops.WireDisk(st storage.Storage) ops.DiskWiring`
returns the pair the two constructors take: `Checker *ops.Checker` and
`Disk ingest.DiskChecker`, both left at their zero values unless
`storage.AsFS(st)` finds a filesystem (through the compression wrapper,
as today), then both set to one `NewChecker(fsys.Root())`. `Disk` is
set only on that branch — a struct field of interface type is a true
nil until something is stored in it. Both serves call it:
`disk := ops.WireDisk(st)`, `ingest.Options{Disk: disk.Disk, …}`,
`server.NewWithOptions(…, disk.Checker, …)` — the serverless flavor's
`serve` (`cmd/testorama-srv/serve.go`, the `Dockerfile.srv` build) by
the same three lines, so the defect copied there is cured once.

**The receiver, nil-safe.** `(*Checker).CheckDisk` gains, before its
context check, `if c == nil { return ingest.DiskUsage{}, nil }`: no
checker means no cap — the zero usage (`UsedRatio` 0, over no positive
ratio) and no error, so the floor's `derr == nil && usage.OverCap(ratio)`
is false and the batch proceeds, exactly as a nil option would have let
it. The nil check is first: a nil checker has no context to honour.

**Why `ops` is the home.** `ops` imports `storage` and `ingest` already
(`go list`; `storage` imports no internal package — no cycle), and both
binaries import `ops`; `internal/commands/full` would drag the fat
command tree into `testo-server`. `offline.go`'s two `ops.NewChecker(…)`
calls build a real checker over a real directory and are untouched.

## 5. Item 2 — the audit: every option field and every interface parameter at the two wiring sites (`internal/commands/full.Serve`, `cmd/testorama-srv/serve`), with its verdict

The shape in default: a local or field of CONCRETE POINTER type, left
nil on a path, assigned or passed into a field or parameter of
INTERFACE type, and nil-compared there. A pointer field compared as a
pointer, an untyped `nil` literal, an omitted interface field (its zero
value is a true nil) and a nil slice are all safe.

| # | Field / parameter | Declared type | What the wiring passes | Verdict |
| --- | --- | --- | --- | --- |
| 1 | `ingest.Options.Disk` | interface `ingest.DiskChecker` | `checker` — `*ops.Checker`, nil under S3 (both serves) | **DEFECT** — the report's |
| 2 | `ingest.Options.Transforms` | `[]Transform` | untyped `nil` (full) / omitted (srv) | OK: a nil slice |
| 3 | `ingest.Options.Metrics` | `*obs.Metrics` | not set here; `AttachMetrics` stores a pointer and guards `m == nil` on the pointer | OK |
| 4 | `ingest.Options.MaxBatchFilesFn` | `func() int` | a non-nil closure (full) / omitted (srv) | OK |
| 5 | `server.NewWithOptions`'s `checker` parameter → `Server.checker` | `*ops.Checker` | the same nil `checker` | OK: a pointer parameter into a pointer field, nil-compared in `handleHealth` |
| 6 | `server.Options.Manager` | `*config.Manager` | `mgr` (non-nil, full) / omitted (srv) | OK |
| 7 | `server.Options.Triage` | `*triage.Settings` | omitted | OK |
| 8 | `server.Options.TriageCtx`, `.TrackerCtx`, `.JobsCtx` | `context.Context` | omitted at both sites — the zero value, a true nil | OK here (a typed-nil context is no caller's habit in the tree) |
| 9 | `ingest.NewService`'s `st`, `server.NewWithOptions`'s `st` | interface `storage.Storage` | `storage.Open`'s value: a constructed backend, or the error path's untyped `nil` (returned with its error) | OK |
| 10 | `storage.AsFS`'s `fsys != nil` guard | `*storage.FS` (concrete) | `return nil` on a non-filesystem | OK: a pointer compare |
| 11 | `config.NewManager`'s `overrides` | interface `config.OverridesReader` | untyped `nil` (full) | OK |
| 12 | `config.NewSettings`'s `audit` | `config.AuditFunc` | untyped `nil` | OK |
| 13 | `obs.InitOTel`'s `m`, `log` | `*obs.Metrics`, `*slog.Logger` | `srv.Metrics()`; untyped `nil` | OK |
| 14 | `ingest.Service.transformSrc` (beside the wiring) | interface `ingest.PluginHooks` | `plugin.NewTransformDispatcher(…)` — constructed — at `routes_plugin.go`'s attach; untyped `nil` at its detach | OK |

**Verdict: one shape, at two sites, cured once (§4).**

## 6. Item 3 — the banner: one record, two renderings

Today `listenerURL(ln, scheme)` renders `scheme://127.0.0.1:<port>`
whenever the listener's IP is unspecified (`0.0.0.0`, `::`, an empty
host) — a "URL to open" for the loopback default that became a lie for
a wildcard bind — and the banner never reads `eff.BaseURL`. After: a
small record built from the listener and the effective config —
`scheme`, the address as `ln.Addr().String()` gives it (the REAL bind:
`0.0.0.0:8080`, `[::]:8080`, `127.0.0.1:<the picked port>`), the db,
storage and auth schemes, and `base_url` = `eff.BaseURL` ("" = absent)
— is the ONE source of both renderings: the piped line
`testorama: serving on http://0.0.0.0:8080 (db=postgres storage=s3 auth=keys base_url=https://testo.example)`
and the styled line (`Bold("serving on")`, `Accent(url)`, `Dim(field
list)`) built from the same field list. The address keeps its scheme so
the first token after `serving on` stays a URL — `serveBannerURL`
(`cmd/testorama/e2e_test.go`) cuts at the first space and requires an
`http(s)://` prefix. Every e2e but one binds loopback, its banner and
extracted URL unchanged; `TestE2EServeInsecureBindOptIn` boots `--addr
0.0.0.0:0` three times, so its banner and extracted URL move to
`http://0.0.0.0:<port>` (on a dual-stack host, where the listener reports
the IPv6 wildcard for the same bind, `http://[::]:<port>`) and it stays
green (`waitForServeBanner` requires only an `http(s)://` token; the
probe takes the port alone);
`TestTLSListenerRoundTrip`'s pin on `listenerURL` (`"https://" +
ln.Addr().String()`) is already the new law. The serverless flavor's records are untouched (§"What does NOT
change" of the proposal).

## 7. What a test pins (A4: behaviour, never mechanics)

**P1 — the Postgres leg** (`internal/query/projects_postgres_test.go`,
`TestProjectsListingPostgres`, in the tree with this spec). A disposable
`postgres:17-alpine` with `POSTGRES_INITDB_ARGS=--locale=C
--encoding=UTF8` (the report's CloudNativePG shape; the test READS
`datcollate` and refuses to run on anything but `C`), migrated, seeded
with two spaces by position, their members, two loose projects and two
runs on one member. `Projects` answers in bucket order
`alpha, zeta, mid, root-a` with each row's space id/name/slug, `alpha`'s
run count 2 and last stamp 9, the loose row's empty space fields;
`GetProject` answers `alpha`'s and `root-a`'s rows and the honest 404.
Skips loudly without docker (`skipPostgresLane`). **RED on the code as
it reads**: `10-red-proof-projects-postgres.log` — the report's own
line, `column "sp.name" … (SQLSTATE 42803)`, on the UNMODIFIED query.
**GREEN on the cure**: the scratch probe applied `GROUP BY p.id, sp.id`
to both statements and ran this leg beside the SQLite listing pins
(`11-probe-cure-green.log`); the edit was reverted byte-for-byte.
**M1** — `GROUP BY p.id` restored on either read — red (the listing's
red is the proof above; the single read's is the same statement).

**P2 — the wiring** (`internal/ops`, recommended `diskwire_test.go`).
Over a backend opened from `s3://bucket?region=…&endpoint=…&pathstyle=1`
with `t.Setenv` credentials (no network: the client is lazy; compression
wraps it as it does in production), `WireDisk` yields `Disk == nil` as
an interface and `Checker == nil` as a pointer; over a filesystem
backend both are set and equal. **M2** — the typed pointer stored into
the interface (the pre-change shape inside the function) — red.

**P2b — both call sites take the pair from the one function** (two legs,
one per site, each judged ALONE: `internal/commands/full` for `Serve`,
`cmd/testorama-srv` for `serve`). The nil-safe receiver (P3) makes a
typed nil INERT at runtime, so no boot can tell a true nil from a
guarded one — the leg READS its serve's assembled options (or the
source that assembles them), never inferring from behaviour: under an
S3-opened backend the ingest options' `Disk` compares equal to nil AS AN
INTERFACE and the checker handed `server.NewWithOptions` is nil. Two
mechanics satisfy it, the implementer's choice: each serve's
`ingest.Options` assembly is a function its leg calls under the
S3-opened backend and reads; or a `go/ast` read of the serve's own
source (the repo's idiom — `serve_context_test.go`, `srv_test.go`)
judging the options literal's `Disk` and `server.NewWithOptions`'s fifth
argument to be fields of one `ops.WireDisk` call's result, and no local
of type `*ops.Checker` declared in the function. A leg that cannot find
its site reds (fail-closed, the rebind sweep's vacuity guard). **M2c** —
the pre-change lines (`var checker *ops.Checker` … `Disk: checker`)
restored at ONE site — reds that site's leg and leaves the other's
green; recorded once per site.

**P3 — the nil receiver** (`internal/ops`). `var c *Checker; var dc
ingest.DiskChecker = c; usage, err := dc.CheckDisk(ctx)`: no panic, the
zero usage, no error, `!usage.OverCap(0.9)`. **M2b** — the nil guard
removed — red (the panic).

**P4 — the banner** (`internal/commands/full`, recommended
`serve_banner_test.go`). A record over a wildcard listener, `scheme`
http, `BaseURL` set: the piped line reads byte for byte
`testorama: serving on http://0.0.0.0:8080 (db=postgres storage=s3 auth=keys base_url=https://testo.example)`
(a `postgres://` database URL; `postgresql://` prints `db=postgresql` —
the scheme verbatim) and the styled rendering carries the same fields in the same order (read
through a recording style function, its marks stripped). Over a
loopback listener (a kernel-picked port) with no `BaseURL`: the line
reads `testorama: serving on http://127.0.0.1:<port> (db=… storage=…
auth=…)` with no `base_url` token. **M3** — the loopback substitution
restored — red. **M3b** — the `base_url` field dropped — red.

## 8. Alternatives considered and rejected

- **Listing every selected and ordered column in `GROUP BY`** (the
  classic cure): valid on both dialects, brittle — the next `sp.*`
  column added to the select list reds Postgres until the group list
  grows too; the primary-key law needs no maintenance.
- **`MAX(sp.name) …` / a correlated subquery for the space columns**:
  hides the join's cardinality instead of stating it; the PK grouping
  says what is true (one space per project).
- **`ANY_VALUE(sp.name)`**: not a Postgres function.
- **Setting `Disk` only when the checker is non-nil** (`if checker !=
  nil { opts.Disk = checker }`): the report's second option; one-way —
  the next typed nil in the next interface is fatal again. The brief
  rules both ways; the one function makes the right shape the only one
  both serves can write.
- **Changing `server.New`'s parameter to the interface**: widens the
  zone into `internal/server` for a parameter that was never wrong.
- **A slog record instead of the banner line**: breaks the greppable
  contract (`serve_stop_test.go`, the e2e reader) for no gain; the
  record's fields are pinned instead.
- **`(*Checker).State` nil-safe too**: never reached through an
  interface (§4); two lines of unneeded law. The master may fold it.

## 9. Risks and their bounds

- **The C-collated container**: measured — `--locale=C --encoding=UTF8`
  boots, migrates and reports `datcollate = C` (the red proof passed
  its collation assertion before reaching the red). Without docker the
  leg skips loudly (the counted marker), as every Postgres lane does;
  the CI leg that runs it on every merge is the queued e2e change.
- **Two binaries touched**: `cmd/testorama-srv` compiles under
  `Dockerfile.srv`'s overlay (`dist_none.go`); `ops` is already in its
  import graph, so the overlay and the binary's size are unchanged.
  `just build srv` (the `Dockerfile.srv` build) and the srv package's
  tests cover it.
- **The banner's shape moves for wildcard binds**: from a loopback lie
  to the bound address; the docs' team example (`--addr 0.0.0.0:8080`)
  already shows the new line on a host whose listener reports the IPv4
  wildcard — a dual-stack host prints `[::]:8080` for the same bind.
  Loopback boots (every dev loop, every e2e but that one) print what
  they printed.
- **A nil checker now answering "no cap"** could mask a wiring mistake:
  P2 pins the pair function and P2b the two call sites, so the mistake
  cannot ship; the receiver guard is the second door, not the first.

## 10. The zone

Owned: `internal/query/service.go` (the two `GROUP BY` lines alone — a
SHARED file: the master's zone map hands them to this lane);
`internal/query/projects_postgres_test.go` (new, in the tree);
`internal/ops/diskcap.go` (the nil guard) and a new
`internal/ops/diskwire.go` + `diskwire_test.go` (the one wiring
function and its pins); `internal/commands/full/serve.go` (the wiring
call — and, under the assembler mechanic, its options assembly factored
into a function; the banner record and its rendering) and new
`internal/commands/full/serve_banner_test.go` (P4) +
`internal/commands/full/serve_wiring_test.go` (P2b's leg);
`cmd/testorama-srv/serve.go` (the wiring call — and, under the
assembler mechanic, its options assembly factored into a function) and a
new `cmd/testorama-srv/serve_wiring_test.go` (P2b's leg); this change's
directory. Untouched: `web/**` (the A18 proof: an empty diff),
`internal/server/**`, `internal/ingest/**`, `openspec/specs/**`
(archived by the master), `docs-site/**` (its loopback examples are true
after the change; its team example's wildcard line is the listener's
report — §9), `internal/offline/offline.go`.
