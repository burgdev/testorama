# Design: add-access-aware-retention

## 1. Context

The owner's rulings of Dec 24 (verbatim, the record
`_work/briefs/ruling-1224-speed-and-pr-flow.md`):

The owner: "Only not accesed data should move to cold. E.g. blob not accessed
for 2 weeks .."

The owner: "the access metrics should also be used for the dekete retention,
dont delete if recently accessed .."

The ladder (`Ladder`, internal/ops/retention.go; `purgeAttachments`,
`purgeRaw`, `purgeResultRows`, `purgeTestRunRows`, internal/ops/gc.go) is
age-only; the tree tracks no access time. This change adds the stamp and the
delete grace. The cold tier is the next change (`add-cold-storage-tier`); its
contract is §6 here.

Everything below that takes a decision the brief did not hand down is numbered
R1..R11 and named as this change's ruling.
## 2. The stamp
### 2.1 The columns and the unit

One column per table, NEW migration (§5): `testruns.last_accessed_at`,
`blobs.last_accessed_at`, `raw_packs.last_accessed_at`. **R1: the unit is unix
SECONDS** (BIGINT). Why: it is the stated contract the cold tier reads (the
owner's "not accessed for N days" is a day-scale question); every house
timestamp column is unix ms and converts once at the comparison seam (divide
by 1000) — one convention per plane, stated here so `add-cold-storage-tier`
adds no migration and no conversion of the stamp.

**R2: the initial value is 0 = never read, and 0 holds nothing.** The sweep
compares the stamp alone: 0 is older than any grace, so a never-read object is
deletable at its TTL exactly as today, also where the TTL is shorter than the
grace (the 7-day large tier, a `purge_after` rule): a write is not an access.
Why 0 and not a backfill: the migration rewrites no data (the 00066 precedent)
and no INSERT writer changes; the meaning "never read since write" is exact.
### 2.2 The closed list of stamping call sites

**The stamp is taken at the REQUEST HANDLERS, never inside the computed path**
(the owner's 13:00 question, rule 1). The run-scoped GET family stamps the run
named in its path:

- `handleTestRunDetail`, `handleTestRunResults`, `handleResultsTree`,
  `handleTestRunFailureGroups`, `handleReportStatus` — the run's pages
  and data;
- `handleTestRunCompare` — both runs it reads (the run and the base);
- `handleRunArtifactList` and `handleRunArtifactBody` — the run's
  artifacts (the body is also a byte plane);
- `handleResultDocument`, `handleResultAttachments` and
  `handleResultDocumentAttachment` — the result's document, attachments
  list and attachment bytes on the API plane: run-scoped reads of
  the run's data (the document is the report mount's synthesized bytes
  served through the API; the tree's own comments call both run-scoped
  reads);
- the report viewer family under `handleReportViewer` and
  `handleResultViewer` (the shell, the style shell and data, the tree
  data, the synthesized data files, the attachment entries
  `serveAttachment`), and the bare attachment shell's data route.

The byte planes stamp the objects they serve, beside the run:

- `serveAttachmentRow` — the report viewer's attachment bytes: the blob
  row by (org, hash) for a blob-keyed ref, the pack row by the ref's key
  for a packed member;
- `handleRunArtifactBody` — the run-artifact body, same rule;
- `serveFileBytes` — the /files plane's blob-keyed serves
  (`handleFiles` on the app plane and the user-content plane behind the
  signature): the blob row by (org, hash); the plane serves a blob only
  while a live attachments row carries the hash, so the read is a
  reader's access to that shared object, and the blob's stamp
  propagates to every run whose live ref names it (a `p/{project}` ref
  resolves no object row and stamps nothing);
- `handleCommentAttachment` — the case-comment attachment's bytes
  (routes_comments.go): the blob row by (org, hash) — a read through
  the comment plane is a read of the blob the comment's ref names.

The stamp lands where the handler RESOLVES the run (or the object's row). **A
request that answers from a server-side cache still stamps** — the memoized
snapshot (`SnapshotFor`, internal/reports), the ETag memo, the tree-response
cache, and a conditional request answered 304: the request entered the server
and resolved the run. A miss (404) or a refusal (unauthorized) resolves
nothing and stamps nothing; the miss is the RUN's: a request that resolved the
run and then misses a result, an artifact or an attachment stamps the run and
no object. One request stamps the run once, whatever it reads.

**A listing never stamps** (the runs list answers many runs; a case history is
the case's surface, not the run's; the dashboards and trend reads are
aggregates). **The live SSE stream stamps nothing** (a live run is TTL-exempt
by `lifecycle != 'live'` anyway).

**Internal reads never stamp** (the owner's 13:00 question, rule 3): the
sweep's own probes (the verify's `Exists`, the listings), the rebuild's reads,
the jobs (the usage rollups, the quota reconcile, the defects' work), the
health checks, the export/import planes, and the computed path itself (the
report synthesis's reads of attachment bytes inside `serveSynthesized`). The
stamp's sources are the serving handlers above — a closed list; anything not
in it never stamps, or everything would stay warm for ever.
### 2.3 The cache rules (the owner's 13:00 question)

- **Server-side caches count** (rule 1, §2.2): the stamp is at the
  handler, before any cache lookup, so a memoized or 304 answer is an
  access.
- **Client-side caches are invisible against a grace of days** (rule 2):
  the API plane answers `Cache-Control: no-store` by default
  (`internal/server/middleware_headers.go`); the byte planes answer
  `private, no-cache` (`handleRunArtifactBody`); a finished run's data
  answers `private, max-age=300` — a browser holds a data file for at
  most five minutes or revalidates each time, and `private` keeps shared
  caches out. The docs page (docs-site, self-hosting, the storage page)
  gains one sentence: an operator must not put a shared cache or CDN in
  front that strips `private` or holds a data file longer than the
  access grace — such a cache would serve readers without the requests
  entering the server, and the stamps would go cold while the data
  stays hot to its readers.
### 2.4 The recorder: the touched set, the cadence, the flush

One recorder per server process, constructed at boot, holding an in-memory
touched set: key (table, id — a run id, an (org, hash), a pack key) → the
NEWEST read time in seconds. N reads of one key cost one entry (the newest
wins — a coalesce). **NEVER a write per read**: the read paths issue zero DB
writes; the stamp's DB cost is the flush alone (the writer's time law,
add-storage-backpressure).

- **R3: the cadence is 60 seconds.** Why: far under any day-scale grace;
  a flush of a bounded set is one short write transaction on SQLite's
  serialized writer (one commit per statement on Postgres: no lock is
  held across rows, so no cycle with an ingest); 60 s of stamp loss on a
  hard crash is immaterial
  against 14-day thresholds.
- **R4: the cap is 65536 entries; an overflow drops the entry with the
  OLDEST recorded read.** Why: the set stays bounded (a few MB at the
  cap); the oldest-stamped entry is the least protective (its access is
  the stalest within the cadence), so the loss is the least harmful; a
  dropped entry reverts to its flushed value.
- **The flush merges, never regresses**: `last_accessed_at =
  MAX(last_accessed_at, ?)` (scalar MAX on both dialects), so a stale
  or retried flush cannot move a stamp backwards. A failed flush is
  logged (WARN) and the entries stay for the next tick. A row deleted
  mid-cadence loses its stamp with the row (the UPDATE matches nothing —
  harmless).
- **The shutdown flush**: the server's close triggers one final flush,
  bounded (server-ops' letter: a fifth writing plane at close, at most
  2 s), best-effort — a failure past the bound logs and proceeds.
- **The failure mode** (stated, acceptable): a crash or a failed flush
  loses at most one cadence (60 s) of stamps; the affected objects read
  at their previous stamp. Against day-scale graces this
  is noise. Say so and accept it.
## 3. The grace
### 3.1 The setting

**`access_grace_days`**, a rung on `Ladder` (json snake_case, the wire
contract shared by the OpenAPI usage envelope, the web client's
`UsageRetention` and the TUI). Resolution rides the ladder's own: defaults <
retention.yaml (`access_grace_days`) < env
(`TESTORAMA_RETENTION_ACCESS_GRACE_DAYS`) < nothing else; the per-project
override rides `projects/<id>.yaml`'s retention block.

- **R5: the default is 14 days.** Why: the owner's own number ("blob not
  accessed for 2 weeks") and the ladder's own passed-raw rung (14 d) —
  "recently accessed" tracks the fastest content rung's clock.
- **R6: one grace for all tiers** (not per tier). Why: the grace answers
  one question — how recent is "recently accessed" — and the answer is
  layer-independent; the TTL ladder already encodes the per-tier
  differences; per-tier graces would multiply settings for no operator
  benefit.
- **Bounds: a non-negative integer; 0 = OFF** (the ladder age-only, byte
  for byte today's behaviour). Validation: the other rungs' positive-days
  law does NOT apply (0 is legal); a negative or non-integer value is
  refused at load with the file named, the config-precedence law. The
  grace joins NO monotonic check (it is a hold, not a rung that nests).
- **Shorten-only (per-project)**: a project's override may only SHORTEN
  or disable the grace (a longer grace holds more data — it extends
  retention); `Ladder.ShortenOnly` gains the key, violations clamp to the
  org default with the loud warning, as every other rung.
### 3.2 The condition and the effective access

Every TTL tier (`purgeAttachments`, `purgeRaw`'s tombstone and file delete,
`purgeResultRows`, `purgeTestRunRows`) deletes only when BOTH hold: **the
layer's age is past the tier's TTL AND the run's effective last access is
older than the grace**. A run's effective access is the newest of: its own
row's stamp, the stamps of the blob rows its LIVE attachment and run-artifact
refs name, and the stamps of its pack rows. (The propagation the owner's rule
needs: a shared blob read through one run's byte plane holds every other run
whose live ref names the same blob.) A tombstoned ref no longer resolves — not
the run's object anymore; its stamp stops counting.

The effective access is computed AT SWEEP TIME — a join over the tier's
candidate set (the run's stamp, the stamps of its live refs' blob rows, the
stamps of its pack rows), one pass over candidates the TTL gate already bounds
— never a maintained max-column: a maintained column would fan one object's
read out to every run that shares it (a write per read again, the flush
unbounded), and the join's cost rides the candidate set the sweep already paid
for.

The guard projection (`guardSweep`, `ttlRunWhere`) MIRRORS the access
predicate exactly — the confirm token binds the set the enforcing run deletes;
drift means a changed world and a re-run of the dry run.
### 3.3 The object sweeps

- `sweepPacks`' unheld-pack delete: past the sweep's grace window AND
  the PACK's own stamp past the access grace (the run's project ladder
  resolves it — the phase iterates runs with their projects).
- `sweepBlobs`' unreferenced-blob delete: past the sweep's grace window
  AND the BLOB's own stamp past the access grace (the ORG/global grace —
  a blob is org-scoped and shared; no project's grace may hold or
  release another project's object).
- The orphan tiers (an object with no row) are unchanged: no row, no
  stamp; the sweep's own grace window governs, as today.

**R7: the object-plane conditions are nearly unreachable in the steady flow
and that is fine — they bite where a non-access-aware lane released the
object** (the quota tiers, the delete-intent lane), bounding those lanes' byte
reclamation by one grace. In the TTL flow the reference itself is held by the
same grace, so the object never reaches the sweep unreferenced while recently
read. Why take them anyway: "dont delete if recently accessed" is about the
data, not the rows; the conditions cost one column read beside rows already in
hand; and the cold tier (the next change) inherits the posture "no storage
delete of recently read objects" as its foundation.
### 3.4 The lanes the grace does not touch (rulings with the why)

- **R8: the quota tiers stay ACCESS-BLIND.** The quota job
  (internal/ops/quota.go) walks the same ladder age-blind, oldest-first,
  to meet a byte ceiling. Why blind: the quota is the SPACE trigger, not
  the age trigger; the owner's ruling names the delete retention (the
  TTL ladder); the pin's blindness there is the standing precedent (a
  protected scope reports quota-unreachable, an honest defined state,
  never a hang); an access grace would let reader activity — a dashboard
  polling an old run daily — hold an org over its ceiling indefinitely.
  The softening is real and named: the quota tombstones refs (the
  ledger frees at once, its accounting law) while the BYTES leave through
  the sweep, and the object sweeps hold recently read bytes for at most
  the grace (§3.3) — a bounded delay, never a quota hang.
- **R9: the delete-intent lane (hidden + purge) stays ACCESS-BLIND**, as
  it is pin-blind: an explicit, irreversible user delete with its own
  grace window (the undo window) is not a ladder sweep, and reads cannot
  cancel it. Its byte reclamation may lag one access grace through the
  object sweeps (§3.3) — bounded, and the same lag the sweep's own 7-day
  window already imposes.
- **The pin stays the stronger exemption** (a pinned run is never swept,
  whatever its access); **the keep-floor and the mass-deletion guard are
  unchanged**; the live-run guard is unchanged.
## 4. The dry run and the summary

The sweep's summary (the audit row, the job.finished payload, the CLI print)
gains:

- `access_grace_days` — the org (global) grace the sweep applied;
- `access_held_attachments` + `access_held_attachment_bytes` — refs whose
  tombstone the grace held; bytes = Σ the held refs' `size` (the
  declared uncompressed size, the same column the tier scans);
