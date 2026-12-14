# Block 3 evidence digest — Server, API + extension architecture

Orchestrator lane, read-only over internal/ + cmd/ + api/ + archive/.
Fable judges THIS document; every claim cites file:line (HEAD-of-lane
accurate). Verbatim excerpts are the load-bearing code itself.

---

## 1. LAYERING — the package graph

Direct internal imports per package (`go list -f Imports`, non-test):

```text
query     -> db ids ingest metrics model storage template
ingest    -> case db events ids metrics model obs plugin storage template
server    -> apiversion auth config db events ids importfmt ingest live mcp
            metrics model netguard notify obs ops orgs plugin query reports
            schedule snapshot storage template tracker triage units version   (24 pkgs)
db        -> model
reports   -> db metrics model storage                  (embed strategy, §6.4)
live      -> config db events ids ingest obs ops
ops       -> auth config db events ids ingest model obs query storage
importfmt -> ingest metrics model plugin
offline   -> config db events importfmt ingest model ops reports SERVER storage
notify    -> db ids      tracker -> db ids ingest model netguard template triage
vcs, storage -> (stdlib only)   schedule -> db events ids
triage    -> db ids ingest model query
case      -> db events ids model
snapshot  -> case db events ingest model storage
mcp       -> apiclient version                        (deliberately thin)
plugin    -> db model version        plugins/* -> standalone format plugins
cmd/testorama, cmd/testo-client -> commands obs version
```

Non-test importers of `internal/server` (the composition root):
`offline` + `commands/full` only. No cycles; `plugin` never imports
`server`; `plugins/*` speak the wire protocol, not a Go dependency.

The seam LAWS are package-comment law, NOT lint law (.golangci.yml:
standard + gosec/bodyclose/noctx/sqlclosecheck/rowserrcheck/errorlint/
contextcheck/nolintlint — no depguard/import-boundary linter):

- read/write split: "Package query … Read-only use of the core data
  plane tables … this package never writes them" (query/rsql.go:1-4).
- one pipeline: "Import produces a batch of ingest.FileInput — the
  exact shapes a local allure-results upload would produce … remote
  imports pass through the same parse, dedupe and testRun-resolution
  path" (importfmt/importfmt.go:6-16).
- MCP thinness: "a THIN WRAPPER over the public v1 REST API via
  internal/apiclient — the same client the CLI uses — so there is zero
  duplicated business logic" (mcp/tools.go:1-8).
- reports = derived view: "There is no report build step anywhere —
  reports are a derived view, not an artifact" (reports/vendor.go:3-6).
- single enforcement point: the auth middleware is "the ONLY
  scope-check point (handlers stay scope-free)" (auth/middleware.go:127).

Boundary facts to weigh:

1. **ingest is the de-facto shared kernel**, not a leaf: 12+ packages
   import it; `ingest.APIError` is the error currency of the whole API
   (778 non-test sites across query/live/tracker/triage/ops/importfmt/
   snapshot/server/plugin). The READ plane imports the WRITE plane's
   package for APIError, `ResolvedSinceFails` (query/service.go:422),
   `GateResult` (:216, :284), `LeaseWarm` (:276).
2. **offline imports server** — the biggest edge, deliberate: the FULL
   server (SPA + v1 API + report mounts) boots on a kernel-picked
   loopback port with `config.Defaults()` (AuthNone) — "the same
   Handler the deployed server runs … zero drift" (offline/offline.go:
   363-389). Memory law: scratch SQLite, not in-memory — "ONE ingest +
   synthesis path (no drift)" (:13-18).
3. **mcp imports neither server nor query** — hosted /mcp executes via
   `selfClient` replaying through the server's ROOT handler (§5.1).

---

## 2. THE QUERY COMPILER — RSQL parse → SQL

Pipeline: `?filter=` → recursive-descent AST (rsql.go) → `compileFilter`
walk → WHERE fragment with `?` placeholders + positional args → caller
wraps final SQL in `db.Rebind` for Postgres (query/service.go:447, :560
— every Query/QueryRow site).

### 2.1 Grammar + registry

