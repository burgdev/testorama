# Design — fix-outbox-random-id-strand

Measured on base `47286b8e` (`~/.tmp-ci/notify-strand-spec-logs/`). Zero
edits under `web/src` (A18: code review alone); ONE migration — the data
repair of section 5, no schema change, `dev sqlc` regenerates nothing — and
zero change to the notify router, the live tail, their queries or their
cursors. Code cited by symbol only (A4).

## 1. Measure and root cause

- `(*notify.Store).Tail` is id-ordered (`id > cursor ORDER BY id`) and
  `(*notify.Router).Pass` sets the cursor to the LAST ROUTED id;
  `(*live.Manager)` waters its tail at `MAX(id)` and never returns below
  it. An id-ordered tail never returns to an id below its cursor.
- Three writers minted `ids.New()` (random hex): the tracker note (`defect.updated`, subscribable: routed once, it poisons the notify cursor for every later
  event, 992 / 1 000), the ops alarms and the run pin events (not subscribable, but the live tail's watermark: 990 / 1 000 silence the stream). The CI red was
  the symptom: the fixture minted the same ids and the registry's pass between its two inserts stranded the second event one run in two (983 / 2 000).
- One `ids.EventSequencer` per env strands 0 / 2 000 — monotonic in mint
  order inside one millisecond, where `ids.NewEvent()` alone is a coin flip (1 001 / 1 999).

## 2. Fix shape

**Section 1 — test mechanics (`internal/server/it_notify_isolation_test.go`).**
`notifyIsoEnv` gains `evSeq *ids.EventSequencer`, minted ONCE in `bootNotifyIsoEnv`;
`insertOutboxEv` mints `evSeq.Next()` (a sequencer per call is the coin again). The
flaking test runs the interleaving as a leg: own insert, one pass (the registry's
stand-in), foreign insert, the test's pass. Per-event assertions and the 5 s wait stay;
nothing is skipped, retried or slept.

**Section 2 — the tracker note (`internal/tracker/webhook.go`).**
`(*Plane).defectNote` mints `ids.NewEvent()`; `created_at` keeps `now`.

**Section 3 — the alarms and the pin events (`internal/live/alarm.go`,
`internal/server/routes_storage.go`).** `live.EmitAlarm` and
`(*Server).handleRunPin` mint `ids.NewEvent()`. Behaviour change: three
event ids become time-ordered and sort in mint order; ids are opaque to
every reader. The tails are untouched — the invariant is restored at its
violators, not defended around.

**Section 4 — the law as a static guard (`internal/ids/outbox_id_law_test.go`,
new; the `internal/testutil/cienv` precedent: `repoRoot`, `go/parser`,
`ast.Inspect`, per-symbol non-zero floors).**
- Walk: every non-test `.go` file of the module (every top-level directory;
  `_`-prefixed, `testdata`, `node_modules` and `web/` skipped); each package directory
  parsed once; the walk runs behind a termination bound (60 s; it takes under two) so a
  non-converging carrier fixed point fails fast instead of hanging the package.
  Measured: 20 sites in 18 files, all under `internal/`; 0 under `cmd/`, `plugins/`,
  `examples/`.
- A site: a call with two or more arguments of which one carries the static text `INSERT
  INTO event_outbox` — a string literal, a `+` concatenation, a parenthesised carrier, a
  package-level string const (resolved across the package's files, chains included), a
  one-argument wrapper around such text (a rebinder), or a LOCAL: a string binding in
  the enclosing function (`:=`, `var`, or a function-local `const`) whose value carries
  the static text. A one-argument call around the SQL is a wrapper, never a site
  (without this rule every statement counts twice: 40 / 20).
- A violation: (A) an `ids.New()` or `ids.NewWithPrefix(…)` call — resolved by the
  `internal/ids` import path, never by the package's name (an aliased import is still
  the minter) — anywhere in a site's value arguments (those AFTER the SQL argument; an
  inline slice literal included); (B) the argument at the `id` column's position —
  counted in `?` placeholders of the VALUES list from the SQL argument, literals
  skipped, the context argument no value — is an identifier that the enclosing function
  binds to `ids.New()` (a short var decl, a `var`, or an assignment, ANYWHERE in the
  function, a later rebinding included: conservative by design); (C) anywhere in the
  walked tree, an `events.Event` (by import path) whose `ID` is fed by `ids.New()` — a
  composite-literal key or an assignment to `.ID` of a carrier (a parameter or result
  typed `events.Event`, a binding whose initializer calls the `events` package or is a
  composite literal of it, a `var` of the type (declared or inferred), a copy; function
  literals included) — the carrier shape of every emit helper.
