# optimize-read-paths — evidence

The owner-facing ledger: every schema decision with its planner
evidence, every red-first bar with its before/after, the ledgered
items' verdicts. Mandate: **"If more schema optimizations are possible
do it. Fast test report loading as well as aggregations, defects,
dashboards are important."** (2026-11-19). PG floor: **16+** (owner
ruling, 2026-11-19: "We can have PG 16+ as requirement, not problem").

## TASK 0 — the fresh-context review must-fixes (fix-first)

Each red-first: the failing test existed and failed on the pre-fix
tree before the fix landed.

### 0(a) census derived-table alias — FIXED

`failures.go`'s census chunk emitted `FROM (SELECT …) WHERE rn = 1` —
alias-less. SQLite accepts it; **Postgres ≤15 hard-errors** ("subquery
in FROM must have an alias", verified in containers by the review).
PG 16+ tolerates the shape, and the owner ruling makes 16+ the floor —
so this is a convention fix, not a compatibility crisis: the chunk now
reads `) ranked WHERE rn = 1`, matching the codebase's explicit-alias
convention. The PG 16+ floor is documented in DEVELOPMENT.md ("Database
dialect floor"). No PG-dialect census test was added (dropped per the
owner decision update).

### 0(b) census chunk's partial-index predicate + top-limit probe — FIXED

The chunk's WHERE now echoes the partial index's own predicate —
`AND r.message_key <> ''` — making `ix_results_message_key`
(`ON test_results(message_key) WHERE message_key <> ''`) a legal plan
candidate; without the echo, the planner cannot use the partial index
at all. Second half: the first-occurrence probe now runs AFTER the
sort and covers ONLY the returned (top-limit) groups — a project
carrying ten thousand live keys pays fifty anchors at limit 50, not
ten thousand.

Red-first: `TestFailureCensusPlannerSQLite`
(internal/query/failures_census_plan_test.go) — red on the un-fixed
WHERE (the asserted "index-usable" probe cannot choose the partial
index without the predicate), green after.

**The honest planner caveat (measured, both directions):** for the
PROJECT-FILTERED chunk shapes (`project_id IN (…) AND message_key IN
(…)`), SQLite's choice between `ix_results_message_key` seeks and the
`ix_results_project` slice is NOT a stable function of selectivity —
fixtures with ~106:1 key-to-slice ratios chose the seeks, a ~340:1
fixture chose the slice, a 57:1 fixture flipped back (the recorded
plans ride the test as `[not-pinned]` log lines). The pin therefore
asserts the predicate's usability effect (the no-project-filter probe,
stable across every fixture), and the project-filtered planner choice
is left free on SQLite — recorded here instead. The per-chunk cost the
review flagged (a project-slice scan per chunk at millions of rows) is
carried as an AGGREGATIONS-family index decision in this change's
later tasks (candidate: a `(message_key, project_id)`-leading partial
composite). PostgreSQL (16+ floor) is expected to prefer the seeks at
production scale; its lane container is the verification vehicle.

### 0(c) matrix wire: empty cells entries — FIXED

`RequirementMatrix` pre-seeds `m.Cells[reqID] = map[string]MatrixCell{}`
for every listed requirement before the chunk loop. The batched
rewrite (optimize-db-schema) had narrowed the wire: entries were
created lazily only for requirements that had cell rows, so an
unexercised requirement's `m.Cells[reqID]` read as missing — an API
break under "no functionality drops".

Red-first: `TestRequirementMatrixCellsPresent` (internal/query/
n1_pins_test.go) — red on the pre-fix tree (both the unexercised and
the unlinked requirement lacked entries), green after. Zero-runs
matrices keep the empty `Cells` map (unchanged shape).

### 0(d) same-batch twin anchor — FIXED

A content twin INSIDE one batch (two byte-identical files under
different names, staged together) resolved its noop anchor via a DB
probe (`landedVersionTx`) that ran BEFORE the anchor's registry row
exists (registry rows insert at commit, after staging) — the probe
missed, fell back to `(1, "")`, and landed a noop shadow with an EMPTY
storage key: the anchor invariant broken AND GC's raw sweep wedged on
`store.Delete("")` forever.

