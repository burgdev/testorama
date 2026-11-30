# Design: the race battery's shape

Advice carried as content: the opus advisor's answer of 2026-11-29,
kept verbatim at `openspec/advice/2026-11-29-open-questions.md`
(landed `47d4de30`; the gitignored original is
`_work/advice-2026-11-29-open-questions.md`), its Q14 (steps 1 and
the first half of 2), "The slot count: two", the SATURATION PROMISE
as it words it, and the ledger's order (item 2), written for the
owner's delegation "Keep finishing all open tasks, use opus advisor
if u have questions." (verbatim). The standing order at the head of
`openspec/FOLLOWUPS.md` governs the landing. This is the advice's
step 1: one lane, zone `justfile` plus the manifest. Step 2
(`fix-load-class-reds`) runs in parallel with zones disjoint from the
justfile and the manifest (its test files in `internal/script`,
`internal/live` and `internal/query`; the strategy page is shared and
sequenced, section 7; its spec is being written beside this one, and
names this change as its sibling). Step 3 (`add-db-template-fixture`)
owns the manifest this change founds.

## 1. Context: what exists, verified in the tree at `47d4de30`

(The justfile, the scripts and the main specs are unchanged since
`3d1b9cc4`, the sha the dispatch named.)

### 1.1 The recipes

- Tier 1, `just test` (`justfile:234`): the sweep at `-count=1
  -timeout 10m`, NO `-race` ("test(T1): unit suites (no race)"), the
  serial manifest's packages one at a time, the server package's unit
  tests with the smoke manifest, the vitest slice. Not this change's.
- `_test-tier2` (`justfile:346`): the slot block, then the sweep
  (`:417` to `:418`): `go test $(go list ./... | grep -v
  '/internal/server$' | tr '\n' ' ') -race -count=1
  -coverprofile="$TMPDIR/cover-rest.out" -covermode=atomic -timeout
  20m`; the sdk module (`:420`, `-timeout 10m`); the server battery
  (`:422`, `TESTORAMA_SKIP_SLOW=1 just test-server`, sharded 4 x 6 by
  its own variables); the coverage merge (`:429` to `:430`, the rest
  profile plus `server-shard-*.cover`).
- `_test-full` (`justfile:445`): the slot block inline, `just
  test-server` (`:495`), the sweep (`:496`, `-race -count=1 -timeout
  20m`, no coverage), the sdk module (`:497`).
- `race_slots` (`justfile:336`): `env_var_or_default("RACE_SLOTS",
  "2")`, validated (a positive integer, else exit 2) before the loop.

### 1.2 The default parallelism, in Go's words

`go test`'s `-p` is "the number of programs, such as build commands or
test binaries, that can be run in parallel. The default is GOMAXPROCS,
normally the number of CPUs available." `-parallel` is the number of
tests a binary runs at once through `t.Parallel`, default GOMAXPROCS
too. On this box (20 cores) the sweep runs up to 20 race binaries, each
fanning out to 20 tests; with two slots, up to 40 binaries. The race
detector multiplies the cost of each (its own words: 5 to 10 times the
memory, 2 to 20 times the CPU). That is the oversubscription behind
the six cuts.

### 1.3 The lane gate's reading, whole

`~/.tmp-ci/ats-gates-check.log` (5993 lines): line 1 the clone and
the load; line 1029 `race-slot: took slot 1 of 2`; line 1030 the
sweep's first line; six `panic: test timed out after 20m0s` (lines
1045, 1275, 1394, 1697, 1954, 5864); the FAIL lines: `internal/auth`
1200.228 s, `internal/db` 1200.375 s, `internal/ingest` 1200.234 s,
`internal/ops` 1201.517 s, `internal/query` 1200.587 s,
`internal/triage` 1204.216 s (the six cuts), `internal/live` 800.702 s
and `internal/script` 223.410 s (reds under load, not cuts); 52 `ok`
lines; the last lines `error: Recipe '_test-tier2' failed with exit
code 1`, `error: Recipe 'check' failed with exit code 1`. The legs
after the battery (vitest, builds, docs) never ran.

### 1.4 The heavy packages' readings, before this change

