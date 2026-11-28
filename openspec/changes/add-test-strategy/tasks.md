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

- [ ] 0. THE OPUS SPEC REVIEW. The review rules on R1 to R10 (design
      section 12), the seven laws and the eleven open questions (the
      proposal); its verdict is folded into design.md. ORACLE: the
      review record; `npx --no-install openspec validate
      add-test-strategy --strict` passes.

## 1. The strategy document (zone D; written LAST, see the order paragraph)

- [ ] 1.1 AFTER 2.2, 5.6 AND 7.1 HAVE LANDED (its oracle names `just
      test-saturated`, `just scale` and the docs build, which exist
      only after them). Write `docs-site/docs/developers/test-strategy.md` from
      design sections 2 and 3: the tiers table, the seven laws, each
      with its rationale and its precedent in the tree. Add the page to
      the Developers sidebar (`docs-site/sidebars.ts`) and link it from
      `DEVELOPMENT.md`'s verification battery. ORACLE: the strict docs
      build is green with the page; every recipe the page names exists
      in the justfile (a grep, zero misses, including `test-saturated`
      and `scale`); the vocabulary gate; no em-dash in the page.

## 2. The rig, the contract and the manifest (zone J)

- [ ] 2.1 `scripts/stress-run.sh`, from the lane's script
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
- [ ] 2.2 `just test-saturated`: Tier 1 (Go sweep, server slice and
      vitest) under the rig with one hog per core, on the shared box
      only. Tier 2 is out of the promise until a `check-saturated` rig
      run exists (a later change). ORACLE: a run finishes with the
      report line as its last line; a run whose hogs never started is
      refused on its live-hog count, whatever the box's other load; the
      first run records how the vitest slice (20 s timeouts) fares.