The fix: the in-batch landed set is now `map[hash]landedRef`
(`runLandedRefsTx` — one scan, newest-wins per hash), carrying each
landed hash's exact `(version, storage_key)`; the twin reads its
anchor from the set, and the per-twin DB probe is deleted outright
(one fewer query per dedupe hit).

Red-first: `TestUploadNoopAnchorInvariantSameBatchTwin`
(internal/ingest/upload_noop_anchor_test.go) — red on the pre-fix tree
(`noop row = (v1, "")` exactly as the review described), green after
(the shadow carries the anchor's exact version and key, key non-empty,
outcome noop). The original invariant test and the dedupe battery stay
green.

### 0(e) the archived evidence's census claim — CORRECTED HERE

The prior audit's line — "arg-min in one pass over
`ix_results_message_key`" — was **false as written**: without the
echoed predicate the partial index was not even a candidate, and every
census chunk full-scanned the project via `ix_results_project` (the
review's EXPLAIN finding; reproduced here in 0(b)'s red run). The
claim is now true of the code as of this change. The archived document
is historical record and stays untouched.

### 0 should-fixes (folded)

- **PG planner pins on a dedicated conn**: `SET enable_seqscan = off`
  is connection-scoped, but the pins ran it through the pooled
  `d.Read` — the EXPLAINs could execute on connections that never saw
  the SET. Now one pinned `*sql.Conn` carries both the SET and every
  EXPLAIN (internal/db/upload_registry_index_test.go).
- **Exact arg-min since pins**: `n1_pins_test.go`'s census assertion
  (`!= 1000 && < 1000` — i.e. merely `< 1000`) now pins the exact
  per-key first occurrence (`1000+i`) at both 3 and 150 keys.
- **The seed comment's fourth shape**: `seedUploadRegistryRows`
  claimed a same-filename idempotent noop shadow it never seeded (and
  `gc-delete-noop`'s WHERE matched zero rows); the f4 row now exists
  and the claim is true.

## TASK 1 — the baseline (before picture)

Instrument: `TestReadPathsBaseline` (internal/query/
readpaths_baseline_test.go). One seeded project at owner-shaped
proportions — 80 finished runs, 350 results each (mixed statuses, 30
failure message keys, retry pairs, 700 cases), a 10-kind × 20-value
label dictionary with ~20% result coverage, 30 defects × 50
defect_occurrences, branch run-properties, 5 dashboard rows; ANALYZE
done; every hot path EXPLAIN-analyzed + timed best-of-5 (SQLite; the
PG lanes run the same schema through the migration cycle).

### The law holds (asserted, green before any change)

| path | plan (SQLite) | time |
| --- | --- | --- |
| tree results scan (`ResultsTree` main read) | `SEARCH r USING ix_results_testrun (testrun_id=?)` | 60.0ms |
| tree labels join (dictionary) | run-leading `ix_results_filename` → `result_labels` PK → `label_values` rowid | 27.4ms |
| list results COUNT | run-leading `ix_results_filename` | — |
| run detail by id | `testruns` PK probe | — |
| dashboard trend window | `SEARCH USING ix_testruns_project (project_id=?)` | 9.7ms |
| dashboards list | `SEARCH USING ix_dashboards_list` | — |
| occurrence count (defect slice) | `SEARCH o USING PK (defect_id=?)` + PK joins | — |

### The gaps (recorded; tasks 2-5 close them)

| path | before plan | the gap |
| --- | --- | --- |
| tree defect-links (`defectLinksForRun`) | **`SCAN d`** (whole `defects`) × probe occurrences per defect, 75.4ms | `defect_occurrences` has NO testrun-leading index — the planner cannot lead from the run; it scans every defect instead. The defect-mode report tree at 10k defects scans them all per load |
| defects list (`triage.ListDefects`) | **`SCAN defects`** + **`SCAN ds`** (defect_scopes, per listed row!) + TEMP B-TREE for `updated_at DESC`, 8.0ms | no `(project_id, updated_at)` index for the ordering; `defect_scopes` has NO defect_id index — the subcount scans the whole table per listed defect |
| defect occurrence walk (`ListDefectOccurrences`) | PK `(defect_id=?)` probe + **TEMP B-TREE** for `(created_at, result_id)` order, 23.8ms | the PK's order is `(defect_id, result_id)` — every page request sorts the defect's whole occurrence set; a `(defect_id, created_at, result_id)` index is the keyset shape |
| trend window order | `ix_testruns_project` + TEMP B-TREE for the LAST term (the `id` tiebreak) | `(project_id, created_at)` cannot provide `(created_at DESC, id DESC)`; at 1M-run projects the tieback sort covers the project slice — widen to `(project_id, created_at, id)` |

### The census chunk (carried from 0(b))

The project-filtered chunk's SQLite plan stays free (see 0(b)'s
caveat); the aggregation-family decision — a
`(message_key, project_id)`-leading partial composite as the seek
path for the chunk — is TASK 3's, measured against this baseline.