- `access_held_raw_results` + `access_held_raw_bytes` — results whose raw
  tombstone the grace held; bytes = Σ the raw objects' sizes the DB
  records (a pack member's `size`, a blob row's `size`; a plain raw
  registry row carries no size and counts 0 — **R10: the count is exact,
  the bytes are the DB's own figures, never a storage call**);
- `access_held_results` + `access_held_result_bytes` — result rows held;
  bytes = Σ the distinct blob bytes the held rows' live refs pin (the
  cascade the row delete would release);
- `access_held_testruns` + `access_held_testrun_bytes` — runs held; bytes
  = Σ the distinct blob bytes the held runs' live refs pin;
- `access_held_packs` + `access_held_pack_bytes` — packs the pack phase
  held; `access_held_blobs` + `access_held_blob_bytes` — blobs the sweep
  held (the listing knows the size).

**R11: the per-tier bytes overlap by construction** (one run held at every
tier it stands past counts its bytes at each) — each tier reports its OWN held
set; within a tier a shared blob counts once (the distinct join). The dry run
computes and reports all of these without writing (the same code path,
non-mutating). The operator's question — "why does a run past its TTL still
stand" — is answered by the counts, the bytes and the run's effective access
time in the log line.

**The usage view**: the retention band gains ONE line — the ladder's rung list
(`ladderKeys` in web/src/views/StorageView.vue) gains `access_grace_days`
("14d access grace"; 0 renders as the off value) — and `UsageRetention`
(web/src/api/usage.ts), the OpenAPI usage envelope and the TUI's usage struct
gain the field, snake_case, the Ladder wire contract. No other screen changes.
## 5. The migration

