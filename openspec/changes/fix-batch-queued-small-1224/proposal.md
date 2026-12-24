# fix-batch-queued-small-1224: five small items from the reviews of Dec 23 and 24

## Why

Five findings were queued by name in reviews of Dec 23 and 24 (A16: one
change, one lane, one code review; base `main` 65ddf2fe). The records are
under `_work/briefs/`, named per item.

## What Changes

### 1. The refused notice's two wording items

Record: `ui-review-fix-embedded-report-download-window.prereview-glm53.md`,
Q1 (a parenthetical makes the copy dense) and Q2 (the trailing "ask the
test run's owner to." reads as cut off). Zone: `internal/reports/shell.go`
(`traceNoticeDialog`'s two text spans).

- The storage's not-found copy (`refused-text`) becomes: "The instance's
  storage did not give this attachment's file: it was removed, or the
  storage did not answer. Nothing was saved. Reload the page and try again.
  If the file was removed, the report then shows it as not found; for a
  finished test run this can take up to five minutes. To get it back,
  upload it again, or ask the test run's owner to upload it."
- The other-failure copy (`failed-text`) becomes: "Nothing was saved. Try
  again; if it still fails, ask the test run's owner for the file."
- Titles, controls, states and the missed copy stay.

The brief says "the missed copy's nested parenthetical". The missed copy
has none; the record's Q1 is about the refused copy, so that one changes.
The failed copy ends in the same cut-off infinitive, so it changes too.

Cells that quote the copy are re-cut: `shell_trace_notice_test.go`, the
journeys `awesome-trace-opener.e2e.ts` and `attachmentReadFailure.e2e.ts`.
The guide `docs-site/docs/guides/testruns.md` ends its sentence the same
way and changes with it.

### 2. The evidence manifest verifies whole

Record: `code-review-add-storage-backpressure.round2-prereview-glm53.md`,
Q1. Zone: `scripts/run-backpressure-terminal-pair.sh`. `manifest.txt` is
listed in its own hashes, and the side's log is still being written when
hashed. Behaviour: after a side is shot, `sha256sum -c manifest.txt` in the
side's directory exits 0; `manifest.txt` is not listed; nothing is appended
to the side's log once it is hashed. Recorded pairs are not re-shot.

The record's two-line fix is not enough alone: the manifest block is itself
piped into the log (`tee -a`), so moving the last `note` line still leaves
the log changing after its hash. The block stops writing to the log.

No spec delta: no standing letter names this manifest.

### 3. A drain consults the throttle before it posts

Record: the same re-check, Q2. Zone: `internal/commands/watch.go`
(`drainAll`, `flushAll`, `throttle`), its tests, the CLI guide
`docs-site/docs/send-results/cli.md`. Delta: `cli`.

A drain waits out a standing 429 before posting, journal included, within
its own 90 s budget, and reports what it could not send. Reading the code
turned up a worse fault on the same path: `flushAll` (`--once`) counts a
throttled round as no progress, stops after one 429, and finishes the test
run with the files unsent. The same item fixes it.

### 4. A shutdown waits for accepted batches before cancelling them

Records: `code-review-add-storage-backpressure.prereview-glm54.md` Q3 and
the round-2 re-check's Q3 (the two `serve.go` files, queued). Zone:
`internal/server/server.go` (`Close`), its tests,
`cmd/testorama-srv/serve.go`, the worst-case comments in
`internal/commands/full/serve.go`, the storage page
`docs-site/docs/self-hosting/database-storage.md`, the worst-case comments
in `internal/offline/offline.go`, a test file in `cmd/testorama-srv`, the three upload routes' `Desc` in
`internal/server/openapi.go` with the two artifacts regenerated from them
(`api/openapi-v1.json`, `docs-site/static/openapi-specs/2026-11-09.json`).
`ingestDetached` in `handlers.go` changes in its comment alone (`Close`
cancels it after the grace). Deltas: `server-ops`, `ingest`.

Ruled: a fixed 10 s grace before the cancel. A batch is detached so that it
lands when its client has gone; such a client (a CI job that ended) may
never re-send, so cancelling at once can lose the batch for good. For a
client still there, cancelling costs a 503 and a whole re-upload, most
likely when storage is slow and the batch long. The wait costs at most 10 s
of restart time and nothing when no batch is in flight. A fixed bound, as
the HTTP shutdown's own ten seconds; a setting nobody has asked for is not
added.

The cost to operators: with a batch in flight, a stop can take about 20 s
before the cancel (HTTP shutdown, then grace). A supervisor that kills
sooner (a container default of 10 s) gets today's crash outcome: the
transaction rolls back and a re-send converges. The storage page says so
and names 50 s as the stop timeout to allow: the worst case is 47 s (the
HTTP shutdown's 10 s, the telemetry flush's 2 s, `Close`'s 35 s), and the
page's rule is to give `docker stop` the worst case.

The server-only binary returns on a late HTTP shutdown without `Close`, so
the grace would never run there; it now closes on that path too.

### 5. The mobile check sees inside scrolled code blocks

Record: `ui-review-fix-micro-2026-12-24-batch-files-default.prereview-glm53.md`,
Q1. Zone: `scripts/docs-mobile-check.mjs`, the `justfile` comment above
`_docs-mobile-check`. Delta: `docs`.

Ruled: clips tiled across each scrolling block's width, not one clip at the
scrolled end. The end is set by the block's widest line, and the recorded
lines are over twice the visible window (2347 px against 703 px), so left
plus end still misses the middle; the first differing character sat at
1314 px. Tiles are the real rendering and leave no blind column.

The proof: the pair of `/reference/cli/` across the flag default's change,
before at `a0068c98`, after at `2be06f96`, both sides shot by the new
script at widths 1280 and 390.

## Order, reviews

The items are independent; one lane does them in one pass. UI review, cheap
form, for item 1 (the notice before and after at 1440 and 390, both texts)
and item 5 (the re-made pair). Items 2, 3 and 4 owe the code review alone:
empty diff under `web/src`. No design document is owed.

## Returned or left out (named, not absorbed)

- In the watch loop, outside a drain, the offline journal's posts re-send
  on a 429 and are sent while throttled: a queue line. Inside a drain the
  journal's 429 is item 3's (the `cli` delta).
- Wide tables that scroll have the same blind spot as code blocks: a queue
  line for item 5's script.
