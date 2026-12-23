# Design: add-allure2-container-ingest

## 1. The law as it stands, and what this change must keep

The proposal reads the code by symbol; five laws bind this design.
THE PACK LAW (`storage`, "Raw files of a batch form one pack"; `ingest`,
"Raw storage" as the packs rewrote it): every file the staging loop
stores below the ceiling is a member of its batch's pack, result files,
context files and parse failures alike; a container takes that arm
(`asMember`: not name-keyed) and is stored as a result file's bytes are,
a member below the ceiling, its own object at or above it, its registry
row naming the member. Its parse reads the batch's bytes before the pack
(`parseAndHashFiles`), as a result's does; no lane re-parses stored bytes
today. THE RAW LAW (`ingest`, "Raw storage"): result JSONs, context files,
globals, quarantine, orphans and late arrivals keep their raw copy AND
registry row; only a same-batch-referenced attachment-class file skips
both. THE RE-PARSE LAW (`commitBatch`'s registry compare): identical
bytes are a no-op; the same bytes under another name are deduped;
changed content is a new immutable version replacing the superseded
rows; nothing re-parses on a no-op. THE LINKING LAW (`storage`,
"attachments_json keeps only the linking state"; `storeAttachments`): a
declared ref links from the same batch, an earlier batch (registry by
source name) or a later batch (the late-link pass), and is retired from
the JSON once its row stands; the fixture's refs ride all three
unchanged. THE SINGLE WRITER (locked-517): every DB write sits on the
serialized writer and IO never does; a container's rows land inside its
batch's transaction and no storage read is added inside one. And the
finding that decides the pairing (the proposal's): allure-pytest names
each file with a fresh uuid, `children` name the content uuids, and the
corpus in the tree shows it in every file.

## 2. THE FILE's ROLE

`IsAllure2Container(name)` reports a `*-container.json` base name, the fourth role beside
`IsAllure2Result`, `IsAllure2Context` and `IsAllure2Attachment`. `parseFile` gains the arm:
`ParseAllure2Container` returns the container (its `uuid`, its `children`, its `befores` and
`afters` entries verbatim as JSON) or an error; an error quarantines the file whole ("parse
error"), the batch proceeding, exactly as a bad result file does: a deterministic parser fails
identically on a re-send, so the re-send of a quarantined version is a no-op.

A container is STRUCTURED: `attachmentClassFile` answers false for it, so it takes the general
raw arm (raw copy, registry row, never a blob-plane store, never a registry skip); `formatOf`
answers `allure2` for it (it contributes zero results to the counter); the file outcome is
`stored` on a new version, `noop` on a re-send, `quarantined` on a decode failure. The
late-link pass (`storeAttachments`, pass 2) skips it as it skips a context file: it is never
attachment material and never triggers the run's ref index. The transform chain sees results
only; a container rides verbatim. A container writes no result row, no case, no label, no
counter, no verdict; its batch writes rows the report's freshness stamp reads (§9 THE STAMP), so a
cached document is recomputed after a late or changed container; the `batch.ingested` frame is the
live plane's, no input of the report's stamp.

The watchers change nothing: `agent.scan` and `mappingWatcher.scan` already make pending
every non-dot regular file; a container written alone in a watched directory already rides the
next batch. The NAME-keyed surfaces are §10's.

## 3. THE WIRE SHAPE CONSUMED

allure-pytest's `model2.TestResultContainer` (the committed corpus is
its output; allure-java's and allure-go's carry the same keys, the
dogfood guard pins `children`, `befores`, `afters`): `uuid`, `name`,
`children[]` (result uuids), `befores[]`, `afters[]` (each a
`TestBeforeResult`/`TestAfterResult`: an `ExecutableItem` with `name`,
`status`, `statusDetails{message, trace, known, flaky}`, `stage`,
`steps[]`, `attachments[]` of `{name, source, type}`, `parameters[]`,
`start`, `stop`), `links[]`, `start`, `stop`. Falsy fields are ABSENT
(`asdict`'s filter): the corpus's afters `region::<lambda>` and
`tmp_path_factory::<lambda>` carry `start` alone, and the `region`
container carries no `children`. CONSUMED: `uuid` (identity, §8),
`children` (pairing, §4), `befores` and `afters` (stored verbatim, §5;
their nested steps and refs walked by the standing collectors, §7).
NOT CONSUMED beyond the raw copy: the container's own `name`, its `extra`
block (allure-java's: retries and known attempts, which the report
derives from the results themselves), `description`, `links`, `start`,
`stop`; a fixture's own `description`, `descriptionHtml`, `stage` and
`parameters` (its node's parameters stay empty, as a carrier stage's do).
Unknown fields are tolerated; a `children` entry that is not a string or
`null` (a `null` is the empty child: §4), or an entry array that does not
decode, fails the file (§2). Child strings are untrusted: they reach SQL
as bound parameters and no path.

## 4. THE PAIRING

A container's fixtures belong to the ATTEMPTS its `children` name: one
row per child, never per case (a retry has its own result file, its own
uuid and, in allure-pytest, its own container). A child `X` pairs with
every result row of the same testRun whose SOURCE UUID is `X`: the
result file's own `uuid` field as written. The file NAME is no key
(allure-pytest mints it fresh), the container's own uuid is no key (it
names the container), a child naming no landed result pairs with
nothing yet (§8). A container without `children` attaches to nothing,
as the oracle's failed test shows: its `region` container carries none
and the CLI's record carries no fixtures. Parity over inference: what
Allure would not attach, Testorama does not attach. A container with MANY
children (a class- or session-scoped fixture: the adapter writes one
container per fixture, `children` naming every test that used it) lists
its fixtures on EVERY child, as the Allure report does: one row per child.

THE SOURCE UUID IS PERSISTED: `test_results.source_uuid` (§5) holds the
file's `uuid` field when non-empty; empty for a file without one and
for every non-Allure-2 format (JUnit results carry none). The parser's
fallback id (`stableFileID`, `file:<name>`) is a parse convenience, never
a source uuid. Two result rows of one testRun may share a source uuid
(a re-landed attempt under another name before the dedupe law caught
it): each pairs; the uuid is the attempt's identity, not a unique index.
An EMPTY child string is no key: it lands no row and pairs with nothing (a
uuid-less result's `source_uuid` is `''`, and an empty child would
otherwise pair with every one); a child the list names twice lands one row
(the unique key is the law, never an error). A `null` entry decodes as the
empty string and takes that rule.

## 5. THE STORE

ONE migration (the next free number; `00068` at the dispatch: `00067` is the batch packs'), portable
(the house's ADD COLUMN form; the index partial on both dialects):

- `ALTER TABLE test_results ADD COLUMN source_uuid TEXT NOT NULL DEFAULT ''` and
  `CREATE INDEX ix_results_source_uuid ON test_results(testrun_id, source_uuid) WHERE
  source_uuid <> ''`. The ingest INSERT names the column; JUnit and uuid-less files write ''.
  The children-to-rows probe reads this index, its WHERE stating `source_uuid <> ''` beside the IN
  list (SQLite serves a partial index only to a query that implies its WHERE: `INDEXED BY` over the IN
  list alone fails `no query solution`, unpinned it scans: `sqlite-partial-index-probe.log`); a pin in
  `ingestplans.go`'s EXPLAIN shape.
- `CREATE TABLE result_containers`: the house side-table shape (`run_artifacts`'): `rid BIGINT`
  (storage tier), `id TEXT UNIQUE`, `org_id`, `project_id`, `testrun_id VARCHAR(30) REFERENCES
  testruns(id) ON DELETE CASCADE`, `child_uuid TEXT NOT NULL`, `container_uuid TEXT NOT NULL
  DEFAULT ''` (the wire uuid; empty when the file carried none), `filename TEXT NOT NULL` (the
  registry file name), `version INTEGER NOT NULL` (the registry version of this landing),
  `befores_json` and `afters_json` (the entry arrays as written; compressed through
  `db.CompressContent`, the magic-prefix codec `steps_json` uses), `created_at BIGINT`,
  `PRIMARY KEY (created_at, rid)`, `UNIQUE (testrun_id, filename, child_uuid)`, and
  `CREATE INDEX ix_result_containers_child ON result_containers(testrun_id, child_uuid)`.

ONE ROW per landed container version per child. The row keeps the container's identity (wire
uuid, else file name: `container_uuid <> ''` decides), so replacement (§8) deletes by it and
the read (§9) joins by `child_uuid` against `test_results.source_uuid`. No `result_id`: the
container-first order (§8) has no result to point at, and a join by the attempt's own uuid
serves both orders with one rule. Retention rides the testrun (CASCADE): the run's purge sweeps
the rows; a per-result delete inside a live run (the quota ladder) leaves that result's rows
unreferenced until the run's purge, a bounded residue (at most the run's containers), recorded
in §14. A hidden result's rows stand: unhide must find them.

WHY NOT THE STAGED CARRIER (`steps_json`): three reasons. The body digests hash `steps_json`; a
fold would change a result's body identity when a late container landed, and on every run for
every test with a fixture. Replacement inside a folded carrier needs per-stage provenance and a
rewrite of the result row by a later batch; a table deletes by identity. The container-first
order would need a children index over landed containers to find them when the result lands; the
table IS that index. `steps_json` stays the result file's own bytes; the carrier convention stays
what it is for producers that fold stages themselves.

NO BACKFILL of `source_uuid`: the DB alone cannot derive it (the file name's uuid is not the
content's). Runs ingested before this change pair with nothing; their already-landed containers
are registry no-ops on a re-send by the re-parse law (§14).

## 6. THE ORDER

A stage group (Set up, Tear down) lists, together, the result file's own carrier stages (`beforeStages`/`afterStages`,
when the file carries the staged OBJECT) and every paired container's entries of that group, ordered by `start`; ties and
untimed entries keep document order (the file's own first, then the containers in registry order, then each container's
entries as written). The oracle fixes the rule: its befores run `tmp_path_factory` (start …328) then `tmp_path` (…329);
its afters run `tmp_path::1`, `tmp_path::<lambda>` (…343) then `tmp_path_factory::<lambda>` (…463), the last container's
file sorting FIRST: file order would invert the afters. A classic ARRAY result file contributes no stages of its own; its
`testStage` stays the body.

## 7. THE ATTACHMENTS

THE STANDING LAW FOR STEP ATTACHMENTS, cited: a ref rides the step that carries it
(`ParseAllure2Result`: "those refs ride the STEP's own attachments array"); `collectStepAttachments`
walks the steps tree and the staged carrier's three groups into the result's declared refs,
deduped by (name, source), depth bounded by `allure2MaxStepDepth`; the rows are the RESULT's
(`attachments`, `UNIQUE (result_id, name, hash)`: "one ref row per result attachment; the BLOB
is what dedupes"); the synthesized node under the step resolves its link by name
(`stepAttachmentLink`). The owner is the step, by position.

A fixture's refs ARE the result's refs, by that law: the collector walks each fixture entry's
tree (the same function, the same bound, the same (name, source) dedupe), the refs are declared
on the paired result AFTER the result file's own refs, and the three arrival orders serve them
unchanged: same-batch bytes link in the attachment pass; bytes from an earlier batch resolve by
`attachmentFromRegistry` (source name); bytes from a later batch link through the late-link
pass, which reads the declared refs. Two consequences the implementer owns (mechanics): a
same-batch attachment referenced ONLY by a fixture joins `blobBases` (single copy, no registry
row: the "Raw storage" exception), and a declaration written onto a row the run's cached ref
index already folded (seq at or below its high-water) must reach that index too, or a later
batch's bytes find no ref until a restart rebuilds it.

SURFACED UNDER THE FIXTURE ALONE: a fixture's attachment is a child of the step that carries it
and nothing else. The top-level `attachments[]` (the body's aggregated links) and the Test
body's inline fold (the CLI parity rule: result-level attachments fold AFTER the last top-level
step) skip every attachment whose name a paired fixture of that result declares; the composed
detail's Attachments tab still lists it through its own walk of the stage groups, with the
origin `setup` or `teardown`. The match is by NAME (the ref's identity at every surface: the
source file name is not persisted); a body attachment sharing a fixture's name under one result
is hidden from the body fold by this rule (§14).

## 8. THE ARRIVAL ORDERS, REPLACEMENT AND RETENTION

| order | what lands | what the reader sees |
|---|---|---|
| same batch | the result's row with its `source_uuid`; the container's rows; the fixture refs declared on the result at insert; same-batch attachment bytes linked | the fixtures, at once |
| result first, container later | the container's batch probes `source_uuid IN (children)` on the serialized writer: for each found row, its rows and the fixture refs declared on it (`attachments_json`, the standing chunk rewrite; bytes linked same-batch, by registry, or left declared) | the fixtures on the next document fetch (the stamp moved: §9) |
| container first, result later | the container's batch lands its rows keyed by `child_uuid` (no row to declare onto); the result's batch reads the rows naming its uuid before its transaction and declares their refs at insert | the fixtures the moment the result lands |
| never | the rows stand, unjoined, until the run's purge | nothing (no result to show them on) |
| replaced container (changed bytes, same file) | version + 1: the rows of that identity (`container_uuid`, else `filename`) are deleted, and with a wire uuid the rows of its file name too (a version that lost or changed its uuid leaves no second set against the unique key), and the new version's inserted in the same transaction; the earlier refs stay declared (retirement is the link's business) | the new fixtures only |
| same container, another name | deduped: a no-op by the content law | unchanged |
| replaced result (changed bytes) | the superseded rows die, the new rows carry the file's `source_uuid`; the container rows need no write | the fixtures follow the uuid |
| quarantined container | raw staged, `quarantined`; a quarantined REPLACEMENT keeps the prior version's rows (the result law: "a quarantined replacement keeps the prior version indexed") | the prior fixtures |

RETENTION: the container's bytes ride the raw plane exactly as a result file's do (a pack member
below the ceiling, its own object at or above it: the pack law), the raw copy a result file's does
(pruned by the ladder while the parsed record outlives it, as `steps_json` outlives its raw file);
the fixture rows are that parsed record. A re-send after the raw copy is pruned is still a registry
no-op (the hash row stands).

## 9. THE REPORT

THE READ: the reports store loads `source_uuid` with each result row and the run's
`result_containers` rows in one query per snapshot (`WHERE testrun_id = ?`), grouped by
`child_uuid`; `bodyStages` merges the paired rows into `setup` and `teardown` by §6 and hands
every entry to `convStageList` unchanged (the entries ARE the carrier's stage shape: `stepTimes`
reads allure-pytest's bare `start`/`stop` and the java line's nested `time` alike; attachments
resolve by name; the node gets its `stepId`). `buildSharedStageIndex` counts the container
entries' windows exactly as it counts carrier stages, so a session fixture re-listed by several
tests of the run fades by the standing two-witness rule.

THE STAMP: a container's batch moves no counter and no `result_seq` (the per-testRun ingest order: a
container is no result), `attachments_json` is no stamp input, and the memoized `SnapshotFor` with the
document's ETag (`etagFor`, `etagForResult`) would serve the stale snapshot after a late or changed
container whose fixtures link no attachment. The run's container rows therefore ride the stamp as
`attStamp`'s inputs do: one aggregate per freshness check, the COUNT and the newest `created_at` over
the run's `result_containers` (the `(testrun_id, …)` index's prefix), folded into `etagFor`. A
replacement writes new rows, so the newest `created_at` moves; a no-op writes none and moves nothing.
The lettered list (`web-ui-reports`, "Missing attachments follow the registry": the flagged set, the
flagged-pack set, the tombstones) gains this fourth input: a named extension.

THE RESULT IS UNTOUCHED: `status`, `start`, `stop`, `duration_ms`, `steps_json`, labels,
parameters are the result file's; nothing is derived from a fixture. The rule rests on the
adapter: allure-pytest's `pytest_runtest_makereport` copies the SETUP phase's status and
`statusDetails` onto the test result (`report.when == "setup"`) and lets a FAILED or BROKEN
teardown overwrite a pass (`report.when == "teardown"`), so the result's own status already
says what a failed fixture did. The fixture's status is shown as written; the test's is never
recomputed from it.

THE FIXTURE NODE: name, status (an absent or unrecognized status renders `unknown`, the CLI's
answer for the corpus's status-less afters), its steps, its attachments as children, its own
timing (`start`, `stop`, `duration = stop - start` clamped at 0 by `stepTimes`), and its
`statusDetails` (message, trace) when it carries them, on the key the step node already types
(`ViewerStep.statusDetails`, rendered by `StepRows.vue` when present), and the same message and
trace as `error` `{message, trace}` beside it: the key the vendored viewer's fixture mapper
reads (the oracle's own node shape: `duration, error, id, name, status, steps, type`), so a
failed fixture shows its message in the report as the oracle's does. A stop-less fixture
carries no duration (the honest unknown of the step-timing law). A fixture that failed or
broke opens its stage by the composed detail's standing first-failure rule; nothing else in
the web changes.

PARITY: the oracle is the committed reference over the committed corpus (the proposal's
"THE ORACLE IS IN THE TREE"); the conformance test compares the passed test's `setup[]` and
`teardown[]` with the reference's: the same entries in the same order by name and status,
durations equal where the reference carries a nonzero one, and the failed test's groups both
empty. Two differences stay and are RECORDED, never silent (hard rule 6): the node shape
(`conformanceDeviations["stage-node-shape"]`, standing) and the stop-less fixture's absent
duration against the CLI's 0 (a new `conformanceLacking` entry by the lists' own taxonomy: a
reference key ours does not carry). The vendored viewer reads the two arrays through its fixture
mapper (`id`, `name`, `status`, `steps`, `duration`, `error`): it shows every fixture's name,
status, steps and attachments and a failed fixture's status and error text (the node carries
`error` beside `statusDetails`: the oracle's own shape); the test's own error is the result's.

## 10. THE WAKING SURFACES

- `isDiscoveryFile` (`internal/commands/discovery.go`) matches `*-container.json` beside the standing two
  patterns, and the `-d` help of `testo run` names the three: a directory that received only containers so
  far latches as the results dir (the `cli` delta).
- `allureResultsWalk` (`internal/importfmt/results.go`) emits a container VERBATIM like a context file:
  under the resume journal (`em.Skip` on the source path), through the plain `em.Add` (never the attachment
  gate), counted as context (no result, no `Ignored`).
- The two watchers: no change (§2); the fact is recorded here and in the `ingest` delta.

## 11. THE COMMITTED DIRECTORY, THE PINS AND THE MUTANTS

THE COMMITTED DIRECTORY, `internal/ingest/testdata/allure2-container/`,
handcrafted in allure-pytest's shape and key order (the tree's own
precedent for raw results: "handcrafted but shape-checked against
genuine `allure-pytest` output"), every file named by a uuid that
differs from its content's, as the adapter names them:

- `a1b2c3d4-0000-4000-8000-000000000001-result.json`: `uuid`
  `9f8e7d6c-1111-4111-8111-00000000000a`, `test_container_fixtures`
  (passed), one body step `place order` (2000 to 2400), `start` 2000,
  `stop` 2500, no attachment of its own.
- `b2c3d4e5-0000-4000-8000-000000000002-container.json`: `uuid`
  `7a6b5c4d-2222-4222-8222-00000000000b`, `children`
  `[9f8e7d6c-1111-4111-8111-00000000000a]`; `befores`: `login session`
  (passed, 1900 to 1990; step `open browser` passed 1905 to 1950;
  attachment `session.log` from
  `c3d4e5f6-0000-4000-8000-000000000003-attachment.txt`); `afters`:
  `logout session` (passed, 2505 to 2590; step `close browser` passed
  2510 to 2550; attachment `teardown.log` from
  `d4e5f6a7-0000-4000-8000-000000000004-attachment.txt`).
- the two attachment files (`session opened`, `session closed`).
- THREE DECOYS for the pairing: `9f8e7d6c-1111-4111-8111-00000000000a-result.json`
  (FILE-named like the child, content `uuid` `5e000000-0000-4000-8000-00000000000c`,
  `test_decoy_named_like_the_child`) and
  `e5f6a7b8-0000-4000-8000-000000000005-result.json` (content `uuid`
  EQUAL to the container's, `test_decoy_uuid_like_the_container`).
- `f6a7b8c9-0000-4000-8000-000000000006-result.json`: content `uuid` EQUAL to the container's FILE-NAME
  uuid `b2c3d4e5-0000-4000-8000-000000000002`, `test_decoy_uuid_like_the_container_filename`.
- the replacement's second version is built by the cell (the before's
  status to `failed` with a `statusDetails`, one step more in the after).

Every mutant is a byte-recorded edit, run, logged red, restored.

| pin | what it pins | the mutant that reds it |
|---|---|---|
| P1 `ingest` | the directory in one batch: the container's outcome `stored`, its raw copy and registry row present, one `result_containers` row (child `9f8e…`), `source_uuid` on the four result rows | M1 the parse arm removed (the container an unknown file again: no row, no fixtures) |
| P2 `ingest` | the pairing: only `test_container_fixtures` pairs; all three decoys pair with nothing (their groups empty, no row); an empty child lands no row | M2 pairing by the child's file name (decoy A pairs); M3 pairing by the container's own uuid (decoy B pairs); M12 pairing by the container's own FILE-NAME uuid (decoy C pairs); M26 an empty child landed as a row (the uuid-less result gains the fixture) |
| P3 `ingest` | the three arrival orders (§8's first three rows) by one table-driven cell: same document for all three; through the MEMOIZED path too: one Synthesizer, `SnapshotFor` before the late container's batch and after it answers the new fixtures (a fresh `Build` proves nothing) | M4 the container-first reconcile removed (the result's batch declares nothing: the fixture's attachment child is missing while the fixture renders); M5 the result-first declaration removed (the attachment child missing in the container-later order); M25 the containers' stamp input removed (the memo answers the pre-container snapshot; the ETag is unchanged) |
| P4 `ingest` | the idempotent re-send: every file `noop`, the row count unchanged, the document byte-identical | M6 the container re-parsed on a no-op (a second row set) |
| P5 `ingest` | the changed container: version 2, the identity's rows replaced (one live set), the document, through the same memoized path, shows the new before `failed` with its message and the after's third step, the result's status still `passed` | M7 replacement appending (two sets: the old `passed` before still listed); M8 the test's status derived from the fixture (`failed`) |
| P6 `ingest` | the attachments: `attachments` rows for `session.log` and `teardown.log` owned by the result; bytes in the same batch, an earlier batch and a later batch each link (three legs); a same-batch fixture-only attachment leaves no raw copy and no registry row | M9 the collector not walking the fixtures (no rows); M10 `blobBases` without the fixture refs (a registry row appears) |
| P6b `ingest` | the container-later declaration reaches the run's CACHED ref index (§7's second consequence): the result lands, an unrelated raw file builds and caches the index, the container lands ALONE (its probe declares on the folded row), and the logs of a LATER batch still link (both rows, the before's attachment child) | M27 the fold neutered (the later batch's bytes find no ref: no `attachments` row) |
| P7 `ingest` | a container that is not JSON quarantines (`quarantined`, raw staged, the batch proceeds); a quarantined replacement keeps version 1's rows | M11 the decode error swallowed (zero rows, `stored`) |
| P8 `ingest` | a container without `children` lands `stored` with zero rows and nothing declared | M12 pairing by the container's own FILE-NAME uuid (decoy C, in the cell's run, pairs: a row appears) |
| P9 `ingest` | the children probe: ONE statement per chunk over the batch's children, served by `ix_results_source_uuid` (the `ingestplans.go` EXPLAIN pin); a result's insert adds no per-row probe | M13 a per-child probe (the statement count grows with the children) |
| P10 `reports` | the document of `test_container_fixtures`: `setup` = [`login session`: passed, duration 90, steps [`open browser` 45], attachment `session.log`], `teardown` = [`logout session`: passed, 85, [`close browser` 40], `teardown.log`]; `start` 2000, `stop` 2500, `duration` 500; `attachments[]` = [] and the body fold free of both; a decoy's groups empty | M14 the merge removed; M15 the fixture attachment folded into the body or listed top-level |
| P11 `reports` | the order rule: two containers and a carrier stage interleave by `start` (the oracle's afters shape) | M16 file order (the afters inverted) |
| P12 `reports` | the status and error: a fixture `failed` with `statusDetails` renders `status` `failed` and the message on its node (`statusDetails` and `error` alike); an absent status renders `unknown`; a stop-less fixture has no `duration` key; the test's `status` is the result file's | M17 `statusDetails` or `error` dropped; M18 an absent status rendered empty |
| P13 `reports` | the corpus: `setup` and `teardown` of the passed test equal the reference's by name, status and order (2 and 3 entries; durations 1, 6, 0 where the reference has them); the failed test's groups empty; the deviation lists name the two differences; and a two-result cell sharing ONE container (children `[u1, u2]`, one before with a fixed window): the second result's node carries `shared: true`, the owner's does not | M19 `children` ignored (the `region` fixture appears on the failed test); M20 the shared census skipping container rows (a re-listed session fixture stops fading) |
| P14 `importfmt` | `allureResultsWalk` over a directory with a container: the container in the output byte-identical, `Ignored` without it, a resumed walk skipping it | M21 the container left in `Ignored` |
| P15 `commands` | `isDiscoveryFile` answers true for `*-container.json`, false for a stray `.json`; the `-d` help names the pattern | M22 the pattern removed |
| P16 `db` | the migration's shape and Up/Down cycle on SQLite and Postgres (the per-migration pin); `sqlc` regenerated; the read-path inventory | M23 the partial index dropped (the EXPLAIN pin reds) |
| P17 `web` | the mount cell: a document with the fixtures of P10 and a failed before renders Set up's fixture row with its status, its step and its attachment child, Tear down likewise, the failed before opening Set up by the first-failure rule | M24 the composed detail reading the fixtures (today: the groups stay empty) |
| P18 `web` | the journey cell: the directory uploaded through the seed, the composed detail of `test_container_fixtures` listing both groups, the vendored mount's `data/test-results/<id>.json` carrying them, the decoys' groups empty | M1 again, end to end |

## 12. THE ZONE, THE MIGRATION AND THE SEAMS

The zone is the proposal's. The migration appends its file to `sqlc.yaml`'s schema list; `dev sqlc` regenerates the
models; the per-migration pin is `internal/db/upgrade_00068_test.go` (the landed tree's per-migration family,
`upgrade_000NN_test.go`). The seams: `ingest` (`IsAllure2Container`, `ParseAllure2Container`, the parsed-file payload,
the commit's container rows and declarations, the attachment pass's fixture jobs), `model` (the source uuid on
`Result`), `reports` (`ResultRow` gains the source uuid; the snapshot gains the run's containers; the stamp gains the
run's container rows), `importfmt`, `commands`. The docs: `formats.md`'s "Allure2 directory context files" table gains
`*-container.json` (parsed: a test's set-up and tear-down; stored raw with its registry row) and its `uuid` row says
what the uuid pairs; `conformance_test.go`'s lists gain §9's entry.

## 13. Rulings (the spec lane's; each with its why)

The fifteen rulings are the proposal's list ("Decisions the brief was silent on"), each with
its why and the section that carries it; the brief's own asks are answered in the proposal's
table. The lane's unsure items stand as the review ruled them (round 1, Q4): the column on
`test_results` under its partial index, the pairing per child, the carrier's stages ruled by
the merge of §6.

## 14. Risks and their bounds

- PRE-CHANGE RUNS pair with nothing (no uuid on the rows; a byte-identical container re-send is a registry no-op).
  Stated in the docs; a backfill from unpruned raw files is returned to the queue.
- THE NAME RULE OF §7: a body attachment sharing a fixture's name under one result is hidden from the body fold
  (still in the Attachments tab). Rarer than the wart it prevents; an owner column is the fix if it ever shows (§15).
- THE UNREFERENCED ROWS of §5: a per-result delete inside a live run leaves that result's rows until the run's
  purge; bounded by the run's containers, never read.
- INGEST COST: a result's insert gains one bound parameter and no probe; a many-children container stores its
  entries once per child (compressed, bounded by the run's results) and, when its fixtures carry attachment refs,
  rewrites those children's `attachments_json` in its batch (the writer's batch: at most one rewrite per child per
  container, so bounded by the run, and rare: a fixture with attachments scoped beyond the test); a container's
  batch gains one chunked probe and its rows (P9).
- THE SHARED FADE turns live on real data: a session fixture re-listed per test now reaches the census through
  containers; the rule is unchanged and pinned (P13's M20, on the two-result cell).

## 15. Returned to the queue (A16)

- `add-report-import-fixtures`: the published-report importers emit one container per record (`emitResult` from
  `beforeStages`/`afterStages`, `emitA3Result` from `setup`/`teardown`), and the fixtures' steps ride this
  change's table with no importer logic of their own. A different surface; it does not swell this lane.
- A `source_uuid` backfill from unpruned raw result files, if the owner wants pre-change runs repaired.
- An owner column on `attachments`, if §14's name rule ever shows.

## 16. A18: the review owed

THE SCREEN MOVES BY THE SERVER's DATA: the composed detail's Set up and Tear down groups gain rows, and the
vendored viewer's data files gain entries, for every test with a container. `web/src` is expected to stay
untouched (the composed detail already renders `doc.setup` and `doc.teardown`): the empty diff is the proof of
the cheap form, and the cheap form is owed. THE EVIDENCE PAIR is the journey cell's (P18), and THE CELL TAKES
ITS OWN SHOTS: no capture script is written (the vocabulary gate's allowlist stays as it is; the runner's
`page` and `test.info().outputPath` need no entry); the cell shoots the composed detail and the awesome mount
of the same test (the `allure-parity` skill's pair), light and dark, BEFORE it asserts (the base's cell reds
on the assertions: a cell that asserts first leaves no picture), each side's log naming its commit and every
shot's sha256. The recipe runs twice: the before against a server built at the base (`main`'s tip at the
implementation's opening, the commit the master clones the lane at: `f9d4b3e7` at this dispatch), the after
against a server built at the reviewed tip. A diff under `web/src` that is not empty owes the full form instead.