- `internal/triage`: 36 min alone at `-race` on a quiet box (the
  advice's figure); the fixture (a fresh migration per test, 56
  percent of its cost) is the structural cost, the template change's
  to remove (about -14 min expected), and even then it needs its
  binary sharded like the server package to reach 20 m.
- `internal/auth` and `internal/ingest`: every test migrates a fresh
  SQLite database (the serial manifest's rows, `scripts/test-serial.txt`;
  412 s and 284 s alone under the rig in Tier 1, without `-race`).
  Under `-race` in the twenty-wide sweep both were cut at 20 m.
- `internal/db`, `internal/ops`, `internal/query`: cut at 20 m in the
  same run; the advice's reading is that they were oversubscribed, not
  slow ("if RACE_P=4 still cuts db, query or ops quiet, they have
  their own fixture cost. Measure them like task 3.7 did before adding
  them to the template lanes").

## 2. `RACE_P`: the battery's parallelism (RULING R-S1)

ONE VARIABLE: `race_p := env_var_or_default("RACE_P", "<the measured
default>")`, passed as `-p "$race_p"` to the sweep of `_test-tier2`,
to the sdk module's run, and to the sweep of `_test-full`. It is
env-overridable and every run prints it, so an override is auditable
(`RACE_SLOTS`' precedent). `-parallel` is NOT touched: a smaller one
would hide an in-package race (the serial manifest's reasoning, R2).

WHAT `-p` DOES AND DOES NOT DO. It bounds how many test binaries build
and run at once; a binary's `t.Parallel` still fans out at GOMAXPROCS
inside it. That is the advice's point: `GOMAXPROCS` alone starves
`t.Parallel` inside packages, and `-p` bounds the multiplier (the
number of race binaries). The server battery keeps its own bound
(`SERVER_SHARDS x SERVER_SHARD_PARALLEL`), untouched (section 8).

WHAT THIS SUPERSEDES (hard rule 6: a ruling, never drift). The
archived design's 4.1 (R1) asked "Why not bound the gate's own
parallelism instead: three lanes cannot coordinate a shared `-p`, and
a test that needs a quiet box is red every time another lane runs."
R-S1 SUPERSEDES the first half of that sentence: what three lanes
could not coordinate then is one variable pair the slot now enforces,
`RACE_P x race_slots <= ncpu/2`, checked before the slot (section 3),
so every battery on the box runs at the same bounded `-p` with no
lane speaking to another (R14 built the coordination, through
`$TMPDIR`; this ruling is the shared `-p` it carries). The second
half stands untouched: a test that needs a quiet box is still red
every time another lane runs, which is the load contract's to
disposition (section 5), not a `-p`'s to cure. The measurement (this
section) is the proof the bound admits a finishing sweep; the
advice's Q14 is the ruling's source.

THE DEFAULT IS CHOSEN BY MEASUREMENT, a task the master schedules
(task 2). The box does not go quiet on its own (the test strategy's
design 18.1: load 10 to 31 from 02:00 to 08:30), so the master picks
the window and each log's first line carries the load (the battery's
precedent). The protocol:

1. TWO SERIES, because the rule (section 3) admits only part of the
   advice's candidates at two slots. SERIES ONE, the default's (two
   slots): each candidate P of 2, 4 and 5, in a committed-tree clone
   at the sha; `RACE_P=P just _test-tier2` to the sweep's end, twice:
   (a) quiet, the load average read before and after; (b) with the
   second slot HELD by a real second battery (`just _test-tier2`
   started first in another clone at the same sha, confirmed by the
   two take lines at the same sha: the holder's `race-slot: took
   slot 1 of 2` in its own log and the measured run's `race-slot:
   took slot 2 of 2`, the holder's sweep still running at the
   measured run's take; with one holder and two slots the waiting
   line never prints, since the measured run takes the free slot in
   its first round). SERIES TWO (one slot):
   each of 6 and 8 at `RACE_SLOTS=1`, (a) only, since at two slots
   the rule refuses them and the recipe runs nothing; the series is
   REPORTED for the owner's one-slot question and is never eligible
   as the two-slot default. Per run, recorded: the sweep's wall time,
   the packages cut at 20 m, the packages red.
2. Each of the six packages ALONE at `-race`, quiet (one package:
   `-p` is a no-op, so no candidate is named; `go test -race -count=1
   -timeout 60m ./internal/<pkg>`): the heavy rows' readings
   (section 4).
3. THE KNEE, by this design's definition, over SERIES ONE only: the
   smallest candidate of 2, 4 and 5 whose sweep's wall time is within
   a tenth of the fastest of that series, in BOTH (a) and (b), with
   no cut outside the prior's six (the heavy set: a cut among them in
   (b) founds a row, section 4.4; the manifest does not exist at
   measurement time, so "non-heavy" has no other referent). Its value
   is the default written into the variable; the table of readings is
   in the task's DONE note. IF 4 AND 5 BOTH CUT A PRIOR PACKAGE in
   (b), the note carries the reading to the owner as the advice's
   "what would change my mind" (a prior package still cut at the
   smallest admitted parallelism has its own fixture cost, to be
   measured like the triage reading before it enters the template
   lanes), never decided in the lane.

THE ARITHMETIC OF THE RULE ON THIS BOX (section 3): `ncpu/2` is 10;
two slots admit `RACE_P <= 5`; one slot admits `RACE_P <= 10`. So at
two slots the rule admits series one (2, 4 and 5) and refuses 6 and 8
(the recipe runs nothing), which is why those two are read at
`RACE_SLOTS=1`, as series two. There is no "knee above 5": the knee
is defined over the admitted series only. The advice's slot-count
"what would change my mind" (two concurrent batteries at the measured
`RACE_P` still cut a non-heavy package: then use one) stays stated
before any reading exists, and the reading that triggers it is a cut
OUTSIDE the prior's six at the knee in (b), carried to the owner,
never decided in the lane. The owner's slot count stays two unless a
reading forces the one.

## 3. The rule at the slot take (RULING R-S2)

`RACE_P x race_slots <= ncpu/2`, integer arithmetic (`ncpu` from
`nproc`, the box's online cores; the division floors):

- CHECKED BEFORE THE SLOT, with the slot count's own validation: an
  empty, non-numeric, zero or negative `RACE_P` refuses with exit 2
  (`race-slot: RACE_P must be a positive integer (got '$p')`, the
  `RACE_SLOTS` message's shape); a product above half the cores
  refuses with exit 2 and runs nothing, before any slot file is
  opened, so a refused run never holds a slot and never waits:
  `race-slot: RACE_P 6 x 2 slot(s) = 12 > ncpu/2 = 10 (ncpu 20): lower
  RACE_P or RACE_SLOTS`.
- PRINTED AT THE SLOT TAKE, right after `race-slot: took slot n of N`:
  `race-slot: RACE_P 4 x 2 slot(s) = 8 <= ncpu/2 = 10 (ncpu 20)`. The
  line is the proof the rule was applied, in every log.

WHY HALF THE CORES AND NOT ALL: a race binary's own `t.Parallel` fans
out at GOMAXPROCS, so the box is saturated well before `ncpu`
binaries; Tier-1 lanes take no slot and share the box by law (L6); the
server battery (4 x 6 live servers) runs inside the same slot. The
advice's bound is `ncpu/2`; the measurement (section 2) is what shows
whether the product it admits finishes the sweep.

WHY A RULE AND NOT A FIXED `-p`: the slot count is one variable the
owner may change; the rule ties the two, so a change of slots cannot
oversubscribe the box silently. Both recipes carry the check inline
(the slot block is inline in both because a held descriptor cannot
cross a recipe boundary).

## 4. The heavy-package manifest, `scripts/test-heavy.txt` (RULING R-S3)

### 4.1 Why a manifest, when R17 rejected per-package ceilings

The test strategy's R17 rejected "per-package ceilings in Tier 2"
because "a timeout hides a budget that disagrees with the box", and
its spec says a gate may not be widened. THIS MANIFEST IS NOT THE
CURE R17 REJECTED. It is a dated debt list: the packages whose cost is
a known fixture (a fresh migration per test), each with its measured
quiet reading, the log that showed it and the owner change that
removes the cost (`add-db-template-fixture`). The sweep's ceiling stays
20 m and a cut there stays a budget defect; the manifest names the
exceptions with their owner, as the serial manifest names Tier 1's.
The list only shrinks (4.4). The strategy's requirement is MODIFIED for
it, openly (the delta names the one exception), never drifted around.

### 4.2 The shape (the serial manifest's precedent, `scripts/test-serial.txt`)

```
# scripts/test-heavy.txt: the heavy race packages (openspec
# fix-race-battery-shape, design 4, RULING R-S3). [the law, in the header]
#
# internal/triage: reading 36 min alone at -race on a quiet box
# ($TMPDIR/frb-36-internal_triage.log), x1.25 = 45m. Owner:
# add-db-template-fixture (a fresh migration per test is 56 percent of
# its cost). Founded by fix-race-battery-shape task 4 (2026-11-29).
internal/triage 45m
```

- One package a line: `<package path> <ceiling>`. The path is the
  package's directory from the repository root, exactly as `go list
  ./...` prints it without the module prefix; the ceiling is a SINGLE
  `<integer><unit>`, the unit one of `s`, `m`, `h` (a subset of Go's
  durations that `go test -timeout` takes unchanged; Go also admits
  compound shapes such as `1h30m` and `20m0s`, which two guards cannot
  compare in one unit), ABOVE the sweep's 20 m: the guard is one
  regex, `^[0-9]+(s|m|h)$`, and one conversion to seconds compared
  against 1200.
- THE REASON of an entry is the block of comment lines directly above
  it with no blank line between; the HEADER (everything before the
  file's first blank line) is never a reason; a bare `#` is not one
  (the serial manifest's three definitions, verbatim). The reason's
  content is enforced in review: the measured reading (alone, at
  `-race`, quiet), the log under `$TMPDIR` that showed it, the margin
  the ceiling adds, the slot-held reading that PROVES the ceiling
  (task 5's evidence run, its log named; law L3: a bound states its
  margin and what it proves, and 4.4 names the proof), and the owner
  change.
- THE GUARDS, each failing the battery BEFORE any test runs (the serial
  manifest's four, plus the ceiling's shape): an entry naming no
  directory; an entry without its reason; an entry the sweep does not
  run (`internal/server`, which has its own slice; the sdk module,
  which is another module); an entry named twice (compared without
  trailing blanks or a carriage return, the serial manifest's owed
  nit); a ceiling not of the shape `<integer><unit>` with the unit
  `s`, `m` or `h` (a compound duration such as `1h30m` or `20m0s` is
  refused: valid for `go test`, but a second shape for a review to
  parse, and one the conversion cannot read); a ceiling at or under
  20 m, 1200 s (such a package is not heavy: the row is removed, not
  kept).

### 4.3 The step in the batteries

- THE SWEEP'S LIST DROPS EVERY ENTRY by an anchored exact match on the
  full import path: `grep -vxF` with THE MODULE-PREFIXED ENTRIES as
  the pattern file, built after the guards (`module=$(go list -m)`;
  `printf '%s\n' "$heavy" | sed "s|^|$module/|"`, the serial
  manifest's two lines, `justfile:250` and `:266`; THE PATHS ALONE,
  the ceiling stripped before the prefixing, since a pattern of
  `<prefixed path> <ceiling>` never matches `-x`: the code review's
  ruling). The prefixing is
  the step the design owes: the entries are the path without the
  module prefix (`internal/triage`, section 4.2) while `go list ./...`
  prints `github.com/burgdev/testorama/internal/triage`, so with bare
  entries as the pattern file `-x` matches nothing, every row runs
  twice (once in the sweep, cut, once in the heavy step) and no guard
  sees it (the "sweep does not run" guard checks presence, not the
  drop). An unanchored `grep -v` on `internal/query` would drop its
  subpackages too. So a row runs once; O4 is the proof.
- AFTER THE SWEEP, each row ALONE, in the manifest's order: `go test
  -race -count=1 -timeout <ceiling> <module>/<pkg>`, its own line
  before it (`test(T2): heavy: internal/triage at -race, ceiling 45m`
  in Tier 2, `test(T3):` in Tier 3) and its own `ok` or `FAIL` line
  after. No `-p 1` (a no-op for one package) and no `-parallel 1` (an
  in-package race is not a manifest row's to hide): the serial
  manifest's reasoning, verbatim. "Alone" means no other package runs
  at the same time: the heavy step is sequential, and it runs inside
  the slot the battery already holds.
- COVERAGE IN TIER 2: each heavy row runs with
  `-coverprofile="$TMPDIR/heavy-<package>.cover" -covermode=atomic`,
  `<package>` the package path with its slashes replaced by
  underscores (`heavy-internal_triage.cover`, the battery logs' own
  naming: a slash would make a directory). NOT the server battery's `btmp` (`TESTORAMA_BATTERY_TMPDIR`,
  `justfile:428`): that directory is the shards' and is read after
  the heavy step. The merge step (`justfile:429` to `:430`) adds,
  after the shards' loop, a loop OVER THE ROWS THIS RUN HELD
  (`while read -r pkg _; do f="$TMPDIR/heavy-${pkg//\//_}.cover";
  [ -e "$f" ] || continue; tail -n +2 "$f"; done <<<"$heavy"`),
  NEVER A GLOB over `$TMPDIR` (RULING, the code review's item: that
  root is shared by every worktree of the machine and nothing removes
  an old profile, so a removed row's stale file would stay in the
  total forever, silently), skipping each profile's `mode: atomic`
  header as it does for the shards, and a missing profile when the
  manifest is empty (O6), so the
  printed total stays the total of every package (the
  "Coverage in Tier 2" law; a row dropped from the sweep must not drop
  from the total). O5 is the proof. `_test-full` has no coverage and
  gains only the step.
- THE PRINTS: the sweep's first line says how many heavy packages are
  held (`test(T2): non-server packages at -race + coverage (p 4; 3
  heavy package(s) held for the heavy step)`), Tier 1's "held for the
  serial step" line as the model, and `test(T2): heavy packages: none`
  when the manifest is empty, so an empty manifest is told from a
  broken one.
- THE ORDER: in `_test-tier2`, sweep, sdk, heavy step, server battery,
  merge; in `_test-full`, server battery, sweep, heavy step, sdk. The
  heavy step runs after the sweep in both, so a sweep that is red
  fails fast before the long rows.

### 4.4 The list only shrinks; its owner

- THE FOUNDING ROWS come from readings, not from the six cuts: the
  advice's expected rows and ceilings are the prior (triage 45m; auth
  and ingest 25m; db, ops and query as measured), and a row is founded
  only when the package is cut at 20 m at the measured `RACE_P` on a
  quiet box with the second slot held (task 2's protocol, step 1b and
  step 2). A package that fits the sweep at `RACE_P` is not a row.
- DB IS NOT A ROW (RULING, the founding's): `internal/db` was cut beside
  a second battery at 5 (`rbsm/s1b-p5-measured.log`, 1200.499 s) but fits
  the sweep in every quiet two-slot run, and the measured sweeps still
  carried the five rows, each holding a slot for its 20 m cut. So the
  founding reads a held cut as a row only for a package that does not
  also fit quiet; db fits (876 s, `frb-quiet.log`). A db cut in task
  5's held leg is a known red of the held condition, ledgered to
  `add-db-template-fixture`'s db lane, never a row.
- THE CEILING'S READING OF RECORD (law L3: the bound states what
  proves it). A row's NUMBER is founded on step 2's ALONE and QUIET
  reading (triage: 36 min, times 1.25, 45m), but the promise's
  condition (section 5) is a slot held beside a running second
  battery, and that a 1.25 margin over a quiet reading covers it is
  unmeasured. So the ceiling is PROVEN by task 5's slot-held evidence
  run, each heavy row finishing under its ceiling there; that reading,
  with its log, is the ceiling's READING OF RECORD, written into the
  row's reason beside the alone one. Before the founding lands, a row
  cut there is re-founded from the slot-held reading with its margin
  (the founding is this change's, still uncommitted until task 8, the
  landing of record: the founding's commit `44524608` came before this
  leg, and "never a row after the founding" binds later changes); after
  it lands, a
  cut at the ceiling is a budget defect to disposition (section 5),
  never a higher ceiling.
- A ROW IS REMOVED by the change that makes the package finish under
  20 m at `RACE_P` on a quiet box with the slot held: that is
  `add-db-template-fixture` ("each package leaves test-heavy.txt when
  it fits 20 m at RACE_P; shard triage's binary only if it still does
  not"), the manifest's owner, which empties it.
- A CEILING IS NEVER RAISED, and A ROW IS NEVER ADDED after the
  founding: a new cut is a budget defect under the load contract
  (section 5), dispositioned in the change that finds it, never a
  row. No script can see history in a `git archive`, so this is the
  review's to enforce: a raised ceiling or a new row is a fix verdict
  (the strategy's modified requirement says so).
- The relationship with `scripts/test-serial.txt`: the same package
  may be in both (auth and ingest are), for the same reason, in two
  tiers: Tier 1's sweep is without `-race` and its ceiling 10 m; the
  race batteries' sweep is at `-race` and 20 m. The two files are
  independent and neither reads the other.

## 5. The saturation promise, restated (RULING R-S4; amends the load contract, R1)

THE PROMISE, in the advice's words: "Tier 1 is green under the rig
(R1). Tier 2 and Tier 3 promise green on this box with a slot held, at
`RACE_P`, alongside at most `race_slots` batteries plus any Tier-1
lanes. They make no promise under the rig."

- WHAT IT REPLACES: "Tier 2 SHALL join this promise only once it has a
  rig run of its own" (R1's deferral). The Tier-2 rig run stays owed
  (the test strategy's 4.1); what Tier 2 and Tier 3 promise until it
  exists is the quiet-box-with-slot promise above.
- WHAT IT MEANS FOR A RED: a package cut at 20 m in the sweep, on this
  box, with the slot held, at `RACE_P`, with no load on the box other
  than the slotted batteries and Tier-1 lanes, is a budget defect to
  disposition in the change that finds it (never "the box was busy",
  never a row in the manifest, never a wider sweep). A run taken
  outside the promise's conditions (a lane's private soak, a rig, a
  build) is not evidence of anything: the run is repeated, and the
  load is named in the note.
- WHAT COVERS THE SERVER BATTERY: it keeps its own bound
  (`SERVER_SHARDS x SERVER_SHARD_PARALLEL`, 4 x 6 live servers, times
  the slots), which `RACE_P` does not bound (section 8 knows it; the
  promise's "at `RACE_P`" must not be read as covering it). The
  promise covers the server battery on one evidence only: no shard
  was among the six. A shard cut in the evidence runs (task 5) is a
  ledger item with its reading, never a silent red and never a wider
  bound.
- WHAT IT DOES NOT CHANGE: Tier 1's saturated promise and law L6 (a
  test holds whatever else runs; the gates do not empty the box); the
  focused run's freedom (`just testf` takes no slot).
- THE TIME TARGET: Tier 2's "15 to 20 minutes on a quiet box" is a
  number the six cuts already broke on this box; with a heavy row at
  45 m it cannot hold until the template change empties the row. The
  row's ceiling IS the honest number for that package, and the
  strategy page says so (task 6). The target is restated for the
  sweep, not for the rows.

## 6. The oracles (law L4: a gate is proven red under a named mutant)

The BEFORE is recorded, never asserted: the lane gate's log (section
1.3).

- O1 THE EVIDENCE RUNS. At the measured default, `just _test-tier2`
  finishes on this box with NO non-heavy package cut at 20 m: one run
  on a quiet box and one with the second slot held by a real second
  battery; each log under `$TMPDIR` with the prefix `frb-`, its first
  line carrying the load; `grep -c 'panic: test timed out'` over the
  sweep's part is 0; every sweep package prints `ok`; each heavy row
  finishes under its ceiling. A red that is not a cut (the three
  load-class reds, if `fix-load-class-reds` has not landed) is read as
  that change's and named.
- O2 THE RULE'S ARITHMETIC, pinned by the recipe's own check:
  `RACE_P=6 just _test-tier2` at two slots on this box is refused with
  exit 2, printing `12 > ncpu/2 = 10`, opening no slot file and
  running no test; `RACE_P=5` is admitted and prints the rule's line
  after the take; an empty, a letter, a zero and a negative are each
  refused; the same five readings for `_test-full`.
- O3 THE MANIFEST'S GUARDS, by mutants in a scratch copy of the
  manifest (never committed): an entry naming no directory; an entry
  without its reason; an entry the sweep does not run
  (`internal/server`); a duplicate entry; a ceiling not of the shape
  `<integer><unit>`, in its two refused shapes `1h30m` and `20m0s`
  (both valid for `go test -timeout`, both refused: the conversion
  reads one unit); a ceiling of `20m`. Seven mutants; each fails the
  battery before any test runs, naming the entry and, for a ceiling,
  the ceiling.
- O4 A ROW RUNS ONCE: counted from the output (the sweep's package
  list omits every row; each row prints one `ok` or `FAIL` line of
  its own, once).
- O5 THE COVERAGE STAYS THE TOTAL: with the manifest in place, the
  merged profile's total is read, and `go tool cover -func` over
  `cover-total.out` lists the heavy packages' functions (a row's
  coverage is in the merged file, not lost with its removal from the
  sweep).
- O6 THE EMPTY MANIFEST: with an empty manifest the batteries run as
  before the step existed and print the none line.

## 7. The zones (one owner per file while this change is in flight)

- Zone A, the recipes: `justfile` (`_test-tier2`, `_test-full`, the
  `race_p` variable; the comment above `race_slots`).
- Zone B, the manifest: `scripts/test-heavy.txt` (new).
- Zone C, the docs: `docs-site/docs/developers/test-strategy.md` (the
  tiers table, the slots section, the load contract paragraph, a
  section for the manifest), `DEVELOPMENT.md` (the battery rows).

THE ORDER: `fix-lint-gate` lands first; this change second (the
justfile is shared: one owner at a time). `fix-load-class-reds` runs
in parallel: its zones (`internal/script/engine_test.go`,
`internal/live/lease_test.go`, `internal/query/fts_test.go` and two
new files beside it) are disjoint from the justfile and the manifest;
the page is shared and sequenced, its paragraph third. THE PAGE'S
FOUR-WAY ORDER: `docs-site/docs/developers/test-strategy.md` has one
owner at a time (AGENTS.md rule 3), and four changes in flight want a
paragraph in it: `fix-lint-gate` first (its gates table and lint
section), this change second (the tiers table, the slots section, the
load contract paragraph, the manifest's section), `fix-load-class-reds`'s
L3 paragraph third, `quarantine-web-red-set`'s L7 paragraph fourth
(the two siblings' specs carry the order; this section and the lint
design's section 9 carry it on this side). `DEVELOPMENT.md` is shared
under the same order (the lint change's catchup battery row, then this
change's battery rows). Each change's docs task waits its turn; its
code zones do not.

## 8. What stays out, and why

- THE SERVER BATTERY: it has its own bound (`SERVER_SHARDS x
  SERVER_SHARD_PARALLEL`, 4 x 6 live servers on 20 cores) and was not
  among the six cut; the advice did not name it. A cut in a shard
  during the evidence runs is a ledger item with its reading.
- TIER 1: it runs without `-race`, has the serial manifest, and is
  under the rig's promise; untouched.
- THE LOAD-CLASS REDS (the engine's golden and isolation tests, the
  live lease test): `fix-load-class-reds`, its own change (the
  advice's step 2), in parallel.
- THE TEMPLATE FIXTURE: `add-db-template-fixture` (step 3), the
  manifest's owner, after this change.

## 9. Risks and trade-offs

- The two-slot series is 2, 4 and 5 only (the arithmetic of the
  rule): a knee defined over the admitted candidates cannot be argued
  above 5. If 4 and 5 both cut a prior package with the slot held, the
  reading goes to the owner (the advice's "what would change my mind"),
  never decided in the lane.
- The heavy rows lengthen the battery on a quiet box (triage at its
  ceiling): the row is the honest number until its owner change empties
  it; the sweep's target is restated for the sweep alone (section 5).
- The measurement needs a quiet window on a box that is never quiet on
  its own: the master schedules it; a reading taken outside the
  promise's conditions is repeated, not argued with.
- A lower `-p` lengthens the sweep on a quiet box when the box is
  otherwise idle: that is the trade the advice makes (the gate's
  timing means nothing today when two gates run at once); the
  measurement shows its size.

## 10. Open questions

None. The slot count stays two, conditional on the coupling; the
default of `RACE_P` is a reading, not a question.
