# Proposal: fix-test-mechanics-batch-8

<change type="fix-test-mechanics" scope="triage, cmd/testorama, healthcheck, tests">Three test-mechanics items of one class in one change (A16): the re-triage lane's whole leaking class gets ONE drain in the environment it runs in, a resumable-upload e2e's kill is gated on the server's fact instead of the client's event, and the health check's address-before-certificate refusal order gets its one-row pin</change>

## Why

THE OWNER'S STANDING WORDS, carried verbatim: **"Fix the open issues first .."**
Their reading here: three items of one class — test flakes and races of
the test mechanics, found on `main`'s CI and in a landed change's
review — close together before anything new opens (A16: one proposal, a
section per item, one lane, one review, one landing). No product code
moves: `internal/triage`'s non-test files, `internal/healthcheck`'s
non-test files, `internal/commands` and `web/` are byte-identical to the
parent, so the change owes the code review alone (A18, its proof the
empty diff under those paths).

THE PARENT: `9140b5a7` (`main`). THE LOGS: `/home/tobias/.tmp-ci/mech8-logs/`.

## Item 1 — `internal/triage`: the class behind batch 7's clock race, ONE drain in the environment

### The class (the count at the tip, and what it under-reads)

Batch 7 cured one cell and returned the class by an AST count. The same
script at this tip (`item1-audit.py`, `10-item1-audit-at-the-tip.txt`):
**61 functions in 23 files** (56 tests, 5 helpers or methods) kick the
lane — `ConfirmSuggestion`, `StartReTriage`, `StartFingerprintReTriage`,
`confirmSuggestion` — with no `awaitRetriage` in their own body. The
whole package's `-race` run with the drain aboard (`60-`) READ the class
instead of counting it: **26 tests ended with a lane still running**, in
one run (`61-item1-the-tests-that-waited.txt`) — 22 of the 61 by name and
4 more whose kick rides a helper's call (`TestStampMutedCaseStillRecords`,
`TestFixSupplementCreateNeverReopensFixedTarget`,
`TestFixedStampUnassignedRunStaysNull`,
`TestConfirmWithPatternBadRegexRejectsClean`), which the static count
cannot see. The class is 61 and more; any of them can hand a pass to the
next test's writes (CI's shape: `nowMillis` read by the lane against
`TestBreakerTripResetAudit`'s clock override).

### The home (the classification the brief asked for)

`item1-classify.py` (`11-item1-classify-at-the-tip.txt`) reads each of the
61 by the home its service comes from:

| the home | of the 61 | how |
|---|---|---|
| `newConsumerEnv` (consumer_test.go) | **58** | 5 tests through it directly; 49 through its derived constructors (`newMatchEnv` 30, `newTypedEnv` 11, `newSVEnv` 3, `newBfEnv` 2, `newParkEnv` 2, `newRunScopeEnv` 1); 4 helpers or methods that kick on a caller's env of that tree (`confirmFirst` on `knobsEnv`, `confirmSuggestionIn` on `typedEnv`, milestone's two on `consumerEnv`) |
| `newStampEnv` (ingest_stamp_test.go) | 2 | `TestStampConcurrentIngestAndConfirm` and its method `confirmFirstSuggestion` |
| `newDefectsEnv` (defects_test.go) | 1 | `TestSweepVerifyConfirmVerifies` — its confirm is a verify confirm, which kicks no pass; the static count read the call, not the kick |

