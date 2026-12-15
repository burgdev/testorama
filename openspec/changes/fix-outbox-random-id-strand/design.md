# Design — fix-outbox-random-id-strand

Measured on base `47286b8e` (`~/.tmp-ci/notify-strand-spec-logs/`). Zero
edits under `web/src` (A18: code review alone), zero migrations, zero change
to the notify router, the live tail, their queries or their cursors. Code
cited by symbol only (A4).

## 1. Measure and root cause

- `(*notify.Store).Tail` is id-ordered (`id > cursor ORDER BY id`) and
  `(*notify.Router).Pass` sets the cursor to the LAST ROUTED id;
  `(*live.Manager)` waters its tail at `MAX(id)` and never returns below
  it. An id-ordered tail never returns to an id below its cursor.
- Three writers minted `ids.New()` (random hex): the tracker note
  (`defect.updated`, subscribable: routed once, it poisons the notify
  cursor for every later event, 992 / 1 000), the ops alarms and the run
  pin events (not subscribable, but the live tail's watermark: 990 / 1 000
  silence the stream). The CI red was the symptom: the fixture minted the
  same ids and the registry's pass between its two inserts stranded the
  second event one run in two (983 / 2 000).
- One `ids.EventSequencer` per env strands 0 / 2 000 — monotonic in mint
  order inside one millisecond, where `ids.NewEvent()` alone is a coin flip (1 001 / 1 999).

## 2. Fix shape

**Section 1 — test mechanics (`internal/server/it_notify_isolation_test.go`).**
`notifyIsoEnv` gains `evSeq *ids.EventSequencer`, minted ONCE in
`bootNotifyIsoEnv`; `insertOutboxEv` mints `evSeq.Next()` (a sequencer per
call is the coin again). The flaking test runs the interleaving as a leg:
own insert, one pass (the registry's stand-in), foreign insert, the test's
pass. Per-event assertions and the 5 s wait stay; nothing is skipped,
retried or slept.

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
  `_`-prefixed, `testdata`, `node_modules` and `web/` skipped); each package
  directory parsed once; the walk runs behind a termination bound (60 s; it
  takes under two) so a non-converging carrier fixed point fails fast
  instead of hanging the package. Measured: 20 sites in 18 files, all under
  `internal/`; 0 under `cmd/`, `plugins/`, `examples/`.
- A site: a call with two or more arguments of which one carries the static
  text `INSERT INTO event_outbox` — a string literal, a `+` concatenation, a
  parenthesised carrier, a package-level string const (resolved across the
  package's files, chains included), a one-argument wrapper around such text
  (a rebinder), or a LOCAL: a string binding in the enclosing function
  (`:=`, `var`, or a function-local `const`) whose value carries the static
  text. A one-argument call around the SQL is a wrapper, never a site
  (without this rule every statement counts twice: 40 / 20).
- A violation: (A) an `ids.New()` or `ids.NewWithPrefix(…)` call — resolved
  by the `internal/ids` import path, never by the package's name (an aliased
  import is still the minter) — anywhere in a site's value arguments (those
  AFTER the SQL argument; an inline slice literal included); (B) the argument
  at the `id` column's position — counted in `?` placeholders of the VALUES
  list from the SQL argument, literals skipped, the context argument no
  value — is an identifier that the enclosing function binds to `ids.New()`
  (a short var decl, a `var`, or an assignment, ANYWHERE in the function, a
  later rebinding included: conservative by design); (C) anywhere in the
  walked tree, an `events.Event` (by import path) whose `ID` is fed by
  `ids.New()` — a composite-literal key or an assignment to `.ID` of a
  carrier (a parameter or result typed `events.Event`, a binding whose initializer calls the `events` package or is a composite literal of it, a `var` of the type (declared or inferred), a copy; function literals included) — the carrier shape of every emit helper.
- Outside the walk — a code-review item, said plainly: an id that reaches a
  site's owning helper through a plain string parameter (the helper's
  callers are invisible to the walker), a same-package function that returns
  `ids.New()` (none exists today), and values that ride a named slice bound
  OUTSIDE the enclosing function (a parameter, a package var; a slice bound
  inside it is flagged conservatively by B). Also outside it: SQL kept in a
  package-level `var` or assembled by `fmt.Sprintf` (not a site — the
  latter's own call counts as a phantom one), the minter held as a function
  value (`newID := ids.New`), and an id written into a named slice by index.
- Anti-vacuity: at least 18 sites (today 20) AND a site seen in each of
  today's 18 files (the census lives in the test; a new site adds its file,
  a removed one is a refactor the guard makes visible) — a floor of 18 alone
  admits a walker blind to a whole two-site package (`internal/ops`,
  `internal/triage`). Measured: today 20 sites, exactly the 3 offenders;
  after the three fixes 20 sites, 0 violations (clause C silent on the
  entity `.ID = ids.New()` of the schedule and notify stores); a blind-spot-shape
  fixture: 16 caught, 3 silent (the honest limits), 1 entity-id shape silent.

