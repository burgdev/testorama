# Tasks — fix-outbox-random-id-strand

Section 0 records the spec lane's measures on base `47286b8e` (clone
`~/.tmp-ci/notify-strand-spec`, logs `~/.tmp-ci/notify-strand-spec-logs/`).
Sections 1 to 5 open ONLY after spec approval. Always export
`TMPDIR="$HOME/.tmp-ci"`, run every Go test through `./devtool test <Focus>
'<pkg> -count=N>'` (it wraps `scripts/compile-slot.sh`,
`GOFLAGS=-p=4 GOMAXPROCS=4` and `-race`; never a nested compile slot, never
a raw `go test`), keep edits inside the 18-file zone map (five new files; `sqlc.yaml` gains one schema-list line, `internal/db/plugin_rules_test.go` two `UpTo(ctx, 60)` and the five vintage upgrade pins of `upgrade_00055_test.go`, `upgrade_00057_test.go`, `upgrade_00058_test.go` their own top per 6.1;
zero edits under `web/src/` and `internal/notify/`; under
`internal/db/migrations/` only the three new files of section 6), and never
propose a skip, a sleep, a retry or a widened deadline.

## 0. Measure & Spec (done on base `47286b8e`)

- [x] 0.1 Run the scratch probe `TestZZStrandProbe` (untracked, removed
      before the commit; `06-probe-run5.log`):
      `./devtool test 'TestZZStrandProbe' './internal/notify -count=1 -v'` —
      the mechanism, the forced interleaving (random 983 / 2 000, sequencer
      0 / 2 000), the tracker note (992 / 1 000 poisoned; `ids.NewEvent()`
      0 / 1 000), the same-ms coin, the batch limit (783 vs 999 / 1 000),
      the 50 ms clock step (5 / 5), the triage sibling (2 → 0), the live
      `MAX(id)` watermark (990 / 1 000).
- [x] 0.2 Enumerate every production `event_outbox` writer and its id
      source (20 INSERT sites; three random: `(*tracker.Plane).defectNote`,
      `live.EmitAlarm`, `(*Server).handleRunPin`) — the proposal's table.
- [x] 0.3 Validate the fix candidates and the pins as scratch edits
      (reverted): the 4 server cells with the env sequencer and the P2 leg
      — `./devtool test '^(TestNotifyIsoOutboxIdsMintOrdered|TestNotifyRunLessUserBoundary|TestNotifyMachineAudienceDeliveryBoundary|TestNotifySelfSubProjectAuthorization)$' './internal/server -count=10'`
      green (`11-scratch-server-fix-count10.log`); P3 —
      `./devtool test '^TestPlaneWebhook' './internal/tracker -count=3'`
      green (`10-scratch-tracker-fix.log`); P4 —
      `./devtool test '^TestEmitAlarmIdTimeOrderedAndTailable$' './internal/live -count=5'`
      green (`24-scratch-live-fix.log`); P5 with `TestRunPinUnpinAPI` —
      `./devtool test '^(TestRunPinEventIdTimeOrdered|TestRunPinUnpinAPI)$' './internal/server -count=3'`
      green (`25-scratch-server-pin-fix.log`).
- [x] 0.4 Measure the static guard as a scratch test (reverted): today's
      tree, whole-module walk, 20 sites in 18 files all under `internal/`
      (0 under `cmd/`, `plugins/`, `examples/`), exactly the 3 offenders
      (`21`/`50-guard-baseline-today.log`); after the three fixes 20 sites,
      0 violations (`22`/`51-guard-after-fix.log`); a blind-spot-shape fixture: 16
      caught, 3 silent (the honest limits), 1 entity-id shape correctly
      silent (`52-guard2-fixture.log`); the mutants — `MG1`, `MG2`, `MG3`
      red naming their site, `MG4` red at the const-SQL site, `MG5` red
      (14 < 18 and six census files unseen by name), `MG6` red through
      clause B, `MG7` red through clause C (once function literals count
      as carriers), `MG8` red through the local carrier, `MG9` red through
      the aliased import (`23`, `53-guard*-mutant-*.log`); the writer
      mutants — `M1` reds P1 5 / 5 and the P2 leg 4 / 5, `M1b` P1 20 / 20 by
      the counter clause, `M2` P1 20 / 20 by the nonce clause, `M3` P3
      5 / 5, `M4` shape 5 / 5 + wall-clock clause 20 / 20 + tail leg alone
      20 / 20, `M5` 5 / 5 (`12`–`15`, `26`–`29`, `60`–`62-*.log`).
