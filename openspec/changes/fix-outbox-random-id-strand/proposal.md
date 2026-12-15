# Proposal: fix-outbox-random-id-strand

<change type="fix-product" scope="notify, tracker, live, server, ids, tests">Every production writer of the event outbox mints a time-ordered id — a random id fed the notify router's and the live tail's id-ordered cursors; the CI red was its symptom</change>

## Why

**The defect.** Two outbox consumers read `event_outbox` in id order behind a
cursor: `(*notify.Router).Pass` (the cursor is the last routed id) and the
live SSE tail `(*live.Manager)` (a `MAX(id)` watermark). Three production
writers minted their outbox id with `ids.New()` — pure random hex: the
tracker plane's `defect.updated` note (`(*tracker.Plane).defectNote`, a
SUBSCRIBABLE type), the ops alarms (`live.EmitAlarm`) and the run pin and
unpin events (`(*Server).handleRunPin`). A random id sorts below the
current time prefix with probability `now_ms / 2^48 ≈ 0.0064` and above
every time-ordered id otherwise:

- routed once (99.4 % of notes), the tracker note moves the notify cursor
  to a random point of the id space and **every later subscribable event is
  never routed** — no delivery, no audit row; retention keeps the largest
  id forever, so it never recovers (probe: the next time-ordered event
  stranded 992 / 1 000; a poisoned cursor decodes to the year 3017). The
  live demo is NOT affected: measured on `.demo/testorama.db`, about 5 000 outbox rows (a live count: 5 035 at the lane's measure, 4 290 at the round-3 review), none with an id more than a day above the moment it was written (measured at the review against the repairing clock's next day — 0 rows, every id time-ordered, so the two bounds coincide; the newest row's prefix decodes to 2026-12-15 12:10 UTC), the notify cursor empty — the repair of
  section 5 is for any install that accumulated such rows (an `:edge`
  install, a long-lived development database).
- the alarms and the pin events are not subscribable, so the router never
  saw them — but the live tail's `MAX(id)` watermark did: one such event
  becomes the watermark in 990 / 1 000 trials and **no later event is ever
  streamed past it** (`rows past MAX = 0`).
- the same random ids also froze readers keyed on `MAX(id)`: a run pinned
  or unpinned carries its run's ETag and tree-cache marker (`TestRunETag`)
  at the random id, so later events on that run no longer invalidate them;
  and retention (`pruneOutbox`, newest by id) keeps every random-high row
  forever while pruning genuine ones.

**The symptom.** `TestNotifyRunLessUserBoundary`
(`internal/server/it_notify_isolation_test.go`) went red on `main` after
today's merges, on code that does not touch the test: `main` push CI run
`49476730541`, job `go race server (1/4)`: `--- FAIL:
TestNotifyRunLessUserBoundary (5.26s)`; PR #3 CI run `49386681207`
attempt 1, `go race server (3/4)`: the same test `(5.27s)`; alone under
`-race -count=30`: 1 failure, `it_notify_isolation_test.go:392: timed out
waiting for router audit rows flushed`. Its fixture,
`bootNotifyIsoEnv.insertOutboxEv`, minted the same random ids: the
registry's `notify.route` job (`RunOnStart: true`, every 2 s) passing
between the test's two inserts routes the first and strands the second
one run in two.

**Measure** (base `47286b8e`, clone `~/.tmp-ci/notify-strand-spec`, logs
`~/.tmp-ci/notify-strand-spec-logs/`; scratch probes and edits under
`-race` through `./devtool test`, all reverted before the commit):

| Measure | Result |
|---|---|
| The mechanism: A (larger random id) → pass → B (smaller) → pass | A delivered + audited, cursor = A, B never in the tail, no row (`06-probe-run5.log`) |
| The test's interleaving, registry pass FORCED between the inserts, 2 000 trials per id source | `ids.New()`: 983 / 2 000 stranded (the coin); `ids.NewEvent()` per insert: 0 here only because a `-race` pass separates the mints by >1 ms (back-to-back pairs share a ms 1 999 / 2 000 and invert 1 001); one `ids.EventSequencer` per env: 0 / 2 000, monotonic 2 000 / 2 000 inside one ms |
| The tracker note ×1 000 (earlier event, note, later event) | `ids.New()`: routed 992, cursor poisoned 992, later event stranded 992, self-stranded 8; `ids.NewEvent()`: 0 / 1 000 of each |
| The live tail's `MAX(id)` watermark with one random-id event | MAX is the random id 990 / 1 000; no later row past it, before and after another time-ordered event |
| The batch limit, `tailBatch = 200` | NOT part of the window: 250 same-ms events route 200 then 50; a later same-ms event strands 783 / 1 000 at the 200th-id cursor vs 999 / 1 000 at the 250th — the limit lowers the cursor, never raises it |
| The static guard (round-1 D2 shape) on today's tree | whole-module walk: 20 `INSERT INTO event_outbox` sites in 18 files, all under `internal/` (0 under `cmd/`, `plugins/`, `examples/`), exactly the 3 random-id writers flagged (`50-guard2-baseline-today.log`); with the three fixes: 20 sites, 0 violations (`51-guard2-after-fix.log`); a blind-spot-shape fixture: 16 caught, 3 silent (the honest limits of design section 4), 1 entity-id shape correctly silent (`52-guard2-fixture.log`) |

**Every production writer of `event_outbox` and its id source** (20 INSERT
sites under `internal/`; no trigger and no sqlc query writes the table;
`schedule.OutboxEvent` and `case/aggregate.go`'s `emitStatusChanged`
write through the bridges and closures named below):

| Writer (symbol) | Event types | Id source | Notify | Live tail |
|---|---|---|---|---|
| `(*live.Manager).finishTestRun` (the timeout finish) | `gate.outcome`, `testrun.finished` | `ids.EventSequencer`, one per transaction | tails | streams |
| **`live.EmitAlarm`** | ops alarms (`config.reload_rejected`, `analytics.off`, `plugins.on/off`, `notify.channel_unavailable`) | **`ids.New()` — random** | no | **streams (watermark)** |
| `(*ingest.Service).emit` — the `evSeq.Next()` closures of `commitBatch`, `storeAttachments`, `storeAttachmentBlob`, `createTestRunTx`, `FinishTestRun`, `maintainTestRunCases` (and `case.Maintainer.emitStatusChanged` through them) | `result.ingested`, `batch.ingested`, `testrun.*`, `testcase.*`, `project.created`, `gate.outcome` | `ids.EventSequencer`, one per transaction | partly | streams (but `result.ingested`) |
| `(*ingest.Service).emitStandalone` | `storage.disk_alarm`, `testrun.closed` | `events.New` → `ids.NewEvent()` | no | streams |
| `triage.emit` | `defect.created`, `defect.updated`, `defect.state_changed` | `ids.EventSequencer`, one per transaction | tails | streams |
| **`(*tracker.Plane).defectNote`** | **`defect.updated`** (the inbound webhook's comment and unmapped-state notes) | **`ids.New()` — random** | **tails** | streams (watermark) |
| `(*query.Service).emitReqEvent` | requirement events | `ids.EventSequencer` | no | streams |
| `(*query.Service).emitCaseDescEventTx` | `testcase.description_updated` | `ids.NewEvent()` | no | streams |
| `(*query.Service).emitDashEvent` | dashboard events | a fresh `ids.EventSequencer` per event | no | streams |
| `(*query.Service).emitMstEvent` | milestone events | `ids.NewEvent()` | no | streams |
| `(*triage.Service)`'s JS-detector activation (`jsdetector_service.go`) | `detector.generation.activated` | a fresh `ids.EventSequencer` per event | tails | streams |
| `quotaEmitResultPurged` | `result.purged` | `ids.NewEvent()` | no | streams |
| `(*ops.Registry).recordRun` | `job.finished` | `events.New` → `ids.NewEvent()` | no | streams |
| `(*tusPlane).emit` | `tus.upload_rejected`, `testrun.attachment_stored` | `events.New` → `ids.NewEvent()` | no | streams |
| `(*Server).importEvent` | `import.progress` | `events.New` → `ids.NewEvent()` | no | streams |
| `schedule.OutboxEvent` through the `Event` bridge of `(*Server).routesSchedules` | `schedule.failed` | `events.New` → `ids.NewEvent()` | tails | streams |
| the plugin generation flip's `eventInsertTx` (`routes_plugin.go`) | `detector.generation.activated` | `ids.EventSequencer` | tails | streams |
| **`(*Server).handleRunPin`** | `testrun.pinned`, `testrun.unpinned` | **`ids.New()` — random** | no | **streams (watermark)** |
| `(*Server).handleProjectCreate` | `project.created` | `events.New` → `ids.NewEvent()` | no | streams |

**The sibling consumers.** `triage.Consumer` tails `result.ingested` alone
(`WHERE id > ? AND event_type = 'result.ingested' ORDER BY id LIMIT 500`,
cursor = the last processed id) and the tracker plane tails
`defect.created` / `defect.state_changed`; their writers are
sequencer-minted, so neither has a random-id exposure. They share only the
residual windows below (the probe strands a same-ms smaller-suffix
`result.ingested` behind the triage query, 2 → 0). Unchanged; report only.
The usage-refresh listener (`ops.UsageRefresher`) seeds an in-memory
cursor from `MAX(id)` too: random ids silenced it the same way; the
forward fix and the repair (with the restart) heal it.

**RETURNED to `fix-live-stream-resume-reset` — D3, the clients open across
the repair.** A browser tab or a TUI session that was open during the
upgrade, its last event id a removed random one, receives nothing until it
reloads — behind pings, every live frame dropped. The cause, in three
lines: no reset, because `CheckResumeWindow` resets only an id below the
oldest retained one and a random-high id is not below it; nothing to
replay, because `Replay` finds no id above it; and the live loop drops
every frame at or below the subscriber's position, which stays the random
id. The change that cures it is `fix-live-stream-resume-reset`, opened in
parallel (reset a resume from an id above the newest retained one, clear
the subscriber's position on that path); it rests on an older defect it
carries: the server sends the reset as the event `resume` with a `reset`
action (`ResumeResetFrame`, pinned so by the server's own live test) while
both clients listen for `resume:reset` — so the window-overflow reset is
not received today either, and the `api-query :: Multiplexed SSE stream`
requirement's own letter ("the server emits `resume: reset`") names a wire
form the server does not send. This change does not touch the resume path;
its stream delta is narrowed to a stream opened after the repair.

**RETURNED to the queue — the residual windows of an id-ordered tail (an
owner ruling: they need a tail order that is monotonic by construction).**
For every time-ordered writer three windows stay, shared by all four
consumers (notify, triage, tracker, live): (a) the same-millisecond
suffix inversion — two `ids.NewEvent()` ids minted in one millisecond
order randomly, so an event minted in the cursor's millisecond and
committed after the tail read with a smaller suffix is stranded
(deterministic: `hi` routed, `lo` stranded); (b) a backward clock step —
50 ms of step strand every subscribable event minted on the stepped clock
until it catches up (5 / 5; the first post-catch-up event routed); several
instances are the same window for the lagging one; (c) mint before
commit — an event minted early in a transaction and made visible after a
pass over a later-minted event is left behind (20 / 20 on the store's own
tail; the round-2 review's probe). Closing them is a design ruling (a commit-ordered sequence column, or a cursor grace
period); this change records them with their numbers and takes neither. Not this change, for the queue: `warnNonCCollation` probes `SHOW lc_collate`, which Postgres 15+ rejects (SQLSTATE 42704, measured) — the C-collation warning is silently dead there; the comparison in this repair holds under `en_US.utf8` regardless.

**Ruling — scope (the master's A16 ruling: one class, one law, ONE
change).** The class is "a random id feeds an id-ordered tail"; the law is
"every production writer of `event_outbox` mints a time-ordered id". The
change fixes the three writers, pins the live tail, adds the law as a
static guard so a fourth DIRECT writer cannot land silently (the
helper-parameter shapes are a code-review item, design section 4), and —
the Opus confirmation's ruling — repairs the installations that already
hold random-id rows with ONE migration in two dialect files (design
section 5). It changes
behaviour, plainly: the tracker note's, the alarms' and the pin events'
ids become time-ordered and sort in mint order (ids are opaque to every
reader); on an upgraded install the random-id rows more than a day above
the moment they were written are removed and the routing cursor set to the
newest remaining event, with no replay. The
routers' and tails' queries are unchanged.

## Owner Requirements Table

| # | Dispatch ask | Absorption |
|---|---|---|
| 1 | Prove the mechanism; show the interleaving that hits the test; show the fix candidate makes it impossible | The measure table: mechanism, the forced interleaving (983 → 0 / 2 000), the sequencer's same-ms monotonicity |
| 2 | Enumerate every production writer and its id source; can a production event strand (same-ms beyond the batch, several instances, clock steps); report the triage sibling | The 20-writer table; `defectNote` poisons the cursor 992 / 1 000; the residual windows (a) and (b) with numbers; the batch limit excluded (783 vs 999 / 1 000); triage: sequencer-minted, windows (a) and (b) only |
| 3 | Decide the scope by the measure; a product fix with pins and mutants when production can strand; never a skip, a sleep, a retry or a widened deadline | Sections 1–4 of the design: the three writers, the live-tail pin, the static guard; the 5 s wait stays; nothing skipped, retried or slept |
| 4 | Author the change (proposal with the evidence, a short design with zero `file:line` citations, devtool-only tasks, a MODIFIED delta through the rooted assembler); single-site mutants and the pin that kills each | Pins P1–P6, mutants M1, M1b, M2, M3, M4, M5, MG1–MG6 in `design.md`; the deltas assembled by `build-deltas.py` |
| 5 | Gates; commit the spec files only as the bot | Section 0 of `tasks.md`; the commit carries the spec files alone |
| 6 | The master's ruling: rename to `fix-outbox-random-id-strand`; absorb `EmitAlarm` and `handleRunPin` with a live-tail pin and a single-site mutant per writer; add the durable law as a static guard (the `cienv` precedent) with zero false positives after the fix and an anti-vacuous floor; keep the measured sections; record the residual windows as RETURNED; the delta in behavioural words with no Go symbol names; 120 lines or fewer | Done: this proposal; design sections 3 and 4 (P4 / M4, P5 / M5, the guard P6 / MG1–MG9); section 4 of the design returns the windows; the deltas carry the round-1 text in behavioural words |
| 7 | Round 1 (GLM-5.4, FIX-FIRST): D1 the deltas over-claim (alarms and pins are not subscribable; the absolute is disproved by the returned windows) — the record's exact text for the four `*_ADD` constants; D2 the guard's coverage — clause C (`events.Event` whose `.ID` is fed by `ids.New()`), a local SQL carrier, `NewWithPrefix`, the `ids` import by path, the whole module, the per-file census, the honest limit, the proposal's promise narrowed to DIRECT writers; D3 P1 asserts the sequencer's contract (one nonce, the counter 1…64) | D1: both deltas re-derived, `--check --root` exit 0, zero lost (`40`–`42-*.log`). D2: design section 4 carries every clause and limit; measured on a scratch copy (`50`–`53-guard2-*.log`): MG7 red through C once function literals count as carriers, MG8 red through the local carrier, MG9 red through the aliased import, MG5 red by the census naming six files. D3: the strengthened P1 green ×5; M1b 20 / 20 by the counter clause, M2 20 / 20 by the nonce clause (`60`–`62-*.log`) |
| 8 | The Opus confirmation (FIX-FIRST): D1 — databases that already hold random-id rows are never repaired (retention keeps them, the live boot cursor and the notify cursor stay at the random value, a pinned run's marker freezes); add section 5 (a migration deleting the rows at or above the bound and clamping the notify cursor, no replay, the triage and tracker cursors untouched), its pin modelled on the backfill gate, mutants, both deltas extended in behavioural words; folds F1 (the census message names the remedy) and F2 (the severity bullet); fix the demo sentence with the measured numbers | Section 5 of the design and of "What Changes"; P7 / M-R1 to M-R4 in the table; the deltas re-derived (`--check --root` exit 0); F1 applied in the guard; F2 after the live-tail bullet; the demo sentence replaced (5 035 rows, none `>= '02'`, the cursor empty). Measured and reported: a constant `'02'` bound would leave the 0.14 % band of random ids between today's prefix and `'02'` (1.4 % of installs holding ten such rows); the master ruled the clock bound in the dialect-split twins (now plus a day, in hex), which covers the band — M-R4 pins it; the two edges are stated with their numbers (3 in 10 million per random row inside the slack; a genuine row from a clock more than a day ahead is lost with its event: true of the clock-bound form this row records; round 4's clock-free bound keeps such a row, which then becomes the newest id and holds the stream and the router until the clock passes it) |
| 9 | The Opus re-confirmation (FIX-FIRST): R1 — D2 the boot-clock bound adopted as stated (per-row `created_at` bound, the cursor clamp "above the newest remaining", edge (2) gone, the two clock paragraphs gone, a non-ms guard, the +2-day genuine row in P7 and M-R5); R2 — D3 returned to `fix-live-stream-resume-reset` with the cause and the older defect named, the stream delta narrowed; R3 — folds F1 (the repair runs once), F2 (no "by default"), F3 (the usage-refresh listener) | Section 5 and the P7 row rewritten; the deltas re-derived through the assembler; F1 at the end of the Section 5 bullet, F3 after the sibling-consumers paragraph, the D3 paragraph before the returned windows; `created_at` checked at all 20 insert sites and on the column (BIGINT NOT NULL, ms, no legacy unit) |

## What Changes

- **Section 1 — test mechanics (`internal/server/it_notify_isolation_test.go`)**:
  `notifyIsoEnv` carries one `ids.EventSequencer`; `insertOutboxEv` mints
  `evSeq.Next()`; P1 `TestNotifyIsoOutboxIdsMintOrdered`; the interleaving
  as a leg of `TestNotifyRunLessUserBoundary` (P2).
- **Section 2 — the tracker note (`internal/tracker/webhook.go`,
  `internal/tracker/plane_test.go`)**: `(*Plane).defectNote` mints
  `ids.NewEvent()`; P3 `TestPlaneWebhookNoteEventIdTimeOrdered`.
- **Section 3 — the alarms and the pin events (`internal/live/alarm.go`,
  `internal/live/alarm_id_test.go` new, `internal/server/routes_storage.go`,
  `internal/server/it_storage_analytics_test.go`)**: `live.EmitAlarm` and
  `(*Server).handleRunPin` mint `ids.NewEvent()`; P4
  `TestEmitAlarmIdTimeOrderedAndTailable` (the live tail streams the alarm
  and a later event), P5 `TestRunPinEventIdTimeOrdered`.
- **Section 4 — the law as a static guard (`internal/ids/outbox_id_law_test.go`
  new)**: P6 `TestOutboxInsertSitesMintTimeOrderedIds`, a `go/ast` walk over
  every non-test `.go` file of the module that reds when `ids.New()` or
  `ids.NewWithPrefix(…)` (resolved by the `internal/ids` import path) is
  bound into an `INSERT INTO event_outbox` statement — passed directly,
  through the SQL's value argument, through a local the function binds to
  it, or through an `events.Event` whose `.ID` is fed by it — wherever the
  SQL text lives (a literal, a concatenation, a rebinder call, a package
  const, a local binding); an anti-vacuous floor of 18 sites (today 20) AND
  a census of today's 18 files, each of which the walker must still see —
  so a fourth DIRECT writer cannot land silently; the helper-parameter
  shapes are a code-review item (design section 4).
- **Section 5 — the repair (`internal/db/migrations/00061_outbox_random_id_repair.sqlite.sql`
  and `.postgres.sql`, the house's dialect-split twins, both new; the pin
  `internal/db/migrations/outbox_random_id_repair_test.go` new)**: when the schema is next migrated (at start by default; out of band where start-up migration is off — the live stream then resumes at the server's next start), each `event_outbox` row is compared with its OWN
  `created_at` — the bound is per row and clock-free, never the repairing
  instance's boot clock: the rows whose id is at or above the 48-bit
  hexadecimal of `created_at` plus a day are deleted (guarded by
  `created_at >= 1000000000000`, so a non-millisecond stamp can never
  delete a genuine row), and the notify cursor, where it is above the
  newest remaining id, is set to that id (empty when none remains); a genuine row a clock wrote ahead is never removed — kept, it is the newest id and holds the stream and the router until the clock passes it (the price of never removing a genuine row); events left behind are not re-sent; the triage and tracker cursors are
  untouched; `dev sqlc` regenerates nothing once `sqlc.yaml`'s schema list
  gains the twin's line (the chain's rule); the two 00060 pins' full `Up`
  becomes `UpTo(60)` (the 00059 pins' convention) and the five vintage
  upgrade pins stop at their own top (a hand-built old-shape database never
  had `event_outbox`). P7 `TestMigrationOutboxRandomIdRepairSQLite` /
  `…Postgres`; mutants M-R1 to M-R6 (design section 3). The repair runs
  once: a pre-fix build that writes to the same database after it (a
  rollback, a second instance on a shared Postgres) re-poisons it, and
  nothing repairs it again.
- **Spec deltas (`openspec/changes/fix-outbox-random-id-strand/specs/`)**:
  MODIFIES `integrations :: Notification router over the canonical outbox`
  and `api-query :: Multiplexed SSE stream` with the round-1 text in
  behavioural words (the routing pass routes every subscribable one; the
  same-millisecond and clock-step windows are named as a separate ruling)
  and one scenario each.

## Impact

- **Zone (18 files, 5 new; zero `web/src` diff — A18: code review alone;
  ONE migration in two dialect files — the data repair of section 5, no
  schema change)**:
  `internal/server/it_notify_isolation_test.go`,
  `internal/tracker/webhook.go`, `internal/tracker/plane_test.go`,
  `internal/live/alarm.go`, `internal/live/alarm_id_test.go`,
  `internal/server/routes_storage.go`,
  `internal/server/it_storage_analytics_test.go`,
  `internal/ids/outbox_id_law_test.go`,
  `internal/db/migrations/00061_outbox_random_id_repair.sqlite.sql`,
  `internal/db/migrations/00061_outbox_random_id_repair.postgres.sql`,
  `internal/db/migrations/outbox_random_id_repair_test.go`, `sqlc.yaml` (one schema-list line), `internal/db/plugin_rules_test.go` (two `UpTo(ctx, 60)`), the five vintage upgrade pins of `internal/db/upgrade_00055_test.go`, `upgrade_00057_test.go` and `upgrade_00058_test.go` (`Up(ctx)` → `UpTo` at their own top: a hand-built old-shape database never had `event_outbox`, so 00061 cannot apply to it), plus the two deltas.
- **Compatibility**: the notify router, the live tail, their queries and
  cursors, the at-least-once contract, the HTTP and plugin contracts and
  the schema are unchanged. Three outbox event ids change shape (random →
  time-ordered); ids are opaque to every reader.
