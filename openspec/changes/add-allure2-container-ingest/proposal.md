# Proposal: add-allure2-container-ingest

<change type="add" scope="internal/ingest (allure2.go, service.go, helpers.go, formatOf, collectStepAttachments' callers), internal/model (model.go: the result's source uuid), internal/db/migrations/00068_result_containers.sql (new; the next free number at the implementation's opening, after the batch packs' `00067`), internal/db (sqlc models, ingestplans.go, upgrade_00068_test.go), internal/importfmt (results.go: allureResultsWalk), internal/commands (discovery.go: isDiscoveryFile; run.go: the -d help), internal/reports (store.go, synthesize.go, conformance_test.go: the deviation lists), web/tests (composedResultDetail.spec.ts; journey/seed-journey.sh and one journey cell), docs-site/docs/reference/formats.md">Raw `allure-results` ingest drops the `*-container.json` files: a test's set-up and tear-down never reach the report. This change makes the container a result-bearing file of the Allure 2 results directory (parsed for its fixtures, stored raw like a result), pairs its fixtures to the test by the result's source uuid (the only key Allure's own adapters leave usable: a file name carries a different uuid than the file's content), stores them in one new table beside the result, and renders them as the detail's Set up and Tear down groups and in the vendored viewer's data, where the Allure report of the same results renders them. The result's own status, timing and body stay the result file's; a late container reconciles in either arrival order; a re-send is a no-op by the standing law and a changed container replaces the rows of the container it is.</change>

## Why

THE OWNER's words (Dec 23, 13:20 CET; verbatim; the record is
`~/.tmp-ci/container-logs/user-report-1223-allure-container.md`):

> Are you working on this:
>
> Setup and teardown steps are **not** in alpha.6. Raw `allure-results` still drop the `*-container.json` files, so the request I wrote for that still applies.

