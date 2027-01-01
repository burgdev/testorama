---
description: How Testorama tests itself, from the tiers and what each may touch to the eight laws of a test, the load contract and the rig, the serial manifest, the wait helper, the race slots and the gates a lane runs, with the line each one prints.
---

# The test strategy

This page is the law of Testorama's own tests: which gate runs what,
what a test may touch, the eight rules a test is written by, and the
lines to read when a gate is red. Every recipe named here exists in
the `justfile`, and every file and line cited exists in the tree.
Commands go through `just`; `just help` prints the grouped menu. The
justfile sets `TMPDIR` to `~/.tmp-ci` for every recipe (the root
filesystem sits under a disk cap that `go test`'s default temp
directory trips), and the scratch files, locks and logs this page
names live there.

## Run the gates

Three tiers, run through `just`. The ladder deletes no test: every
test runs in Tier 2 at `-race` or in Tier 3, and Tier 1 is the
smoke-fast loop.

| Gate | What it runs | Timeout | Where it runs |
| --- | --- | --- | --- |
| Tier 1, `just test` | the Go sweep of every non-server package (unit and integration, no race), then the serial manifest's packages one at a time, then the server package's unit tests with the smoke manifest, then web vitest | `go test -count=1 -timeout 10m` per package; vitest 20 s per test and hook (`testTimeout` and `hookTimeout` in `web/vitest.config.ts`) | the lane's inner loop, by hand; under 5 minutes on a quiet box; takes no slot |
| Tier 2, `just check` | format, lint (`scripts/lint-directives.sh`, then the plain `golangci-lint run ./...`), the race battery (every non-server package at `-race` with coverage, the heavy packages of `scripts/test-heavy.txt` alone under their ceilings, the server battery with the slow families carved out), vitest, two builds, the strict docs build, then the skill-links check, the layout check and the quarantine check | `-race -count=1 -p RACE_P -timeout 20m` for the sweep of non-server packages, the manifest's ceiling per heavy package, `SERVER_SHARD_TIMEOUT` (20 m) per server shard | the lane gate; a pull request runs of its legs those its diff selects (`.github/workflows/ci.yaml`, its `ci` job); the sweep in 15 to 20 minutes on a quiet box, a heavy package under its own ceiling; takes a race slot |
| Tier 3, `just release` | format, lint (`scripts/lint-directives.sh`, then the plain `golangci-lint run ./...`), the builds, the full race suite with every server IT (the sweep at `-p RACE_P`, then the heavy packages of `scripts/test-heavy.txt` alone under their ceilings), the e2e package, the journeys, the dogfood loop, the full web gates, the docs build | the race suite as Tier 2; the e2e package `-timeout 5m` (`just e2e`); each journey 30 s (`timeout` in `web/tests/journey/playwright.config.ts`) | `main`'s battery, once per train: CI's push gate (`.github/workflows/ci.yaml`, its `ci` job: the `journeys` legs, sixteen shards, and `e2e-dogfood`, which a pull request runs too when its diff selects it); hours; takes a race slot |

Beside the ladder sit the batteries and the lane's own runs:

| Recipe | What it runs | Timeout | Where it runs |
| --- | --- | --- | --- |
| `just test-saturated` | Tier 1 under the rig: one busy loop per core for the whole run | Tier 1's; only the per-package timeout is promised | the shared box only, by hand and when a change lands a load-class fix; takes no slot |
| `just check committed-full` | the committed tree at HEAD: build, vet, lint (the guard and the plain run, the same `just lint`), the full race suite, the web gates, the token lint, the vocabulary gate, the layout gate, the quarantine gate, then the docs leg (`just battery-docs`) | the race suite's | for a box of one's own and for the days CI cannot run; its race suite takes a slot |
| `just battery-docs [SHA]` | the docs leg: a local clone at the sha, offline installs, the whole docs build, a drift check, then the include-freshness probe: a marker planted on a file a page embeds, a second build, and a red naming the page, the file and the marker when the second build kept the first's content | two cold docs builds (about 100 s each on a quiet box; 156 s and 111 s under a load of 4 to 5) plus the installs | inside the committed-tree battery, and by hand after a landing that touches no Go |
| `just testf '<focus>' <pkg> [timeout]` | the focused run: one package's tests matching a pattern, at `-race` | the third argument, default 20 m | the lane's inner loop; takes no slot |
| `just check fast` | cached `go test` on the packages named, no forced race | `go test`'s default | the lane's inner loop; honours `GOFLAGS` |

Every recipe prints its own prefix, so a log reads by its lines:
`test(T1):`, `test(T2):`, `test(T3):` and `release(T3):` for the tiers' steps,
`stress:` for the rig (its report line last), `race-slot:` for the
slots, `docs build:` for the docs lock, `battery-docs:` for the docs
leg, `scale:` for the scale family, and `committed tree OK` as the
committed-tree battery's last line.

## The tiers, and what each may depend on

The ladder decides where a test runs and how often. What a test may
touch is decided by its kind, and the kinds are defined by what a test
does, not by the tier that runs it: a test that starts a child
process, opens a socket, reads a database file or a container, or
reads the wall clock as an input is an integration test, whichever
recipe runs it. Tier 1's Go sweep runs both kinds already (the e2e
tests of `cmd/testorama`, `cmd/testorama-srv` and the pool tests of
`internal/script` all spawn children). "Owns" means the test or its
recipe creates and destroys the resource inside the run.

