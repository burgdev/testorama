# add-storage-backpressure tasks

The order is the design's section 11. Each step lands with its pin
written first (the design's section 9 numbers them); the focused cells
run through the devtool (`dev test <Focus> <pkg>`); `dev lint` ONCE at
the end. NEVER commit. The fake S3 (step 1.0) is the oracle of every
deterministic leg; Garage is the wire's truth (step 1.6).

## 1. Storage (`internal/storage`)

- [x] 0. SEQUENCING: (DONE at the continuation: `upstream/main` `b178abee`
      merged — two conflicts, both doc/declaration folds in
      `internal/storage`; the config goldens and the OpenAPI artifact
      regenerated, the goldens byte-identical to the text merge
      `51-merge-config-schema-goldens.log`; the fold: ONE fake, the fake
      speaks the pack's ranged GET, P1's test on it
      `50-merge-fake-conformance.log`; the fake itself moved to
      `internal/testutil/fakes3` so `obs`'s and the server's pins stand
      their S3 store on it `55-move-fake-cells.log`) this change lands AFTER
      `fix-storage-trust-registered-blobs` and `add-ingest-batch-packs`;
      the fake S3 (1.0) carries the counting endpoint
      `fix-storage-trust-registered-blobs`'s P1 leaves, and the Garage
      legs (1.6) run through its P16 counting proxy, never a second proxy.
- [x] 1.0 THE FAKE S3: (GREEN `01-fake-conformance.log`: the
      conformance suite and a 40 MiB multipart land through it; written
      fresh at the base — P1's endpoint is not on this tree — under P1's
      own names, so the rebase fold is compile-forced) `s3_fake_test.go`, an `httptest.Server` speaking
      PUT, HEAD, GET, DELETE, ListObjectsV2 and the multipart's POST and
      part PUT, with a per-request delay hook, a failure script (the
      status for the nth attempt of a key; 0 = 200) and in-flight
      counters (current and high-water per method). The conformance
      suite runs green against it (`runConformance`).
- [x] 1.1 THE CLASSES: (GREEN `03-wire-pins.log`: pin 5's cancel
      half, Classify's eight, the verdict; mutant M13 red) `ErrBusy`, `ErrSlow` (both wrapping their cause),
      `Classify(err)` (busy, timeout, throttled, server, client,
      not_found, canceled, other); `(*S3)` returns the caller's
      `ctx.Err()` unwrapped of every verdict when the caller's context
      ended. Pins 5 (the cancel half) and 3.
- [x] 1.2 THE GATE AT THE WIRE: (GREEN `04-reservation-pin.log`: pins
      1, 2, 3, the multipart pin, Reserve under a holder; mutants M1, M2,
      M3, M4, M9, M12 red) `s3_gate.go` with `Gate` (the limit,
      the bounded wait, `acquire`, `Reserve`, the high-water mark) and
      the classifying `RoundTripper` (PUT, POST, DELETE take a slot;
      GET, HEAD never; the slot released when the body closes or the
      attempt fails; `ErrBusy` implements `RetryableError() bool` false)
      installed by `openS3` through `s3.Options.HTTPClient`; the
      uploader's `Concurrency` `min(5, max_inflight)` when the gate is
      on, a part's wait at the gate its own budget (design section 2's
      pin). Pins 1, 2, 3, 6 (the storage half: `(*Gate).Reserve` under
      a holder) and the multipart pin.
- [x] 1.3 THE RETRYER AND THE BUDGETS: (GREEN `03-wire-pins.log`: pin 4,
      its SlowDown variant, pin 5, the budget table, the dry bucket;
      mutants M5a, M6, M7 red; M5b and M8 stay green, recorded — at the continuation M16, the caller's cancellation kept off the attempt's context, is the cancel mutant WITH TEETH (red: the call outlives the cancel and answers `<nil>` at 3 s)) `retry.NewStandard` with
      `MaxAttempts` 4, `BaseDelay` 500 ms, `MaxBackoff` 8 s; the
      per-attempt `context.WithTimeout` by class (put 30 s + 1 s per
      MiB, head 10 s, delete 10 s, post 30 s (the multipart's control
      requests), list 60 s) and the transport's
      `ResponseHeaderTimeout` 30 s (the GET class's only bound). Pins 4
      and 5.
- [x] 1.4 THE SEAMS: (GREEN `03-wire-pins.log`: the stamps, the reporter
      feed; `10-whole-storage-pkg.log`) `OpenOptions` and `OpenWith` (`Open` keeps its
      signature as `OpenWith(raw, OpenOptions{})`), `GateOf(st)`
      (every wrapper exposing `Unwrap() Storage`, the `AsFS` shape:
      `MeteredStore`, `Compressed` and the sibling's `blobstore`; nil for
      fs and bare constructors), `WithTestRun` /
      `TestRunFrom`, `WithBatchTally` / `BatchTallyFrom`, the wire
      reporter interface (`SetWireReporter(st, r)`) fed by the transport,
      and the retries counter fed from `retry.GetAttemptResults` through
      an API-options middleware.
- [x] 1.5 THE SIX CALL SITES: (GREEN `13-dev-build.log`,
      `12-srv-closure-guard.log`; done with 2.1, whose method they call) `cmd/testorama-srv/serve.go`,
      `cmd/testorama-srv/jobs.go`, `internal/commands/full/serve.go`,
      `internal/commands/full/job.go`, `internal/commands/full/doctor.go`,
      `internal/commands/full/upload_duplicates.go` call
      `storage.OpenWith(raw, cfg.StorageOptions())` (the `config` method
      lands in step 2).
- [x] 1.6 GARAGE: (GREEN `62-garage-backpressure-legs-final.log`: 2,000
      PUTs at `max_inflight` 2 in 5.2 s, `s3_requests_total{put, ok}`
      2,000, `head` 0 over its outcomes, `retries_total` 0, the
      high-water 2; the throttled run at 1, the high-water 1; mutant M21
      a HEAD before each Put red, 2,000 `head` — the first assertion read
      `{head, ok}` alone and the mutant taught it to sum the outcomes;
      the harness `garageS3` now shared by every leg
      `63-garage-harness-fold.log`) `s3_garage_backpressure_test.go`
      (the external package, as the packs' leg) gains the request-count
      run and the throttled run; skips only on "docker/Garage
      unavailable" as today.

## 2. Config (`internal/config`, the law's files)

- [x] 2.1 The four keys: (GREEN `06-config-pins.log`,
      `05-config-schema-goldens.log`, `11-whole-config-pkg.log`; mutants
      M14, M15 red; pulled before 1.5, whose call sites call its method) `cfgfile.Storage` gains `MaxInflight *int`
      (`max_inflight`), `InflightWait *string` (`inflight_wait`),
      `SlowP95MS *int` (`slow_p95_ms`), each with its operator-facing
      doc comment; `cfgfile.Ingest` gains `BatchTimeout *string`
      (`batch_timeout`); `cfgfile.KeySet`; the exporters
      (`export.go`: `ExportTOML`, `ExportJSON` and `ExportEnv`, beside
      `disk_cap` and `heartbeat_timeout`); the file overlay
      (`file.go`); `Config` fields, `defaultConfig` (8, 2s, 1000, 10m),
      `applyEnv` with the four env names and the validation (negative
      or below-minimum values fail naming the key and the env;
      `batch_timeout` under `heartbeat_timeout`, the error naming both);
      the schema hints (`minimum` 0 for `max_inflight` and
      `slow_p95_ms`, `durationHint` for the two durations),
      `schemaDefaults`, `SchemaMinor` 9; the two goldens through
      `just config-schema`; `(*config.Config).StorageOptions`. Pin 15.

## 3. Observability (`internal/obs`)

- [x] 3.1 THE SERIES: (GREEN `60-obs-pins.log`: every series registered
      and read back through the capped vecs; the buckets pinned apart at
      0.2 s and 1.3 s and edged at 30/38/46/120 s) the interface plane
      (`storage_op_duration_seconds`, `storage_op_bytes_total`,
      `storage_op_errors_total`), the wire plane
      (`storage_s3_requests_total`, `storage_s3_request_duration_seconds`,
      `storage_s3_retries_total`, `storage_s3_inflight`),
      `storage_backpressure_total{stage}`, the two per-batch histograms
      with their custom buckets; every one a capped vec on the one
      limiter; the storage duration buckets (5 ms to 120 s).
- [x] 3.2 THE METERED STORE: (GREEN `60-obs-pins.log`
      `TestTheMeteredStoreObservesTheInterfacePlane`; mutants M20 and
      M25 the tally skipping the pack PUT red at the unit and through a
      real batch, 3 for 4) latency per op, the error class, the bytes
      (put at the call; get through a counting body at its close), the
      batch tally on write ops. D17: the testrun stamp is read per
      REQUEST by the transport (the p95 window's source), not again by
      the store — a read there had no consumer.
- [x] 3.3 THE WIRE REPORTER on `*Metrics` (the transport's interface),
      `WireStorageMetrics(st, metrics)` and `SetStorageSlowThreshold`.
      (GREEN `60-obs-pins.log` `TestTheWireReporterCountsByOutcome`: a
      refusal at the gate counts on the requests counter alone, its wait
      no latency of the backend's — D18)
- [x] 3.4 THE WARN WINDOW: the per-method ring of (time, latency,
      testrun) samples, the lazy evaluation at each one-minute boundary,
      the minimum of 20 requests, the p95, the ONE line per method per
      window with its keys; the clock injectable. (GREEN
      `60-obs-pins.log` `TestPin12TheWarnIsOncePerWindow`, 81 PUTs on the
      fake under a fake clock; mutants M17 the rate limit removed, M18
      the minimum removed, M19 the stamp removed (the transport's read),
      each red) Pin 12.

## 4. Ingest (`internal/ingest/service.go`)

- [x] 4.1 THE RESERVATION: (GREEN `72-ingest-backpressure-pins.log`
      `TestPin6TheServiceHalfSaturatedGateRefusesAtTheDoor`; mutant M22
      the admission removed red: the batch walks into the gate and
      answers the gate 429 of a rolled-back batch) `Options.Admit`
      called in `process` before
      `commitBatchRetryBusy`; `(*Gate).Reserve` takes k slots with the
      bounded wait (k and the uploader's `Concurrency` per design
      section 1), its refusal is the `storage-slow` 429 (stage
      `admission`), nothing written; the slots are held to the
      transaction's end, commit or rollback, and the transaction's
      writes run under them, never waiting at the gate. Pins 6 and the
      reservation pin (design section 1).
- [x] 4.2 THE CLASSIFICATION in `internalErr`: (GREEN `72-`: the
      attachment pass's gate 429 of a COMMITTED batch, the verdicts by
      phase, the budget's expiry, the Warn once a minute per stage;
      mutants M23 the outcome read off the status, M24 and M32 the
      classification removed (M32 at its one reader `slowStage`, the
      form that reds pin 7 end to end), each red) `ErrBusy` (stage `gate`),
      `ErrSlow` (stage `budget`), the batch budget (stage `budget`); the
      shared `StorageSlowError(stage, retryAfter)` builder; the three
      messages (the admission, inside the transaction, the post-commit
      attachment pass); `RetryAfterSeconds` the rounded wait; the stage
      counter; the Warn lines once a minute per stage. THE OUTCOME by
      the transaction, never the status (design section 3): the deferred
      block counts `rejected` at the admission, `rolled_back` inside the
      transaction, `committed` from the post-commit attachment pass.
      Pin 7 (the service half) and the ingest delta's two mid-batch
      scenarios.
- [x] 4.3 THE TALLY AND THE STAMP: (GREEN `72-` `TestPin11IngestHalf`
      and `TestARolledBackBatchStillCountsItsObjects`;
      `73-ingest-stamp-pin.log` the stamp reaching the wire through a
      batch; mutants M25 the tally skipping the pack PUT, M26 the stamp
      dropped, each red) `WithBatchTally` opened in `IngestBatch` and
      observed in its deferred block on every attempt that reached the
      store stage; `WithTestRun` after `resolveTestRun`. Pin 11 (the
      ingest half).

## 5. Server (`internal/server`)

- [x] 5.1 THE DETACHED INGEST: one helper the three upload routes call
      (`WithoutCancel` + the budget + the `AfterFunc` on `baseCtx`; the
      counted goroutine; the select; the two Info lines); `ingestWG`
      and `ingestCloseWait`; the wait in `Close` after the tus drain.
      (GREEN `81-server-backpressure-pins.log` pins 10 and 13; mutants
      M27 the ingest on `r.Context()`, M28 the wait removed, M29 the
      lifecycle hook dropped, each red) Pins 10 and 13.
- [x] 5.2 THE WIRING in `NewWithOptions`: `Admit` from `GateOf(st)`,
      `WireStorageMetrics`, `SetStorageSlowThreshold`, the batch
      budget from the config. (GREEN `81-` pin 6 through
      `NewWithOptions`; mutant M30 the wiring removed red)
- [x] 5.3 THE ERROR WRITER: `writeErr` classifies `storage.ErrBusy`
      and `storage.ErrSlow` (writes 429, reads 503, the header); the
      existing Retry-After pin extended. (GREEN `81-`
      `TestTheErrorWriterClassifiesTheStorageVerdicts`: the op rides the
      slow verdict (`SlowError.Op`), a busy verdict is a write's by
      construction; mutant M31 red)
- [x] 5.4 THE OPENAPI DESCRIPTIONS of the three upload routes name the
      429 `storage-slow` and `Retry-After`; `api/openapi-v1.json`
      regenerated by its recipe. (GREEN `80-openapi-regen.log`: three
      descriptions moved; the dated docs artifact recut to it
      `101-docs-build.log`, the versions check's law)

## 6. The client (`internal/apiclient`, `internal/commands`)

- [x] 6.1 `apiclient.APIError.RetryAfterSeconds` captured from the
      header. (GREEN `90-client-pins.log` pin 8B; mutant M33b the header
      ignored red)
- [x] 6.2 `Retry` (`watch.go`): the jittered wait, the `Retry-After`
      floor, the 30 s cap. (GREEN `90-` pin 8B: the same body again at
      least the header's second; the 429 storage-slow is final for the
      shared Retry — the throttle path owns it)
- [x] 6.3 THE ADAPTIVE LIVE SIZE: `agent.liveSize`, the two-fast rule,
      the ceiling, the 429 path in `postBatch` (files to the pending
      head, halve, the once line, the `throttled` json event), the wait
      in `flushBatch` (the loop's `flushDue`, and the shutdown drains
      honour it too); `--batch-files` 500 on `run` and `watch` with
      its help naming the ceiling. (GREEN `90-` pins 8 and 9; mutants
      M33a the header ignored, M34 the line per 429, M35 no halving, M36
      growth without the two-fast rule, each red) Pins 8 and 9.
- [x] 6.4 The CLI reference regenerated from the help (`just docs cli`).
      (GREEN `91-docs-cli-regen.log`: the generator stages into
      `docs-site/.generated/` at the docs build, a gitignored home — the
      build `101-docs-build.log` ran it as its dependency; nothing
      tracked moves for it)

## 7. The other callers (returned)

Returned as `classify-storage-busy-slow-other-callers` (the proposal
names it); no step here.

## 8. The docs (hard rule 5)

- [x] 8.1 `docs-site/docs/self-hosting/database-storage.md`: a "Slow
      storage" subsection under "Storage: fs or S3" (the gate, the
      timeouts and retries, the 429, the three settings, the metrics
      to watch).
- [x] 8.2 `docs-site/docs/self-hosting/monitoring.md`: the new series
      in the "Metrics and tracing" list and one alert on
      `testorama_storage_s3_request_duration_seconds` (its expression
      names a registered storage metric).
- [x] 8.3 `docs-site/docs/self-hosting/troubleshooting.md`: the Ingest
      table's row for `429 storage-slow`.
- [x] 8.4 `docs-site/docs/self-hosting/configuration.md`: the keys
      table gains the four keys.
- [x] 8.5 `docs-site/docs/send-results/cli.md`: a "Slow storage"
      paragraph under `testo run` (`--batch-files` the ceiling, the
      adaptive sizes, `--batch-wait` and `--debounce` as the levers,
      the once line).
- [x] 8.6 The docs build's link and freshness checks (`dev docs`).
      (GREEN `101-docs-build.log`, cold, through the compile slot: the
      versions check in lockstep after the recut, Docusaurus
      `onBrokenLinks: throw` with both new anchors built,
      `#slow-storage` and `#alerts-worth-having`; the include-freshness
      probe is the committed-tree battery's docs leg (A17), the
      master's)

## 9. The handoff

- [x] 9.1 The handoff report per the lane-worker skill: the files
      touched (complete), each pin's test tail with its mutant's red,
      the Garage legs' results (or their skip line), the spec's silences
      and the decisions taken, the focused cells' logs under
      `$TMPDIR/backpressure-logs/`. (`HANDOFF.md` beside the logs)

## 10. The fix round (the code review's D1–D3 and F1–F4, the terminal
## read's F1–F2, the master's calls on Q4–Q7; HANDOFF-3.md beside the
## logs, its logs numbered 200–)

- [x] 10.1 D1 THE SPENT WINDOW FLOORED: `(*Gate).Reserve` answers
      `ErrBusy` when a later slot's remainder is zero or less (acquire's
      zero form is `Hold`'s unbounded wait, never the admission's); the
      refusal's `Inflight` counts the other writers' slots; an abort
      returns what it took. (RED at the tip `200-D1-pin-red-at-tip.log`:
      `Reserve` answered the caller's 2 s deadline, `Admit` the same, and
      leg B caught the legal 100 ms edge; GREEN `201-`; mutant M37 the
      floor removed, red)
- [x] 10.2 D2 THE NIL-METRICS GET: the counting body's close guards the
      nil `*Metrics` (the struct's law holds on every op). (RED at the tip
      `202-`: a nil-pointer panic at the close; GREEN `203-`; mutant M40
      the guard removed, red)
- [x] 10.3 D3 THE FAREWELL: `batchFarewell` (internal/server/
      `ingest_farewell.go`) decides AND prints the handler's "continues"
      and the goroutine's "finished" (or "finished without its client")
      under one mutex — beyond the record's two-line reorder, which left
      one interleaving PRINTING "continues" after "finished without its
      client" (HANDOFF-3 D28). (GREEN `204-`, `205-` with pin 10 reading
      the lines in print order; mutants M41 the end-check dropped, M42
      the gone flag ignored, M43 the lock dropped — each red at its
      clause, M43 printing the contradiction itself)
- [x] 10.4 THE TERMINAL READ's F2: the storage-slow line goes through
      the lane that owns the terminal's row (`progress.note`: the status
      lane's emit — the footer row, the held-lines reprint — the bar's
      Note, else the text lane); the `throttled` event is verbose-class
      in text (the json lane's fact; an info line took the footer over
      the sentence in the same instant, D29). (GREEN `210-` the unit pin
      on a real pty, `211-`/`212-` the e2e cell in the wrapper's own
      shape; mutants M50 the direct write restored against the unit pin
      and pin 8, M51 the same against the e2e cell — red with the pane's
      bytes showing the line glued onto the command's row, the read's
      raw-byte proof)
- [x] 10.5 THE TERMINAL READ's F1: the capture — the e2e cell is the
      evidence pair's engine (`cmd/testorama/
      testo_terminal_backpressure_e2e_test.go` writes its shots before
      any assertion), `scripts/run-backpressure-terminal-pair.sh` the
      committed recipe shooting three sides: before (b178abee, red: no
      line), reviewed (a383be87, red: the line in a command row), after
      (green); the raw bytes with the escapes shown, the screens, the
      stub's request log and upload posts (the Retry-After waits, the
      sizes 50 → 25), the manifests with the commit and every sha256,
      under `_work/shots/add-storage-backpressure/` (untracked).
- [x] 10.6 THE FOLDS: F1 the spec's one word (the cli delta and its
      source); F2 the two vacuous mutants' replacements (the storage
      delta's two scenarios, the design's pins 4 and 5); F3 the dated
      artifact's zone line (the proposal and design §11); F4 the
      monitoring page's alert summary naming a slow storage's 429. (The
      assembler `253-assembler-check.log`: five check ok, 8 lost words
      all declared; the design at 400 lines, its reflows word-identical)
- [x] 10.7 THE MASTER's CALLS: Q4 the label law pinned by name
      (`internal/obs/labels_test.go`; `209-`; mutants M48 a testrun
      label, M49 a key label, red by the pin's own message); Q5 the
      derived budget keeps the 1 s minimum — a heartbeat whose two
      thirds is under it fails at boot naming both keys and spellings
      (RED at the tip `207-`: a 1 s heartbeat booted; GREEN `208-`;
      mutant M47 the guard removed, red); Q6 a shutdown's cancellation
      is not an internal error — `internalErrCtx`/`contextAnswer` at the
      batch flow's sites: 503 `shutting-down` with Retry-After, one Warn
      line, no ERROR line, never a 500 (GREEN `205-` through the server
      with a client still connected, `206-` at the admission wait;
      mutants M44 the transaction's site, M45 the admission's, M46 the
      pre-transaction's, each red with the 500); Q7 the inflight gauge
      reports on a reservation's take, its writes' take and its release
      (`201-`; mutants M38 the take's report removed, M39 the release's,
      red). Q1 (D19) and Q2 (D17) stand as the reviewer reads them; Q3
      stays a follow-up (HANDOFF-3 §6).
- [x] 10.8 The gates at the new state: the focused cells of every file
      touched (200–212, 270–271); the whole packages of the zone once
      more (`220-` storage 240 s with the Garage legs, config 223 s
      with its Postgres legs, obs, apiclient, commands, testutil;
      `221-` ingest 210 s; `226-` the server 1203 s at a 40-minute cap —
      the recipe's 20 m cap was crossed twice by `TestQueryGuards`
      alone, 612 s here and 528 s at the reviewed tip, pre-existing
      (`222-`, `223-`, `224-`, `225-`); `227-` cmd/testorama 217 s);
      the Garage legs RAN with their request-count and throttled-run
      assertions (`231-`); `dev build` (`240-`); the docs build cold
      (`241-`); `openspec validate --strict` (`250-`); the vocabulary
      (`251-`) and typos (`252-`) gates; `dev lint` once (`260-`: five
      findings, all this round's — an errorlint verb, three gosec
      permissions on the shots, the leg's jitter — fixed; `261-` the
      same three after a script typo of mine left them; `262-`: 0
      issues).
