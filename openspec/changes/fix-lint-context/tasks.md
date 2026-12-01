# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows each
wave's implementation (OPUS on every product file, the advice's tier for
L4, because each fix is a judgment about a lifetime; SONNET on the test
files this change adds); fix-first verdicts get a fix round; UX work gets
no UI review here (no UI file is touched). Implementers never commit;
the master lands by strict pathspec and re-checks the committed tree.
Commands go through `just`. Every task names its ZONE (design 4) and
its ORACLE (design 7). A BEFORE red is recorded, never asserted: its log
lands under `$TMPDIR` with this change's prefix (`flx-`), never a bare
`/tmp` name. THE LANE'S ROUTE (design 6): the committed
`scripts/lint-baseline.txt` is copied to
`$TMPDIR/fix-lint-context-baseline.txt` at the lane's start, the copy is
lowered with `LINT_BASELINE=$TMPDIR/fix-lint-context-baseline.txt bash
scripts/lint-baseline.sh write` on the lane's tree, the lane's lint leg
is read with the same `LINT_BASELINE`, and the copy's diff is the task
note's evidence; the lane never edits the committed file. THE ORDER
(design 5): wave 1 Z1 (Z2 reads zero at birth), wave 2 Z3 (Z4 reads
zero), wave 3 Z5 with Z6, wave 4 Z7 alone; two lanes at a time in
different zones, each in its own worktree; the classes visit a zone in
the order L2, L3, L4, L5, so each of this change's lanes starts when
L3's lane has left its zone. (THE MASTER'S NOTE, 2026-12-01: WAVE 1
STARTED OUT OF THAT ORDER, L4 before L2 and L3 on Z1, because the lane
gate's lint leg read RED at HEAD on this class's own key
(`internal/server contextcheck 18 against 16`, two latent chains lane
B's Go sub-zone made reachable, FOLLOWUPS 2026-12-01) and the key had
to be paid before any other class's lane could read its gate on the
package; NO lane held Z1 at the moment (the one-owner law kept), the
BOX free (the race battery's measurement landed, the fixture's readings
not begun); mechanical's and resources' Z1 lanes therefore rebase on
THIS wave's landing and read their findings on the born JSON against
the tree as it stands, tus.go shared by all four classes as their
designs already say.) THE START AGAINST THE WORK IN FLIGHT:
THE BOX IS A STANDING CONDITION: no lane runs lint or a test until the
master records the box free (the race battery's `RACE_P` measurement
and the template fixture's readings are what puts it there); the box
was lifted on 2026-11-30, and a later measurement puts it back until
the master records it free again; the anatomy's P lane and the
sweep's lanes hold web test files only, so no file here, but the box
until then. The product-file findings of a zone may start
once task 0 is approved and L3 has left it; no test file is touched for
the two linters (R-L3), so the template fixture's lanes block no
finding here; the tests this change adds are new files or additions to
a package's own test files and never edit the fixture's named files
(`internal/auth`: zone A is `store_test.go` plus the new
`dbtemplate_main_test.go` exactly, while `middleware_test.go`,
`oidc_rs_test.go` and `sessions_bearer_test.go` follow `testDB` and are
not edited; `internal/triage`: `consumer_test.go`, `defects_test.go`,
`ingest_stamp_test.go`, `fingerprint_backfill_test.go`, `plugindetector_main_test.go`);
`add-retriage-hold-point` owns `internal/triage/retriage.go` when its
lane opens (task 3 takes that file only when no lane holds it, else
defers its four findings to task 6); a cross-zone edit (R-LC-8: the
drop is in another package, traced on the lane's own JSON) is taken
only where no open lane holds the file AND no lint lane of any class
holds the file's zone (else task 6, the zone named), the master
confirming at the dispatch. A finding a lane reads as a
product fault is BLOCKED with the finding in its task note and routed
(the proposal's Open questions); the opus review rules the six files
the advice names. THE LINT FORM WITH A DASH may be quoted only inside
backticks, and is better described.

- [x] 0. THE OPUS SPEC REVIEW (the fallback reviewer first while the
      Claude quota is out, the OPUS review of record once
      it returns, 23:00 Europe/Zurich, against the same brief). The
      review rules on design 3 (R-LC-1 to R-LC-6: the thread, the
      detach with its two shapes (post-response work under
      `WithoutCancel`; long-running work under the root context where
      the service has one, never immortal and never a root this change
      adds) and its stored-context clause (a registry's stored context
      is never request-derived: suppressed naming the storage), the
      shutdown path, the context-carrying APIs with the opener's and the
      plugin process's exceptions, the store
      method), on the six files the advice names and their
      readings (design 1 and 3), design 4 (the zone rulings, R-LC-7),
      design 5 and 6 (the order, the route, R-LC-8's two conditions),
      the delta in `security` ("Hardened static analysis": the R-L3
      clause's context discipline, standing on `fix-lint-resources`
      (L3)'s archived letter) and the owner's
      delegation carried verbatim in the proposal; its verdict is folded
      into design.md. Review tier of the code review: opus on product
      files, sonnet on the added tests, per wave. ORACLE: the review
      record; `npx --no-install openspec validate fix-lint-context
      --strict` ends `Change 'fix-lint-context' is valid`.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief; FIX-FIRST, eight items, folded in one
      round, the first the one that would have written a defect: the job
      registry STORES the context it is given as the loop's lifetime, so
      the ruled detach would have parked a requester's principal on a job
      for the server's life; the four route lines keep the server's root
      under a scoped suppression naming the storage, and the letter says
      so. A re-review found every item folded and one the parallel rounds
      could not see: this delta still carried the resources class's close
      form from before its own fix; rebuilt on the LANDED letter, the
      diff two hunks, the master's own count the same.

      (THE OPUS REVIEW OF RECORD, 2026-11-30, after the quota returned:
      every count matched the JSON to the finding, the zones
      file-disjoint, the rulings lawful as written (the detach with
      WithoutCancel, the stored-job ruling against EnsureJob, the
      shutdown path, the opener detach, the comma-list directives, the
      baseline route). FIX-FIRST on eight items, folded by a GLM round
      with every citation verified at HEAD: the store interface that
      does not exist (a sibling method on the concrete KeyStore pays the
      finding without touching a test); the touch before any principal
      is attached; the plugin supervisor's false premise (a scoped
      suppression, not a thread); the letter's scope parenthetical moved
      to its ruling and the lifecycle-owned child clause added; the
      retriage kick's risk written; three rulings folded so the lanes do
      not wait (bridge.go, oneshot.go, run.go, facts.go); the archive
      order gated on the resources class; the stale box and the fixture
      list. The master folded the round's leftovers: the detach premise
      qualified at the touch site; the clause extended to a
      lifecycle-ended goroutine; the EnsureJob ruling recorded lawful;
      the two unrated sites (custom_backfill.go:101, offline.go:213) the
      lane's to rule with their mutants. A fresh opus re-review of the fold was taken (2026-11-30, replicated-cerf: FIX-FIRST on six small items, folded; the fallback confirmed the fold; THE OPUS CONFIRMATION OF THE THIRD ROUND, 2026-11-30 09:00: CONTEXT and GOSEC both APPROVED, every item read as folded, no duplicated sentence in either change, the chained letter equal, the spec debt of this change CLOSED.)
- [ ] 1. WAVE 1, Z1 (`internal/server` product files; Z2's zero
      recorded; design 4.1 and 4.2). ZONE Z1 (16 findings, 9 files):
      `routes_plugin.go:398`, `:1050`, `:1074` (threads),
      `routes_reports.go:420`, `:464`, `:614` (a non-inherited new
      context: traced on the lane's own JSON before any edit, the
      package named, R-LC-8 on that package's zone, the files named in
      the note if taken here), `routes_remoteimport.go:615` and
      `routes_schedules.go:604` (`EnsureJob(s.imports.ctx, ...)`: the
      stored job context, kept and suppressed, never detached) with
      `:630` and `:625` (the rooted run's goroutines, suppressed with
      the same reason; G118 on the lines named as L5's), `tus.go:1223`
      and `:1237` (the context forwarded), `middleware_orgurl.go:379`
      (one derivation, the second line gone), `routes_notify.go:228`
      (the deliverer's lifetime: the root context explicit or the
      suppression naming it), `routes_oidc.go:288` (the closure takes
      `ctx`), `routes_query.go:934` (the export job's
      `context.WithoutCancel(r.Context())`, the hand-attached principal
      replaced, the comment kept and completed). THE TESTS: M-C2 and
      M-C3 for the export job's detach (its run sees the requester's
      principal after the response), M-C4 where a thread reaches a query
      (or the stated reason). ZONE Z2: the recorded zero (the lane's JSON and the copy).
      ORACLE: M-C1 (Z1 by file; the key `internal/server contextcheck`
      reads zero on the copy); M-C2, M-C3, M-C4; M-C7; M-C8; M-C9
      (`just testf` for the touched families; the server battery at the
      landing); the evidence diff per key with both numbers. REVIEW:
      OPUS on the product files (the six named files of this zone:
      `routes_oidc.go`, `tus.go`; `bridge.go` is Z7's), sonnet on the
      added tests.

- [ ] 2. WAVE 2, Z3 (`cmd/testorama`, `internal/commands`,
      `internal/commands/full`; Z4's zero recorded; design 4.3 and
      4.4). ZONE Z3 (13 findings, 5 files): `internal/commands/watch.go:464`,
      `:479`, `:498` (the shutdown path's three scoped suppressions
      naming the reason; M-C5: the shutdown test, red under the mutant
      that hands the shutdown the signal's context), `internal/commands/run.go:292`
      (RULED, design 3.4: the comma list `//nolint:gosec,noctx // opaque by design: the user's own command line; the runner ends the child through its own signal path (R-LC-4)`,
      the standing reason kept and this change's added after it, one
      directive on the line; no thread and no test here; the
      `WaitDelay` bug stays with its own change),
      `internal/commands/full/offline.go:183`, `:185`, `:191` and
      `full/query.go:252`, `:254`, `:256` (the opener:
      `exec.CommandContext(context.WithoutCancel(ctx), ...)` with the
      comment; M-C6's reading), `full/serve.go:259`, `:279`, `:371`
      (`(*net.ListenConfig).Listen(ctx, ...)` with the serve's
      context; the shutdown test that the listeners close). ZONE Z4:
      the recorded zero. ORACLE: M-C1 (Z3 by file; the three keys read
      zero on the copy); M-C5 recorded; M-C6; M-C7; M-C8; M-C9 (`just
      testf '.' ./internal/commands/...`; the srv and full serve tests
      named); the evidence diff per key. REVIEW: OPUS on the product
      files (`watch.go` among the six named), sonnet on the added
      tests.

- [ ] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5
      (48 findings, 13 files): the two helpers take `ctx` first
      (`triageRow`, `emit`), the 43 call sites pass theirs (ten files;
      the counts in design 3.1), `breaker.go:82` (a thread),
      `retriage.go:172` and `:234` (the kick's lifetime: the scoped
      suppression naming the lifetime and the shutdown gap, since
      `triage.Service` has no root at HEAD and none is given here;
      read against `add-retriage-hold-point`'s lane: deferred to task 6
      if that lane holds the file), `custom_backfill.go:101` (the
      manual backfill's cancel: the suppression naming it, no root
      derived), `facts.go:219` (the seed, RULED design 3.2: `ctx`
      threaded if `syncDetectorFacts` is compute-only, the lane
      confirming it writes nothing; if it writes, the detach). ZONE Z6 (7
      findings, 3 files): `examples/synthetic/audit/harness.go:95`
      (the listener), `:132`, `:147` (the harness's own commands),
      `:168` (`NewRequestWithContext`), `explain.go:82`, `:117` and
      `plugins/xcresult/db.go:265` (`QueryContext`). ORACLE: M-C1 (Z5
      and Z6 by file; the three keys read zero on the copy); M-C4 where
      a thread reaches a query (the triage helpers: the stated reason
      where the transaction already carries the context); M-C7; M-C8;
      M-C9 (`just testf '.' ./internal/triage` with the heavy manifest's
      ceiling, `./examples/synthetic/...`, `./plugins/xcresult/...`);
      the evidence diff per key. REVIEW: OPUS on the product files,
      sonnet on the added tests.

- [ ] 4. WAVE 4, Z7 ALONE (design 4.7; 18 findings, 11 files). THE SIX
      NAMED FILES' REMAINDER FIRST: `internal/auth/sessions.go:305`,
      `:309` (the reap detached: `context.WithoutCancel(ctx)`, the
      comment) and `:320` (`touchLastUsed(ctx, id)`:
      `context.WithTimeout(context.WithoutCancel(ctx), 5s)`; M-C2 and
      M-C3 through the store's recording seam or the row: the touch
      lands after the request's cancel and under the request's value;
      the mutant red, recorded), `internal/auth/middleware.go:441` (the
      store method, RULED design 3.6: `(*KeyStore) AuthenticateContext(ctx, token)`
      added, the middleware calls it, `Authenticate(token)` stays as
      its wrapper over `context.Background()`; the new method threads
      `ctx` into `LookupAPIKeyByHash` and detaches `touchLastUsed`'s
      goroutine (`store.go:320`, `:336`, `:352`, `:403`; M-C2 and M-C3
      for the key touch); no test file and no Z1 file edited; the PAT
      scope monotonicity property test re-run,
      M-C9), `internal/live/bridge.go:153` (RULED design 3.3:
      `context.WithTimeout(context.WithoutCancel(ctx), 2s)`, the
      existing comment kept, no directive). Then:
      `internal/tui/exec.go:114`, `:119`, `:158` (the opener, detached)
      and `:177` (the editor, threaded; M-C6: a cancelled context ends
      the editor the TUI started), `internal/offline/offline.go:213`
      (the heartbeat's lifetime, read) and `:383` (the listener),
      `internal/ops/oneshot.go:152` (the release closure, RULED design
      3.2: `context.WithTimeout(context.WithoutCancel(ctx), 5s)`, the
      existing comment kept, no directive), `internal/plugin/host.go:453`
      (the supervisor's lifetime, RULED design 3.2: no thread; the
      scoped `//nolint:contextcheck // the supervisor's lifetime is the host's, ended by Stop's stopCh; Start's ctx bounds only the settle wait (fix-lint-context, R-LC-4)`,
      of `process.go:120`'s family), `cmd/gendocs-cli/main.go:142` and
      `internal/plugin/testplugin/main.go:390` (`CommandContext` with
      the main context), `cmd/testorama-srv/serve.go:148` (the
      listener), `internal/plugin/process.go:120` (the lifecycle's
      scoped suppression, the group kill named). ORACLE: M-C1 (Z7 by
      file; the eleven keys read zero on the copy); M-C2, M-C3 for the
      session detach; M-C6; M-C7; M-C8; M-C9 (`just testf '.' ./<package>`
      per touched package; the auth suites and the property test
      named); the evidence diff per key. REVIEW: OPUS on the product
      files (`sessions.go`, `middleware.go`, `bridge.go` among the six
      named), sonnet on the added tests; the reviewer re-plants the
      detach's mutant and the shutdown's.

- [ ] 5. THE MASTER LOWERS THE COMMITTED FILE at each landing (the
      master alone). The wave's code lands by strict pathspec; on the
      committed tree the master runs `bash scripts/lint-baseline.sh
      write` (which refuses any rise or new key), reads the file's diff
      against the lane's evidence (the same keys lowered or dropped,
      the same numbers, plus nothing; a gosec key lowered by a
      cross-class line quoted with its class named: none is expected,
      the two G118 sites stay L5's), and
      lands the file as its own commit; then the committed-tree
      battery, its lint leg green with the lowered file. ORACLE: the
      battery's log shows `lint-baseline: green` with the lowered
      total; `git log` shows the code commit and the file commit
      consecutive; the file's diff is lowered counts and dropped keys
      only; the vocabulary gate; no em-dash on an added line (a grep
      over the diff, zero).

- [ ] 6. THE HELD FILES (the residue): the files a wave could not take
      because another lane held them (`internal/triage/retriage.go`'s
      four findings if `add-retriage-hold-point`'s lane held it; a
      cross-zone file of R-LC-8 if its package's lane was open OR if a
      lint lane of any class held the file's zone, the zone named in
      the note). The
      master schedules this task when each holder has landed; a file
      never held was paid in its wave and this task records it. ORACLE:
      M-C1 for the files; M-C9; the evidence diff; the master's
      lowering as in task 5. REVIEW: OPUS on the product files (the
      retriage reading of design 3.2 among them).

- [ ] 7. THE ARCHIVE (the master's, after task 6's landing and its
      battery). The change cannot archive while a key of this class
      (`contextcheck`, `noctx`) remains in `scripts/lint-baseline.txt`,
      or while a finding of the class is BLOCKED and unrouted; it
      cannot archive before `fix-lint-resources` has archived (the
      delta stands on L3's letter: archived first, the main spec would
      get L3's close form early; archived after L4, L3 would silently
      revert the context clause); at the archive, diff the delta's
      block against the main block: only the R-L3 hunk and the two
      scenarios differ. ORACLE:
      `grep -E ' (contextcheck|noctx) [0-9]+$' scripts/lint-baseline.txt`
      prints nothing; the file's header still names the four owner
      changes; `fix-lint-resources` is under
      `openspec/changes/archive/`; the diff of the delta's block (in
      `openspec/changes/fix-lint-context/specs/security/spec.md`)
      against the main block (`openspec/specs/security/spec.md`) shows
      only the R-L3 hunk and the two scenarios;
      `npx --no-install openspec validate fix-lint-context
      --strict` passes; the archive commit carries the change under
      `openspec/changes/archive/` with the tasks' DONE notes whole.
