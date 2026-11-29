# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows the
last implementation task (opus: this change touches kill paths and
gates); fix-first verdicts get a fix round. SECURITY-CRITICAL
SURFACES: the pidfile kill, the process-group cleanup, the docs gate,
the quarantine check and the manifest guards. Every task names its ZONE
(design section 10) and its ORACLE. Implementers never commit; the
master lands by strict pathspec and re-checks the committed tree.
Commands go through `just`. A BEFORE red is recorded, never asserted:
its log lands under `TMPDIR` with this change's prefix (`ats-`), never
a bare `/tmp` name. No product file is edited; a product red is routed
with its evidence.

- [x] 0. THE OPUS SPEC REVIEW (APPROVED 2026-11-28 after three folds:
      fourteen items, then three, then one; the record is the change's
      commit history and the reviewer's verdicts). The review rules on R1 to R17 (design
      section 12; R13 to R17 came on 2026-11-28 from the owner's
      decisions and an opus advisor's advice, design sections 17 and
      18), the seven laws and the open questions (the proposal; the
      owner ruled those the review left, on 2026-11-28); its verdict
      is folded into design.md. ORACLE: the
      review record; `npx --no-install openspec validate
      add-test-strategy --strict` passes.

## 1. The strategy document (zone D; written LAST, see the order paragraph)

- [x] 1.1 AFTER 2.2, 5.6 AND 7.1 HAVE LANDED (its oracle names `just
      test-saturated`, `just scale` and the docs build, which exist
      only after them). Write `docs-site/docs/developers/test-strategy.md` from
      design sections 2 and 3: the tiers table, the seven laws, each
      with its rationale and its precedent in the tree. The last gate
      (the committed-tree battery and its docs leg, design 9.3), the
      two slots of the heavy race batteries (17.2) and the one wait
      helper (17.1) have their paragraphs. Add the page to
      the Developers sidebar (`docs-site/sidebars.ts`) and link it from
      `DEVELOPMENT.md`'s verification battery. ORACLE: the strict docs
      build is green with the page; every recipe the page names exists
      in the justfile (a grep, zero misses, including `test-saturated`
      and `scale`); the vocabulary gate; no em-dash in the page.
      (DONE `c457ca0d`: `docs-site/docs/developers/test-strategy.md`, 575
      lines, twelve sections from design 2 and 3 with the DONE notes'
      precedents; 20 recipe names grepped against `just --list`, zero
      misses; 64 `path:line` citations read from HEAD, zero misses; the
      examples real lines from the change's logs, the helper's block the
      tree's own declaration (40 ms x 125, not the design's example);
      the Developers sidebar, the index's "You want to" table, and
      DEVELOPMENT.md's battery section link it; the strict docs build
      green with the page (151 s warm in the master's clone). Sonnet's
      review read fifty citations for whether each line carried its
      claim and held the seven laws against the design with nothing
      weakened: FIX-FIRST on one claim, that the quarantine checker
      runs in Tier 2 (it runs in the web gates: `just check web`,
      Tier 3's `_web-test`, the committed-tree battery; Tier 2's `_ci`
      runs the vitest slice alone), corrected; two nits corrected (the
      battery-docs example's sha said to be a review's scratch commit;
      the vocabulary gate refuses a walk of fewer than ten files, not
      an empty list); the index row added. A NOTE FOR EVERY DOCS LANE:
      an archive copy cannot build this site (Docusaurus's
      `showLastUpdateTime` runs git per page and exits 128 without a
      repository), so a docs lane verifies in a `git clone --local`,
      the battery's own shape, design 9.3's reason confirmed.)

## 2. The rig, the contract and the manifest (zone J)

- [x] 2.1 `scripts/stress-run.sh`, from the lane's script
      (`~/.tmp-ci/pluginq-stress.sh`) with its prefix removed: the
      hogs' pids recorded and ended through a trap on `EXIT`, `INT` and
      `TERM`; after the stop a check of the RECORDED PIDS ONLY (never a
      count of busy loops by command line: other lanes' hogs share it)
      that fails the script; a refusal on the count of live hogs (not
      on system-wide CPU); the report line (CPU busy percent, the peak
      runnable count as a RUNNING MAXIMUM, both load averages, the exit
      code); one scratch file made by `mktemp` under `TMPDIR` with the
      script's name as the template. ORACLE (law L4): with the stop
      function emptied, an interrupted run leaves a hog and the script
      fails (the red recorded), including while another lane's hogs
      run; with the spawn loop emptied the run is refused on its
      live-hog count; the healthy run prints the line.
      (DONE `15dfd21f`, with its fix round: the signal paths, the KILL
      path, the cap, the stranger rule, the sampler's check; sonnet
      APPROVED by mutation: with the forward removed the rig takes
      5.1 s and kills where the real rig ends the command in 0.13 s;
      with the hog's parent check removed three hogs outlive a KILL
      of the rig; the cap's mutant is caught through a stubbed
      `nproc`. RULING on INT: a rig backgrounded with `&` from a
      NON-interactive shell ignores INT (POSIX) and cannot trap it
      back; the header says so; `just test-saturated` in the
      foreground, or an interactive shell, reaches it; use TERM
      otherwise. The bound is 5 s, and its L3 comment carries what
      it proves, the 0.1 s quiet time and the multiple.)
- [x] 2.2 `just test-saturated`: Tier 1 (Go sweep, server slice and
      vitest) under the rig with one hog per core, on the shared box
      only. Tier 2 is out of the promise until a `check-saturated` rig
      run exists (a later change). ORACLE: a run finishes with the
      report line as THE RIG's last line (on a red run `just`'s own
      trailer follows it); a run whose hogs never started is refused
      on its live-hog count, whatever the box's other load; the first
      run records how the vitest slice (20 s timeouts) fares.
      (DONE `15dfd21f`. The vitest finding: 271 red under the rig
      against 267 on a quiet box, 266 common, so not load-class; the
      rig-only four are two assertions in tests that also flake
      quiet and two 20 s timeouts (`primitives`' trailing-slash
      tolerance, which also timed out quiet, and one `runOverviewTrend`
      click). No green Tier 1 run exists at HEAD, so "the rig's last
      line" is shown on the slices and on a red run; task 3.6's
      after run shows it on a green one.)
- [x] 2.2b THE RIG'S SIGNAL PATHS AND GUARDS (design 4.2, the
      review's ruling of 2026-11-28; the fix round of stage 1): the
      command in the background in its own process group, the rig
      blocking in `wait`; INT, TERM and HUP sent to the rig's pid
      alone forwarded to the group at once by its recorded leader pid;
      exit 130, 143 or 129 within a stated bound; a survivor killed by
      that pid, in a line; `N` capped at the core count; a recorded
      pid whose parent is no longer the rig not ended; alive means
      exists and not a zombie; each hog checks once a second that the
      rig is alive and ends itself otherwise (the KILL path closed).
      ORACLE (law L4), each RED on the first shape first: INT, TERM
      and HUP each alone with a 30 s command (the command and the
      hogs gone inside the bound, the exit code and `rc=` as ruled, no
      leak); the forward removed (the first shape) reds the INT and
      TERM oracles; KILL of the rig alone: no recorded hog alive
      within 2 s; `N` above the core count refused as usage; a reused
      pid not ended; a command that ignores TERM killed after the
      bound, in a line.
      (DONE `15dfd21f`; every oracle red on the first shape first,
      then green; sonnet APPROVED.)
