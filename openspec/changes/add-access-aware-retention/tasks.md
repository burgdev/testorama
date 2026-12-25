# Tasks: add-access-aware-retention

The implementer's map (A4: the spec states the behaviour and names the
pins and the mutants, design §7; the mechanics are yours). Work in your
clone on the lane's branch; logs under the lane's logs dir; never commit
(the master lands by pathspec); `dev lint` ONCE, at the end; the focused
cells through the devtool (`dev test <Focus> <pkg>` under the compile
slot); never a raw `go test`; never a full suite (the whole-package runs
are the master's quiet-window job). Every mutant is a byte-recorded
edit, run, logged red, restored byte for byte.

The zone: internal/ops (gc.go, gc_packs.go, retention.go, jobs.go, a new
access recorder), internal/server (the stamping handlers, the boot and
close wiring), internal/config (the key), internal/db (00069), the wire
and web one-liners, the docs sentence. No file outside the zone map.

## 1. The migration (design §5)

- [x] 1.1 `internal/db/migrations/00069_access_stamps.sql`: one portable
  file (SQLite AND Postgres), three `ADD COLUMN last_accessed_at BIGINT
  NOT NULL DEFAULT 0` (testruns, blobs, raw_packs), Down dropping them
  in reverse. No data rewritten; no index in the letter. Evidence: the
  up/down cycle cell on both engines (design §7.18), the default-0 pin.
  DONE: TestUpgrade00069Shape, TestUpgrade00069Postgres, TestMigrationUpDownUpCycle (access-impl-logs/finisher/green-db.log).
- [x] 1.2 The sqlc regeneration if the query surface touches the new
  columns (`dev sqlc`), keeping the raw-portable-SQL law (no ORM).
  DONE: dev sqlc reproduces models.go, no other diff (access-impl-logs/finisher/sqlc.log).

## 2. The recorder (design §2)

- [x] 2.1 The access recorder: the touched set (key = table + id; value
  = the newest read, unix seconds; the newest wins — a coalesce), the
  60 s cadence loop, the merge flush
  (`last_accessed_at = MAX(last_accessed_at, ?)`, one transaction on SQLite,
  one commit per statement on Postgres), the
  65536-entry cap dropping the oldest-stamped entry, the WARN-and-retry
  on a failed flush, the bounded close flush (at most 2 s). No write per
  read: the recording call is an in-memory operation only.
  Evidence: design §7.9 (the counting double), §7.10 (never regresses),
  §7.11 (the overflow), §7.12 (close flushes).
  DONE: TestAccessRecorder{CountingDouble, NeverRegresses, OverflowDropsOldest, FailedFlushKeepsEntries, RunLifecycle, ZeroReadStampsNothing} (access-impl-logs/finisher/green-ops.log); access-impl-logs/mutants/m8, m9, m10.
- [x] 2.2 Wire it at the server's boot (one recorder per process) and
  close (the fifth writing plane, `accessFlushWait`; the cadence loop a
  plane on the server's own lifecycle, ended by `Close`).
  Evidence: the server-ops delta's cell.
  DONE: TestAccessStampCloseFlushesIT (access-impl-logs/finisher/green-server.log); access-impl-logs/mutants/m11.

## 3. The stamping call sites (design §2.2: a closed list; anything
not in it never stamps)

- [x] 3.1 The run-scoped GET family stamps the run where the handler
  resolves it: `handleTestRunDetail`, `handleTestRunResults`,
  `handleResultsTree`, `handleTestRunFailureGroups`,
  `handleReportStatus`, `handleTestRunCompare` (both runs),
  `handleRunArtifactList`, `handleResultDocument`,
  `handleResultAttachments`, and the report viewer family
  (`handleReportViewer`, `handleResultViewer`, the bare attachment
  shell's data route, `serveAttachment`'s entries). The stamp lands
  BEFORE any cache branch: a memoized snapshot, an ETag 304 and the
  finished-run cache all stamp; a 404 or a refusal stamps nothing; a
  listing stamps nothing. Evidence: design §7.13, §7.14, §7.19.
  DONE: TestAccessStamp{RunReadSurfaces, 304AndMemoized, ListingMissDenial, HoldsTheSweep, ResultReadsThroughVirtual, RefusedResultReads}IT (access-impl-logs/finisher/green-server.log); access-impl-logs/mutants/m7, m12, m13; the last two red before the finisher's fix (access-impl-logs/finisher/red-server.log).
- [x] 3.2 The byte planes stamp the objects they serve beside the run:
  `serveAttachmentRow`, `handleRunArtifactBody`, the /files plane's
  `serveFileBytes` and `handleCommentAttachment` — the blob row by
  (org, hash) for a blob-keyed ref, the pack row by the ref's key for a
  packed member (the ref read off the row the handler already resolved).
  Evidence: design §7.7 (the propagation cell), §7.8.
  DONE: TestAccessStampBytePlanesIT, TestAccessStampPackedMemberIT (access-impl-logs/finisher/green-server.log); access-impl-logs/mutants/m20, m21.
- [x] 3.3 Pin the exclusions: the sweep's probes, the rebuild, the jobs,
  the health checks, the export/import planes and the computed path
  (the synthesis's reads) never stamp. Evidence: design §7.15 (the
  mutant: a maintenance read stamping reds).
  DONE: TestAccessGraceMaintenanceReadsNeverStamp (access-impl-logs/finisher/green-ops.log); access-impl-logs/mutants/m14.

## 4. The grace (design §3)

- [x] 4.1 `Ladder.AccessGraceDays` (json `access_grace_days`), default
  14 (`DefaultLadder`), 0 legal; `Ladder.Validate` gains the
  non-negative check only (no monotonic nesting);
  `Ladder.ShortenOnly` gains the key (a project may shorten or disable,
  never lengthen; violations clamp with the loud warning).
  DONE: TestAccessGraceLadderLaw, TestAccessGraceShortenOnly (access-impl-logs/finisher/green-ops.log).
- [x] 4.2 The resolution: retention.yaml's `access_grace_days`
  (non-negative validation at load, the file named), the env
  `TESTORAMA_RETENTION_ACCESS_GRACE_DAYS` (0 legal; negative or
  non-integer refused loudly), the per-project
  `projects/<id>.yaml` retention override. Evidence: the config delta's
  cell; design §7.3.
  DONE: TestAccessGrace{EnvKnob, Resolution, ProjectOverride} (access-impl-logs/finisher/green-ops.log), TestAccessGraceKeyLoads, TestAccessGraceNegativeRefused (access-impl-logs/finisher/green-config.log); access-impl-logs/mutants/m23.
- [x] 4.3 The TTL branches: `purgeAttachments`, `purgeRaw` (the raw
  tombstone AND the file-object delete), `purgeResultRows`,
  `purgeTestRunRows` gain "the run's effective access is older than the
  grace" — the effective access = MAX(the run's stamp, the blob rows its
  live refs name, its pack rows), resolved once per sweep over the
  candidate set (the shape is yours). `ttlRunWhere` and `guardSweep`
  stay exact mirrors (the confirm token binds the access-aware set).
  Evidence: design §7.1, §7.2, §7.5; the projection mirror.
  DONE: TestAccessGrace{NeverReadRunDiesAtTTL, RunReadYesterdayStands, OffIsTheAgeOnlyLadder, SharedBlobReadHoldsEveryReferringTier, LateReadKeepsTheSurvivingRunsObjects} (access-impl-logs/finisher/green-ops.log); access-impl-logs/mutants/m1, m2, m3, m4, m6, m24.