Every one of the 56 kicking TESTS names an environment constructor in
its own body; no test builds the lane's service without one. The direct
`NewService(` sites outside the three (the nil-database JS cells, the
Postgres-tagged cells, `runFingerprintBackfillGates`, `z5Service`,
`TestSeedGlobalResolutionFromConfig`'s second service) kick no lane.
THREE constructors open a database and build the lane's service, and
they are the home: `newConsumerEnv`, `newStampEnv`, `newDefectsEnv`.

### The design ruling, as built

**ONE drain, registered where the database closes.** `drainRetriageLanes(t,
s)` (matcher_test.go, beside `awaitRetriage` — a package function, never a
method: the pin's own rule) waits, through `wait.For`, for every lane of
the service to be idle — under `retriMu`, no lane `running` and no
queue — and each of the three constructors registers it in a
`t.Cleanup` AFTER its `t.Cleanup(func() { _ = d.Close() })`, so it runs
BEFORE the close (cleanups run last-registered first), on a green or a
red (testing runs the remaining cleanups after a `FailNow`). A test that
never kicked has no lane: the map is read once under the lock and the
wait, with its record line, is skipped.

THE FACT (law L1, a stable one): `kickReTriageLane` raises `running`
under the lock before the goroutine starts, and `runReTriageLane`
lowers it under the lock when its queue is empty, as its last act; every
pass's status write — the done and fail closures' clock reads included —
is made under that lock before the lowering. A lane read idle under the
lock has made every write it will make, so the next test's first write
follows it. The pass finishes against an open database.

WHY THE ENVIRONMENT AND NOT THE PRODUCT: `Service.Close` closes the JS
runtime alone, and the lane's `go` statement carries the directive that
names the shutdown gap ("the service has no root context at HEAD, so the
shutdown gap is named, not closed"). Closing it in the product is a
change with its own spec; this change moves no product code (A18).

WHY THE ENVIRONMENT AND NOT 61 PER-CELL CLEANUPS: one site per
constructor covers every kicking test by construction, the four the
static count cannot see included, and every test yet to be written; the
per-cell form (batch 7's, which its cell keeps) asks each author to
remember the lane. The two mid-test polls the package already carried
of the same fact — `parkEnv.awaitNoRetriageLane` (16 callers in three
files) and the fingerprint hook cell's inline loop, which gave up
silently after ten seconds — call the one definition now (the brief was
silent on them: recorded in tasks.md as the lane's decision).

THE TWO CELLS THAT PLANT A LANE: `publishLane` (retriage_start_race_test.go)
pre-occupies the lane with a `running` no goroutine lowers, so the kick
under test queues; it now releases the planted map in a cleanup of its
own, registered after the environment's and run before the drain — the
plant's inverse. `TestLaneMergesAttachOnlyKicks` already replaces its
planted lane with an idle one in a `defer`, which runs before any
cleanup: unchanged.

### The bound (a new wait's own, law L3)

`retriageDrainBound`: quiet box, this box at a one-minute load of 1.2 to
3.5, UNDER `-race` (the package's focused runner's only mode). The
drain's record lines over the package's whole `-race` run: **108 waits**
(96 through `newConsumerEnv`, 8 through `newStampEnv`, 4 from the
mid-test callers) — 82 found the lane already idle (under 0.1 ms), 26
waited, every one between 10 and 100 ms (the leak, 26 times in one
run), the longest **91.2 ms**, none at 100 ms or above, no
`margin<10x` marker. Declared at 100 ms, above the worst reading, times
the package's multiple for this fact (`retriageWaitBound`'s 125):
**12.5 s**. No existing bound moved.

### The pins and their mutants

THE HOLD is the batch-7 reviewer's: `runReTriage` sleeping in a scratch
copy of `retriage.go` (a product file — the scratch copy alone; the
committed tree is byte-identical), planted and restored by
`item1-proof.sh`, which proves the restore with `cmp`. THE PAIR: a cell
of the 61, `TestMatchTiers` (two confirms, the second its last act), and
in file order after it a clock writer, `TestParkSweepRecoversAndBounds`
(`freeze` writes `nowFunc`). Through `./devtool test` (`-race`).

| the run | the reading | the log |
|---|---|---|
| the whole package once, `-race -v`, the drain aboard | `ok … 375.846s`, exit 0, no report, no `--- FAIL`; 429 top-level tests (581 with their subtests) | `60-item1-whole-package-race-once-v.log` |
| the batch-7 pair, `-count=20` | `ok … 18.520s`, no report | `62-item1-batch7-pair-race-count20.log` |
| the planted-lane cells, the merge cell and four of the 26, `-v` | `ok … 22.530s`; the two planted-lane cells end at once (no 12.5 s wait: their release runs first) | `63-item1-focused-final-bound.log` |
| THE HOLD (400 ms at the pass's top) × the drain PRESENT, the pair, `-count=10 -v` | **green, 10 of 10** (`ok … 16.766s`); the drain's record 258.3 to 269.6 ms, 26 to 27 checks, each iteration | `45-item1-pair-hold400-top-drain-PRESENT-count10.log` |
| THE HOLD × the drain REMOVED (the three registrations deleted), TEN PROCESSES of the pair | **7 of 10 red**, each `WARNING: DATA RACE`, `--- FAIL: TestParkSweepRecoversAndBounds` | `43-`, `49-1-` to `49-10-` (`.x10.summary`) |

The mutant's report is CI's race whole: `Read at … nowMillis()` ←
`runReTriage.func1` (**the fail closure**, CI's frame) ← `runReTriage` ←
`runReTriageLane` ← `kickReTriageLane.gowrap1`, `Goroutine … created at
kickReTriageLane ← StartFingerprintReTriage ← confirmSuggestion ←
ConfirmSuggestion ← TestMatchTiers`; `Previous write at …
TestParkSweepRecoversAndBounds.func1` (park_test.go:290, `freeze`).

WHAT THE HOLD'S LENGTH IS FOR, and what the record says honestly. At the
reviewer's 120 ms the held pass ends inside `TestMatchTiers`'s own body
(the body runs ~135 ms after its kick): the drain reads 40 ms of it
(`32-`) and the mutant leaks nothing at the end (`33-`). At 400 ms the
leak is open at the end. The instrumented copy (`item1-diag.sh`,
`50-1-` to `50-6-`) reads the SAME timeline in every process: the
environment closes at T, the writer's first `nowFunc` write at T+99 to
T+102 ms, the held lane wakes at T+228 to T+242 ms and reads at once —
the read 140 ms after the write. The detector reported 6 of 6
instrumented processes and 7 of 10 uninstrumented ones: in the silent
three the writer's own `time.Sleep` polls, after its write, publish into
the P's timer lock, and a `time.Sleep`-ing lane's wake acquires that
publication — an edge of the hold's own making that CI's lane never had
(it was working, never sleeping). Two more readings bound the shape: the
detector names a race once per process (batch 7's record; `44-` shows 3
reports over 10 identical iterations), so the count is ten processes;
and a write that lands AFTER the dying lane's read is ordered by the
lane's own exit (`33-`, `37-`, `41-`: no report at 120, 225 and 300 ms),
so the hold's length puts the read after the writer's first write and
before the writer's 0.4 s test ends. Under the rig, the same hold
(400 ms, once) read no report (`51-`): the rig slows the writer's setup
past the read. THE HOLD holds the window open on every run; the
detector's report is 7 of 10. A static pin on the three registration
sites (the shape of `retriage_wait_pin_test.go`) would be the
deterministic complement the law names — returned to the master, not
built here: the brief asked for the hold.

## Item 2 — `cmd/testorama`: `TestE2ETusResumeAfterKill`'s kill gated on the client's event

### The red

PR #27's run (the ledger's `94677e3b`: "a resumable-upload flake queued
for batch 8"): `staged offset = 3706549; want >= 4MiB and < total`
(`tus_e2e_test.go:476` at the parent). The test kills the upload once
"~2 chunks (4 MiB) are confirmed" and asserts the server staged at least
4 MiB at the kill; on CI's runner the server settled at 3,706,549 bytes.

### The probe (the timeline, `20-item2-probe-timeline-1.log`, one run)

An untracked copy of the test's first phase with timestamps (deleted
after), the same proxy (256 KiB per 50 ms) and the same 24 MiB file:

| at | what | the server's staged bytes |
|---|---|---|
| 76.7 ms | the client's `"offset":2097152` first seen | 233,155 |
| +50 ms each | the proxy's step | +262,144 per step |
| 420.7 ms | the client's `"offset":4194304` first seen | 2,330,301 (chunk 1 complete, one step of chunk 2) |
| 420.9 ms | **the kill** (0.2 ms after the event) | — |
| 471 to 776 ms | the staged bytes KEEP GROWING after the client died | 2,592,445 … 4,194,304 |
| 3460 ms | `stagedStable` | **4,194,304** — exactly 4 MiB |

### The mechanism (symbols)

`countingReader.Read` (internal/commands/tus.go) emits the `tus` event
with `"offset"` at the CLIENT's READ position — the bytes it has handed
out of the file. tusgo's chunked mode (`uploadChunked`) reads a whole
2 MiB chunk into its dirty buffer (`io.ReadFull`), which is where the
event fires, and sends the chunk as ONE PATCH afterwards; the throttling
proxy forwards that PATCH at 256 KiB per 50 ms. So the event says the
client has READ 4 MiB while the server holds the previous chunk and one
step. The kill lands at once — and the server's bytes keep growing:
the proxy drains what the client had already WRITTEN into the socket
before it died. What the server settles at is (forwarded at the kill) +
(buffered in the socket at the kill) = what the client had written, and
the socket's autotuned buffers decide it: this box (`tcp_wmem` max
4 MiB) absorbs the whole chunk and settles at exactly 4 MiB; CI's
runner absorbed less and settled at 2 MiB + 1,609,397 bytes (six steps
and a partial one). THE ASSERTION READS THE RUNNER'S SOCKET BUFFERS: the
event's offset is a transient of the client, the staged bytes are the
fact, and the test read the first to gate a kill whose consequence it
asserted on the second. A slower runner is not the cause; a smaller
window between the client's write and the proxy's drain is.

### The rates

| the shape | runs | red | the log |
|---|---|---|---|
| the tip (the test file of `9140b5a7`), this box, quiet | 1 | 0 (pass) | `81-item2-tip-once` |
| the tip under the rig (20 hogs, cpu-busy 99 %, peak-runnable 33) | 1 | 0 (pass, 24.4 s the cell) | `82-item2-tip-once-rig` |
| the tip under the rig | **40** | **4 of 40 red (10 %)**, each at `tus_e2e_test.go:476` — CI's own message: `staged offset = 4165301` (×2), `4066997`, and once `2097152` (the hold's shape, met by chance: chunk 1 alone) | `84-item2-tip-rig-x40` |
| the fixed cell, this box, quiet | 1 | 0 (pass, 7.24 s; the staged wait 273.5 ms, 27 checks) | `80-item2-fixed-once-quiet.log` |
| **the fixed cell under the rig** (cpu-busy 99 %, peak-runnable 46) | **100** | **0 — 100 of 100 green** (`ok … 1017.760s`); the staged wait 284 to 420 ms, mean 339 ms, of the 20 s bound, no `margin<10x` | `87-item2-fixed-rig-x100` |

THE READING: the rig reproduces CI's red on this box at **4 of 40** —
the kill lands while the client has not yet written the last 29 to 127
KiB of chunk 2 into the socket (the settle 4,165,301 and 4,066,997
against the floor 4,194,304), and once, at 2 MiB exactly, before any of
chunk 2 (the hold's shape, met by chance). Quiet, this box reads 0 of 1
(the socket absorbs the chunk); CI's runner read 1 of 1 at a wider gap
(3,706,549). THE TIP'S SHAPE UNDER THE RIG IS THE CURE REMOVED: it reds
at the measured rate, 4 of 40, and the hold makes the same red
deterministic (10 of 10). The brief's "a slower runner" is corrected
by the mechanism: not the runner's speed but the window between the
client's write and the proxy's drain — which load narrows.

### The cure: the kill gated on the server's fact

After the client's event (kept: it says the transfer is under way and
fails the soonest when the client never emits), the test waits through
`wait.For` for `stagedTotal(t, staging) >= 4<<20` — the same staging
dir its assertion reads — and kills THEN. The staging file only grows,
so the floor holds by construction on any runner, and the settle after
the kill (`stagedStable`, unchanged) can only add bytes; the assertion
stays as the record of it. `stagedTotal` is `stagedStable`'s sum, made a
helper of its own. `tusStagedFloorBound` is a new wait's bound (law
L3): quiet box, the test under `-race` (the proxy throttles in the test
process; the server and the client are separate binaries), from the
client's 4 MiB event to the server's 4 MiB mark **356 ms** (the probe:
420.7 to 776.8 ms; the fixed run read 273.5 ms); declared at 400 ms,
above the reading, times the e2e package's multiple
(`e2eCleanupBound`'s 50): 20 s. No deadline of the test moved; no
product change.

### The hold (the mutant's oracle)

The tip's logic does not red on this box (its socket absorbs the chunk),
under the rig or quiet — the record above. THE HOLD holds the window
open a chunk before the floor: the client's cue moved to the 2 MiB event
(`item2-battery.sh`, the file restored byte for byte), so the kill lands
while the server holds one step of chunk 1.

| the copy | this box, quiet ×1 | under the rig ×10 | the log |
|---|---|---|---|
| the hold × THE GATE REMOVED (the tip's logic: the kill on the event) | **RED: `staged offset = 2097152`** — chunk 1 alone drained, chunk 2 never sent | **10 of 10 red**, the same line (`ok`-time 64.9 s; cpu-busy 99 %, peak-runnable 71) | `81-item2-hold0-once`, `85-item2-hold0-rig-x10` |
| the hold × the fixed test (the cue moved, the gate kept) | green; the staged wait 689 ms | **green, 10 of 10**; the staged wait at most 764 ms of the 20 s bound (cpu-busy 99 %, peak-runnable 36) | `81-item2-hold-once`, `86-item2-hold-rig-x10` |

The gate, not the cue, holds the floor: the same copy is red without the
gate and green with it.

## Item 3 — `internal/healthcheck`: the address before the certificate file, pinned

The health-check follow-up's design (fix-healthcheck-names-and-roles,
§3) states the order of the verdicts — the flags, the role, the address,
the certificate file, the dial — and `Check` builds it (`target.URLs()`
refuses the address before `tlsClientConfig` reads the file); no test
held it, and the review's mutant M10 (the read moved ahead of the
address) survived: a swap changes which of two true refusals prints
first, and a wrong first line sends the operator to the certificate
when the address is the fault.

THE PIN, one row of `TestCheckFailures`:
"the address is refused before the certificate file is read"
(healthcheck_test.go:184 to 199) — `Check` with `Addr: "8080"` and an
absent certificate pair: the error carries `invalid listen address
"8080"`, and never `read the configured certificate`.

| the run | the reading | the log |
|---|---|---|
| the pin and its neighbours, `-v` | `ok … 1.097s`; `--- PASS: TestCheckFailures/the_address_is_refused_before_the_certificate_file_is_read` | `70-item3-pin-green.log` |
| THE MUTANT (the certificate read moved ahead of `target.URLs()` in `Check`, `with-mutation.sh`) | **RED** at healthcheck_test.go:194: `… err = healthcheck: TLS listener: read the configured certificate …/absent.pem: …` — the certificate's refusal printed first; `healthcheck.go` restored, byte-identical to HEAD | `71-item3-mutant-red.log` |

## What does NOT change

- Product code: `internal/triage`'s non-test files, `internal/healthcheck/healthcheck.go`, `internal/commands/` — byte-identical to the parent (`git diff --quiet` on the paths: empty).
- `web/`: untouched (no pixel, no interaction, no UI review owed: A18).
- No bound added to an existing wait and none widened: `retriageWaitBound`, `e2eCleanupBound`, `FACT_BOUND_MS` stand; the two NEW waits (`retriageDrainBound`, `tusStagedFloorBound`) declare their own measurements (law L3).
- No skip, no retry, no quarantine, no deleted test; no migration.

## Owner Requirements Table

| # | The brief's ask (verbatim) | Absorption |
|---|---|---|
| 1 | "A16: like items of one class, test flakes and races on `main`, in ONE change with a section per item: spec-as-list, one lane that also implements, one review, one landing" | This proposal: a section per item, one lane, one record |
| 2 | "ONE drain in the shared environment (`newConsumerEnv` / the env constructor the triage tests use: find it) that waits for the lane's queue to empty BEFORE the env's `d.Close()` in the cleanup … against 61 per-cell cleanups" | `drainRetriageLanes`, registered after the `d.Close` cleanup by each constructor that builds the lane's service |
| 3 | "if the env constructor is the wrong home (some tests build the service without it: count them), say which and rule the second home" | The env constructor IS the home: none builds the service without one; THREE constructors build it on their own database (`newConsumerEnv` 58, `newStampEnv` 2, `newDefectsEnv` 1), each registers the one drain |
| 4 | "PROVE: your hold … with the drain removed reds under `-race` on a cell that leaks today (pick one of the 61); with the drain green; the whole `internal/triage` package once under `-race` (quiet; the rig only if the box allows: say); the batch-7 pair still green" | The tables above: the hold × removed 7 of 10 processes red (the detector's own edges in the other three, named); the hold × present 10 of 10; the package once `ok … 375.846s`; the pair ×20 `ok`; the rig read once on the mutant (no report: the writer's setup slows past the read) |
| 5 | "Reproduce under load (the rig `scripts/stress-run.sh`) at high counts: record the rate; find the mechanism (what triggers the kill …) and cure the TEST's dependence on the runner's speed (a kill triggered by the staged offset reaching the floor …, never a widened deadline and never a product change); prove: 100 of 100 under the rig for the cell; the mutant (the cure removed) reds at the measured rate" | The mechanism: the client's READ position gates the kill, the socket's buffers decide the settle; the cure: the kill gated on the staged floor; the rates in the table; the mutant's oracle is the hold (the cue a chunk earlier) — the tip's logic does not red on this box |
| 6 | "add the one-row pin (`Check` with `Addr: "8080"` and an absent certificate pair: the address's words, never `read the configured certificate`); the mutant reds" | `TestCheckFailures`'s new subtest; the mutant reds naming the certificate's words |
| 7 | "a delta only where a requirement's letter changes (batch 7 carried `test-strategy`'s requirement whole with one scenario per item: follow that precedent unless a letter changes; say which)" | Two deltas: `test-strategy` "No oracle waits on a transient state" carried whole, two scenarios appended (items 1 and 2 — the precedent); `ci-release` "Container image" carried whole, one scenario appended (item 3 — THE LETTER CHANGES: the requirement states each refusal "before any dial" and not the order between them; the pin states it) |

## Spec deltas (the ruling)

- `test-strategy` :: "No oracle waits on a transient state" — MODIFIED by
  scenarios only: the requirement carried whole from the main spec's own
  bytes, its SHALL unmoved, two scenarios appended ("A detached pass outlives
  its test: the environment drains the lane"; "A kill's gate is the server's
  published fact, never the client's event"). Batch 7's per-cell scenario
  stands as the mid-body form; the new one names the environment's drain as
  the form that covers every kicker.
- `ci-release` :: "Container image" — MODIFIED by one scenario ("The
  address's refusal prints before the certificate file's"): the one item
  whose letter changes (above).
- Derived by the rooted assembler (`mech8-logs/build-deltas.py`, copied
  from `mech7-logs/build-deltas.py` and re-cut for the two spans):
  `--check --root` rc 0, 0 lost words (`90-gate-deltas-check.log`).

## Impact

- **Zone (10 test files + the change's own files)**:
  `internal/triage/matcher_test.go`, `internal/triage/consumer_test.go`,
  `internal/triage/defects_test.go`, `internal/triage/ingest_stamp_test.go`,
  `internal/triage/retriage_start_race_test.go`,
  `internal/triage/park_test.go`, `internal/triage/fingerprint_hook_test.go`,
  `internal/triage/retriage_wait_pin_test.go` (a doc comment's four lines),
  `cmd/testorama/tus_e2e_test.go`, `internal/healthcheck/healthcheck_test.go`,
  `openspec/changes/fix-test-mechanics-batch-8/{proposal.md,tasks.md,specs/test-strategy/spec.md,specs/ci-release/spec.md}`.
- **Production behaviour**: none changes.
- **A note for the master, not this change's**: `cpu0`'s scaling governor
  read `powersave` during these runs (A3 says never while lanes run).

## The gates this change owes (evidence under `/home/tobias/.tmp-ci/mech8-logs/`)

The triage package under `-race` (the pair ×20, the whole package once);
the tus cell (quiet once, under the rig ×100, the hold ×10 ×2);
`internal/healthcheck` focused; `dev lint` once at the end;
`./devtool typos`; the vocabulary gate; `openspec validate
fix-test-mechanics-batch-8 --strict` — each recorded in `tasks.md`.