- [x] 0.5 Assemble both deltas through the rooted
      `~/.tmp-ci/notify-strand-spec-logs/build-deltas.py` — the round-1 D1
      text for the four `*_ADD` constants (`--check --root` exit 0, zero
      `CHECK FAILED`, zero lost words; `40`–`42`, `33-gate-deltas.log`);
      `openspec validate fix-outbox-random-id-strand --strict`,
      `bash scripts/check-vocabulary.sh`, `bash scripts/check-org-scope.sh`,
      `./devtool typos`; A4 (`design.md` 120 lines or fewer, zero `file:line`
      citations).

## 1. Test mechanics (`internal/server/it_notify_isolation_test.go`)

- [x] 1.1 Add `evSeq *ids.EventSequencer` to `notifyIsoEnv`, minted ONCE in
      `bootNotifyIsoEnv` (`ids.NewEventSequencer()`); `insertOutboxEv` mints
      `evSeq.Next()` in place of `ids.New()` (one sequencer for the env,
      never one per call); update the helper's comment to state the law (the
      tail is id-ordered; the fixture mints in mint order as production does).
- [x] 1.2 Add P1 `TestNotifyIsoOutboxIdsMintOrdered` (parallel-safe, on its
      own env): 64 `insertOutboxEv` calls; assert every id is 32 lower-case
      hex, its first 12 hex chars decode to a unix ms within one day of
      `time.Now()`, `ids[i] < ids[i+1]` for every adjacent pair, all 64 carry
      ONE nonce (hex chars 12 to 24) and the counter (hex chars 24 to 32)
      runs `00000001` to `00000040` — the sequencer's contract, which kills
      `M1b` and `M2` by construction rather than by the same-ms coin.
- [x] 1.3 Make the interleaving a leg of P2 `TestNotifyRunLessUserBoundary`:
      insert `own`, run `n.passRouter` waiting for `own`'s routing row (the
      registry's pass stand-in), insert `foreign`, run the test's pass;
      keep both per-event assertions and the 5 s wait. Leave
      `TestNotifyMachineAudienceDeliveryBoundary` and
      `TestNotifySelfSubProjectAuthorization` on the same sequencer.

## 2. The tracker note (`internal/tracker/webhook.go`, `internal/tracker/plane_test.go`)

- [x] 2.1 In `(*Plane).defectNote`, mint the `defect.updated` id with
      `ids.NewEvent()` instead of `ids.New()`; keep `now` for `created_at`
      and the `triage` row; update the doc comment (the id is time-ordered
      because the notify router tails by id and the cursor is the last
      routed id).
- [x] 2.2 Add P3 `TestPlaneWebhookNoteEventIdTimeOrdered` on
      `newPlaneHarness(t, newGHStub())`: transition the defect to known,
      `step`, deliver the comment webhook (`"d-note-id"`, `"whsec_test"`),
      read the `defect.updated` row's id; assert 32 lower-case hex, the
      12-hex prefix decodes to a unix ms within one minute of `time.Now()`,
      and the id sorts above `MAX(id)` of every outbox row the harness
      wrote before the note.

## 3. The alarms and the pin events (`internal/live/alarm.go`, `internal/live/alarm_id_test.go`, `internal/server/routes_storage.go`, `internal/server/it_storage_analytics_test.go`)

- [x] 3.1 In `live.EmitAlarm`, mint the id with `ids.NewEvent()` instead of
      `ids.New()`; update the doc comment (the live tail waters at the
      greatest id: a random id silences every later event).
- [x] 3.2 In `(*Server).handleRunPin`, mint the `testrun.pinned` /
      `testrun.unpinned` id with `ids.NewEvent()` instead of `ids.New()`;
      update the comment beside the insert.
- [x] 3.3 Add P4 `TestEmitAlarmIdTimeOrderedAndTailable`
      (`internal/live/alarm_id_test.go`, new, package `live`): on
      `bootTailDB`, `New(d, Options{PollInterval: time.Hour})`,
      `Subscribe([]string{"*"}, "")`, `initCursor`; `EmitAlarm` an alarm;
      assert its row id is 32 lower-case hex whose 12-hex prefix is a unix
      ms within one minute of the write, and that an id whose prefix is
      `time.Now().UnixMilli()+1` and whose suffix is `1` sorts above it;
      `pollOnce` → the alarm streams exactly once; insert a visible row
      with an id whose prefix is `time.Now().UnixMilli()+2` (suffix `1`);
      `pollOnce` → it streams exactly once.