- [x] 4.4 The object sweeps: `sweepPacks`' unheld-pack delete gains the
  pack's own stamp past the run's project grace; `sweepBlobs`'
  unreferenced-blob delete gains the blob's own stamp past the org
  grace. The orphan tiers unchanged. Evidence: design §7.6, §7.16.
  DONE: TestAccessGracePackSweepHoldsRecentlyReadUnheldPack, TestAccessGraceBlobSweepHoldsRecentlyReadUnreferencedBlob, TestP11HoldsRetainThePack; access-impl-logs/mutants/m5, m17, m22.
- [x] 4.5 The quota walk and the delete-intent lane untouched: no
  access read in either. Evidence: design §7.17 (the mutant: the quota
  consulting the stamp reds).
  DONE: TestAccessGraceQuotaWalkStaysAccessBlind (access-impl-logs/mutants/m16), TestAccessGraceDeleteIntentIsNotCountedHeld (red before the fix, access-impl-logs/finisher/red-ops.log).

## 5. The dry run and the summary (design §4)

- [x] 5.1 `GCSummary` gains `access_grace_days` and the held-back keys
  (`access_held_attachments`/`_attachment_bytes`,
  `access_held_raw_results`/`_raw_bytes`, `access_held_results`/
  `_result_bytes`, `access_held_testruns`/`_testrun_bytes`,
  `access_held_packs`/`_pack_bytes`, `access_held_blobs`/
  `_blob_bytes`), the bytes per design R10 (the DB's own figures; the
  distinct join within a tier) and R11 (the per-tier overlap). The dry
  run reports all without writing (the same code path). The keys ride
  the job.finished payload unchanged in shape. Evidence: design §7.16.
  DONE: TestAccessGraceDryRunReportsTheHeldSetAndWritesNothing, TestAccessGraceHeldReport(+Postgres), TestAccessGraceHeldRawBytesOfAPackedMember, TestAccessGraceHeldBytesCountASharedBlobOnce; access-impl-logs/mutants/m15, m18, m19; access-impl-logs/finisher/red-ops.log.
