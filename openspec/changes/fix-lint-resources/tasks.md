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
- [ ] 2. WAVE 2, Z3 WITH Z4 (design 4.3 and 4.4; two lanes). (THE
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

- [ ] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5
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

- [ ] 4. WAVE 4, Z7 ALONE (design 4.7; 308 findings, 99 files; the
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

- [ ] 6. THE HELD FILES (the residue; after `add-db-template-fixture`'s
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

- [ ] 7. THE ARCHIVE (the master's, after task 6's landing and its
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