ONE new portable file (SQLite AND Postgres, the 00067 single-file law),
`00069_access_stamps.sql`:

- `ALTER TABLE testruns ADD COLUMN last_accessed_at BIGINT NOT NULL DEFAULT 0;`
- `ALTER TABLE blobs ADD COLUMN last_accessed_at BIGINT NOT NULL DEFAULT 0;`
- `ALTER TABLE raw_packs ADD COLUMN last_accessed_at BIGINT NOT NULL DEFAULT 0;`
- Down drops the three columns in reverse.

No data rewritten: every existing row reads 0 (never read), which holds
nothing — the ladder's behaviour on existing data is exactly
today's until a read lands. No index is required by the letter (the sweeps
drive off the existing candidate indexes and read the stamp beside rows
already in hand; an index may be added by the implementation if a plan demands
it). The migration cells: the up/down cycle on both engines (the house's
migration test family), the default-0 pin, and the sweep's read of 0
(holds nothing).
## 6. The next change's contract (`add-cold-storage-tier`)

The cold tier reads THE SAME STAMP, with no migration of it:

- **per object**: a blob (its row's stamp — a read through any run that
  shares it), a pack (its row's stamp — a read through any member);
- **per run**: the testrun row's stamp (the run-scoped reads);
- **granularity**: unix seconds (R1) — the cold thresholds are day-scale;
- **source**: the request handlers (§2.2's closed list) — never the
  computed path, never the internal readers;
- **flushing**: the touched set, the 60 s cadence, the close flush, the
  merge law (§2.4).

The cold rung ("not accessed for N days") and its threshold setting belong to
that change; the stamp this change builds is the whole of its substrate.
## 7. The acceptance (the cells and their mutants)

A4: each cell names what it pins and which mutant reds. The focused families:
internal/ops (the sweep), internal/server (the stamping handlers, the
recorder), internal/db (the migration). The mutants are byte-recorded edits,
run red, restored.

1. **An old run never read dies at its TTL** (grace on): the sweep
   deletes it as the age-only ladder did; the guard projection counts
   it. MUTANT: 0 read as "now" (never-read treated as recent) → the run
   survives → RED.
2. **A run read yesterday stands past its TTL**: held while the grace
   stands; deleted on the first sweep past the access. MUTANT: the
   condition ignoring the stamp → deleted while held → RED.
3. **The grace at 0 is today's ladder**: every tier deletes on age
   alone, every held count is zero. MUTANT: 0 changing behaviour → RED.
4. **A pinned run never dies** (carried pin): whatever its access.
   MUTANT: the pin check dropped → RED.
5. **The keep-floor stands** (carried): the newest two non-live runs
   shielded whatever their access.
6. **A pack held by a recently accessed member while its run's other
   members pass their TTLs: the pack stays** (the holds' law, carried).
   MUTANT: the pack delete ignoring holds → RED.
7. **A blob recently read holds the other run's attachment tier**: the
   blob read through run A's byte plane (the stamp landed), run B past
   its attachments TTL with no read of its own, B's live ref naming the
   same blob → B's tombstone held. MUTANT: the blob's stamp not
   propagating to B's effective access → B's ref tombstoned → RED.
8. **The stamp never written → the grace never holds**: an API read with
   the recorder wired, the flush forced, the sweep holds; MUTANT: the
   handler not stamping (the recorder call removed) → the sweep deletes
   → RED. This pins the plumbing end to end.
9. **The counting double (no write per read, one flush lands)**: N reads
   touch M distinct keys; ZERO DB writes on the read paths (counted);
   one flush lands M merged updates (counted). MUTANT: a write per read
   (the flush inlined into the read path) → the read-path write count
   non-zero → RED.
10. **The flush never regresses**: a stamp at T, a stale flush offering
    T−1 → the column keeps T. MUTANT: a plain SET → the stamp moved
    backwards → RED.
11. **The overflow drops the oldest**: cap+1 distinct keys touched in
    one cadence → the set stays at the cap, the oldest-stamped entry
    dropped. MUTANT: unbounded growth (the drop removed) → the set's
    size exceeds the cap → RED.
12. **Close flushes**: a read within the last cadence, the server closes
    → the stamp landed (bounded). MUTANT: the close flush removed → the
    stamp lost → RED.
13. **The 304 and the memoized answer still stamp**: a conditional
    request answered 304 and a request served from the memoized snapshot
    both land the run's stamp. MUTANT: the stamp placed after the cache
    branch → a 304 stamps nothing → RED.
14. **A listing and a denied read stamp nothing**: the runs list, an
    unauthorized request, a 404 → no stamp. MUTANT: the list stamping
    its rows → RED.
15. **A maintenance read never stamps**: the sweep's verify probes and
    the rebuild read every object; the stamps are unchanged after.
    MUTANT: an internal reader stamping (a probe or the rebuild) → the
    stamps advance → RED.
16. **The dry run reports the held set and writes nothing**: per-tier
    counts and bytes as §4; nothing written. MUTANT: a held count
    always zero (the report dropped) → RED.
17. **The quota tiers stay access-blind**: an over-quota scope whose
    oldest deletable data was read within the grace → the walk still
    tombstones (the ledger frees), the object sweep holds the recently
    read bytes. MUTANT: the quota walk consulting the stamp → the
    tombstone held → RED.
18. **The migration cells**: the up/down cycle on both engines; the
    columns default 0; 0 holds nothing at
    the sweep's comparison.
19. **The run-read surfaces and the byte planes**: each family in
    §2.2's closed list stamps the run (a table-driven cell over the
    routes, `handleResultDocument` and `handleResultAttachments`
    included); the compare read stamps both runs; each byte plane stamps
    its object (the same table over `serveAttachmentRow`,
    `handleRunArtifactBody`, the /files plane's `serveFileBytes` and
    `handleCommentAttachment`).
## 8. Rulings this change takes (the brief was silent; each with its why)

R1 seconds; R2 zero-reads-as-write; R3 the 60 s cadence; R4 the 65536 cap and
the oldest dropped; R5 the 14-day default; R6 one grace for all tiers; R7 the
object-plane conditions and their reach; R8 the quota tiers access-blind; R9
the delete-intent lane access-blind; R10 the held-back bytes are the DB's own
figures; R11 the per-tier overlap. The cache rules (§2.3) answer the owner's
13:00 question and are carried from the master's note as rulings too: the
stamp at the handlers, the client caches invisible, the internal reads
excluded.