Operators (rsql.go:15-28): `== != =gt= =ge= =lt= =le= =in= =out=
=isnull= ~=`, `;` AND, `,` OR; `FilterError` carries token+position
(400 with parser detail). `fieldDef{expr, kind, prop, vocab, sub,
orderExpr, orderNumeric, nullable, label, tokens, propType, derived,
dict, idCol, dialect}` (fields.go:124-145); kinds kString/kNumber/
kDateMs/kBool/kVocab/kProp/kPropNum/kSet/kSub/kMilestone/kPropTyped/
kIsNull/kFTS (:14-72). Three registries: testRunFields (:158-186),
resultFields (:189-222), caseFields (:224-266).

```go
// fields.go:267-276 — built-in first, then property fallback
func resolveTestRun(name string) (fieldDef, bool) {
	if d, ok := testRunFields[name]; ok { return d, true }
	if strings.HasPrefix(name, "_") { return fieldDef{}, false }
	return fieldDef{prop: name, kind: kProp}, true
}
```

`_`-prefixed internal keys hidden; any other key addressable as a
property verbatim (spec 04). Verdict is computed, never stored as
presented: `presentedVerdictSQL` (fields.go:94-111, "history never
rewrites") + severity-rank `verdictOrderSQL` (:114-127) for
order=verdict and the keyset cursor.

### 2.2 Compilation + injection posture

```go
// compile.go:37-46 — guards run first
func compileFilter(n node, resolve resolver) (string, []any, error) {
	if n == nil { return "", nil, nil }
	if err := guardInLists(n); err != nil { return "", nil, err }
	c := &compiled{}
	if err := compileNode(c, n, resolve); err != nil { return "", nil, err }
	return c.sql, c.args, nil
}
```

- **=in= guard**: >1000 values → 413 with guidance (compile.go:28-31,
  :54-73).
- **Unknown field** → 400 `unknown-field` (:111-112); vocab fields
  validate against closed lists (compileColCmp kVocab lane).
- **User data NEVER interpolates into SQL text**: values bind as args;
  operators map through `sqlOp`'s fixed switch (:698-712); IN lists
  build `placeholders(n)` (:714-716). Only registry-owned constants
  (`def.expr`, `def.sub` templates, `def.dict`/`def.idCol`) format in.
- **Property predicates → EXISTS subqueries** with inner-join
  semantics for EVERY operator — "a testRun missing the key is
  excluded whether the operator is ==, != or =out=" (compile.go:1-4,
  :649).
- **LIKE lanes escape user wildcards**: `escapeLike` neutralizes
  `% _ \` (:394-402); comment kSub uses `lower(cc.body) LIKE ?
  ESCAPE '\'` (fields.go:258).
- **Numeric property compare CASTs stored text**: `CAST(p.value AS
  REAL) %s ?` whenever the literal parses numeric (:645-656) — §8.1.