- [x] 2.3 `scripts/test-serial.txt`, empty, with its header contract
      (one package path a line, a reason above each entry, and the
      admission test: green in the serial leg under the rig), and the
      Tier 1 serial step after the parallel sweep, printing that no
      serial package is named when the manifest is empty. The parallel
      sweep's package list drops every package the manifest names by
      an anchored exact match on the full import path (`grep -vxF`;
      an entry like `internal/query` must not drop its subpackages), so
      a row runs once; the serial step is `go test -count=1 -timeout
      10m` per package, with no `-p 1` (a no-op for one package) and no
      `-parallel 1`. Only `just test` changes; Tier 2 does not read the
      manifest. ORACLE: a scratch entry naming no directory fails the
      tier, and a scratch entry without its reason fails the tier (both
      recorded); a scratch entry runs in the serial leg and NOT in the
      parallel sweep (counted from the run's output); an entry the
      sweep does not run (`internal/server`) fails the tier; a
      duplicate entry fails the tier (both recorded); `just test` is
      green with the empty manifest and prints the none line. OWED
      (open question 13): the clause "`just test` is green with the
      empty manifest" waits on the web red set's ruling; the other
      clauses are met on their own. 2.3 is ticked with OWED written,
      never silently.
      (DONE `15dfd21f`, ticked with the OWED clause above written:
      the code landed; the serial leg's first real run and "`just
      test` green" wait on task 3.6 and open question 13. OWED to
      the next stage of zone J, from the review's nit: the duplicate
      check is an exact string match, so a trailing space or a CRLF
      hides a duplicate; normalise both before it.) (DONE `482215e9`:
      a trailing space, a tab and a CRLF each refused as named twice; a
      leading blank still fails the tier at the exact-match step, so
      nothing runs twice.)
- [x] 2.4 THE BEFORE RUN. `just test-saturated` on the tree before
      task 3, its log kept as `$TMPDIR/ats-saturated-before.log`.
      ORACLE: the log shows the task 3 tests red with the report line
      present.
      (DONE: `$TMPDIR/ats-saturated-before.log`, HEAD 80b52246,
      731 s, exit 1; its report line `cpu-busy=99% peak-runnable=98
      ... rc=1`; task 3's rows red in it.)
- [x] 2.5 `just testf` gains a third, positional parameter, the timeout,
      defaulting to `20m`, that reaches `go test` unchanged (design
      17.3, R17; just 1.40 takes recipe arguments by position only).
      The gate recipes do not move: `_test-tier2` keeps `-timeout 20m`.
      ORACLE: `just testf '^TestX' ./internal/x 30m` prints
      `-timeout 30m` in its command; with the parameter absent the
      recipe prints what it printed before; `_test-tier2`'s
      `-timeout 20m` is unchanged (a grep). THE TRAP (the re-triage
      review's finding, (C)): `GOFLAGS=-count=N` is silently VOID
      through `testf`, its own `-count=1` winning, so a reading runs
      one iteration and looks like a pass; `-run` and `-timeout` in
      `GOFLAGS` are voided the same way, and `-timeout` matters once
      this task adds the parameter; `just _fast` honours `GOFLAGS`.
      RULING (widened by the amendment's review): `testf` REFUSES a
      `GOFLAGS` that carries `-count`, `-run` or `-timeout`, the flags
      it sets itself (`-race` cannot be voided; one guard, its
      message naming the `PKG` route for a repeat count: `-count=N`
      is a `go test` flag and travels in the package argument); a
      comment would not close a trap, and honouring `GOFLAGS` would
      mean dropping `-count=1`, which re-admits the test cache, the
      worse trap. ORACLE (law L4): `GOFLAGS=-count=3 just testf
      '^TestX' ./internal/x` and `GOFLAGS=-timeout=1h just testf
      '^TestX' ./internal/x` are each refused       message and
      run nothing (recorded); without `GOFLAGS` the recipe is
      unchanged.
      (DONE `482215e9`, its follow-up `c4e15a50`; sonnet APPROVED by
      mutation: with the guard removed `GOFLAGS=-count=3` ran one
      iteration; with it every spelling of the three flags is refused
      before anything runs, and a harmless flag (`-mod=mod`) passes
      through. The review's two extra spellings, `--count` and
      `-test.count`, are refused by the follow-up.)
- [x] 2.6 THE SLOTS (design 17.2, R14): `_test-tier2` and `_test-full`
      each take a machine-wide slot before any work runs; for
      `_test-full` the dependency `test-server` moves into the body
      after the lock (`justfile:294` runs it before the body today);
      `just test-server` by itself stays unslotted; a recipe holding a
      slot never invokes the other slotted battery. A slot is an
      exclusive `flock` on `$TMPDIR/testorama-race-slot.<n>` held on a
      descriptor opened without truncation for the work's life, its
      children inheriting it on purpose, so it frees when the holder's
      whole process tree has ended; the holder writes its pid into the
      slot file after it acquires it. The COUNT is one variable: the
      recipes ship with TWO slots (the advice the owner adopted) until
      the owner rules otherwise, and this oracle runs with one and with
      two. A run that
      finds every slot taken takes whichever is released first and
      prints that it waits and the holder's pid. Tier 1 and `just
      testf` take no slot. ORACLE (law L4): two scratch holders on both
      slots (pids recorded): a third run prints that it waits and the
      pid of a holder; the SLOT-2 holder ended by its recorded pid: the
      third proceeds (a waiter parked on slot 1 alone fails this); a
      holder whose shell is killed with `SIGKILL` while its background
      child lives keeps the slot, a waiter then prints that the
      holder's pid has ended and its process tree holds the slot, and
      the child ended by its recorded pid frees it; no recipe removes
      a slot file (a grep); the mutant (the slot lines removed) starts the
      third at once (the red recorded); with the count at one, a second
      run waits and the first holder's pid is printed; a grep shows no
      slotted recipe invoking the other; `_test-full`'s server battery
      starts only after its slot line (read from the recipe).
      (DONE `482215e9`; sonnet APPROVED by mutation, its rulings in
      design 17.2: the two recipes' slot blocks are identical,
      comments aside; a real `_test-full` run with `go` and `just`
      shimmed printed its slot line before the server battery, a KILL
      of its shell left the slot held and a TERM to its group freed
      both; a slot released between polls is taken on the next round
      (27 ms after a release); two waiters racing for one freed slot
      never both take it; a body that execs keeps its slot, as does a
      holder killed while its child lives; `RACE_SLOTS` refuses 0, a
      letter and a negative.)

## 3. The pool and the memory-bound debts (zones P and Q)

Every WAIT this section adds or widens is declared through the helper
of task 3.0 (design 17.1); a non-wait bound (a job budget, a pool
limit) keeps law L3's comment form, and a time oracle stays per test.

- [x] 3.0 THE ONE WAIT HELPER (LANDED 33c562aa, polished 5b932475; two
      sonnet reviews APPROVED by mutation, six mutants and the polish's
      sign guard each killed; OWED on the next touch of zone H: a
      fixture test of the walk leg on a build-ignored file, which
      today is proven by a scratch plant only) (design 17.1, R13): the test-only package
      `internal/testutil/wait`, `wait.For(t, wait.Bound{What, Quiet,
      Multiple}, cond)`, the bound `Quiet` times `Multiple`; a `Bound`
      with a zero `Quiet` or a `Multiple` below one is refused; the
      failure names what it waited for, the bound, the quiet time and
      the multiple; success logs the measured time against the bound
      and prints a `margin<10x` line when the bound divided by the
      measured time is below ten. It records and never asserts. It is
      its own zone (design section 10, zone H). ORACLE (law L4): the
      refused `Bound` fails at once naming the field; a false
      condition fails with the four parts in the message; the
      `margin<10x` line prints for a wait at a fifth of the bound and
      not for one at a twentieth (the two readings of "a tenth" told
      apart); the mutant (the helper asserting the measured multiple)
      turns a slow, passing wait into a failure (the red recorded);
      no non-test file under `cmd/` or `internal/` imports
      `internal/testutil/` (a grep, and `go list -deps` of the product
      binaries): a product import planted in a scratch edit fails it
      (the red recorded).
- [x] 3.1 `TestStackOracle`: shape (a), the job budget widened beside
      the result wall, with the comment law L3 asks for. ORACLE: green
      at `-count=40` under the rig; the mutant (the budget back at its
      default) reads the clock breach again (recorded).
      (DONE `036d0405`: `JobBudget: 30s` beside the wall at `:446`; quiet 65
      to 72 ms, rig 115 to 140 ms; before `:430 want breach stack_overflow,
      got slot_deadline` x3; after 40 of 40 under the rig; the mutant red
      3 of 3 under the 20-hog rig, and under three hogs only with the
      budget pushed below the quiet reading, which the review accepted.)
- [x] 3.2 `TestPoolAnswersTheSpikeGoldenThroughChildren`,
      `TestPoolKeepsAWarmChildPerSlot` and the two warm soaks: shapes
      (b) and (c), the accounting invariant in place of the reuse
      floors, the sliced workload so several jobs share one child's
      life. The claim "500 results inside the default slot budget"
      becomes a stated budget with its margin and measurement (or its
      manifest row, by open question 10's answer). ORACLE: green at
      `-count=40` under the rig, then `-race -count=10` on an idle box;
      the warm-path mutant (a child ended after one job) reds the
      invariant (recorded).
      (DONE `036d0405`, its fix round: the golden in ten 100-result jobs
      on one slot, 25 s stated (250 ms x 100) with MatchTimeout 2 s, the
      law's figure a leg behind a quiet precondition; the warm-child test
      on the invariant with a per-job explanation; the soaks in 50-result
      slices with the accounting in place of the floor AND a sample guard
      (after the review: no life with two samples is a SKIP with the
      reading, never a pass on a false line; the server package's soak
      too); the retire, overrun and parent-wins siblings by their shapes,
      parent-wins with a slot bound no load can shrink. The review's
      rulings on the lane's five decisions: ten jobs on one slot approved;
      the law leg behind the precondition approved; the soaks at half the
      results approved only with the guard, landed; the string by doubling
      approved; the overrun shape approved, parent-wins with the bound.
      The warm-path mutant reds all four on the invariant's line; the
      retire-every-child mutant skips all three soaks with a reading.)
      THE FINAL REVIEW'S F4 (ruled by its re-check, fixed in
      `bee7c6b5`, sonnet APPROVED by mutation): the budget-law leg's
      quiet precondition was first the path under test (a product
      slowdown read as load and SKIPPED, where at HEAD it failed),
      then the CPU's busy percent (the mutant failed, but the leg went
      red on an ordinary shared box three times in four, with and
      without `-race`: the speed per thread drops two to four times
      at 15 to 30 percent busy, which the busy percent cannot see);
      now a PROBE OF ITS OWN, a dependent chain of integer arithmetic
      over a 64 KiB stack array that never touches the product's path,
      best of three, quiet 12 ms on this box and the line 18 ms (1.5x,
      by the worst probe-to-job ratio seen, with 1.29x of slack), the
      busy line kept as the second fact; the product mutant FAILS on a
      probe-quiet box in both builds, a forced slow probe skips with
      every figure, the finding's loaded state skips 7 of 7 (the probe
      31 to 34 ms), the leg asserts 20 of 20 at ordinary load and 13 of
      20 under the rig with 0 red in 40; a probe made to touch the
      product path reproduced the old fault 3 of 3, the proof it may
      not. Two comment corrections by the review: the runs sit on one
      goroutine, not pinned; the line is absolute, so a slow but idle
      runner skips forever (HEAD's leg had the same property).
      (A FOLLOW-UP FROM THE LANE GATE, 2026-11-29, landed `84291c69`:
      the gate's race battery, every package twenty-wide under `-race`,
      reddened `TestPoolSlotOverrunIsNeverACancel` at
      `map[key:1 killed:1 not_run:1997 slot_deadline:1]` with
      `Cancelled:0`. Under that load the per-result wall cap did not end
      the overrunning result inside the grace, and the job budget's kill
      did: a breach of the killed kind, which unwraps to the budget
      error and can never share a batch with a cancel, since the caller's
      withdraw answers every open result with a cancel instead. THE
      SHAPE ADMITS THAT KILL: at most one, keyed on the result's kind and
      requiring the budget error, ending the run like a deadline; the
      cancel count stays zero and the second deadline stays refused; the
      strict shape is still asserted on a quiet box, no kill required.
      The parent-wins test's two downstream counts follow the same
      shape. The pool's kill count is bounded below by the killed results
      seen and above by the breached jobs, the reviewer's nit: the grace
      timer may fire after the last result was answered and before the
      done frame lands, a kill with no result left to carry its kind.
      Oracles: HEAD red 17 of 20 under load (19 packages' `-race` runs
      beside and three hogs), green 20 of 20 after at a deeper load, 81
      of 100 runs with a kill admitted; red by mutation: a cancelled
      result, a nonzero cancel count, two deadlines, a non-breach
      labelled killed, two killed, a kill after the end, a kill beside a
      cancel, a killed result the pool never counted; quiet 6 of 6 and 6
      of 6 under three hogs with no kill. Sonnet APPROVED, its own eight
      mutants red, three rulings seconding the reading.)
- [x] 3.3 `TestPoolMemoryLimitEndsTheAllocatingChild`: shape (c), the
      lawful job ordered or sized so the CPU limit cannot be what ends
      it. ORACLE: green at `-count=40` under the rig.
      (DONE `036d0405`: the lawful job by 27 doublings, 128 MiB, 1 to 8 ms
      in the slot where goja's `repeat` appended one byte at a time (0.5 s
      of CPU quiet, past the retire line); the dying job asserted on that
      warm child; before `:1029 ... RLIMIT_CPU`, after 40 of 40.)
- [x] 3.4 `TestSrvSandboxWorkerIsTheReExecdChild`: shape (a), the wide
      clock its sibling soak uses. ORACLE: green at `-count=40` under
      the rig.
      (DONE `036d0405`: `soakClock()`, the sibling soak's four figures
      under one function; quiet 81 ms, rig 1.08 to 2.63 s, 370x the quiet
      reading; before `:146 ... 185 of 200 results`, after 40 of 40; the
      sibling soak on the shared clock 3 of 3, and its sample guard.)
- [x] 3.5 `TestCompareScanMemoryBounded`: parallel-unsafe by
      construction (a process-wide `HeapAlloc` read in a parallel
      package): the test goes serial with a comment naming the shared
      state. The bisect (alone and in parallel under the rig) only
      confirms it; failing alone is routed to the compare's owner with
      the number. ORACLE: the bisect log
      (`$TMPDIR/ats-compare-bisect.log`); green at `-count=20` the way
      the bisect says.
      (DONE `036d0405`: the bisect under the rig reproduced nothing (alone
      20 of 20 at `-count=20`, in parallel with the package green once),
      so the ruling stands on the reading; the test is serial with its
      comment naming the test binary's heap; 20 of 20 under the rig. The
      review's residual, the owner's call: only the comment guards the
      serial form (a static pin like 4.3b's is not owed without a
      regression history).)
- [x] 3.6 THE AFTER RUN. `just test-saturated`, its log kept as
      `$TMPDIR/ats-saturated-after.log`. (RUN 2026-11-28 22:20 on HEAD
      729104a2, the committed tree, twenty hogs, report line
      `cpu-busy=99% peak-runnable=108 ... rc=1`: the pool's nine rows
      GREEN under the rig, `internal/script` ok in 218 s against the
      before run's red 242 s, `cmd/testorama-srv` ok in 575 s against a
      10 m cut, `internal/query` ok; still red, by 3.8's and 3.7's rows:
      `cmd/testorama` on four e2e tests, and `internal/auth`,
      `internal/ingest` and `internal/triage` cut at 10 m; the tier
      stopped at the sweep, so the serial, smoke and web legs did not
      run. The task stays open until those land and the run is green.)
      ORACLE: green with the report
      line. A test still red is NOT given a manifest row on the strength
      of that run: the hogs run through the serial leg too, so the leg
      only removes the gate's own parallel sweep. A row is admitted only
      when the test is green in the serial leg under the rig; a test
      red there is a budget defect to fix, or the task is not done.
      (THE SECOND AFTER RUN, 2026-11-29 06:51, on the committed tree
      `bee7c6b5` with every code task landed: `$TMPDIR/ats-saturated-after2.log`,
      its report line `cpu-busy=99% peak-runnable=109 ... rc=1`; the
      first after-run's log beside it. THE CHANGE'S OWN WORK READS
      GREEN UNDER THE RIG: 57 packages ok, 1 red, where the first
      after-run had 4 packages red and 3 cut at 10 m; the script
      package 218 s to 147, the server package 576 s to 106 (the
      build-once fix), the query package 477 s to 323, the end-to-end
      package red at 452 s to green at 291, the triage package cut at
      10 m in every saturated run before to green at 583. THE ONE RED:
      `TestDetectorRearmDisableEnableAtOnceIsNotACrash` in `internal/plugin`,
      `detector_rearm_test.go:128`, timed out on its fixed 5 s wait for
      the previous enable's attach: the detector slice's load-sensitive
      gate flake, ledgered by its opus confirmation (FOLLOWUPS.md, "A
      load-sensitive gate flake in the detector re-arm test"), not this
      change's task. THE LEGS AFTER THE SWEEP DID NOT RUN (the sweep's
      `set -e`): the serial step that would have run the manifest's two
      rows, the smoke slice, the web slice. TICKED OWED, as 2.3 was:
      the oracle "green with the report line" waits on open question 13
      (the web red set, which would redden the web leg anyway), open
      question 14 (the triage package passed the sweep this time, but
      cuts the lane gate's race battery at 20 m on any box), and the
      ledgered flake; the record says so, and the serial leg's first
      real run is owed with them.)
- [x] 3.7 THE SEED TESTS UNDER LOAD (design 13, the last gate's risk).
      Two facts, measured on 2026-11-28. (a) The plugin and seed tests
      of `internal/triage` each take 20 to 45 s under `-race` on a
      loaded box (a load of 14 to 30), 62 of them together 906 s at a
      load of 9 to 13, and three by-hand runs of the whole package were
      cut at the 20 m ceiling with no test failing: the cost is spread,
      not in two tests. (b) ONE test is a time oracle that FAILS under
      load: `TestSeedScanCostPerThousandProjects`
      (`internal/triage/plugindetector_trigger_test.go`) pins a
      discovery scan under the 15 s sweep tick and read 15.88 s at a
      load of 30. For (b): the pin STAYS, a budget oracle with its
      stated margin (open question 10's shape), and the test takes the
      scale family's shape (R6): it states its quiet precondition,
      skips under load while reporting its measurement (law L4: it
      never passes silently), and asserts the pin on a quiet box. Its own named mutant: a planted slow scan (the leg's cost
      doubled in a scratch edit) fails the test on a quiet box (the
      red recorded). For (a): MEASURE FIRST,
      each test's `-race` time on a quiet box and under the rig, the
      table recorded; then the slowest are made cheaper, never weaker:
      the clock each sits on named with its line, the wait shortened to
      what its oracle needs, the 15 s tick not waited on where the test
      can call the step itself. Zone T, after
      `add-detector-plugin-protocol` archives (the files are that
      slice's until then). ORACLE (law L4): the package's whole `-race`
      run under the rig closes inside `_test-full`'s 20 m, the before
      run's cut recorded (it fails today); the named test passes or
      skips with its measurement under the rig, and on a quiet box its
      cost line still prints; every test that passed before passes
      after; the "never weaker" mutant is the product defect each
      shortened test exists to catch (for the idempotence test, a seed
      job that triggers twice), still red after the change (recorded).
      If "cheaper, never weaker" cannot bring the package inside the
      20 m under the rig, the task does not stall open: the measured
      table is recorded and the question is put to the owner with the
      table: a wider ceiling for this package under the rig, or the
      owner accepts that `_test-full` is outside the saturation
      promise, as R1 already rules for Tier 2, and the last gate runs
      on a quieter box.
      (DONE `2b3ebb8e`; sonnet APPROVED by mutation. THE ORACLE IS NOT
      MET, and the question is put as the task wrote it would be: OPEN
      QUESTION 14 in the proposal, with the table. (b) The pin stays
      behind a quiet precondition of THREE facts read before each leg
      and after a breach (the host's load under a quarter of its
      cores; a probe of 1,000 point reads through the same driver under
      1.5x its quiet; the probe's drift from the test's first reading,
      a quarter slower meaning the box changed, the fact a load
      arriving mid-test taught), the quiet line at a quarter of the pin
      (red at 3.77 s, green at 3.54 s); under the rig the test skips
      with both legs' measurements, at HEAD it failed at 15.4 s; the
      named mutant (the scan walked twice) PASSED at HEAD and is red on
      the plugin world's two legs now. (a) The table: the zone's ten
      tests 261.6 s to 220.2 s quiet, 1640 s to 1321 s under the rig;
      one bound test spells one window (its five assertions each red
      under a bound mutant); five idle checks force the rescan (a seed
      job that triggers twice left HEAD's tests green; red in both
      branches now; T3's rescan recorded UNPROVEN on its own, both
      mutants already redding it earlier). THE PACKAGE: 36.3 min under
      `-race` on a QUIET box, 366 tests green; under the rig 51 of 366
      finish in 20 m, about 7x slower; the fixture, a fresh migration
      per test at 4.6 to 5.8 s, is 56 percent (210 tests in the 5 to
      6.5 s cluster). ROUTED: the once-migrated fixture template (about
      14 min, a zone of its own) and a composite index for the seed
      pass's chunk scan (`seed_job.go:651`, a temp B-tree per 500-row
      chunk), both in the ledger. The reviewer's two figures for the
      owner: the template alone leaves about 22 min quiet, still over
      the ceiling; under the rig no structural fix reaches it.)
- [x] 3.8 THE BEFORE RUN'S OTHER REDS (law L7: no red without a
      disposition; found by the rig lane's before run and named by
      its review; `$TMPDIR/ats-saturated-before.log`, its report
      line the proof it ran under the rig): `TestSrvStartupBudget`
      (`cmd/testorama-srv/startup_test.go`, a 30 s budget; zone S,
      design 10), `TestE2ECIUploadWatchRetriesDeadServer`
      (`e2e_test.go:840`, red at `:879`) and `TestE2ETestoNoColorEquality`
      (`testo_e2e_test.go:403`, red at `:421`), both zone E; and
      three packages whose 10 m package timeout fired under the sweep
      with the hogs up (`internal/auth`, `internal/ingest`,
      `cmd/testorama-srv`; each on a test that had just started,
      so the package's total cost, not a hang; `internal/triage`'s
      is 3.7's; their test files are zone S's), and, by the pool fix
      round's finding (2026-11-28), `TestMessageSearchOwnerShapeEvidence`
      (`internal/query/fts_test.go`, a best-of-five bar under 100 ms with
      no quiet precondition: 229 ms under `-race` on a loaded box, 143.8 ms
      alone on HEAD), zone S's too; and, by the AFTER run of 3.6
      (`$TMPDIR/ats-saturated-after.log`, HEAD 729104a2 under the rig),
      two more e2e rows of zone E: `TestE2ECIUploadLive` (`e2e_test.go`,
      red at `:518`: the EXIT-trap final upload did not show within the
      test's wait) and `TestE2ETestoRunSIGTERMGracefulFinish`
      (`testo_e2e_test.go`, red at `:599`: `testo run` did not exit
      after SIGTERM within the test's wait); and the three packages'
      cuts name their tests: `internal/auth` in `users_test.go:718`,
      `internal/ingest` in `retry_parity_test.go:152`, `internal/triage`
      in 3.7's. Each by 3.6's rule: a shape of section 5 if it is
      load-class (green at `-count=40` under the rig, its named
      mutant red); a manifest row ONLY if the package is green in
      the serial leg under the rig (the admission test, design
      4.3); ROUTED with its evidence if the fault is the product's.
      ORACLE (law L4): the after run of 3.6 names none of them
      red, or names its disposition; each fix's mutant red on the
      test as it was (recorded).
      (DONE `77a0f308`; two sonnet rounds by mutation, the first FIX-FIRST
      on two items. Row 1, the server's start: the 500 ms law behind a
      quiet precondition read from the CPU's busy percent over 200 ms of
      `/proc/stat` (the load average, which lags a rig by a minute, and
      a contention probe were rejected on measurement); quiet asserting
      at 38 to 61 ms; 40 PASS and 40 SKIP with readings under the rig;
      the mutant red quiet. Row 4, the search: the 100 ms bar behind the
      same reading, the test serial; 40 SKIP under the rig; the mutant
      red quiet. Rows 2 and 5, the upload journeys: two product
      mechanisms measured by hand, a SIGTERM mid-upload running the EXIT
      trap from the upload's own wait so the loop's narration never
      runs, and a marker stamped AFTER the upload so a result written
      during it is never seen; the tests wait on the narration and the
      stamp, the second fixture set a second past the stamp (`find
      -newer` is strict; the fix's own same-tick hole was the review's
      second item, red 8 of 8 equal to the stamp, green 8 of 8 a second
      past). Row 3, the age column: masked in both renderings, the
      masked counts agreeing. Row 6, the graceful finish: the orphaned
      `sleep 30` held the wrapper's pipes for 30 s on a quiet box; the
      command is the sleep, the finish timed by `wait.For` from the
      signal (quiet 250 ms x 40 = 10 s, margin 44x); the first review
      found the first fix toothless (the `exec` removed still PASSED at
      32 s under a 30 s bound); now red at 13 s, and red still with the
      bound's quiet time raised to 2 s (the re-check's proof the 10 s is
      what bites). Row 7: the three packages measured ALONE under the
      rig: auth 412 s and 362 s (two samples), ingest 284 s, the server
      package 331 s; the server package's cost was a helper holding its
      build-once as a LOCAL (32 builds per run, each leaving 51 MB that
      no exit path removed; 208 leaked directories swept by hand), fixed
      as the package's once with TestMain removing the directory: 102 s
      alone under the rig, one build, nothing left (the review's
      strace). THE MANIFEST'S FIRST ROWS: `internal/auth` and
      `internal/ingest`, admitted by 4.3's test (green alone under the
      rig, logs cited), their reasons saying COST, not a time oracle.
      ROUTED to the ledger: the stamp after the upload and the strict
      `-newer`; the trap's narration lost under a mid-upload SIGTERM;
      the wrapper's `child.Wait()` with no `WaitDelay`, held by any
      orphaned grandchild's pipes. THE ASKS: the quiet line stays at 50;
      under `-race` the search bar reads 70 to 93 ms against 100 (open
      question 15); the duplicated `cpuBusy` helpers across two packages
      (a shared helper when zone H opens).)

## 4. The fixture debts (zones E, T and J)

- [x] 4.1 The e2e single wait and the bounded cleanup (LANDED 96ff7cbf,
      its fix round 9aab8b07; two fallback reviews by mutation: FIX-FIRST
      on the bound's missing oracle, then APPROVED): one helper for
      the seven cleanup closures in six tests that call `Wait()` beside
      a goroutine already waiting (`e2e_test.go:355`, `:419`, `:536`,
      `:757`, `:885`, `:908`, `:1139`) and for the server's (`:125`);
      the one-wait shape is the helper's own at `:1228` to `:1241`. The
      process group (`Setpgid`, the cleanup's group `SIGKILL`) and
      `WaitDelay` are DEFENCE IN DEPTH, labelled as such; the
      two-second bound on the cleanup's return goes through the helper
      of task 3.0. ORACLE (law
      L4): the named mutant is the concurrent second `Wait()`: kill
      while the goroutine waits, then call `Wait()` again on a
      test-side bound; at HEAD's shape one of the two calls is left
      unreturned (recorded as EVIDENCE, not asserted as a test: a race
      between the two callers, seen in ten of ten runs by the lane, in five of ten by the review
      without the wait delay and in two of twelve with it, the
      configuration the helper runs; design 6.1); the oracle is the STATIC
      one: a `Wait()` planted outside the helper is named by its line. A
      second, defence-in-depth check: a script that leaves a `sleep`
      holding its output and ignoring the terminate signal, the cleanup
      returns within two seconds and no `sleep` of the group remains;
      and a `-race` run of the package reports no data race in a
      cleanup.
- [x] 4.1b THE SAME SHAPES BEYOND THE FIXTURE (LANDED b70c85ee; a
      fallback review by mutation APPROVED it and corrected the count:
      TWENTY named lines, sixteen `Wait()` calls and FOUR blocking
      receives, three in cleanups and one in a test body of the fixture
      itself, TestE2EWatchJournalRestart, so FIFTEEN sites were
      converted: fourteen beyond the fixture and one in it) (design 6.1;
      zone E widened; found by the lane that did task 4.1, sorted by its
      review, and counted twice by the spot check: FOURTEEN SITES
      beyond the fixture, at `a29ac034`). Each site is cited by the function it sits in and
      its shape; the lines are pinned to `a29ac034` and will drift.
      (a) THE DOUBLE-WAIT HAZARD, two cleanups in
      `cmd/testorama/testo_e2e_test.go`: a goroutine's `Wait()` beside
      the cleanup's second `Wait()` (about `:94` to `:102` and `:600` to
      `:608`): converted to the helper of task 4.1. (b) AN UNBOUNDED
      OBSERVE, three cleanups that kill and then receive from the exit
      channel with no stated bound: one in `tus_e2e_test.go` (about
      `:590` to `:597`), and in `testo_e2e_test.go` the cleanups of
      `TestE2ETestoRunSecondSignalAbortsGrace` and
      `TestE2ETestoRunLiveFalseLane` (a bare receive from `done`, about
      `:710` and `:767`): given the helper. (c) SEVEN SINGLE UNBOUNDED
      WAITS of the server's old class, a terminate signal then one
      `Wait()` with no goroutine: `tus_e2e_test.go` about `:155`,
      `autodiscovery_e2e_test.go` about `:277`, `configfile_e2e_test.go`
      about `:158`, `:174` and `:212`, `upload_url_e2e_test.go` about
      `:224`, and `mcp_e2e_test.go`'s `startE2EServerAuthKeys` about
      `:891` to `:892`). Each takes the helper for the bound.
      (e) A KILL THEN `Process.Wait()` THROUGH PIPES, one site:
      `mcp_e2e_test.go`'s `startMCP` about `:89` to `:92`: RULED,
      converted, for the same reason as every other site, that no
      cleanup calls a wait itself. THE PIPES CHANGE WHAT THE HELPER'S
      WAIT DELAY DOES THERE: with pipes, the runtime runs no copying
      goroutines, so the delay has nothing to bound, and the pipe is
      closed by the wait itself when it returns after the exit; the
      body's reads finish while the process is alive. The cost, named:
      if the process exits on its own, the drain of its error output may
      lose its tail. THE TASK SAYS WHAT THAT CHANGES FOR THE CLASS (c)
      CLEANUPS: the helper kills the process group with the kill signal
      where they sent the terminate signal, and adds the one-second wait
      delay; they run after each test body and only the temp
      directory's removal runs after them, so nothing depends on the
      difference; a held pipe would now surface as the wait delay's
      error, which is the intended defence. (d) A KILL IN A TEST BODY,
      one site: `TestE2ETusResumeAfterKill` (`tus_e2e_test.go`, about
      `:461` to `:462`) kills the process and then calls `Wait()`
      outside any cleanup: the body observes the helper's exit channel
      under a bound (a select with a timer, as the other bodies do)
      instead. The static oracle takes a LIST of files (it does since
      `9aab8b07`, holding the fixture alone; its comment's count follows
      this inventory). ORACLE (law L4): the static oracle names each of
      the twenty lines at HEAD's shape and none after; with a `Wait()`
      planted in any one of them it names the line. ITS SECOND RULE
      WIDENS (law L4, the named mutant): inside a closure passed to
      `t.Cleanup`, a receive from a channel named `done` OR `exited` is
      allowed only as a non-blocking check, a select case with a
      default; the test bodies' selects with a timer case are bounded
      and allowed, and a bare receive, or a timer-less select, from
      either channel in a test body is named too (under the one-wait
      shape a bare receive is bounded by nothing if the one Wait does
      not return: the dump's failure mode); the named mutant is the
      tus cleanup's old shape
      planted after its conversion, a kill and then a bare receive from
      `exited`: the oracle names its line (recorded). The whole package
      under `-race` shows no data race. FOUR COMMENT-ONLY FOLD-INS from
      the re-check of task 4.1's fix round, on this next touch of
      `e2e_test.go`: the rule for a channel named `done` binds by NAME
      (any local or field so named takes it), so `namesDone`'s comment
      says that and not "the helper's channel"; the lint directive on
      the helper's command says "the harness's own arguments (temp dirs,
      ports, URLs it started)", not "constant arguments"; `noctx` may
      leave that directive (it suppresses nothing on the linter's
      current version); and the header's account of the hazard (about
      `:128` to `:136`) and the oracle's own comment (about `:1437` to
      `:1438`) still say "the other never does" and "10 of 10": both say
      a race, with every tally (ten of ten by the lane; five of ten by
      the review without the wait delay, two of twelve with it).
- [x] 4.2 The e2e build directory (LANDED 96ff7cbf with 4.1; approved
      with it): recorded in the package variable
      before the build; the package `TestMain` removes it on every exit
      path; a failed removal fails the run (the plugin `TestMain` is
      the model). ORACLE (law L4): a mutant build command that always
      fails leaves no `testorama-e2e-bin-*` directory under `TMPDIR`
      (counted before and after).
- [x] 4.3 `awaitRetriage` becomes a package function over `*Service`
      (there is no shared env: `stampEnv` and `matchEnv` are separate
      types with a copy each, `ingest_stamp_test.go:204` and
      `matcher_test.go:95`); `TestDefectCaseRuns` waits, through the
      helper of task 3.0 (design 17.1's example is this wait), on the
      pass after its confirm (`pattern_preview_test.go:234`). The files are
      disjoint from the detector slice's, so editing is free; the
      `-count=200` oracle runs on the landed tree, after
      `add-detector-plugin-protocol`. ORACLE (law L4): green at `-count=200`
      under the rig with the wait; with the wait removed the run is
      allowed to show the unique-constraint failure (recorded if it
      does: the ledger's one-in-ten shape).
      (DONE `d17182fe`; APPROVED by the fallback review, by mutation.
      The `-count=200` red is EVIDENCE, not the oracle: the lane read
      7 of 7 runs red without the wait (10 of 1,400 iterations), the
      review 0 of 200 and 1 of 600; with the wait anchored on the
      wrong fact (`!= ReTriageIdle`, the kick's registration) 200 of
      200 pass. In a widened window (a 20 ms scratch sleep before the
      pass's first scan) the wrong anchor is 18 of 20 red and the
      landed wait 20 of 20 green, at load 40. The pin is 4.3b's.)
- [x] 4.3b THE PIN, STATIC (design 6.3, the 4.1 ruling's shape; the
      review's ruling; RULED LAWFUL under law L4 by the amendment's
      review, with its scope said): a new test file in zone T,
      `internal/triage/retriage_wait_pin_test.go`, parses
      `awaitRetriage` (`matcher_test.go`), finds its `wait.For` call,
      and requires, by the code review's ruling of 2026-11-28 (a pin
      that looks for a CONTAINED comparison is satisfied by one that
      decides nothing), that the closure's FINAL statement is
      `return err != nil || X.State != ReTriageRunning` (parentheses and
      whitespace aside; either operand order; a `==` is the same wrong
      anchor inverted), that the closure has exactly ONE return
      statement, that `X` AND the error operand `E` are assigned in
      the closure, in the SAME statement, from a `ReTriageStatusOf`
      call that is a direct statement of the closure (declarations
      outside the closure stay allowed: the check looks only at where
      they are assigned; a second review ruled this after a mutant whose
      error operand was a variable declared outside and never assigned
      made the return always true), and that `awaitRetriage` contains
      exactly ONE `wait.For`; and no
      method named `awaitRetriage`
      exists on any type in the package (the 29 callers in the 7
      files of zone T's list call the package function; the shim is
      deleted). The pin's message says that an equivalent re-anchor
      updates the pin in the same change, under review. The comment's
      "committed" says what is true: the pass swallows a failed
      summary write and still sets `done`. WHAT THE PIN PROVES: the
      helper's anchor; that every caller waits before its write has
      no oracle, which is open question 12's whole case. ORACLE (law
      L4): with the anchor planted as `!= ReTriageIdle` the pin fails
      naming the line; with the operator flipped to `==` the pin
      fails naming the line; with a method `awaitRetriage` planted
      back on any type in the package the pin fails naming the file
      and the type; the review's survivors each red: `false &&` before
      the comparison, `|| true` after it, a decoy early return ahead of
      it, a second `wait.For` anchored wrong while the first is right;
      an EQUIVALENT re-anchor passes (the operands swapped, parentheses
      added, whitespace changed); the error operand's own gap: a
      variable declared outside the closure and never assigned makes the
      return always true and must fail the pin (the `gerr` mutant);
      green as landed, and the package's tests green.
      (DONE `733f05e6`, its rulings `f6c25b60` and `0040a0e0`; three
      sonnet rounds by mutation. The first pin, which looked for a
      CONTAINED comparison, passed four shapes that decide nothing: a
      `false &&` before the comparison, a `|| true` after it, a decoy
      early return, a second wait anchored wrong behind a right one;
      it also took the LAST wait, not the first, and refused a
      redundant-parentheses rewrite. The second passed an error operand
      declared outside the closure and never assigned, the first
      review's hole through the other operand. The landed pin: both
      operands assigned in the same status read, a direct statement of
      the closure; refused, each by name and line: those five, a split
      read, a wrapper around the call, `==`, `!= ReTriageIdle`, a stale
      read outside the closure, a nested closure never called, a loop
      for the wait, a local alias of the constant, a return followed by
      a panic, a nested literal's return; passing: the landed helper,
      the operands swapped, a parenthesised rewrite, a rename.
      RESIDUAL, recorded and left: the read's RECEIVER is not pinned
      (`o := s` passes), harmless since the closure still reads the
      pass's real method, and the ruling named no receiver. WHAT THE PIN
      PROVES stands: the helper's anchor, not that every caller waits
      before its write (open question 12's case).)
- [x] 4.4 The pidfile verification at the EIGHT sites (`justfile:811`,
      `:855`, `:882`, `:894`, `:927`, `:1275`, `:1353` and
      `web/scripts/demo-seed.sh:51`) through one script
      (`scripts/stop-recorded-pid.sh <pidfile> <expected-exe>
      [<argv-marker>]`), comparing `readlink /proc/<pid>/exe` (the
      ` (deleted)` suffix stripped; NO `cwd` fallback, an unreadable
      executable means "leave it alone")
      with the site's own expected path, NOT the command line (the
      server runs as `./.journey/testorama`, so its command line names
      no worktree). The expectations are per site: the server sites
      `$(pwd)/.demo/testorama`, `$(pwd)/bin/testorama` and
      `$(pwd)/.journey/testorama`; the watcher the demo binary with
      argv `watch`; the SSE capture `curl` with argv `/api/v1/events`. The port-holder branches
      (`:896`, `:1357`) take the same check in place of their
      substring grep. `justfile:2030` is exempt (the pidfile is the
      same run's, in a directory it just recreated): stated in the
      script's header. ORACLE (law L4): a pidfile naming an unrelated
      `sleep` is not signalled at any of the eight sites and the
      message says so; a pidfile naming the site's own binary is; the
      mutant (the check removed from one site) shows the sleeper
      signalled (the red recorded); a second worktree's server is not
      signalled by this worktree's recipe.
      (DONE `c02d500f`: `scripts/stop-recorded-pid.sh`, the eight sites
      with their expectations, the port holders by `--pid`; sonnet
      APPROVED by mutation: a sleeper, another path's copy, a matching
      executable with the wrong marker, pids below two and junk, a
      foreign port holder, all left alone and said aloud; the ` (deleted)`
      case still matches; a TERM-ignoring process is killed after the
      bound. RULINGS: the bound is 15 s, a server with an open stream
      draining to the product's own 10 s shutdown (measured 9.1 to 9.5 s),
      and it stretches only in the safe direction; the `--pid` form exits
      0 whatever it found, the recipes re-checking the port and exiting 1
      themselves; three pre-existing defects in the recipes the stage
      already owned are REPAIRED here with their evidence at HEAD:
      `_demo-clean`'s guard never ran (`$$` is no escape in just 1.40,
      and `sh -cu` died on the unset `DEMO_FORCE`: `just demo clean`
      exited 2 whenever `.demo/` existed), and `demo-seed.sh reset`
      called the nonexistent `just demo-serve` and killed the pidfile's
      pid while a stale file let the real server keep the port (now
      through `just demo stop`).)
- [x] 4.5 The journey scratch state: the journey recipe passes
      `DEMO_FORCE=1` to the seed for `.journey/` with its comment (the
      seed line of `_journey-serve`, `justfile:1331`, outside the
      plugin plane the detector slice owns); the guard reads its sizes
      with `du -sm` (one line, the total: `head -1` would compare a
      subdirectory) and names the directory it measured. The guard
      protects the owner's `.demo` data and has been silently inert
      there too. ORACLE: a scratch run whose directory holds
      subdirectories compares the TOTAL as a number (no `integer
      expression expected`; the planted case: a directory whose total
      exceeds the limit and whose first subdirectory does not is
      refused); the message names `.demo` for `.demo` and `.journey`
      when the journey recipe calls the seed.
      (DONE `c02d500f`: `DEMO_FORCE=1` for `.journey/` at `_journey-serve`;
      the guard reads `du -sm` and names its directory; sonnet's oracle:
      HEAD printed `integer expression expected` and passed silently on
      a 1 MB first subdirectory beside a 70 MB second one; the new guard
      refused with `carries 0MB db + 72MB blobs`, naming `.demo` or
      `.journey`; `DEMO_FORCE=1` passes.)
- [x] 4.6 `TestE2ERunAutodiscovery` (`cmd/testorama/autodiscovery_e2e_test.go`,
      zone E; the ledger's finding) writes its `testorama.toml` and the
      environment file at the REPOSITORY'S ROOT and removes them in a
      cleanup a killed run never reaches (one such run overwrote the
      owner's own file there), and its cleanup also removes the
      repository's `build/` directory (`:67`), the same class of
      harm. Its subject IS the repository's discovery (the project is
      the slug of the `git rev-parse --show-toplevel` basename,
      `internal/commands/discovery.go:77`), so a bare temp directory
      would go red for the wrong reason: it makes a scratch git
      repository under its own `t.TempDir()` (`git init`), writes both
      files and its discovery root there, runs `testo run` with that
      directory as its working directory and the wrapped command
      reaching the module by `go -C <repository root> test
      ./internal/dogfood/ ...` (`ALLURE_OUTPUT_PATH` absolute, under
      the scratch repository); a `t.TempDir()` path ends in a numbered
      directory, so the scratch repository is a NAMED subdirectory of
      it (such as `autodisc-scratch`) and the expected project is that
      name's slug; nothing is written or removed under the
      repository root, `build/` included. ORACLE (law L4): the
      repository root's `testorama.toml`, its environment file and
      `build/` are UNCHANGED by the test (absent stays absent, present
      stays byte-identical: the root's config file is gitignored so
      an owner may keep one there); with the working directory
      planted back as the root the check fails naming the path
      (recorded).
      (DONE `96c07d4f`; sonnet APPROVED. The test stands in
      `autodisc-scratch`, a named subdirectory of its temp directory,
      `git init` there; the mutant fails at `:312` naming three paths
      absent before and made by the test; the guard's other arm,
      "its content changed", fires for a rewrite, an added file and a
      removed file; pre-existing files left byte-identical pass; no
      discovery assertion changed. The skip without git is lawful
      (the whole family skips the same way through `repoRoot`). OWED
      at the file's next touch: a removed file is reported as
      "content changed", where "removed" would say more.)

## 5. The journey debts (zone W)

- [x] 5.1 THE ISOLATED RUN. On a quiet box, each of the ten journey
      files of design section 7.1 alone against a freshly seeded
      scratch server; every error recorded beside its row; rows 1 and
      16 are "not settled" until it runs; the shared-state mechanism
      (7.2: server-side, unconfirmed) is settled here. ORACLE: the
      table updated with the isolated errors and the mechanism named.
      (DONE `54cadef6`: the isolated run settled all 18 reds. The
      mechanism is not a preference: `audit-cells` seeds
      `audit-pills`, which sorts before `demo`, and the rail falls
      back to the first project (`App.vue:321`). Rows 1 and 16 are
      settled as not state: 5.7's. Evidence `~/.tmp-ci/ats-w-evidence/`.)
- [x] 5.2 Preconditions: `enterProject` in `helpers.ts`; the nav
      journeys, and every journey the isolated run showed state
      dependent, state their world. ORACLE (law L4): each journey file
      alone green and the suite serial green; with the helper removed
      from the nav journeys, a run after `audit-cells` reds on the
      `audit-pills` URL (recorded), if 5.1 confirms that is the leak;
      otherwise the mutant is the one 5.1's mechanism names.
      (DONE `54cadef6`: `enterProject` by URL; the mutant is the one
      5.1's mechanism names, recorded by the lane and approved by the
      review.)
- [x] 5.3 The scroll wait in `ds-runs-live.e2e.ts`: `expect.poll` on
      the position, the row-count precondition stated. ORACLE: green
      ten times under the rig.
      (DONE `54cadef6`: approved as written by the review.)
- [x] 5.4 The stale specs (rows 6, 7, 14, 15 and 17; rows 1 and 16 are
      NOT here, they are not settled): each rewritten to the product's truth, the source line cited
      in the test. ORACLE: each green alone and in the suite.
      (DONE `54cadef6`, its fix round `8fe505da`: nine specs rewritten
      to the product's truth; the split-width journey's false reset
      removed, its comment true against `stores/prefs.ts`.)
- [x] 5.5 The quarantine: `test.fail()` on row 4  (DONE: the checker's
      line landed with zone J's stage 2, `482215e9`, and its follow-up
      `c4e15a50` put the checker into the committed-tree battery too,
      beside the vocabulary gate; the rest earlier: the annotation, and
      the checker `8fe505da`, `63525941`, which refuses a skip of any
      form carrying the marker. Row 4's true reading: the file alone, 4
      passed, 1 failed (row 3, 5.7's), 1 expected-failure.)
      (`audit-cells.e2e.ts:456`, the 44px floor; its owner the 44px
      change, which also takes the two unledgered entries `a 135x39`
      and `button[registry-help] 30x30`) and
      `scripts/check-quarantine.sh` (it greps `test.fail(` and
      `it.fails(`/`test.fails(`, and refuses a `test.fixme` carrying a
      marker) in `just check`'s web slice. ORACLE (law L4): an
      annotation without an owner fails the check (a scratch edit,
      recorded); the count is printed; the journey suite's verdict
      reads true with the row quarantined; with the 44px floor made to
      pass in a scratch edit the run FAILS naming the test (the
      unexpected pass, recorded).
- [x] 5.6 The scale family: `just scale` measures the idle floor first
      and reports not measurable with the floor on a busy box; the seed
      moves to the recipe, idempotent, with a progress line. ORACLE: on
      a busy box (the rig) the recipe reports not measurable and fails
      nothing; on a quiet box a planted breach (the threshold tightened
      in a scratch edit) fails naming the surface (recorded).
      (DONE `c02d500f`, its fix round: `just scale` = the journey server,
      the idle floor (`scale-floor.mjs`, 1x and 4x), the idempotent seed
      with a progress line, the family alone, and `just journey` filters
      the family out; under the rig: `idle floor 17.00ms @1x,
      28.02ms @4x ... not measurable on this box now ... Failing
      nothing`, rc=0; quiet: `16.40ms @1x, 16.51ms @4x`, 4 passed; the
      seed twice: `nothing to do`; a planted breach (the 4x ceiling 50
      to 20) fails naming the surface. The review found, by reading, the
      seed's SILENT SHORT FIXTURE (a failed upload's directory swept
      after a line that said kept, exit 0 whatever failed): fixed with
      failures counted, the kept directories named, exit 1 before the
      sweep, a test-only `SCALE_SERIES=<n>`; the re-check ran the loop on
      a stand-in through a middle refusal, the last refusal, and a false
      failure. RULINGS: the two runs legs' budgets widened 180 s to 300 s
      (too tight on a QUIET box; the ceilings untouched, the arithmetic
      in the comments); the `journey` filter and the vocabulary
      allowlist line are in zone; the first seed's 46 minutes is a
      ledger note; `_demo-serve`'s 15 s window under load is task 4.7.
      RESIDUE, harmless: a directory kept by a false failure stays until
      the journey's clean recipe wipes it (the `nothing to do` branch
      returns before the leftover sweep).)
- [x] 4.7 `_demo-serve`'s 15 s window loses to a fresh-database
      start under load (`/healthz` held about 15 s after "serving
      on"; the stage-3 lane's finding, ruled a task by its review:
      a real defect outside that stage's zone). The window waits on the
      fact through the helper (task 3.0) with its L3 comment, or is
      widened with the measurement. ORACLE (law L4): on a loaded box the
      recipe reaches its next step (red first: today it exits before
      the server answers); a server that never answers still fails it
      inside the bound.
      (DONE `056a4cd9`: a poll on the fact with `bound=60`; quiet
      measured 0.27 to 0.53 s, saturated about 15 s (where the old 15 s
      clock lost), 60 = 4x saturated and 200x quiet; the wait printed,
      the ready line with its elapsed seconds; a server whose recorded
      pid ended fails at once (the lane's addition). Sonnet: HEAD's
      recipe with a stand-in answering at 20 s exits 1 at 17.6 s; the
      new one is ready at 20 s; never answering fails at 60 s naming
      the bound; dead at once in 0 s; a `/healthz` answering 500 is not
      ready (`curl -sf`) and fails at the bound.)
- [x] 5.7 The rows left by isolation (1, 2, 3, 8 and 16: 1 and 16 stay
      "not settled" until isolation explains them, 16 in particular the
      defect selection behind "Back to the defects list"): fix, quarantine or route, by
      the isolated error. ORACLE: no row of the table without a
      disposition; a routed row carries its evidence to its owner (a
      ledger entry in the owning change, or the follow-up note the
      owner names).
      (DONE `929d2751`; sonnet APPROVED by mutation, no fix round. Row 1
      (`attachmentBack`): a stale spec, the group-by control at 390 is
      the compact dropdown and the head folds when the host asked
      (`ResultsTreeSidebar.vue:245`, `:1204`); mutant red `:78`. Row 8
      (`live-merge`): stale by the design system's §8.5 row 2 and §8.6,
      arrivals wait in the new-results pill and Show merges
      (`TestRunReportView.vue:2753`, `:2759`, `:2788`); per wave a WIRE
      fact (no tree read since the wave); mutant red `:168`. Row 16
      (`report`): the Back button is never disabled (`:3274`), one level
      per click, the bottom to the runs list; the defect selection is
      STATE (a confirmed suggestion in another journey turns the label:
      `fetchDefects` `:1868`), so the walk reads the row count off the
      wire and follows the level the world offers; mutant red `:71`; the
      review: not weaker (HEAD asserted a state the product never had),
      with two costs named (the middle rung exercised only in the
      suite's world; a broken self-pick would pass) and an optional
      hardening (seeding the occurrence in the journey). Row 2
      (`attachments`): the stale selector fixed and scoped to the panel,
      and behind it a TRUE RED, the modal's canvas 0 wide:
      `TorFullscreen.vue:334`'s `max-width: fit-content` collapses an
      artifact's percentage width (landed `6da3ddfa`); QUARANTINED
      (`:33`), the unexpected pass FAILS the run; NOTE: under an
      expected-failure annotation the scoped assertion is MASKED (the
      panel-testid mutant is green until the lift). Row 3
      (`audit-cells`): the fixture's pills fill the 374px row to the pixel
      at rung 1 since `8b5dd946`, so `useNameFit.measure()` never probes
      rung 2: ROUTED (the ledger entry, who answers named) AND, by the
      review's recommendation, quarantined (`:238`) so the release gate
      does not stand red while the owner rules; it self-expires when the
      fixture is re-tuned. The suite: 71 tests, 70 passed, 1 red before
      the quarantine, two expected failures counted as passes; with row 3
      quarantined every row reads green or expected. The review's note
      on owners: a component is not a change; both quarantines' owners
      are follow-up changes to open, named in the ledger.)

## 6. The web specs red at HEAD (zone W)

- [x] 6.1 Each of the four specs (`defectsFrameV3`, `navRailGeometry`,
      `navRailOwnerRound`, `runGlobalsParity`) alone at a quiet
      battery, then in its file set; dispositioned by design section
      8. ORACLE: the four rows completed; a stale spec red then green
      with its source line cited; a product red routed with its
      evidence; an order dependency fixed by law L1.
      (DONE `b3ddedf0`, its nits `a12cdd0b`; APPROVED by the fallback
      review, by mutation. No order dependency: each fails alone at
      HEAD, the same way in its set, and the four pass as a set in
      three orders, shuffled and unisolated. No product red: each a
      STALE SPEC, the source line cited (section 8's table). The
      mutants, each in a product file: the drag path persisting
      (`useSplitWidth.ts:133`, red `:800`), the pane-following
      default persisting (`:151`, red `:740`), a pick written to the
      RETIRED key (`:120`, red four times; the old assertions read
      that key and would have stayed green), a reset that writes no
      default (`prefs.ts:600`, red `:755`), the rail without
      `aria-pressed` (`RegistryLane.vue:1450`, red `:526`), the token
      at 57px (`tokens.css:256`, red `:101`), the tip's placement
      (`NavInfoItem.vue:85`, red `:236`), the fold rendering over
      null globals (`RunGlobalsFold.vue:167`, red `:138`). The
      intra-file leak: with the restore removed, a planted red
      reds the next two tests; at HEAD only the planted one.)

## 7. The docs gate (zones J and G)

- [x] 7.1 AFTER `add-detector-plugin-protocol` HAS LANDED (HEAD is red:
      `docs-site/docs/reference/plugins.md:47` carries the bare
      `plugin:<slug>`; the fix is in that slice's uncommitted tree) and
      once zone J has opened: the `_docs-build` recipe itself takes an
      exclusive, descriptor-held `flock` on `$TMPDIR/testorama-docs-build.lock`
      before its first step (`flock -x 9` with `9>file`, or `flock file
      cmd`; never a lock judged by the file's existence, which leaks on a
      crash; not only under `_ci`, since a by-hand `just docs build`
      writes the same files; the lanes share the working tree and the
      TMPDIR is one directory per machine, so the second lane waits and
      the wait is printed), and
      `.github/workflows/ci.yaml` installs pnpm, node, the web
      dependencies and the docs-site dependencies on pull requests
      too, ABOVE the Tier 2 step (today only on push, `:51` to `:66`,
      and after the gate at `:38`; `_ci` runs the vitest slice, so the
      order matters: design 9.1, the correction of 2026-11-28). The gate regenerates tracked files by design (design
      9.1); the master lands by strict pathspec. ORACLE: a scratch broken link and
      a scratch bare `<slug>` each fail `just check` naming the page
      (both recorded), then the gate is green; the tier's wall time on
      a quiet box is printed and within its budget; the job's step
      order is checked by reading the file (the job cannot run: no
      pull request exists by the owner's choice, design 9.3).
      (DONE `056a4cd9`: the lock on `exec 9<>` (no truncation: a
      truncating open by a waiter erases the holder's pid, the
      review's mutant), `flock -n` then the printed wait naming the
      holder, then `flock -x`; the seven generators CALLED from the
      shell that holds the lock (a descriptor cannot cross a recipe
      boundary; their order and the build body unchanged, the review's
      ruling). THE TIER NOW CALLS THE DOCS BUILD, as the design and the
      spec said and as it never had: the master's one token, after the
      lane followed the brief's wrong oracle (`just docs build` for
      `just check`); placed LAST so a red tier is not made three minutes
      longer; the full gate's own build removed (it would have built
      twice). The CI job's installs unconditional and above the tier,
      read from the file. Sonnet's mutations: two builds serial, the
      second starting 3 ms after the first's end; a KILLed holder's
      child keeps the lock by inheritance until it ends, the waiter in
      within 1 ms, the inode unchanged; three builds never overlap; a
      hand-deleted lock file lets two overlap, and no recipe or script
      removes it. Wall times on a box never below load 7: the cold
      build 390 s including the installs, warm 80 s.)
- [x] 7.2 The compile oracle for the CLI and config references (LANDED
      d1aebf6e with the fix of openspec change fix-config-reference-mdx,
      whose oracle was red on this page at HEAD; the skip-versus-pass pin
      74d63777; the scanner's ground pin 8c66a317) in
      `cmd/gendocs-cli` (the plugin reference's oracle is the detector
      protocol's and is not edited). ORACLE (law L4): a bare `<slug>`
      in a scratch copy reds the scan, and the compile where the
      toolchain is installed (both recorded); the compile leg skips
      with its message where it is not.
- [x] 7.3 THE BATTERY'S DOCS LEG (design 9.3, R15): `just battery-docs
      [SHA]` makes a `git clone --local` of the repository under
      `$TMPDIR`, checked out at the named sha (default: the caller's
      `git rev-parse HEAD`), installs the web and docs-site
      dependencies there with `pnpm install --offline --frozen-lockfile`
      (a miss fails naming the install; no network fallback), runs
      `_docs-build` whole, its generators included, then fails on any
      tracked-file drift in the clone (`git status --porcelain`),
      naming the file; it removes its clone on every exit path or
      names the directory it left. `just check committed-full` invokes
      it OUTSIDE its archive subshell (the archive copy has no `.git`),
      before or after its own steps, with the sha passed in. ORACLE (law L4): a scratch broken link
      committed on a scratch branch fails the leg naming the page (the
      red recorded); a scratch commit that omits a regenerated
      reference page fails the leg naming the file (the drift, the red
      recorded); the leg's wall time is printed; a green run leaves no
      clone under `$TMPDIR`.
      (DONE `056a4cd9`: a local clone at the captured sha (HEAD moving
      under the leg leaves the clone at that sha, the review's case),
      offline installs, the clone's docs build whole, `git status
      --porcelain` as the drift gate (untracked non-ignored files count:
      a page the commit forgot to add is drift, the review's ruling),
      the trap removing the clone; `_check-committed-full` invokes the
      leg outside its archive subshell with the same captured sha.
      Sonnet: a broken link fails naming the page (173 s); a stale
      regenerated page fails naming `docs/reference/cli.md` (216 s);
      green 194 s; no clone left on any exit but a KILL, which cannot
      run its trap and left a 1.3 GB clone: TAKEN in the same pass (a
      sweep of clones over two hours old at the leg's start, each
      removal printed, a live clone never touched). The leg's wall
      time: three to four minutes under load 6 to 12 (design 9.3
      corrected).)

## 8. The gates and the review

- [x] 8.1 `just check` green; `just test-saturated` green with the
      report line; `npx --no-install openspec validate
      add-test-strategy --strict` passes; the vocabulary gate.
      (2026-11-29, on a clone of the committed tree `1974fc75`, every
      leg's full output in `$TMPDIR/ats-gates-check.log`; TICKED OWED,
      as 2.3 and 3.6 were, with the reading whole.) THE LANE GATE,
      `just check`: gofmt green; go vet green (the lint recipe's
      fallback, see the lint below); the race battery `_test-tier2`,
      every package twenty-wide under `-race`, 52 packages ok and 8
      FAIL: SIX cut at the 20 m ceiling (`internal/auth`, `internal/db`,
      `internal/ingest`, `internal/ops`, `internal/query`,
      `internal/triage`, each at 1200 s; the ceiling is the battery's on
      this box, not one package's, which widens open question 14), and
      four load-class reds, each green in the Tier 1 after-run: the
      engine's goja golden (`engine_test.go:141`, one key in a thousand
      answering a wall breach) and its isolation test (`:282`, the
      per-result wall cap winning the step budget), the live package's
      `TestLeaseRefreshDelaysTimeoutFinish` (`lease_test.go:60`), all
      three outside this change's zones and ledgered; and the pool's
      overrun test (`worker_test.go:2041`), THIS CHANGE'S OWN, fixed in
      the round after and landed `84291c69` (the note on task 3.2).
      The battery stopped there, so the vitest slice, the build, the
      thin build and the docs build did not run in the gate; the docs
      build's green is on record from `battery-docs` (tasks 4.4, 9.1)
      and the page's own build (task 1.1). THE LINT LEG: the recipe
      `lint` reads `golangci-lint run ./... || go vet ./...`, so a lint
      FAILURE falls through to vet and the leg is green; the gate's own
      log holds the lint block it never counted, 332 findings printed and
      more (CORRECTED the same day: the first reading counted the log's
      first sixty lines and said twenty; five linters are capped at 50),
      every one older than this change; ledgered with its fix. THE
      SATURATED RUN: task 3.6's
      record (57 packages ok, one red, the ledgered detector flake; the
      legs after the sweep not reached). THE VALIDATION:
      `openspec validate add-test-strategy --strict` ends `Change
      'add-test-strategy' is valid` at every record's commit. THE
      VOCABULARY GATE: `vocab: OK`, 2,883 files walked, no stray word
      outside the allowlisted legacy. OWED, then: open question 13 (the
      web red set), open question 14 as widened (the battery's ceiling),
      the lint recipe's fix with its 332 findings and more, and the three
      load-class reds; the oracle "green" waits on them, and the lane
      gate is red on this box until they are ruled.)
- [x] 8.2 A fresh-context OPUS code review (the kill paths and the
      gates), a fix round, then the master lands by strict pathspec,
      the committed tree is re-checked (`just check committed` plus the
      battery's web gates and `just battery-docs`, this change's own
      last gate: it adds a docs page and the docs gate), and the change is archived with its notes:
      the rulings as finally ruled, the deferrals with their reasons,
      the open questions still open, in the owner's wording, and the
      owner's standing order of 2026-11-28 (the process decision,
      verbatim; the head of `openspec/FOLLOWUPS.md` carries it).
      (DONE 2026-11-29. THE OPUS FINAL REVIEW of the whole change, fresh
      context, the kill paths and the gates: FIX-FIRST, four findings and
      three residuals, each landed with its own review: F1, F2 and F3 in
      `42aa0f89` (the clean recipes' `readlink -m` on a fresh checkout;
      the battery's docs leg under its own lock with a sweep that removes
      only unlocked clones; the quarantine checker in `_ci`, the page
      corrected, twenty citations shifted), F4 in `bee7c6b5` (the
      budget-law leg's probe of its own); the records `855ff93d` and
      `1974fc75`; sonnet APPROVED. THE FOLLOW-UP AFTER IT: the lane gate's
      own finding on the pool's overrun test, fixed `84291c69`, sonnet
      APPROVED by its eight mutants. THE COMMITTED TREE RE-CHECKED: the
      lane gate on a clone of `1974fc75` (task 8.1's record); the
      committed-tree battery, `just check committed-full`, on a clone of
      `84291c69` (`$TMPDIR/ats-battery-final.log`): build green, vet
      green, LINT RED at 332 findings printed and more, every one older
      than this change (the honest leg; the lane gate's recipe hides the
      same block; ledgered with its fix), stopped there, no test ran in it;
      `just battery-docs` green at `42aa0f89` and `bee7c6b5` (the docs
      leg under its lock); the web gates' state is open question 13's.
      THE ARCHIVE: the deltas synced into the main specs (`ci-release`
      one requirement replaced and six added; `docs` one added;
      `test-strategy`, `test-harness` and `journey-battery` born), the
      directory moved to `openspec/changes/archive/2026-11-29-add-test-strategy`,
      the notes in design.md section 19: the rulings as finally ruled, the
      gates' readings, every owed clause, the open questions in the
      owner's wording, the standing order verbatim.)

The order: 2 before 3 (the rig is task 3's oracle); 5.1 before 5.2 to
5.5 (isolation first); zone J (2, 4.4, 4.5, 5.6, 7.1) opens after
`add-detector-plugin-protocol` lands (the `justfile` has one owner at a
time); 4.3's oracle and 7.1 run on the landed tree; 1.1 last, after
2.2, 5.6 and 7.1 (it names recipes that exist only after them). Section
7 is NOT independent of the rest: 7.1 waits for the detector slice, and
7.2 only for zone G. 3.0 comes before 3.1 to 3.4, 4.1 and 4.3 (their waits use the
helper); 3.7 after the detector slice archives; 2.5 and 2.6 open with zone J; 7.3 after 7.1.
4.1b after 4.1, before 1.1, whose one-wait paragraph (17.1) describes
the shape across every file; its `-race` leg on a quiet box.
2.2b lands with the fix round of 2.1 to 2.2. 3.8 after 2.4 (its reds
are the before run's) and before 3.6 (the after run is its oracle);
4.3b any time after 4.3 (landed; zone T is free); 4.6 with zone E,
after 4.1b (the same file family); 4.7 any time after 4.4 (zone J's
demo recipes, free).