- [x] 5.2 The sweep's log line for a held run names the run's effective
  access time (the operator's why).
  DONE: TestAccessGraceHeldReport reads the held run's line (run=L1 effective_access=…), on SQLite and Postgres.

## 6. The wire and the web (design §4)

- [x] 6.1 The usage envelope: `ops.Ladder`'s new field serializes
  snake_case (the wire contract law); api/openapi-v1.json's usage schema
  gains `access_grace_days` — snake_case per the wire law (the schema's
  standing rung entries document the Go field names, a known staleness;
  their repair is its own micro-change, never this lane's); the TUI's
  usage struct gains the field.
  DONE: just openapi reproduces api/openapi-v1.json; docs-site/static/openapi-specs/2026-11-09.json is identical to it; TestAPIVersionFixtureGate green, no golden moved (access-impl-logs/finisher/apiversion.log); internal/tui whole package green.
- [x] 6.2 web/src/api/usage.ts: `UsageRetention` gains
  `access_grace_days: number`; web/src/views/StorageView.vue: the
  `ladderKeys` list gains the one line ("access grace"; 0 renders as the
  off value). NO other web surface. Name the web surfaces in the
  handoff for the landing's law gates (token lint, the LAW specs). The
  UI review's evidence pair: the storage page before and after (A18: one
  line moves).
  DONE: storageView.spec.ts with the three law specs (144 passed, 2 skipped), vue-tsc, eslint, token-lint (access-impl-logs/finisher/vitest.log); access-impl-logs/mutants/m25; pair under _work/shots/add-access-aware-retention/. Web surfaces: web/src/api/usage.ts, web/src/views/StorageView.vue, web/tests/storageView.spec.ts.

## 7. The docs (design §2.3)

- [x] 7.1 docs-site's self-hosting storage page: the access grace (what
  it holds, the default, 0 off — a row in the Retention table: "Access
  grace (a hold, not a tier) | 14 d (`0` = off) |
  `…_ACCESS_GRACE_DAYS`", the table's other rows' shape) and the
  ONE-sentence cache warning (no
  shared cache or CDN in front that strips `private` or holds a data
  file longer than the access grace). Docs ship with the change.
  DONE: the table row, the paragraph and the cache sentence in database-storage.md; docs build cold "ok": true (access-impl-logs/finisher/docs-build.log).

## 8. The gates (the lane's own; the heavy ones are the master's)

- [x] 8.1 The focused cells of design §7 (internal/ops, internal/server,
  internal/db) through the devtool, each mutant logged red and restored.
  DONE: internal/ops whole: all green but two jobs tests that fail the same on the base (access-impl-logs/finisher/whole-ops-final.log, base-ab-jobs.log); internal/server whole, in name-range pieces: all green but TestQueryGuards, which times out on the base too (access-impl-logs/finisher/server-chunk*.log, base-ab-queryguards.log); mutants m1-m25 under access-impl-logs/mutants/.
- [x] 8.2 `openspec validate add-access-aware-retention --strict` green;
  the assembler (`build-deltas.py --check --root <clone>`) rc 0, zero
  lost words.
  DONE: openspec validate --all --strict green; build-deltas.py --check rc 0 against 3dab6731 and 65ddf2fe (access-impl-logs/finisher/openspec-validate.log, assembler-*.log).
- [x] 8.3 `bash scripts/check-vocabulary.sh` clean (and the grep over
  the change's own files: nothing outside the vocabulary); `dev typos`
  at the recorded count.
  DONE: check-vocabulary OK; typos at the recorded count 2 (access-impl-logs/finisher/vocab.log, typos.log).
- [x] 8.4 `dev lint` ONCE, at the very end.
  DONE: run once: 6 findings, all this change's (access-impl-logs/finisher/dev-lint.log); fixed and run again: 0 issues (access-impl-logs/finisher/dev-lint-2.log).

## 9. The fix round (the code review of fd9d10f5; logs under access-impl-logs/fixround/)

- [x] 9.1 F1: the quota sweep over a held run no longer panics.
  DONE: TestAccessGraceQuotaSweepOverAHeldRun (red-quota.log, green-pins.log).
- [x] 9.2 F2: a Postgres flush commits per statement and kills no ingest.
  DONE: TestAccessRecorderFlushSparesTheIngestPostgres (red-rest.log, green-pins.log).
- [x] 9.3 F3: a run the delete spared keeps no purge tombstone.
  DONE: TestAccessGraceSparedRunKeepsNoTombstonePostgres (red-rest.log, green-pins.log).
- [x] 9.4 F4: a delete-intent run's raw results do not count as held.
  DONE: TestAccessGraceDeleteIntentRawIsNotCountedHeld (red-rest.log, green-pins.log).
- [x] 9.5 F5, F6: the vocabulary gate is green; the effective-access subquery has its alias (run on Postgres 17 only).
  DONE: g-vocab.log, g-ops-families.log.
- [x] 9.6 F7: the three surviving mutants red; the payload and wedged-close pins red under their own mutants.
  DONE: mut-{packarm,artarm,guard,payload,wedge}.log, mutants.sha256.log.
- [x] 9.7 D1 (ruled): the stamp alone holds; 0 holds nothing.
  DONE: TestAccessGraceNeverReadDiesAtATTLUnderTheGrace (red-rest.log, green-pins.log).
- [x] 9.8 D1's leftovers: the held run's logged effective access reads stamps only, and the sentences that still said "a never-read object counts from its write" say what the ruling says.
  DONE: TestAccessGraceHeldLineNamesTheReadNotAWrite (red-effline.log, green-effline.log).