- [ ] 2.3 `scripts/test-serial.txt`, empty, with its header contract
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
      parallel sweep (counted from the run's output); `just test` is
      green with the empty manifest and prints the none line.
- [ ] 2.4 THE BEFORE RUN. `just test-saturated` on the tree before
      task 3, its log kept as `$TMPDIR/ats-saturated-before.log`.
      ORACLE: the log shows the task 3 tests red with the report line
      present.

## 3. The pool and the memory-bound debts (zones P and Q)

- [ ] 3.1 `TestStackOracle`: shape (a), the job budget widened beside
      the result wall, with the comment law L3 asks for. ORACLE: green
      at `-count=40` under the rig; the mutant (the budget back at its
      default) reads the clock breach again (recorded).
- [ ] 3.2 `TestPoolAnswersTheSpikeGoldenThroughChildren`,
      `TestPoolKeepsAWarmChildPerSlot` and the two warm soaks: shapes
      (b) and (c), the accounting invariant in place of the reuse
      floors, the sliced workload so several jobs share one child's
      life. The claim "500 results inside the default slot budget"
      becomes a stated budget with its margin and measurement (or its
      manifest row, by open question 10's answer). ORACLE: green at
      `-count=40` under the rig, then `-race -count=10` on an idle box;
      the warm-path mutant (a child ended after one job) reds the
      invariant (recorded).
- [ ] 3.3 `TestPoolMemoryLimitEndsTheAllocatingChild`: shape (c), the
      lawful job ordered or sized so the CPU limit cannot be what ends
      it. ORACLE: green at `-count=40` under the rig.
- [ ] 3.4 `TestSrvSandboxWorkerIsTheReExecdChild`: shape (a), the wide
      clock its sibling soak uses. ORACLE: green at `-count=40` under
      the rig.
- [ ] 3.5 `TestCompareScanMemoryBounded`: parallel-unsafe by
      construction (a process-wide `HeapAlloc` read in a parallel
      package): the test goes serial with a comment naming the shared
      state. The bisect (alone and in parallel under the rig) only
      confirms it; failing alone is routed to the compare's owner with
      the number. ORACLE: the bisect log
      (`$TMPDIR/ats-compare-bisect.log`); green at `-count=20` the way
      the bisect says.
- [ ] 3.6 THE AFTER RUN. `just test-saturated`, its log kept as
      `$TMPDIR/ats-saturated-after.log`. ORACLE: green with the report
      line. A test still red is NOT given a manifest row on the strength
      of that run: the hogs run through the serial leg too, so the leg
      only removes the gate's own parallel sweep. A row is admitted only
      when the test is green in the serial leg under the rig; a test
      red there is a budget defect to fix, or the task is not done.

## 4. The fixture debts (zones E, T and J)

- [ ] 4.1 The e2e single wait and the bounded cleanup: one helper for
      the seven cleanup closures in six tests that call `Wait()` beside
      a goroutine already waiting (`e2e_test.go:355`, `:419`, `:536`,
      `:757`, `:885`, `:908`, `:1139`) and for the server's (`:125`);
      the one-wait shape is the helper's own at `:1228` to `:1241`. The
      process group (`Setpgid`, the cleanup's group `SIGKILL`) and
      `WaitDelay` are DEFENCE IN DEPTH, labelled as such. ORACLE (law
      L4): the named mutant is the concurrent second `Wait()`: kill
      while the goroutine waits, then call `Wait()` again on a
      test-side bound; at HEAD's shape it does not return (red
      recorded, deterministic), with the helper no site calls it. A
      second, defence-in-depth check: a script that leaves a `sleep`
      holding its output and ignoring the terminate signal, the cleanup
      returns within two seconds and no `sleep` of the group remains;
      and a `-race` run of the package reports no data race in a
      cleanup.
- [ ] 4.2 The e2e build directory: recorded in the package variable
      before the build; the package `TestMain` removes it on every exit
      path; a failed removal fails the run (the plugin `TestMain` is
      the model). ORACLE (law L4): a mutant build command that always
      fails leaves no `testorama-e2e-bin-*` directory under `TMPDIR`
      (counted before and after).
- [ ] 4.3 `awaitRetriage` becomes a package function over `*Service`
      (there is no shared env: `stampEnv` and `matchEnv` are separate
      types with a copy each, `ingest_stamp_test.go:204` and
      `matcher_test.go:95`); `TestDefectCaseRuns` waits on the pass
      after its confirm (`pattern_preview_test.go:234`). The files are
      disjoint from the detector slice's, so editing is free; the
      `-count=200` oracle runs on the landed tree, after
      `add-detector-plugin-protocol`. ORACLE (law L4): green at `-count=200`
      under the rig with the wait; with the wait removed the run is
      allowed to show the unique-constraint failure (recorded if it
      does: the ledger's one-in-ten shape).
- [ ] 4.4 The pidfile verification at the EIGHT sites (`justfile:811`,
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
- [ ] 4.5 The journey scratch state: the journey recipe passes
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

## 5. The journey debts (zone W)

- [ ] 5.1 THE ISOLATED RUN. On a quiet box, each of the ten journey
      files of design section 7.1 alone against a freshly seeded
      scratch server; every error recorded beside its row; rows 1 and
      16 are "not settled" until it runs; the shared-state mechanism
      (7.2: server-side, unconfirmed) is settled here. ORACLE: the
      table updated with the isolated errors and the mechanism named.
- [ ] 5.2 Preconditions: `enterProject` in `helpers.ts`; the nav
      journeys, and every journey the isolated run showed state
      dependent, state their world. ORACLE (law L4): each journey file
      alone green and the suite serial green; with the helper removed
      from the nav journeys, a run after `audit-cells` reds on the
      `audit-pills` URL (recorded), if 5.1 confirms that is the leak;
      otherwise the mutant is the one 5.1's mechanism names.
- [ ] 5.3 The scroll wait in `ds-runs-live.e2e.ts`: `expect.poll` on
      the position, the row-count precondition stated. ORACLE: green
      ten times under the rig.
- [ ] 5.4 The stale specs (rows 6, 7, 14, 15 and 17; rows 1 and 16 are
      NOT here, they are not settled): each rewritten to the product's truth, the source line cited
      in the test. ORACLE: each green alone and in the suite.
- [ ] 5.5 The quarantine: `test.fail()` on row 4
      (`audit-cells.e2e.ts:466`, the 44px floor; its owner the 44px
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
- [ ] 5.6 The scale family: `just scale` measures the idle floor first
      and reports not measurable with the floor on a busy box; the seed
      moves to the recipe, idempotent, with a progress line. ORACLE: on
      a busy box (the rig) the recipe reports not measurable and fails
      nothing; on a quiet box a planted breach (the threshold tightened
      in a scratch edit) fails naming the surface (recorded).
- [ ] 5.7 The rows left by isolation (1, 2, 3, 8 and 16: 1 and 16 stay
      "not settled" until isolation explains them, 16 in particular the
      defect selection behind "Back to the defects list"): fix, quarantine or route, by
      the isolated error. ORACLE: no row of the table without a
      disposition; a routed row carries its evidence to its owner (a
      ledger entry in the owning change, or the follow-up note the
      owner names).

## 6. The web specs red at HEAD (zone W)

- [ ] 6.1 Each of the four specs (`defectsFrameV3`, `navRailGeometry`,
      `navRailOwnerRound`, `runGlobalsParity`) alone at a quiet
      battery, then in its file set; dispositioned by design section
      8. ORACLE: the four rows completed; a stale spec red then green
      with its source line cited; a product red routed with its
      evidence; an order dependency fixed by law L1.

## 7. The docs gate (zones J and G)

- [ ] 7.1 AFTER `add-detector-plugin-protocol` HAS LANDED (HEAD is red:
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
      `.github/workflows/ci.yaml` installs pnpm, node and the docs-site
      dependencies on pull requests too (today only on push, `:51` to
      `:66`). The gate regenerates tracked files by design (design
      9.1); the master lands by strict pathspec. ORACLE: a scratch broken link and
      a scratch bare `<slug>` each fail `just check` naming the page
      (both recorded), then the gate is green; the tier's wall time on
      a quiet box is printed and within its budget.
- [ ] 7.2 The compile oracle for the CLI and config references in
      `cmd/gendocs-cli` (the plugin reference's oracle is the detector
      protocol's and is not edited). ORACLE (law L4): a bare `<slug>`
      in a scratch copy reds the scan, and the compile where the
      toolchain is installed (both recorded); the compile leg skips
      with its message where it is not.

## 8. The gates and the review

- [ ] 8.1 `just check` green; `just test-saturated` green with the
      report line; `npx --no-install openspec validate
      add-test-strategy --strict` passes; the vocabulary gate.
- [ ] 8.2 A fresh-context OPUS code review (the kill paths and the
      gates), a fix round, then the master lands by strict pathspec,
      the committed tree is re-checked (`just check committed` plus the
      battery's web gates), and the change is archived with its notes:
      the rulings as finally ruled, the deferrals with their reasons,
      and the open questions still open, in the owner's wording.

The order: 2 before 3 (the rig is task 3's oracle); 5.1 before 5.2 to
5.5 (isolation first); zone J (2, 4.4, 4.5, 5.6, 7.1) opens after
`add-detector-plugin-protocol` lands (the `justfile` has one owner at a
time); 4.3's oracle and 7.1 run on the landed tree; 1.1 last, after
2.2, 5.6 and 7.1 (it names recipes that exist only after them). Section
7 is NOT independent of the rest: 7.1 waits for the detector slice, and
7.2 only for zone G.