THE MASTER's verification (the same record; read-only on `main`
`14ac1c01`, the alpha.6 release commit): the request is in none of the
master's records; the fact holds: `IsAllure2Result`, `IsAllure2Context`
and `IsAllure2Attachment` classify a results directory's files by name
and a container is none of the three, so `parseFile`'s default branch
("Attachments and unknown files: raw storage only") stores it raw and
never parses it; the two ingests differ (the report importer carries a
test's set-up and tear-down, the raw ingest does not); the composed
detail renders the three stage groups from the result's stages and
they stay empty for allure-pytest runs.

WHAT THE CODE SAYS TODAY (read by the spec lane; every claim by symbol):

- THE ROLES: `allure2.go` names three roles by file name:
  `IsAllure2Result` (`*-result.json`, parsed), `IsAllure2Context`
  (`executor.json`, `environment.properties`, `categories.json`: stored
  raw, properties or raw only) and `IsAllure2Attachment`
  (`*-attachment.*`). Everything else takes `parseFile`'s default
  branch; `attachmentClassFile` classes such a file as blob material,
  `formatOf` labels it `other`. A `*-container.json` lands today as an
  unknown file: its raw copy and its `upload_files` row, nothing parsed.
- THE WATCHERS ALREADY CARRY IT: `agent.scan` (`internal/commands/watch.go`)
  and `mappingWatcher.scan` (`internal/live/volume.go`) make pending every
  non-dot regular file of their root. Three surfaces are NAME-keyed:
  `isDiscoveryFile` (`internal/commands/discovery.go`: `*-result.json`
  and `*-attachment.*` decide which directory is the results dir), the
  `-d` help of `testo run` (the same two patterns), and `allureResultsWalk`
  (`internal/importfmt/results.go`): the `allure-results` URL import
  IGNORES a container (`rep.Ignored++`: "history/, containers.json,
  stray files: present but unused"). A URL import of a results directory
  loses every fixture before the ingest sees it.
- THE MODEL: `test_results.steps_json` holds the result file's `steps`
  verbatim (zstd since storage v2). Two shapes are read: the classic
  allure2 step ARRAY, or the staged OBJECT carrier
  `{testStage, beforeStages, afterStages}` that `stagedBody` documents as
  "the model layer has no before/after-stage concept, so producers that
  want stages (the demo suite's container-merge, any uploader adopting
  the convention) ride them through the raw steps column verbatim". The
  tree's one producer of the carrier is the synthetic generator
  (`examples/synthetic/gen/fixture.go`, `jsonStagedSteps`). There is no
  step table and no stage column; a step's attachments are refs on the
  step's own array, collected by `collectStepAttachments`.
- THE REPORT IMPORTERS FOLD ATTACHMENTS, NOT FIXTURES: `emitResult`
  (`internal/importfmt/report.go`, the `beforeStages`/`afterStages` of
  the allure 2 report entity) and `emitA3Result` (`allure3.go`, the
  `setup`/`teardown` of the allure 3 record) copy the fixtures'
  ATTACHMENT REFS to the result level and drop the fixtures' steps
  ("the model layer has no before/after-stage concept"). The master's
  "the report importer carries a test's set-up and tear-down" holds for
  the attachments alone; a published report's fixture steps are dropped
  today as well (returned to the queue, design §15).
- THE READERS: `bodyStages` splits the stored steps into the three stage
  groups and `convStageList` turns a stage entry into the viewer's step
  node (name, status, its steps, its attachments as children, both
  timing shapes); the per-result document carries them as `setup` and
  `teardown`; `ComposedResultDetail.vue` reads `doc.setup` and
  `doc.teardown` from
  `/api/v1/projects/{p}/testruns/{run}/results/{rid}/document`; the
  vendored viewer reads the same two arrays through its fixture mapper
  (the entry bundle `app-6b18034d27687d2999a4.js`: an entry's `id`,
  `name`, `status`, `steps`, `duration`, `error`,
  `hasSimilarErrorInSubSteps`). `conformanceDeviations["stage-node-shape"]`
  records that our stage node is a step node, not the CLI's fixture shape.
- THE ORACLE IS IN THE TREE: `internal/reports/testdata/conformance/
  allure-pytest` is genuine allure-pytest output carrying three
  containers, and `reference/` is the `allure@3.34.1` CLI's report over
  it (its PROVENANCE names the command). The passed test's record
  (`data/test-results/2ae08d1e2b1f6f5ee84798ec37f68772.json`) carries
  two befores (`tmp_path_factory` 1 ms, `tmp_path` 6 ms) and three
  afters (`tmp_path::1` passed 0 ms, `tmp_path::<lambda>` unknown 0 ms,
  `tmp_path_factory::<lambda>` unknown 0 ms): ORDERED BY START across
  two containers, the test's own `start`, `stop` and `duration` (3 ms)
  excluding them, an after with no `status` rendered `unknown`. The
  failed test's record carries NO fixtures: its `region` container has
  no `children`, and Allure attaches a container by `children` alone.
- THE FINDING THAT DECIDES THE PAIRING: in that corpus every result FILE
  is named by a uuid that differs from its content's `uuid`
  (`2e11c755-…-result.json` carries `"uuid": "9b22beb6-…"`) and the
  containers' `children` name the CONTENT uuids. The adapter's writer says
  why: allure-pytest's `AllureFileLogger._report_item` names every file
  with a FRESH `uuid.uuid4()`
  (`allure-python-commons/src/allure_commons/logger.py`), never the
  item's own; `model2.py` writes falsy fields away (a status-less,
  stop-less after; a container without `children`). No file-name rule
  pairs a container to its test. The result's source uuid is parsed
  (`model.Result.UUID`) and stored nowhere: `test_results` has no such
  column, and the parser's fallback `stableFileID` is `file:<name>`.
- THE ATTACHMENT LAWS: a step-scoped ref rides its step's own array and
  is collected into the result's declared refs (`attachments_json`, the
  linking state); the rows are the RESULT's (`attachments`, `UNIQUE
  (result_id, name, hash)`, no owner column); three arrival orders are
  served: the same batch, an earlier batch (`attachmentFromRegistry`:
  registry lookup by source name) and a later batch (`attRefIndex`, the
  late-link pass); the retirement pass rewrites `attachments_json` after
  a link. A same-batch attachment a result references is blob-plane (one
  copy, no registry row: `blobBases` over the parsed results' refs).
- THE RE-PARSE LAW (`commitBatch`'s registry compare): identical bytes
  are a no-op (version 0); the same bytes under another name are deduped;
  changed content lands as a new immutable version and the superseded
  rows are deleted and re-landed under fresh seqs, never double-counted.
- THE BODY DIGESTS: `compare`'s `bodyDigest` and the triage digests
  (`subject_runs.go`, `case_runs.go`, `compare_defect.go`,
  `defect_views.go`) hash the raw `steps_json` as a result's body
  identity. A fold of fixtures INTO `steps_json` would change that
  identity whenever a late container landed, and on every run for every
  test with a fixture (fixture windows differ per run).

## What Changes

- **THE ROLE** (design §2): `IsAllure2Container` names the fourth role.
  `ParseAllure2Container` reads the wire shape (uuid, children, befores,
  afters); the file keeps its raw copy and its registry row (the re-parse
  class, with result files), is never blob material, is ignored by the
  late-link pass like a context file, counts under the `allure2` format
  label with zero results, and answers `stored`, `noop` or `quarantined`.
- **THE PAIRING** (design §4): by `children` against the result's source
  uuid, which `test_results` gains (`source_uuid`, a partial index). A
  container without `children` attaches to nothing, as in the oracle. The
  unit is the attempt (the result row), never the case.
- **THE STORE** (design §5): one new table, `result_containers`, one row
  per landed container per child: the `befores` and `afters` entries
  verbatim, the container's identity (its wire uuid, else its file name)
  and its registry version. Replacement deletes by that identity; the
  read joins by source uuid; the rows ride the testrun. `steps_json`
  stays the result file's own bytes.
- **THE ORDER** (design §6): a stage group lists the result file's own
  carrier stages and the containers' fixtures together, by `start`; ties
  and untimed stages keep document order (the file's own first).
- **THE ATTACHMENTS** (design §7): a fixture's attachment refs are the
  result's refs: declared on the paired result, linked by the three
  standing arrival orders, blob-plane when same-batch, surfaced under
  their fixture alone (never folded into the Test body, never in the
  top-level `attachments[]`).
- **THE REPORT** (design §9): `bodyStages` merges the container rows into
  `setup`/`teardown`; the shared-fixture census counts them; the result's
  status, timing and body are untouched; a fixture's `statusDetails` ride
  its node, and its `error` beside them (the key the vendored viewer's
  fixture mapper reads); the memoized snapshot's stamp moves with the
  run's container rows; the conformance test compares the two groups
  against the reference and records the two differences that remain.
- **THE WAKING SURFACES** (design §10): `isDiscoveryFile` and the `-d`
  help gain `*-container.json`; `allureResultsWalk` emits containers
  verbatim under the resume journal; the two watchers change nothing (the
  fact is recorded).
- **THE DOCS** (design §12): the formats reference gains the role; the
  conformance deviation lists gain the fixture entries.

## The brief's seven asks: the answers

| The brief | The answer |
|---|---|
| 1. the file's role; the autodiscovery and the volume watcher wake on it; the pairing rule | a fourth role beside the standing three, stored raw like a result; the watchers already carry every file, the NAME-keyed surfaces gain the pattern; pairing by `children` against the source uuid (design §2, §4, §10) |
| 2. the pairing: which table; how the file's own stages and the container's combine; a container before its result or without one | `result_containers` keyed by the source uuid (a NEW migration, with the column); chronological merge with the carrier stages; the orphan waits keyed by uuid and is joined the moment its result lands; a container without `children` attaches to nothing (design §4 to §6) |
| 3. the fixtures' attachments: the test's attachments, the step the owner | the standing step-attachment law, cited: refs declared on the result, rows the result's, the node under the step that carries the ref (design §7) |
| 4. the report: the groups show the fixtures; the vendored data carries them where Allure does; a failed fixture's status | the document's `setup`/`teardown` from the merged stages; the oracle is the committed reference over the committed corpus, compared by the conformance test; the fixture's status is shown and the test's status is never derived (design §9) |
| 5. the durations | the result's `start`/`stop` stay its own; a fixture's duration is its own `stop - start`; a stop-less fixture carries none (design §9) |
| 6. retention and re-parse | the raw copy rides the raw plane as a result's does; identical bytes are a no-op by the standing law; a changed container replaces the rows of its identity (design §8) |
| 7. the acceptance and its mutants | design §11: the committed directory, the corpus parity, the three arrival orders, the duration pin, the idempotent re-send, the orphan, each with its named mutant |

## Decisions the brief was silent on (the spec lane's rulings; each with its why; design §13)

1. The pairing key is the result's source uuid, persisted: no file-name
   rule survives allure-pytest's fresh-uuid file names (design §4).
2. One migration, a column and a table: the column is the only join key
   both arrival orders share; the table is the orphan order's children
   index (design §5, §8).
3. Fixtures in their own table, never folded into `steps_json`: the
   body digests, the replacement law and the orphan order (design §5).
4. The read joins by uuid, no `result_id`: one rule serves both orders;
   the residue is bounded and rides the run (design §5, §14).
5. Replacement identity is the wire uuid, else the file name: Allure's
   reader keys a container by its uuid; the file name is all a uuid-less
   file has; a version carrying a wire uuid takes its file name's rows
   too, so no second set stands against the unique key (design §8).
6. Chronological order across both sources: the oracle's afters invert
   under file order (design §6).
7. A fixture's attachments surface under the fixture alone: the CLI's
   top-level array is the body's (design §7).
8. A fixture's `statusDetails` ride its node, and its `error` beside
   them: the vendored viewer's fixture mapper reads `error` (the oracle's
   own node shape); the test's status is never derived: the adapter
   already copied the setup's status onto the test (design §9).
9. An absent status renders `unknown`; a stop-less fixture has no
   duration: the CLI's first answer, the step-timing law's second; the
   difference is recorded (design §9).
10. A container that fails to decode quarantines whole: the result
    file's law, and the same no-op on re-send (design §2).
11. The URL importer emits containers: the third name-keyed surface, and
    a URL import lost every fixture before the ingest (design §10).
12. No backfill of `source_uuid`: not derivable from the DB; pre-change
    runs keep their stored containers unparsed (design §5).
13. The parser's fallback id is never a source uuid: `file:<name>` names
    a file, not an attempt (design §4).
14. An empty or `null` child is no key, a child named twice lands one
    row: an empty child would pair with every uuid-less result, whose
    `source_uuid` is `''` (design §4).
15. The run's container rows ride the report's freshness stamp: without
    them the memoized document and its ETag answer the pre-container
    snapshot after a late or changed container (design §9 THE STAMP).

## Not this change (the master's grouping, A16)

- The published-report importers' fixture STEPS (`emitResult`,
  `emitA3Result`): a different surface (`internal/importfmt`), returned
  to the queue with its shape (design §15).
- The vendored viewer's fixture NODE shape (the recorded
  `stage-node-shape` deviation): closing it is the conformance lane's.
- A per-attachment owner column: ownership stays positional (design §7).

## Returned to the queue (design §15)

- `add-report-import-fixtures`: the allure 2 and allure 3 report
  importers emit one container per record from the entity's
  `beforeStages`/`afterStages` (or `setup`/`teardown`), so the fixtures'
  steps ride the table this change adds with no importer logic of their
  own.
- A backfill of `source_uuid` from the raw result files, for runs whose
  raw plane is unpruned, if the owner wants pre-change runs repaired.

## The zone (the implementation's files)

`internal/ingest` (`allure2.go`, `service.go`: the parse dispatch, the
commit, the attachment pass; `helpers.go`), `internal/model`
(`model.go`: the source uuid on `Result`), `internal/db` (the migration,
`sqlc.yaml`, the generated models, `ingestplans.go`, the per-migration
pin), `internal/importfmt/results.go`, `internal/commands`
(`discovery.go`, `run.go`'s help text), `internal/reports`
(`store.go`, `synthesize.go`, `conformance_test.go`),
`internal/ingest/testdata/allure2-container/` (new),
`web/tests/composedResultDetail.spec.ts`,
`web/tests/journey/seed-journey.sh` and one journey cell,
`docs-site/docs/reference/formats.md`. `web/src` is expected to stay
untouched.

## Impact

- Specs: `ingest` (one requirement added, "Raw storage" modified),
  `storage` (one added), `testruns` (one added), `web-ui-reports` (one
  added), `cli` ("Results-dir latching" modified).
- Schema: migration `00068` (`test_results.source_uuid` with a partial
  index; `result_containers`), sqlc regenerated; its per-migration pin
  `internal/db/upgrade_00068_test.go`.
- Compatibility: results and containers ingested before the change pair
  with nothing (no backfill: ruling 12 above); every existing
  document is byte-identical (a result without containers has no rows; a stage node that carries no status reads `unknown` in the document, as its row already rendered).
- A18: the server's data moves cells on the composed detail and in the
  vendored viewer's data; `web/src` is expected empty: the cheap form,
  its pair shot by the journey cell itself (no capture script: the
  vocabulary gate's allowlist stays as it is), the before against a
  server built at `main`'s tip at the implementation's opening, the
  after at the reviewed tip (design §16).