- [x] 3.4 Add P5 `TestRunPinEventIdTimeOrdered`
      (`internal/server/it_storage_analytics_test.go`): `newObsEnv(t, nil)`,
      `seedUsageWorld`, a `testruns:write` key on project `pa`; POST
      `/api/v1/projects/pa/testruns/L-pa/pin`; read the `testrun.pinned`
      row's id; assert 32 lower-case hex, the 12-hex prefix is a unix ms
      within one minute of the request, and an id whose prefix is
      `time.Now().UnixMilli()+1` (suffix `1`) sorts above it.

## 4. The law as a static guard (`internal/ids/outbox_id_law_test.go`, new)

- [x] 4.1 Add P6 `TestOutboxInsertSitesMintTimeOrderedIds` (package
      `ids_test`; the `internal/testutil/cienv` walk): `repoRoot` up to
      `go.mod`; every non-test `.go` file of the module — every top-level
      directory, `_`-prefixed, `testdata`, `node_modules` and `web/`
      skipped; one parse per package directory; package-level string consts
      resolved across the directory (chains included). A SITE is a call with
      two or more arguments of which one carries the static text `INSERT
      INTO event_outbox` — a literal, a `+` concatenation, parentheses, a
      package const, a one-argument wrapper around such text (a rebinder; a
      one-argument call around the SQL alone is a wrapper, never a site),
      or a LOCAL string binding of the enclosing function (`:=`, `var`, a
      function-local `const`). A VIOLATION is (A) `ids.New()` or
      `ids.NewWithPrefix(…)` — resolved by the `internal/ids` import path,
      an aliased import included — anywhere in the site's value arguments
      (after the SQL argument; an inline slice literal included); (B) the
      argument at the `id` column's placeholder — counted in `?` of the
      VALUES list, literals skipped, the context argument no value — naming
      a local the enclosing function binds to `ids.New()` anywhere (a later
      rebinding included: conservative by design); (C) an `events.Event` (by
      import path) whose `ID` is fed by `ids.New()` — a composite-literal
      key or an assignment to `.ID` of a carrier (a parameter or result
      typed `events.Event`, a binding whose initializer calls the `events` package or is a composite literal of it, a `var` of the type (declared or inferred), a copy; function literals included). `minOutboxInsertSites = 18` AND
      `outboxCensus` naming today's 18 files, a site seen in each; every
      failure and the log line name file and line. The walk runs behind a
      termination bound (60 s) in the test: a non-converging carrier fixed
      point fails fast instead of hanging the package.
- [x] 4.2 Run it on the fixed tree: 20 sites in 18 files, 0 violations.

## 5. Mutation verification & lane gates

- [x] 5.1 Verify each named mutant as a scratch edit, restoring the source
      after each: `M1`, `M1b`, `M2` (`insertOutboxEv`), `M3` (`defectNote`),
      `M4` (`EmitAlarm`), `M5` (`handleRunPin`), `MG1`–`MG9` (the guard:
      the three writers, the const-SQL site, a walker blind to
      `internal/server`, the named-local shape, `e.ID = ids.New()` before an
      `emit` call, a local `q :=` carrier, an aliased `ids` import; the
      fix round's `MG10` a `var`-declared carrier, `MG11` a composite
      literal fed by a local random id, `MG12` a carrier initialized from
      a composite literal — each red by clause C — and `MG13` a
      non-converging carrier fixed point, which the bound fails fast).
- [x] 5.2 Run the focused cells through the devtool:
      - `./devtool test '^(TestNotifyIsoOutboxIdsMintOrdered|TestNotifyRunLessUserBoundary|TestNotifyMachineAudienceDeliveryBoundary|TestNotifySelfSubProjectAuthorization)$' './internal/server -count=20'`
      - `./devtool test '^TestPlaneWebhook' './internal/tracker -count=5'`
      - `./devtool test '^TestEmitAlarmIdTimeOrderedAndTailable$' './internal/live -count=5'`
      - `./devtool test '^(TestRunPinEventIdTimeOrdered|TestRunPinUnpinAPI)$' './internal/server -count=5'`
      - `./devtool test 'TestOutboxInsertSitesMintTimeOrderedIds' './internal/ids -count=1'`
      - `./devtool test '.' './internal/notify -count=1'` (the untouched
        router package stays green)
