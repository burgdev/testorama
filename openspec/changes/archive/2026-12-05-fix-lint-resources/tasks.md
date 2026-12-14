# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
BEFORE implementation; a fresh-context code review follows each wave's
implementation (sonnet, BY MUTATION: the advice's tier and method for
L3, because errcheck and errorlint change error paths and each changed
path carries a test or a stated reason); fix-first verdicts get a fix
round; UX work gets no UI review here (no UI file is touched).
Implementers never commit; the master lands by strict pathspec and
re-checks the committed tree. Commands go through `just`. Every task
names its ZONE (design 4) and its ORACLE (design 7). A BEFORE red is
recorded, never asserted: its log lands under `$TMPDIR` with this
change's prefix (`flr-`), never a bare `/tmp` name. THE LANE'S ROUTE
(design 6): the committed `scripts/lint-baseline.txt` is copied to
`$TMPDIR/fix-lint-resources-baseline.txt` at the lane's start, the copy
is lowered with `LINT_BASELINE=$TMPDIR/fix-lint-resources-baseline.txt
bash scripts/lint-baseline.sh write` on the lane's tree, the lane's lint
leg is read with the same `LINT_BASELINE`, and the copy's diff is the
task note's evidence; the lane never edits the committed file. THE
CLOSE FORM (design 3.1, R-LR-1) is law for every `Close` a lane writes,
split by resource: a rows or a statement deferred, or where a defer is
wrong discarded explicitly with the finding suppressed inline with the
loop as its reason; a body, a file or the DB deferred, discarded
explicitly with its reason, or checked with a test; never bare, and no
added line of the lane's diff a bare `Close` (M-R5's grep, recorded). THE ORDER (design 5): wave 1 Z1 with Z2, wave 2 Z3 with Z4,
wave 3 Z5 with Z6, wave 4 Z7 alone; two lanes at a time in different
zones, each in its own worktree; the classes visit a zone in the order
L2, L3, L4, L5, so each of this change's lanes starts when L2's lane
has left its zone. THE START AGAINST THE WORK IN FLIGHT: the
product-file findings of a zone may start once task 0 is approved and
L2 has left it (no open lane holds a Go product file); a test file
`add-db-template-fixture` holds is never touched while its lane is open
(nine files, 25 findings of this class: task 6); the web changes hold web
spec files, not Go files; `fix-load-class-reds` and
`fix-race-battery-shape` hold files with no finding of this class. THE
BOX (design 5): no lane starts, not even an inner loop, while a
reading of `add-db-template-fixture` (designs 8 and 10) or any
measurement holds the box (the race battery's `RACE_P` measurement
landed on 2026-11-30 at 5, its rule in the justfile, and holds the box
no longer); the master names the moment wave 1 starts in task 1's note; a lane's `just testf` and its linter run
are load without a slot and wait with its gate. A
finding a lane reads as a product fault is BLOCKED with the finding in
its task note and routed (the proposal's Open questions); no lane rules
it alone. THE LINT FORM WITH A DASH may be quoted only inside
backticks, and is better described.

- [x] 0. THE SPEC REVIEW (sonnet, the class's tier of record; the
      fallback reviewer took the brief while the Claude quota was out,
      the pipeline law's opus confirmation owed on the record once it
      returns, 23:00 Europe/Zurich; design 8 names the same tier). The
      review rules on design 3 (R-LR-1 to R-LR-6:
      the close form split by resource (3.1 (a) and (b)), the helper shape for the
      test suites' bodies, the rows.Err error path with its test or its
      stated reason, the errcheck readings per product site, the three
      errorlint conversions and the chain rule), design 4 (the zone
      rulings, R-LR-7), design 5 and 6 (the order, the route, the
      cross-class lines that lower gosec's keys), the delta in
      `security` ("Hardened static analysis": the R-L4 clause's known
      cost closed by the close form) and the owner's delegation carried
      verbatim in the proposal; its verdict is folded into design.md.
      Review tier of the code review: sonnet, per wave. ORACLE: the
      review record; `npx --no-install openspec validate
      fix-lint-resources --strict` ends `Change 'fix-lint-resources' is
      valid`.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief and recomputed every count from the
      born JSON; FIX-FIRST, five items, folded in one round: THE CLOSE FORM
      SPLIT BY RESOURCE (a discarded Close on sql.Rows or sql.Stmt leaves
      the sqlclosecheck finding: defer, or an explicit close with the
      finding suppressed inline naming the loop), the letter and its
      scenario rewritten; the 436 bare closes partitioned (106 this
      class's, 330 L5's); M-R5 reads the lane's added lines for a bare
      Close, never the key's net; the box's two measurements named; four
      counts corrected. A fresh re-review APPROVED, its one note on the
      Cleanup closure form carried by the design's own rule. THE OPUS
      REVIEW IS OWED on the record against _work/briefs/spec-review-lint-debt.md.)

      (THE SONNET REVIEW OF RECORD, 2026-11-30 09:00 (sonnet tier, after
      the quota): every count matched the JSON (the 808 class total, the
      per-zone totals and files, the 75 keys); the close form split
      correctly by resource; the baseline route sound; the delta the
      main block plus the R-L4 amendment. FIX-FIRST on six items, folded
      by the master: the letter split by resource (a nolint only where a
      finding stands, or nolintlint reports the directive unused), the
      split carried into the context and gosec deltas by the chain law;
      the false G701 claim retired (a rows.Err check clears no taint
      finding; the 2 G701, 8 G306 and 7 G301 stay L5's); the new
      scenario made two with a THEN true under the baseline (the key's
      net, the diff's grep the second oracle); the held count corrected
      to nine files and 25 findings, storage_v2_test.go live in Z7 (the
      fixture lists it NOT ROUTED); M-R5's grep taught the closure form;
      THE BOX restated, the race battery's measurement landed. A fresh
      sonnet re-review of the fold was taken (2026-11-30: both folds
      faithful, six small leftovers folded at this commit); the spec debt
      of this change is CLOSED on the sonnet tier.)
- [x] 1. WAVE 1, Z1 WITH Z2 (`internal/server`: Z1 the product files,
      Z2 the test files; design 4.1 and 4.2; two lanes, file-disjoint).
      THE START (design 5, THE BOX): this wave starts when the master's
      note on this task names the moment it starts, no reading of
      the fixture and no measurement holding the box; until then no lane
      starts, not even an inner loop. (THE MASTER'S NOTE, 2026-12-01
      21:25: WAVE 1 STARTS NOW, both zones: L2 (mechanical) and L4
      (context, out of order by the master's note in its own change)
      have LANDED on Z1 and Z2, so the zone is L3's; the box free (the
      race battery's measurement landed 2026-11-30, the fixture's
      readings not begun, no lane holding a slot; mechanical's wave 2
      waits for these two lanes); the born JSON (`flg-R4.json`,
      2026-11-29) predates THREE landings that edited this package's
      files (the env planes at 5139e546, the context class at a0a4b9c9,
      mechanical at 2638c98c): each lane reads the born JSON, then its
      OWN JSON on the current tree, and reconciles the two by file and
      line in its record; `just lint` at HEAD reads GREEN at 2339
      findings in 189 keys, the package's four mechanical keys and its
      contextcheck residue at 1 all that remain of the five classes
      there.) ZONE Z1 (13 findings, 9 product files): `routes_templates.go`
      (`:630` a `rows.Err` check with its test or reason; two rows sets
      deferred), `server.go` (two `%w`), `routes_storage.go` (two
      defers), `routes_notify.go`, `routes_plugin.go`, `routes_tracker.go`,
      `spaceicon.go`, `versioning.go`, `tus.go` (`:846` a `rows.Err`
      check). ZONE Z2 (301 findings, 49 test files): the two suites'
      request helpers first (`it_test.go` 54, `it_orgs_url_test.go`
      50: the helper shape of design 3.2 where one helper serves the
      suite, recorded per helper), then `it_oidc_test.go` 31,
      `it_query_test.go` 16, `it_metrics_test.go` 12,
      `it_chunk_cap_test.go` 9, `it_compression_test.go` 9,
      `it_tus_test.go` 9, `spec_scenarios_test.go` 8 and the forty
      others of design 4.2: bodies closed, rows deferred, `rows.Err`
      checked (the test files' checks: a test where the path is
      reachable, the reason where not), the discarded errors asserted
      in their closures or discarded with the reason, the six
      errorlint sites converted with their tests or reasons. READING
      BEFORE: the zone's findings on the born JSON (`flg-R4.json`).
      ORACLE: M-R1 (the lane's own JSON holds zero finding of the five
      linters in the zone's files; the package's five keys read zero on
      the copy once BOTH zones have landed; every sqlclosecheck
      suppression listed with its line); M-R2 for every product
      error path added (the two `rows.Err` checks of Z1 red first:
      a context cancelled after the first row returns the error);
      M-R4 if a body site is product (none in Z1: recorded); M-R5 (the
      gosec keys `internal/server gosec` LOWERED on the copy by the
      cross-class lines, never raised; the diff's grep for a bare
      `Close`, zero hits, recorded); M-R6; M-R7; M-R8 (`just testf`
      for the touched families; the server battery at the landing); the
      evidence diff quoted per key with both numbers. REVIEW: sonnet,
      by mutation over M-R2 and M-R5.
      (THE Z2 HALF, DONE 2026-12-01 22:20, in the clone
      `$HOME/.tmp-ci/lr2-clone`, commit `417387c0` on `2a5c7ea4` (the
      brief's `5f0a89b3` plus the ledger commit, which touches
      `openspec/FOLLOWUPS.md` only): 35 of the 49 test files touched,
      +302/-108, the other 14 cleared through their helpers alone; the
      Z1 half is the sibling lane's, and task 1 stays open for it. THE
      RECONCILIATION (`flg-R4.json` against the lane's own
      `$HOME/.tmp-ci/flr-z2-before.json` on the tree, the five linters
      filtered to `internal/server/*_test.go`): 301 and 301; 265
      identical at file:line; 36 MOVED in 12 files (`it_auth_test.go` 6,
      `it_tus_test.go` 9, `postgres_test.go` 4, `it_live_test.go` 4,
      `it_notify_test.go` 4, `it_detectors_test.go` 2,
      `it_schedules_test.go` 2, and one each in `it_mcp_test.go`,
      `it_plugins_test.go`, `it_remoteimport_test.go`,
      `it_remoteimport_stream_test.go`, `it_tracker_test.go`: the env
      planes `5139e546` in nine files, mechanical `2638c98c` in three,
      the context class none), NONE gone, NONE new, every per-file total
      identical: `serveEnv` closes the listener, the server and the
      database, never a body or a rows, so nothing of this class left
      with it (the master's "gone or moved" resolves as moved only).
      THE SPEC'S PREMISE, CORRECTED (a ruling for the review): bodyclose
      SKIPS every function whose signature returns `*http.Response` (its
      FuncLoop, "skip if the function is just referenced") and holds each
      CALLER to the close of the body; `e.do` and its kin already read
      AND closed at the birth (`git show
      91c6928c:internal/server/it_test.go`, line 270, `_ =
      resp.Body.Close()`), and the 232 findings stood anyway, so design
      3.2's "close in the helper once and the suite's findings leave"
      was the state at the birth. The one-edit-per-helper shape the
      design intends is bodyclose's own doc directive on the helper,
      `//bodyclose:handled` (its responseHandledByDirective reads it from
      the callee's doc comment), truthful for every helper that closes;
      the alternative, `defer resp.Body.Close()` at 232 call sites, would
      close bodies already closed and name a variable at the twenty-odd
      sites that discard the response. Probe: the directive on `e.do`
      alone took the package's bodyclose 232 to 168
      (`flr-z2-probe-bc1.json`); every directive is listed below with its
      line, and the reviewer may swap the shape for the defers. THE
      HELPERS' SHAPES, one line each (13 directives): `e.do`
      (`it_test.go:274`) read-and-close since the birth, the directive;
      `e.postMultipart` (`:169`) and `e.postZip` (`:1575`) return
      `e.do`'s response, the directive; `finish`, a closure that cannot
      carry a directive (the linter reads `*ast.FuncDecl` docs only),
      became the method `e.finishTestRun` (`:1590`, its three call sites
      renamed, "finlab" now a parameter), the directive; `e.urlReq`
      (`it_orgs_url_test.go:69`) and `e.urlReqHdr` (`:750`) read-and-close
      since the birth, the directive; `get`, a closure over `urlReq`,
      became the method `e.urlGet` (`:100`, nine call sites renamed),
      the directive; `shell` at `:566` kept (its six call sites discard
      both results: the closure returns nothing now, its body comment
      names urlReq as the closer); `oidcCallback` (`it_oidc_test.go:262`)
      drained and closed with a bare `Close`, now through `drainBody`,
      the directive; `e.get` (`it_ui_test.go:117`) documented "(closed)"
      and closed NOTHING, the one real leak of the class: read-and-close
      added, the directive; `gzGET` (`it_compression_test.go:33`) and
      `identityGET` (`:56`) read-and-close since the birth, the
      directive; `secLogin` (`it_security_sessions_test.go:35`) and
      `getRaw` (`it_security_headers_test.go:43`) leave the body open for
      the caller to read and close it at the test's cleanup, the
      directive saying so. THE FIVE DIRECT `client.Do` SITES (THE FIX
      of 3.2): `penSubscribe` (`it_auth_pen_test.go`), `openSSE`
      (`it_live_test.go`) and `openVisSSE` (`it_visibility_test.go`) are
      SSE streams a goroutine reads: a defer at the helper's return would
      end the stream, and a response CAPTURED by that goroutine is
      invisible to the linter whatever closes it (probes A, B and I of
      `flr-z2-probe-bc2.json` and `flr-z2-probe-bc3.json`); each
      goroutine now takes the body as an argument and each helper closes
      at `t.Cleanup` in the `_ =` form with its reason (the linter's
      shapes C, G, H), the close running before the env's `ts.Close()` by
      the cleanups' LIFO order (the it_test.go SSE harness finding the
      ledger routed is NOT touched); `it_security_deny_audit_test.go:220`
      (`readAll` does not close) takes `defer resp.Body.Close()` after the
      error check, a real close; `it_tus_test.go:384` (the response the
      transport is expected never to deliver) closes it on the path that
      fails the test. THE sqlclosecheck SITES: `it_metrics_test.go` and
      `it_reports_test.go` single queries, `defer rows.Close()` after the
      error check; `it_schedules_test.go` the combined check split so the
      defer follows the error check; TWO SUPPRESSIONS, inline with the
      loop as the reason (R-LR-1 (a)): `it_query_test.go:1450` (the
      cases loop) and `it_snapshot_security_test.go:63` (the five-query
      loop; its final close at `:79` carries no finding, so no directive
      there: nolintlint would name it unused, the probe said so). THE
      rowserrcheck SITES, 29 checks (`rows.Err()`, 28, and `qr.Err()` in
      `it_schedules_test.go`), each after its loop or single read, the
      stated reason of design 3.4 for every one: a plain SELECT over the
      test's own local SQLite handle (`e.dbh.Read`), whose mid-iteration
      failure no test can produce without breaking the handle the
      assertion reads; the check is defensive and the linter is right
      that the error was lost: `it_case_layer_pentest_test.go` :41,
      `it_case_layer_test.go` :97 and :544, `it_defectauto_test.go` :244,
      `it_detectors_test.go` :342 and :366, `it_metrics_test.go` :417,
      `it_notify_isolation_test.go` :140 (t.Fatal) and :169 (the quiet
      poll returns 0), `it_notify_test.go` :560 (inside waitFor), :577,
      :594, :663, `it_plugins_test.go` :287, `it_query_test.go` :1436,
      `it_remoteimport_failure_test.go` :184,
      `it_remoteimport_maxfiles_test.go` :114, `it_remoteimport_test.go`
      :841, `it_reports_test.go` :336, `it_requirements_test.go` :242,
      `it_schedules_test.go` :347, `it_serverless_test.go` :102,
      `it_snapshot_security_test.go` :51, `it_tracker_test.go` :491,
      `it_tus_test.go` :829 and :957, `it_visibility_test.go` :1123,
      :1141 and :1158 (the lines are the own BEFORE reading's, the
      reconciled ones). THE errcheck SITES (29): the 15 drain-then-close
      pairs (`io.Copy(io.Discard, body)` then a bare `Body.Close()`: 14
      in `it_oidc_test.go`, one in `it_mcp_test.go`) through one helper,
      `drainBody` (`it_oidc_test.go:251`: the copy discarded with its
      reason, the close discarded with its "read to its end");
      `it_auth_test.go` six (`os.MkdirAll`, `os.WriteFile`) through
      `writeTestConfig` (both errors fail the test); `it_tus_test.go` six
      part writes through `writePart` (the error fails the test: a failed
      part hands the server a broken fixture); `tus_internal_test.go` two
      (`os.WriteFile`, `os.Chtimes`) asserted in the closure. THE
      errorlint SITES (6): the five plugin-build vars
      (`it_cifeedback_test.go:54`, `it_defectauto_test.go:48`,
      `it_notify_test.go:54`, `it_plugins_test.go:59` and :84) `%v` to
      `%w`, the STATED REASON of M-R3 for each: the grep of the var's
      uses over the repo names two only, its assignment and
      `if x != nil { t.Fatal(x) }`, no caller on the chain compares
      against a sentinel (the message is byte-identical and
      `errors.Unwrap` now reaches the exec error);
      `it_remoteimport_stream_test.go:218` `rerr != sql.ErrNoRows` to
      `!errors.Is(rerr, sql.ErrNoRows)`, the stated reason: `rows.Err()`
      returns the driver's error unwrapped (and never `ErrNoRows`), so
      the wrapping-aware form matches the same value. THE KEYS, before
      and after (the copy `flr-z2-baseline.txt` against the committed
      file, `write` refused nothing): `internal/server bodyclose` 232 to
      dropped, `errcheck` 29 to dropped, `errorlint` 14 to 8, `rowserrcheck`
      31 to 2, `sqlclosecheck` 8 to 3 (the remainders are Z1's thirteen
      product sites), `gosec` 229 to 180 by the cross-class lines (G104
      108 to 60: the bare `Close`, `io.Copy`, `os.WriteFile` and
      `rj.Write` lines this class's edits rewrote; G301 25 to 24: the two
      `os.MkdirAll(dir, 0o755)` sites became one inside `writeTestConfig`;
      every other rule flat), `contextcheck` 1 unchanged; no other
      package's key moved; the header `# Regenerated 2026-12-01 at
      2a5c7ea4: 1989 findings in 187 keys.` replaces the committed
      `at 8cfccfd2: 2339 ... 189` line (the lane's own count, below the
      born 2487). THE GATES, each with its log under `$HOME/.tmp-ci/`:
      M-R1: the lane's JSON (`flr-z2-probe-all5.json`, the five linters
      and nolintlint on the package) holds ZERO in every test file, the
      package's thirteen remaining findings all in Z1's files
      (`routes_notify.go:249`, `routes_plugin.go:1069`,
      `routes_storage.go:552` and :570, `routes_templates.go:307`,
      :630, :639, `routes_tracker.go:109`, `server.go:842` and :938,
      `spaceicon.go:110`, `tus.go:846`, `versioning.go:176`); the
      package's five keys read 8/2/3 on the copy and zero only once Z1
      lands. M-R5: `write` exit 0 (`flr-z2-write.out`: "written ...
      1989 findings in 187 keys"), the gosec key LOWERED as above, the
      diff's grep over 302 added lines: form one 0, form two 0 (every
      added `Close` a defer, a `_ =` or a `t.Cleanup(func() { _ = ... })`,
      `flr-z2-added.txt`). M-R6: `git status` shows
      `scripts/lint-baseline.txt` untouched; the gate's verdict names
      the copy. M-R7: a scratch void directive in `it_verdict_test.go`
      fails `check` before the linter runs (`flr-z2-m7-guard.out`:
      "void //nolint directive ... nothing linted", exit 1; the scratch
      removed); `write` under FAIL_ON_WARNINGS=1 exited 0, so every
      directive the lane wrote parses. The gate:
      `LINT_BASELINE=$HOME/.tmp-ci/flr-z2-baseline.txt just lint` GREEN,
      "1989 findings in 187 keys, none above the baseline", on the
      working tree (`flr-z2-justlint.out`) and on the committed tree
      (`flr-z2-justlint-committed.out`). The vocabulary gate
      (`scripts/check-vocabulary.sh`): OK; the L-word on the added lines:
      zero; em-dash on the added lines: zero; gofmt clean. M-R8 (one
      `just testf` per touched file with the file's Test funcs as the
      focus, the driver `flr-z2-testf-driver.sh`, one log per file under
      `flr-z2-testf/`, the summary `flr-z2-testf/summary.txt`): 35
      families, 34 GREEN: `it_auth_pen_test` 95s, `it_auth_test` 164s,
      `it_case_layer_pentest_test` 17s, `it_case_layer_test` 15s,
      `it_cifeedback_test` 30s, `it_compression_test` 15s,
      `it_defectauto_test` 36s, `it_detectors_test` 84s, `it_live_test`
      29s, `it_mcp_test` 108s, `it_metrics_test` 13s,
      `it_notify_isolation_test` 36s, `it_notify_test` 28s,
      `it_oidc_test` 150s, `it_orgs_url_test` 201s, `it_plugins_test`
      70s, `it_remoteimport_failure_test` 25s,
      `it_remoteimport_maxfiles_test` 9s, `it_remoteimport_stream_test`
      23s, `it_remoteimport_test` 24s, `it_reports_test` 30s,
      `it_requirements_test` 14s, `it_schedules_test` 52s,
      `it_security_deny_audit_test` 34s, `it_security_headers_test` 29s,
      `it_security_sessions_test` 226s, `it_serverless_test` 12s,
      `it_snapshot_security_test` 19s, `it_test` 18s, `it_tracker_test`
      26s, `it_tus_test` 30s, `it_ui_test` 9s, `it_visibility_test`
      148s, `tus_internal_test` 3s, every one `ok` with 0 failed
      subtests; ONE RED, `it_query_test` (`it_query_test.log`):
      `TestExportJobLifecycle` at `it_query_test.go:1247`, "export B
      while A is live: want 429, got 202", RE-RUN ALONE as the brief
      asks: the single test GREEN (`it_query_test.ALONE1.log`, 6.5s),
      the whole family RED again (`it_query_test.ALONE2.log`: 21
      siblings in parallel against the test's 750ms `ExportJobTTL`
      window); the A/B on a clean checkout of HEAD `2a5c7ea4` with the
      identical command is RED with the identical line and message
      (`it_query_test.HEAD-A.log`): a BEFORE red of HEAD, the family's
      own parallelism, not this lane's (this lane's edit in the file is
      200 lines away in another test: a `rows.Err()` check and the
      suppression); the family's other 21 tests are green on both trees.
      OUTSIDE THE ZONE, named, not fixed: (1) the thirteen Z1 findings
      above (the sibling lane's); (2) ROUTED: `TestExportJobLifecycle`'s
      750ms TTL window under its family's parallelism is a BEFORE red at
      HEAD (`MaxExportJobs = 1` with `ExportJobTTL = 750 *
      time.Millisecond`: A can finish or expire before B is posted, and
      B is lawfully accepted), a test harness finding for the ledger,
      its fix being the test's timing and not a lint fix; (3) the gosec
      lines this class rewrote are counted above for L5's lanes to read
      the lowered key; (4) the it_test.go cleanup's `ts.Close()` SSE
      harness finding: untouched as the master ruled, though the three
      SSE helpers now close at `t.Cleanup` before it. THE FILES TOUCHED,
      the master's pathspec (35, all `internal/server/`):
      `it_auth_pen_test.go`, `it_auth_test.go`,
      `it_case_layer_pentest_test.go`, `it_case_layer_test.go`,
      `it_cifeedback_test.go`, `it_compression_test.go`,
      `it_defectauto_test.go`, `it_detectors_test.go`, `it_live_test.go`,
      `it_mcp_test.go`, `it_metrics_test.go`,
      `it_notify_isolation_test.go`, `it_notify_test.go`,
      `it_oidc_test.go`, `it_orgs_url_test.go`, `it_plugins_test.go`,
      `it_query_test.go`, `it_remoteimport_failure_test.go`,
      `it_remoteimport_maxfiles_test.go`, `it_remoteimport_stream_test.go`,
      `it_remoteimport_test.go`, `it_reports_test.go`,
      `it_requirements_test.go`, `it_schedules_test.go`,
      `it_security_deny_audit_test.go`, `it_security_headers_test.go`,
      `it_security_sessions_test.go`, `it_serverless_test.go`,
      `it_snapshot_security_test.go`, `it_test.go`,
      `it_tracker_test.go`, `it_tus_test.go`, `it_ui_test.go`,
      `it_visibility_test.go`, `tus_internal_test.go`, plus this note.
      STOPPED before the review. THE SPEC WAS SILENT ON two points,
      decided and recorded: the copy's name (`flr-z2-baseline.txt`, not
      the design's `fix-lint-resources-baseline.txt`, so the two lanes of
      wave one share no copy); and `drainBody` living in
      `it_oidc_test.go` (`package server_test`, its second caller
      `it_mcp_test.go` in the same package).

      (DONE 2026-12-01 21:55, THE Z1 HALF (the Z2 lane's half is its own):
      the clone `lr1-clone` on `8efeea68` over `2a5c7ea4` (the branch
      tip at the lane's start, one ledger-only commit past the note's
      `5f0a89b3`: `openspec/FOLLOWUPS.md` alone, no Go file); ten files,
      the nine product files and one NEW test file. THE RECONCILIATION:
      the born JSON holds the task's 13 findings in the nine files
      (sqlclosecheck 3, rowserrcheck 2, errorlint 8); the lane's own JSON
      on the before tree (`flr-z1-before.json`, 2339 findings in 189
      keys, byte-identical to the committed file) holds the same 13 by
      file, linter and text, 4 moved by the three landings
      (`routes_notify.go` 243 to 249, `routes_plugin.go` 944 to 1069,
      `server.go` 779 to 842 and 875 to 938), none new, none gone; the
      task's "server.go (two `%w`)" reads on BOTH JSONs as a type
      assertion (`:842`) and an `==` (`:938`), converted per design
      3.6's two rules. THE FIXES, per file: `routes_storage.go` 2 (the
      two grouped scans of `usageRowCounts`: `defer rows.Close()` at
      `:548` and `:565` right after each query's error check, the four
      bare `rows.Close()` of the function gone with them);
      `routes_templates.go` 3 (`:307` the `%w`; `previewRun`: `defer
      rows.Close()` at `:635` after the query's error check, the single
      row read in the file's own `for rows.Next()` shape so the rows
      exhausts and database/sql releases the read conn before the two
      follow-up reads, `rows.Err()` checked at `:642`); `tus.go` 1
      (`resolveLinks`: `rows.Err()` checked at `:866`, nil instead of
      the partial list); `server.go` 2 (`writeErr` `errors.As` at
      `:842`; `decodeMultipart` the finding SUPPRESSED at `:939`,
      below); `versioning.go` 1 (`writeVersionErr` `errors.As` at
      `:177`); `routes_tracker.go` 1 (`errors.As` at `:110`);
      `spaceicon.go` 1 (`errors.Is(err, io.EOF)` at `:110`);
      `routes_notify.go` 1 (`:249` `"%w: %w"`); `routes_plugin.go` 1
      (`:1069` `"manifest: %w"`). THE ROWS.ERR SITES: `tus.go:866`
      TESTED (M-R2; `TestTusResolveLinksRowsErrAborts` in the new
      `lint_resources_z1_internal_test.go`, package `server` since both
      functions are unexported: the seam a driver wrapper on the read
      pool (the query package's `querycount_test.go` pattern) whose
      rows, once the first row is delivered and processed, cancel the
      query's context and fail the next step with the context's error;
      the control reads both links through the raw pool): RED on the
      before tree 3 of 3 (`returned 1 link(s) ([{z1-link-res-1 shot}]),
      want none: the partial result must not be served`,
      `flr-z1-red-before.log`), GREEN after 3 of 3
      (`flr-z1-green-after.log`), RED under the scratch mutant that
      removes the check (`flr-z1-mutant.log`); a cancel between the
      first Next and its Scan was the first seam and read as a false
      green on the before tree (database/sql's awaitDone closes the
      rows, the Scan failure's nil), discarded for the step's error.
      `routes_templates.go:642` THE STATED REASON: `previewRun` returns
      `(*query.TestRunItem, map[string]string, bool)` and fails closed
      on every path (`nil, nil, false` for the query's error, for an
      empty id, and for the two follow-up reads it makes with the same
      ctx), so a context cancelled after the row answers `(nil, nil,
      false)` on the before tree (the follow-up read fails) exactly as
      on the after tree (`rows.Err()` fails): no test with a
      cancelled context tells the two trees apart; a non-context step
      error after the single `LIMIT 1` row would (before: serves the
      row read in full; after: fails closed), which is stricter and
      never partial; the check is written because the linter is right
      that the iteration's error is otherwise lost. THE ERRORLINT SITES:
      the two writers TESTED (M-R3's reading: a wrapped
      `*ingest.APIError` answers its own status and code where the
      assertion answered the opaque 500; `TestWriteErrUnwrapsAPIError`,
      `TestWriteVersionErrUnwrapsAPIError`, red before, green after,
      the same two logs); `spaceicon.go:110` the stated reason
      (encoding/xml's `Token` returns `io.EOF` bare at xml.go:279 and
      turns an unterminated document into `syntaxError("unexpected
      EOF")` at :286, never a wrapped EOF); `routes_tracker.go:110` the
      stated reason (the one producer, `tracker.parseDef`, returns its
      `*ingest.APIError` bare at def.go:429 and :436, no path wraps
      it); the three `%w` the stated reason (no consumer compares on
      the chain: `validateLink`'s two callers format the text at
      `routes_templates.go:271` and `:471`; `validatePluginDir`'s one
      caller writes a 400 at `routes_plugin.go:1023`; the notify router
      matches `ErrDropped` by `errors.Is` at router.go:288, unchanged,
      and compares no plugin sentinel). THE ONE SUPPRESSION, a RULING
      for the review: `server.go:939` keeps `err == io.EOF` with
      `//nolint:errorlint // R-LR-6: the wrapped io.EOF is the
      truncation, not the clean end`: mime/multipart's `nextPart`
      wraps `io.EOF` (`fmt.Errorf("multipart: NextPart: %w", err)`,
      mime/multipart/multipart.go:405 on go1.27.4) for a body cut
      before its final boundary, and that truncation is the handler's
      400 today; `errors.Is` would read it as the clean end and accept
      a truncated upload as complete. No sqlclosecheck suppression:
      the three sites are defers. THE KEYS on the copy
      (`fix-lint-resources-baseline.txt`, `write` at `8efeea68`,
      nothing refused, `flr-z1-write.log`): `internal/server errorlint
      14 to 6`, `rowserrcheck 31 to 29`, `sqlclosecheck 8 to 5`,
      `gosec 229 to 225` (the four G104 beside the sqlclosecheck
      defers, `routes_storage.go:552, :557, :570, :575` of the before
      tree, this class's cross-class lines); `bodyclose 232`,
      `errcheck 29` (Z2's) and `contextcheck 1` (L4's) unchanged; the
      header the one added line, 2339 to 2322 in 189 keys. THE GATES:
      `LINT_BASELINE=<the copy> just lint` green (`lint-baseline: green:
      2322 findings in 189 keys, none above the baseline`,
      `flr-z1-lint.log`); M-R1 the after JSON's nine files hold zero of
      the five linters and 14 findings in all, 13 gosec and 1
      contextcheck, L5's and L4's (`flr-z1-after.zone` empty,
      `flr-z1-after.zone-all`); `Report.Warnings` absent
      (`FAIL_ON_WARNINGS=1` would exit 2 on one); M-R5 the diff's added
      lines matched against both bare-`Close` forms, 0 and 0; M-R6
      `git status` on the committed file empty; M-R7 a scratch void
      directive at `spaceicon.go:110` fails the guard with `nothing
      linted`, the linter never run (`flr-z1-m7-guard.log`); M-R8
      `just testf` per family (`flr-z1-m8-{A,B,C,D}.log`): the
      multipart, usage, notify, plugin, tus and late-attachment
      families green; the fingerprint-suggestion waits red under the
      box's load (seven tests, the load average 7 to 11 with the Z2
      lane beside) and green in isolation on this tree AND on the
      before tree (`flr-z1-m8-A3.log`, `flr-z1-m8-C4.log`,
      `flr-z1-m8-C4-before.log`); `TestAPIVersionFixtureGate` RED on
      BOTH trees, the case-history golden's drift (`"defects": []` at
      `it_version_test.go:717`), a sibling change's BEFORE red, never
      this lane's (`flr-z1-m8-AB-before.log`). OUTSIDE THE ZONE, named,
      not fixed: `it_version_test.go` and the case-history response's
      `defects` field (the fixture gate's drift); the 13 gosec
      findings left in the nine files (G304, G115, G301, G104, L5's)
      and `routes_plugin.go:1292` contextcheck (L4's). THE ZONE
      QUESTION for the master: the new test file is a tenth file of the
      package, created because M-R2's tests reach two unexported
      functions and every test file of the package is Z2's; it is
      disjoint from Z2's 49 (it did not exist on the before tree, so
      no finding of the class sits on it); the pathspec must carry
      it.)

      ROUND 1 OF THE REVIEW (2026-12-01; sonnet, fresh, by mutation,
      `_work/briefs/code-review-lint-resources-z1.round1.md`: APPROVED,
      three notes, two the master's calls, both TAKEN in the fix
      round's commit on top of `723de9dd`, the clone `lr1-clone`, the
      worktree untouched). NOTE 1, THE PIN on the suppression:
      `TestDecodeMultipartTruncatedBodyIs400`
      (`lint_resources_z1_internal_test.go:270`, the part at `:257`),
      the review's scratch as it ran it: the Server with
      `cfg: &config.Config{}`, `Limits.MaxMultipartParts` 100,
      `Limits.MaxFileBytes` 1<<20 and a discard logger;
      `decodeMultipart` driven with `multipart/form-data; boundary=b`
      on the part's header and `{"x":1}`, then two cut tails,
      `\r\n--b` and `\r\n--b\r\n\r\n`, each answering `ok == false`,
      400 `bad-multipart`; a third row, the COMPLETE body
      (`\r\n--b--\r\n`), is the control (ok, 200, the one `x.json`
      with its content), so the cut is the only difference between
      the rows (the lane's decision: the review named the two cuts
      alone). THE MUTANT, `server.go:939` `== io.EOF` switched to
      `errors.Is(err, io.EOF)`: the two cut rows RED,
      `decodeMultipart answered ok=true, 200 with 1 file(s) for a body
      cut at the opening boundary, want ok=false, 400` and the same
      line for `cut after the opening boundary's blank line` (the
      truncated upload accepted as complete), the control green
      (`flr-z1r1-pin-mutant.log`); `server.go` restored by
      `git checkout -- internal/server/server.go`, `cmp`
      byte-identical against the pre-mutant copy, `git status` the
      test file alone; the pin GREEN 3 of 3 on the tree (`-count=3`,
      `flr-z1r1-pin-green.log`). NOTE 2, THE WORDING: the DONE note's
      "no test tells the two trees apart" reads "no test with a
      cancelled context tells the two trees apart; a non-context step
      error after the single `LIMIT 1` row would (before: serves the
      row read in full; after: fails closed), which is stricter and
      never partial" (above, `previewRun`'s stated reason); the
      ruling unchanged, the claim read on both trees: the before
      tree's `if rows.Next()` reads the one row and never the step
      error, the after tree's `for` and `rows.Err()` fail closed.
      NOTE 3 (`resolveLinks`' nil on a `rows.Err` logging "no result
      references this attachment" on a transient read error): a
      product observation, nothing to fix, named for the master. THE
      GATES: the Z1 file's four tests together `-count=3` green
      (`flr-z1r1-m8-z1file.log`); the multipart family
      (`Multipart|PartsCap|Decode|BodyCap|ZipBomb|ZipUpload|UploadRouteBatchCap`)
      green (`flr-z1r1-m8-multipart.log`);
      `LINT_BASELINE=fix-lint-resources-baseline-z1r1.txt just lint`
      green, `2322 findings in 189 keys, none above the baseline`
      (`flr-z1r1-lint.log`); the copy (the committed file, `write` at
      `723de9dd` on the fix round's tree, nothing refused,
      `flr-z1r1-write.log`) byte for byte the Z1 lane's copy in its
      189 keys and counts, the header's sha the one difference: THE
      KEY SET UNCHANGED (`flr-z1r1-baseline-diff.log`); M-R1 zero
      findings on the test file and none at `server.go:939`
      (`flr-z1r1-m1-zone.log`); gofmt clean (`flr-z1r1-gofmt.log`);
      `just vet` clean (`flr-z1r1-vet.log`); the vocabulary gate
      `OK: 3008 files walked` (`flr-z1r1-vocab.log`), 0 over the
      added lines, no em dash (`flr-z1r1-diff-greps.log`);
      `npx --no-install openspec validate fix-lint-resources --strict`
      valid (`flr-z1r1-openspec.log`). No Go battery, no race slot,
      no `pkill`, no `pgrep`. The logs under `$TMPDIR` (`~/.tmp-ci`).
- [x] 2. WAVE 2, Z3 WITH Z4 (design 4.3 and 4.4; two lanes). (THE
      MASTER'S NOTE, 2026-12-02 06:25: WAVE 2 STARTS NOW, both zones:
      L2's wave 2 landed at dff33d9c, so Z3 and Z4 are L3's; the box
      free (the race battery's measurement landed, the fixture's
      readings not begun, no lane holding a slot); the born JSON
      (`flg-R4.json`, 2026-11-29) predates mechanical's wave 2 on these
      zones (dff33d9c deleted unused helpers and directives in
      cmd/testorama, internal/commands, internal/query and
      internal/snapshot) and lane B's Go sub-zone: each lane reads the
      born JSON, then its OWN JSON on the current tree, and reconciles
      by file and line; `just lint` at HEAD reads GREEN at 1732
      findings in 175 keys, internal/query staticcheck 8 the held
      file's.) ZONE Z3
      (26 findings, 13 files): `internal/commands/upload.go` 8 (the
      `%w` conversions with the callers' `errors.Is` on one chain, one
      test), `upload_serverlane_test.go` 4, `internal/commands/tus.go`
      (`:359` and `:376`: M-R4, a test that the
      upload's body is closed on both paths), `verbosity_test.go` 2,
      `cmd/testorama/autodiscovery_e2e_test.go` 2, and the eight
      single-finding files (`full/groups.go:481` the unchecked
      `io.WriteString`: returned and tested). ZONE Z4 (51 findings, 21
      files): `internal/query/settings.go` 9, `service.go` 6 (six
      `rows.Err` checks: the partial-result hazard of the proposal's
      Open questions read per site), `collab.go` 5, `milestones.go` 4,
      `internal/snapshot/import.go` 3 (`:204` the deferred rollback
      discarded explicitly), the six two-finding files and the nine
      singles of design 4.4; NOT `requirements_test.go`,
      `readpaths_baseline_test.go`, `failures_census_plan_test.go`
      (held: task 6). ORACLE: M-R2 (Z4's product `rows.Err` checks red
      first; `grouping_presets.go:226` the reporter read, handled and
      tested or discarded with the reason); M-R1, M-R5, M-R6, M-R7,
      M-R8 (`just testf '.' ./internal/commands/...`, `./cmd/testorama`
      with the e2e fixture's own bound, `./internal/query`,
      `./internal/snapshot`); the evidence diff per key. REVIEW: sonnet,
      by mutation (the reviewer re-plants M-R5: a bare `Close` in a
      scratch copy, which the diff's grep names).

      (THE Z3 HALF, DONE 2026-12-02 06:40, in the clone
      `$HOME/.tmp-ci/lr3-clone`, the code at commit `af5a66ac` on
      `014a1742` (the brief's `272dfa25` plus one ledger-only commit,
      `openspec/FOLLOWUPS.md` alone), this note the commit after it:
      sixteen files, the thirteen the task names, `cmd/testorama/main.go`
      (the two callers the returned write of `full/groups.go:481`
      cascades to, a Z3 product file) and two NEW test files, +378/-41;
      the Z4 half is the sibling lane's, and task 2 stays open for it.
      THE RECONCILIATION (`flg-R4.json` against the lane's own
      `$HOME/.tmp-ci/flr-z3-before.json` on the tree, the five linters
      filtered to `cmd/testorama`, `internal/commands`,
      `internal/commands/full`; `flr-z3-born.zone` against
      `flr-z3-before.zone`): 26 and 26; 25 identical at file:line; 1
      MOVED (`internal/commands/upload_stream_test.go` 391 to 388:
      mechanical's `dff33d9c` deleted three lines above it, the file's
      only change since the born tree), NONE gone, NONE new; the lane's
      own keys byte-identical to the committed file, 1732 in 175
      (`flr-z3-before.keys.c`). THE FIXES, per file:
      `internal/commands/upload.go` 8 (the `%v` to `%w` at `:156`,
      `:175`, `:211`, `:220`, `:228`, `:234`, `:244`, `:248`, the message
      byte-identical); `internal/commands/watch.go` 1 (`:112` the
      `%w`); `internal/commands/tus.go` 2 (THE PRODUCT BODYCLOSE: `:365`
      `defer resp.Body.Close()` under `if resp != nil` right after
      `CreateUpload`, `:385` the same on `Sync`'s captured answer
      `sresp`; the convention's form, THE PREMISE below; and
      `tusLane.tr` widened from `*http.Transport` to
      `http.RoundTripper` at `:151`, the one product change the test's
      seam needed, `tusTransport()` still built lazily);
      `internal/commands/full/groups.go` 1 (`:484` the write's error
      RETURNED: `WriteGroupHelp` returns `error` at `:403`,
      `GroupHelpCmd` returns its call at `:45`, the ten `return
      GroupHelpCmd(...)` callers of the package unchanged);
      `internal/commands/usage_render.go` 1 (`:27` `_, _ =
      io.WriteString` with its reason, THE SPEC WAS SILENT ON (2));
      `cmd/testorama/main.go` 2 (`:134` `help <group>`: the returned
      error rendered and `exitCode(err, 1)`, a help page lost to a
      closed stdout is a failure, not a silent 0; `:198` the usage
      error's page: `exitCode(full.WriteGroupHelp(os.Stderr, g), 2)`, a
      page lost to a closed stderr captured by the exit path, exit 2
      either way); `internal/commands/upload_serverlane_test.go` 4
      (`:243`, `:271`, `:341`, `:368`) and `upload_stream_test.go` 1
      (`:390`): `err.(UsageError)` to `errors.As(err, &ue)`, the form
      `main.go:205` already uses on the same box;
      `cmd/testorama/errors_e2e_test.go` 1 (`:68`),
      `autodiscovery_e2e_test.go` 2 (`:397`, `:416`):
      `err.(*exec.ExitError)` to `errors.As`, the stated reason:
      `exec.Cmd.Wait` returns `&ExitError{}` bare at os/exec/exec.go:946
      (go1.27.4) and `CombinedOutput` returns `Wait`'s error
      unwrapped, nothing on the path wraps; `internal/commands/
      verbosity_test.go` 2 (`:426`, `:463`: the discarded `RoundTrip`
      answer captured, `defer resp.Body.Close()` after the error
      check); `internal/commands/full/serve_tls_test.go` 1 (`:110` to
      `:113`: the TLS1.1 client's answer captured, `defer
      resp11.Body.Close()` under a nil check before the test fails on
      the answer it must never get); `cmd/testorama/e2e_test.go` 1
      (`:499`) and `tus_e2e_test.go` 1 (`:94`): the SSE reader goroutine
      takes the body as an ARGUMENT, `go func(body io.Reader) { ... }
      (resp.Body)`, never as a capture (the Z2 lane's shape: a
      goroutine's closure is an `*ssa.Go`, bodyclose's `isClosureCalled`
      sees no Call and reports the captured response open whatever
      closes it; `e2e_test.go`'s `defer resp.Body.Close()` at `:497` and
      `tus_e2e_test.go`'s `t.Cleanup` close were already there, the
      latter kept in its `_ =` form). THE CHAIN (M-R3, one test,
      `TestUploadUsageErrorUnwrapsCause` in the new
      `internal/commands/lint_resources_z3_internal_test.go`): the eight
      `%w` and the five test assertions sit on one chain, `Upload`'s
      `UsageError` box; two of the eight carry a cause a test can reach:
      `:156` (a malformed `TESTORAMA_IMPORT_JOB_TIMEOUT`:
      `time.ParseDuration`'s error, an UNEXPORTED type, so the reach is
      read with `errors.Unwrap` twice) and `:211` (`--global-stdout` on a
      missing file: `os.Open`'s exported `*fs.PathError` through
      `globalArtifactInputs`'s own `%w`, reached with `errors.As`);
      both rows RED on the before text of `upload.go`
      (`flr-z3-red-before.log`: "the cause is unreachable ... the chain
      ends at the box" and "errors.As(err, &*fs.PathError) = false"),
      GREEN after (`flr-z3-green-after.log`), RED under the mutant that
      puts `:156` and `:211` back to `%v` (`flr-z3-mutant-B.log`); the
      caller's comparison (`errors.As(err, &ue)` on the box) holds on
      both rows and the message is byte-identical. THE OTHER SIX `%w`
      and the FIVE `errors.As`, the stated reason, no caller on the
      chain compares against a sentinel: `:175` and `watch.go:112`
      (`cli.ParseProgressMode` a fresh `fmt.Errorf` at
      internal/cli/progressbar.go:50), `:220`, `:228`, `:234`, `:244`
      (`units.ParseBytes` plain `fmt.Errorf`s at internal/units/units.go:35
      to 78, no exported sentinel), `:248` (`importRequestHeaders` a
      plain `fmt.Errorf` at `upload.go:1672` and `:1676`); the one
      consumer of `Upload`'s and `Watch`'s error, `main.go`, does
      `errors.As` on the `UsageError` box at `:205`, reachable before and
      after; the five assertions compare the box itself, the bare
      `UsageError` value at every site today, and `errors.As` matches it
      identically. THE PREMISE, CORRECTED (a ruling for the review,
      M-R4): the body at `tus.go:359` and `:376` was never open. tusgo
      v0.3.0's `tusRequest` (client.go:452 to 459) reads every response
      body to its end, closes the REAL body under its own defer, and
      swaps in an `io.NopCloser(bytes.NewReader(bodyBytes))` before
      `CreateUpload` and `Sync` hand the response back; the two findings
      were bodyclose's false positive. The test, M-R4's named seam
      (`TestTusUploadFileClosesResponseBodies`, the same new file: a
      recording `http.RoundTripper` under `DebugTransport` through
      `tusLane.tr`, a fake tus endpoint answering OPTIONS, POST (201 or a
      5xx) and HEAD-at-offset), is GREEN on the before tree on both
      paths (`flr-z3-mr4-before.log`), GREEN after
      (`flr-z3-green-after.log`), and GREEN under the mutant that removes
      both closes (`flr-z3-mutant-C.log`) while bodyclose returns the two
      findings (`flr-z3-mutant-C.bodyclose.json`): the test is the PIN
      of the fact the closes rest on, and the closes are the
      convention's form on a returned `*http.Response` (a no-op on the
      NopCloser today, one defer per attempt, bounded by the budget, the
      comment at `:361` naming the library's lines), keeping the product
      file free of a suppression; the alternative, `//nolint:bodyclose`
      with that reason at the two lines, is named for the review.
      `full/groups.go:481` RETURNED AND TESTED (M-R2):
      `TestGroupHelpCmdSurfacesWriteError` in the new
      `internal/commands/full/lint_resources_z3_internal_test.go`,
      `GroupHelpCmd` through a swapped `os.Stdout`: a pipe whose read end
      is closed (EPIPE, a pipe's write end being no fd 1 or 2) RED on the
      before tree ("GroupHelpCmd returned nil for a closed stdout",
      `flr-z3-red-before-full.log`), GREEN after
      (`flr-z3-green-after-full.log`), RED under the mutant that swallows
      the write again (`flr-z3-mutant-A.log`); the control row (an open
      pipe takes the page, nil) green throughout. THE KEYS, before and
      after (the copy `flr-z3-baseline.txt`, a copy of the committed
      file, `write` refused nothing, `flr-z3-write.out`):
      `cmd/testorama bodyclose` 2 DROPPED, `cmd/testorama errorlint` 3
      DROPPED, `internal/commands bodyclose` 4 DROPPED,
      `internal/commands errcheck` 1 DROPPED, `internal/commands
      errorlint` 14 DROPPED, `internal/commands/full bodyclose` 1
      DROPPED, `internal/commands/full errcheck` 1 DROPPED,
      `internal/commands gosec` 53 LOWERED to 52 and
      `internal/commands/full gosec` 49 LOWERED to 48 (the cross-class
      lines: the G104 beside each `io.WriteString`, `usage_render.go:24`
      and `groups.go:481`, this class's edits); `cmd/testorama gosec` 42,
      `internal/commands contextcheck` 3, `noctx` 1 and
      `internal/commands/full noctx` 9 unchanged; no other package's key
      moved (`flr-z3-baseline.diff`); the header `# Regenerated
      2026-12-02 at 014a1742: 1704 findings in 168 keys.` replaces the
      committed `at 2e5efc6b: 1732 ... 175` line. THE GATES, each with
      its log under `$HOME/.tmp-ci/`: M-R1 the lane's JSON on the final
      tree (`flr-z3-after.json`, 1704 findings, `Report.Warnings`
      absent) holds ZERO of the five linters in the zone's files
      (`flr-z3-after.zone` empty); the zone's 155 remaining findings are
      L4's and L5's (142 gosec, 10 noctx, 3 contextcheck;
      `flr-z3-after.zone-all`); no `//nolint` written by the lane (the
      grep over the added lines: zero), so no sqlclosecheck suppression
      to list. M-R5 `write` exit 0, the gosec keys LOWERED as above,
      nothing risen; the diff's grep over 378 added lines: form one 0,
      form two 0 (`flr-z3-added.txt`; every added `Close` a defer, a
      checked `if err := ...; err != nil`, a `t.Cleanup(srv.Close)` method
      value or a return). M-R6 `git status` on `scripts/lint-baseline.txt`
      empty; the gate's verdict names the copy. M-R7 a scratch void
      directive in `watch.go` fails the guard before the linter runs
      (`flr-z3-m7-guard.out`: "void //nolint directive at
      internal/commands/watch.go:1365 ... nothing linted", exit 1; the
      scratch removed, the file byte-identical). The gate:
      `LINT_BASELINE=$HOME/.tmp-ci/flr-z3-baseline.txt just lint` GREEN,
      "1704 findings in 168 keys, none above the baseline"
      (`flr-z3-justlint.out`). The vocabulary gate
      (`scripts/check-vocabulary.sh`): OK, 3009 files walked
      (`flr-z3-vocab.out`); the L-word on the added lines: zero; the
      em-dash on the added lines: zero (two header dashes of the lane's
      own and a product-title match reworded, and the `tus.go:150`
      `retries` comment's dash, a line gofmt re-emits for the one char
      wider `http.RoundTripper`, its separator reworded to a colon);
      gofmt clean; `just vet` clean (`flr-z3-vet.out`). M-R8 (`just
      testf '.' <pkg>`): `./internal/commands/...` GREEN on the first
      run (`internal/commands` 12.5s, `internal/commands/full` 79.0s, no
      failed subtest; `flr-z3-m8-commands.log`); `./cmd/testorama` GREEN
      with the e2e recipe's own 5m bound on the first run (130.4s, no
      failed subtest; `flr-z3-m8-cmd-testorama.log`); no red to re-run
      alone. THE SPEC WAS SILENT ON three points, decided and recorded:
      (1) the copy's name (`flr-z3-baseline.txt`, the Z2 lane's
      precedent, so the two lanes of wave two share no copy); (2)
      `usage_render.go:24`'s `io.WriteString` DISCARDED EXPLICITLY with
      its reason (`_, _ =`), not returned: its three callers are the
      mains' void `usage()` on the exit path (help exits 0, a usage
      error 2), and two of them, `cmd/testorama-srv/main.go:120` and
      `cmd/testo-client/main.go:114`, are Z7's, so a returned error
      would hand each of those packages a new errcheck key, a rise the
      route refuses; no caller can act on a lost page, and the master's
      ruling named `groups.go:481` alone as returned; (3) the two new
      test files as the homes of the three pins
      (`lint_resources_z3_internal_test.go` in each package, the Z1
      lane's precedent; no existing file of the zone fits the tus body
      pin or the help page pin). OUTSIDE THE ZONE, named, not fixed: (1)
      the 155 findings above (L4's contextcheck and noctx, L5's gosec:
      the G304, G301, G306, G104 and G122 of the three packages); (2)
      ROUTED, a hand-over for Z7: `RenderUsage`'s write error is
      discarded here by the zone law; if the owner wants it returned, the
      three mains' `usage()` grow a return in one edit across Z3 and Z7
      (`cmd/testorama/main.go:270`, `cmd/testorama-srv/main.go:120`,
      `cmd/testo-client/main.go:114`); (3) NOTED, not a finding of this
      class: `upload.go:175` and `watch.go:112` return a plain error, not
      a `UsageError`, for a malformed `--progress`, so the CLI exits 1
      where every other flag error exits 2; unchanged by this lane (the
      `%w` keeps the message byte-identical) and named for the owner.
      THE BRIEF's "unset the GIT_AUTHOR_* and GIT_COMMITTER_* variables
      so the lane identity lands" read against the lane's environment:
      the variables CARRY the lane identity (`tbxy-agent[bot]`, the
      author of every lane commit on the branch) and the clone's own
      config carries the user's, so the commits keep them; the clone
      has no hooks (`.git/hooks` holds samples only). THE FILES
      TOUCHED, the master's pathspec (16): `cmd/testorama/
      autodiscovery_e2e_test.go`, `cmd/testorama/e2e_test.go`,
      `cmd/testorama/errors_e2e_test.go`, `cmd/testorama/main.go`,
      `cmd/testorama/tus_e2e_test.go`, `internal/commands/full/groups.go`,
      `internal/commands/full/serve_tls_test.go`,
      `internal/commands/full/lint_resources_z3_internal_test.go` (NEW),
      `internal/commands/tus.go`, `internal/commands/upload.go`,
      `internal/commands/upload_serverlane_test.go`,
      `internal/commands/upload_stream_test.go`,
      `internal/commands/usage_render.go`, `internal/commands/verbosity_test.go`,
      `internal/commands/watch.go`,
      `internal/commands/lint_resources_z3_internal_test.go` (NEW), plus
      this note. STOPPED before the review.

      ROUND 1 OF THE REVIEW (2026-12-02; sonnet, fresh, by mutation,
      `_work/briefs/code-review-lint-resources-z3.round1.md`: FIX-FIRST on
      ONE item, every other ruling APPROVED; the one item and the one
      comment TAKEN in the fix round's commit on top of `a4bf1144`, the
      clone `lr3-clone`, the worktree untouched). ITEM 1, THE `%w` OF A
      NIL ERROR at `upload.go:234` (and `:244`, unreachable today): the
      review read the brief's "messages byte-identical" against the
      tree and found it false on a reachable path; the condition
      `berr != nil || batchBytesN <= 0` made `berr` nil whenever the
      value was not positive (`units.ParseBytes` answers 0 and nil for
      "0", `strconv.ParseUint` at internal/units/units.go:59 taking the
      integer part), so after the lane's `%w` conversion
      `testorama upload --batch-bytes 0` printed `upload: --batch-bytes:
      %!w(<nil>) (want e.g. 64mb)` (before the lane: the same shape with
      `<nil>`); no test pinned either text. THE FIX: `:233` to `:238`
      split, `if berr != nil { ... %w ... }` then `if batchBytesN <= 0
      { return UsageError{errors.New("upload: --batch-bytes: must be > 0
      (want e.g. 64mb)")} }`; `:246` to `:251` the same split for
      `--chunk-bytes`, `if cherr != nil` kept on the `%w` and `if
      chunkBytesN < 0 { return UsageError{errors.New("upload:
      --chunk-bytes: must be ≥ 0 (want e.g. 20mb, or 0 for no bound)")}
      }` added (unreachable today, `units.ParseBytes` answers no negative
      with a nil error, `--chunk-bytes -5` taking the `%w` path; the same
      hazard). The `<nil>` text is NOT kept (the ruling): a `%v` of the
      error operand would bring the errorlint finding back, and `<nil>`
      was garbage; the two range refusals are their own messages, the
      form `--batch-files` and `--chunk-files` already take at `:240`
      and `:243`. THE PIN: the third row of
      `TestUploadUsageErrorUnwrapsCause` (`:85`, the same file), `Upload`
      on a complete invocation (`--api-url http://x.test --project p1
      --testrun-ref ci#1 --results-dir <tmp> --batch-bytes 0`), asserting
      the `UsageError` box, no `%!` in its text (the shape), and the text
      exactly `upload: --batch-bytes: must be > 0 (want e.g. 64mb)` (the
      wording); RED FIRST on the before text of `upload.go`, the row
      alone (`flr-z3r1-red-before.log`: `err = "upload: --batch-bytes:
      %!w(<nil>) (want e.g. 64mb)": a %-verb formatted a nil cause
      (units.ParseBytes answers 0, nil for "0"), want the range check's
      own message`), GREEN after, 3 of 3 rows
      (`flr-z3r1-green-after-v.log`); the test's doc names the row and
      the ruling. THE RULING ON M-R4 (the review's words, RECORDED): the
      closes STAY as the convention's form and the test is the PIN of
      the fact, one comment sharpened, no `//nolint`. The premise
      VERIFIED in tusgo v0.3.0's client.go:452 to :459 (read again this
      round in the module cache): `tusRequest` keeps `defer
      response.Body.Close()` at `:452`, reads the body to its end at
      `:455` (`io.ReadAll(response.Body)`), and swaps in
      `response.Body = io.NopCloser(bytes.NewReader(bodyBytes))` at
      `:459` before `CreateUpload` and `Sync` (stream.go:252, through
      `GetUpload`'s `tusRequest` at stream.go:458) hand the response back;
      the body at `tus.go:359` and `:376` was never open. The recorder
      is NOT tautological (the review's measurement): with
      `recordedBody.Close` stopped recording, both rows fail, "3 of 3"
      and "2 of 2 response bodies left open"; with both product closes
      removed the test stays green and bodyclose returns `tus.go:359`
      and `:376`, so the test pins the contract that makes the closes a
      no-op, not the closes. WHY THE CLOSES STAY: `net/http` gives the
      caller the duty to close; the closes keep tus.go suppression-free
      (a `//nolint:bodyclose` would add a counted suppression to a
      product file for a finding true to the API); they become real the
      day tusgo stops closing or buffering; the cost is one defer per
      attempt, bounded by the retry budget and a no-op on a NopCloser.
      THE COMMENT sharpened (non-blocking, TAKEN):
      `TestTusUploadFileClosesResponseBodies`'s doc (`:191` to `:205`)
      now says it stays green if the two product closes are removed
      (tusgo closes the real body and hands back an `io.NopCloser`, the
      library's lines named): it pins the contract that makes them a
      no-op and goes red if tusgo ever stops closing; the closes are the
      convention's form on a returned `*http.Response`, keeping tus.go
      suppression-free. THE GATES, the logs under `$HOME/.tmp-ci/`:
      `just testf '.' './internal/commands/...' 20m` GREEN on the first
      run (`internal/commands` 12.9s, `internal/commands/full` 105.5s,
      no failed subtest; `flr-z3r1-m8-commands.log`);
      `LINT_BASELINE=$HOME/.tmp-ci/flr-z3r1-baseline.txt just lint`
      GREEN, "1704 findings in 168 keys, none above the baseline"
      (`flr-z3r1-justlint.out`); the copy (the committed file, `write`
      at `a4bf1144` on the fix round's tree, nothing refused,
      `flr-z3r1-write.out`) differs from the lane's copy
      `flr-z3-baseline.txt` in the header's sha alone: THE KEY SET
      UNCHANGED (`flr-z3r1-baseline-diff.log`); errorlint stays DROPPED
      for `cmd/testorama` and `internal/commands`, the two new
      `errors.New` lines (`:237`, `:250`) and the two kept `%w` lines
      (`:234`, `:247`) carry NO finding, the test file none, `upload.go`'s
      eight G304s (L5's class, `:1011` to `:2295`) unchanged; gofmt
      clean (`flr-z3r1-gofmt.log`); `just vet` clean (`flr-z3r1-vet.out`);
      the vocabulary gate `OK: 3011 files walked`
      (`flr-z3r1-vocab.out`), the L-word 0, the em dash 0 and
      `//nolint` 0 over the 36 added lines of the two Go files;
      `npx --no-install openspec validate fix-lint-resources --strict`
      valid (`flr-z3r1-openspec.out`). No Go battery, no race slot, no
      `pkill`, no `pgrep`. THE BRIEF's "unset the GIT_AUTHOR_* and
      GIT_COMMITTER_* variables so the lane identity lands" read as the
      lane read it (above): the variables CARRY the lane identity
      (`tbxy-agent[bot]`) and the clone's config the user's, so the
      commit keeps them; the clone has no hooks (samples only). THE
      FILES TOUCHED, the master's pathspec (3):
      `internal/commands/upload.go`,
      `internal/commands/lint_resources_z3_internal_test.go`, plus this
      note.

      (DONE 2026-12-02 07:00, THE Z4 HALF (the Z3 lane's half is its
      own): the clone `$HOME/.tmp-ci/lr4-clone` on `014a1742` (the
      brief's `272dfa25` plus one ledger-only commit,
      `openspec/FOLLOWUPS.md` alone, no Go file); 18 files touched, the
      14 product files and 4 test files, +106/-75, plus two NEW test
      files (`internal/query/lint_resources_z4_internal_test.go`,
      package query, because its tests reach `suggestValues`' two
      branches through `Suggest` and the two `must*` helpers directly;
      `internal/snapshot/lint_resources_z4_test.go`, package
      snapshot_test) and this note. THE RECONCILIATION (`flg-R4.json`
      against the lane's own `$HOME/.tmp-ci/flr-z4-before.json` on the
      tree, 1732 findings in 175 keys, byte-identical to the committed
      file under `LC_ALL=C`; `flr-z4-reconcile.txt`): 51 and 51; 37
      identical at file:line; 14 MOVED in 5 files (`compare.go` 1
      (604 to 605), `dashboards_test.go` 2 (1048 to 1046, 1070 to
      1068), `requirements.go` 2 (828 to 827, 895 to 894), `service.go`
      6 (788 to 761, 2042 to 2015, 2344 to 2318, 2373 to 2347, 2832 to
      2806, 3187 to 3154), `internal/snapshot/import.go` 3 (204 to 188,
      383 to 367, 420 to 404): mechanical's wave 2 dff33d9c deleting
      unused helpers above them), NONE gone, NONE new, every per-file
      total identical; the HELD six excluded (`requirements_test.go` 3,
      `readpaths_baseline_test.go` 2, `failures_census_plan_test.go` 1);
      MINE: 45 in 18 files. THE SIX rows.err CHECKS of `service.go`
      (M-R2, R-LR-4; the lines the AFTER tree's), each read for the
      partial-result hazard, none serving a partial answer a caller
      relies on (every one returned what it had collected and nil on a
      failed step; after, the read fails): `:775`
      `GetTestRunDetailForView`'s properties read TESTED
      (`TestGetTestRunDetailPropsRowsErrAborts`: a failed step after
      the first property row served the detail with 1 of 2 properties
      before, the 500 after); `:2036` `Projects` TESTED (the listing
      read so far, 1 of 2, before); `:2337` and `:2369`
      `suggestValues`' two branches TESTED (both through `Suggest`:
      `env==` the property branch, `external_ref==` the built-in
      column; 1 of 2 suggestions before); `:2834` `listFiltersSync`
      TESTED (the helper has NO error channel: its query failure logs
      and answers an empty list, and the step failure takes the same
      posture, logged with the query failure's own line and nil,
      never the 1 of 2 filters it used to answer); `:3208`
      `WriteTestRunsCSV` TESTED (the rows written so far flushed and
      answered (n, nil) before, a truncated export served as complete;
      the export cap's own `break` leaves the rows unexhausted and
      UNERRORED, so the check after the loop reads nil there, and the
      check stands before the flush). THE SEAM: a driver wrapper on the
      read pool (the Z1 lane's rows shape on `querycount_test.go`'s
      connector, `z4StepSeam` in the new test file) whose rows cancel
      the query's context and fail the step after the first row (five
      sites), or fail with a plain driver error while the context stays
      live (the detail site, where a cancelled context fails the before
      tree's follow-up reads too: the Z1 lane's `previewRun` reading).
      RED FIRST on the before tree (the 14 product files' changes
      stashed, the tests kept): all nine tests RED with their partial
      result or 404 named (`flr-z4-red-before-query.log`,
      `flr-z4-red-before-query-suggest.log`: 1 property, 1 project, 1
      suggestion in each branch, 1 filter, (1, nil), the two 404s,
      counts `vars.add:1 vars.keep:1`, 1 row of 2 and 1 of 2); GREEN
      after (`flr-z4-green-after-query.log`, 80.7 s); THE MUTANTS, two
      scratch edits at a time (`Projects`' check removed;
      `getPresetRow` swallowing the error again): exactly their two
      tests RED, `TestListFiltersRowsErrAborts` GREEN beside them
      (`flr-z4-mutant.log`); both files restored byte-identical
      (`cmp`). THE OTHER PRODUCT rows.err SITES: `dashboards.go:812`
      `GetDashboard` TESTED (`TestGetDashboardReadErrorIs500`: a failed
      first step read as "no row" and answered the 404 of a missing
      dashboard before, the 500 after; a missing dashboard stays the
      404); `settings.go:2061` `ImportProject`'s current-vars read
      TESTED (`TestImportProjectVarsRowsErrAborts`: the diff was
      computed against HALF the project's vars before, an existing var
      diffed as an add; the 500 after); `settings.go:2411` and `:2436`
      the two `must*` best-effort helpers TESTED
      (`TestMustReadsForImportAnswerEmptyOnRowsErr`: their contract is
      "an empty list on error"; a failed step answered the rows read so
      far before, nil after). THE REPORTER (`grouping_presets.go:226`,
      R-LR-5) HANDLED, not discarded: `internalQ` logs the line with
      its correlation id AND returns the 500; `getPresetRow` called it
      for the log alone and answered (nil, false), so BOTH callers
      answered the 404 of a missing preset for a FAILED read. The
      helper returns `(*GroupingPreset, bool, *ingest.APIError)` now
      (`:228`); `UpdateGroupingPreset` (`:239`) and
      `DeleteGroupingPreset` (`:310`) return the 500. TESTED
      (`TestGetPresetRowReadErrorIs500`: a cancelled context fails the
      row read: 404 before, 500 after, both callers; a missing preset
      stays 404; under the mutant the 404 is back). THE sqlclosecheck
      SITES, defers right after the error check (the rows auto-close at
      exhaustion, so the defer's only effect is on the error paths,
      which return at once): `collab.go` `:332`, `:363`, `:479`,
      `:621`, `:933` (the 13 bare `rows.Close()`/`rrows.Close()`
      statements gone with them); `milestones.go` `:1885` and `:1910`;
      `settings.go` `:868` (the org plane; two bare closes gone),
      `:1786` and `:1809` (the export's two requirement reads; six
      `_ =` closes gone), `:2052` (the import's vars read);
      `requirements.go:824` (the matrix's run read);
      `internal/snapshot/import.go` `:366` and `:400` (`importHidden`'s
      two reads over the write tx; the seven bare closes gone). THE
      SEVEN SUPPRESSIONS, inline, the loop as the reason (R-LR-1 (a)),
      the explicit close kept: `milestones.go:1947` (the per-run loop,
      on the write tx), `milestones.go:2034` (`typedPropDefs`'s
      per-project loop), `compare.go:606` (`defaultBaseRun`'s page
      loop; its stale comment "closes here via defer" corrected to the
      explicit close the code is), `failures.go:204` (the key-chunk
      loop), `requirements.go:893` (the requirement-chunk loop),
      `resolve.go:104` (the per-kind loop; its two other BARE closes at
      `:111` and `:114` became `_ =`, the form), `results_params.go:110`
      (the id-chunk loop). THE errorlint SITES: `settings.go:1674` and
      `:1694` the two `%v` to `%w` on `json.Unmarshal`'s error, the
      stated reason (the one product caller, `routes_settings.go:394`,
      writes `err.Error()` as a 400; the three tests compare the text
      or nil; no `json.SyntaxTypeError`/`UnmarshalTypeError`
      comparison anywhere in the tree: `grep`); `visibility.go:65` the
      second `%w` (`ParseFilter`'s error), the stated reason (no
      exported sentinel of `ParseFilter` exists for a caller to match:
      `ErrStandingParse` stays the first wrap and the one comparison,
      `visibility.go:139`, is unchanged; `visibility_test.go:623` still
      green); `rsql_test.go:99` and `import_security_test.go:139` and
      `:283` the type assertions to `errors.As` (the producers return
      the typed error bare: `rsql.go:48`, `import.go:219`, `:788` to
      `:799`); `snapshot/store.go:58` and `:137` the two `==` to
      `errors.Is`, TESTED (`TestPointerMatchesWrappedNotFound`,
      `TestReadVersionNamesWrappedNotFound`: a wrapped
      `storage.ErrNotFound` read as a failure before, as "no snapshot"
      and the store's own not-found error after; the bare sentinel, the
      two real producers' form at `fs.go:276` and `s3.go:199`, the
      control green on both trees; RED first
      `flr-z4-red-before-snapshot.log`, GREEN
      `flr-z4-green-after-snapshot.log`). THE errcheck SITE:
      `import.go:191` the deferred rollback discarded explicitly with
      its reason (it undoes a failed or abandoned import; after the
      commit it is only `sql.ErrTxDone`; no two-phase read: the caller
      never needs its error). THE TEST FILES: `dashboards_test.go`
      `:1063` the defer and `:1074` `rows.Err()` (t.Fatalf) on the
      EXPLAIN read; `settings_test.go` `:585` the defer and `:589`
      `rows.Err()` in the `!Next` branch, THE READ MADE REAL: the count
      was `Scan` without `Next`, which errors on go1.27.4
      (`sql.go:3425`) and leaves count at 0, a vacuous "preview wrote
      data" assertion before; green with the row really read (the spec
      was silent on it: decided and recorded). THE KEYS, before and
      after (the copy `flr-z4-baseline.txt`, the committed file's copy,
      `write` at `014a1742` on the lane's tree, nothing refused, exit
      0, `flr-z4-write.log`: "written ... 1660 findings in 171 keys";
      `flr-z4-baseline-diff.log`): `internal/query errcheck` 4 to 3
      (the held `requirements_test.go`'s three), `errorlint` 4 to
      DROPPED, `gosec` 34 to 14, `rowserrcheck` 14 to 2 (the held
      files' two), `sqlclosecheck` 22 to 1 (the held
      `readpaths_baseline_test.go`'s), `staticcheck` 8 unchanged (the
      held file's); `internal/snapshot errcheck` 1, `errorlint` 4 and
      `sqlclosecheck` 2 DROPPED, `gosec` 13 to 6; NO other package's
      key moved; 175 keys to 171, 1732 findings to 1660; the header
      `# Regenerated 2026-12-02 at 014a1742: 1660 findings in 171
      keys.` the one added line. THE GOSEC LOWERING is the cross-class
      lines only (`flr-z4-g104-left.txt`): 27 G104 on bare `Close()`
      statements this class's defers and `_ =` replaced (collab.go 13,
      resolve.go 3, settings.go 2, dashboards_test.go 2,
      snapshot/import.go 7); every other rule flat (G115 4, G304 3,
      G101 2, G703, G306, G302, G301, G122 each 1);
      `import_security_test.go`'s five G104 on bare `rows.Close()`
      MOVED (+1 the import line; the two helpers' shorter bodies), not
      left: L5's. THE GATES, logs under `$HOME/.tmp-ci/`: M-R1 the
      AFTER JSON (`flr-z4-after.json`, `Report.Warnings` absent) holds
      ZERO finding of the five linters in the 18 files; the zone's six
      remaining are the three held files' exactly
      (`failures_census_plan_test.go:148`,
      `readpaths_baseline_test.go:264` and `:298`,
      `requirements_test.go:102`, `:235`, `:236`; `flr-z4-after.zone`).
      M-R5 `write` refused nothing; the gosec keys LOWERED as above;
      the diff's greps over 106 added lines: form one 0, form two 0
      (`flr-z4-added.txt`; every added `Close` a `defer func() { _ =
      ... }()`, a `defer x.Close()`, a `_ =` or a `t.Cleanup(func() {
      _ = ... })`); the two new test files the same, 0 and 0. M-R6
      `git status` shows `scripts/lint-baseline.txt` untouched,
      byte-identical to HEAD; the gate's verdict names the copy. M-R7 a
      scratch void directive at `visibility.go:362` fails the guard
      with "nothing linted", exit 1, the linter never run
      (`flr-z4-m7-guard.log`; the scratch removed, the file restored
      byte-identical); `Report.Warnings` empty, so every directive the
      lane wrote parses; the nolintlint set identical before and after
      (5, none the lane's). The gate: `LINT_BASELINE=$HOME/.tmp-ci/flr-z4-baseline.txt
      just lint` GREEN, "1660 findings in 171 keys, none above the
      baseline" (`flr-z4-justlint.log`). The vocabulary gate
      (`scripts/check-vocabulary.sh`): OK, 3009 files walked
      (`flr-z4-vocab.log`); the L-word on the added lines 0; em-dash
      on the added lines 0 (the `getPresetRow` doc's pre-existing one
      left on its own untouched line); gofmt clean; `just build` and
      `just vet` exit 0 (`flr-z4-build.log`, `flr-z4-vet.log`). M-R8
      (`just testf '.' <pkg> 25m`, ONCE each): `./internal/snapshot`
      GREEN 207 s (`flr-z4-m8-snapshot.log`), `./internal/query` GREEN
      856.8 s (`flr-z4-m8-query.log`), 0 failed tests and 0 failed
      subtests on either, both under the 25 m ceiling. No Go battery,
      no race slot, no `pkill`, no `pgrep`. OUTSIDE THE ZONE, named,
      not fixed: (1) the three held files' six findings (task 6's);
      (2) OBSERVED, no finding of the class: `service.go:2823`
      `getFilterRow` holds `getPresetRow`'s OLD posture (a failed read
      answers (nil, false) and its callers the 404) without even the
      log line; the same fix shape would fit it, but no linter names
      it, so it is the master's call; (3) OBSERVED: the two `must*`
      helpers' documented contract ("an empty list on error", "the
      apply pass still validates") makes a failed read diff every
      source as an add in the PREVIEW; pre-existing and documented; the
      check now makes the mid-iteration path match it, never a half
      read; (4) `import_security_test.go`'s five G104 on bare
      `rows.Close()` (`:64`, `:74`, `:86`, `:499`, `:511` of the after
      tree): L5's, untouched. STOPPED before the review. THE SPEC WAS
      SILENT ON, decided and recorded: the two test files' names and
      packages (above); the step-error seam for the detail site (the
      brief's cancelled context cannot tell its two trees apart); the
      reporter HANDLED through the helper's third return rather than
      discarded (the error has meaning: a failed read is not a missing
      preset, and both callers can return it); the stale comment at
      `compare.go` corrected beside its suppression; the vacuous count
      read at `settings_test.go` made real. THE FILES TOUCHED, the
      master's pathspec (20 + this note): `internal/query/collab.go`,
      `compare.go`, `dashboards.go`, `dashboards_test.go`,
      `failures.go`, `grouping_presets.go`, `milestones.go`,
      `requirements.go`, `resolve.go`, `results_params.go`,
      `rsql_test.go`, `service.go`, `settings.go`, `settings_test.go`,
      `visibility.go`, `lint_resources_z4_internal_test.go` (NEW);
      `internal/snapshot/import.go`, `import_security_test.go`,
      `store.go`, `lint_resources_z4_test.go` (NEW).
- [x] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5

      STARTED (2026-12-02, the master): mechanical's Z5 and Z6 on the
      tree at 3064a196 (the order law kept); two lanes on GLM, visible,
      in their own clones on e3ac47da. The lanes read their class
      findings and their baseline copies on a FRESH linter cache (the
      spec fix-lint-gate-fresh-cache, R-C1 and R-C5). The reports owed
      at `_work/briefs/impl-lint-resources-z5.report.md` and
      `_work/briefs/impl-lint-resources-z6.report.md`; the sonnet
      reviews after the Claude limit lifts (19:10).
      (80 findings, 34 files): `internal/triage/detector_config.go` 7
      (errorlint: the conversions with the chain rule),
      `seed_job.go` 5, `verify.go` 5, `custom_patterns.go` 5,
      `consumer.go` 4, `fingerprint_backfill.go` 4, `mutes.go` 3,
      `case_runs.go` 3, `pattern_preview.go` 3, `subject_runs.go` 3,
      the eight two-finding files and the fourteen singles (the three
      importfmt test files' discarded errors asserted or discarded with
      the reason). ZONE Z6 (29 findings, 8 files):
      `plugins/examples/ci-feedback/config.go` 9 and
      `plugins/examples/defect-automation/config.go` 7 (the plugins'
      config errorlint: the chain rule), `examples/synthetic/audit/harness.go`
      5 (the two waits at `:196` and `:199` discarded with the reason
      or reported; three errorlint), `explain.go` 4 (three defers and
      `:117` a `rows.Err` check), and the four single-finding plugin
      mains. ORACLE: M-R2, M-R3 (the chain tests), M-R1, M-R5, M-R6,
      M-R7, M-R8 (`just testf '.' ./internal/triage`,
      `./internal/importfmt/...`, `./plugins/...`,
      `./examples/synthetic/...`); the evidence diff per key. REVIEW:
      sonnet.
      (THE Z6 HALF, DONE 2026-12-02 16:05, in the clone
      `$HOME/.tmp-ci/lr6-clone` on `2c92267d` (the brief's `398a5387`
      plus one ledger-only commit, `openspec/FOLLOWUPS.md` alone, no Go
      file), the code at commit `4b100915`, this note the commit after
      it; eleven files touched, the eight the task names plus three test
      files, +135/-50; the Z5 half is the sibling lane's, and task 3
      stays open for it. THE READING on a FRESH linter cache (a private
      `mktemp -d` per run, the fresh-cache spec's R-C1; the committed
      script on this branch sets none, so the lane's own
      `GOLANGCI_LINT_CACHE` prefix made each reading fresh): the BEFORE
      JSON `$HOME/.tmp-ci/lr6-born.json`, 1585 findings in 152 keys
      (`lr6-logs/before-lint.out`, `before.keys`), THE RECONCILIATION
      against the born `flg-R4.json` (`lr6-logs/born-flg-R4.zone` against
      `born-lr6.zone`): 29 and 29; 22 identical at file:line; 7 MOVED by
      one line (`plugins/examples/defect-automation/config.go` 163 to
      162, 169 to 168, 175 to 174, 204 to 203, 210 to 209, 216 to 215,
      222 to 221: mechanical's 3064a196 deleted the `"sort"` import at
      line 12), NONE gone, NONE new. THE COMMITTED FILE against the
      fresh BEFORE reading (`lr6-logs/before-vs-committed.diff`): two
      keys RISEN (`internal/server contextcheck` 1 to 7,
      `internal/triage contextcheck` 48 to 50: the fresh-cache spec's
      R-C2 correction, not yet on the file), eleven keys FALLEN
      (mechanical's wave 3 at 3064a196, whose message defers its
      baseline commit to the fresh-cache landing: `internal/importfmt
      ineffassign 3`, `staticcheck 5` and `unused 5` gone;
      `internal/triage gosec` 127 to 124, `ineffassign 1`, `staticcheck
      15` and `unused 5` gone, `sqlclosecheck` 39 to 38;
      `plugins/examples/defect-automation staticcheck 1` and `unused 1`
      gone; `plugins/examples/email staticcheck 1` gone), and
      `internal/ingest gosec` at 68, the recorded number (the third key
      the brief named; R-C4's variance showed once: the AFTER JSON read
      it at 105, the `write` run a minute later at or under 68, the
      gate run at 68; nothing of the zone's). THE FIXES, per file (the
      AFTER tree's lines): `examples/synthetic/audit/explain.go` 4 (THE
      THREE ROWS deferred right after their error checks, R-LR-1 (a):
      `:66` `defer planRows.Close()` in the `one` closure, its two bare
      `planRows.Close()` gone (`:70` on the Scan error path, `:75` after
      the loop), the `planRows.Err()` check kept after the loop; `:85`
      `defer exec.Close()`, the `_ = exec.Close()` gone and `execErr`
      folded into `if err := exec.Err(); err != nil { return err }`;
      `:120` `defer keyRows.Close()`, its two bare closes gone (`:125`,
      `:130`); and `:129` THE rows.err CHECK added after the key walk,
      with its STATED REASON (R-LR-4: a plain `db.db.Query` SELECT over
      the audit's local scratch sqlite handle, read-only, one
      connection; a `main` tool whose `main_test.go` holds no DB seam,
      and the query carries no context to cancel, so the step failure
      has no seam short of a wrapping driver; the hazard read: a
      half-read key list hands the since-probe a smaller IN chunk, a
      wrong measurement served silently, and nothing relies on the
      partial answer; after, the audit fails). THE ONE-CONNECTION
      READING, proven: the handle allows ONE connection
      (`SetMaxOpenConns(1)`), so a defer holding the rows across the
      next query would deadlock; it does not, because `Next` closes the
      rows at exhaustion (database/sql's own law) and the defers act on
      the error paths alone: a scratch test (not committed) ran
      `explainSuite` on a temp sqlite with the seven tables the probes
      name, all nine probes and four summary rows in 1.25 s
      (`lr6-logs/scratch-explain-oneconn.log`; the first attempt's
      miscount of the summary rows kept as `...-attempt1.log`).
      `examples/synthetic/audit/harness.go` 5 (`:121`, `:179`, `:405`
      the three `%v` to `%w`: `go build`'s `c.Run()` error, the boot
      exit, `runTimed`'s `cmd.Wait()` error; the stated reason for
      each, M-R3: the operand is an `*exec.ExitError` unwrapped and NO
      caller on the chain compares, `ExitError`, `errors.Is` and
      `errors.As` have zero sites in the package, the grep); `:196` THE
      FIRST WAIT discarded explicitly, `case err := <-h.serverDone:`
      then `_ = err` with its reason (a graceful stop answers nil,
      `serve` stopping on `signal.NotifyContext`; a crash before it is
      the probes' and serve.log's to report); `:199` THE SECOND WAIT
      HANDLED, not discarded: a blank receive is what staticcheck's
      S1005 refuses (the first AFTER reading caught my
      `_ = <-h.serverDone` as a NEW key, `examples/synthetic/audit
      staticcheck 1`, the route's refusal named it,
      `write-attempt1-S1005.out`) and a bare receive is what errcheck
      refuses, so the kill's exit is read and logged on the harness's
      own printer, `if err := <-h.serverDone; err != nil {
      fmt.Printf("  server: no stop on Interrupt within 10s; killed:
      %v\n", err) }` (`:203`); that path has no test: it needs a
      server that ignores Interrupt for ten seconds; the lane's
      decision, recorded for the review). `plugins/examples/ci-feedback/config.go`
      9 (`:236`, `:242`, `:248`, `:254`, `:260`, `:279`, `:292`, `:303`,
      `:309`: the `%v` to `%w` of `setGlobal`'s and `setProject`'s
      validator errors, the messages byte-identical: the 17 box texts
      of the two plugins printed on both trees and `cmp`'d equal,
      `lr6-logs/msg-ab-before.txt` against `msg-ab-after.txt`);
      `plugins/examples/defect-automation/config.go` 7 (`:162`, `:168`,
      `:174`, `:203`, `:209`, `:215`, `:221`: the same). THE CHAIN
      (M-R3, the chain rule: NO comparison site sits on these chains,
      every validator a fresh `fmt.Errorf` with no sentinel,
      `validSurfaceName`, `validUnstable`, `parseInt`, `parseBool`,
      `validGitHubRepo`, `validGitLabProject` at `config.go:335` to
      `:425`; the one consumer of `parseSettings`' error, `settings.err`,
      answers `health.check`'s `detail` text and the refused event's
      text; so the TEST is the wrapped-cause form):
      `TestConfigStrictnessUnwrapsCause` in `config_test.go` (nine rows,
      one per wrap site) and `TestParseSettingsUnwrapsCause` in
      defect-automation's (eight rows: the seven sites, the `:174` arm
      twice), each asserting `errors.Unwrap(err)` reaches the
      validator's message and the box keeps its text; RED on the before
      tree (the two product files stashed, the tests kept: 17 rows
      "the cause is unreachable: the chain ends at the box",
      `lr6-logs/red-before-chain.log`), GREEN after
      (`green-after-chain.log`); THE MUTANTS, one `%w` put back to `%v`
      per plugin (`:236` and `:209`): exactly their two rows red, the
      rest green (`mutant-A.log`, `mutant-B.log`); both files restored
      byte-identical (`cmp`). `plugins/examples/ci-feedback/main.go:284`,
      `defect-automation/main.go:269`, `email/main.go:165`: the three
      `%v` to `%w` on `jsonUnmarshal`'s error, the stated reason: the
      plugin's error crosses the host's stdio wire as text
      (`frame{Error: &rpcError{Message: err.Error()}}`, `main.go:127`),
      so no Go caller holds the chain; `SyntaxTypeError` and
      `UnmarshalTypeError` have zero comparison sites in the tree, the
      grep. `plugins/examples/ci-feedback/client.go:82`: THE TYPE
      ASSERTION TO `errors.As`: the hand-rolled `errorsAs` (an unwrap
      loop with a bare assertion on the chain's current node) deleted,
      `terminalErr` calling `errors.As(err, &ae)` directly with the
      `"errors"` import; equivalent on every chain the loop walked (a
      superset on `Unwrap() []error` and `As` methods, neither in the
      plugin, the grep); THE PIN `TestTerminalErrSeesWrappedAPIError`
      in `poster_test.go` (a `%w`-wrapped 404 reads terminal, a wrapped
      503 transport): GREEN on both trees (the loop already unwrapped,
      so the conversion has no red-first of its own), RED under the
      mutant that puts a bare assertion back (`mutant-C.log`: "a
      wrapped 404 must read terminal"), while the existing
      `TestPosterErrorClassification` stays GREEN under the same mutant
      (the poster hands the `*apiError` over bare: the pin is the new
      test's). THE KEYS, before to after (the copy
      `$HOME/.tmp-ci/lr6-baseline.txt`, built as `write` writes: a key
      at zero has no line; the committed header, ONE `# Regenerated
      2026-12-02 at 2c92267d: 1585 findings in 154 keys.` line, the
      zone's seven keys and no other line moved,
      `lr6-logs/baseline.diff`): `examples/synthetic/audit errcheck 2`,
      `errorlint 3`, `rowserrcheck 1` and `sqlclosecheck 3` DROPPED,
      `gosec 12` LOWERED to 8 (the four G104 on the bare
      `planRows.Close()` and `keyRows.Close()` lines this class's
      defers replaced, the cross-class lines; the eight left are L5's:
      G204 x4, G302, G304, G703 in harness.go, G306 in report.go);
      `plugins/examples/ci-feedback errorlint 11`,
      `plugins/examples/defect-automation errorlint 8`,
      `plugins/examples/email errorlint 1` DROPPED; 1618 findings to
      1585, 161 keys to 154; the three lines the brief named untouched
      at their committed values (`internal/ingest gosec 68`,
      `internal/server contextcheck 1`, `internal/triage contextcheck
      48`), mechanical's eleven fallen keys untouched as committed (not
      this lane's to lower: named above). THE REFUSAL, recorded
      (`lr6-logs/write.out`, the fresh `write` on the copy, exit 1,
      nothing written): "write: refused, 2 key(s) would rise":
      `internal/server contextcheck: counted 7, recorded 1` and
      `internal/triage contextcheck: counted 50, recorded 48`. THE
      GATES, the logs under `$HOME/.tmp-ci/lr6-logs/`: M-R1 the AFTER
      JSON (`$HOME/.tmp-ci/lr6-after.json`, 1589 findings on that
      reading, the ingest variance above, `Report.Warnings` absent, no
      typecheck issue) holds ZERO of the five linters in the zone's
      files (`after-lr6.zone` empty); the zone's 22 left are L4's six
      noctx and L5's sixteen gosec. TWO READINGS VOIDED and re-taken,
      recorded: the first AFTER and the first `write` overlapped the
      M-R7 scratch (the void line appended to `email/main.go` and
      restored within seconds; the linter's typecheck read it,
      `VOID-after-scratch-overlap.*`); the re-taken pair on the
      untouched tree is the evidence. M-R5 `write` refused the two
      out-of-zone rises alone, nothing of the zone's; the diff's greps
      over 135 added lines: form one 0, form two 0 (`added.txt`; every
      added `Close` a `defer`); no `//nolint` written (the grep 0), so
      no sqlclosecheck suppression to list. M-R6 `git status` on
      `scripts/lint-baseline.txt` empty; the gate's verdict names the
      copy. M-R7 a scratch void directive at `email/main.go:320` fails
      the guard before the linter runs (`m7-guard.out`: "void //nolint
      directive at plugins/examples/email/main.go:320 ... nothing
      linted", exit 1; the file restored byte-identical, `cmp`). THE
      GATE: `GOLANGCI_LINT_CACHE=$(mktemp -d)
      LINT_BASELINE=$HOME/.tmp-ci/lr6-baseline.txt just lint` on the
      committed tree, 1552 findings read, RED on 13 keys and NONE of
      the zone's (`justlint.out`): the two contextcheck rises above,
      and eleven "fell without the file being lowered", exactly
      mechanical's eleven (`internal/importfmt ineffassign 3`,
      `staticcheck 5`, `unused 5`; `internal/triage gosec 127`,
      `ineffassign 1`, `sqlclosecheck 39`, `staticcheck 15`, `unused
      5`; `plugins/examples/defect-automation staticcheck 1`, `unused
      1`; `plugins/examples/email staticcheck 1`); `internal/ingest
      gosec` read 68, its recorded number, green on this run. M-R8
      (`just testf '.' <pkg> 20m`, ONCE each): `./plugins/...` GREEN (8
      packages with tests; ci-feedback 3.2 s, defect-automation 1.1 s,
      email 1.0 s, txt-report 1.2 s, cucumberjson 1.9 s, junit 2.3 s,
      otr 1.7 s, xcresult 4.1 s; 0 FAIL; `m8-plugins.log`);
      `./examples/synthetic/...` GREEN (audit 1.0 s, gen 25.8 s; 0
      FAIL; `m8-examples-synthetic.log`), re-run on the committed tree
      after the `:203` re-form (audit 1.0 s, gen 27.5 s; 0 FAIL;
      `m8-examples-synthetic-committed.log`). `just build` exit 0
      (`build.log`), `just vet` exit 0 (`vet.log`), gofmt 0 files over
      the tracked and untracked Go files (`gofmt.log`); the vocabulary
      gate OK, 3031 files walked (`vocab.log`), the L-word 0, the em
      dash 0 and `//nolint` 0 over the 135 added lines;
      `npx --no-install openspec validate fix-lint-resources --strict`
      valid (`openspec.log`). No Go battery, no race slot, no `pkill`,
      no `pgrep`. THE SPEC WAS SILENT ON, decided and recorded: (1) the
      two errcheck waits took DIFFERENT forms (`:196` the design's `_
      =` with the reason; `:199` handled by a log line, because the
      two linters refuse each other's discard form on a bare receive);
      (2) the kill path's log line has no test (a server ignoring
      Interrupt for ten seconds is the fixture it needs); (3) the chain
      tests sit in the existing `config_test.go` files and the
      `terminalErr` pin in `poster_test.go` (no new file: the rows
      extend the existing strictness tables); (4) `execErr` folded
      into the direct `rows.Err` check at `:88` (the variable existed
      for the close that sat between). OUTSIDE THE ZONE, named, not
      fixed: (1) the two contextcheck keys and mechanical's eleven
      fallen keys (above: the fresh-cache landing's and 3064a196's
      deferred baseline commit); (2) `internal/ingest gosec`'s variance
      (R-C4: 68 and 105 on one unchanged tree within a minute); (3)
      the zone's 22 remaining findings, L4's and L5's. THE BRIEF's
      "unset the GIT_AUTHOR_* and GIT_COMMITTER_* variables" read as
      the Z3 and Z4 lanes read it: the variables CARRY the lane
      identity (`tbxy-agent[bot]`, the author of every commit on the
      branch) and the clone's config carries the user's, so the commits
      keep them; the clone has no hooks (samples only). THE FILES
      TOUCHED, the master's pathspec (11 + this note):
      `examples/synthetic/audit/explain.go`, `harness.go`,
      `plugins/examples/ci-feedback/client.go`, `config.go`,
      `config_test.go`, `main.go`, `poster_test.go`,
      `plugins/examples/defect-automation/config.go`,
      `config_test.go`, `main.go`, `plugins/examples/email/main.go`.
      STOPPED before the review.

      (LANDED 2026-12-02, the master, THE Z6 HALF: the code 4b100915
      applied by pathspec onto 5bf61b23; the review of record
      `_work/briefs/code-review-lint-resources-z6.round1.md` APPROVED:
      the seventeen box messages byte-identical on both trees, RED
      first and one mutant per plugin red, the one-connection worry
      unfounded by `database/sql`'s own `Rows.Next`, the kill's exit
      handled and its missing test named; the refusal on the two
      contextcheck rises reproduced, none of the red keys Z6's. THE
      BASELINE COMMIT IS DEFERRED to the fresh-cache landing. THE Z5
      HALF's review is owed.)

      (THE Z5 HALF, DONE 2026-12-02 17:10, in the clone
      `$HOME/.tmp-ci/lr5-clone` on `2c92267d` (the brief's `398a5387` plus
      one ledger-only commit, `openspec/FOLLOWUPS.md` alone, no Go file), the
      code at commit `7d82b770`, this note the commit after it: the 34 files
      the task names (23 product, 11 test), +142/-142, plus one NEW test file,
      `internal/triage/lint_resources_z5_internal_test.go` (package triage: a
      driver seam on the read pool, the Z1 and Z4 lanes' rows shape, and the
      pins); the Z6 half is the sibling lane's, and task 3 stays open for it.
      THE RECONCILIATION (`flg-R4.json` against the lane's own fresh-cache
      born reading `$HOME/.tmp-ci/lr5-born.json`, the five linters filtered to
      the two directories: `lr5-logs/flg-R4.z5-class.txt` against
      `lr5-logs/lr5-born.z5-class.txt`): 80 and 79; 78 identical at file:line
      in linter and text; 9 MOVED in 2 files (`detector_config.go` 7: 148 to
      147, 209 to 208, 256 to 255, 387 to 378, 390 to 381, 728 to 719, 732 to
      723; `verify.go` 2: 731 to 691 and 750 to 710; mechanical's wave 3
      deleted lines above them), 1 GONE (`verify.go:638`, a close inside the
      dead `scopesByDefect` mechanical deleted), NONE new; every per-file total
      identical but `verify.go`'s (5 to 4); MINE: 79 in 34 files.
      THE FRESH READINGS (the spec fix-lint-gate-fresh-cache, R-C1 and R-C5;
      the script on this tree carries no private cache yet): every reading of
      this lane is one run over `./...` on a private, empty cache
      (`GOLANGCI_LINT_CACHE=$(mktemp -d)`, 41 to 90 s each; the linter's
      global lock was contested by the sibling lane once and that reading
      retaken). The born reading (1622 findings in 152 keys) against the
      committed file (1618 in 161): the fresh-cache spec's keys read higher
      (`internal/server contextcheck` 7 over 1, `internal/triage contextcheck`
      50 over 48, `internal/ingest gosec` 105 over 68 on four of the lane's
      six readings and within 68 on two: R-C4's subject), and mechanical's
      wave 3 keys read lower, its landing `3064a196` having deferred the
      baseline commit to the fresh-cache landing (`internal/importfmt
      ineffassign` 3, `staticcheck` 5, `unused` 5; `internal/triage
      ineffassign` 1, `staticcheck` 15, `unused` 5, `gosec` 127 to 124,
      `sqlclosecheck` 39 to 38; three keys of its Z6). THE sqlclosecheck SITES
      (38: 35 product reads, one statement, two test reads). 25 DEFERS right
      after the error check (the rows auto-close at exhaustion, so the defer
      acts on the error paths alone, which return at once): `case_runs.go`
      `:131`, `:194`, `:236` (orows, crows, rrows; nine bare closes gone),
      `categories.go:957`, `consumer.go:197` (pollOnce's outbox read),
      `custom_patterns.go` `:964`, `:1037` (srows), `:1175`, `:1238` (the
      four tx reads), `defect_merge.go` `:256`, `:327`,
      `fingerprint_backfill.go:98` (prows), `mutes.go` `:277`, `:317` (two tx
      reads), `pattern_preview.go` `:100`, `:131` (srows), `:180` (crows),
      `seed_job.go` `:383` (seedScanProjects), `:921` (the marker GC's
      prows), `subject_runs.go` `:126` (walkSubjectRuns: the probe row's
      break leaves the rows un-exhausted; the defer alone released them at
      return until the review's item 1 found the reads that follow on the
      pool, and the fix round's `_ = rows.Close()` at `:168` releases them
      right after the walk: THE FIX ROUND 1 below), `:359`, `:455`
      (listSuggestionRuns: the scan cap's break leaves the rows un-exhausted
      and a read follows, so the post-loop close STAYS, `_ = rows.Close()` at
      `:475` with its reason; sqlclosecheck reports no explicit close once a
      defer stands, and the first non-deferred close of a variable only: the
      probe `lr5-logs/sqlclosecheck-probe/`), `verify.go` `:74`
      (SweepVerified), `:474` (scopeCleanStreak, the born `:479`); in the
      tests `suggestions_lifecycle_test.go` `:279`, `:315`, and the statement
      of `plugindetector_trigger_test.go:825` (deferred after the prepare: the
      tx closes its statements at Commit and Stmt.Close is idempotent,
      sql.go). THE ELEVEN SUPPRESSIONS, inline, the loop as the reason
      (R-LR-1 (a)), the explicit close kept and its two siblings `_ =`:
      `backfill.go:108` (the chunk loop), `consumer.go:393` (typedPrePass's
      id-chunk loop), `custom_backfill.go:182` (the chunk loop),
      `custom_patterns.go:623` (previewPatternPair's page loop),
      `fingerprint_aliases.go:441` (the chunk loop), `fingerprint_backfill.go`
      `:149`, `:242`, `:331` (three chunk loops), `retriage.go:410` (the
      re-triage chunk loop), `seed_job.go` `:719` (seedUnit's chunk loop),
      `:956` (the marker GC's prefix loop, its close already `_ =`). THE
      THREE PRODUCT rows.err CHECKS (M-R2, R-LR-4), each read for the
      partial-result hazard, none serving a partial answer a caller relies
      on: `seed_job.go:957`, the marker GC's marker scan, TESTED
      (`TestMarkerGCSkipsPrefixOnRowsErr`: a step failure after the first
      marker row deleted 1 of 2 orphans before, silently; after, the scan's
      own posture, its query failure's: a warn line and the prefix skipped
      whole this pass, the hourly cadence retrying; the Scan error's break
      was the same swallow and joins the same path); `verify.go:702`
      TestRunPropsIn and `:723` loadTestRunProps (behind the exported
      TestRunProps) TESTED (`TestRunPropsRowsErrAnswersEmpty`, both readers:
      a step failure after the first property row answered 1 of 2 properties
      before; the contract is "last source wins per key", so a half-walked
      map may hold a key at a superseded value; after, the empty namespace,
      the posture both take on a failed query; no error channel exists and
      none was added, `TestRunProps` being the prefill handler's, Z1's). THE
      SEAM: `z5StepSeam` in the new file, a driver wrapper on the read pool
      whose rows fail with a plain driver error after the first row, the
      context live. RED FIRST on the before tree (the 23 product files'
      changes stashed, the tests kept; `lr5-logs/lr5-mr2mr3-before.log`): both
      tests RED with their partial result named ("a failed scan deleted 1 of
      the 2 orphans", "a failed walk answered 1 propert(y/ies) read so far",
      twice); GREEN after (`lr5-mr2mr3-after.log`, 18.4 s). THE MUTANTS,
      scratch edits at a time, each file restored byte-identical (its diff's
      md5 before and after): A, the GC's failure handling replaced by a
      discard: exactly its test RED (`lr5-mutant-A.log`); B, both props
      readers answering the partial map again: exactly their test RED, both
      readers (`lr5-mutant-B.log`); C, the fourteen `%w` back to `%v`: every
      M-R3 row RED, the two M-R2 tests GREEN beside them
      (`lr5-mutant-C.log`). THE errorlint SITES (24). THE FOURTEEN `%v` to
      `%w`, the message byte-identical: `detector_config.go` `:147`, `:208`,
      `:255`, `:378`, `:381`, `:719`, `:723`; `fpolicy.go` `:196`, `:226`;
      `policy.go` `:114`, `:129`; `plugindetector.go:1725` (pluginDidNotRun:
      two `%w` now, the sentinel and the group's failure); `consumer.go`
      `:241`, `:286`. THE CHAIN (M-R3): `TestLintResourcesWrappedCauses` in
      the new file, RED on the before text of every conversion
      (`lr5-mr2mr3-before.log`: "the cause is unreachable" on every row),
      GREEN after, RED under mutant C; its rows: pluginDidNotRun reaches the
      group's failure beside its sentinel; a poison payload reaches its json
      cause under errPermanent (`processResult` on a zero Consumer; the
      chain's one comparison, `errors.Is(err, errPermanent)` at
      `consumer.go:227`, still matches); the json and type causes of
      checkInertPluginConfig, ParseFingerprintPolicy and
      ParseResolutionPolicy; the detector config's through
      ValidateDetectionPolicy (the `beta` fake's schema: checkDetectorConfig's
      refusal, then validateInstance's and validateCompiledBounded's JSON and
      schema refusals, reaching `*json.SyntaxError` and
      `*jsonschema.ValidationError`). The two conversions no test reaches,
      the stated reason: `consumer.go:241`, the hold-cursor wrap (its chain's
      one consumer is the consumer's loop, `noteErr` and `err.Error()` at
      `consumer.go:86` and `:118`; no errors.Is or errors.Unwrap on it
      anywhere in the tree, and errors.Is on a sentinel a multi-`%w` error
      carries still matches); `detector_config.go:208` (the chain's one
      comparison, `errors.Is(err, errPluginConfigValidationTimeout)` at
      `:203`, reads the verdict BEFORE this wrap, and the branch runs only
      when the verdict is not the timeout, so the wrap cannot mint a match;
      the sentinel has no other reader in the tree). THE NINE
      `sql.ErrNoRows` comparisons to errors.Is, the stated reason (the
      compared error is produced unwrapped: `(*sql.Row).Scan` answers
      `sql.ErrNoRows` bare, sql.go:498 on go1.27.4, and `scanDefect`
      (defects.go:58) and `scanOccView` (defect_views.go:142) hand Scan's
      error back unwrapped; some thirty sites of the package already read
      `errors.Is(err, sql.ErrNoRows)`): `custom_matcher.go` `:302`, `:325`,
      `defect_views.go` `:203`, `:300` (the two `!=`), `fingerprint_aliases.go:82`,
      `matcher.go` `:560`, `:612`, `mutes.go:232`, `overrides.go:287`;
      `detector_fixround_test.go:226` the type assertion to errors.As (the
      producer returns the `*ingest.APIError` bare; the form
      `custom_patterns.go:1220` already uses). THE errcheck SITES (8, all in
      tests): `internal/importfmt/parallel_test.go:313`, `retry_test.go:51`,
      `totalcap_test.go:262`, the three `w.Write` ASSERTED (`t.Errorf` inside
      the handler: a body that never arrives fails the test's own assertion,
      and the write's error names why); `jsdetector_service_test.go` `:220`,
      `:224`, `:251`, `:394`, the four wantForbidden answers DISCARDED with
      the reason (the helper fails the test itself; the value is for the
      callers that read the 403's text); `pattern_preview_test.go:725`, the
      deferred rollback discarded explicitly with its reason (the seed's
      undo; after the commit it answers `sql.ErrTxDone` only). THE SIX TEST
      rows.err CHECKS: `jsdetector_test.go:171`, `plugindetector_test.go:54`,
      `suggestions_lifecycle_test.go` `:287`, `:323`,
      `typed_fingerprints_test.go` `:59`, `:83` (t.Fatal after the loop; four
      of the six already deferred their close). THE KEYS. MINE, on the
      committed file's numbers: `internal/importfmt errcheck` 3 DROPPED and
      `gosec` 126 LOWERED to 123 (the cross-class lines: the G104 beside each
      of the three `w.Write`); `internal/triage errcheck` 5, `errorlint` 24,
      `rowserrcheck` 9 and `sqlclosecheck` 39 DROPPED, `gosec` 127 LOWERED to
      22 by this lane alone (105 G104 on bare `rows.Close()` statements,
      every G104 the package held, replaced by the defers and the `_ =`) and
      to 19 on the tree (the three of mechanical's `scopesByDefect`
      deletion beside them); `internal/triage contextcheck` 48 unchanged by
      this lane. THE COPY (`$HOME/.tmp-ci/lr5-baseline.txt`, a copy of the
      committed file): the fresh `write` on it REFUSED, as the brief
      foretold, on TWO keys, not three ("internal/server contextcheck:
      counted 7, recorded 1", "internal/triage contextcheck: counted 50,
      recorded 48"; `internal/ingest gosec` read within 68 on that run:
      `lr5-write.log`), nothing written; so the copy is BUILT as `write`
      writes a key: the tool's own key lines of the lane's tree (`write` in
      born mode on a scratch route, `lr5-born-keys.txt`, "1435 findings in
      147 keys", every line identical to the lane's own grouping of the
      after JSON), the three lines HELD at the committed values as the brief
      says (`internal/server contextcheck 1`, `internal/triage contextcheck
      48`, `internal/ingest gosec 68`), and the header `# Regenerated
      2026-12-02 at 2c92267d: 1390 findings in 147 keys.` (the copy's own
      sum) in place of the committed `at 6ec8df71: 1618 ... 161` line; the
      copy parses under the script's own parser (147 keys); its diff against
      the committed file (`lr5-baseline.diff`): the seven keys of this lane
      above, mechanical's ten deferred lowerings (named under THE FRESH
      READINGS), and the header, every line a lowered count or a dropped
      key. A second copy lowered by this lane's keys ALONE
      (`lr5-baseline.mine-only.txt`, 1430 in 156) reads, through the gate,
      the ten deferred keys red as "fell without the file being lowered"
      beside the held ones (`lr5-justlint-mine-only.out`): the attribution
      of every moving key in one run. THE GATES, logs under
      `$HOME/.tmp-ci/lr5-logs/`: M-R1 the AFTER JSON (`lr5-after.json`, 1435
      findings, `Report.Warnings` absent) holds ZERO of the five linters in
      the 34 files (`lr5-after.zone` empty); the zone's remaining findings
      are L4's and L5's (triage: 50 contextcheck and 19 gosec, G304 6, G306 5,
      G602 2, G703 2, G115, G204, G301 and G404 one each; importfmt: its 123
      gosec). M-R5 the diff's greps: form one 0, form two 0, over the 142
      added lines of the modified files and the new file's 373; the gosec
      keys LOWERED as above, nothing risen (the three held lines are the
      fresh-cache spec's, read on the tree before this lane's first edit).
      M-R6 `git status` on `scripts/lint-baseline.txt` empty, the file
      byte-identical to HEAD; the gate's verdict names the copy. M-R7 a
      scratch void directive at `verify.go:464` fails the guard before the
      linter runs (`lr5-m7-guard.log`: "void //nolint directive at
      internal/triage/verify.go:464 ... nothing linted", exit 1; the scratch
      removed, the file's diff unchanged); every directive the lane wrote
      parses (no nolintlint finding on any fresh reading). The gate:
      `GOLANGCI_LINT_CACHE=<empty> LINT_BASELINE=$HOME/.tmp-ci/lr5-baseline.txt
      just lint` RED on exactly the two held keys, "2 key(s) above the
      baseline" (`lr5-justlint.out`): the out-of-zone keys the fresh-cache
      spec corrects, never this lane's; green on every other key. `just
      build` and `just vet` exit 0 (`lr5-build.log`, `lr5-vet.log`); gofmt
      clean; the vocabulary gate OK, 3031 files walked (`lr5-vocab.log`);
      the L-word, the em-dash and the bare `Close` on the added lines: 0;
      `openspec validate fix-lint-resources --strict` valid
      (`lr5-openspec-validate.log`). M-R8 (`just testf '.' <pkg>`, the
      touched families by name first): the 171 family tests GREEN under race,
      1475.2 s (`lr5-families.log`); `./internal/importfmt/...` GREEN 121.7 s
      (`lr5-m8-importfmt.log`); `./internal/triage 45m` ONCE, GREEN 2403.3 s,
      0 failed test and 0 failed subtest (`lr5-m8-triage.log`), under its
      ceiling with the box loaded (load 10 at its start, the sibling lane
      beside). No battery, no race slot, no signal sent to any process.
      OUTSIDE THE ZONE, named, not fixed: (1) the three held keys (the
      fresh-cache spec's, R-C2; `internal/ingest gosec` reads 105 or within
      68 from run to run: R-C4's subject); (2) mechanical's ten deferred
      lowerings, on the tree at `3064a196`, its landing's own; (3) the
      zone's L4 and L5 findings above, importfmt's 123 gosec included (G306
      42, G703 21, G304 14, G301 14, G115 14, G122 5, G104 10 on
      `archive.go`, `ziprange.go` and two tests); (4) NOTED, no finding of
      the class: the two TestRunProps readers skip a row that fails to Scan
      (the before and the after text alike: the key stays absent, never
      stale); (5) NOTED: the shared worktree moved to `c0f4f346` (the
      ledger) while this lane ran; the clone is the brief's tree plus one
      ledger commit. THE SPEC WAS SILENT ON, decided and recorded: (1) the
      copy's construction after the refusal (above: the tool's lines with
      the three held, and the second copy for the attribution); (2) the
      marker GC's Scan-error break folded under the rows.Err posture (the
      same swallow, one line above the finding); (3) the test file's name
      and package (`lint_resources_z5_internal_test.go`, package triage: the
      pins reach pluginDidNotRun, checkInertPluginConfig, validateInstance
      and validateCompiledBounded, unexported); (4) the probe row's and the
      scan cap's breaks: the first released by the defer alone (read as
      nothing following on the pool: WRONG, the review's item 1, three
      reads follow before the return; the fix round gave it the scan
      cap's own explicit close, THE FIX ROUND 1 below), the second
      keeping its explicit close (a read
      follows). THE BRIEF's "unset the GIT_AUTHOR_* and GIT_COMMITTER_*
      variables" read against the lane's environment: the variables CARRY
      the lane identity (`tbxy-agent[bot]`, the author of every lane commit
      on the branch) and the clone's own config carries the user's, so the
      commits keep them (the Z3 lane's reading). THE FILES TOUCHED, the
      master's pathspec (35 + this note): `internal/importfmt/parallel_test.go`,
      `retry_test.go`, `totalcap_test.go`; `internal/triage/backfill.go`,
      `case_runs.go`, `categories.go`, `consumer.go`, `custom_backfill.go`,
      `custom_matcher.go`, `custom_patterns.go`, `defect_merge.go`,
      `defect_views.go`, `detector_config.go`, `detector_fixround_test.go`,
      `fingerprint_aliases.go`, `fingerprint_backfill.go`, `fpolicy.go`,
      `jsdetector_service_test.go`, `jsdetector_test.go`, `matcher.go`,
      `mutes.go`, `overrides.go`, `pattern_preview.go`,
      `pattern_preview_test.go`, `plugindetector.go`, `plugindetector_test.go`,
      `plugindetector_trigger_test.go`, `policy.go`, `retriage.go`,
      `seed_job.go`, `subject_runs.go`, `suggestions_lifecycle_test.go`,
      `typed_fingerprints_test.go`, `verify.go`,
      `lint_resources_z5_internal_test.go` (NEW). STOPPED before the review.

      (THE Z5 FIX ROUND 1, 2026-12-02 23:00, on the review of record
      `_work/briefs/code-review-lint-resources-z5.round1.md` (sonnet:
      FIX-FIRST on ONE item, the other 79 rulings APPROVED), in the same
      clone REBASED onto `5151ef06` (mechanical's Z5, resources' Z6 and
      mechanical's Z7 landed since `2c92267d`: the code commit applied
      CLEAN, its 35 files' diff byte-identical, none of the eleven
      commits touching `internal/triage` or `internal/importfmt`; the
      note conflicted with the Z6 half's note at this paragraph's place,
      resolved by keeping BOTH, the master's `[x]` and its LANDED
      line as landed, this paragraph after them; the two commits now
      `c4e9e2af` the code and `dcfbb8c1` the note): the fix's code at
      commit `e3136071`, this note the commit after it. ITEM 1, the
      reviewer's text verbatim: `internal/triage/subject_runs.go`
      `walkSubjectRuns`, after the first walk's `rows.Err()` check and
      before `if len(listed) == 0`, `// the probe row's break leaves the
      rows un-exhausted: released here, before the reads below` and
      `_ = rows.Close()` (`:167`, `:168`; the two lines move the file's
      later sites by two, the defers `:357` to `:359` and `:453` to
      `:455` and the scan cap's close `:473` to `:475`, the lines above
      rewritten to the fix round's tree). THE FAULT: the probe row's
      `break` (`:140`) leaves the rows un-exhausted, so the defer alone
      held the read connection until the function RETURNED, while the
      three reads that build the page (`runsProperties`,
      `classifyLatest`, `pairAttemptsGen`, all on `s.db.Read`) asked the
      pool for a second connection: eight concurrent full pages hold
      the pool of eight (`internal/db/db.go:198`) and wait for a ninth
      until their contexts expire. THE PIN,
      `TestSubjectRunsProbeRowReleasesReadConn` in the new test file
      (the reviewer's scratch shape: three runs, the suggestion opened,
      `ListSuggestionOccurrences(..., "runs", "", "", 1)`, the probe
      row read and the walk broken on it; the read pool capped at ONE
      connection by `z5OneReadConn`, which also drains the idle list to
      exactly one: `SetMaxOpenConns` touches neither the open nor the
      idle connections (sql.go), and a completed query hands its
      connection back only while the pool is within the cap and the
      idle list under it (`putConnDBLocked`), so the pin cannot turn
      vacuous on a second idle connection; the page must carry the next
      cursor, proving the probe row was read): RED on the tree before
      the fix, `lint_resources_z5_internal_test.go:424: a full page (the
      probe row's break) starved its own follow-up reads: run
      properties: context deadline exceeded`, `FAIL ... 35.930s`
      (`lr5-logs/fix1-pin-red.log`); GREEN after, `ok ... 10.304s`
      (`fix1-pin-green.log`); by name `-count=3`, `ok ... 23.327s`
      (`fix1-pin-count3.log`). THE THREE NEW TESTS with the fix, `ok
      ... 18.937s` (`fix1-three-new-tests.log`); the
      `TestSubjectSuggestionRuns*` family (the reviewer's ask), `ok
      ... 12.817s` (`fix1-runs-family.log`). THE GATES: `just build`
      and `just vet` exit 0 (`fix1-build.log`, `fix1-vet.log`); gofmt,
      0 of the 1182 tracked Go files (`fix1-gofmt.log`); the
      vocabulary gate OK, 3024 files walked, the L-word 0, the em dash
      0 and no bare `Close` over the 61 added lines (`fix1-vocab.log`,
      `fix1-added.txt`); `openspec validate fix-lint-resources
      --strict` valid (`fix1-openspec-validate.log`). THE LINT on a
      FRESH cache (`GOLANGCI_LINT_CACHE` an empty `mktemp -d`,
      `LINT_BASELINE` the round's copy `$HOME/.tmp-ci/lr5-baseline.txt`,
      built before Z6 and Z7 landed): 1295 findings in 107 keys
      (`fix1-justlint.out`), ZERO of the five linters in the zone's two
      packages (what remains is L4's 50 contextcheck and L5's 19 gosec
      in triage, importfmt's 123 gosec: the round's numbers unmoved),
      `subject_runs.go` and the test file holding no finding (the
      explicit close beside its defer raises no sqlclosecheck and no
      G104); the gate RED on 37 keys, NONE the zone's: the two held
      keys (`internal/server contextcheck` 7 over 1, `internal/triage
      contextcheck` 50 over 48: the fresh-cache spec's R-C2;
      `internal/ingest gosec` read 68, its recorded number, on this
      run, so the brief's third key did not rise) and 35 keys "fell
      without the file being lowered", Z6's eight
      (`examples/synthetic/audit` errcheck 2, errorlint 3, rowserrcheck
      1, sqlclosecheck 3 and gosec 12 to 8; `plugins/examples/
      ci-feedback errorlint` 11, `defect-automation errorlint` 8,
      `email errorlint` 1) and Z7's twenty-seven (`cmd/devtool unused`
      2, `cmd/gendocs-cli nolintlint` 1, `internal/auth` staticcheck 4
      and unused 1, `internal/cli` staticcheck 2 and unused 15,
      `internal/config/cfgfile unused` 2, `internal/config`
      staticcheck 1 and unused 1, `internal/ids` ineffassign 1 and
      staticcheck 1, `internal/ingest staticcheck` 1, `internal/live
      unused` 3, `internal/mcp staticcheck` 1, `internal/metrics
      staticcheck` 1, `internal/model staticcheck` 4,
      `internal/notify staticcheck` 2, `internal/offline staticcheck`
      1, `internal/ops` ineffassign 1 and unused 1, `internal/orgs
      staticcheck` 1, `internal/plugin staticcheck` 7 to 2,
      `internal/reports` staticcheck 4 and unused 3, `internal/tui`
      nolintlint 2, staticcheck 5 and unused 4), both landings'
      baseline commits deferred to the fresh-cache landing (their
      notes say so). THE COUNT CORRECTED: the `sql.ErrNoRows`
      comparisons to errors.Is are NINE, not eight (the diff adds nine
      `errors.Is` and removes nine comparisons, and this note's own
      list names nine sites; the review's ruling 5); the 24 stands.
      THE BRIEF's "unset the GIT_AUTHOR_* and GIT_COMMITTER_* variables"
      read as the three lanes before read it (above): kept. THE FILES
      TOUCHED, the master's pathspec (2 + this note):
      `internal/triage/subject_runs.go`,
      `internal/triage/lint_resources_z5_internal_test.go`. STOPPED
      before the re-review.

- [x] 4. WAVE 4, Z7 ALONE (design 4.7; 308 findings, 99 files; the

      STARTED (2026-12-03, the master): mechanical's Z7 on the tree
      (76ecc458); one lane on GLM, visible, in its own clone on
      2c445619. The report owed at
      `_work/briefs/impl-lint-resources-z7.report.md`.
      largest zone, one lane; it starts when L2's Z7 lane has landed).
      THE PRODUCT SITES FIRST: the twelve rollbacks (ten bare on the
      backfills' error paths discarded explicitly with the reason of
      design 3.5, the two deferred ones likewise; a two-phase rollback
      read and routed if the caller needs its error),
      `internal/plugin/process.go:160` (`killProcessGroup` handled and
      tested), `internal/offline/export.go:258` (`fmt.Sscanf` handled:
      a malformed number is an input error, tested),
      `internal/auth/oidc_rs.go` 15 and `oidc.go` 11 (the OIDC
      adapters' errorlint: the chain rule per chain, the sentinels the
      callers match named), `internal/ingest/service.go` 13,
      `internal/ops/gc.go` 10, `internal/metrics/query.go` 7,
      `internal/auth/spaces.go` 4, `internal/ops/quota.go` 4 and the
      rest of the product sqlclosecheck and rowserrcheck sites of design
      4.7; then the test files (`internal/auth/middleware_test.go` 17:
      the helper shape; `cmd/devtool/report_test.go` 11,
      `cmd/devtool/examples_test.go` 10, `internal/tui/pipe_test.go` 9,
      `cmd/testorama-srv/startup_test.go` 7, and the rest); NOT the ten
      held files (task 6). ORACLE: M-R2 for every product error path
      added or changed; M-R3 for every errorlint chain; M-R5 (the gosec
      keys of `internal/db`, `internal/auth`, `internal/ops` and the
      rest LOWERED, never raised); M-R1, M-R6, M-R7, M-R8 (`just testf
      '.' ./<package>` per touched package; the e2e packages with their
      fixture's bound); the evidence diff per key. REVIEW: sonnet, by
      mutation over M-R2, M-R3 and M-R5.
      (DONE 2026-12-03, in the clone `$HOME/.tmp-ci/lr7-clone` on `6000cfde`
      (the brief's tree; the master's STARTED note names `2c445619`, four
      commits earlier: the fresh-cache landing and the ledger), the code at
      commit `592411ff`, this note the commit after it: 289 of the 289
      findings outside the held files (the task's 308 in 99 files less the
      19 in the six files task 6 holds in Z7: `profile_harness_test` 3,
      `usage_perf_test` 3, `defects_attach_cost_test` 4, `orgs_stamp_test`
      5, `usage_rollup_test` 2, ingest `service_test` 2; the brief's "ten
      held files" reads as task 6's nine over the tree, six of them here),
      in 98 files: 90 of the task's 93 finding files (three cleared through
      their helper: `auth_pen_test` 2, `pat_test` 3,
      `scope_monotonicity_property_test` 4), plus
      `internal/plugin/process_unix.go`, `process_other.go` and
      `offline/export_test.go`, and five NEW internal test files; the
      task's box stays open for the review and task 6.
      THE RECONCILIATION (born `flg-R4.json` against the lane's own
      fresh-cache reading `$HOME/.tmp-ci/lr7-born.json`, 1132 in 109, its
      keys byte-identical to the committed file; `bash
      scripts/lint-baseline.sh check` at `6000cfde` green at the same
      numbers, `lr7-logs/born-check.out`; the five linters filtered to
      the zone: `lr7-logs/flg-R4-class-z7.tsv` against
      `born-class-z7.tsv`): 308 and 308; 300 identical at file:line; 8
      MOVED in 3 files (`internal/live/manager.go` 590 to 582;
      `internal/ops/usage.go` 204 to 222, 213 to 231, 216 to 234, 225 to
      243; `internal/ops/usage_perf_test.go` 38 to 40, 110 to 117, 112 to
      119: mechanical's Z7), none gone, none new; every per-file total
      identical. MINE: 289 in 93 files: product 126 in 37 (sqlclosecheck
      58, errorlint 43, rowserrcheck 12, errcheck 13), test 163 in 56
      (bodyclose 30, errcheck 45, errorlint 33, rowserrcheck 39,
      sqlclosecheck 16).
      THE ROLLBACKS (errcheck, 11 of the 13): the ten bare calls `_ =
      tx.Rollback() // undoes a failed statement; its error adds nothing
      to the failure logged` (`internal/db/backfill.go:160`, `:174`;
      `backfill_messages.go:149`, `:163`, `:177`, `:189`;
      `backfill_props_num.go:131`, `:144`, `:153`; `internal/ingest/
      service.go:3070`), the deferred one `internal/ops/gc.go:778` `defer
      func() { _ = tx.Rollback() }()` with the Z4 comment. Each read for
      the two-phase question: every transaction is one chunk's statements
      and one Commit, the rollback runs on a failed statement (or, in
      purgeTestRunRows, a panic or a cancelled context) and answers
      sql.ErrTxDone only after the commit; no caller needs its error;
      none routed.
      KILLPROCESSGROUP (`internal/plugin/process.go:160`), HANDLED: `if
      kerr := killProcessGroup(p.cmd.Process); kerr != nil &&
      !processGroupGone(kerr) { p.log.Warn(...) }`, `processGroupGone` per
      platform (`process_unix.go`: `errors.Is(err, syscall.ESRCH)`, the
      EMPTY group once the leader is reaped, the usual exit;
      `process_other.go`: `os.ErrProcessDone`), because the function's own
      contract says best effort and an empty group is ESRCH: a Warn on
      every plugin exit would be noise, a silent discard would hide a real
      kill failure. TESTED: `TestProcessGroupGone` and
      `TestPluginExitKillsGroupQuietly` (a plugin that exits on stop logs
      no kill failure; GREEN on both trees, RED under the mutant that logs
      every error, `lr7-logs/mutant-F.log`: "the usual exit (an empty
      group) was logged as a kill failure ... err=no such process") in
      `internal/plugin/lint_resources_z7_internal_test.go`; the reach of
      the kill into a NON-empty group is `TestHostStopKillsPluginChildren`
      (process_group_test.go, existing, green). THE FAILURE PATH (a kill
      refused, EPERM) cannot be produced without privileges: the stated
      reason.
      EXPORT.GO:258 (`fmt.Sscanf`), DISCARDED with its reason, A RULING
      for the review: the design and the brief read the site as an input
      error, but `parseI64`'s documented contract is `"" and garbage are
      0, property provenance best-effort, like the mount's own parse`
      (`internal/server/routes_reports.go:1164`, which answers 0 for any
      non-digit without Sscanf); failing the export on a non-numeric
      build.order would break that parity for a best-effort field. `_, _ =
      fmt.Sscanf(...)` with its comment; the pin
      `TestParseI64GarbageIsZero` (`export_test.go`: "" 0, " 7 " 7, "v3"
      0, "12x" 12, "-4" -4), green on both trees (the contract is
      unchanged). If the master rules the input error instead, the change
      is the signature and its one caller (`export.go:90`).
      THE PRODUCT rows.Err CHECKS (rowserrcheck, 12), each read for the
      partial-result hazard: `internal/auth/sessions.go:474`
      RevokeAllForUser, HANDLED (logged with the store's logger) and the
      revoke PROCEEDS, the second RULING: the ids trim the last-used cache
      only, the DELETE is the revocation, and the callers
      (`internal/server/routes_users.go:589`, `:1001`) read no error from
      it, so returning would leave the sessions alive on a failed read (a
      regression on a path that matters); the PIN
      `TestRevokeAllForUserProceedsOnRowsErr` (three sessions, the id
      walk failing after the first row: all three revoked, the error
      nil, the Warn line present): RED on the before tree ("the failed
      walk is not logged", `lr7-logs/auth-z7-red-before.log`), GREEN after
      (`auth-z7-green.log`), RED under the mutant that swallows the check
      (`mutant-A.log`). `internal/config/vars.go:248` EffectiveFor and
      `:514` Payload: the QUERY FAILURE'S OWN POSTURE (the project layer
      dropped whole, the render degrades to the global resolution, never a
      half-read layer over it; no descriptions in the view), TESTED
      `TestEffectiveForDropsProjectLayerOnRowsErr` and
      `TestPayloadDropsDescriptionsOnRowsErr`: RED before ("a half-read
      project layer was served over the global one: map[extra:1
      host:global.example port:4]", "a half-read description set was
      served: map[host:the host]", `config-z7-red-before.log`), GREEN
      after (`config-z7-green.log`), RED under mutant B (`mutant-B.log`).
      `internal/ops/usage.go:232`, `:247` WriteUsageSnapshots: the write
      FAILS with the walk's error, as a probe's failure does (the
      function's contract; before, a snapshot landed from a half-read
      count), TESTED `TestWriteUsageSnapshotsFailsOnRowsErr`, two rows
      (the result-row count, the attachment count): RED before ("a failed
      count walk landed as the day's count: err = <nil>",
      `ops-z7-red-before.log`), GREEN after (`ops-z7-green.log`), RED
      under mutant C (`mutant-C.log`). THE SEAM's `onlyHits`:
      `ProjectDBBytes` renders the same count text per table AFTER the
      snapshot's own count and must run untouched (the first reading's
      result-row row was a false green on the before tree through that
      second match, `ops-z7-red-before-sub0.log`; the seam now bounds its
      failure to the first matched query).
      `internal/ingest/service.go:1948` (the replaced-file loop): the
      batch FAILS and the transaction rolls back (a half-read set of
      superseded cases would leave the case layer recomputing only part of
      the deletions, silently); `:3370` refIndexFor: the Scan error's
      posture, the high water STAYS (before, a failed walk advanced it to
      the last row read, and the rows it never reached at or below that
      seq were skipped by every later probe); `:3968`
      maintainTestRunCases: the Scan error's posture, nothing maintained
      for a half-read case list and the failure logged (the nightly
      reconcile is the drift backstop; before, the subset's aggregates
      were recomputed). TESTED in `internal/ingest/
      lint_resources_z7_internal_test.go` (`TestReplacementFailsBatchOnSupersededWalkErr`,
      `TestRefIndexForKeepsHighWaterOnRowsErr`,
      `TestMaintainTestRunCasesSkipsCaseListOnRowsErr`; the write-pool seam
      `z7ArmWrite` for the two transaction reads): RED before ("a
      replacement on a failed superseded walk was committed: err = <nil>",
      "the index reaches 3 of 6 results: rows the failed walk never
      reached were skipped", "1 aggregate row(s) were maintained for a
      half-read case list, want none", `ingest-z7-red-before.log`), GREEN
      after (`ingest-z7-green.log`), RED under mutant D, all three
      (`mutant-D.log`). `internal/obs/collector.go:100`, `:138`: THE STATED
      REASON: the loop is each function's whole work and nothing follows
      it, the check takes the Scan error's own posture (return), so the
      after tree behaves as the before tree and no test tells them apart;
      written because the linter is right that the error was otherwise
      lost. THE TWO SUPPRESSIONS (rowserrcheck): `internal/ingest/
      service.go:429`, `:440`, the two chunk-loop queries whose rows the
      closure `collect` walks and checks (`rows.Err()` at `:406`, its
      error returned): the linter reads the query line and cannot see into
      the callee; `//nolint:rowserrcheck // R-LR-4: collect, the callee,
      checks rows.Err() after its walk`, on the REPORTED line (the
      call's first; a directive on its last line is unused, nolintlint
      said so on the mid reading).
      THE sqlclosecheck SITES (74: 58 product, 16 test). THE DEFERS right
      after the error check, the explicit closes gone: `internal/auth/
      sessions.go:459`, `spaces.go` `:447`, `:467`, `:638`, `:657`,
      `users.go` `:1460`, `:1479`; `blobledger/blobledger.go:361`;
      `case/reconcile.go:107`; `config/vars.go:505`; `db/milestones.go`
      `:324`, `:467`, `:550`; `ingest/repair.go` `:155`, `:383`,
      `requirements.go` `:355`, `:495`, `service.go` `:1867`, `:3955`;
      `live/finisher.go:103`, `manager.go:572`; `metrics/extract.go`
      `:557`, `:644`, `:663`, `query.go` `:877`, `:912`; `ops/gc.go`
      `:354`, `:404`, `:478`, `:915`, `usage.go` `:155`, `:222`, `:239`;
      `tracker/plane.go` `:447`, `:547`, `store.go:323`; in the tests
      `db/readpaths_index_test.go:148`, `storage_v2_test.go:180`,
      `upgrade_00059_test.go:191`, `upload_registry_index_test.go:277`,
      `ingest/analytics_test.go:361`, `growth_audit_test.go:58`,
      `owner_shape_seed_test.go:204`, `repair_test.go:45`,
      `retry_parity_test.go:261`, `live/tail_cursor_test.go:281` (the
      statement), `metrics/extract_test.go` `:187`, `:536` (the `rows`
      helper hands the rows over: the caller closes), `ops/
      ledger_owner_test.go:130`. Each read for the Z5 review's item:
      every loop the defers replaced runs to exhaustion (no `break`
      between a defer and its `rows.Err()` check; the `continue`s in
      purgeAttachments, collectActive and collectRatio go on to the next
      row), so the reads that follow run with the connection back in the
      pool; the reused `rows` variables (`spaces.go`, `users.go`,
      `plane.go`) bind their receiver at the defer. THE TWENTY-FIVE
      SUPPRESSIONS, inline, the loop as the reason (R-LR-1 (a)), the
      explicit close kept and its siblings `_ =`, every loop site closing
      on every exit before the reads below (no probe-row or scan-cap
      break among them): product 22: `db/backfill.go:118`,
      `backfill_messages.go:114`, `backfill_props_num.go:99` (the three
      chunk loops), `ingest/casedesc.go:286` (the case-chunk loop),
      `ingest/gates.go:686` (the per-metric loop), `ingest/service.go`
      `:1939` (the staged-file loop), `:2634` (the case-chunk loop),
      `:3038` (the chunk loop), `:3247` (the filename-chunk loop), `:3455`
      (the id-chunk loop), `metrics/query.go` `:569`, `:609`, `:650` (the
      id-chunk loops), `ops/usage.go:97` (the table loop), `ops/quota.go`
      `:705`, `:816`, `:884` (the page loops), `:911` (the candidate
      loop), `ops/gc.go` `:239` (the project loop), `:515`, `:587` (the
      testrun loop), `:896` (the mark-scan loop); test 3:
      `db/specimen_v2_evidence_test.go:64` (the timing loop),
      `ingest/growth_audit_test.go` `:227` (the probe loop), `:251` (the
      repetition loop).
      THE bodyclose SITES (30): the helper shape, ONE directive:
      `internal/auth/middleware_test.go:50` `//bodyclose:handled` on
      `(*client).do` (it closes at `t.Cleanup`, the Z2 secLogin and getRaw
      shape: the body stays open for the caller to read, the helper
      owning the close), clearing 26 findings in five files;
      `internal/netguard/netguard_test.go`: the four discarded responses
      through `getClosing` (the fake transports answer http.NoBody, a
      refusal answers none; the close is the helper's).
      THE errcheck TEST SITES (45): `cmd/devtool` (22): `mustWriteFile`,
      `mustMkdirAll` and `mustChdir` in `report_test.go` (a fixture that
      did not land, or a cwd that did not change, fails the test: these
      tests write `.demo` state relative to the cwd), shared with
      `examples_test.go`; `fakeDeps` gains `t` (its four callers); the
      fake's stdout-file write (`examples_test.go:40`) discarded with its
      reason (a failed write fails the test's own read of the file
      below); `json.Unmarshal` asserted (`:299`); `TestRequireRepoRoot`'s
      cwd restore asserted in `t.Cleanup`; the two stub `w.Write` asserted
      (`t.Errorf`). `cmd/testorama-srv/startup_test.go`: the six
      drain-then-close pairs through `drainBody` (the Z2 form: the copy
      discarded with its reason, the close with its "read to its end").
      `internal/config/manager_test.go:116` asserted;
      `internal/ingest/ledger_test.go` `:70`, `:86`, `:96` asserted;
      `internal/plugin/dispatch_test.go:162` the two admitted jobs'
      answers ASSERTED as the hung plugin's `*TimeoutError` (errors.As);
      `supervise_window_test.go:1094` Start's error read and discarded
      with its reason (the failed spawn's disable is the scenario's
      expected answer; the Z6 form); `internal/tui/api_v2_test.go:47` and
      `pipe_test.go` (9): the handler writes and the pipe writes asserted
      (`t.Errorf`; a pipe write that fails means the program left early).
      THE errorlint SITES (76: 43 product, 33 test). THE OIDC ADAPTERS
      (26): `internal/auth/oidc.go` `:277`, `:282`, `:294`, `:298`, `:307`,
      `:397`, `:488`, `:493`, `:516`, `:521`, `:536` and `oidc_rs.go`
      `:388`, `:392`, `:407`, `:411`, `:446`, `:461`, `:681`, `:685`,
      `:705`, `:847`, `:944`, `:1000`, `:1009`, `:1083`, `:1091`, `%v`
      to `%w`, the messages byte-identical. THE SENTINELS THE CALLERS
      MATCH: `ErrOIDCDiscovery`, `ErrOIDCExchange` and `ErrOIDCIdentity`
      lead their chains under their own `%w` and are matched by
      `errors.Is` at `internal/server/routes_oidc.go:320` and `:322`: the
      match is unchanged; the conversion makes the CAUSE reachable
      (TESTED: `TestLintResourcesWrappedCauses` in the auth internal file:
      a `*url.Error` through ErrOIDCDiscovery at `oidc.go:294`, a
      `*json.SyntaxError` through it at `:307`, a `base64.CorruptInputError`
      through the resource server's `:446`: RED before "the cause is
      unreachable: the chain ends at the box" (`auth-z7-red-before.log`),
      GREEN after, RED under mutant E, the last `%w` of each line back to
      `%v`, `mutant-E.log`); the rs file's own errors carry no sentinel a
      caller matches (its one comparison, `errors.Is(err, ErrNotFound)` at
      `:268`, is wrapping-aware already). THE PLUGIN (8):
      `dispatch.go:212`, `events.go:149` (`ErrDropped` leads under `%w`,
      matched by `errors.Is` at `internal/notify/router.go:288` and
      `internal/server/routes_notify.go:248`, unchanged; the cause is the
      admit error), `host.go:670` (the death error, recorded as text),
      `process.go` `:330`, `:399` (the death error under notSent), `:467`
      (notSent's `why`), `:515` (deadErr's stop cause), `scratch.go:55`
      (`ErrScratchInvalid` leads): the sentinels `ErrNotSent`,
      `ErrStopped`, `ErrPluginDead`, `ErrCircuitOpen` and
      `ErrDetectorUnavailable` are matched by `errors.Is` and `errors.As`
      at `internal/plugin/hooks.go:344` and `internal/triage/
      plugindetector.go:1221`, `:1304` (`*TimeoutError` by As), all
      wrapping-aware and unchanged; the causes (`*exec.ExitError`, the
      stop causes `errors.New("host stop")` and kin with no reader, the
      stdin write errors) are matched nowhere in the tree: the STATED
      REASON. THE OTHERS: `config/config.go:1139` (`*url.Error`),
      `config/dir.go:666` (`path.ErrBadPattern`), `metrics/parse.go`
      `:162`, `:233` (`*strconv.NumError`): the stated reason (no
      `errors.As` on those types anywhere in the tree; `DetectAndParse`'s
      one caller reads the text). `metrics/query.go:49` `"%w: %v"` to
      `"%w: %w"` (ErrVisibilityUnavailable leads, the StandingFilter cause
      reachable; the sentinel's `errors.Is` matches unchanged). THE THREE
      `==` TO errors.Is: `ingest/gates.go:650` and `metrics/query.go:1035`
      (`(*sql.Row).Scan` answers `sql.ErrNoRows` bare, sql.go: the
      wrapping-aware form matches the same value, the stated reason),
      `ops/gc.go:1022` isMissing (`storage.ErrNotFound`: both `Delete`
      producers, `storage/fs.go:307` and `s3.go:238`, answer nil for a
      missing key, so the comparison is a defensive match; the text
      clause beside it stays). `cmd/devtool/main.go:47`, `:49`: the type
      switch to `errors.As`, `asExitCode`'s own form (`common.go:145`,
      `:147`); the producers answer the two typed errors bare
      (`common.go:120`, `delegates.go:206`, `exec.go:248`,
      `examples.go:417`): the stated reason. THE TEST SITES (33): 14 type
      assertions to `errors.As` (`cmd/testo-client/thin_test.go:87`,
      `cmd/testorama-srv/srv_test.go:136`, `startup_test.go:339`
      (`*exec.ExitError`: `exec.Cmd.Wait` answers it bare),
      `internal/apiversion/apiversion_test.go` `:87`, `:95`,
      `internal/links/links_store_test.go:362` (the hand-rolled unwrap
      loop replaced by `errors.As`: the same walk), `internal/plugin/
      host_test.go` `:281`, `:527`, `:572`, `:798`, `:941`,
      `internal/tracker/client_test.go:218`, `def_test.go:86`,
      `plane_test.go:251`), 18 comparisons to `!errors.Is`
      (`internal/auth/users_email_test.go` `:54`, `:67`, `:156`, `:164`,
      `:171`; `internal/orgs/orgs_test.go` `:84`, `:87`, `:113`, `:120`,
      `:137`, `:171`, `:282`; `slug_test.go:175`; `internal/reports/
      synthesize_result_test.go` `:135`, `:310`, `:313`; `internal/storage/
      fs_shard_test.go:194`, `storage_test.go:116`): each producer answers
      its sentinel or typed error bare (the tests pass today on `==`), so
      each conversion is a pin, not a red-first: the stated reason;
      `internal/ingest/plugin_activation_test.go:59` `%v` to `%w` (its one
      consumer is the test's own t.Fatal).
      THE rowserrcheck TEST SITES (39): `t.Fatal` after the loop (`tb.Fatal`
      where the helper takes a testing.TB), the stated reason of design
      3.4 for every one: a plain SELECT (or an EXPLAIN, an index list, a
      PRAGMA) over the test's own local SQLite handle (or its Postgres
      twin), whose mid-iteration failure no test can produce without
      breaking the handle the assertion reads; the check is defensive:
      `internal/db/readpaths_index_test.go` `:65`, `:157`, `:274`,
      `specimen_message_evidence_test.go:104`, `specimen_v2_evidence_test.go`
      `:43`, `:108`, `storage_v2_test.go` `:156`, `:191`,
      `upgrade_00055_test.go` `:410`, `:525`, `upgrade_00057_test.go`
      `:167`, `:279`, `upgrade_00058_test.go:248`, `upgrade_00059_test.go:195`
      (the `PRAGMA foreign_key_check` probes), `upload_registry_index_test.go`
      :85`, `:109`, `:286`, `:321`; `internal/ingest/att_batch_test.go:166`,
      `att_explain_test.go:40`, `chunk_cap_test.go:202`,
      `executor_props_test.go:41`, `gates_test.go:523`,
      `growth_audit_test.go` `:71`, `:106` (the bounded grab), `:232`,
      `labelkinds_test.go:31`, `owner_shape_seed_test.go:209`,
      `raw_dedupe_test.go:166`, `requirements_test.go` `:65`, `:93`,
      `:115`, `:388`; `internal/metrics/extract_test.go` `:195`, `:545`,
      `perf_test.go` `:196`, `:233`; `internal/ops/ledger_owner_test.go:140`;
      `internal/tracker/plane_test.go:133`. NOTED, a test defect found by
      the class and fixed in passing: `internal/db/upgrade_00059_test.go:188`
      (the before tree) closed its `PRAGMA foreign_key_check` rows BEFORE
      `Next`, so the orphan check read a closed cursor and was vacuous;
      the defer now follows the query's error check and the check runs
      (green: the migration's chain holds).
      THE KEYS. MINE, on the copy (`$HOME/.tmp-ci/lr7-baseline.txt`, a
      copy of the committed file, `write` on the committed tree
      `592411ff`, nothing refused, `write-final.out`): 37 DROPPED and 20
      LOWERED, 52 unchanged, nothing risen, nothing new
      (`baseline-keys.diff`, `baseline.diff`: 79 lines, every one a lowered
      count or a dropped key, plus the one header `# Regenerated
      2026-12-03 at 592411ff: 658 findings in 72 keys.`): DROPPED
      `cmd/devtool errcheck` 22 and `errorlint` 1; `cmd/testo-client
      errorlint` 1; `cmd/testorama-srv errcheck` 6 and `errorlint` 2;
      `internal/apiversion errorlint` 2; `internal/auth bodyclose` 26,
      `errorlint` 31, `rowserrcheck` 1, `sqlclosecheck` 7;
      `internal/blobledger sqlclosecheck` 1; `internal/case sqlclosecheck`
      1; `internal/config errcheck` 1, `errorlint` 2, `rowserrcheck` 2,
      `sqlclosecheck` 1; `internal/db errcheck` 9; `internal/ingest
      errorlint` 2; `internal/links errorlint` 1; `internal/live
      sqlclosecheck` 3; `internal/metrics errorlint` 4, `gosec` 2,
      `rowserrcheck` 4, `sqlclosecheck` 10; `internal/netguard bodyclose`
      4; `internal/obs rowserrcheck` 2; `internal/offline errcheck` 1;
      `internal/ops errorlint` 1; `internal/orgs errorlint` 8;
      `internal/plugin errcheck` 4, `errorlint` 13; `internal/reports
      errorlint` 3; `internal/storage errorlint` 2; `internal/tracker
      errorlint` 3, `rowserrcheck` 1, `sqlclosecheck` 3; `internal/tui
      errcheck` 10. LOWERED `cmd/devtool gosec` 47 to 17;
      `cmd/testorama-srv gosec` 25 to 13; `internal/auth gosec` 35 to 15;
      `internal/blobledger gosec` 5 to 2; `internal/config gosec` 29 to
      28; `internal/db gosec` 67 to 41, `rowserrcheck` 24 to 6,
      `sqlclosecheck` 14 to 3; `internal/ingest errcheck` 7 to 3, `gosec`
      66 to 39, `rowserrcheck` 21 to 1, `sqlclosecheck` 21 to 1;
      `internal/offline gosec` 43 to 42; `internal/ops errcheck` 2 to 1,
      `gosec` 60 to 14, `rowserrcheck` 6 to 3, `sqlclosecheck` 18 to 1;
      `internal/plugin gosec` 24 to 23; `internal/tracker gosec` 8 to 2;
      `internal/tui gosec` 39 to 29. The gosec lowerings are the
      cross-class lines (the G104 beside each bare `rows.Close()`, each
      `io.Copy`, `w.Write`, `os.WriteFile`, `os.MkdirAll`,
      `resp.Body.Close()` and drain pair this class rewrote: L5's lanes
      read the lowered numbers); the class's remainders are the six held
      files' (`internal/db rowserrcheck` 6, `sqlclosecheck` 3;
      `internal/ingest errcheck` 3, `rowserrcheck` 1, `sqlclosecheck` 1;
      `internal/ops errcheck` 1, `rowserrcheck` 3, `sqlclosecheck` 1) and
      Z4's; the rest L4's and L5's. 1132 in 109 to 658 in 72.
      THE GATES, logs under `$HOME/.tmp-ci/lr7-logs/`: M-R1 the final
      write's own reading of `592411ff` (`write-final.out`): ZERO of the
      five linters in the zone's 93 files (`after.zone` empty); the 19
      left in Z7 all in the six held files; `Report.Warnings` absent. M-R5
      `write` refused nothing (twice: before and after the two test
      assertions rewritten); the diff's greps over the added lines: form
      one 0, form two 0 (`added.txt`); the gosec keys LOWERED as above,
      nothing risen. M-R6 `git status` on `scripts/lint-baseline.txt` empty
      in the clone, the file byte-identical to HEAD; the gate's verdict
      names the copy. M-R7 a scratch void directive at `internal/auth/
      spaces.go:638` fails the guard before the linter runs
      (`m7-guard.out`: "void //nolint directive ... nothing linted", exit
      1; the scratch removed, the file `cmp`-identical); every directive
      the lane wrote parses (no nolintlint finding on any fresh reading:
      27 added, 25 sqlclosecheck and 2 rowserrcheck, each on its reported
      line). The gate: `LINT_BASELINE=$HOME/.tmp-ci/lr7-baseline.txt just
      lint` GREEN, "658 findings in 72 keys, none above the baseline"
      (`justlint-final.out`); against the COMMITTED file the same tree
      reads RED on exactly the 57 keys this lane lowered or dropped ("fell
      without the file being lowered") and on nothing else
      (`justlint-committed-file.out`): the rule working. `just build` and
      `just vet` exit 0 (`build.log`, `vet.log`); gofmt 0 of the tracked
      Go files (`gofmt.log`); the vocabulary gate OK, 3021 files walked
      (`vocab.log`); the em dash, the L-word and the bare `Close` on the
      added lines: 0 (`added.txt`); `npx --no-install openspec validate
      fix-lint-resources --strict` valid (`openspec-validate.log`). M-R8
      (`just testf '.' <pkg>`, the driver `m8-driver.sh`, one log per
      package under `m8/`, the summary `m8/summary.txt`): the 24 touched
      packages, every one `ok` with 0 failed subtests: `internal/case`
      343s, `blobledger` 34s, `live` 604s, `tracker` 366s, `netguard` 2s,
      `apiversion` 2s, `links` 146s, `orgs` 262s, `reports` 200s,
      `storage` 5s, `tui` 35s, `obs` 15s, `offline` 87s, `metrics` 327s,
      `config` 223s, `cmd/devtool` 6s, `cmd/testo-client` 33s,
      `cmd/testorama-srv` 91s, `internal/ops` 2133s, `internal/auth`
      1790s, `internal/db` 584s, `internal/ingest` 1765s,
      `internal/plugin` 147s (the RE-RUN: the first run's two reds were
      this lane's own two fresh assertions, `TestDispatchFailClosedDrop`
      reading the hung plugin's timeouts as failures and
      `TestSuperviseWindowRearmBetweenTheCountAndThePublishOfAFailedSpawnPublishesNothing`
      reading Start's expected disable as a failure; both rewritten as
      above, the package green on the amended commit,
      `internal_plugin-final.log`); the times under a loaded box (the
      sibling lanes beside, the load average 7 to 41). No battery, no
      race slot, no signal sent to any process; `internal/server`
      untouched. OUTSIDE THE ZONE, named, not fixed: (1) the six held
      files' 19 findings (task 6) and Z4's six (25 of the class
      anywhere); (2) the zone's remaining findings are L4's (contextcheck,
      noctx) and L5's (gosec, staticcheck; nolintlint's two in
      `internal/ops/jobs_test.go:276`, `:278`); (3) NOTED, no finding of
      the class: RevokeAllForUser's Scan-error path returns the error its
      callers swallow (`sessions.go:464`), so a failed Scan leaves the
      sessions alive today while a failed walk (the step error) now
      proceeds, logged: the two paths differ; the owner's call; (4) NOTED:
      `internal/ingest/gates.go` holds five more `sql.ErrNoRows`
      comparisons errorlint does not report on this tree (its reason not
      established); left as they are, named for L5 or the owner; (5) the
      `devtool` binary `just dev-build` leaves at the clone's root
      (untracked, unignored): removed before the commit. THE SPEC WAS
      SILENT ON, decided and recorded: (1) the six held files against the
      brief's "ten" (task 6's nine over the tree, six of them in Z7); (2)
      the three rulings for the review: the sessions revoke proceeding
      under a logged walk error, the export's Sscanf discarded by its
      contract, the group kill's empty-group case quiet; (3) the test
      files' names and packages (`lint_resources_z7_internal_test.go` in
      auth, config, ops, ingest and plugin, each its own copy of the Z5
      seam: the pins reach unexported functions); (4) `fakeDeps`'s new
      `t` parameter; (5) the helpers `getClosing`, `drainBody`,
      `mustWriteFile`, `mustMkdirAll` and `mustChdir` in the test files.
      THE BRIEF's "unset the GIT_AUTHOR_* and GIT_COMMITTER_* variables"
      read as the four lanes before read it (the Z3 lane's reading): the
      variables CARRY the lane identity (`tbxy-agent[bot]`, the author of
      every lane commit on the branch) and the clone's own config carries
      the user's; kept. The clone has no hooks (samples only). THE FILES
      TOUCHED, the master's pathspec (98 + this note): the 39 product
      files `cmd/devtool/main.go`, `internal/auth/oidc.go`, `oidc_rs.go`,
      `sessions.go`, `spaces.go`, `users.go`,
      `internal/blobledger/blobledger.go`, `internal/case/reconcile.go`,
      `internal/config/config.go`, `dir.go`, `vars.go`,
      `internal/db/backfill.go`, `backfill_messages.go`,
      `backfill_props_num.go`, `milestones.go`, `internal/ingest/
      casedesc.go`, `gates.go`, `repair.go`, `requirements.go`,
      `service.go`, `internal/live/finisher.go`, `manager.go`,
      `internal/metrics/extract.go`, `parse.go`, `query.go`,
      `internal/obs/collector.go`, `internal/offline/export.go`,
      `internal/ops/gc.go`, `quota.go`, `usage.go`, `internal/plugin/
      dispatch.go`, `events.go`, `host.go`, `process.go`,
      `process_other.go`, `process_unix.go`, `scratch.go`,
      `internal/tracker/plane.go`, `store.go`; the 54 test files
      `cmd/devtool/examples_test.go`, `exec_test.go`, `report_test.go`,
      `cmd/testo-client/thin_test.go`, `cmd/testorama-srv/srv_test.go`,
      `startup_test.go`, `internal/apiversion/apiversion_test.go`,
      `internal/auth/middleware_test.go`, `users_email_test.go`,
      `internal/config/manager_test.go`, `internal/db/
      readpaths_index_test.go`, `specimen_message_evidence_test.go`,
      `specimen_v2_evidence_test.go`, `storage_v2_test.go`,
      `upgrade_00055_test.go`, `upgrade_00057_test.go`,
      `upgrade_00058_test.go`, `upgrade_00059_test.go`,
      `upload_registry_index_test.go`, `internal/ingest/
      analytics_test.go`, `att_batch_test.go`, `att_explain_test.go`,
      `chunk_cap_test.go`, `executor_props_test.go`, `gates_test.go`,
      `growth_audit_test.go`, `labelkinds_test.go`, `ledger_test.go`,
      `owner_shape_seed_test.go`, `plugin_activation_test.go`,
      `raw_dedupe_test.go`, `repair_test.go`, `requirements_test.go`,
      `retry_parity_test.go`, `internal/links/links_store_test.go`,
      `internal/live/tail_cursor_test.go`, `internal/metrics/
      extract_test.go`, `perf_test.go`, `internal/netguard/
      netguard_test.go`, `internal/offline/export_test.go`,
      `internal/ops/ledger_owner_test.go`, `internal/orgs/orgs_test.go`,
      `slug_test.go`, `internal/plugin/dispatch_test.go`,
      `host_test.go`, `supervise_window_test.go`, `internal/reports/
      synthesize_result_test.go`, `internal/storage/fs_shard_test.go`,
      `storage_test.go`, `internal/tracker/client_test.go`,
      `def_test.go`, `plane_test.go`, `internal/tui/api_v2_test.go`,
      `pipe_test.go`; the five NEW `internal/auth/lint_resources_z7_internal_test.go`,
      `internal/config/lint_resources_z7_internal_test.go`,
      `internal/ingest/lint_resources_z7_internal_test.go`,
      `internal/ops/lint_resources_z7_internal_test.go`,
      `internal/plugin/lint_resources_z7_internal_test.go`. STOPPED before
      the review.
      FIX ROUND 1 (2026-12-03, the sonnet review of record
      `_work/briefs/code-review-lint-resources-z7.round1.md`: FIX-FIRST on
      ONE item, three notes; the round's logs under
      `$HOME/.tmp-ci/lr7-logs/fix1-*`). REBASED first, as the brief said:
      the two commits replayed from `6000cfde` onto
      `518dd0f4` (the 15 landings since: context Z5 and Z6, anatomy,
      the sqlc spec), CLEAN: 0 of the 99 files touched by both sides,
      `git range-diff` `=` for both, the patch-id identical
      (`6dddd046`), the code at `f94259ae`, this note's predecessor at
      `2ff6c33f`; every ruling kept (the key diff below is round 0's).
      ITEM 1, `internal/plugin/host.go:670-676` in the record's words:
      `deathErr` is nil on a clean exit (status 0) and `%w` of nil prints
      `%!w(<nil>)`, so the death is built with `%v` and wrapped with `%w`
      only under `if pr.deathErr != nil`; the `%v` line carries
      `//nolint:errorlint // R-LR-6: a nil deathErr (a clean exit) has no
      cause to wrap; the real-cause branch below wraps` (the record's
      conditional resolved by a probe: WITHOUT the directive errorlint
      reports `host.go:673:58` on a fresh cache,
      `fix1-errorlint-probe-nodirective.out`; with it, no finding and no
      unused-directive report, `fix1-errorlint-probe-directive.out`).
      gofmt, as the record said to let it, aligned the `if` line's
      trailing comment with the directive's reason above it (the record's
      text governs; the comment's own line above the `if` is the
      alternative, not taken). THE PIN,
      `TestLintResourcesCleanExitDeathText`
      (`internal/plugin/lint_resources_z7_internal_test.go:77-99`, R-LR-6;
      the `exit-after-answer` mode, `os.Exit(0)`, with
      `MaxConsecutiveFailures = 1`): RED on the lane's tree, which IS the
      plain-`%w` mutant the record asked for: `LASTERR="process exited
      unexpectedly: %!w(<nil>)"` (`fix1-plugin-red.log`); GREEN after
      (`fix1-plugin-green.log`). NOTE 1, `internal/offline/export.go:253`
      (`parseI64`'s doc): it now says what `fmt.Sscanf` reads ("" and
      garbage are 0, a LEADING integer is read: "12x" is 12, "-4" is
      -4) and that the mount's own parse is stricter (0 for any
      non-digit); no behaviour change, `TestParseI64GarbageIsZero` already
      pinned both readings. NOTE 4, `internal/auth/sessions.go:464`
      (`RevokeAllForUser`'s Scan-error path returns the error its callers
      swallow): NAMED for the owner, not fixed. THE GATES on the fixed tree
      (`2ff6c33f` + the three files): `just build` 0 (`fix1-build.log`),
      `just vet` 0 (`fix1-vet.log`), gofmt 0 files (`fix1-gofmt.log`),
      `just testf '.' ./internal/plugin 20m` ok 137.8s
      (`fix1-plugin.log`), `just testf '.' ./internal/offline 20m` ok
      62.9s (`fix1-offline.log`); the lint gate through the scratch
      route, the copy seeded from the committed file (1075 in 106) and
      lowered by `write` on the fixed tree, refusing nothing
      (`fix1-write.out`): `LINT_BASELINE=$HOME/.tmp-ci/lr7-baseline.txt
      just lint` GREEN, "601 findings in 69 keys, none above the
      baseline" (`fix1-justlint.out`); the keys committed to copy
      (`fix1-baseline-keys.diff`, `fix1-baseline-keys.txt`): 37 DROPPED,
      20 LOWERED, 0 NEW, 0 RISEN, the same keys and counts as round 0
      (`internal/plugin errorlint` counted 0; the five-class keys
      byte-identical to round 0's copy, 11 keys 25 findings); against the
      COMMITTED file the same tree is RED on exactly those 57 keys, all
      "fell without the file being lowered", on nothing else
      (`fix1-justlint-committed-file.out`); the vocabulary gate OK, 3037
      files (`fix1-vocab.log`); `openspec validate --strict` valid
      (`fix1-openspec-validate.log`); the 41 added lines: em-dash 0,
      L-word 0, bare `Close` 0 (`fix1-added-greps.txt`).

- [x] 5. THE MASTER LOWERS THE COMMITTED FILE at each landing (the
      master alone). The wave's code lands by strict pathspec; on the
      committed tree the master runs `bash scripts/lint-baseline.sh
      write` (which refuses any rise or new key), reads the file's diff
      against the lane's evidence (the same keys lowered or dropped,
      the same numbers, plus nothing but the `# Regenerated` header
      line, whose day and sha are the landing's; the gosec keys lowered
      by the
      cross-class lines quoted with their class named), and lands the
      file as its own commit; then the committed-tree battery, its lint
      leg green with the lowered file. ORACLE: the battery's log shows
      `lint-baseline: green` with the lowered total; `git log` shows
      the code commit and the file commit consecutive; the file's diff
      is lowered counts and dropped keys only; the vocabulary gate; no
      em-dash on an added line (a grep over the diff, zero).
      (DONE FOR WAVE 1, 2026-12-02: the code at 817ee904 (Z1's nine
      product files and their pin test, Z2's thirty-five test files,
      one misplaced doc comment moved by the review's lines, design
      3.2's deviation recorded, this directory; the vocabulary gate 0,
      no em dash on an added line), THE FILE at c40119cb, consecutive:
      `internal/server bodyclose 232`, `errcheck 29`, `errorlint 14`,
      `rowserrcheck 31` and `sqlclosecheck 8` DROPPED, `gosec 229`
      LOWERED to 176 by the cross-class lines (G104 beside the defers
      and the drains), nothing risen, 189 keys to 184, 2339 findings
      to 1972; `just lint` on the committed tree GREEN. THE REVIEWS OF
      RECORD: the sonnet Z1 review (bf6676df) APPROVED with the
      suppression's pin taken from its own table (the errors.Is mutant
      red on both truncated bodies, 49858683) and the stated reason's
      wording folded; the sonnet Z2 review (b5b3e0a8, a continuation
      after the first turn's monitors) FIX-FIRST on one misplaced doc
      comment, folded by the master at landing, and THE RULING: the
      thirteen bodyclose directives the lawful form of design 3.2, the
      secLogin and getRaw cleanup-close accepted as a deviation. The
      master's verification before the commit: the build, gofmt, vet,
      the pin with the tus and blob families and the OIDC family green
      under race.)
      (DONE FOR WAVE 2, 2026-12-02: the code at 1904d6c0 (Z3's sixteen
      files with the fix round d69c17a1: the nil cause under %w split
      into the range checks' own messages, the third test row red on
      the old shape and green after; Z4's eighteen files; the notes;
      this directory; the vocabulary gate 0), THE FILE at d5689ebd,
      consecutive: cmd/testorama bodyclose and errorlint, the commands'
      bodyclose, errcheck and errorlint, full's bodyclose and errcheck,
      query's errcheck, errorlint, snapshot's errcheck, errorlint and
      sqlclosecheck DROPPED; the gosec keys lowered by the cross-class
      lines; nothing risen, 175 keys to 164, 1732 findings to 1632;
      `just lint` GREEN. THE REVIEWS OF RECORD: the sonnet Z3 review
      (52d9613b) FIX-FIRST on one real message change, folded; THE
      M-R4 RULING: the closes as the convention's form and the test as
      the pin of the fact, no nolint; the sonnet Z4 review (4718b2fd)
      APPROVED, the six checks correct, both real fixes verified by
      mutants, the seven suppressions truthful, the twenty defers
      safe. A FOLLOW-UP ROUTED: service.go:2845 getFilterRow reads a
      failed read as a 404 with no log, the hazard getPresetRow had;
      the query service's owner. The master's verification before the
      commit: the build, gofmt, vet, Z3's three rows green, the
      commands packages green, query's rows.Err and 500 tests green,
      snapshot's import tests green.)

- [x] 6. THE HELD FILES (the residue; after `add-db-template-fixture`'s
      lanes have landed, its design 10's rule): nine files, 25 findings
      (`internal/db/storage_v2_test.go` is LIVE in Z7, not held: the
      fixture lists it NOT ROUTED; its 3 findings are paid in Z7's wave):
      `internal/ingest/profile_harness_test.go` (3 errcheck),
      `internal/query/requirements_test.go` (3 errcheck),
      `internal/ops/usage_perf_test.go` (1 errcheck, 2 rowserrcheck),
      `internal/db/defects_attach_cost_test.go` (2 rowserrcheck, 2
      sqlclosecheck), `internal/db/orgs_stamp_test.go` (4 rowserrcheck,
      1 sqlclosecheck), `internal/query/readpaths_baseline_test.go` (1
      rowserrcheck, 1 sqlclosecheck), `internal/ops/usage_rollup_test.go`
      (1 rowserrcheck, 1 sqlclosecheck), `internal/ingest/service_test.go`
      (1 rowserrcheck, 1 sqlclosecheck),
      `internal/query/failures_census_plan_test.go` (1 rowserrcheck).
      The master schedules this task when the holder's lane on each file
      has landed; a file never held when its wave ran was paid there and
      this task records it. ORACLE: M-R1 for the nine files; M-R8
      (`just testf '.' ./internal/query`, the db, ingest and ops tests
      named in the note); the evidence diff; the master's lowering as in
      task 5. REVIEW: sonnet.
      (TAKEN 2026-12-04, the lane impl-lint-held-files, in the clone
      `$HOME/.tmp-ci/lint-held-clone` cut from `ec6495d2`, one commit
      as the bot; the worktree and the baseline file never touched.
      THE READING, fresh and private
      (`lint-held-logs/reading-before.json`: 39 findings in 14 keys,
      the committed file's keys line for line): this class's 22
      findings in TEN keys: `internal/db rowserrcheck 6` and
      `sqlclosecheck 3`, `internal/ingest rowserrcheck 1` and
      `sqlclosecheck 1`, `internal/ops errcheck 1`, `rowserrcheck 3`
      and `sqlclosecheck 1`, `internal/query errcheck 3`,
      `rowserrcheck 2` and `sqlclosecheck 1`; in EIGHT files (the task's
      `profile_harness_test.go` carries none at `ec6495d2`: paid before
      this task). rowserrcheck, TWELVE sites, the FIX of 3.4 after each
      loop, `if err := rows.Err(); err != nil { t.Fatal(...) }`:
      `defects_attach_cost_test.go` `timeList`'s loop (:274) and the
      EXPLAIN block (:293); `orgs_stamp_test.go` `stampTables`'s two
      dialect branches (:41, :57), `uniqueIndexOn`'s inner loop (:250)
      and `TestSQLiteBINARYOrderingForIDs` (:482); `ingest/
      service_test.go` (:187); `ops/usage_perf_test.go` the index list
      (:117, reported again on its close at :119); `ops/
      usage_rollup_test.go` (:282); `query/failures_census_plan_test.go`
      the `explain` closure (:147); `query/readpaths_baseline_test.go`
      `planOf` (:264). The STATED REASON stands for every one (M-R2's
      product clause owes no test here): each is a plain SELECT over an
      open local handle of a test, whose mid-iteration failure the test
      cannot produce without breaking the handle for its own assertion;
      the check is defensive. sqlclosecheck, SIX sites: the DEFER of
      3.3 at three, right after the query's error check
      (`defects_attach_cost_test.go` :301, the EXPLAIN block's first
      statement; `ingest/service_test.go` :199; `ops/
      usage_rollup_test.go` :282, the born reading's one "Rows/Stmt/
      NamedStmt was not closed": the discarded rows of the project-list
      probe are now bound, deferred and DRAINED, so the measured read
      path includes the list the view's open reads); the DIRECTIVE of
      3.1 (a) at three, the parsed form with the loop as its reason and
      the landed discard reason kept (`defects_attach_cost_test.go`
      :280 and `readpaths_baseline_test.go` :298, each a best-of-five
      loop; `orgs_stamp_test.go` :259, the loop over the index names).
      errcheck, FOUR sites, R-LR-5: `ops/usage_perf_test.go` :40
      `defer tx.Rollback()` becomes `defer func() { _ = tx.Rollback()
      }()` with its comment (after the commit it answers
      sql.ErrTxDone only: no reader; the form of the twelve landed
      sites), DISCARDED EXPLICITLY; `query/requirements_test.go` :102
      (`TestRequirementLinkTiers`), :235 and :236
      (`TestRequirementMatrix`): the fixture's `CreateRequirement` and
      `AddRequirementLinks` are HANDLED, `t.Fatalf` on the APIError's
      message in the file's own form, and each test is STRONGER (a
      failed create or link now fails by name, where the tier or cell
      assertion failed downstream). THE GATES: gofmt 0; the families
      green under race through the devtool, the logs under
      `$HOME/.tmp-ci/lint-held-logs/`: db SQLite 95.4 s and db Postgres
      12.5 s (docker up: `stampTables`' PG branch covered), ingest
      8.3 s, ops 206.3 s (the perf pin's seed under the detector), query
      44.2 s; the guard red on a scratch void directive before the
      linter ran and the file restored (`guard-probe.log`, M-R7). THE
      READING AFTER, fresh and private
      (`reading-after-resources.json`): 17 findings in 4 keys; the ten
      key lines above DROPPED, nothing risen, no new key, no linter
      warning; the two findings left in the eight files are the
      mechanical class's (`orgs_stamp_test.go`, the dead store now at
      :661; that class's task 6, the same lane). M-R5: no bare `Close`
      on an added line (both greps, zero); no gosec key in the four
      packages before or after. THE EXPECTED BASELINE at this class's
      landing: 39 findings in 14 keys to 17 in 4, the ten key lines
      above gone. The report: `_work/briefs/impl-lint-held-files.report.md`.)

- [x] 7. THE ARCHIVE (the master's, after task 6's landing and its
      battery, and after `fix-lint-gate`'s archive: the main specs carry
      the gate's blocks only then, so this change's MODIFIED stands on
      the gate's delta until that archive). ZONE:
      `openspec/changes/fix-lint-resources/` to `openspec/changes/archive/`.
      The change cannot archive while a key of this class
      (`bodyclose`, `sqlclosecheck`, `rowserrcheck`, `errcheck`,
      `errorlint`) remains in `scripts/lint-baseline.txt`, or while a
      finding of the class is BLOCKED and unrouted. ORACLE: `grep -E '
      (bodyclose|sqlclosecheck|rowserrcheck|errcheck|errorlint)
      [0-9]+$' scripts/lint-baseline.txt` prints nothing; the file's
      header still names the four owner changes; `npx --no-install
      openspec validate fix-lint-resources --strict` passes; the
      archive commit carries the change under `openspec/changes/archive/`
      with the tasks' DONE notes whole.

## THE LANDED WAVE (the master's note, 2026-12-04 08:50 by the box clock)

- Task 4, wave 4 (Z7): `5fbabdcc` (289 of 289 outside the held files),
  the baseline at `217b8f28` (601 findings in 69 keys dropped).

## THE MASTER'S NOTES (2026-12-05)

- Task 6 DONE: the held files paid at 471d6d01 (`9e11e387`: 22
  findings, rowserrcheck 12, sqlclosecheck 6, errcheck 4: true fixes
  and three loop directives in the class's form; the sonnet review
  APPROVED-WITH-FOLDS; the fresh-cache lint `0 issues.`); the expected
  baseline superseded: the debt list went to zero and the baseline file
  was deleted (abf9114d).
- Task 7 DONE: no key of the class remains (`golangci-lint run ./...`
  prints `0 issues.`); fix-lint-gate archived 2026-11-29;
  the battery's legs read individually on the committed tree on
2026-12-05 (the quiet readings of record: `just lint` `0 issues.`, the
sweep 61 packages `ok`, the web leg's two allowed reds, the builds and
the strict docs build; the server battery's cut at its 20 m alarm is a
ledger item, `fix-server-battery-bound`: R1 and R2 landed, its cost
setter owed a quiet proof run). Archived first of the four.