| Kind | Runner | May depend on | Never depends on | Shape |
| --- | --- | --- | --- | --- |
| Unit (Go) | `go test`, in process | the package's own code, memory, `t.TempDir()` | the network, child processes, the wall clock, other tests' order | any parallelism |
| Integration (Go) | `go test`, the server battery, `t.TempDir()` | a SQLite file it owns (every server test environment boots from the template copy; the server test binary hashes at bcrypt's floor, while the cost law stays pinned in `internal/auth`), an `httptest` listener on an ephemeral port, a process it spawned, a container it started | a shared server, a fixed port, the demo's 8670 or `.demo/`, a sibling's state | `t.Parallel()` only when state is owned |
| Web unit (vitest) | `pnpm run test`, jsdom | fakes, the module graph, `tests/setup.ts` | a server, a browser | 20 s test and hook timeouts (`testTimeout`, `hookTimeout` in `web/vitest.config.ts`); a style-block pin binds selector, media and declaration by a parse of the rules, never a window of characters |
| Journey (Playwright) | `just journey`, one seeded scratch server (`_journey-serve`) | the scratch server's seeded data, stated by the journey itself | a previous journey's remembered state, a fixed port other than the recipe's | `workers: 1`, `retries: 0`, 30 s (`workers`, `retries`, `timeout` in `web/tests/journey/playwright.config.ts`) |
| Visual (Playwright) | `just visual`, the same scratch server (`_journey-serve`) | the frozen clock, reduced motion, UTC and en-US, committed baselines | the host's clock, locale or animations | `maxDiffPixelRatio` 0.001 (`toHaveScreenshot` in `web/tests/visual/playwright.config.ts`); baselines refreshed by hand |
| On demand | `just audit-frontend`, `just parity-capture`, the scale family (`just scale`) | a seeded demo; for a timed cell, a box the reference reads as quiet | nothing waits on them | never a gate |

An integration test boots its own world: when it needs a server, a
database or storage, it starts them itself on an ephemeral port under
`t.TempDir()`, and calls `t.Parallel()` only when it owns all of that
state. A test that reaches outside its kind (a test meant as a unit
test opens a connection or starts a process, or an integration test
reads a fixed port) is a review finding naming the dependency and the
kind it breaks.

A pin that reads a style block binds what it asserts to the rule that
holds it: the selector, the media prelude when the rule stands under
one, and the declaration in that rule's body, read by a parse of the
rules. It never reads a window of characters measured from another
rule, because a window pins the length of whatever stands between the
two, a comment included. Precedent: `fix-rl-quick-snap-spec` (the
ask-9 cell of `web/tests/mobileReportCompact.spec.ts` read 900
characters from the registry quick strip's base rule onward and went
red on `4b03b24d`, which kept both declarations the window read and
grew the comment before the snap rule; the product stood, the red was
ruled a stale pin, and the cell was re-cut to read the rule where it
lives: green with the comment moved, red under a named mutant).

## The eight laws

Each law is a requirement. Each carries the evidence that made it a
law and a precedent already in the tree; a law is not added to this
page without a ledgered item, a failing test or a recipe's behaviour
behind it.

### L1. No oracle waits on a transient state

A test waits for a stable fact: a row's value, a pass's state, a
child's greeting, a spawn epoch, an element's attribute. It never
reads a state that a fixed delay was meant to reach. The clock bounds
only how long the fact is awaited.

Why: `TestDefectCaseRuns` inserted its occurrences moments after a
confirm that starts a detached pass, so the pass's writes collided
with the test's; the journeys read `scrollTop` after a fixed sleep.
For journeys the law binds new code and the rows a change names; the
existing fixed waits are ledgered, not swept.

Precedent: `awaitRetriage` (`internal/triage/matcher_test.go`)
waits until the pass leaves `running`, through the one wait helper,
and `TestRetriageWaitIsAnchoredOnThePass`
(`internal/triage/retriage_wait_pin_test.go`) pins the anchor, so
a wait anchored on an earlier fact fails by line. In the journeys,
`awaitWalkDone` (`web/tests/journey/scale.e2e.ts`) waits for the
list's loaded count to reach the match set's total, and the scroll
journey polls the position (`expect.poll` on `mainScrollTop` in
`web/tests/journey/ds-runs-live.e2e.ts`).

### L2. No test kills or waits by wall clock alone

A kill is preceded by a check that the process is the test's: a
recorded pid, a verified executable, a process group it created. A
wait ends on a fact; the clock only bounds how long the fact is
awaited. A process is waited on once.

Why: an e2e cleanup blocked eight minutes in a channel receive inside
`Wait()` because a second `Wait()` ran beside the goroutine already
waiting; eight recipe sites killed whatever pid a stale pidfile named.

Precedent: the one-wait shape, `e2eProc`
(`cmd/testorama/e2e_test.go`): one goroutine waits, a cleanup
only observes that wait's return, and `TestE2ECleanupWaitsOnce`
(`cmd/testorama/e2e_test.go`) names any `Wait()` outside the
helper by its line. Every kill from a pidfile goes through
`scripts/stop-recorded-pid.sh`, which compares the process's
executable before it signals (`$exe` against `$expected`).
The plugin package's `TestMain` (`internal/plugin/host_test.go`)
owns its directory on every exit path.

### L3. Every timing bound that is added or widened states its margin and what it proves

A bound is written as what it proves plus the measured quiet time it
is a multiple of. A clock that is not the oracle under test is set
wide enough that it cannot be the thing that ends the scenario on a
saturated box. Existing bounds are grandfathered (the Go tests hold
about 544 literal bounds without the comment; they are ledgered, not
swept); the law binds the bounds a change adds or widens.

Why: `TestStackOracle` widened the result wall and not the job
budget, so under the rig it read a clock breach where it meant to see
the call-stack limit.

Precedent: `TestStackOracle` (`internal/script/engine_test.go`)
carries the job budget beside the wall, with its quiet and rig
readings in the comment above it; `soakLimits()`
(`internal/script/worker_test.go`) is a clock wide open on
purpose, with the reason; the security suite's 150 s "covers the cold
leg with margin" (its `timeout` key's comment,
`web/tests/security/playwright.config.ts`); the
import walk's budget header (`internal/importfmt/parallel_perf_test.go`)
measures its shape lane by lane. Through the one wait helper the
margin lives in the type (`wait.Bound` in `internal/testutil/wait/wait.go`).

