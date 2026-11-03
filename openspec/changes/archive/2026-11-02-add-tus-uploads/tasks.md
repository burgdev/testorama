## 1. Server

- [x] 1.1 tusd embed: handler mount (scoped path), filestore+filelocker staging
      dir, CompleteUploads consumer → hash → PutIfAbsent → attachments row →
      pipeline; expiration/cleanup job on the registry; auth scope + pre-create
      validation (testrun exists, not closed)
      — landed on the server slice: embedded tusd v2.10 (NewUnroutedHandler
      behind per-method mux patterns, internal/server/tus.go), staging at
      {storage_root}/tus-staging, consumer mirrors the batch lane's blob+
      ledger+event transaction, sweep registered via the jobs registry's
      EnsureJob lane (ops/jobs.go untouched — parallel slice owns it), whole
      mount scoped testruns:write with binding stamped into Upload-Metadata
      and re-checked on HEAD/PATCH/DELETE.
- [x] 1.2 Middleware ResponseWriter wrappers: Unwrap() audit + fix (tusd v2
      ResponseController); e2e tus round-trip incl. mid-upload kill + resume;
      checksum-mismatch rejection; expiration sweep test
      — full audit: exactly two ResponseWriter wrappers exist in the server
      chain (shapingWriter versioning.go, locationWriter tus.go); both carry
      Unwrap() and the chain is pinned by TestTusUnwrapChainPenetration.
      E2E: TestTusRoundTrip, TestTusResumeAfterKill, TestTusChecksumMismatch
      Rejected, TestTusBatchLaneParity, TestTusScopedKeyEnforcement,
      TestTusDiscoveryAndLocationShape, TestTusTraversalShapedIdsRejected,
      TestTusBindingIsolation + unit: TestTusSweepStaged.
- [x] 1.4 Review-fix round (server slice): loss-path on promote failure →
      rejection event + staged file kept for TTL sweep (was: silent delete,
      no event); bounded completion worker pool (TESTORAMA_TUS_WORKERS,
      default 4 — tusd's unbuffered notify serializes 204s behind one
      multi-GB hash otherwise); mime parity with the batch lane
      (effectiveMime magic sniff over a bounded head); checksum metadata
      hex-normalized at creation (raw digest bytes are not UTF-8 and the
      .info JSON round trip mangles them — checksums could not verify
      across a server restart; found by the new restart-resume test)
      — tests: TestTusPromoteFailureKeepsStagedAndEmits,
      TestTusConsumePoolParallelism, TestTusConcurrentCompletionsSmoke,
      TestTusMimeParityWithBatchLane, TestTusEffectiveMimeMirror,
      TestTusChecksumNormalization, TestTusResumeAcrossServerRestart.
- [x] 1.3 Client: tusgo dep; testo upload/watch threshold routing (>10MB → tus);
      ci-upload.sh stays batch-only (documented — curl has no tus; tusgo binary
      covers the big-file case)