- [x] 5.3 Gates, once at the end: `./devtool lint`; `openspec validate
      fix-outbox-random-id-strand --strict`;
      `python3 ~/.tmp-ci/notify-strand-spec-logs/build-deltas.py --check --root .`;
      `bash scripts/check-vocabulary.sh`; `bash scripts/check-org-scope.sh`;
      `./devtool typos`; confirm an empty diff under `web/src/` and
      `internal/notify/`, and that the diff under `internal/db/migrations/`
      is the three new files of section 6 (`./devtool sqlc` regenerates
      nothing: its diff is empty).

## 6. The repair (`internal/db/migrations/00061_outbox_random_id_repair.sqlite.sql`, `internal/db/migrations/00061_outbox_random_id_repair.postgres.sql`, `internal/db/migrations/outbox_random_id_repair_test.go`)

- [x] 6.1 Add the dialect-split twins `00061_outbox_random_id_repair.sqlite.sql`
      and `00061_outbox_random_id_repair.postgres.sql` (the house form:
      `(*db).migrations` hides the other dialect's twin from goose;
      precedents 00043 to 00055; goose's default transaction; the header
      comment carries the change's name, the ruling, the two edges and the
      no-replay default). The bound B is the 48-bit hexadecimal of
      now_ms + 86400000, twelve lower-case digits: SQLite
      `printf('%012llx', CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER) + 86400000)`;
      Postgres `lpad(to_hex((extract(epoch FROM now()) * 1000)::bigint + 86400000), 12, '0')`.
      Statement (a) in both: `DELETE FROM event_outbox WHERE id >= B;`.
      Statement (b), after it, in both: `UPDATE notify_consumer SET
      last_event_id = COALESCE((SELECT MAX(id) FROM event_outbox), '')
      WHERE id = 1 AND last_event_id >= B;` — `updated_at` untouched.
      `-- +goose Down` in each twin is the no-op `SELECT 1;` (a data repair
      has nothing to undo; the chain's up/down/up cycle runs every Down). Append `"internal/db/migrations/00061_outbox_random_id_repair.sqlite.sql"` to `sqlc.yaml`'s schema list after the 00060 line (`TestSqlcSchemaListIsTheSQLiteView` is red until it does), and change the two `provider.Up(ctx)` of the 00060 pins (`internal/db/plugin_rules_test.go`) to `provider.UpTo(ctx, 60)` — with 00061 in the chain both read 61 and red. The same convention, a second time over, for the five vintage upgrade pins, whose hand-built old-shape databases never had `event_outbox` (00061 cannot apply to them): `internal/db/upgrade_00055_test.go` — `provider.Up(ctx)` → `provider.UpTo(ctx, 55)` in `TestUpgrade00055TypedFpColumns` and in `TestUpgrade00055MidFileCrashResumes`; `internal/db/upgrade_00057_test.go` — `UpTo(ctx, 57)` in `TestUpgrade00056OverrideData` (its own top: "00055→00056→00057 over real override data") and in `TestUpgrade00057MidFileCrashResumes`; `internal/db/upgrade_00058_test.go` — `UpTo(ctx, 58)` in `TestUpgrade00058MidFileCrashResumes`; one comment line above each site: the pin reads up to its own top.
- [x] 6.2 Add P7 `TestMigrationOutboxRandomIdRepairSQLite` and
      `TestMigrationOutboxRandomIdRepairPostgres`
      (`outbox_random_id_repair_test.go`, package `migrations_test`; the
      `virtual_project_space_backfill_test.go` shape): through
      `db.MigrationsFS(d.Dialect)` and `goose.NewProvider`, `UpTo(ctx, 60)`;
      seed at schema 60 — a far-above random id (`fe…`), a band id inside the band the constant `'02'` would miss (`01ff` then any digits: above every id mintable before 2039-07, below `'02'`), a genuine row minted now with
      `ids.NewEvent()`, an older genuine row, a `00…` and an `01 0a…` low
      random row, `notify_consumer.last_event_id` at the far-random id, the
      triage and tracker cursors at sequencer-minted values; `UpTo(ctx, 61)`
      — 00061 ALONE; then assert: both high random rows are gone; the
      genuine rows and the two low rows stay; the notify cursor is the
      newest genuine id with its `updated_at` unchanged; the triage and
      tracker cursors unchanged; insert a later `ids.NewEvent()` subscribable
      row and assert a fresh `(*notify.Router).Pass` routes it (an audit row
      for it) and a `(*live.Manager)` booted after the repair
      (`initCursor`, one `pollOnce`) streams it; a second run seeded with the high random rows alone leaves the cursor empty (with the low rows too, the cursor is the newest low row); the note that a client whose
      Last-Event-ID was a removed id resumes to nothing until it reloads
      rides as a comment. The Postgres twin runs the same gate on a
      disposable container and skips when docker is unusable (the
      precedent's own skip).
- [x] 6.3 Verify the mutants as scratch edits of the twins, restoring them
      after each: `M-R1` the DELETE removed; `M-R2` the cursor reset
      removed; `M-R3` the bound loosened to `'0'` and tightened to `'ff'`;
      `M-R4` the clock bound replaced by the constant `'02'` (the band row
      survives; the manager's boot cursor or the routing leg shows it).
- [x] 6.4 Run the cells through the devtool:
      - `./devtool test '^TestMigrationOutboxRandomIdRepair' './internal/db/migrations -count=1'`
      - `./devtool test '^TestMigrationUpDownUpCycle$' './internal/db -count=1'`
        (the chain round trip with the new files' Down)
      - `./devtool test '^TestSqlcSchemaListIsTheSQLiteView$' './internal/db -count=1'`
      - `./devtool test '^TestUpgrade00060PluginRules' './internal/db -count=1'`
        (both engines: SQLite always, Postgres when docker is usable)
      - `./devtool test '^(TestUpgrade00055TypedFpColumns|TestUpgrade00055MidFileCrashResumes|TestUpgrade00056OverrideData|TestUpgrade00057MidFileCrashResumes|TestUpgrade00058MidFileCrashResumes)$' './internal/db -count=1'`
        (the five vintage pins, at their own top)
      - `./devtool test '.' './internal/db -count=1'` and
        `./devtool test '.' './internal/db/migrations -count=1'` (the whole
        packages under `-race`: the chain's up/down/up cycle included)
      - `./devtool sqlc` (regenerates nothing: the diff is empty)
      - `./devtool test '.' './internal/notify -count=1'` and
        `./devtool test '.' './internal/live -count=1'` (the untouched
        router and live packages stay green)

## 7. The clock-free bound (the Opus re-confirmation's D2; section 5 as re-ruled — the twins, the pin and the mutants change; 6.x above is the landed record of the boot-clock shape)

- [x] 7.1 Rewrite the two statements of each twin (`00061_outbox_random_id_repair.sqlite.sql`, `.postgres.sql`) and their headers to the per-row, clock-free bound of design section 5: statement (a) `DELETE FROM event_outbox WHERE id >= B(row) AND created_at >= 1000000000000;` with B(row) the 48-bit hex of the row's own `created_at + 86400000` — SQLite `printf('%012llx', created_at + 86400000)`, Postgres `lpad(to_hex(created_at + 86400000), 12, '0')`; statement (b), after it, `UPDATE notify_consumer SET last_event_id = COALESCE((SELECT MAX(id) FROM event_outbox), '') WHERE id = 1 AND last_event_id > COALESCE((SELECT MAX(id) FROM event_outbox), '');` — `updated_at` untouched. No clock is read anywhere. The header keeps the house comment style and carries the reason (the repairing instance's boot clock must never decide what is deleted), the one edge, the no-replay default, and that the repair runs once; the former edge (2), the per-statement `now` paragraph and the `CAST` truncation paragraph go. The Down stays `SELECT 1;`.
- [x] 7.2 Extend P7 (`internal/db/migrations/outbox_random_id_repair_test.go`): (i) the first seed keeps every seed and assertion of 6.2 and gains a genuine-shaped row an hour old whose `created_at` is that instant in SECONDS (hand-built) — assert it survives; (ii) add a SECOND seed after the empty-cursor seeds — the same cast plus a genuine row whose id prefix and `created_at` are BOTH now + 2 days (hand-built: the 48-bit hex of that instant as the prefix, that instant as `created_at`), the notify cursor at the far-random id — and assert: that row survives, both high random rows are gone, the other genuine and low rows stay, the notify cursor is that row's id with `updated_at` untouched, and a live manager booted after the repair comes to rest at it (its max id is that row); a comment states that a later event minted at the true time is below that position and is not carried (no assertion); the stated-not-repaired client note becomes the D3 wording (a stream open across the repair, its last event id a removed one, receives nothing after it reconnects either, until a reload — returned to `fix-live-stream-resume-reset`).
- [x] 7.3 Verify the mutants as scratch edits of the twins, restoring them after each: `M-R1` the DELETE removed; `M-R2` the cursor reset removed; `M-R3` `created_at + 86400000` loosened to `'0'` and tightened to `'ff'`; `M-R4` `created_at + 86400000` replaced by the constant `'02'`; `M-R5` NEW — the boot-clock bound put back in place of the per-row one (`printf('%012llx', CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER) + 86400000)` on SQLite, `lpad(to_hex((extract(epoch FROM now()) * 1000)::bigint + 86400000), 12, '0')` on Postgres): red on the second seed, because the row two days ahead is deleted. `M-R6` NEW — the guard `AND created_at >= 1000000000000` removed from the DELETE (both twins): red, because the seconds-stamped genuine row is deleted.
- [x] 7.4 Run the cells through the devtool:
      - `./devtool test '^TestMigrationOutboxRandomIdRepair' './internal/db/migrations -count=1'` (both engines)
      - `./devtool test '^(TestUpgrade00055TypedFpColumns|TestUpgrade00055MidFileCrashResumes|TestUpgrade00056OverrideData|TestUpgrade00057MidFileCrashResumes|TestUpgrade00058MidFileCrashResumes)$' './internal/db -count=1'`
      - `./devtool test '^(TestSqlcSchemaListIsTheSQLiteView|TestMigrationUpDownUpCycle)$|^TestUpgrade00060PluginRules' './internal/db -count=1'`
      - `./devtool test '.' './internal/db -count=1'` and `./devtool test '.' './internal/db/migrations -count=1'` (the whole packages under `-race`)
      - `./devtool sqlc` (regenerates nothing), then `./devtool lint` once at the end

## 8. The healthy trailing cursor (the round-4 code review's X-R7; the master's ruling — statement (b)'s condition is what keeps the repair a repair, so it is pinned)

- [x] 8.1 P7 (`internal/db/migrations/outbox_random_id_repair_test.go`) gains a THIRD seed, after the second: `DownTo(ctx, 60)`, clear the outbox, the first seed's cast with the notify cursor at the older genuine row (a trailing position, the row minted now pending above it), `UpTo(ctx, 61)`; assert the high rows are gone, the cursor UNCHANGED (that trailing id, `updated_at` untouched), the pending row replayed exactly once to a client resuming from the trailing position (`(*live.Manager).Replay`), a manager booted after the repair resting at the newest retained row, a fresh pass routing the pending row exactly once, and the next row routed exactly once and streamed (its exactly-once streaming is the first seed's check). Mutant `M-R7`: the condition `AND last_event_id > COALESCE((SELECT MAX(id) FROM event_outbox), '')` dropped from (b) — `WHERE id = 1;` — in each twin: red on the third seed alone (the cursor jumps to the newest row; the pending row is routed 0 times); a plain edit, no block comment after the semicolon (goose's parser reads one as an unfinished statement); both twins, restored byte-exactly, re-pass.
- [x] 8.2 The gates: `./devtool test '^TestMigrationOutboxRandomIdRepair' './internal/db/migrations -count=1'` (both engines); the five vintage pins by name; `TestSqlcSchemaListIsTheSQLiteView`, `TestUpgrade00060PluginRules` on both engines and `TestMigrationUpDownUpCycle`; `./devtool test '.' './internal/db/migrations -count=1'`; `./devtool lint` once at the end; the assembler's `--check --root`; `openspec validate fix-outbox-random-id-strand --strict`; `bash scripts/check-vocabulary.sh`; `bash scripts/check-org-scope.sh`; `./devtool typos`. The folds ride: F1 (both twins' headers: writers stamp `created_at` in one literal, in a read beside the mint, or in a now captured earlier in the same request or transaction — milliseconds apart at most), F2 (the SQLite twin's guard sentence qualified for a non-numeric TEXT or BLOB value in that non-strict column), F3 (7.4's regex, which matched the SQLite 00060 pin only).