## TASK 2-5 — the index decisions (migration 00049) + the after picture

One portable migration, `internal/db/migrations/00049_read_paths.sql`
(both dialects; Down returns the pre-change shapes exactly). After
plans re-measured on the same instrument (`TestReadPathsBaseline`, now
asserting every reshaped shape — red on the before-plans, green on
00049). Fixture note: the defect population grew 30×50 → 200×25
mid-lane to make the defect-links join order decisively run-led (at 30
rows the planner legitimately ties); timings across that boundary are
not same-fixture comparable — the PLAN shapes are the evidence.

| path | before | after (SQLite) | decision |
| --- | --- | --- | --- |
| tree defect-links | `SCAN d` (whole defects) × per-defect probes, 75.4ms @30 defects | `SEARCH o USING COVERING INDEX ix_occurrences_run (testrun_id=?)` → r id-probe → d PK, 36.7ms @200 defects | **ix_occurrences_run** `(testrun_id, defect_id, result_id)` — covering trio, run-led (the report-loading fix) |
| defects list | `SCAN defects` + `SCAN ds` per row + TEMP B-TREE, 8.0ms @30 | `SEARCH USING ix_defects_project_updated (project_id=?)` + covering subcount probes, ZERO sort, 29.8ms @200 | **ix_defects_project_updated** `(project_id, updated_at DESC, id)` — DESC-declared so the MIXED order (updated_at DESC, id ASC) walks natively; **ix_defect_scopes_defect** `(defect_id)` |
| occurrence walk | PK probe + TEMP B-TREE over the defect's whole set per page, 23.8ms | `SEARCH USING ix_occurrences_defect_time (defect_id=?)`, no sort | **ix_occurrences_defect_time** `(defect_id, created_at, result_id)` — the keyset shape (walk, count, last-occurrence probes) |
| occurrence count | PK probe + joins | same joins, rides the keyset index | (same index; the count's defect slice IS the walk's) |
| trend window / runs-list default order | `ix_testruns_project` + TEMP B-TREE for the id tiebreak | backward walk of the widened index, NO sort, 10.7ms | **ix_testruns_project widened** `(project_id, created_at, id)` — prefix-transparent to every consumer |

Pins: `TestReadPathsBaseline` (internal/query — asserts every reshaped
shape against the seeded fixture; the SQL restatements carry the
drift-warning in their header) + `TestReadPathsIndexSQLite/Postgres`
(internal/db — inventory + the Down/re-Up cycle; the PG twin also
asserts the DESC declaration survives the round-trip).

### TASK 3's carried census decision — NO composite index (measured on PG)