- Outside the walk — a code-review item, said plainly: an id that reaches a site's
  owning helper through a plain string parameter (the helper's callers are invisible to
  the walker), a same-package function that returns `ids.New()` (none exists today), and
  values that ride a named slice bound OUTSIDE the enclosing function (a parameter, a
  package var; a slice bound inside it is flagged conservatively by B). Also outside it:
  SQL kept in a package-level `var` or assembled by `fmt.Sprintf` (not a site — the
  latter's own call counts as a phantom one), the minter held as a function value
  (`newID := ids.New`), and an id written into a named slice by index.
- Anti-vacuity: at least 18 sites (today 20) AND a site seen in each of today's 18 files
  (the census lives in the test; a new site adds its file, a removed one is a refactor
  the guard makes visible) — a floor of 18 alone admits a walker blind to a whole
  two-site package (`internal/ops`, `internal/triage`). Measured: today 20 sites,
  exactly the 3 offenders; after the three fixes 20 sites, 0 violations (clause C silent
  on the entity `.ID = ids.New()` of the schedule and notify stores); a blind-spot-shape
  fixture: 16 caught, 3 silent (the honest limits), 1 entity-id shape silent.

**Spec deltas.** MODIFIED `integrations :: Notification router over the canonical
outbox` and `api-query :: Multiplexed SSE stream`: the round-1 text in behavioural
words (the law: every event a subscription can receive and every event the stream
carries is reached however or whenever written; the routing pass routes every
SUBSCRIBABLE one; the same-ms and clock-step windows are a separate ruling), one
scenario each, no Go symbol names; `server-ops` and `test-strategy` owe no delta.

## 3. Acceptance — pins and named mutants (zone: 16 files)

| Pin | Behaviour verified | Named mutant (must red) |
|---|---|---|
| P1 `TestNotifyIsoOutboxIdsMintOrdered` (`internal/server/it_notify_isolation_test.go`) | 64 consecutive `insertOutboxEv` ids strictly increasing in mint order, each 32 lower-case hex whose 12-hex prefix is a mint-time ms; all 64 carry ONE nonce (hex 12–24) with the counter (hex 24–32) running 1…64 — the sequencer's contract, the kill of M1b and M2 by construction rather than by the same-ms coin | `M1` `ids.New()` restored: 5 / 5 (1 − 1/64!). `M1b` `ids.NewEvent()` per insert: 20 / 20 (the counter clause). `M2` a fresh sequencer per call: 20 / 20 (18 by the nonce clause, 2 by mint order first) |
| P2 `TestNotifyRunLessUserBoundary` with the interleaving as a leg; the two sibling tests on the same sequencer | own → one pass → foreign → the test's pass: both events reach the channel layer with routing rows | `M1` again: the leg reds 4 / 5 (the strand itself; P1 is the deterministic kill) |
| P3 `TestPlaneWebhookNoteEventIdTimeOrdered` (`internal/tracker/plane_test.go`) | a comment webhook's `defect.updated` id is 32 hex with the delivery's ms as prefix and sorts above every row the harness wrote before | `M3` `ids.New()` restored in `defectNote`: 5 / 5 (1 − 120 000 / 2^48) |
| P4 `TestEmitAlarmIdTimeOrderedAndTailable` (`internal/live/alarm_id_test.go`) | an alarm's id is time-ordered; an id minted one ms after the write (wall clock) sorts above it; on a manager booted at the current max the alarm streams once and an event minted after it streams once | `M4` `ids.New()` restored in `EmitAlarm`: shape 5 / 5; the wall-clock clause 20 / 20; the tail leg alone a 99.4 % coin per trial (19 / 20 here) |
| P5 `TestRunPinEventIdTimeOrdered` (`internal/server/it_storage_analytics_test.go`) | the pin route's `testrun.pinned` id is time-ordered and an id minted one ms after the request sorts above it | `M5` `ids.New()` restored in `handleRunPin`: 5 / 5 |
| P6 `TestOutboxInsertSitesMintTimeOrderedIds` (`internal/ids/outbox_id_law_test.go`) | ≥ 18 sites, each census file seen, zero violations under A, B and C; every failure and log line names file and line | `MG1` `defectNote` → `ids.New()`: red. `MG2` `EmitAlarm`: red. `MG3` `handleRunPin`: red. `MG4` `seq.Next()` → `ids.New()` at the const-SQL site (`eventInsertTx`): red. `MG5` the walker skips `internal/server`: red (14 < 18; six census files unseen by name). `MG6` `defectNote` through `noteID := ids.New()`: red (B). `MG7` `e.ID = ids.New()` before an `emit` call (a closure's `events.Event` parameter): red (C). `MG8` a local `q :=` carrier with `ids.New()`: red. `MG9` an aliased `ids` import: red. `MG10` a `var`-declared carrier (`var ev events.Event`, or `var e = events.New(…)`) whose `.ID` takes `ids.New()`: red (C). `MG11` a composite literal fed by a local random id (`events.Event{ID: noteID}`): red (C, "names a local bound"). `MG12` a carrier initialized from a composite literal (`ev := events.Event{…}`): red (C). `MG13` a non-converging carrier fixed point: the bound fails fast at 60 s |

| P7 `TestMigrationOutboxRandomIdRepairSQLite` / `…Postgres` (`internal/db/migrations/outbox_random_id_repair_test.go`, new; the `virtual_project_space_backfill_test.go` shape: seed at schema 60, apply 00061 ALONE; Postgres when docker is usable) | seeded: a far-above random id (`fe…`), a band id inside the band the constant `'02'` would miss (`01ff…`: above every id mintable before 2039-07, below `'02'`), a genuine row minted now (`ids.NewEvent()`), an older genuine row, a genuine-shaped row an hour old whose `created_at` is that instant in seconds (the guard keeps it: a stamp that is not a millisecond count never deletes a genuine row), a `00…` and an `01 0a…` low random row, the notify cursor at the far-random id, the triage and tracker cursors at sequencer values. After 00061: both high random rows are gone; the two genuine rows, the seconds-stamped row and the two low rows stay; the notify cursor is the row minted now (the newest genuine id), its `updated_at` unchanged; the triage and tracker cursors unchanged; a later genuine subscribable row is routed by a fresh pass and streamed by a live manager booted after the repair; a seed holding only the high random rows leaves the cursor empty (with the low rows present it is the newest of them); a SECOND seed, the same cast plus a genuine row whose id prefix and `created_at` are BOTH now + 2 days: after 00061 that row survives (no clock is read), both high random rows are gone, and the cursor and a manager booted after the repair come to rest at that row — the newest remaining id — so a later event minted at the true time, below that position, is not carried until the clock passes it (stated: the price of never removing a genuine row); a THIRD seed, the first seed's cast with the notify cursor at a HEALTHY TRAILING position (the older genuine row; the row minted now pending above it): after 00061 the cursor is UNCHANGED — that trailing id, `updated_at` untouched — the pending row is replayed once to a client resuming from that position and routed by a fresh pass exactly once, and the next row is routed once and streamed by a manager booted after the repair (which waters at the newest retained row); a stream open across the repair, its last event id a removed one, receives nothing after it reconnects either — both clients re-send that id — until a reload opens a fresh stream without it (stated; D3 is returned) | `M-R1` the DELETE removed: red (the random rows stay; the manager's boot cursor is the far one, the later event is not streamed). `M-R2` the cursor reset removed: red (the later event is not routed). `M-R3` the bound loosened to `'0'` (every row deleted, the genuine ones too): red; tightened to `'ff'` (nothing deleted): red. `M-R4` `created_at + 86400000` replaced by the constant `'02'`: red (the band row survives; the manager's boot cursor is it). `M-R5` the boot-clock bound put back in place of the per-row one: red on the second seed (the row two days ahead is deleted; the cursor and the manager come to rest on the row minted now instead). `M-R6` the guard `created_at >= 1000000000000` removed: red (the seconds-stamped genuine row is deleted). `M-R7` the condition `AND last_event_id > COALESCE((SELECT MAX(id) FROM event_outbox), '')` dropped from (b): red on the third seed, both twins (the cursor jumps to the newest row; the pending row is routed 0 times) |
Each mutant: a scratch edit through the devtool, restored after; `internal/notify` untouched, its tests green.

## 4. Returned to the queue (an owner ruling: a tail order monotonic by construction)

The residual windows of every id-ordered consumer (notify, triage, tracker, live), for
every time-ordered writer: (a) the same-millisecond suffix inversion — deterministic
`hi` routed / `lo` stranded; back-to-back `ids.NewEvent()` pairs invert 1 001 / 1 999;
(b) a backward clock step of 50 ms strands 5 / 5 events until the clock catches up
(several instances: the lagging one). The batch limit is not a window (783 vs 999 / 1
000). Closing them needs a commit-ordered sequence column or a cursor grace period — a
ruling, not this change.

## 5. The repair — installations that already hold random-id rows (the owner's ruling)

The fix stops new damage only. An install that accumulated random-id rows before it stays broken after it: `(*live.Manager).pruneOutbox` keeps the newest rows by id and 99.2 % of random ids sort above every time-ordered id until about 2039, so they are never pruned and genuine rows are pruned around them; `(*live.Manager).initCursor` seeds from `MAX(id)` and the notify cursor stays persisted at a random value — the stream is silent and nothing is routed; a run pinned or unpinned before the upgrade keeps its run-scoped `MAX(id)` marker (`(*query.Service).TestRunETag`, the tree-cache clock) frozen. The demo is not affected (about 5 000 outbox rows (a live count: 5 035 at the lane's measure, 4 290 at the round-3 review), none with an id more than a day above the moment it was written (measured at the review against the repairing clock's next day — 0 rows, every id time-ordered, so the two bounds coincide; the newest row's prefix decodes to 2026-12-15 12:10 UTC), the notify cursor empty); an `:edge` install or a long-lived development database is.

**Section 5 — the repair (`internal/db/migrations/00061_outbox_random_id_repair.sqlite.sql` and `.postgres.sql`, the house's dialect-split twins — `(*db).migrations` hides the other dialect's file from goose; precedents 00043 to 00055; no schema change, `dev sqlc` regenerates nothing; `sqlc.yaml`'s schema list gains the SQLite twin's line — the chain's rule, `TestSqlcSchemaListIsTheSQLiteView` is red until it does — and the two 00060 pins' `provider.Up(ctx)` become `provider.UpTo(ctx, 60)` (`internal/db/plugin_rules_test.go`, the 00059 pins' own-top convention; both pins read 61 otherwise); and the five vintage upgrade pins (`TestUpgrade00055TypedFpColumns`, `TestUpgrade00055MidFileCrashResumes`, `TestUpgrade00056OverrideData`, `TestUpgrade00057MidFileCrashResumes`, `TestUpgrade00058MidFileCrashResumes` — `upgrade_00055_test.go`, `upgrade_00057_test.go`, `upgrade_00058_test.go`) read up to their own top (`UpTo(ctx, 55)`, `(55)`, `(57)`, `(57)`, `(58)`; the 00056 pin's top is 57: "00055→00056→00057 over real override data") for the same reason a second time over: a hand-built old-shape database never had `event_outbox`, so 00061 cannot apply to it, and a pin's chain ends at its own top).** The bound is per row and clock-free — the repairing instance's boot clock never enters it (a board without a clock chip, a restored VM or a container before time sync would otherwise put the bound far too low and delete every genuine row newer than it, irreversibly): each row is compared with its OWN `created_at`, which every writer stamps in milliseconds from the same wall-clock read as its id prefix — all 20 insert sites checked (`events.New` reads the id and the stamp in one literal; the rest use a `nowMillis()`-style read beside the mint, or a `now` captured earlier in the same request or transaction (milliseconds at most)); the column is `BIGINT NOT NULL`, no default, no later change; a live count of the demo database holds 4 916 rows in ms (4 328 at the round-4 review — a retention-pruned table), none below 10^12, none zero — no legacy unit.
- Statement (a), both twins: delete the `event_outbox` rows whose id is at or above the 48-bit hex of `created_at + 86400000` — SQLite `printf('%012llx', created_at + 86400000)`, Postgres `lpad(to_hex(created_at + 86400000), 12, '0')` — guarded by `created_at >= 1000000000000` (a millisecond count is since 2001-09-09): a NULL is impossible by the schema, and a non-millisecond stamp — from no known writer — can then never delete a genuine row, at the price of leaving a random row carrying such a stamp alone.
- Statement (b), after it, both twins: where `notify_consumer.last_event_id` (id 1) is ABOVE the newest remaining id — `> COALESCE((SELECT MAX(id) FROM event_outbox), '')` — set it to that newest remaining id; empty when none remains; `updated_at` untouched. Clock-free too: a genuine position is never above the newest retained row (retention prunes the oldest first), so "above the newest remaining" means exactly "pointed at a removed row"; clamping a cursor whose row was removed for another reason is harmless — no future id lies between the two values.
- No replay: events stranded below the old cursor are not re-sent — the owner's call, so that no flood of stale notifications follows. The triage and tracker cursors are sequencer-minted and never poisoned: untouched. The Down is a no-op statement (`SELECT 1`) in each twin. The repair runs once: a pre-fix build writing to the same database afterwards (a rollback, a second instance on a shared Postgres) re-poisons it, and nothing repairs it again.
- One edge, with numbers: a random id less than a day above its own row's `created_at` survives — 86 400 000 / 2^48 ≈ 3 in 10 million per random row — and sorts below the next day's genuine ids, so it cannot hold a cursor for more than a day. The former second edge is gone: a genuine row survives whatever any clock says, save one written across a clock step of more than a day inside the request that wrote it (its created_at read before the step, its id minted after: the milliseconds of one step, rows written before the upgrade only) — and a genuine row a clock wrote ahead, kept, is the newest id: it holds the stream and the router until the clock passes it, the state that clock had already produced before the upgrade. The repair removes what an identifier proves random, never an event.
- Open clients — D3, RETURNED to `fix-live-stream-resume-reset` (opened in parallel; this change does not touch the resume path): a stream that stayed open across the repair, its last event id a removed random one, receives nothing after it reconnects either, until a reload opens a fresh stream without that id — no reset (`CheckResumeWindow` resets only below the oldest retained id), nothing to replay (`Replay` finds no id above it), and the live loop drops every frame at or below the subscriber's position. The cure rests on an older defect: the server sends the reset as the event `resume` with a `reset` action (`ResumeResetFrame`, pinned so by `it_live_test.go`) while both clients listen for `resume:reset` (`web/src/stores/live.ts`, `internal/tui/sse.go`).
