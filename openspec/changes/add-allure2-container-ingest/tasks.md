# Tasks: add-allure2-container-ingest

The implementer's map (A4: the spec states the behaviour and names the
pins and the mutants, design §11; the mechanics are yours). Work in your
clone on the lane's branch; logs under the lane's logs dir; never commit
(the master lands by pathspec); `dev lint` ONCE, at the end; the focused
cells through the devtool (`dev test <Focus> <pkg>` under the compile
slot); never a raw `go test`; never a full suite (the whole-package runs
are the master's quiet-window job). Every mutant is a byte-recorded
edit, run, logged red, restored byte for byte. The pins are design §11's
P1 to P18; a pin lands with the task that owns its code, never later.

## 1. The committed directory and the corpus (design §11)

- [x] 1.1 `internal/ingest/testdata/allure2-container/`: the seven files
  of design §11 (the result, the container with one before and one after
  each carrying a step and an attachment, the two attachment files, the
  three decoys: the child's file name, the container's own uuid, the
  container's FILE-NAME uuid), in allure-pytest's key order (`allure_commons.model2`'s
  `ExecutableItem` then `TestResult`/`TestResultContainer`; falsy fields
  absent), every file named by a uuid that differs from its content's.
  A short `PROVENANCE.md` beside them: handcrafted in the adapter's
  shape, the genuine corpus it was checked against
  (`internal/reports/testdata/conformance/allure-pytest`), and why the
  file names and the content uuids differ (`AllureFileLogger._report_item`).
  Evidence: the directory listing; the shape check cell (the four
  result files and the container
  decode through `ParseAllure2Result`/`ParseAllure2Container`
  with the uuids and children the design names).
  Evidence (the lane): 03-ingest-p1-p4-p9.log (TestContainerDirectoryShape green); the directory listing in the handoff.
- [x] 1.2 The corpus stays the parity sample: no file under
  `internal/reports/testdata/conformance/` changes (P13 reads it).
  Evidence (the lane): no file under internal/reports/testdata/conformance changed (git status); P13 reads it: 06-reports-p10-p13.log.
## 2. The migration and the models (design §5, §12)

- [x] 2.1 `internal/db/migrations/00068_result_containers.sql` (the next
  free number at the implementation's opening, after the batch packs'
  `00067`): ONE portable file: `ALTER TABLE
  test_results ADD COLUMN source_uuid TEXT NOT NULL DEFAULT ''`, the
  partial index `ix_results_source_uuid ON test_results(testrun_id,
  source_uuid) WHERE source_uuid <> ''`, the table `result_containers`
  with the columns, keys and index of design §5, `ON DELETE CASCADE`
  from `testruns`; the Down drops all three. The file's comment carries
  the why (the finding: file names carry a fresh uuid; the table is the
  orphan order's children index; the body digests keep `steps_json` the
  file's own). Append the file to `sqlc.yaml`'s schema list; `dev sqlc`
  regenerates the models. Evidence: the per-migration pin
  `internal/db/upgrade_00068_test.go` (SQLite + Postgres/Docker legs, the
  landed tree's `upgrade_000NN_test.go` family's shape), `migrations_complete_test`,
  `TestSqlcSchemaListIsTheSQLiteView`, `TestSqlcGeneratedIsCurrent`
  (P16); the logs.
  Evidence (the lane): 02-db-00068-pin.log (TestUpgrade00068Shape and TestUpgrade00068Postgres on Docker, TestSqlcSchemaListIsTheSQLiteView, TestSqlcGeneratedIsCurrent, TestMigrationsComplete, TestMigrationUpDownUpCycle); 01-sqlc.log; the EXPLAIN pin 07-explain-pins.log; M23 red.
- [x] 2.2 `internal/model`: `Result` carries the file's own `uuid` as
  the source uuid, distinct from the parser's fallback id (`file:<name>`
  is never a source uuid); the ingest INSERT of `commitBatch` names
  `source_uuid`; JUnit and uuid-less files write `''`. Evidence: a
  result with a uuid and one without, read back (P1's column leg).
  Evidence (the lane): P1's column leg (03-ingest-p1-p4-p9.log): source_uuid on the four result rows; a uuid-less file writes '' (P2's empty-child leg).
## 3. The ingest: the role (design §2)

- [x] 3.1 `IsAllure2Container` beside the standing three; `parseFile`
  gains the arm and `ParseAllure2Container` (uuid, children, befores,
  afters verbatim; a decode failure is an error); `parsedFile` carries
  the container; `attachmentClassFile` answers false for a container;
  `formatOf` answers `allure2`; the staging loop's general raw arm takes
  it (raw copy, registry row); the quarantine path is the result file's.
  Evidence: P1, P7, P8 (`internal/ingest`); M1, M11, M12 red.
  Evidence (the lane): P1, P7, P8 green (03, 04, 04b logs); M1, M11, M12 red (mutants/M1.log, M11.log, M12.log).
- [x] 3.2 `storeAttachments`' pass 2 skips a container as it skips a
  context file (`IsAllure2Context`'s arm): no ref index is built for a
  container-only batch. Evidence: the second scenario of "A fixture's
  attachment refs are the result's refs" (design §11's P10's negative
  leg; a counting or spy seam of the implementer's choice).
  Evidence (the lane): P8's foreign-run leg and P6's retirement leg: a container-only batch builds no ref index (the run's attachments_json stays []); the spy is the cache's own state (attRefs.byRun).
## 4. The ingest: the pairing, the store and the arrival orders (design §4, §5, §8)

- [x] 4.1 The container's landing inside `commitBatch`'s transaction,
  on the serialized writer: for a new version, the rows of its identity
  (`container_uuid`, else `filename`, and with a wire uuid its file name's rows too) are deleted and one row per child
  is inserted (`befores_json`, `afters_json` through `db.CompressContent`);
  an empty child string lands no row (a `null` decodes as the empty child:
  design §4), a child named twice lands one row; a no-op version writes nothing; a quarantined replacement writes
  nothing. The children-to-rows probe: ONE chunked statement per batch
  over the children (`source_uuid IN (...)`), its WHERE stating
  `source_uuid <> ''` beside the IN list (design §5: SQLite serves the
  partial index only to a query that implies its WHERE), served by
  `ix_results_source_uuid` (the `ingestplans.go` EXPLAIN pin), its
  bound under `attResolveChunk`. Evidence: P1, P4, P5, P7, P9 (M6, M7,
  M13, M26 red); the EXPLAIN log.
  Evidence (the lane): P1, P4, P5, P7, P9 green; M6, M7, M13, M26 red (mutants/*.log); the EXPLAIN log 07-explain-pins.log.
- [x] 4.2 The result-first order: the container's batch resolves its
  children to result rows (filename and id) and declares the fixture
  refs on them (`attachments_json`, the standing chunk rewrite) and adds
  them to the run's cached ref index; the attachment pass links
  same-batch and registry bytes (task 5.1). The container-first order:
  the result's batch reads, before its transaction, the rows naming its
  results' source uuids (one chunked statement, never per result) and
  declares their refs at insert; `blobBases` gains those refs.
  Evidence: P3's three legs (M4, M5 red); the statement counts of P9.
  Evidence (the lane): P3's three legs green (04d-ingest-p3-memo.log); M4, M5 red; P9's statement count (3 statements for 1007 children).
- [x] 4.3 The corpus's own shape as a cell: a container without
  `children` (`3f104501-…-container.json`'s shape) lands `stored` with
  zero rows (P8); a container naming a result of ANOTHER testrun pairs
  with nothing (the probe is testrun-scoped).
  Evidence (the lane): P8 green: the children-less shape lands stored with zero rows; a container naming another testrun's result pairs with nothing in that run.
## 5. The ingest: the attachments (design §7)

- [x] 5.1 `collectStepAttachments` walks each fixture entry's tree (the
  same bound, the same (name, source) dedupe); the fixture refs join the
  paired result's declared refs after its own; the attachment pass links
  them by the three orders (same batch; `attachmentFromRegistry`; the
  late-link pass through the declared refs); a same-batch attachment
  referenced only by a fixture joins `blobBases` (no raw copy, no
  registry row). Evidence: P6's three legs and the blob-plane leg (M9,
  M10 red); the `attachments` rows read back by (result, name).
  Evidence (the lane): P6's three legs and the blob-plane leg green (04b-ingest-p3-p6.log); M9, M10 red.
- [x] 5.2 The retirement law untouched: a linked fixture ref is retired
  from `attachments_json` by the standing pass (`retireLinkedAttachmentRefs`)
  and the run's index is pruned; a re-send stays a no-op. Evidence: the
  idempotent re-send's row counts (P4).
  Evidence (the lane): P4's unchanged rows (04c-ingest-p2-p4.log) and P6's retirement leg (attachments_json [] after the links).
## 6. The URL importer and the CLI discovery (design §10)

- [x] 6.1 `allureResultsWalk` (`internal/importfmt/results.go`): a
  container takes the context arm (verbatim `em.Add` under the resume
  journal's `em.Skip`; never the attachment gate; not `Ignored`).
  Evidence: P14 (M21 red) in `internal/importfmt`.
  Evidence (the lane): 08-importfmt-p14.log (P14 green); M21 red.
- [x] 6.2 `isDiscoveryFile` (`internal/commands/discovery.go`) matches
  `*-container.json`; the `-d` help of `testo run` (`run.go`) names the
  three patterns. Evidence: P15 (M22 red) in `internal/commands`; the
  `cli` delta's new scenario holds on a fresh directory.
  Evidence (the lane): 09-commands-p15.log (P15 green, the container-only directory latches); M22 red.
## 7. The report (design §9)

- [x] 7.1 `internal/reports/store.go`: the results query loads
  `source_uuid`; the snapshot loads the run's `result_containers` rows
  in one query, grouped by `child_uuid`; and the run's
  `result_containers` count and newest `created_at` join `etagFor`'s
  inputs beside `attStamp`'s (design §9 THE STAMP). Evidence: the
  store's cells; no second query per result (a counting seam of the
  implementer's choice); P3's memoized leg (one Synthesizer,
  `SnapshotFor` before the late container's batch and after it answers
  the new fixtures) and P5's document leg through the same memoized
  path; M25 red.
  Evidence (the lane): P3's memoized leg (one Synthesizer, SnapshotFor before and after a late container whose fixtures link no attachment answers the new fixtures): 04d-ingest-p3-memo.log; M25 red.
- [x] 7.2 `synthesize.go`: `bodyStages` merges the paired rows into
  `setup`/`teardown` by design §6 (by `start`; ties and untimed in
  document order, the file's own first) through `convStageList`;
  `buildSharedStageIndex` counts the container entries; the node carries
  `statusDetails` when the entry has them, and the same message and trace
  as `error` `{message, trace}` beside them; an absent status renders
  `unknown`; the top-level `attachments[]` and the body fold skip every
  attachment whose name a paired fixture declares. Evidence: P10, P11,
  P12, P13 (M14 to M20 red; M20 on the two-result cell design §11 names,
  never on the corpus) in `internal/reports`.
  Evidence (the lane): 06-reports-p10-p13.log (P10, P11, P12, P13 green); M14 to M20 red; 06b-reports-p11-cure.log (P11 under the registry order).
- [x] 7.3 `conformance_test.go`: `assertResultDetailConformance` compares
  `setup` and `teardown` with the reference's (names, statuses, order;
  durations where the reference carries them); `conformanceLacking`
  gains the stop-less fixture's absent duration (the `stage-node-shape`
  entry stands). Evidence: `TestConformanceAgainstReferenceReport`
  green with the new comparison; M19 red (the `region` fixture on the
  failed test) when `children` is ignored.
  Evidence (the lane): 05-reports-conformance.log (TestConformanceAgainstReferenceReport green with the stage comparison); M19 red.
## 8. The web cells and the evidence pair (design §11 P17, P18; §16)

- [x] 8.1 The mount cell in `web/tests/composedResultDetail.spec.ts`: a
  document with the fixtures of P10 and a failed before (with
  `statusDetails`) renders Set up's fixture row with its status, its
  step and its attachment child; Tear down likewise; the failed before
  opens Set up by the first-failure rule; an `unknown` fixture renders
  its status; the Attachments tab lists the fixture attachments with the
  origin `setup`/`teardown`. Evidence: P17 (M24 red: the groups empty
  when the doc's groups are not read).
  Evidence (the lane): 10-web-p17-mount.log (the P17 cell green); 72-web-composed-spec.log (the whole spec file, 74 green); M24 red.
- [x] 8.2 The journey cell (a new `web/tests/journey/containers.e2e.ts`
  or the report journey's new cell): `seed-journey.sh` gains
  `journey-container#1` (idempotent by ref; the committed directory's
  seven files posted as multipart parts; the explicit finish); the cell
  opens the report, selects `test_container_fixtures`, asserts both
  groups' rows in the composed detail (`composed-setup`,
  `composed-teardown`), reads the vendored mount's
  `data/test-results/<id>.json` (both groups present, `attachments[]`
  without the fixture attachments) and the decoys' empty groups.
  Evidence: P18 (M1 again, end to end); the journey log.
  Evidence (the lane): pair/after-playwright.log (the cell green) and pair/before-playwright.log (red at the base, after its shots).
- [x] 8.3 THE EVIDENCE PAIR (design §16): THE CELL TAKES ITS OWN SHOTS (no
  capture script: the vocabulary gate's allowlist stays as it is; the
  runner's `page` and `test.info().outputPath`): the cell shoots the
  composed detail and the awesome mount of the same test, light and
  dark, BEFORE it asserts; the recipe runs twice, the before against a
  server built at the base (`main`'s tip at the implementation's
  opening: the commit the master clones the lane at) and the after
  against a server built at the tip; each side's log names its commit
  and every shot's sha256; the empty diff under `web/src` recorded in
  the handoff (a non-empty diff owes the full UI form). The web gates at
  the landing are the master's; the lane runs the mount cell once and
  its journey cell once per side of the pair.
  Evidence (the lane): pair/before.log and pair/after.log (each naming its commit, its binary's sha256 and every shot's sha256); _work/shots/add-allure2-container-ingest/{before,after}/manifest.json; git diff --stat -- web/src empty.
## 9. The docs (design §12)

- [x] 9.1 `docs-site/docs/reference/formats.md`: the "Allure2 directory
  context files" table gains `*-container.json` (parsed: a test's
  set-up and tear-down; stored raw with its registry row); the `uuid`
  row says the uuid pairs a test's containers by `children`; the intro
  sentence ("Everything else in an upload … is stored raw as an
  attachment") keeps its truth. Evidence: the rendered page (the docs
  build is the master's; the lane runs the MDX pin of the page if one
  exists).
  Evidence (the lane): 60-docs-build.log (cold, once: SUCCESS, check-explorer-assets OK) and 61-docs-build-json.log ("ok": true); the tree clean after.
- [x] 9.2 Nothing to emit: the OpenAPI already types `setup` and
  `teardown` as arrays of objects (`internal/server/openapi.go`); the
  lane touches no `internal/server` file.
  Evidence (the lane): no internal/server file touched (git status).
## 10. The handoff

- [x] 10.1 The handoff report (the lane-worker skill): per task, what
  landed with evidence (test tails, the mutants' red logs, the
  statement counts); the files-touched list COMPLETE; zone conflicts
  flagged; pre-existing failings attributed with proof; what the spec
  was silent on and the decision; THE EVIDENCE PAIR's logs; the web
  surfaces named for the master's landing gates (`token-lint.sh`,
  `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); `git diff --stat` of `web/src` (expected
  empty).
  Evidence (the lane): container-impl-logs/HANDOFF.md (written at the
  implementation's tip; left unticked there, ticked at the fix round); the
  fix round's record extends it: container-impl-logs/fix2/HANDOFF-fix2.md.

## 11. The fix round

- [x] 11.1 The code review's and the UI review's findings, answered in
  one round by the same implementer (A7, A10); every mutant re-run that
  the findings touch; the handoff's record extended.
  Evidence (the lane, the fix round): the code review
  APPROVED-WITH-FOLDS, the UI read APPROVED. D1: the pin
  `TestP6ContainerLaterIntoTheCachedRefIndex` (design §11's P6b) is
  green alone and red under M27, the fold neutered. D2:
  `mergeStageGroup` sorts the timed subsequence and leaves every untimed
  entry at its own document position (the reviewer's exact text); P11
  red under M16 re-anchored to the new comparator. F1: a missing
  duration is tolerated only where the reference's own is 0 (the
  conformance test reds when every fixture's duration is dropped; the
  tip's line stayed green under the same mutant). F2: the roles-overlap
  assertion made live (red under a widened `IsAllure2Container`). F3,
  F4: the SQL `''` in two comments, by grep. M1 to M27 red on the new
  state; the zone's whole packages green on both dialects; the journey
  cell green by hand, its before/after pair pixel-identical but for the
  status dot's pulse and the vendored report's generation clock
  (container-impl-logs/fix2/: folds/, mutants/, cells/, whole/,
  HANDOFF-fix2.md).