The open question from 0(b): whether the census chunk needs a
`(message_key, project_id)`-leading composite. Measured on the PG
lane (`TestReadPathsIndexPostgres`, healthy-project shape: 400 keyed
failures inside 20000 keyless rows): the chunk's plan SEEKS
`ix_results_message_key` — no Seq Scan, no `ix_results_project` (the
assertion would fail otherwise). With the echoed predicate the
existing partial index serves PG; SQLite's choice remains stat-noisy
(0(b)'s caveat) but a composite on the system's hottest WRITE table
(one more index per test_results insert) buys nothing PG needs.
**Verdict: no index; the predicate + top-limit probe are the fix.**

### FIX ROUND — ix_defects_project_updated's write cost (measured, decided)

The sonnet review's must-fix: the migration header claimed "+1 per
defects row (rare)" — WRONG. `attachTx` (internal/triage/defects.go)
bumps `updated_at` for EVERY newly written defect occurrence, so the
index sits on the hot ingest path — a failing-result flood attaching
to known defects rewrites it per attach — and on Postgres an indexed
`updated_at` forfeits HOT updates for the defects row (each attach
re-enters every defects index). Instrument:
`TestDefectsAttachCostSQLite/Postgres` (internal/db/
defects_attach_cost_test.go) — 2000 attachTx-shaped writes (occurrence
INSERT + defects bump) onto 100 known defects, plus the defects-list
READ at a realistic 5000-defect project; both dialects, three runs.

### The write side

| state | SQLite | Postgres |
| --- | --- | --- |
| A: as migrated | 3.87s (idx present) | 1.40s (idx ABSENT — the split) |
| B: minus defects-idx | 3.52s | 1.54s (≡A; noise) |
| C: v48 (no 00049) | 2.79s | 1.25s |
| **defects-idx isolated cost** | **177-485µs/attach** (runs 1-3) | **216µs/attach** (run 1, pre-split) |
| occurrence indexes (+2) | ~365µs/attach | ~110µs/attach (disclosed, kept) |

### The read side (defects list @ 5000 defects, best-of-5)

| dialect | with the index | without | verdict |
| --- | --- | --- | --- |
| SQLite | 4.4-7.5ms | **76-109ms** (root_cause slice walk + sort) | **15-16× win, stable ×3** |
| Postgres | 3.4-4.1ms | 3.4-4.0ms | **no delta** (PG's sort of a narrow slice is ~free) |

### The decision: DIALECT-SPLIT (00049 twin files, the 00043 pattern)

- **SQLite KEEPS ix_defects_project_updated** — the owner's mandate
  names defects-page latency; 76-109ms → 4-7.5ms per page at the
  audit's own "thousands of defects" scale is worth ~180-485µs/attach
  on the async ingest path (the reviewer's drop-unless-shown condition
  is met: the sort DOES matter at realistic counts, measured).
- **Postgres DROPS it** (00049_read_paths.postgres.sql creates the
  other four only) — there the index measured pure write cost plus
  HOT forfeiture with ZERO read benefit; PG's defects list walks a
  project-leading defects index (fingerprint/message_key/root_cause
  all lead project_id) and sorts the state-filtered slice, measured
  ~4ms at 5000 defects.
- The migration header now carries the honest per-occurrence cost and
  the dialect note; the inventory pins assert the divergence
  (SQLite: five indexes; PG: four, and `ix_defects_project_updated`
  absent).

## TASK 6 verdicts (the ledgered items)

- **Stop persisting noop rows: BLOCKED** — reason: the public
  `GET /api/v1/uploads/{id}` batch-status wire (openapi'd,
  `BatchView` in internal/ingest/service.go) lists per-file rows from
  `upload_files` INCLUDING noop outcomes; a re-upload batch's file
  list would silently lose its noop entries — a wire drop under "no
  functionality drops". The anchor invariant itself would allow it
  (00048's reshapes left no reader depending on noop rows for
  answers; GC only deletes them); the blocker is purely the
  batch-view wire. (The 0(d) twin fix hardened the rows that DO
  persist.)
- **Fat-column narrowing: no planner evidence of cost** — the
  before-picture's cost sat in MISSING indexes (closed above), not
  wide rows; `upload_files`' wide-heap exposure was already retired
  by 00048's partial indexes, and the defects/triage list columns are
  narrow. Verdict: nothing to narrow this change.