— landed on the client slice: github.com/bdragon300/tusgo v0.3.0 (the
tus/tus-go-client
repo's declared module path) drives the lane. Routing: --tus-threshold
(default 10MB, env TESTORAMA_TUS_THRESHOLD, 0 = never) on upload/watch/run;
files strictly above it upload one-by-one via tus AFTER the small batch
(results land before big attachments — the tus completion consumer links
only to ingested results; watch defers a big file whose referencing result
hasn't landed). Metadata: trproject/trtestrun are server-injected;
filename/mime client-set; sha256 = RAW digest bytes streamed once (server
normalizes + verifies end-to-end); resultfile stamped when exactly one
result JSON declares the file (client-side scan mirroring the batch lane's
source-name association). Resume: per-attempt Sync + SectionReader (never
re-send confirmed bytes) and the offline journal stores each upload's
Location AT CREATION — SIGKILL + re-run resumes at the server offset
(located entries; swept uploads fall back to fresh create). Progress:
--format json emits tus/tus.done events (offset/total/resumed/sha256,
via:tus; batch events tagged via:batch), text mode per-file lines + TTY
progress. upload-lane shape: testrun resolved idempotently, small batch
to the testrun-SCOPED path (no implicit finish), explicit finish last,
final JSON line still a batchResult (post-finish view). ci-upload.sh
batch-only, documented in tus-uploads.md (client section + cli.md).
Tests: unit (threshold parse, result-ref scan, journal located entries,
partition, zip executor merge, mime) + e2e (routing across
upload/watch/run, threshold=0 forces batch, SIGKILL resume with offset
+ staging-byte + proxy byte-count evidence).
- [x] 1.5 Client review-fix round: (1) FLAGSHIP — heartbeat starvation
during long tus transfers: both agent lanes are single-goroutine, so
a >heartbeat-timeout transfer let the server's staleness finisher
auto-finish the testrun mid-flight; every long transfer now runs
under a side heartbeater (whileHeartbeat in tus.go; watch/run reuse
--heartbeat, upload beats per TESTORAMA_TUS_HEARTBEAT, default 60s),
joined before return so beats never outlive the transfer. (2) Hang:
per-request transport deadlines (dial/TLS 30s, response headers 120s,
per-lane transport shared across files) — a stalled peer fails into
the retry budget instead of hanging; stale "reuses the lane client's
transport" comment fixed. (3) Mem: publishTUS's small batch streams
(zipSelectedStream io.Pipe → chunked body; retries re-zip per attempt;
finish() unblocks an unconsumed writer). (4) Race (big↔big promotion
order): ACCEPTED with reasoning in tus.go's ORDERING note — the tus
consumer never ingests result rows, so a >threshold result JSON is
dropped as unlinked whatever the order and client-side polling has
nothing to wait for; server-side net tracked as follow-up 3.4.
(5) Flags: upload --retries now governs the tus attempt budget
(watch/run keep 9); --timeout deliberately does NOT bound transfers
(per-request deadlines do); tusFail now surfaces *apiError for known
statuses so exit codes match the batch lane (1 API failure / 2
unreachable). (6) parseTusThreshold errors on int64 overflow (used to
wrap negative → tus silently disabled forever). (7) Journal: removeTUS
drops EVERY located entry for the file; sweep paths drop the dead
entry by exact location (dropLocated) so sweep-recreate cycles cannot
accumulate stale twins; the journal lookup re-runs per attempt so a
fresher twin surfaces. (8) Perf: scanAllResultRefs — one ref index
per flush round instead of a full tree walk per big file per tick.
— tests: unit TestWhileHeartbeat, TestTusFailClassification,
TestScanAllResultRefs, TestZipSelectedStreamExecutorMerge (incl. the
aborted-request path), journal duplicate/dropLocated cases, threshold
overflow cases; e2e TestE2ETusHeartbeatKeepsRunLiveDuringSlowUpload
(slow transfer > test-lowered heartbeat timeout: mid-upload liveness
asserted with heartbeats, negative control arm proves the finisher
fires with the guard off, finish carries the attachment); full tus
e2e suite + cmd package green.

## 2. Docs + ship

- [x] 2.1 docs how-to (large artifacts: when tus vs batch, client examples);
      OpenAPI note; review, fix, commit
      — docs/how-to/tus-uploads.md landed and review-fixed (xxd not xd;
      cross-origin browser tus documented as unsupported — the preflight
      OPTIONS carries no auth header; TESTORAMA_TUS_WORKERS documented;
      checksum hex form documented; kept-staged semantics documented).

## 3. Follow-ups (recorded in review — out of scope for this fix round)

- [ ] 3.1 Aggregate staging quota: tus-staging bytes are invisible to  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      disk-quota accounting by design (sibling of blobs/, GC-blind) — a
      client can stage many partials up to MaxSize each without ever
      promoting, so staging alone can fill the disk while the quota sees
      nothing. Follow-up: count staged bytes in the quota reconcile
      (aggregate over the staging dir; needs the quota path owned by the
      storage-quotas surface).
- [ ] 3.2 api-only-role sweep gap: the tus-expire janitor only registers  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      when the process owns the worker role (config.RunsJobs). In a split
      deployment where no process also runs jobs, staged uploads are never
      swept and outlive their TTL forever. Follow-up: sweep on api-role
      processes too (boot-time pass or a role-independent lease).
- [ ] 3.3 Server lifecycle re-check during ACTIVE transfers (client fix  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      round, finding 1 — server side is another lane): the staleness
      finisher counts batches + heartbeats as activity, but an in-flight
      tus transfer writes neither (PATCH bytes are not activity, and a
      client without the new side heartbeater goes quiet mid-upload).
      The client now heartbeats through every long transfer (task 1.5),
      but the server should also count staged-upload PATCH activity — or
      an explicit per-upload liveness signal — toward testrun freshness
      as the belt behind non-Testorama clients.
- [ ] 3.4 Big result JSONs via tus are structurally lossy (client fix  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      round, finding 4 — accepted client-side, needs this server net):
      the tus completion consumer only writes ATTACHMENT rows; a
      >threshold *.json that is itself a RESULT never becomes a
      test_results row and is dropped as unlinked (tus.upload_rejected,
      no-result-references), so any big attachment referencing it is lost
      too — client-side ordering/polling cannot fix this (there is
      nothing to poll for). Follow-up options: the completion consumer
      ingests result-shaped JSONs through the batch lane's result parser
      when they parse, or unlinked-attachment completions are retried by
      a late re-scan once results land (bounded deferral instead of a
      drop). Real-world result JSONs are KB-sized, so impact is limited
      to pathological cases.