A product time bar, a latency the product claims, is asserted in the
build that measures the product: the non-race build (`just test`,
Tier 1). A race build measures the detector's overhead, so a bar widened
for it is an arbitrary number; under the detector the test records its
reading with the build's name and skips, never passing on the
unasserted bar. A non-race quiet reading above half the bar is the
product's problem and goes to its owner as a product fix, never into a
wider bar. The clause binds bars added or widened from
`fix-load-class-reds` (2026-11-29) on; the race-build bars already in
the tree (importfmt's perf smoke, the srv startup budget, the soaks) are
ledgered, not swept. Precedent: `TestMessageSearchOwnerShapeEvidence`
(`internal/query/fts_test.go`) reads its build from the race pair
(`fts_race_test.go`, `fts_norace_test.go`) and asserts its 100 ms bar
only where the detector is off.

### L4. A gate or a security-critical oracle is proven red under a named mutant

The mutant is the defect the oracle exists for, planted in the test
or in a scratch copy; the oracle fails naming it; the red run is
recorded in the change that adds the oracle. An oracle that can skip,
or walk nothing, refuses to pass silently when it does.

Why: the vacuous-pass class the battery keeps fixing. A cgo soak once
skipped itself on every host; a walk had a sites floor; the
vocabulary gate passed on an empty file list until it refused one.

Precedent: `TestPerfSmokeBudgetRedsOnSerialWalk`
(`internal/importfmt/parallel_perf_test.go`) is the import
budget's teeth; `scripts/check-vocabulary.sh` refuses a walk of fewer
than ten files (its `$checked` floor); the static pins of L1 and L2
each name their mutants in their comments.

### L5. Fixtures own their resources

A fixture that creates a directory records it before the first
fallible step and removes it on every exit path of the package. A
fixture that starts a process records the pid, starts it in its own
process group where it has children, and ends the group within a
stated bound.

Why: the e2e binary's build directory leaked on every failed build
(one directory under `TMPDIR` per run); the e2e cleanup hung.

Precedent: the e2e build (`e2eBuild` in `cmd/testorama/e2e_test.go`) records
its directory before the build, and the package `TestMain`
(`cmd/testorama/sandbox_worker_e2e_test.go`) removes it on every
exit path, a failed removal failing the run; the plugin `TestMain`
(`internal/plugin/host_test.go`); the rig's traps
(`scripts/stress-run.sh`, its `finish` trap).

### L6. Tier 1 is green on a saturated box

Correctness is promised under one busy loop per core for the whole
run; the time targets are a quiet box's. The promise is Tier 1's (the
Go sweep, the server slice and the vitest slice `just test-saturated`
runs). A test that fails only there is a load-class defect of the
test (its budget or its oracle), never "the box was busy", and gets a
disposition in the change that finds it. The rig runs on the shared
box only: a CI runner's few cores make one hog per core a different
load, and the rig is not a CI leg. A tier may assume of the host the
per-package timeout (600 s) and nothing else: no free core, no quiet
clock.

Why: three lanes share the box, and a test that needs a quiet box is
red every time another lane runs.

Precedent: `just test-saturated` runs `just test`
under the rig, and its report line
(`scripts/stress-run.sh`, its `finish` report line) is the proof a run was saturated. This
change's own before run read the pool tests red under the rig at
`cpu-busy=99% peak-runnable=98`; after the fixes they were green
under the same rig.

### L7. No red stays without a disposition

A red at HEAD carries one of three dispositions in a committed place
before its suite is called green: fix (the change that owns it, with
its task), quarantine (an in-file expected-failure annotation that
runs the test, with a reason and an owner, lifted the moment the test
passes), or delete (only with the ruling that retired the assertion).
A test is never deleted for being red.

Why: eighteen journey reds with no disposition; four web specs in the
"long-standing red set".

Precedent: `scripts/check-quarantine.sh`
runs in Tier 2 (`just check`, where `_ci` calls it beside the
skill-links check), in the web gates (`just check web`, Tier 3's
`_web-test`), and in the committed-tree battery; it fails on an
annotation without its reason or its
owner, and counts them; the audit's coarse-pointer cell
(`web/tests/journey/audit-cells.e2e.ts`, "the coarse-pointer floor at
390 on the defects surface") carried both under its quarantine and was
lifted with its fix, as the comment above the cell records.

A bulk quarantine is a dated, owned list that only shrinks. When a
suite carries more reds than one change can disposition one by one,
each red may take the quarantine form above with ONE owner, the change
that will sweep them, on three bounds: the list of the quarantined
tests is printed in the change's proposal (file and title, with each
test's first error line), and only tests on it carry that owner; no
new entry joins the list (a red found later gets its own disposition
by its cause); the count only falls, since the form lifts itself the
day the test passes, and the owner change cannot archive while one
remains. The cost is recorded: an expected failure also passes on a
NEW failure mode, which is why every Reason line carries the error the
quarantine was placed for, and the sweep compares before it lifts.
Precedent: `openspec/changes/quarantine-web-red-set` (244 tests, 44
files, the reading at `197c6946`, 2026-11-29).

### L8. A cell restores what it stubs

A stub of a global dies with its cell: a viewport stub lives inside its
cell, and a file's run leaves no stubbed global behind it. Where a
cell's body cannot be trusted to restore (a red path, a timeout), the
hook that owns the stub's scope asserts the stub is gone, so a leaked
stub reds at its own cell in every cell order.

Why: the popover-390 cells of `web/tests/reportV3RunSwitcher.spec.ts`
stubbed `documentElement.clientWidth` to 390 and never restored it; the
engine's `isTabbable` found nothing in jsdom under the stub, and the
row-semantics cell carried an un-stub workaround to read the engine's
own state.

Precedent: the same describe holds its spy in `try`/`finally` and its
own `afterEach` asserts the getter reads 0 after each cell, so the
mutant that drops the restore reds in every cell order
(fix-run-switcher-spec-spy-leak).

## The load contract

A tier makes two kinds of promise, correctness and speed, and says the
conditions its correctness promise names.

Correctness on a saturated box, for Tier 1. Every test in Tier 1
passes while one busy loop per core runs for the whole run. A test
that fails only there is a load-class defect of the test, never "the
box was busy".

Correctness on this box with a slot held, for Tier 2 and Tier 3. The
promise, in the advice's words (openspec fix-race-battery-shape,
design 5): "Tier 1 is green under the rig (R1). Tier 2 and Tier 3
promise green on this box with a slot held, at `RACE_P`, alongside at
most `race_slots` batteries plus any Tier-1 lanes. They make no
promise under the rig." The Tier-2 rig run stays owed (`just
test-saturated` runs Tier 1 only; a `check-saturated` recipe is a
later change's work), and until it exists this is what the two tiers
promise. What it means for a red: a package not named in the
heavy-package manifest that is cut at the sweep's 20 m in a battery
that held a slot, at `RACE_P`, with no load on the box other than the
slotted batteries and Tier-1 lanes, is a budget defect to disposition
in the change that finds it: never "the box was busy", never a row in
the manifest and never a wider sweep. A run taken outside these
conditions (a lane's private soak, a rig, a build) is not evidence of
anything: it is repeated under the promise's conditions, and the load
is named in the note. The server battery keeps its own bound
(`SERVER_SHARDS x SERVER_SHARD_PARALLEL`), which `RACE_P` does not
bound; the committed-tree reading of 2026-12-06 (the server test binary
hashes at bcrypt's floor and every test environment boots from the
template copy: `fix-server-battery-bound`) ran its four shards in 4.4
to 6.3 minutes on a quiet box, 261 to 376 s against the 1200 s bound,
with the bound staying 20 m; the promise also rests on the evidence
that no shard was among the six cut on 2026-11-29, and a shard cut in
an evidence run is a ledger item with its reading, never a silent red.

Speed on a quiet box. Tier 1's under 5 minutes and the Tier 2 sweep's
15 to 20 minutes hold when the box is quiet; a heavy package's ceiling
(`scripts/test-heavy.txt`) is that package's honest number until its
owner change empties the row, and the tier's target is not read as
covering it. On a saturated box only the
per-package timeouts are promised, and one that fires is a failed
budget to disposition.

The contract runs on the shared box only. A CI runner has a few
cores, so one hog per core is a different load there (heavier per
test, lighter in total) and its result is not comparable.

### The rig and its report line

`just test-saturated` is `bash scripts/stress-run.sh "$(nproc)" just test`.
The rig starts one busy loop per core, records
their pids, runs the command in the background in its own process
group, samples the load every half second, ends the hogs on every
exit path, and prints one report line last. This is the line of this
change's before run, its log `$TMPDIR/ats-saturated-before.log`:

```text
stress: cpu-busy=99% peak-runnable=98 loadavg(start)=1.49 9.45 12.57 loadavg(end)=24.87 33.15 27.69 rc=1
```

CPU busy percent over the run, the peak count of runnable tasks as a
running maximum, the load average at both ends, the command's exit
code. On a red run `just` adds its own one-line trailer after it. A
log without the line did not run under the rig, and a run without it
is never cited as a saturated run.

What the rig refuses, and what it never does:

- It admits a run on the count of live hogs, never on system-wide CPU:
  another lane's load is not this run's hogs. A run whose recorded
  hogs are not all alive is refused (`stress: refused, <k> of <n> hogs alive`),
  exit 2, and prints no report line. A hog count above `nproc` is a
  usage error.
- It ends the RECORDED pids only, never a count of busy loops by
  command line (other lanes' hogs share it), and after the stop checks
  that none survives: a survivor is a leak and fails the script, exit
  3. A hog checks once a second that the rig is alive and ends itself
  otherwise, so even a KILL of the rig leaves none.
- A signal sent to the rig's own pid (INT, TERM or HUP) is forwarded
  to the command's group at once (`scripts/stress-run.sh`, `forward`), and
  the rig exits 130, 143 or 129 within a stated bound of 5 s; a
  command that outlives the bound is killed by its recorded leader
  pid, in a line.

Run the recipe in the foreground. A rig backgrounded with `&` from a
non-interactive shell ignores INT by POSIX and cannot trap it back;
TERM and HUP reach it.

When a change lands a load-class fix, its tasks run the named tests
under the rig before the fix (the red recorded) and after it (the
green recorded), each with its report line, then at `-race` on an
idle box. A package red under the rig even alone is not a manifest
row (next section): it is a budget defect to fix.

## The serial manifest

`scripts/test-serial.txt` names Go
packages that run one at a time after Tier 1's parallel sweep, in the
file's order. Its header is the contract:

- One package path a line, from the repo root, exactly as `go list ./...`
  prints it without the module prefix.
- A comment directly above each entry, with no blank line between,
  states the load sensitivity the package cannot shed and cites the
  saturated run that showed it. The file's header (everything before
  its first blank line) is never a reason; a bare `#` is not one.
- The manifest starts EMPTY (its header says so). A row is added only
  by a change that showed the test red under the rig after the
  load-class shapes were applied and green alone in the serial leg
  under the rig, and is removed by the change that makes it hold. No
  test is skipped by the manifest: the package runs in full, alone.
  The first two rows landed with this change: `internal/auth`
  and `internal/ingest` (their rows in `scripts/test-serial.txt`),
  each a fixture that migrates a
  fresh database per test, a cost and not a time oracle, cut at 10 m
  in the parallel sweep under the rig and green alone under it, with
  the runs cited above each entry.

`just test` runs its guards first, then drops every named package from
the sweep by an anchored exact match on the whole path (`grep -vxF`),
so an entry like `internal/query` drops that package alone and its
subpackages stay in the sweep,
then runs each one alone after the sweep as `go test -count=1 -timeout 10m`.
No `-p 1` (a no-op for one package) and no `-parallel 1` (an
in-package race is not a manifest row's to hide). The step prints
`test(T1): serial packages: none` when the manifest is empty, so an
empty manifest is told from a broken one, and otherwise
`test(T1): serial packages: 2, one at a time` with a
`test(T1): serial: <module>/<package>` line per row. The guards fail
the tier naming
the entry when it names no directory, has no reason, is named twice,
or names a package the sweep does not run (`internal/server`, which
has its own slice). Tier 2 does not read the manifest: the race
batteries have their own, the next section.

## The heavy-package manifest

`scripts/test-heavy.txt` names the Go
packages whose cost is a known fixture, so that each runs alone after
the race batteries' sweep instead of being cut in it (openspec
fix-race-battery-shape, design 4). It is a dated debt list with an
owner change, not a wider sweep: the sweep's ceiling stays
`-timeout 20m`, and a cut there is still a budget defect. Its header
is the contract:

- One entry a line, `<package path> <ceiling>`: the path from the repo
  root, exactly as `go list ./...` prints it without the module
  prefix, and a ceiling of the shape `<integer><unit>` with the unit
  `s`, `m` or `h` (a shape `go test -timeout` takes unchanged; a
  compound Go duration such as `1h30m` or `20m0s` is refused), above
  the sweep's 20 m. A package that fits the sweep is not heavy.
- A comment directly above each entry, with no blank line between,
  carries the measured reading alone at `-race` on a quiet box, the
  log under `$TMPDIR` that showed it, the margin the ceiling adds, the
  slot-held reading that proves the ceiling and the owner change. The
  file's header is never a reason; a bare `#` is not one.
- The guards fail the battery before any test runs, naming the entry
  (a ceiling names the ceiling): an entry naming no directory, an
  entry without its reason, an entry the sweep does not run
  (`internal/server`, which has its own slice), a
  duplicate entry, a ceiling not of that shape, and a ceiling at or
  under 1200 s.

Both batteries drop every named package from the sweep by an anchored
exact match on the whole import path (the module-prefixed path, as the
serial manifest's match), so a row runs once and its subpackages stay
in the sweep, then run each one alone after the sweep, in the file's
order, as `go test -race -count=1 -timeout <ceiling> <module>/<package>`,
inside the slot the battery holds. No `-p 1` and no `-parallel 1`, for
the serial manifest's reasons. Tier 2 writes each row's cover profile
to `$TMPDIR/heavy-<package>.cover` (the path's slashes as underscores)
and merges it into the total after the shards', so a row dropped from
the sweep never drops from the coverage. The sweep's first line says
how many packages are held, and the step prints one line per row
(the numbers are that run's, not the default's):

```text
test(T2): non-server packages at -race + coverage (p 5; 2 heavy package(s) held for the heavy step)
test(T2): heavy packages: 2, one at a time
test(T2): heavy: internal/triage at -race, ceiling 45m
```

Then the package's own `ok` or `FAIL` line, alone. An empty manifest
prints `test(T2): heavy packages: none`, so it is told from a broken
one. In `_test-tier2` the order is the sweep, the heavy
step, the server battery, the merge; in `_test-full` the server
battery, the sweep, the heavy step. The heavy step
always follows the sweep, so a red sweep fails fast before the long
rows. Tier 3 prints the same lines under `test(T3):`.

The list only shrinks. A row is founded only by a reading: the
package cut at 20 m at the measured `RACE_P` on a quiet box with the
second slot held (the change's task 2), with each reason carrying the
reading, the log, the margin and the owner. A row is removed by the
change that makes the package finish under 20 m at `RACE_P` on a quiet
box with the slot held; a ceiling is never raised, and a row is never
added after the founding, since a new cut is a budget defect under the
load contract (two sections up), never a row. The list's owner is
`add-db-template-fixture`, the once-migrated template database copied
per test, which empties it; the review enforces the shrink, because no
script can see history in a `git archive`. Why a manifest and not a
wider sweep: the serial manifest's answer, a timeout hides a budget
that disagrees with the box; here the manifest names each dated debt
with its reading, its proof and its owner, so the debt is visible
until it is paid. The same package may sit in both manifests
(`internal/auth` and `internal/ingest` do), for the same reason in two
tiers: Tier 1's sweep is without `-race` and its ceiling 10 m, the
race batteries' sweep is at `-race` and 20 m; the two files are
independent and neither reads the other.

The admission test for a row is green in the serial leg under the
rig. Under `just test-saturated` the hogs run through the serial leg
too, so the leg removes only the gate's own parallel sweep; a test
whose oracle is a time still sees a saturated box. A package that is
red under the rig even alone is a budget defect to fix, since a row
that cannot be proven green hides a red. Why a manifest and not a
wider `-timeout`: a timeout hides a budget that disagrees with the
box, and the manifest says which budget and why.

### The database template fixture

The list's owner is in the tree. The test-only package
`internal/testutil/dbtemplate` (`internal/testutil/dbtemplate/dbtemplate.go`,
its package doc) runs the embedded migrations once per test binary and hands every test a
byte-identical copy of the migrated file (openspec
add-db-template-fixture, design 2 to 7). A test that needs a migrated
SQLite database asks for a copy and opens it as it opened its fresh
file, with no `Migrate`; its package's `TestMain` removes the
-template's root on the binary's own exit:

```go
// a routed helper: the copy, the open, no Migrate
func testDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// the package's TestMain: the template's root is removed on the binary's own exit
func TestMain(m *testing.M) {
	code := m.Run()
	if err := dbtemplate.Remove(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if code == 0 {
			code = 1 // a leak of this binary's own root is its failure, not a warning
		}
	}
	os.Exit(code)
}
```

These are the shapes the tree carries, auth's `testDB`
(`internal/auth/store_test.go`) and its `TestMain`
(`internal/auth/dbtemplate_main_test.go`), their comments shortened. The
contract, point by point (design 2 to 7):

- One build per binary, never across runs. The first test to ask builds
  the template; every test after it, the `t.Parallel()` ones included,
  copies, and a caller that arrives while the build runs waits on the
  once. The build is `db.Open` and `(*DB).Migrate`
  (`internal/db/db.go`), the path
  production uses, and nothing else: the helper runs no migration logic
  of its own and one statement, the WAL checkpoint before its close; its
  zone test pins both facts on the sources
  (`internal/testutil/dbtemplate/zone_test.go`,
  `TestZoneHStaticPinNoMigrationLogicOfItsOwn`) and the zone H guard
  keeps the package out of every product file
  (`internal/testutil/wait/zone_test.go`, `TestZoneHNoProductFileImportsTestutil`).
  The build runs under a
  context of its own, never the first asking test's, since the template
  serves every test in the binary. Nothing is left under `$TMPDIR` for
  another binary or another run to read (a test may use only resources
  it owns), and the price is one migration per binary per run, paid by
  its first asker.
- The key is the digest of the migrations set
  (`key` in `internal/testutil/dbtemplate/dbtemplate.go`): the SHA-256 over
  the name, the byte length and the bytes of every file
  `db.MigrationsFS(db.DialectSQLite)` lists, in sorted name order; the
  template is `<root>/template-<digest>.sqlite3`. A migration added,
  renamed or edited changes the digest, so each means a new template and
  never a reused one; a Postgres twin's edit changes nothing, since the
  twin is hidden from the SQLite set. A key that was the largest
  migration number alone would read equal on an edited and on a renamed
  migration: `TestKeyDiffersForEveryChange`
  (`internal/testutil/dbtemplate/dbtemplate_test.go`), fed two
  in-memory sets, is red under that mutant and green on the digest
  (design 3, L4).
- A copy is what a fresh `Migrate` leaves a file: the schema, the
  migrations' own rows and no row a test wrote. A test seeds its rows
  into its copy, after the copy, as it did after its fresh migration.
  The template is never written after its build (it is `0o444` and its
  path is not handed out); the copy is `0o644` under the test's own
  directory, which `t.TempDir()` removes, and its `-wal` and `-shm`
  files are created beside it by the first open. A second connection (a
  foreign writer holding the lock) opens on the copy's path, as it did
  on the fresh file's.
- The ask fails loudly. `Copy`
  (`internal/testutil/dbtemplate/dbtemplate.go`) fails the test
  naming the reason when `dir/name` exists (nothing is written over it:
  a helper routed onto a restart path fails instead of resetting the
  test's state to an empty copy), when the build failed (the error names
  the migration and is served to every test that asks; an empty or a
  partial template is never served) and when the copy's size is not the
  template's.
- The root and its lock. The template lives under a root the binary
  owns, `os.MkdirTemp("", "testorama-dbtemplate-")`, recorded before the
  first fallible step after it (L5). Its `owner` file is opened without
  truncation, flocked exclusively without waiting, and holds the binary's
  pid; the descriptor is held for the root's life, so the lock frees when
  the binary ends, by any path, and when `Remove` has taken the root
  away, and no earlier (a race slot's shape, two sections down). The
  build line is printed once,
  `dbtemplate: root <root> pid <pid>`
  (`internal/testutil/dbtemplate/dbtemplate.go`, `buildTemplate`). The lock guards no
  build (the once does): it is the ownership fact the next build's
  sweep reads.
- Removed on every exit path (L5), by two agents, because `m.Run()` does
  not return on every exit. The routed package's `TestMain` calls
  `dbtemplate.Remove()`
  (`internal/testutil/dbtemplate/dbtemplate.go`) after `m.Run()` and
  before `os.Exit`, in the e2e harness's shape
  (`cmd/testorama/sandbox_worker_e2e_test.go`): a failed removal is
  printed to stderr and turns a zero exit code into one. Before any
  build, and twice, `Remove` is a no-op, and it removes the binary's own
  root and no other. A routed package that had no `TestMain` gains one
  whose only business is the removal; one that had one (triage's,
  `internal/triage/plugindetector_main_test.go`) gains the call beside
  its own. The exit the binary cannot run, a `-timeout` panic or a
  SIGKILL, leaves the root until the next build's sweep
  (`internal/testutil/dbtemplate/dbtemplate.go`, `sweepDeadRoots`): a root younger
  than a minute is left whatever its files (its maker may stand anywhere
  between the root's creation and its lock); past that grace, a root
  whose `owner` lock the sweep takes is a dead binary's and is removed,
  a root with no `owner` file is removed too, and a root whose lock is
  held is a live binary's and is left, whatever its age. So the proof
  is by pid, never by a count of roots (`$TMPDIR` is every worktree's):
  after a routed package's run that ended by its own exit, no root names
  the run's pid in its `owner` file.

Which packages are routed, and which are not. Routed: the five packages
of the manifest's founding, `internal/triage`, `internal/auth`,
`internal/ingest`, `internal/query` and `internal/ops`, every root
helper and inline site that opened a fresh file and migrated it (a
derived helper follows its root and is not edited), each binary with
its `TestMain` of the removal. Not routed, by class, because the
template is not what those tests ask for. A migration-path test's
subject is the path (the upgrade families' hand-stamped pre-states,
crash resumes and down walks; `TestMigrateSQLite`, which migrates
twice), which it needs and not a copy of its result. A no-schema test
opens a file to test the pool or the one-shot pass that migrates
(`sqlitePassDB`, `internal/ops/oneshot_test.go`). A baseline-copy
test opens a copy of an owner-shape specimen (env-gated by
`TESTORAMA_SPECIMEN_COPY` and `TESTORAMA_USAGE_SPECIMEN`), whose rows are
its subject: an empty template in their place would be a different test
that still passes, because the test skips when the variable is unset.
And an internal test of `internal/db` (a `package db` file) cannot
import the helper, since the helper imports `internal/db` and Go
refuses the cycle in test. Two more stand apart: the ingest seeder's
test (`internal/ingest/owner_shape_seed_test.go`), whose database is the
test's product, and the Postgres suites, which start a container per
test and prove the portable SQL on the other engine. `internal/db`
itself is recorded and not routed, by the bar of design 8 (a package is
routed when the migration's cluster is a tenth or more of its quiet
wall, counted over the tests the lanes can reach): db's cluster is
58.5 percent of its wall but the cycle and the upgrade walks hold it,
leaving the fixture 2.8 percent, about four migrations against one
build; no file of the package is edited.
The serial manifest's two rows (`internal/auth` and `internal/ingest` in
`scripts/test-serial.txt`) name this fixture as the real fix and
leave by their own law, green in Tier 1's parallel sweep under the rig,
a reading this change does not schedule.

What a copy changes for a test. On a fresh file `Migrate`'s passes
opened the pools' connections before any test statement; on a copy the
test's own first statements open them, and each open pays the DSN's
pragmas and the WAL files (130 to 200 ms under `-race` in the ops
lane's scratch reading, against 0.18 ms on a fresh file after
`Migrate`). A test that reads the wall clock before its first write and
holds that time against a shorter bound goes red on the copy: the ops
lease tests, stamped from the wall clock under TTLs of 50 and 80 ms,
were red five runs of five on a copy and green five of five on the
fresh file, and now take their clock through the product's seam
(`ClaimJob`'s `now` in `internal/db/jobs.go`; `RegistryOptions.Now`
in `internal/ops/jobs.go`), as the steal-margin test beside them
always did. A read connection first opened while the write pool held a
transaction met a product lock on the way, the `auto_vacuum` pragma
taking the write lock from every connection's DSN; that is fixed in the
product (the pragma rides the write pool's DSN alone,
`openSQLite` in `internal/db/db.go`), and the fixture carries no
workaround for it.

A row leaves by its leaving reading, the manifest's own letter above;
the alone readings below are not it. The leaving reading is taken where
the package will live, in the sweep: in a committed-tree clone at the
landing sha whose manifest carries the row removed (uncommitted in the
clone, exactly what lands), `just _test-tier2` at the
measured `RACE_P` with the second slot held by a real
second battery started first in another clone at the same sha, and no
vitest or Playwright lane beside it, since the reading holds both
slots. The package's `ok` line with its time under 1200 s is the
reading; the rule's line after the take and the log's probe lines
before and after are its proof; one run serves a lane's packages. The
master, the file's one writer, removes the row at the landing, and the
committed-tree battery prints the package's `ok` line in its own sweep
(design 9). No row has left yet: every leaving reading is owed to the
quiet window.

The alone readings of this change's rows: each the package alone at
`-race -count=1` through `just testf '.' './internal/<pkg> -v' <ceiling>`
inside a race slot taken by hand, on the night of
2026-12-03, its wall the `ok` line's, the logs under `$TMPDIR` (design
8). Each log is read by the strategy change's own method (its task
3.7): every test's time from its `--- PASS` line, the cluster of tests
at the migration's time, and the cluster's share of the wall.

| Row | Before | After | The migration's cluster | The logs |
| --- | --- | --- | --- | --- |
| `internal/triage` 45m | owed on a box at speed: the lane's attempt (81 tests in 929 s, on a box at a quarter of its speed) was stopped by the lane, and 3.7's reading stands as the before, 36.3 min | 18.4 min (1106 s), 372 pass, 1 skip, on the lane's tree carrying its workaround, since dropped; the landing tree's reading is owed | 210 of 366 tests (56 percent) to 1 | `dbt-t-logs/before-1.log`, `dbt-t-logs/after-3.log` |
| `internal/auth` 25m | 33.4 min (2005 s), 134 pass | 9.1 min (548 s), 134 pass | 52 tests, 29.0 percent of the wall, to ten (the build, one through a helper since routed, eight of the package's own CPU work) | `dbt-ai-logs/before-auth-2.log`, `dbt-ai-logs/after-auth.log` |
| `internal/ingest` 25m | 26.0 min (1562 s), 191 pass, 3 skip | 3.7 min (220 s), 191 pass, 3 skip | 134 tests, 61.4 percent, to five (the build, three through a helper since routed, one at its own cost) | `dbt-ai-logs/before-ingest.log`, `dbt-ai-logs/after-ingest.log` |
| `internal/query` 25m | 25.1 min (1506 s), 225 pass | 7.9 min (473 s), 225 pass | 161 tests, 84.1 percent of the test-time sum (the package is parallel), to 17 | `dbt-dqo-logs/before-query.log`, `dbt-dqo-logs/after-query.log` |
| `internal/ops` 25m | 36.2 min (2173 s), 119 pass, 2 skip | 11.1 min (666 s), 119 pass, 2 skip | 90 tests, 62.6 percent, to 5 | `dbt-dqo-logs/before-ops.log`, `dbt-dqo-logs/after-ops-2.log` |
| `internal/db`, no row | 13.5 min (810 s), 63 pass, 3 skip | not routed | 42 tests, 58.5 percent, of which the routable share is 2.8 percent | `dbt-dqo-logs/before-db.log` |

The first asker of each after run carries the one build (9 to 27 s at
this box's clock) and is the one test of a routed package still at a
migration's time. Query is the parallel package: 180 of its tests ran
in parallel in the after log, the askers among them copying one
template under the detector with no report. Of its seventeen tests
left in the band, nine went through a helper that arrived after the
design's tree (routed in the lane's fix round), two are Postgres
twins, five are routable tests at their own cost and one reaches no
database; ops's five: three through the two post-design sites, routed
in the same fix round, the one-shot pass that migrates, and the first
asker's build.

The box's clock, named. Every reading above was taken with the governor
at `powersave` on every core (the box law A3 unheld), the busy cores at
400 to 2900 MHz of 4700 under a power limit, and other lanes' compiles
beside; the probe cannot see a slow clock. CPU busy percent over 200 ms
of `/proc/stat` read under the house threshold of 50
(`srvStartupQuietBusy` in `cmd/testorama-srv/startup_test.go`) on both
sides of every auth,
ingest, db, query and ops reading, quiet by the probe, so those logs
carry a `clock:` line beside each probe line, the largest CPU frequency
at that moment: 1000 to 4078 MHz of 4700 across them. The walls are this
box's and are not the manifest's numbers, which were read at full
clock: its rows carry auth at 13.9 min, ingest at 15.2, ops at 12.7 and
query at 14.2 alone on a quiet box, and this change's before walls read
33.4, 26.0, 36.2 and 25.1. The shares are ratios and read the same at
either clock; a before against its after carries some of the box, since
the two were not taken at one clock. Three triage readings had a probe
above 50 on one side and are readings to repeat, as the rule says,
never argued with. A before reading at speed for triage and every
leaving reading are owed to the quiet window, and until each is taken
its row stays, the honest number.

## The one wait helper

A new or widened wait goes through the test-only package
`internal/testutil/wait` (`wait.For`, `internal/testutil/wait/wait.go`). This
is the declaration the tree carries, `retriageWaitBound`
(`internal/triage/matcher_test.go`), its comment shortened:

```go
// quiet box: 2026-11-28, the shared box at a one-minute load of 2.8 to
// 8, WITHOUT -race. TestDefectCaseRuns' members pass left running 1 to
// 35 ms after its confirm (medians 11, 13 and 17 ms). Declared at 40 ms,
// above the worst reading, times 125: 5 s. Under -race (just testf) the
// same pass took 111 to 616 ms at a load of 7: an 8x margin at the worst
// reading, one margin<10x record.
wait.For(t, retriageWaitBound, func() bool {
    return status.State != ReTriageRunning
})
```

- The bound is `Quiet` multiplied by `Multiple`. A `Bound` with a
  zero `Quiet` or a `Multiple` below one is refused: `For` fails the
  test at once, naming the field. A bound cannot be written without
  its measurement and its multiple, so L3 moves from a comment into
  the compiler.
- The declaration's comment says whether `Quiet` is the quiet box's
  or the rig's, since the two differ: `// quiet box: 40 ms (TestDefectCaseRuns, 2026-11-28)`
  or `// rig: 40 ms (under scripts/stress-run.sh, 2026-11-28)`.
- On failure the message names what it waited for, the bound, the
  quiet time and the multiple.
- On success it logs the measured time against the bound, with a
  greppable `margin<10x` marker when the bound divided by the
  measured time is below ten. A record line from a real run, under `-race`:

```text
wait: the pass leaves running: 100.301848ms of the 5s bound (quiet 40ms x 125), 6 checks, margin=49.8x
```

It records and never asserts. Checking the measured multiple at run
time would turn a wait into a time oracle, the load-class failure
this change exists to remove; the record is evidence for the next
bound, greppable by hand, and no recipe reads it as a verdict. The
scope is new and widened waits: a non-wait bound (a job budget, a
pool limit) keeps L3's comment form, and a time oracle stays per
test. In the tree: `retriageWaitBound`
(`internal/triage/matcher_test.go`) and the e2e cleanup's
`e2eCleanupBound` (`cmd/testorama/e2e_test.go`), both declared with
their quiet readings in the comments above them.

## The two slots of the heavy race batteries

The two heavy race batteries, `_test-tier2` and `_test-full`, each
take a machine-wide slot before any of their work runs. Two race suites
beside each other turned a five-minute suite into a fifteen-minute crawl,
and the box's
load reached 31 on 20 cores; the slots remove that one contention.
The count is one variable, `RACE_SLOTS`, and the
recipes ship with two slots until the owner rules otherwise. The count
stays two, conditional on the rule below: the lane gate of 2026-11-29
cut six packages at 20 m in one sweep, and the cause was the
unbounded `-p`, not the second slot (openspec fix-race-battery-shape,
design 2).

The batteries' parallelism is one variable too, `RACE_P`
passed to `go test` as `-p` for the sweep in both
batteries. It bounds how many race binaries
build and run at once, the multiplier behind those six cuts: the sweep
ran at the default, GOMAXPROCS, up to 20 race binaries in each of two
slots, every binary fanning out inside through `t.Parallel`.
`-parallel` is not touched, since a smaller one would starve
`t.Parallel` inside a package and hide an in-package race. A rule ties
the parallelism to the slot count before the slot is taken,
`RACE_P x race_slots <= ncpu/2` (integer arithmetic, the division
floored): half the cores and not all, because a race binary's own
`t.Parallel` fans out and Tier-1 lanes share the box by law. A product
above the bound refuses with exit 2 and runs nothing, before any slot
file is opened; an empty, non-numeric, zero or negative `RACE_P` is
refused the same way, like an invalid slot count. The rule's line
prints right after the take line in every log, the proof that it was
applied. The refusal, then the rule's line, from runs on this box:

```text
race-slot: RACE_P 6 x 2 slot(s) = 12 > ncpu/2 = 10 (ncpu 20): lower RACE_P or RACE_SLOTS
```

```text
race-slot: RACE_P 5 x 2 slot(s) = 10 <= ncpu/2 = 10 (ncpu 20)
```

On this box (20 cores) two slots admit `RACE_P` up to 5 and one slot
up to 10. The default is the measured knee, chosen on a quiet box over
the candidates 2, 4 and 5, quiet and with the second slot held (the
change's task 2), and written into the variable with its readings: the
sweep took 83, 52 and 44 minutes quiet and 100, 69 and 57 beside a
second battery (2026-11-29), so the knee is 5, the only candidate within
a tenth of the fastest in both series; a run with `RACE_P` set above the
rule is refused.

A slot is an exclusive `flock` on `$TMPDIR/testorama-race-slot.<n>`,
one directory for every worktree of the machine, held on a descriptor
opened without truncation for the work's life and inherited by the
work's children on purpose: the slot frees only when the holder's
whole process tree has ended, by any path. The holder writes its pid
into the slot file after it takes it, because `flock` reports no
holder. A run that finds every slot taken takes whichever is released
first, and prints that it waits and a holder's pid. The lines, from a
run that found both slots taken and then took one:

```text
race-slot: waiting: all 2 slot(s) taken (slot 1: holder 2967379; slot 2: holder 2967429 has ended; its process tree still holds the slot); taking whichever is released first
race-slot: still waiting: slot 1: holder 2967379; slot 2: holder 2967429 has ended; its process tree still holds the slot
race-slot: took slot 2 of 2 (holder pid 2967457; /home/tobias/.tmp-ci/testorama-race-slot.2)
```

A waiter whose printed pid has ended is told that its process tree
still holds the slot. No recipe removes a slot file: a deleted file
is a new inode, and two batteries would run on one slot. For
`_test-full` the server battery runs inside the body, after the slot
line; `just test-server` by itself stays unslotted, and a recipe
holding a slot never invokes the other slotted battery (nested
holders would deadlock). Tier 1 and `just testf` take no slot: a
saturated box is the promise, not a thing to clear away, and a lane's
focused run is never queued behind a gate.

## The focused run's timeout

`just testf '<focus>' <pkg> [timeout]` is the lane's
inner loop: `go test -race -count=1 -run '<focus>' -timeout <timeout> <pkg>`.
The third argument is positional (just 1.40 takes recipe arguments by
position only) and defaults to `20m`. A lane may widen its own focused
run (`just testf '^TestX' ./internal/x 30m`), because that run is not
a gate and hides nothing. A gate may not: `_test-tier2` and
`_test-full` keep their fixed `-timeout 20m`, and a timeout that fires
there is a budget defect to disposition, never a wider gate.

The `GOFLAGS` guard: the recipe sets `-count`, `-run` and `-timeout`
itself, and a flag on the command line wins over the same flag in
`GOFLAGS`, so `GOFLAGS=-count=3` through `testf` would be silently
void (one iteration, and a reading that looks like a pass). The recipe
refuses such a `GOFLAGS` before anything runs, in every spelling of
the three flags, and names the package argument as the route for a
repeat count: `just testf '^TestX' './internal/x -count=3'`. It does
not honour `GOFLAGS` instead, since that would mean dropping
`-count=1` and re-admitming the test cache, the worse trap.
`just check fast` keeps honouring `GOFLAGS`; it sets
none of these flags.

## The pidfile script

Every kill from a pidfile goes through one script,
`scripts/stop-recorded-pid.sh <pidfile> <expected-exe> [<argv-marker>]`
(and `scripts/stop-recorded-pid.sh --pid <pid> <expected-exe> [<argv-marker>]`
for a pid the caller holds without a file, the port-holder branches).
Nine sites call it: `_demo-live` twice, the SSE stop (`_demo-all`),
`_demo-stop` (its port-holder branch too), `_demo-clean`,
`dogfood-clean`, `_journey-stop` (its port-holder branch too), the docs
screenshots' cleanup (`_docs-screenshots`, its server under the scratch
home) and the demo seed's reset mode (`web/scripts/demo-seed.sh`, its
`reset` mode, through `just demo stop`); the evidence-pair and CI
scripts under `scripts/` stop their scratch servers by it too. Each
names its own expectation: a
server site its own binary (`$(pwd)/.demo/testorama`,
`$(pwd)/bin/testorama`, `$(pwd)/.journey/testorama`, the docs
screenshots' `$home/testorama`), the watcher the demo binary with the
argument `watch`, the SSE capture `curl` with
the argument `/api/v1/events`.

The check is the process's executable, read from `/proc/<pid>/exe`
with a trailing ` (deleted)` stripped (the recipe rebuilds the binary
over the same path, so a stale server reads as a deleted inode), and
compared with the site's own expected path (`$exe` against `$expected`).
The command line is not the identity: the server runs as
`./.journey/testorama`, a relative path that names no worktree, so a
substring of it is true of every worktree's server. There is no
`/proc/<pid>/cwd` fallback either: a cwd match is true of every
process started from the worktree root (a shell, an editor, `go test`,
another lane's recipe). An unreadable executable is somebody else's,
and the pid is left alone, in a line. On a match the script sends
TERM, waits a bounded 15 s (the server's own 10 s stream drain plus
half again; `BOUND` in `scripts/stop-recorded-pid.sh`), then KILL. It exits
0 whatever it found, so a recipe with `set -e` continues to its
port-holder check where one has a verdict.

## The scale family's quiet precondition

A count gates; a clock is asked on a quiet box. The performance budgets
are pinned in two places:

- **The journey gate counts** what no box changes
  (`web/tests/journey/web-performance.e2e.ts`): the compressed bytes of
  script a first visit of each view asks for, the data requests before
  its first paint, how many rows the report's tree mounts and stands
  for, and that a view's own files are asked for with the document: the
  report's before the shell's script has run, each once, every one in
  the build with its static dependencies, and none at an address the
  router does not know. Its fixture is one run of 600 results in a project of its own
  (`seed-journey.sh --rows`, seeded by that file). A view over its budget
  is **named** with its measured number and may not grow past it plus 5
  percent.
- **The scale family times** what does: the timed cells of
  `web/tests/journey/scale.e2e.ts`, run by hand through `just scale`,
  never in the journey gate (`just journey` filters the file out), and
  the styleguide's motion probe (`web/tests/visual/perf.vis.ts`). Its
  legs on the report of the 10,000 result run: each input answered within
  200 ms on a 4 times slower processor, and fewer than five frames dropped
  in two seconds of scrolling the tree and the flat list. Its largest paint
  legs open every view the journey gate counts, and the report of the 10,000
  result run, with an empty cache: within 2.5 s on the desktop profile
  (1440 by 900, 4 times slower) and on the phone profile (390 by 844, 4 times
  slower, 165 ms and 8 Mbit/s). A view that was over when the budget landed
  stands named with its number in `scale.e2e.ts` and may not pass it by a
  tenth. A slow phone's numbers (562 ms, 1.4 Mbit/s, 6 times slower) are
  printed and gate nothing. The largest run's visits also count its tree,
  which fails on every box: it mounts fewer rows than it stands for. Its
  paint time alone would not show a tree mounted whole, since an arrival
  opens one path and stands for a few dozen rows.

### The reference

A timed cell first times a fixed piece of work (a map of counted
strings filled and sorted, then 1,500 small elements built and laid
out, the median of five) on an empty page of the same browser at the
same slow-down, and again after each visit
(`web/tests/journey/reference.ts`). The page holds none of the
product's code, so a slow product cannot pass for a slow box. Neither
the load average nor an idle page's frame rate is asked.

- The quiet box's duration is recorded in
  `web/tests/journey/reference-record.json` by processor model, browser
  version, clock state and slow-down. `just scale record` alone writes it:
  run it on a quiet box with the processor's clock held (no boost, one
  kind of core). It takes nine readings at 1, 4 and 6 times slower and
  writes nothing when a set spreads more than 1.25 times, or when the
  clock state changed while it took them.
- The clock state is what Linux says without root: turbo on or off
  (`/sys/devices/system/cpu/intel_pstate/no_turbo`, else
  `cpufreq/boost`), every processor's `scaling_governor`, and the number
  of logical cores the run may use. A run in another state than the record's
  is not judged: its line reads **no reference for this box** and names
  both states, "no reference for this clock state: it is …, the record
  holds …".
- A visit counts only with both of its readings within 1.25 times the
  record. Its limit is multiplied by the slower reading's ratio, never
  made tighter. A cell takes the median of three visits that count, of
  six it may take.
- Over the limit and spread more than 1.5 times, two more visits are
  taken. Over the limit, the cell is judged once more from the start and
  fails only when both judgements are over.
- A cell that cannot be judged says why: **not measured: busy box**,
  **unsteady**, or **no reference for this box**.

A new machine, a new browser version or another clock state has no record,
so its cells judge
no timing until `just scale record` ran there. Their visits still run,
once each, with what they check on the way, and the counted checks of
every leg run: the test is listed as run and each timed line reads
**not measured: no reference for this box**.

### Two ways to run the family

`just scale` takes the reference before anything is seeded or run and,
on a busy box, reports it and exits 0, having failed nothing. Otherwise,
with or without a record, it seeds the family's fixtures
(`seed-journey.sh --scale`: idempotent, with a progress line, so no timed
test waits on a compile), runs the family's legs and then the motion
probe. A measured breach fails naming the surface and the value; a test
whose cells could not be judged for a busy box or unsteady visits is
skipped.

`just scale quiet-box` is the strict form, **owed by hand on a quiet box
before a release**. It is the same run, going on past a busy reading: it
fails on a cell over its limit, on a cell that was not
measured for whatever reason, and on a reference more than 1.25 times
faster than its record (the record was then taken on a busy box: record
it again). No workflow names it.

On a busy box the plain run prints two lines like these and exits 0:

```text
not measured: busy box: reference 44.9 ms at 1x, record 27.0 ms (1.66 times); load 3.22 4.37 5.86 on 20 threads
scale: failing nothing; run again on a quiet box.
```

## The lint gate

`just lint` is honest: it runs the void-directive guard and then the
plain `golangci-lint run ./...` when the linter is installed, and
`go vet ./...` only when it is not, printing that the reduced leg ran;
a finding fails the recipe and never reaches the fallback (until
2026-11-29 the recipe read `golangci-lint run ./... || go vet ./...`,
so a lint failure fell through to a green `vet`). Any finding is red,
with no baseline, ratchet or path-wide exclude in between: a finding is
paid, or suppressed inline on its line with its reason in the parsed
form `//nolint:<linter> // <reason>`.

The guard is `scripts/lint-directives.sh` (openspec fix-lint-gate,
design 6.3; carried by fix-lint-gosec, design 9): before the linter
runs, it refuses a void `//nolint` directive (a reason written
without the `//` separator is read as linter names, so the suppression
is lost), naming the file and the line. The guard is textual, so a
comment or a string that quotes the bad form is refused too, and is
resolved by rewording, never by weakening the guard. The recipe runs
the guard and the linter as two statements, so a guard failure exits
the recipe wherever it sits.

The run reads a fresh, private linter cache: the recipe points
`GOLANGCI_LINT_CACHE` at a directory it creates empty for that one run
and removes afterwards, so the reading never depends on what an
earlier run left in a cache, the caller's own included (openspec
fix-lint-gate-fresh-cache, R-C1: a reused cache reuses per-package
results after a callee's body changed, so the interprocedural linters
read stale; a reading from a reused cache is not evidence). The caps
are off (`.golangci.yml`: every finding is reported, two on one line
included); a linter warning (a dead exclusion rule, an unknown linter
in a directive) is red too (`FAIL_ON_WARNINGS=1` in the run's
environment), and a linter failure (an exit other than 0 or 1: a
timeout, a typecheck failure, a refused configuration) fails the
recipe with that code and the linter's own diagnosis on the output.

History, one sentence: a dated debt list (`scripts/lint-baseline.txt`,
compared by `scripts/lint-baseline.sh`) was born 2026-11-29 at 2487
findings in 193 keys, was emptied by the four debt changes
(`fix-lint-mechanical`, `fix-lint-resources`, `fix-lint-context` and
`fix-lint-gosec`, each driving its zones' keys to zero) and was
deleted with its script when the last key was paid. The law since: no
baseline, ratchet or path-wide exclude for the Go linters returns (a
change that proposes one is refused in review: the finding is paid or
suppressed inline with its reason, or the change is BLOCKED with the
finding); a recorded exclusion is a ruling written in
`.golangci.yml`'s comments with its reason, never a quiet one.

## The last gate: the committed tree

After every merge the committed tree is checked by `main`'s `ci`
battery, whose runners each start from a pristine checkout; the battery
that completes is the train's. The local form, `just check
committed-full`, on a pristine copy of the commit, stays for a box of
one's own and for the days CI cannot run: there a `git archive` of HEAD
runs build, vet, lint (the void-directive guard and the plain run, the
same `just lint`: the section above), the
full race suite (`_test-full`, which takes a slot), the web gates,
the token lint, the vocabulary gate, the layout gate and the quarantine gate, and its
last line is `committed tree OK`. The working tree is never used
(lanes share it, and it holds their uncommitted files).

The battery's docs leg is the last gate, `just battery-docs [SHA]`,
invoked by the battery outside its archive subshell
(an archive has no `.git`) with the same sha, and run by hand after a
landing that touches no Go. It makes a `git clone --local` of the
repository under `$TMPDIR`, checked out at the named sha (the default
is the caller's `git rev-parse HEAD`, the landed commit, never "the
branch", which another lane's commit can move), installs the web and
docs-site dependencies there with `pnpm install --offline --frozen-lockfile`
from the machine's shared store (a miss fails naming the install and
never falls back to the network), runs the docs build whole with its
generators, and then fails on any tracked-file drift in the clone
(`git status --porcelain`), naming the file: the generators rewrite
the reference pages, so a page the landing forgot to regenerate shows
as drift. Then the include-freshness probe proves the build tells the
truth of the files its pages include: the leg appends a marker to the
image tag of the compose file the volume guide embeds, builds a second
time under the same lock, and fails naming the page, the included file
and the marker when the second build's page or search index kept the
first build's content (a warm build lies that way, which is why the
docs build is cold on every run; this cell is the proof it stays so).
The clone is removed on every exit path. Its first and last
lines, from a green run at a sha of fix-docs-build-stale-include's
implementation (a throwaway commit of the lane's tree; the leg's wall
time was 275 s under a load of 4 to 5, its two builds cold):

```text
battery-docs: cd479e914167b1edf096735e9982e1c88e68638b (a local clone under /home/tobias/.tmp-ci/battery-docs.bLiGEx, removed on exit)
battery-docs: green at cd479e914167b1edf096735e9982e1c88e68638b (the docs build 156 s, the include-freshness probe 111 s (a second build, 111 s of it), the leg 275 s; no clone left under /home/tobias/.tmp-ci)
```

Why it exists: a commit by pathspec can leave the committed tree without a regenerated file the
working tree had. A Tier 2 green in the working tree does not prove
the commit builds.

The docs build in the lane gate: `just check` runs the strict docs
build last (`_docs-build`), and the build regenerates tracked
reference files by design, so the gate compiles what the generators
emit now. The build takes an exclusive lock on
`$TMPDIR/testorama-docs-build.lock` before its first step
(`_docs-build`), whichever recipe or lane invoked it, a by-hand
`just docs build` included, since the lanes share the working tree
and the build writes the same files. A second build waits and prints
`docs build: waiting for the lock (holder <pid>; ...)`, then runs.
No recipe removes the lock file. The build is cold on every clone and
every run: the recipe runs the site's production build with the docs
framework's persistent-cache switch, so the bundler's cache is neither
read nor written (a page's snippet include is invisible to that cache,
and a warm build showed an include as it was, not as the tree had it),
and the whole build takes about 100 s on a quiet box, 187 s under a
load of 6 to 12, plus the installs on a cold clone; the committed-tree
battery's docs leg pays it twice.

## The nightly run, deferred

The owner's ruling of 2026-11-28, verbatim: "no nightly run (yet)".
`just test-saturated` runs when a change lands a load-class fix, and
by hand; `just scale` runs by hand when wanted, and `just scale
quiet-box` on a quiet box before a release. No
workflow trigger and no committed timer names either recipe, and a red
found by a by-hand run is dispositioned like any other load-class
red. The shapes a nightly run would take (a measured quiet
precondition instead of a clock, a dedicated checkout, an
admissibility rule for the report line) are recorded in the change's
design, so the day the deferral is lifted starts from them.
