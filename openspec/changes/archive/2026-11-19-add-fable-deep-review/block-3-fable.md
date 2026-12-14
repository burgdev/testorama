# Block 3 — Server, API + extension architecture — fable's judgment

VERDICT: NOT HAPPY (round 1) — open musts: B3-01, B3-02, B3-03, B3-04

Advisor mode: I judged `block-3-evidence.md` and spot-checked fourteen
narrow excerpts I distrusted. Confidence is tagged per finding:
**[read]** = I read the code; **[derived]** = follows from code I read
plus engine semantics, not executed; **[digest]** = I rely on the
digest; **[probe]** = unverified, the named test decides.

The digest is honest about what it quotes, and its content held
wherever I checked (the `ingest/service.go` cites in §3.2 run 10–15
lines early after `:680`). Its weakness is that it quotes package
comments as seam laws without checking them against the code. Two of
the five laws in §1 are false as written, and three of my four musts
sit behind a comment the digest took at its word.

The skeleton is sound: the outbox with NOTIFY as a wake-up only, the
MCP self-replay through the root handler, the EXISTS property law, the
opaque 500 with a correlation id, the dialect-twin migration filter and
the route drift tests are all right. The findings are about seams that
were declared but never given an owner.

---

## Must-findings (each with its test)

### B3-01 — numeric property comparison is wrong on both dialects [read + derived]

`B3-01 | must | internal/query/compile.go:255, :316, :644-656; internal/db/migrations/00001_core.sql:268 | Numeric property filters CAST stored text at query time, chosen by sniffing the literal. Postgres raises on junk text (opaque 500) and compares at float4; SQLite coerces junk to 0 and returns wrong rows. | Project numerics at WRITE time into a DOUBLE PRECISION column; no CAST left in the compiler; equality on untyped keys is always string. | y`

Digest probe 1 is real and understated. Four legs, one cause:

- **Postgres 500** (the digest's leg). `CAST(p.value AS REAL)` raises
  22P02 on any non-numeric text the executor reaches. The `p.key = ?`
  conjunct is no protection: Postgres does not promise conjunct order,
  so on a scan that is not driven by the key index the cast can run
  over other keys' rows. A key whose own values are all numeric can
  still 500.
- **SQLite wrong answers** (missed). `CAST('abc' AS REAL)` is 0.0 and
  `'12abc'` is 12.0. `retries=lt=5` returns every testrun whose value
  is `n/a`. This is the default dialect and it fails silently.
- **float4 on Postgres** (missed). `REAL` is 4-byte there. Integers
  above 2^24 collide: a pipeline id near 1.5e9 has a spacing of 128; a
  ms timestamp near 1.7e12 has a spacing of 131,072 (131 s).
  `testrun_derived.num_value REAL` (00001_core.sql:268) has the same
  flaw and carries the date-ms projection. The project already knows:
  00005_case_aggregates.sql:12-15 says "REAL (PG float4) is banned
  here". The ban never reached the compiler or migration 00001.
- **Literal sniffing** (missed). `isNumericLiteral` is
  `strconv.ParseFloat` (fields.go:332), which accepts `inf`, `nan`,
  hex and exponents. `team==inf` compares numerically and finds
  nothing. An unregistered commit key with the short sha `1234e56`
  becomes 1.234e59: out of range for float4, so a 500 on Postgres.
  `version==1.10` matches `1.1`. And `==` casts while `=in=` compares
  strings (:614-640), so `x==5` and `x=in=(5)` disagree about `5.0`.

Fix: `testrun_properties.num_value DOUBLE PRECISION NULL`, filled at
ingest by a strict decimal grammar (finite only), indexed
`(key, num_value)`; `testrun_derived.num_value` becomes DOUBLE
PRECISION; the numeric lanes compile to `p.num_value IS NOT NULL AND
p.num_value <op> ?`. Existing DBs get a resumable Go-side backfill
(the 00043/00044 pattern). A migration lint fails `just check` on
`REAL` in a column definition or a CAST; it also catches the three
`success_ratio` casts (fields.go:177, query/service.go:553,
obs/collector.go:104). The predicate becomes index-served (Block 5).

FABLE-DECIDED: on untyped property keys, `==`, `!=`, `=in=` and
`=out=` are always exact string comparison; only `=gt= =ge= =lt= =le=`
with a numeric literal use the numeric projection. This is the user's
law ("the confirmed type drives comparison") applied to the unconfirmed
case: no confirmed type, no numeric equality. It changes behavior
(`build==42` no longer matches `42.0`); confirmed int/float keys keep
numeric equality.

Tests, both dialects: `TestPropertyNumericCompareMixedValues` (one key
holding `10`, `abc`, `12abc`, empty, `1e5`, `1234e56`; `=gt=5` returns
exactly the numeric rows, never a 500);
`TestPropertyBigIntPrecision` (1500000001 and 1500000002 are
distinguishable); `TestDerivedDateMsBoundary` (a row 30 s past the
bound is on the right side).

### B3-02 — `~=` and `=isnull=` on a property compile to broken SQL [read, not executed]

`B3-02 | must | internal/query/compile.go:114-118, :283, :683-685, :698-714; rsql.go:98 | The parser accepts all 12 operators on any field; the three property lanes never check the operator and sqlOp's default returns "?". branch~=main compiles to "p.value ? ?": three placeholders, two args, opaque 500 on both dialects. | sqlOp returns (op, ok); property lanes whitelist operators with guidance; a compile conformance matrix pins every field × operator. | y`

The column lanes do this correctly (`stringPred` :525 and `numberPred`
:554 return a FilterError). The property lanes format
`sqlOp(cmp.op)` straight into SQL. `branch~=feat` is the first thing a
user tries after learning `message~=timeout`, and filter unification
put this grammar on every surface. Same lane, smaller: `==` with a
value list is refused for columns (:137) and silently uses
`values[0]` for properties.

I traced this by reading and did not execute it. If the test shows a
400, this closes as my error.

The fix that matters is the gate: **a compile conformance matrix**.
Every field in the three registries, plus one untyped key and one key
per confirmed type, × every operator × a representative value. Each
cell is either a FilterError (400) or SQL where the `?` count equals
`len(args)` AND which executes on SQLite and Postgres. That one test
would have caught B3-01's Postgres leg and B3-02, and it is the answer
to the placeholder-parity half of digest probe 2.

FABLE-DECIDED: `prop=isnull=true` is implemented, not refused: NOT
EXISTS on the key (`false` → EXISTS). The inner-join law leaves no
other way to ask "testruns that lack this property", and the question
is about the key, not a value, so the law's reasoning does not apply.
`~=` on a property is a 400 whose guidance names `==` and the
full-text fields.

### B3-03 — plugin IPC runs inside the instance's only write transaction [read]

`B3-03 | must | internal/ingest/service.go:983, :1255, :957-966; transform.go:83-98 | applyChain calls out-of-process transform plugins (5 s budget each, per the digest) between BeginTx and Commit. On SQLite that transaction is the single writer for every org; a slow plugin stalls all writes, and each busy restart (up to 4) re-invokes every plugin. | Run the chain before the transaction over the parsed results; the transaction only lands. | y`

The db package law is one writer, `BEGIN IMMEDIATE`, max-open-conns=1.
The locked-517 incident was this class: something slow under that
lock. Here the slow thing is third-party code. Uploads from other
projects, session writes, triage and the outbox all wait behind it.
On Postgres it is a `FOR UPDATE` row lock and an idle-in-transaction
connection held across IPC.

The chain is a function of parsed results and needs no transaction.
Fix: resolve the chain once (read pool), apply it after parse and
before `commitBatchRetryBusy`, record the same chain value inside the
transaction (the "recorded = executed" law holds). No-op re-uploads
pay for a transform they did not need; an advisory read-pool registry
pre-check can prune them later.

FABLE-DECIDED: spec 02's "order is normative" is an observable order
(raw kept, then transformed, then indexed), not a lock-holding order.
A fail-closed abort happens before the transaction and stores nothing;
the 409 guidance ("retry as a unit") is already correct for that. The
spec 02 delta records it.

Tests: `TestTransformDoesNotHoldWriter` (a transform blocked on a
channel; a write to an unrelated project completes meanwhile);
`TestBusyRestartDoesNotReinvokeTransforms` (injected SQLITE_BUSY,
Apply called once).

### B3-04 — the blob ledger has no owner, and the reconcile destroys correct rows [read + derived]

`B3-04 | must | internal/ops/quota.go:303-339, gc.go:819-828; ingest/service.go:2286, globals.go:391-401; query/collab.go:207, :536; server/tus.go:910 | blobs is mutated from 11 sites in 5 packages. The sweep marks three referrer tables; the reconcile counts two. A blob referenced only by run_artifacts gets refcount 0 and then its ledger row deleted on every reconcile pass. | One blobledger package owning Ref/Unref and ONE referrer list that drives reconcile and sweep; grep gate. | n`

Digest probe 5 asked whether the tus mirror drifted. It did not (see
B3-06). The real shape is wider: four packages increment the ledger
with four hand copies of the upsert, and the decrement idiom is pasted
five times (globals.go:391, collab.go:536, gc.go:428, quota.go:833,
:1030).

The copies have diverged where it counts. `sweepBlobs` marks
`attachments`, `case_comment_attachments` and `run_artifacts`; its
comment records that the third was added after "the GC reaped every
run-artifact blob past grace". The reconcile was never taught:
quota.go contains no mention of `run_artifacts`. Step 1 rewrites
refcount to attachments + comment refs (0 for a run-artifact-only
blob); step 3 deletes ledger rows with no referrer in those two
tables. The object survives because the sweep marks it, but its bytes
leave the ledger. If quota reads the ledger, as the tus comment says
("the quota joins would miss the ledger row"), run artifacts become
uncounted storage after the next pass. That is a quota bypass, and it
is the same forgotten-referrer bug fixed once already, one function
away. Smaller divergence: collab's upsert writes `compressed_size` 0
and lacks the backfill clause the other three carry.

I read steps 1–3 and the mark list. I did not read how usage is
derived, so the test decides the user-visible size of this.

Fix: `internal/blobledger` (imports db only). `Ref(ctx, ex, org, hash,
size, stored, now)`, `Unref(ctx, ex, org, hash)`, and one `Referrers`
list of (table, live predicate) that generates the reconcile COUNT,
the reconcile NOT EXISTS and the sweep's mark scan. A fourth referrer
becomes one line. Gate in `just check`: `INSERT INTO blobs|UPDATE
blobs|DELETE FROM blobs` outside the package = 0.

Tests: `TestReconcileKeepsRunArtifactLedger` (run-level artifact only;
after reconcile the row exists with refcount 1 and usage includes its
bytes); a property test (random ref/unref interleavings over the three
referrers, then reconcile is a no-op).

---

## Should-findings

`B3-05 | should | internal/ingest/service.go:709-722, :2029-2114, :2260-2306 | [read] Attachments land AFTER the batch commit. A failure there returns 500 for a batch whose results are already indexed and announced, and storage-v3 made the blob plane the only copy: a crash or a client that does not retry loses the bytes. Each attachment costs one read, one write transaction and one standalone outbox transaction. | Content-addressed order: PutIfAbsent the blobs BEFORE the batch transaction (idempotent; the sweep already reaps ledger-less orphans, gc.go:848-850), then ref rows + ledger + attachment.stored events INSIDE it (result ids are computed in-transaction, :1240). The batch becomes atomic and N+1 transactions become one. The late-attachment lane stays. | n`

`B3-06 | should | internal/server/tus.go:884-960 | [read] The tus landing SQL is statement-identical to the batch lane today, org stamp included (audit-fixes-4 finding 5 reached this copy). The drift is the event: attachment.stored carries {name,hash,ref,dedup,resultFile} from ingest (service.go:2302) and {name,hash,ref,dedup,resultId,via} from tus (:926). One event type, two contracts for webhooks and plugin EventHooks. blobKeyTus and effectiveMimeOf are mirrors too. The stated reason (a parallel slice owned the package) was a scheduling fact and has expired. | Export one ingest landing function taking a reader plus a precomputed hash; delete the mirror and its parity tests; the payload is the union (resultId, resultFile, via always present). Sits on B3-04. | n`

`B3-07 | should | internal/ingest/service.go:666-681 | [read: the comment; digest for the rest] Raw staging (file writes for the whole batch) also runs inside the single write transaction. The retry comment calls raw storage content-addressed, so nothing forces it under the lock. | Put raw bytes before the transaction; the registry rows point at them. Block 5 owns the number: writer hold time per batch on the 25k fixture, and p95 for 8 parallel uploads. | n`

`B3-08 | should | internal/query (19 files, 16,867 lines) | [read] The read/write seam law is false. The package comment says it "never writes" the core tables; the package holds 91 write statements in 9 files, including UPDATE testruns (milestones.go:534, :676, :696) and the blobs ledger (collab.go:207, :536). query is really "everything that is not ingest": the compiler, read lists, settings, milestones, requirements, collaboration, dashboards, virtual projects. | Correct the comment now. Extract writers by domain: milestones → internal/milestone, collab → internal/case (exists), settings → internal/settings, requirements → internal/requirement. query keeps rsql/compile/fields, the read services and the cursor, and is constructed with the read pool only, which makes the law a compile-time fact. | n`

FABLE-DECIDED (B3-08): no big-bang split. The comment is corrected in
the next lane; each domain moves when a lane next touches it, and
collab moves first because it is the one writing the ledger (B3-04).

`B3-09 | should | internal/ingest (APIError), .golangci.yml | [digest + read] Digest probe 4 is drift in progress, not settled law. The read plane compiles against the write plane for an error type and three value types. All five seam laws are comments; two are already false (B3-08 and the "one pipeline" law, B3-06). | Leaf package internal/apierr (stdlib only) with "type APIError = apierr.Error" left in ingest, so the 778 sites compile unchanged and migrate mechanically. GateResult, ResolvedSinceFails, LeaseWarm move to model. Then depguard: query ↛ ingest; mcp → apiclient + version only; plugin ↛ server; only offline + commands → server; reports ↛ ingest. Also: writeErr type-asserts (server.go:665), so a wrapped APIError becomes a 500; use errors.As. | n`

`B3-10 | should | internal/server/openapi.go (2,983 lines, 253 RespRef), openapi_test.go | [read: no validator is wired] Digest probe 3 is real. The triangle pins routes, not bodies. MCP passes REST JSON through and names the OpenAPI document as its tool documentation, so a wrong schema misleads agents as well as clients. | Extend TestOpenAPITableMatchesMountedRoutes: over the seeded demo dataset, validate each 2xx JSON body against its component, and one error per route against APIError (santhosh-tekuri/jsonschema/v6 is already an indirect dependency). An undocumented field fails. 73 operations declare no 2xx schema: list each with its reason (204, SSE, binary). | n`

`B3-11 | should | api/openapi-v1.json | [read: census by script] The wire has no naming law. Schema properties: 397 camelCase, 169 snake_case in one artifact (ActivityList.data[].createdAt beside AuditList.data[].created_at; BatchResult.batchId beside KeyCreate.expires_at). Query parameters: 5 snake_case, 1 camelCase (includeArchived). GET responses: 19 use the full {data,page,links} envelope, 60 are {data} without page, 55 are other objects. | State the law; lint it in the golden test with a shrink-only allowlist; rename before the first stable tag. Census the 60 {data} responses for unbounded lists. | y`

FABLE-DECIDED (B3-11): JSON properties are camelCase (the majority,
Allure's own JSON, the SPA's native shape). Query parameters are
snake_case (`group_by`, `start_from`; `includeArchived` becomes
`include_archived`). The lint ships now; the 169 fields sit on an
allowlist that may only shrink. Any list that can grow without bound
gets the full envelope.

`B3-12 | should | internal/query/compile.go:434-450 | [read] The same ~= filter returns different rows per dialect. SQLite: each whitespace token is a word-prefix, ANDed, any order, diacritics folded. Postgres: one case-insensitive literal substring. "timeout connect" matches both words anywhere on SQLite and only the adjacent phrase on Postgres; "meout" matches on Postgres only. Saved filters are not portable. | Postgres conforms: 'simple' tsvector with prefix lexemes ANDed, the tsquery built from sanitized tokens and bound as one parameter (the ftsMatchQuery pattern), GIN on the dictionary in the 00044 Postgres twin. Gate: one corpus, one term list, identical hash sets on both dialects, deviations listed. Cheap first step: per-token ILIKE ANDed. | y`

FABLE-DECIDED (B3-12): the SQLite semantics are the law, because
SQLite is the default dialect and word-prefix AND is what the search
box promises. It also retires the `ILIKE '%…%'` scan (Block 5).

`B3-13 | should | internal/db/db.go:381-399 | [read] Digest probe 2, Rebind half: real but latent. Rebind rewrites every "?" byte; the no-literal-"?" rule is a comment. | Make Rebind skip quoted literals (about 15 lines) and pin it with a unit test containing '?'. The law becomes a mechanism. The parity half of the probe is B3-02's matrix. | n`

`B3-14 | should | internal/server/server.go:585-649, openapi.go, auth specs, routes_mux_drift_test.go:40-86 | [digest] 321 operations live in three hand tables pinned pairwise. Drift is loud, which is good, but every new route is three edits in three shared-wiring files (rule 3 makes those single-owner, so lanes queue), and the reverse test walks ServeMux internals by reflection, which a Go release can break. | Now: a recording registrar (s.handle appends each pattern) replaces the reflection walk. Later: one route{method, pattern, scope, handler, doc} declaration that mounts, feeds the auth specs and feeds apiRoutes. | n`

FABLE-DECIDED (B3-14): no big-bang unification. The registrar lands
now; new surfaces adopt the single declaration first; the three drift
tests stay as the net until the last table is derived.

`B3-15 | should | internal/mcp/tools.go, internal/apiclient/client.go:136-140 | [digest] "Thin" is right for authorization and logic and wrong for output. Tools pass REST JSON through verbatim, capped at 4 MiB; an agent's context is the scarce resource and one list call can exhaust it. | Shaping is presentation, not business logic: default limit ≤ 20, a fields projection, a per-tool result cap near 50 KB with an explicit truncated marker naming the cursor, plus B4-08's read-only/destructive annotations. The digest says eleven tools and names ten: re-show the list. | n`

`B3-16 | should | internal/mcp/hosted.go:71-80, internal/server/tus.go:34-68 | [digest, probe] The digest justifies in-memory MCP sessions with "Testorama is a single binary". One binary is not one instance: add-serverless-deploy built the NOTIFY bridge because instances are plural. Per-process state I can see: MCP sessions, the tus staging directory and file locks (the "next boot" recovery never sees an ephemeral disk), the login buckets, the principal cache (B4-14), plugin child processes. The scheduler is fine (DB-leased, schedule/tick.go:4). | One table in DEVELOPMENT.md: each state → single-instance-only, shared, or how it degrades. The srv build refuses or documents tus and hosted MCP to match. | n`

## Nice-findings

`B3-17 | nice | internal/ingest/service.go:981-1692 | [read] commitBatch is about 710 lines, one function, one transaction. Five files in the zone exceed 2,000 lines (query/service.go 3,064; openapi.go 2,983; ingest/service.go 2,903; query/settings.go 2,172; query/milestones.go 2,134). | After B3-03 and B3-05 move work out, split commitBatch into named stages on a batchTx struct. | n`

`B3-18 | nice | internal/offline/offline.go:377-390 | [read] Two things share the package: the static export (needs reports) and Listen, a second composition root (needs server). | Move Listen to commands so offline stops importing server. Cross-block: Listen boots config.Defaults(), mode none, on loopback, so B4-04's Host/Origin gate must cover it; its test should include this listener. | n`

`B3-19 | nice | internal/server/routes_remoteimport.go (1,809 lines) | [probe] A routes file of that size suggests orchestration in the handler layer; the digest does not describe it. | Re-show its function list; if it holds logic, it belongs beside importfmt. | n`

`B3-20 | nice | internal/query/compile.go:653-655; internal/ingest/service.go:2263 | [read] A dead branch (the != case repeats what sqlOp already returns). strings.NewReader(string(content)) copies every attachment once more than needed (bytes.NewReader; Block 5). | Delete; replace. | n`

---

## The digest's five probes, judged

| # | Probe | Judgment |
|---|---|---|
| 1 | Postgres 500s from `CAST(value AS REAL)` | **Real, must** → B3-01. Understated: the SQLite leg returns wrong rows silently, the cast is float4 on Postgres, and the literal sniff misreads `inf`, `nan` and sha-like values. |
| 2 | Rebind's no-literal-`?` law; placeholder parity | **Half latent, half live.** Rebind: latent → B3-13. Parity: already broken in the property lanes → B3-02, and the matrix test pins it. |
| 3 | The triangle pins routes, not schemas | **Real, should** → B3-10. The naming census (B3-11) shows what unpinned schemas drift into. |
| 4 | ingest as shared kernel, comment-law layering | **Real, drift in progress** → B3-09. The cheap move is a type alias. The larger miss is B3-08: the digest took the query comment as a law. |
| 5 | Tus landing SQL mirrored | **Real but mis-scoped.** The SQL has not drifted; org_id is stamped in both copies. The event payload has (B3-06), and the true problem is the ledger's eleven writers (B3-04). |
| (a) | `offline.Listen` boots mode none | **Real, Block 4's** → covered by B4-04 if its gate includes this listener (B3-18). |
| (b) | `=in=` bounds live in two places | **Noise.** Both bound; the B3-02 matrix covers it. |

## What section 8 did not ask

1. Whether the seam laws in §1 are true. Two are not (B3-08, B3-06).
2. What runs inside the write transaction (B3-03, B3-07).
3. What an unsupported operator does on a property (B3-02).
4. Who owns the blob ledger, and whether reconcile and sweep agree on
   the referrers (B3-04).
5. Whether the two FTS lanes return the same rows (B3-12). The digest
   describes both and never compares them.
6. What the post-commit attachment pass costs when it fails (B3-05).
7. The API's shape beyond the query lists: 270 operations get no word
   on envelope or naming (B3-11). The evidence pack's recorded traces
   (review-plan item 3) are absent from the digest.
8. MCP output size (B3-15), and single binary versus single instance
   (B3-16).

Not judged, because the digest gives them a sentence or less:
`reports/synthesize.go`, the snapshot plane, the live manager's
internals, streaming and parallel import, notify, vcs.

## The extension contract

The plugin contract is right for this product and I would not change
its shape: JSON-RPC over stdio, no plugin→host requests, a per-call
budget, a manifest-declared failure policy, format plugins as external
binaries on the same wire with a conformance suite. It keeps the
single static binary and lets plugins be written in any language.
Its one architectural defect is where the host calls it from (B3-03).

FABLE-DECIDED (answer to B4-12's hand-off): no WASM sandbox now.
Plugins are operator-trusted code, as Block 4 says to state. Because
v1 has no plugin→host requests, the protocol is transport-agnostic; a
pure-Go WASM runtime can become a second transport for transform
hooks later without a contract change. Record it as an option, not a
plan.

Other Block 4 hand-offs: the typed org scope (B4-05) belongs in the
same leaf layer as `apierr` (B3-09); every signature I read threads
`org string`. The egress client factory (B4-09) belongs to netguard,
and its bare-`http.Client` rule joins the B3-09 lint set. MCP
annotations (B4-08) are folded into B3-15.

## Cross-block hand-offs

- Block 4: run artifacts escape quota after a reconcile (B3-04);
  `offline.Listen` under B4-04 (B3-18).
- Block 5: the property predicate becomes index-served (B3-01); the
  Postgres FTS lane is a substring scan today (B3-12); writer hold
  time per batch and under 8 parallel uploads (B3-03, B3-07); three
  round trips per attachment (B3-05); the attachment byte copy (B3-20).
- Block 6: docs for the filter semantics that change (B3-01 equality,
  `=isnull=` on properties, `~=` parity) and for the wire naming law.

## Round 2 — re-show only this

The four must tests red-then-green, on both dialects where named; the
compile conformance matrix output (cells that 400, cells that
execute); the reconcile result for a run-artifact-only blob and how
usage is derived; the MCP tool list; the function list of
`routes_remoteimport.go`; the census of the 60 `{data}` responses;
the ID diff.

VERDICT: NOT HAPPY (round 1) — open musts: B3-01, B3-02, B3-03, B3-04

---

## Round 2

Advisor mode again. I read the round-1 findings, the `fix-b3-musts`
proposal, tasks and spec delta, and spot-checked commit `bb1a78c`
where I distrusted it: `model/proptypes.go`, both 00045 twins,
`db/backfill_props_num.go`, the compiler's property lanes, every
`testrun_properties` writer, every remaining `CAST(` in non-test Go,
the transform move and its single call site, the `blobledger`
Referrers list and its reconcile SQL, and the names of the new tests.
I executed nothing. Tags are the same as round 1: **[read]**,
**[derived]**, **[probe]**.

### Per original finding: closed or not

**B3-01: closed in the query compiler. A cast of the same class
survives outside it (B3R2-01).** [read] All five
`testrun_properties` writers carry `model.PropNumProjection`: ingest
batch :1382, executor props :2853, live heartbeat, snapshot import, and
the backfill. Each `DO UPDATE` refreshes `num_value` together with
`value`. The two `testrun_derived` writers (analytics.go:263,
milestones.go:1925) already wrote `num_value`. The compiler has no
CAST left on property text. Untyped ordering reads `p.num_value` only
when the literal passes the same strict grammar the writer uses.
Untyped `== != =in= =out=` compare strings. The confirmed int/float
lanes and the derived lanes read `num_value`. The float4 leg is closed
on PG (DOUBLE PRECISION on both columns; SQLite REAL is float8
already). The junk tests and big-int tests exist on both dialects.
Not delivered from the round-1 fix text: the migration/CAST lint, the
three `success_ratio` REAL casts, and `TestDerivedDateMsBoundary`
(B3R2-01, B3R2-05).

**B3-02: closed.** [read] Both property lanes now handle `=isnull=`
(key-absent `NOT EXISTS`/`EXISTS`, routed to `testrun_derived` for
derived keys) and refuse `~=` with the guidance the ruling asked for.
The untyped lane whitelists its eight operators and refuses value
lists on non-list operators. The silent `values[0]` is gone from both
lanes. `sqlOp` still returns `"?"` by default. Today that is
unreachable, because every property lane enumerates the grammar's ten
operators before calling it, but the closure is by enumeration, not by
mechanism (B3R2-07). The boolPred 0/1-literal fix and the CASE
normalization of `flaky`/`muted` are right for both dialects.

**B3-03: closed.** [read] `applyChainOverParsed` has one call site
(service.go:675). It runs outside `commitBatchRetryBusy`, and nothing
inside `commitBatch` calls a plugin. `p.chain` is the resolved value,
recorded inside the transaction and stable across busy restarts, so
recorded = executed holds by construction. A fail-closed abort returns
409 before staging. `TestTransformDoesNotHoldWriter` and
`TestTransformFailClosedStoresNothing` exist. The injected-busy test I
named is absent (B3R2-06). The structure makes it true, but no test
pins it.

**B3-04: closed.** [read] No `INSERT INTO|UPDATE|DELETE FROM blobs`
remains outside `internal/blobledger` (grep is empty). The gate is a
Go test (`TestBlobLedgerSingleOwner`) in the race suite, so it runs in
`just check committed-full`. One `Referrers` list of three tables
generates the drift scan, the refcount rewrite, the missing-row
insert, the pin guards and the sweep marks. A fourth referrer is one
entry. Usage is `SUM(size) FROM blobs WHERE refcount > 0`
(quota.go:137), and `TestReconcileKeepsRunArtifactLedger` asserts that
`GlobalUsage` keeps the run-artifact bytes. That answers my round-1
question about how usage is derived: the quota bypass was real and is
closed. The randomized no-op property test exists
(`TestReconcileNoopAfterRandomRefs`). The collab upsert divergence is
gone because the hand copies are gone. Two small seams remain in the
gate's own implementation (B3R2-08).

### Round-2 findings

`B3R2-01 | must | internal/live/finisher.go:46, :56 | [read + derived; probe] The live timeout finisher's stale predicate is MAX(CAST(p.value AS INTEGER)) over the _heartbeat_at property, on both dialects. The heartbeat value is strconv.FormatInt(UnixMilli) — 13 digits, about 1.7e12. On Postgres INTEGER is int4 (max about 2.1e9), so the cast raises "out of range for type integer" as soon as any live testrun has a heartbeat. The finisher's UPDATE then fails on every tick, and no live testrun ever times out on Postgres. The key filter does not protect it: the round-1 conjunct-order argument applies, and a results file can also carry _heartbeat_at with junk text (source 'file'), which gives 22P02 on Postgres and 0 on SQLite. This is the B3-01 class ("no CAST left") in a seam the fix did not reach, and the projection it built is the fix. The live package has no Postgres finisher test (only the bridge tests boot Postgres), and the CAST lint promised in the round-1 fix text, which would have caught this, was not delivered. | Read MAX(p.num_value) with p.source = 'heartbeat' (the heartbeat writer already projects num_value). Deliver the lint: just check fails on CAST(… AS REAL|INTEGER) over p.value/property text, and on REAL in a Postgres-twin column definition, with an allowlist for the counter-ratio casts until B3R2-05 lands. Test: TestFinisherTimesOutHeartbeatRunPostgres (a live run with a heartbeat older than grace is finished on Postgres; a file-sourced junk _heartbeat_at does not break the pass). If the probe is green on Postgres, the overflow leg closes as my error and the lint plus junk leg remain should. | y`

`B3R2-02 | should | internal/query/compile.go compilePropertyCmp; fields.go:162 | [read] The fix dropped every kPropNum branch from compilePropertyCmp, so the registry-declared numeric field build_order (prop build.order) is now untyped. build_order==5 is string equality and no longer matches "5.0" or "05". build_order=gt=abc used to 400 ("not a number") and now runs a lexical comparison. The ruling took numeric equality away from UNCONFIRMED keys only. A field the registry declares numeric is the strongest confirmation there is, so the fix reads the ruling more broadly than it was written. | Treat kPropNum like a confirmed float: route it through the int/float typed lane (num_value for every operator, literal validated, 400 on junk). Add build_order to the matrix with a junk literal. | n`

FABLE-DECIDED (B3R2-02): kPropNum keeps numeric equality. "Confirmed"
in the B3-01 ruling covers registry-declared numerics as well as
`property_keys` rows with `status='confirmed'`.

`B3R2-03 | should | internal/query/fields.go:314 parseNumberLiteral; compile.go typed int/float lane and compileTypedPropIn | [read + derived] The write side is strict (model.PropNumValue: floatRe plus finite). The read side of the confirmed numeric lanes still uses strconv.ParseFloat, which accepts inf, nan, hex floats and 1e999. The bound NaN splits the dialects: SQLite binds NaN as NULL (mx.int=lt=nan returns no rows), while Postgres float8 orders NaN above everything (mx.int=lt=nan returns every row). The untyped lane already parses literals with PropNumValue. The typed lanes should use the same grammar. | parseNumberLiteral delegates to model.PropNumValue (one grammar for writes and literals). Add inf, nan, 0x10 and 1e999 literal cells to the matrix; each must be a 400 on both dialects. | n`

`B3R2-04 | should | internal/db/backfill_props_num.go; 00045 | [derived] The backfill is sound for one binary: keyset cursor on the PK, chunked commits, idempotent, and the marker stays unfinished on error. It has two holes outside that case. (a) Rolling or multi-instance deploys on Postgres (B3-16: instances are plural). An instance still on the old binary inserts testrun_properties without num_value. If those rows land after the new instance has marked 'done' (or below its cursor), their projection stays NULL forever. Every =gt=/=lt= filter then silently excludes them, which is the B3-01 wrong-rows class with a NULL in place of the 0. (b) The Postgres widen of testrun_derived.num_value from REAL to DOUBLE PRECISION keeps the float4-rounded values: ALTER TYPE widens and cannot restore lost precision. Existing derived date-ms rows keep the ±65 s error until they are re-derived. | (a) Document that 00045 needs all instances on the new binary before the pass runs, or have the pass re-scan rows WHERE num_value IS NULL once more at the next boot after 'done'. (b) Add a testrun_derived leg to the same pass that recomputes num_value from value through the derivation function. Both are cheap now and expensive once real Postgres deployments exist. | n`

FABLE-DECIDED (B3R2-04): should, not must. Hard rule 5 ("dev DBs
regenerate") says no production Postgres data exists yet. If that
changes before the next stable tag, (b) becomes a must.

`B3R2-05 | should | internal/query/fields.go:177, query/service.go:553, obs/collector.go:104 | [read] The three success_ratio CAST(... AS REAL) casts from round 1 are untouched. They are counter ratios, not property text, so they cannot 500. They are float4 on Postgres (about 7 significant digits) and differ from SQLite in the last digits: an equality or boundary filter on success_ratio can return different rows per dialect. TestDerivedDateMsBoundary, the third B3-01 test I named, is absent. | DOUBLE PRECISION in all three places (requirements.go already does this), then remove the B3R2-01 lint allowlist. Add the boundary test. | n`

`B3R2-06 | should | internal/ingest/transform_tx_test.go | [read] TestBusyRestartDoesNotReinvokeTransforms (an injected SQLITE_BUSY with Apply called exactly once) is absent. TestTransformAppliedExactlyOncePerBatch runs two clean batches and never restarts. The property holds by construction today. A test is what keeps the next refactor from moving the chain back inside the retry. Separately, the comment's "a restart never re-invokes a plugin" overclaims: the Postgres first-sighting race (service.go:449) re-runs process(), which parses and transforms once more. The data is safe (a fresh parse, so a transform is never applied twice to the same results), but plugins are called twice. | Add the injected-busy test. Narrow the comment to "a busy restart". Optionally hoist parse and transform above the race retry. | n`

`B3R2-07 | should | internal/query/conformance_matrix*.go | [read] The matrix is the right gate, and it already found two real Postgres 500s. It is not exhaustive. Gaps, ranked: (1) It executes against an EMPTY dataset (one testrun, no properties, no results). Postgres catches type errors at plan time but raises cast and overflow errors only on rows, so the class behind the original B3-01 Postgres leg and B3R2-01 cannot show up. (2) No untyped key gets a numeric or date-shaped literal. The comment says "the untyped key" but typedKeys has none, and kProp falls to matrixValueFor's default "main", so the num_value ordering branch and the date-only lexical branch never run in the matrix. They are covered only by props_num_test. (3) Two of the five resolvers are absent: resolveRequirement and resolveHistoryField. Other compile consumers (virtual.go, visibility.go, the dashboard builtin path) run outside the list surfaces and are not exercised. (4) The derived lanes have only a derived int: no derived date (the ms projection) and no derived text or semver. (5) testrun.* composition and the typed keys on the result surface get single values only, no lists. (6) The literal-edge dimension is missing (inf, nan, hex, 1e999, empty string; see B3R2-03). (7) matrixOperators is a hand copy of rsql.go's list. A new operator added to the grammar but not to the matrix reaches sqlOp's "?" default without a failing test. (8) The Postgres lane skips when docker is absent. If the committed-full battery runs without docker, the Postgres half silently is not a gate. | Seed a fixture: per key, rows holding 10, abc, 12abc, empty, 1e5, 1500000001 and a 13-digit ms value. Make value shape an axis (text, numeric, date, edge). Add the two resolvers. Add derived date and text keys. Derive the operator list from the grammar. Make sqlOp return (op, ok) and the lanes 500→400 on !ok. Fail instead of skip under an env flag (TESTORAMA_REQUIRE_PG=1) in the committed battery. | n`

`B3R2-08 | nice | internal/blobledger/blobledger_test.go:41, blobledger.go:95-108 | [read] The owner gate matches line by line, so DML split across lines ("DELETE FROM\n\t\tblobs", a common SQL formatting) passes the gate. Match the regex over the whole file. livePredicate strips the alias by strings.ReplaceAll(r.Live, "t.", ""), which mangles any future predicate containing "t." inside an identifier ("at.", "cnt.", "pt.x"). Render with an explicit alias parameter instead. propKeyAbsentCmp's `cmp.op == OpNe` flip is dead code (it is called only for OpIsnull). | Whole-file regex; an alias parameter; delete the dead branch. | n`

`B3R2-09 | nice | internal/ingest/transform.go applyChainOverParsed; service.go:1133 | [derived] Two side effects of the move, recorded rather than objected to: (a) blobBases (blob-plane classification) now reads POST-transform attachment sources. A transform that drops or renames an attachment ref changes how the matching file is staged. That is more consistent (recorded = executed), but it is a behavior change no test pins. (b) A content-rejecting fail-closed transform now sees the results of noop re-upload files and can 409 a retry of a batch that already landed, if the plugin or its configuration changed in between. Before the move it saw an empty slice and the retry nooped. The client's "retry as a unit" loop then never converges, although the data is stored. It is rare, and the ruling accepted noop files paying the transform. The advisory registry pre-check that prunes noop files (already named as a later lane) closes (b) too. | Pin (a) with a test. Give the pre-check lane (b) as its acceptance case. | n`

### Did the fixes introduce new holes?

- **The string-equality ruling and the num projection.** No
  correctness collision on untyped keys. The resulting asymmetry is the
  ruling's intended consequence and goes to the Block 6 docs:
  `x=ge=5;x=le=5` matches a stored `5.0`, and `x==5` does not. The one
  real collision is B3R2-02, where the ruling reached a field it did
  not cover.
- **The backfill cursor under concurrent writes.** Safe for a single
  binary, because new-code writers carry the projection at insert, so
  rows inserted below the cursor are already correct. Unsafe for
  old-binary writers in a mixed fleet: B3R2-04(a).
- **Fail-closed and legitimate resume.** A plain retry after a 409
  still works, because nothing was stored and the retry runs fresh.
  The edge is a noop re-upload under a changed plugin:
  B3R2-09(b), nice.
- **The ledger seam.** No new hole. The reconcile now pins
  tombstoned referrers through the `Any` predicates, which matches the
  sweep's grace, and the pending run artifacts (`hash = ''`) are
  correctly excluded.

### The ID diff

New this round: B3R2-01 (must), B3R2-02 to B3R2-07 (should), B3R2-08
and B3R2-09 (nice). B3-01, B3-02, B3-03 and B3-04 close as musts.
B3-01 reopens in spirit only through B3R2-01. B3-05 to B3-20 are
unchanged, outside this lane's scope.

VERDICT: NOT HAPPY (round 2) — open must: B3R2-01 (the finisher's heartbeat CAST overflows int4 on Postgres plus the undelivered CAST lint; a one-statement fix on the projection this lane built). B3-01..B3-04 are closed.

---

## Round 3

Advisor mode, closing look. I read the round-2 section and the
`f2e6535` diff, and spot-checked the finisher's claim UPDATE and
heartbeat writer (`finisher.go:125-145, :240-262`), the
`testrun_properties` PK (`00001_core.sql:252`), the 00045 twins, the
backfill's boot wiring (`db.go:294-302`), and every remaining `CAST(`
in non-test Go. This round I also executed: `just testf
'TestFinisherHeartbeatDelaysTimeout|TestFinisherTimesOutHeartbeatRunPostgres'
./internal/live` passed (48 s; docker 29.9.3 is up, and the runtime fits
a real container boot, so the PG leg ran rather than skipped. I did not
check `-v` output). `just testf TestNoPropertyTextCast ./internal/query`
passed. Tags as before: **[read]**, **[derived]**, **[probe]**.

### Q1. Does B3R2-01 close on both dialects?

**Yes.** [read + probe]

- **Postgres.** Both predicates now read `MAX(p.num_value)`. The claim
  UPDATE (`finisher.go:136`) reuses the same `pred` constant, so the
  SELECT and the claim cannot drift. `num_value` is DOUBLE PRECISION.
  `GREATEST(bigint, bigint, float8, bigint)` resolves to float8, and a
  13-digit ms value is exact in float8, so neither overflow nor
  rounding is possible. The red test covers the three legs I asked for:
  the stale 13-digit heartbeat (the overflow trigger), a fresh
  heartbeat through the real writer (`m.Heartbeat`, the pairing), and a
  file-sourced junk value (the 22P02 leg). It passed against a real
  container.
- **SQLite. The change preserves behavior for every value the real
  writer produces.** [derived] The writer stores
  `strconv.FormatInt(UnixMilli)`, and both `CAST(… AS INTEGER)` and the
  strict projection give the same number for it. For junk text the old
  cast returned 0 and the projection is NULL, which `MAX` skips. Either
  way the leg ends up `COALESCE(…, 0)`, so junk never delays the
  timeout. `TestFinisherHeartbeatDelaysTimeout` pins all three
  behaviors: a real heartbeat delays the timeout, junk does not, and a
  backdated heartbeat lapses into `finish_reason = timeout`.
- **The only SQLite divergence is on non-writer text, and it is
  benign.** SQLite's text-to-INTEGER cast takes the longest integer
  prefix: `'1.7e12'` became 1 and `'12abc'` became 12. The projection
  gives 1.7e12 and NULL. Only a file-sourced value can be shaped like
  that, and the new readings are the more correct ones. This feeds
  B3R3-01 below. No test needed.

### Q2. Is the lint exhaustive, and does it spare the legal casts?

**The walk is genuinely exhaustive now.** [read] Because of the
`path != root` guard, the `".."` root is no longer SkipDir'd, and the
hidden, vendor and archive prunes apply only below it. The
orchestrator's mutation proof (a probe cast makes the lint fail, and
removing it makes the lint pass) is the right evidence. I accept it
without re-running it.

**The regex spares every legal cast left in the tree.** The pattern is
`CAST\s*\(\s*<ident>\.value\s+AS\s+<type>`. I checked each remaining
`CAST(` in non-test Go against it:

| Cast | Where | Matches? |
|---|---|---|
| `CAST(l.cnt_passed AS REAL)` | `fields.go:177`, `service.go:553`, `collector.go:104` (B3R2-05) | No. `cnt_passed` is not `value`. |
| `CAST(… AS DOUBLE PRECISION)` | `requirements.go:74`, `requirements.go:173` | No |
| `CAST(? AS BIGINT)` | `service.go:1155`, `service.go:2925` | No |
| `CAST(%s AS TEXT)` | `dashboards.go:1431`, `service.go:2186` | No. Both `%s` slots are built-in column expressions only (`dashboards.go:1427` excludes `kProp`/`kPropNum`; `service.go:2182` refuses any expr with parentheses), never property text. |

So `castAllowlist` is correctly empty and cannot rot. The two comment
hits (`compile.go:260`, `finisher.go:44`) start on `//` lines and are
skipped as designed. The skip keys on the line where the match starts.
A cast in code with a trailing comment still fails, so the skip hides
nothing real.

**Residual blind spots in the regex** are B3R3-03 (nice). None of them
has an instance in the tree today.

### Q3. Did the fix open new holes?

- **The fix made the finisher depend on the projection: B3R3-02,
  should.** [derived] Before, the finisher read text and did not care
  whether the projection was there. Now a heartbeat row whose
  `num_value` is NULL counts as no heartbeat, and the run can be
  finished as a spurious timeout while its uploader is still alive.
  There are two ways to get such a row:
  - A boot where `runPropsNumBackfill` warns "incomplete" and the boot
    carries on (`db.go:300-301`).
  - An old-binary instance writing heartbeats in a mixed fleet, which
    is the B3R2-04(a) case.

  Nothing goes wrong on a fresh DB, which is all the tests cover. On a
  single binary it self-heals, because the next real heartbeat's
  `DO UPDATE` writes `num_value`. It only bites in the window before
  that heartbeat.
- **The source filter is still missing: B3R3-01, should.** [read]
  This is not new; it was in round-2's fix text and was not delivered.
  The PK is `(testrun_id, key, source)`, so a file-sourced numeric
  `_heartbeat_at` row lives alongside the heartbeat row, and `MAX`
  takes the larger. A results file carrying
  `_heartbeat_at=9999999999999` keeps its run live forever. That breaks
  the finisher's own "never a forever-live zombie" guarantee. The old
  cast had the same behavior. The new junk leg only covers non-numeric
  junk.
- **The PG docker gate is still open.** It is unchanged: B3R2-07(8)
  stays a should. This round it ran here, but the battery still does
  not fail without docker.
- **The comment-line skip is fine.** See Q2.

### Round-3 findings

`B3R3-01 | should | internal/live/finisher.go:56, :66 | [read] The stale predicate's heartbeat leg reads every source of _heartbeat_at. PK (testrun_id, key, source) lets a file-sourced row sit beside the heartbeat row, so a results file with a far-future numeric _heartbeat_at (e.g. 9999999999999) wins the MAX and the run never times out. That violates the finisher's own "never a forever-live zombie" guarantee. This is not a regression: the old cast did the same, and round-2's fix text named the filter. | Add AND p.source = 'heartbeat' to both predicates. They are one constant pair, so the claim UPDATE follows automatically. Test leg: a file row with now+10y must not keep a stale run live. Add it to TestFinisherHeartbeatDelaysTimeout and to the PG test. | n`

FABLE-DECIDED (B3R3-01): should, not must. Only an authenticated
uploader can do this, and only to its own project's run. The effect is
a stuck live badge, not data loss or a 500. It costs one conjunct, so
it should go into the next live-package touch.

`B3R3-02 | should | internal/live/finisher.go (predicate); internal/db/db.go:300 | [derived] A heartbeat row with a NULL projection is invisible to the finisher. Two sources: a boot where the backfill warns "incomplete" and continues, and an old-binary heartbeat writer in a mixed fleet (B3R2-04(a)). In both cases a live, heartbeating run can be finished with finish_reason=timeout. Single-binary deploys self-heal at the next heartbeat. | Fold into B3R2-04(a). The fleet rule ("all instances on the new binary before 00045's pass") covers the mixed-fleet case. For the incomplete-backfill boot, either delay the finisher's first sweep until the props_num marker is done, or have the pass's NULL re-scan (B3R2-04(a) option 2) run before the live manager starts. | n`

FABLE-DECIDED (B3R3-02): should. Under hard rule 5 there is no
production Postgres fleet yet, and the single-binary window is at most
one heartbeat interval.

`B3R3-03 | nice | internal/query/props_cast_lint_test.go propTextCast | [read] Today the regex catches only CAST(<alias>.value AS T). Four shapes slip it: an unaliased CAST(value AS INTEGER) (the finisher's own UPDATE style is alias-free); Postgres p.value::bigint; a wrapped CAST(TRIM(p.value) AS …) or CAST(COALESCE(p.value,'') AS …); and SQLite implicit coercion (p.value + 0, p.value * 1). The walk covers .go files only. The two non-migration .sql files have no cast today (grep empty), but sqlc queries are where hard rule 5 points new SQL. None of these exist in the tree. | Widen to (?i)CAST\s*\((?:[^()]|\([^()]*\))*?\bvalue\b[^)]*\bAS\b, plus \bvalue\s*::\s*\w and \.value\s*[-+*/]\s*\d. Include *.sql outside migrations/. Keep the empty allowlist and add one mutation case per shape to the lint's own test. | n`

### The ID diff

B3R2-01 is closed (the must). B3R3-01 and B3R3-02 are new shoulds, and
B3R3-03 is a new nice. B3R2-02 to B3R2-09 are unchanged and remain open
as shoulds and nices. B3R3-02 folds into B3R2-04(a). The lint half of
B3R2-05 is done: the allowlist is empty because the regex never matched
the counter-ratio casts. The float4 half (REAL → DOUBLE PRECISION and
`TestDerivedDateMsBoundary`) is still open.

VERDICT: HAPPY (round 3) — no open musts. B3R2-01 is closed on both dialects (the num_value predicate; the PG red test passed against a real container; the SQLite pairing pinned; the lint walk is exhaustive and correctly spares every legal cast). Block 3 closes: round 1 found B3-01..B3-04, round 2 re-showed them closed and found the fix's hole (B3R2-01), round 3 verified that fix. Carried shoulds: B3R2-02..07, B3R3-01, B3R3-02. Carried nices: B3R2-08, B3R2-09, B3R3-03.