**Spec deltas.** MODIFIED `integrations :: Notification router over the canonical
outbox` and `api-query :: Multiplexed SSE stream`: the round-1 text in behavioural
words (the law: every event a subscription can receive and every event the stream
carries is reached however or whenever written; the routing pass routes every
SUBSCRIBABLE one; the same-ms and clock-step windows are a separate ruling), one
scenario each, no Go symbol names; `server-ops` and `test-strategy` owe no delta.

## 3. Acceptance — pins and named mutants (zone: 9 files)

| Pin | Behaviour verified | Named mutant (must red) |
|---|---|---|
| P1 `TestNotifyIsoOutboxIdsMintOrdered` (`internal/server/it_notify_isolation_test.go`) | 64 consecutive `insertOutboxEv` ids strictly increasing in mint order, each 32 lower-case hex whose 12-hex prefix is a mint-time ms; all 64 carry ONE nonce (hex 12–24) with the counter (hex 24–32) running 1…64 — the sequencer's contract, the kill of M1b and M2 by construction rather than by the same-ms coin | `M1` `ids.New()` restored: 5 / 5 (1 − 1/64!). `M1b` `ids.NewEvent()` per insert: 20 / 20 (the counter clause). `M2` a fresh sequencer per call: 20 / 20 (18 by the nonce clause, 2 by mint order first) |
| P2 `TestNotifyRunLessUserBoundary` with the interleaving as a leg; the two sibling tests on the same sequencer | own → one pass → foreign → the test's pass: both events reach the channel layer with routing rows | `M1` again: the leg reds 4 / 5 (the strand itself; P1 is the deterministic kill) |
| P3 `TestPlaneWebhookNoteEventIdTimeOrdered` (`internal/tracker/plane_test.go`) | a comment webhook's `defect.updated` id is 32 hex with the delivery's ms as prefix and sorts above every row the harness wrote before | `M3` `ids.New()` restored in `defectNote`: 5 / 5 (1 − 120 000 / 2^48) |
| P4 `TestEmitAlarmIdTimeOrderedAndTailable` (`internal/live/alarm_id_test.go`) | an alarm's id is time-ordered; an id minted one ms after the write (wall clock) sorts above it; on a manager booted at the current max the alarm streams once and an event minted after it streams once | `M4` `ids.New()` restored in `EmitAlarm`: shape 5 / 5; the wall-clock clause 20 / 20; the tail leg alone a 99.4 % coin per trial (19 / 20 here) |
| P5 `TestRunPinEventIdTimeOrdered` (`internal/server/it_storage_analytics_test.go`) | the pin route's `testrun.pinned` id is time-ordered and an id minted one ms after the request sorts above it | `M5` `ids.New()` restored in `handleRunPin`: 5 / 5 |
| P6 `TestOutboxInsertSitesMintTimeOrderedIds` (`internal/ids/outbox_id_law_test.go`) | ≥ 18 sites, each census file seen, zero violations under A, B and C; every failure and log line names file and line | `MG1` `defectNote` → `ids.New()`: red. `MG2` `EmitAlarm`: red. `MG3` `handleRunPin`: red. `MG4` `seq.Next()` → `ids.New()` at the const-SQL site (`eventInsertTx`): red. `MG5` the walker skips `internal/server`: red (14 < 18; six census files unseen by name). `MG6` `defectNote` through `noteID := ids.New()`: red (B). `MG7` `e.ID = ids.New()` before an `emit` call (a closure's `events.Event` parameter): red (C). `MG8` a local `q :=` carrier with `ids.New()`: red. `MG9` an aliased `ids` import: red. `MG10` a `var`-declared carrier (`var ev events.Event`, or `var e = events.New(…)`) whose `.ID` takes `ids.New()`: red (C). `MG11` a composite literal fed by a local random id (`events.Event{ID: noteID}`): red (C, "names a local bound"). `MG12` a carrier initialized from a composite literal (`ev := events.Event{…}`): red (C). `MG13` a non-converging carrier fixed point: the bound fails fast at 60 s |

Each mutant: a scratch edit through the devtool, restored after; `internal/notify` untouched, its tests green.

## 4. Returned to the queue (an owner ruling: a tail order monotonic by construction)

The residual windows of every id-ordered consumer (notify, triage, tracker,
live), for every time-ordered writer: (a) the same-millisecond suffix
inversion — deterministic `hi` routed / `lo` stranded; back-to-back
`ids.NewEvent()` pairs invert 1 001 / 1 999; (b) a backward clock step of
50 ms strands 5 / 5 events until the clock catches up (several instances:
the lagging one). The batch limit is not a window (783 vs 999 / 1 000).
Closing them needs a commit-ordered sequence column or a cursor grace
period — a ruling, not this change.