- **kPropTyped** (property_keys registry, "the confirmed type drives
  comparison" — user law, :208-227): int/float → numeric CAST; commit
  → equality only ("commits never sort numerically"); semver base →
  exact equality ("ordering belongs to the derived groups:
  version.major =gt= 1"); date raw → equality only; derived keys
  compare over testrun_derived.num_value.
- **Date literals** expand to unix-ms day bounds (YYYY-MM-DD → lo/hi,
  RFC3339/ms exact, fields.go:297-314); property-date lane is LEXICAL
  on stored text (`v+"%"` LIKE, next-day successors, :659-696).

### 2.3 Dialect split + paging

- Compiled SQL is dialect-neutral `?`; `db.Rebind` → `$n` on Postgres
  at every call site (db.go:384-398).
- FTS is the one compile-time split — `def.dialect` stamped on the def
  COPY by the service resolver ("stamp the copy, never the shared
  def", milestones.go:2105-2114):

```go
// compile.go:434-449 — engine lanes
if def.dialect == "postgres" {
	return fmt.Sprintf(
		"EXISTS (SELECT 1 FROM %s d WHERE d.hash = r.%s AND d.text ILIKE ? ESCAPE '%s')",
		def.dict, def.idCol, likeEsc), []any{"%" + escapeLike(term) + "%"}, nil
}
// SQLite: FTS5 word-prefix MATCH over the dictionary, hashes down to
// the id column. ftsMatchQuery builds the parameter — the SQL stays a
// fixed literal.
```

FTS5 terms: tokens quoted, inner quotes dropped, `*` prefix, ANDed
(:453-481); empty/quote-only terms → honest `0 = 1`, never an error,
never a fallback scan (:429-432, :445).
- ORDER BY parity: NULLS FIRST (ASC) / NULLS LAST (DESC) "so both
  dialects place NULLs like the other" (:805-806); ordering by
  property/set/sub/FTS/milestone/isnull refused with guidance
  (:770-793); mandatory id tiebreaker (:756-764).
- Paging: limit/offset + `?after=` keyset cursor
  (`encodeCursor(fingerprint, cursorValsFromRow(...))`
  service.go:480; MaxOffset 100000 → "use the ?after= keyset cursor
  for deep paging" :352; DefaultLimit 50 / MaxLimit 1000, :28-38).

---

## 3. THE INGEST PIPELINE — upload → staging → dedup → landing → events

### 3.1 Order is normative

"Package ingest implements the data-plane pipeline (spec 02, order is
normative) … Raw storage commits immediately (append-only); DB indexing
commits per batch. Parse errors are per-file (others proceed); a
fail-closed transform aborts the whole batch (409, nothing indexed)"
(service.go:1-11).

Entry `IngestBatch` (:368): WRITE ORG LAW first — "a write NEVER
stamps an empty org" (:369-374); project gate (auto-create flag
single-sourced at `AutoCreateProjects()` :151-156); disk floor 507
(:414-421); `resolveTestRun` (run_ id grammar check, external_ref
identity, or executor.json peek, :507-568); ONE retry lane for lost
first-sighting races (503 `ingest-race`, :450-467).

### 3.2 The transaction seams

`process` (:636): (1) pure parse per file (:651-661) → (2–4) ONE write
transaction `commitBatchRetryBusy` for registry compare + raw staging +
transform hooks + DB landing (:662-678) → quarantine events emit AFTER
the tx ("the standalone outbox write would deadlock on the single
SQLite writer", :679-683) → (5) attachments as content-addressed blobs
post-commit, put-if-absent — "a failed store must fail the batch so the
client retries (the idempotent re-run heals)" (:690-706) → (5a/b/c)
run-artifact globals, metric extraction, perf files — best-effort
(:708-735) → (6) response view + implicit finish (:737-750).

Busy-retry wraps the WHOLE transaction:

```go
// service.go:957-966 — bounded restarts on SQLite lock contention
// (locked-517: … a second process writing the same file can starve even
// a 30s busy_timeout, and snapshot staleness never waits at all) — the
// batch is idempotent (content-addressed raw storage, deterministic ids,
// unique-index race handling), so a restart converges.
```

Only the FINAL attempt's events escape ("quarantine events queued by a
rolled-back attempt would double-emit", :953-955). Deferred audits
queue in-tx, flush post-commit, drop on rollback (:112-140). Same-
testRun writers serialize BEFORE the registry read — Postgres
`SELECT … FOR UPDATE`, SQLite the single writer — "version allocation
below race-free by construction" (:1040-1044).

### 3.3 The dedup laws

Inside `commitBatch` (:981): sha256 → registry compare (:1129-1175):

- same (run, filename) hash → `version 0` "idempotent no-op: counters
  unchanged (spec 02)";
- changed content → `prevVer+1` immutable raw version, "never a silent
  overwrite", superseded results replaced at commit;
- **per-run content dedup** (fix-upload-dedup): "identity is the
  file's sha256, scoped to THIS testRun — the same report bytes
  re-uploaded under different filenames previously landed every file
  as a NEW registry version and multiplied the run's results into
  phantom retries … A real retry re-runs the test: fresh
  timing/status/message bytes → a different hash. Cross-RUN identical
  content is untouched (the dir is the boundary — retry-parity law)"
  (:1117-1131).
- **blob-plane dedup + registry skip** (fix-db-bloat / storage-v3):
  attachment-class files referenced by a same-batch result skip the
  raw copy AND the upload_files row — "One copy of the bytes, one
  TTL"; classification = "parseFile's default branch AND a same-batch
  declared ref" (:1087-1107, :1172-1176). Reverted content stays a
  no-op (:1133-1141).

Batch laws: last-occurrence-wins for duplicate filenames (:410-412);
closed run → 409 + quarantine with batch id (:638-648); fail-closed
transform → 409 `transform-fail-closed` "nothing was indexed — retry
as a unit" (:686-690); internal 500s opaque with correlation id
("driver/SQL/path text … logged internally, never leaked",
:272-278).

### 3.4 Resumable uploads (tus) — the second staging lane

tus.go:34-68: tusd filestore + filelocker in `{storage_root}/
tus-staging/` — "Staging is disposable raw bytes; completion promotes
them into the content-addressed blob store via the SAME PutIfAbsent +
attachments-row + blobs-ledger transaction + attachment.stored outbox
event the batch path uses (internal/ingest storeAttachmentBlob is
unexported and its package is owned by a parallel slice — the SQL is
mirrored here and pinned by tests that assert parity with the batch
lane)". Binding INJECTED into Upload-Metadata at creation, re-checked
on every HEAD/PATCH/DELETE ("a client may not operate on another
project's staged upload by rewriting the URL", :26-33); tus ids
validated `[A-Za-z0-9_-]{1,64}` against path-joins (:20-25). Failed
promotes + shutdown leftovers KEPT — "the NEXT BOOT's recovery pass
(recoverStaged in initTus) re-feeds every completed leftover through
the same promote path" (:65-68, :165-171).

### 3.5 Events + live

Canonical registry (events/events.go, "naming authority", spec 01);
outbox written from the batch transaction; ids monotonic WITHIN the tx
via `ids.NewEventSequencer()` ("several events minted in the same
millisecond would otherwise order 50/50", service.go:1004-1010). Two
view events never enter the outbox. live (spec 05): one multiplexed
SSE stream per session, Last-Event-ID resume with resume:reset on
window overflow (4096), heartbeat-timeout finisher
(live/manager.go:1-6). Postgres fan-out: LISTEN/NOTIFY bridge —
"NOTIFY is only a WAKE-UP, never a transport … correctness never
depends on the bridge, only latency does" (live/bridge.go:1-21);
SQLite keeps the pure poll loop.

---

## 4. API SHAPE — routes, envelopes, errors, drift control

### 4.1 Routes + envelopes + errors

Go 1.22+ method+pattern mux; `Server.routes()` (server.go:585-649)
registers core routes inline then delegates to 34 per-surface
`routesX(m)` registrars, several `[FLAGGED shared-wiring mount: 1
line]` for lane discipline (routes_query.go:26-52 for the query
family). Query lists ride one envelope: `{data, page:{limit,offset,
total}, links:{next}}` — `writeListEnvelope` (routes_query.go:153-174)
server-side, `listEnvelope`/`pageInfo` query-side (query/service.go:
120-142); `next` is the `?after=` cursor rebuilt by `nextLink`
(:117-124). Shared `parseListOpts` (limit/offset/order/after/filter/
group_by/top/format/start range, spec-04 guards, routes_query.go:73-
115). ONE error type API-wide: `ingest.APIError{Status, Code,
Message, Guidance, BatchID?}` (service.go:253-270) with actionable
guidance ("send X-Testrun-Ref: <job#build>, create the testRun first
via POST …", :561-563); `writeErr` maps it verbatim, everything else
opaque-500-with-correlation-id (server.go:663-676). apiclient mirrors
the envelope, caps responses at 4 MiB (apiclient/client.go:136-140).

### 4.2 Drift control — the golden triangle

Three tables describe the surface; three tests pin the pairs:

1. **table → artifact → mux**: `apiRoutes()` — "one hand-structured
   table in code is the single source for the artifact"
   (openapi.go:45-48). `TestOpenAPIGolden` pins api/openapi-v1.json
   byte-for-byte — "a table or schema edit without regenerating the
   file reds CI" (openapi_test.go:18-42; `just openapi`,
   justfile:628-633). `TestOpenAPITableMatchesMountedRoutes` probes
   every documented route over HTTP — a mux text-404/405 fails
   (:44-80).
2. **mux → table (reverse)**: routes_mux_drift_test.go:1-14 — "every
   route the mux actually mounts under /api/v1 must appear in the
   apiRoutes table … http.ServeMux exposes no enumeration API, so the
   routing tree is walked read-only through reflection. The walk is
   loud, never silent" (`muxPatterns` :40-86 walks ServeMux routing
   internals). `undocumentedAPIPrefixes` must stay EMPTY (:30-38).
3. **mux ↔ auth specs**: auth_specs_drift_test.go:1-10 — "a route
   mounted on the mux but missing from specs is silently UNREACHABLE
   (middleware 404), and a spec entry not mounted is a dead
   enforcement rule. Both drift silently unless a test fails loudly";
   wildcards normalized `{}` for structural comparison.

Scale: api/openapi-v1.json = OpenAPI 3.0.3, 231 paths, 321
operations; tags: settings 51, query 48, users 45, triage 43, admin
35, ingest 18, requirements 17, notifications 11, plugins 10, config
8, reports 8, projects 7, metrics 6, imports 5, live 3, uploads 3,
analytics 2, ops 1. Middleware chain (server.go:540-553):
securityHeaders → contentDomain → cors → errorsMiddleware → orgURL →
versioned → authed → orgCheck → mux (auth internals: block 4 §1.3).

---

## 5. MCP + PLUGIN CONTRACT

### 5.1 MCP

11 tools (mcp/tools.go): list_testruns, get_testrun, get_test_results,
get_case_history, search_failures, get_defects, mute_case,
unmute_case, get_report_data, get_metric_series (+ failure-analysis
prompt, prompt.go:26). Each is "one or two HTTP requests whose JSON
answers pass through verbatim (the OpenAPI doc doubles as the tool
documentation)" (tools.go:1-8). AUTH: one API key forwarded as Bearer
— "the SERVER's auth middleware is the enforcement point … a viewer
key can query but cannot mute: the upstream 403 flows back as an MCP
tool error carrying the API's own message and guidance" (:9-14).

Two transports, one assembly: stdio pins ONE apiclient at process
start; hosted /mcp (Streamable HTTP, Mcp-Session-Id handshake, GET
listening stream, DELETE terminate) resolves the client PER CALL —
`selfClient` replays every call against the server's ROOT handler
with the /mcp caller's Bearer (hosted.go:1-20, :46-63; block-4 §5.2:
"no socket, no second service … the exact REST enforcement,
in-process"). STATEFUL sessions swept at 30m idle — "Stateless ids …
would survive termination; Testorama is a single binary" (hosted.go:
71-80).

### 5.2 Plugin lifecycle + contract

Host (plugin/host.go:1-24): discovered → loaded → starting → running ⇄
restarting → stopped; permanent-refusal/N-consecutive-failures →
disabled (circuit breaker). Wire = JSON-RPC 2.0 over stdin/stdout, one
JSON per line, 64 MiB/line cap, stderr host-captured "never protocol";
"plugin→host REQUESTS do not exist in v1" (protocol.go:1-24).
Lifecycle: initialize → initialized → hook traffic → shutdown; host
API semver v1.1.0 (transform/importFormats/issueTemplate/requestEvent
+ claim-check formats, analytics.forwardEvent, progress/cancel,
:26-40). Hooks (hooks.go:3-20): Transform (ingest chain),
IssueTemplate (advisory), RequestEvent (triage), EventHook (routed
events) — "Every hook is synchronous with a per-call budget (default
5 s)". Manifest: `./`-relative clean entrypoint, optional sha256 pin. Isolation verified in block-4 §5.1 (process
group, clean env, symlink refusal, scratch validated as untrusted
input, analytics origins allowlisted). Dispatch: per-batch chain
"resolved ONCE … the recorded chain and the executed chain must agree"
(dispatch.go:108-152, ingest service.go:996-999); fail-open/fail-closed
per manifest (fail-closed → the 409 above).

Format plugins (plugins/junit, otr, xcresult, cucumberjson, wire,
conformance) are external binaries on the same protocol; importfmt
keeps the shared format-id vocabulary — "IDJUnit stays as the SHARED
vocabulary token … even though the implementation now lives in
plugins/junit" (importfmt.go:24-31).

---

## 6. THE DB LAYER

### 6.1 Migrations discipline

"single portable SQL set" (raw SQL, goose, no ORM — repo law):
migrations 00001…00044; dialect-split twins ship as PAIRS
(`00043_storage_v2_labels.{sqlite,postgres}.sql`,
`00044_message_search.{sqlite,postgres}.sql`) filtered by `dialectFS`
BEFORE goose collects — "goose rejects duplicate versions, so the
filter runs before collection" (db.go:60-101). `Migrate` =
provider.Up (embedded FS, :44) + resumable Go-side backfills where
"SQL cannot zstd"/"SQL cannot sha256" (storage_v2 + message_search,
cursor-based, warn-and-retry at next boot, :276-298). sqlc generates
only internal/db/queries (keys/settings); the rest is hand SQL
through Rebind.

### 6.2 Connection + serialization law

Package comment (db.go:1-19), normative — hardened by the locked-517
incident: "single serialized writer — the Write pool has
max-open-conns=1 — plus WAL, busy_timeout and foreign keys on. The
Write pool additionally begins transactions IMMEDIATELY (_txlock): …
when a SECOND process writes to the same file mid-transaction … the
snapshot goes stale and the first write fails SQLITE_BUSY_SNAPSHOT
(517) at once — busy_timeout never fires for it". DSN pragmas
(:160-181): WAL, busy_timeout(30000), FK ON, synchronous NORMAL,
auto_vacuum INCREMENTAL, journal_size_limit 64MiB, cache 64MB, mmap
128MiB. Read pool: 8 conns, deferred txs. Postgres: pools ×8 + 60s
ping retry for cold-DB starts (:203-243); `warnNonCCollation` —
C-collation ruling, warns when SHOW lc_collate ≠ C (:246-257).

```go
// db.go:384-388 — Rebind rewrites `?` placeholders to the dialect's
// form ($1, $2, … for Postgres; unchanged for SQLite). Queries in this
// codebase contain no literal `?` inside string constants, so
// positional rewriting is safe.
```

`IsSQLiteBusy` classifies 5/261/517/773; the srv build tag links NO
sqlite driver (serverless = PG-only; sqlite_driver.go/sqlite_none.go
tag pair) — "only non-srv binaries pay for the ~10MB pure-Go driver".
One-time auto_vacuum conversion with a 2×-disk guard; "VACUUM cannot
run inside a transaction" → two Execs + WAL truncate (:300-360).

### 6.3 Baseline-DB pattern (test infra)

"The per-process baseline DB (owner ruling, openspec add-ci-speed):
ONE migrated schema per test binary; every newEnv copies it instead of
running the full migration chain per test … The baseline is migrated
but EMPTY … Lazy by design: a focused `go test -run TestX` that never
boots an env pays nothing" (server/baseline_db_test.go:1-23).

### 6.4 Reports embed strategy

Vendored pinned `@allurereport/web-awesome` 3.16.0
(reports/vendor.go:17-28; VENDORED.md upgrade checklist), data files
synthesized on demand — "no report build step anywhere". Offline
export reuses the same synthesis (offline/export.go; the CSP-by-
construction guarantee: block-4 §4.3).

---

## 7. PRIOR CHANGES' CLOSURE (archived, this zone)

- 2026-10-31-add-core-data-plane — spec 01/02: schema, idempotent ingest, outbox, EXISTS-property law.
- 2026-10-31-add-query-live-api — spec 04/05: RSQL compiler, envelopes, keyset cursor, SSE.
- 2026-10-31-add-api-versioning — /api/v1 + spec 10 OpenAPI golden discipline (§4.2).
- 2026-11-02-add-import-formats / add-remote-import (+11-10, +identity) — importfmt registry; same-pipeline law.
- 2026-11-02-add-tus-uploads — resumable staging lane (§3.4); 2026-11-10-fix-tus-pool-race — bounded Close drain.
- 2026-11-02-add-streaming-import / 2026-11-05-add-import-parallel — bounded streaming + parallel import.
- 2026-11-02-add-fs-sharding / add-volume-watcher — FS sharding; watch mode.
- 2026-11-02-add-state-snapshots — snapshot import/export plane.
- 2026-11-02-add-mcp-server — stdio MCP + thin-wrapper law; 2026-11-03/11-add-mcp-remote — hosted /mcp selfClient; 2026-11-05-add-mcp-oidc — OIDC RS.
- 2026-11-03-add-plugin-system / 2026-11-06-add-plugin-platform / add-format-plugins-2 — protocol v1.0→v1.1; formats externalized.
- 2026-11-03-add-scheduling — self-contained 5-field cron engine (schedule/cron.go:1-16, vixie day semantics).
- 2026-11-03-add-virtual-projects / 2026-11-12-fix-virtual-project-resolution — kind='virtual' discriminator; fail-closed resolver.
- 2026-11-04-add-deletion-hiding / add-quality-gates / add-run-artifacts — hide+purge GC grace; gates; run_artifacts (00033).
- 2026-11-06-add-storage-analytics-retention / 2026-11-12-add-usage-precompute (+fix-usage-freshness) — job registry; usage API into the openapi table.
- 2026-11-11-fix-db-bloat-and-storage-view — auto_vacuum, WAL hygiene, blob-plane dedupe (attachments landed TWICE, ~474MiB extra).
- 2026-11-12-add-storage-v2 / v3 — zstd content pass (00043 pair); registry-skip (~43k rows/report ≈ 190MiB).
- 2026-11-12-fix-test-dedup / 2026-11-14-fix-upload-dedup — retry-parity law; per-run sha256 dedup (§3.3).
- 2026-11-12-add-message-search — FTS dictionaries (00044 pair), FTS5-vs-ILIKE lanes.
- 2026-11-13-fix-filter-unification (+round-2) — RSQL grammar unified across surfaces.
- 2026-11-11-add-upload-lease — lease handshake (00042), warm/cold refresh law (service.go:1050-1075).
- 2026-11-10-add-orgs-tenancy / add-space-scope / 2026-11-12-add-spaces-first-class — org_id stamping (00028/38/39); WRITE ORG LAW.
- 2026-11-10-add-serverless-deploy (+reduce-srv-binary) — LISTEN/NOTIFY bridge; srv PG-only tag.
- 2026-11-12-add-audit-followups — Postgres Rebind sweep (queries/rebind.go), Def(name) lookups.
- 2026-11-10-add-artifact-ledger-pending-fix — PENDING globals healed by late files (service.go:708-714).

---

## 8. OPEN QUESTIONS — probe hardest (zai pre-review)

1. **Postgres-only 500s from `CAST(value AS REAL)` on junk property
   text** (compile.go:649-656, :251-256, :316). The kProp fallback
   casts RAW stored text to REAL whenever the LITERAL parses numeric —
   SQLite coerces 'abc'→0.0 silently; Postgres raises 22P02 → opaque
   500 while ANY one row for that key holds non-numeric text. No
   value-text guard exists anywhere in the compile lane; the typed-prop
   registry confirms type per KEY but the unregistered kProp lane is
   bare. Does any PG test cover numeric-property filters over a
   mixed-value key?
2. **Rebind's no-literal-`?` law is a comment, not a check**
   (db.go:384-398). Any future SQL string constant containing `?`
   (LIKE pattern, JSON literal, FTS MATCH term embedded in SQL)
   silently rebinds to `$n` on PG only. audit-followups swept existing
   queries once; nothing stops regression. Related seam:
   compileSetCmp/compileSubCmp format `def.sub` templates with
   `%s`-slots — registry-owned today, but placeholder/arg parity (the
   multi-slot law, compile.go:328-337) is the only invariant; what
   pins it?
3. **The golden triangle pins ROUTES, not SCHEMAS** (§4.2). apiRoutes
   RespRef/BodyRef components are hand-written; nothing asserts a
   handler's JSON actually matches its documented schema — envelope
   drift (a field renamed server-side) is invisible to CI until a
   client breaks. No contract test replaying real responses against
   the openapi components was found.
4. **ingest as shared kernel + comment-law layering** (§1). The error
   currency lives in the WRITE plane; 12 packages import ingest; no
   depguard. Moving APIError to a leaf touches everything; not moving
   it means every read-plane file compiles against ingest. Settled
   law or drift-in-progress? (mcp shows the counter-pattern:
   apiclient only.)
5. **Tus landing SQL is mirrored, not shared** (tus.go:34-40 — the
   comment admits the parallel-slice ownership). Blob ledger +
   attachments row + outbox event exist in TWO implementations pinned
   by parity tests. Probe what those tests assert (all three writes?)
   and whether the mirror has drifted (org_id stamping —
   audit-fixes-3's tus-collab finding: which copy got it?).

Smaller, half-verified: (a) `offline.Listen` boots the FULL server
with `config.Defaults()` (AuthNone, loopback-only per config.go:559,
:121) on 127.0.0.1:0 — every route incl. admin/settings mutations is
reachable by any local process that discovers the port; (b)
`guardInLists` walks pre-compile but kSet vocab validation re-walks
values — confirmed all kinds bound (kSub/kFTS single-value, kProp
in/out guarded, kSet in/out guarded) but the bounds live in two
places.

---

*Sources: internal/{query,ingest,server,db,reports,live,ops,importfmt,
offline,notify,tracker,vcs,schedule,triage,case,snapshot,storage,mcp,
plugin,plugins,events,apiclient,config}, api/openapi-v1.json,
justfile, .golangci.yml, openspec/changes/archive/ (§7).*
