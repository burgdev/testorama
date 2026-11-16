# fix-importfmt-two: the two import-parser bugs from the owner's avantgarde reports

## Why

The owner's avantgarde-generated reports surfaced two candidate defects in
the import parsers (the claude verification's findings, reproduced and
root-caused on this lane):

- **Bug 1 — the retries clone multiplication (CONFIRMED, fixed).** The
  generated-report parser (`allure3`) emitted one result per
  `data/test-results/*.json` PLUS every entry in each record's `retries`
  block. The owner's generator writes CLONED retry entries — the parent
  attempt copied verbatim under fresh ids (same `historyId`, same
  `start`/`stop`, same status) — so each clone imported as its own result:
  758 tests became ~4,700 results (~6.2×) with 368 case_ids. Red test
  proved it on the pre-fix tree: a 3-record fixture with 5 injected clones
  imported 8 results.
- **Bug 2 — the multi-batch property loss (NOT REPRODUCIBLE on this tree;
  pinned instead).** The report claimed a 600-result directory importing
  as 3 sink batches loses `environment.properties` entirely (only
  synthetic executor props remaining), with the walker's file order
  putting the env file in a later batch. Exhaustive probes on this tree
  found the named seam ("the file-props write only fires at mint/first
  batch") DOES NOT EXIST: the ingest commit collects file-derived props
  from EVERY batch and upserts them idempotently (DO UPDATE) — and seven
  driven lanes all land later-batch env props (see proposal §Evidence).
  The regression the report asked for is now PINNED as a test so a future
  seam change fails loudly instead of silently.

## What changes

1. **Cloned-retries skip at the retries expansion**
   (`internal/importfmt/allure3.go`, `collectA3Records`): a `retries[]`
   entry whose `historyId` AND `start` AND `stop` all equal its parent
   record's is a clone of the parent attempt — skipped before the
   by-id fetch/block-conversion. A REAL retry re-ran the test: its start
   differs, and it still lands (own file or retries-block conversion),
   retry chain intact (shared `historyId`). The clone read requires a
   non-zero shared start: two records with absent timing (0/0) share
   nothing — dropping a possible real retry is worse than counting a dup.
2. **Multi-batch file-properties regression pin**
   (`internal/importfmt/e2e_ingest_test.go`): a 600-result raw dir (3
   sink batches, env file in the LAST batch) and a 600-record generated
   report (widgets-derived env always rides the FINAL batch) both import
   through the real streaming sink → ingest path (late-binding run, live
   batches, explicit finish) and their runs MUST carry the file-source
   environment properties. Pins the per-batch props law end to end at the
   importfmt→ingest seam.
3. **Spec deltas**: the allure3 retries contract gains the clone scenario
   (`import-formats`); the file-properties-from-every-batch law is ADDED
   to the `ingest` spec (it landed in code with commit 3d60ba9 but was
   never specced).

## Evidence (bug 2 probes, all green on this tree)

Every reachable ingest lane was driven with the owner's shape (600 hex-id
results + `environment.properties` in a later batch; assertions on
`testrun_properties` rows, source=file):

1. importfmt `StreamURL` sink → `IngestBatch` per batch (raw results, 3
   batches, env in batch 3) — props land.
2. `ingest.Service` multi-batch with wrapper executor on every batch +
   implicit finish at the last — props land.
3. HTTP project upload lane via the real CLI URL stream (`testorama
   upload <url>`, 3 batches, X-Testrun-Executor riding) — props land.
4. HTTP chunked `--results-dir` lane via the real CLI (`--chunk-files
   200`, 4 chunks) — props land.
5. Server remote-import lane at the IT level (listing source, 601 files,
   3 batches) — props land.
6. Offline boot lane (`internal/offline`, ref-resolved batches) — props
   land.
7. Generated-report walker (`allure3-report`, 600 records; env widget in
   the final batch) — props land.

Plus the existing pins that already encode the law:
`TestBatchExecutorAttachesMidRun`, `TestWrapperExecutorBeatsEarlierFileProps`,
`TestIngestFilePropsReuploadUpdates`, `TestStaticReportEnvironmentExecutorLandInRun`.

Conclusion: the symptom the verification saw must come from an older
deployed binary or a different condition; the named fix ("file properties
land from EVERY batch, idempotent upsert") is already this tree's
behavior, and no ingest code was changed (the ingest seam is a sibling
lane's zone — no diff without a reproducible defect).

## Impact

- Files: `internal/importfmt/allure3.go` (fix),
  `internal/importfmt/allure3_test.go` (red test),
  `internal/importfmt/e2e_ingest_test.go` (regression pin),
  `openspec/changes/fix-importfmt-two/**` (this change).
- No ingest/service changes; no wire changes; no config changes.
- Risk: low — the clone skip is additive at one expansion site; the
  timing guard keeps zero-timing records from being misread as clones.
