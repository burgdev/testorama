# Design: fix the lint debt's resource class

Advice carried as content: the opus advisor's answer of 2026-11-29
(`openspec/advice/2026-11-29-open-questions.md`), its LINT sections (a),
(b) row L3, (c) and (d), written for the owner's delegation "Keep
finishing all open tasks, use opus advisor if u have questions."
(verbatim). This change is the advice's L3, the second of the four debt
changes the lint gate's design 10 (openspec fix-lint-gate) set the
contract for; it walks behind `fix-lint-mechanical` (L2).

## 1. Context: the reading this design is written from

THE SOURCE. `$HOME/.tmp-ci/flg-R4.json` is the born reading: the
linter's JSON (`Issues[]` with `FromLinter`, `Pos.Filename`, `Pos.Line`,
`Text`, `SourceLines`) on the tree the baseline was born from, 2487
findings in 193 keys, identical to `scripts/lint-baseline.txt` (born
2026-11-29 at `91c6928c`). Every count here is read from that JSON. A
lane re-reads the lines on ITS OWN tree (`golangci-lint run ./...
--output.json.path $TMPDIR/flr-issues.json`, the same grouping filtered
to the zone's files). No linter, test or build ran for this design.

THE CLASS. Five linters, 808 findings, 75 keys:

| Linter | Findings | Product | Test | What it reports |
| --- | --- | --- | --- | --- |
| `bodyclose` | 269 | 2 | 267 | a response body never closed (`response body must be closed`); 232 in `internal/server`'s test helpers |
| `sqlclosecheck` | 153 | 121 | 32 | a `sql.Rows` or statement not closed, or closed but not deferred |
| `rowserrcheck` | 116 | 28 | 88 | `rows.Err` not checked after the loop (reported on the query's line) |
| `errcheck` | 108 | 19 | 89 | an error return discarded (98 name the call, 10 an expression) |
| `errorlint` | 162 | 111 | 51 | 96 `%v` in `fmt.Errorf` that should wrap with `%w`; 30 type assertions on an error; 35 `==` or `!=` on an error; 1 type switch |

THE LINES ARE SHARED. 198 lines carry a finding of this class and a
gosec finding: G104 (an unchecked error, gosec's) beside 106
sqlclosecheck lines and 90 errcheck lines, G306 or G301 (file
permissions) beside 15 errcheck lines, G701 beside 2 rowserrcheck
lines. gosec reports the same unchecked `Close` that sqlclosecheck
wants deferred: 436 of gosec's 563 G104 findings are a BARE `x.Close()`
statement (3.1); 106 of them sit on this class's lines (each beside a
sqlclosecheck finding) and leave with its defers, the other 330 (185
product, 145 test) sit on no line of this class and are L5's, under the
same form. This class removes the 196 G104 findings on its 198 shared lines (the
2 G701, 8 G306 and 7 G301 on shared lines stay L5's: a `rows.Err` check
clears no taint finding), so its edits lower the gosec key of every package it
touches, and L5 (`fix-lint-gosec`)
starts from that lower number (design 6).

## 2. The findings by zone (from the JSON)

| Zone | Directories | Findings | Files | Product | Test | `bodyclose` | `sqlclosecheck` | `rowserrcheck` | `errcheck` | `errorlint` | Keys |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Z1 | `internal/server` product files | 13 | 9 | 13 | 0 | 0 | 3 | 2 | 0 | 8 | 3 |
| Z2 | `internal/server` test files | 301 | 49 | 0 | 301 | 232 | 5 | 29 | 29 | 6 | 5 |
| Z3 | `cmd/testorama`, `internal/commands`, `internal/commands/full` | 26 | 13 | 13 | 13 | 7 | 0 | 0 | 2 | 17 | 7 |
| Z4 | `internal/query`, `internal/snapshot` | 51 | 21 | 38 | 13 | 0 | 24 | 14 | 5 | 8 | 7 |
| Z5 | `internal/triage`, `internal/importfmt` | 80 | 34 | 62 | 18 | 0 | 39 | 9 | 8 | 24 | 5 |
| Z6 | `examples/**`, `plugins/**` | 29 | 8 | 29 | 0 | 0 | 3 | 1 | 2 | 23 | 7 |
| Z7 | the rest | 308 | 99 | 126 | 182 | 30 | 79 | 61 | 62 | 76 | 44 |
| All | | 808 | 233 | 281 | 527 | 269 | 153 | 116 | 108 | 162 | 75 |

THE KEYS OF Z1 AND Z2 ARE THE SAME PACKAGE'S (`internal/server
sqlclosecheck` 8, `rowserrcheck` 31, `errorlint` 14 are counted over
both zones' files; `bodyclose` 232 and `errcheck` 29 are Z2's alone):
a key reads zero on the lane's copy only when both zones have landed.
The oracle that distinguishes them is by FILE (M-R1).

## 3. The lawful fix per finding kind, and its test

### 3.1 The close form (RULING R-LR-1), split by resource, or why this class writes no bare `Close`

gosec's G104 is an expression-statement rule: it reports `x.Close()`
written as a statement on its own (436 sites at the birth) and a
`t.Cleanup(func() { d.Close() })` closure (14 sites), and it does NOT
report `defer x.Close()` (a defer statement; the tree holds thousands,
none reported) nor `_ = x.Close()` (an assignment). errcheck, under the
lint gate's R-L4 preset, reports no `Close` at all, and with
`check-blank` at its default it reports no `_ =`. sqlclosecheck is
stricter than both: it reports EVERY `Close` of a `sql.Rows` or a
`sql.Stmt` that is not a `defer` as "Close should use defer" (152 of its
153 findings at the birth; every receiver a rows or a statement),
whatever becomes of the error; the born JSON holds `_ = exec.Close()` on
a `*sql.Rows` (`examples/synthetic/audit/explain.go:91`) and `_ =
rows.Close()` (`internal/case/reconcile.go:111`,
`internal/config/vars.go:502`) among them, 45 sites whose source line
already discards the error. So the discarded form clears gosec and
errcheck and leaves the sqlclosecheck finding; the form is split by
resource.

(a) `sql.Rows` AND `sql.Stmt`: `defer x.Close()` right after the error
check is the ONE form the gate accepts: right after the query's
(`rows`), the prepare's (`stmt`). Where a defer is wrong (a close inside
a loop, a close before a return the function repeats) the close is
explicit, `_ = rows.Close()`, and the finding is suppressed on that line
in the parsed form with the loop as its reason (`//nolint:sqlclosecheck
// closed inside the loop: a defer would hold the rows open until the
function returns`), lawful under SG-1 (an inline suppression with its
reason; no path-wide exclude), counted among the change's suppressions
and listed with its line in the evidence (M-R1).

(b) RESPONSE BODIES, FILES, THE DB: defer, `_ =` with its reason, or a
checked `Close` with a test, by MEANING:
- `defer x.Close()` where deferral is right: right after the request's
  error check (`res.Body`), the open's (a read-only file), the DB's. The
  standard form; the one bodyclose asks for.
- `_ = x.Close()` at a POINT where deferral is wrong (a close inside a
  loop, an explicit close before a return the function repeats, a
  `t.Cleanup` closure: `t.Cleanup(func() { _ = d.Close() })`) and the
  error has NO MEANING: the resource was only READ (a read-only file, a
  response body that was read to its end). The
  discard is explicit, with its reason in a comment where the next
  reader would ask.
- A CHECKED `Close` where the error HAS meaning: the resource was
  WRITTEN (a file written and closed, an encoder flushed, a body
  written to a pipe, a transaction's commit is not a close but its
  rollback is 3.5). The error is returned or joined into the function's
  error, and the path has a TEST (M-R2): the write-side close's error
  surfaces to the caller.

A bare `x.Close()` is never written by this class's lanes: it would be
a new G104 finding, a RISE of the gosec key, and the route's `write`
would refuse the copy (M-R5: the refusal and the diff's grep are the
oracles that the form was kept). The form is law for the L4 and L5
lanes too (the lint gate's design 10 contract carries it forward; L5's
design repeats it for the 330 bare sites that are its own).

### 3.2 `bodyclose`: the response body (RULING R-LR-2)

267 of the 269 are in test files, 232 of those in `internal/server`'s
suites: the request helpers (`reqGet`, `reqDo`, `getJSON` and their kin)
and the tests that call `e.ServeHTTP` or `http.DefaultClient.Do`
directly. THE FIX: `defer res.Body.Close()` right after the error check
of the request; where a helper READS the body and returns the bytes, the
close follows the read (`defer` after the read's error check, or `_ =
res.Body.Close()` with the reason "read to its end"). THE HELPER SHAPE:
where the unclosed bodies of a suite all flow through ONE helper that
reads the body and returns it, the lane may close in the helper once
(a read-and-close: `io.ReadAll` then `_ = res.Body.Close()`) and the
suite's findings leave with one edit; the lane records which shape it
took per helper, and never refactors beyond the close. THE TWO PRODUCT
SITES: `internal/commands/tus.go:359` (`resp, cerr := tc.CreateUpload(&up,
size, false, meta)`: the tus client's response body, on the CLI's upload
path) and `:376` (`st.Sync()`'s neighbour): read; the body is drained
and closed after the read (`defer` after the error check), with a test
that the body is closed on both the success and the error path of the
upload (an `http.Client` whose transport records `Close`, or the
package's existing leak check: the lane names its oracle; M-R4).
THE TEST FOR THE REST: the linter's own verdict on the lane's JSON (the
findings gone), and the package's tests green; a test that closes a
body needs no mutant of its own (it changes what the test leaks, not
what it asserts).

THE DEVIATION, RECORDED AT WAVE 1'S LANDING (2026-12-01, the sonnet
review of record's ruling): design 3.2's premise that closing in the
helper makes the findings leave with one edit could not hold, because
bodyclose skips every function returning `*http.Response` (its
FuncLoop) and flags each CALLER instead; `e.do` had read and closed
since the birth (91c6928c) and the 232 findings stood anyway. THE
LAWFUL FORM of the one-edit-per-helper shape is the tool's own
`//bodyclose:handled` doc directive (read from the function's doc
group, directly above the func, the text exactly `bodyclose:handled`
after `//` and trimming): it excuses calls to the marked helper, is
scoped to one helper each, and is not a `//nolint`. Thirteen placed in
internal/server's suites, each listed with its line in task 1's Z2
record (e.do, postMultipart, postZip, finishTestRun, urlReq, urlReqHdr,
urlGet, oidcCallback, e.get, gzGET, identityGET, secLogin, getRaw); the
mutant that strips all thirteen brings bodyclose back at 222. A second
deviation, accepted: secLogin and getRaw close at `t.Cleanup` rather
than before returning (weaker than the tool's README asks), the helper
still owning the close and its callers reading the body afterwards.

### 3.3 `sqlclosecheck`: the rows and the statements (RULING R-LR-3)

121 product sites, the bulk of the class's product weight: `internal/ops/gc.go`
8, `internal/ingest/service.go` 7, `internal/metrics/query.go` 5,
`internal/query/collab.go` 5, `internal/triage/custom_patterns.go` 5,
`internal/auth/spaces.go` 4, `internal/ops/quota.go` 4,
`internal/ops/usage.go` 4, `internal/query/milestones.go` 4,
`internal/query/settings.go` 4, `internal/triage/fingerprint_backfill.go`
4, `internal/triage/seed_job.go` 4, and 39 more product files with one
to three (design 4). THE FIX: `defer rows.Close()` right after the
query's error check, `defer stmt.Close()` after the prepare's; where a
defer is wrong (a close inside a loop, a close before a return the
function repeats) the explicit close with its inline reason is the one
(3.1 (a)); where a helper RETURNS the rows to its caller, the helper's doc line says who
closes ("the caller closes the rows") and the caller defers, or the
helper is reshaped to iterate inside (a read function that collects and
closes: the better shape where the helper has one caller). THE
DANGEROUS SHAPE sqlclosecheck names ("the rows is not closed on every
path": a `return` between the query and the close) is read first: a
return path that leaks the rows today is a product fault if the path is
hot (a per-request query), and the lane routes it with the finding; the
defer fixes it and a test that the pool is not exhausted on that path
is named where the lane can write one. The born reading holds ONE site
of that shape, "Rows/Stmt/NamedStmt was not closed"
(`internal/ops/usage_rollup_test.go:285`): a test's, HELD by the
template fixture's lane (task 6); none in product code; the other 152
are "Close should use defer". THE TEST: the linter's verdict;
for a product file whose leak was on a hot path, the named test.

### 3.4 `rowserrcheck`: the error after the loop (RULING R-LR-4)

116 sites, 28 product (`internal/query/service.go` 6,
`internal/ingest/service.go` 5, `internal/query/settings.go` 3,
`internal/obs/collector.go` 2, `internal/ops/usage.go` 2,
`internal/server/routes_templates.go:630`, `internal/server/tus.go:846`,
`internal/auth/sessions.go:454`, `internal/config/vars.go:233` and
`:494`, and five more sites in four product files:
`examples/synthetic/audit/explain.go:117`, `internal/query/dashboards.go:804`,
`internal/triage/verify.go:731` and `:750`, `internal/triage/seed_job.go:941`). THE FIX:
`if err := rows.Err(); err != nil { return ..., err }` after the loop
(the deferred close stays after it). THIS ADDS AN ERROR PATH: today a
mid-iteration failure yields the rows read so far, silently; after, it
fails the read. So each site has a TEST or a STATED REASON (the
advice's sentence, verbatim: "errcheck and errorlint change error paths,
so each changed path needs a test or a stated reason"; rowserrcheck is
the same class of change, and the design holds it to the same law):
- THE TEST, where the path is reachable: the query runs under a context
  the test cancels after the first row (a `context.WithCancel` passed
  through the function's ctx), and the function returns the
  cancellation error instead of the partial result (M-R2: RED on the
  before tree, where the partial result is returned; GREEN after; a
  scratch edit that removes the check turns it red again).
- THE STATED REASON, where it is not: the statement is a plain SELECT
  over an open local handle whose mid-iteration failure the test cannot
  produce without breaking the handle for the assertion too; the check
  is defensive, written because the linter is right that the error is
  otherwise lost, and the note says so with the line.
A site whose partial answer a caller RELIES on (a loop that serves what
it collected) is a product fault (the proposal's Open questions), routed.

### 3.5 `errcheck`: the discarded error (RULING R-LR-5)

108 sites, 19 product: twelve `tx.Rollback` (ten bare on an error path
of the backfills and their kin, two `defer tx.Rollback()`), two
`io.WriteString` to an output (`internal/commands/full/groups.go:481`,
`internal/commands/usage_render.go:24`), two unchecked waits on a test
server's done channel (`examples/synthetic/audit/harness.go:196`,
`:199`), `fmt.Sscanf` (`internal/offline/export.go:258`), `killProcessGroup`
(`internal/plugin/process.go:160`), `s.internalQ(err)`
(`internal/query/grouping_presets.go:226`). THE LAW, per site: the error
is HANDLED (returned, joined into the function's error, or logged with
the package's logger where the function has no error to return), or
DISCARDED EXPLICITLY (`_ = x(...)`) with the reason the error has no
meaning on that path; and a HANDLED error path on a product site has a
TEST (M-R2: a scratch edit that swallows the error turns the test red),
or the stated reason. THE READING, per product site:
- A rollback's error after a failed statement: discarded explicitly,
  with the reason ("the rollback undoes a failed statement; its error
  adds nothing to the one returned"); a rollback the caller needs
  (two-phase) is handled and tested.
- `io.WriteString` to a command's output: the write's error is returned
  where the caller can act (a CLI writing to a closed pipe exits with
  the error instead of silently losing output): a test that a closed
  output surfaces the error.
- The harness's two waits and the devtool's: `_ =` with the reason (the
  wait's error is the process's exit, read elsewhere), or handled where
  the harness reports it.
- `fmt.Sscanf` of a user-supplied number: handled (a malformed number is
  an input error, not a silent zero): a test with a malformed input.
- `killProcessGroup` on the plugin host's stop path: handled (logged
  with the host's logger) and tested (a stop whose kill fails is
  logged, not silent); if the reading shows a stop that leaks a process
  group today, routed.
- `s.internalQ(err)`: the reporter's contract read; if it returns an
  error the caller should see, handled and tested; if it is a
  best-effort reporter, `_ =` with the reason.
The 89 test sites (`cmd/devtool/report_test.go` 11,
`cmd/devtool/examples_test.go` 10, `internal/tui/pipe_test.go` 9,
`cmd/testorama-srv/startup_test.go` 6, `internal/server/it_oidc_test.go`
14, `it_auth_test.go` 6, `it_tus_test.go` 6, ...): `t.Cleanup`
closures' and helpers' errors are asserted inside the closure
(`if err := d.Close(); err != nil { t.Errorf(...) }`) or discarded with
the reason; a test's unchecked `os.Setenv`/`os.Remove` (G104's list too)
is handled the same way.

### 3.6 `errorlint`: the wrapping-aware comparison (RULING R-LR-6)

162 sites, 111 product. Three conversions, each an error-path change:
- `%v` TO `%w` in `fmt.Errorf` (96): the message is byte-identical
  (`%w` formats as `%v`), and `errors.Unwrap` now returns the cause, so
  a caller's `errors.Is` one or two levels up starts matching where it
  did not. THE TEST where the sentinel matters: a caller that wraps
  once more and compares with `errors.Is` against the original sentinel
  matches after the conversion and did not before (M-R3: the wrapped
  sentinel test), or the stated reason (no caller on the chain compares;
  the grep of the sentinel's uses named). THE EDGE: an `fmt.Errorf`
  whose `%v` operand is NOT an error value (a string, a struct) cannot
  take `%w`; the linter names only error operands, and the lane confirms
  the operand's type before converting.
- `==` AND `!=` TO `errors.Is` (35): the comparison becomes
  wrapping-aware. THE TEST where the sentinel matters: an error wrapped
  one layer (`fmt.Errorf("...: %w", ErrX)`) matches `errors.Is(err,
  ErrX)` after and did not before; or the stated reason (the compared
  error is produced unwrapped at a named line and never wrapped on its
  way). THE EDGE: a comparison against `nil` stays `==` (the linter
  does not flag it); a comparison whose sentinel is a non-comparable
  type is read (errors.Is handles it; `==` would not compile).
- A TYPE ASSERTION TO `errors.As` (30) and the type switch (1): the
  assertion becomes wrapping-aware; the test with a wrapped typed error
  where the typed error matters, or the stated reason.
THE CHAIN RULE: where a wrap site and a comparison site sit on one
chain (the function's `%v` and its caller's `==`), both are converted
in one edit with one test, so the chain's behaviour changes once and
is proven once (the proposal's Open questions name the hazard).

### 3.7 The form of every suppression

Inline, on the reported line, `//nolint:<linter> // <reason>` naming
R-LR and the fact; the guard's regex satisfied by construction; no
em-dash. A `//nolint:errcheck` on a product site is written only where
the error provably has no meaning AND the explicit `_ =` cannot be
written (an expression whose value cannot be assigned: a `go`
statement's call); otherwise `_ =` is the form. A directive that would
hide a finding of another class is a question to the master.

## 4. The zones and their files (from the JSON)

THE ZONE RULINGS (RULING R-LR-7, the four changes' shared ruling, each
carrying it): Z1 is EVERY product file of `internal/server` (the
advice's three patterns and the four others: `handlers.go`, `server.go`,
`spaceicon.go`, `versioning.go`); Z2 is EVERY `_test.go` file of the
package; Z3 includes `internal/commands/full`; Z6 is the top-level
`plugins/**` and `examples/**`, `internal/plugin/**` is Z7; every
unnamed package directory is Z7.

### 4.1 Z1, `internal/server` product files (13 findings, 9 files)

`routes_templates.go` 3 (sqlclosecheck 2, rowserrcheck at `:630`),
`server.go` 2 (errorlint), `routes_storage.go` 2 (sqlclosecheck),
`routes_notify.go` 1, `routes_plugin.go` 1, `routes_tracker.go` 1,
`spaceicon.go` 1, `versioning.go` 1, `tus.go` 1 (rowserrcheck at
`:846`). Keys: `internal/server sqlclosecheck`, `rowserrcheck`,
`errorlint` (shared with Z2).

### 4.2 Z2, `internal/server` test files (301 findings, 49 files)

`it_test.go` 54, `it_orgs_url_test.go` 50, `it_oidc_test.go` 31,
`it_query_test.go` 16, `it_metrics_test.go` 12, `it_chunk_cap_test.go`
9, `it_compression_test.go` 9, `it_tus_test.go` 9, `spec_scenarios_test.go`
8, `it_executor_props_test.go` 6, `it_ui_test.go` 6,
`it_upload_lease_test.go` 6, `it_auth_test.go` 6, `it_live_test.go` 5,
`it_reports_test.go` 5, `it_security_sessions_test.go` 5,
`it_notify_test.go` 5, `it_documents_test.go` 4,
`it_security_headers_test.go` 4, `it_visibility_test.go` 4,
`postgres_test.go` 4, `it_case_layer_test.go` 3, `it_templates_test.go`
3, `it_plugins_test.go` 3; two each: `it_finished_cache_test.go`,
`it_requirements_test.go`, `it_results_tree_test.go`,
`tus_internal_test.go`, `it_defectauto_test.go`, `it_detectors_test.go`,
`it_notify_isolation_test.go`, `it_schedules_test.go`,
`it_snapshot_security_test.go`; one each: `it_auth_pen_test.go`,
`it_casedesc_test.go`, `it_detectors_csp_internal_test.go`,
`it_push_space_test.go`, `it_result_viewer_test.go`,
`it_security_deny_audit_test.go`, `it_verdict_test.go`, `it_mcp_test.go`,
`it_cifeedback_test.go`, `it_remoteimport_stream_test.go`,
`it_case_layer_pentest_test.go`, `it_remoteimport_failure_test.go`,
`it_remoteimport_maxfiles_test.go`, `it_remoteimport_test.go`,
`it_serverless_test.go`, `it_tracker_test.go`. Keys: the three shared
with Z1 and `internal/server bodyclose`, `errcheck`.

### 4.3 Z3, `cmd/testorama`, `internal/commands`, `internal/commands/full` (26 findings, 13 files)

`internal/commands/upload.go` 8 (errorlint), `upload_serverlane_test.go`
4, `internal/commands/tus.go` 2 (the product `bodyclose`), `verbosity_test.go`
2, `cmd/testorama/autodiscovery_e2e_test.go` 2; one each:
`cmd/testorama/e2e_test.go`, `tus_e2e_test.go`, `errors_e2e_test.go`,
`internal/commands/full/serve_tls_test.go`, `full/groups.go`,
`usage_render.go`, `upload_stream_test.go`, `watch.go`. Keys:
`cmd/testorama bodyclose` 2, `errorlint` 3; `internal/commands bodyclose`
4, `errcheck` 1, `errorlint` 14; `internal/commands/full bodyclose` 1,
`errcheck` 1.

### 4.4 Z4, `internal/query`, `internal/snapshot` (51 findings, 21 files)

`internal/query/settings.go` 9, `service.go` 6, `collab.go` 5,
`milestones.go` 4, `requirements_test.go` 3 (HELD),
`internal/snapshot/import.go` 3; two each: `internal/snapshot/import_security_test.go`,
`store.go`, `internal/query/dashboards_test.go`, `readpaths_baseline_test.go`
(HELD), `settings_test.go`, `requirements.go`; one each:
`internal/query/grouping_presets.go`, `rsql_test.go`, `visibility.go`,
`dashboards.go`, `failures_census_plan_test.go` (HELD), `compare.go`,
`failures.go`, `resolve.go`, `results_params.go`. Keys:
`internal/query errcheck` 4, `errorlint` 4, `rowserrcheck` 14,
`sqlclosecheck` 22; `internal/snapshot errcheck` 1, `errorlint` 4,
`sqlclosecheck` 2.

### 4.5 Z5, `internal/triage`, `internal/importfmt` (80 findings, 34 files)

`internal/triage/detector_config.go` 7 (errorlint), `seed_job.go` 5,
`verify.go` 5, `custom_patterns.go` 5, `jsdetector_service_test.go` 4,
`consumer.go` 4, `suggestions_lifecycle_test.go` 4,
`fingerprint_backfill.go` 4, `mutes.go` 3, `case_runs.go` 3,
`pattern_preview.go` 3, `subject_runs.go` 3; two each:
`custom_matcher.go`, `defect_views.go`, `fingerprint_aliases.go`,
`fpolicy.go`, `matcher.go`, `policy.go`, `typed_fingerprints_test.go`,
`defect_merge.go`; one each: `internal/importfmt/parallel_test.go`,
`retry_test.go`, `totalcap_test.go`, `internal/triage/pattern_preview_test.go`,
`detector_fixround_test.go`, `overrides.go`, `plugindetector.go`,
`jsdetector_test.go`, `plugindetector_test.go`, `backfill.go`,
`categories.go`, `custom_backfill.go`, `plugindetector_trigger_test.go`,
`retriage.go`. Keys: `internal/importfmt errcheck` 3;
`internal/triage errcheck` 5, `errorlint` 24, `rowserrcheck` 9,
`sqlclosecheck` 39.

### 4.6 Z6, `examples/**`, `plugins/**` (29 findings, 8 files)

`plugins/examples/ci-feedback/config.go` 9 (errorlint),
`plugins/examples/defect-automation/config.go` 7 (errorlint),
`examples/synthetic/audit/harness.go` 5 (errcheck 2, errorlint 3),
`explain.go` 4 (sqlclosecheck 3, rowserrcheck 1); one each:
`plugins/examples/ci-feedback/client.go`, `main.go`,
`plugins/examples/defect-automation/main.go`, `plugins/examples/email/main.go`.
Keys: seven, all `errorlint` and the two audit files' rows findings.

### 4.7 Z7, the rest (308 findings, 99 files)

Three or more: `internal/auth/middleware_test.go` 17, `oidc_rs.go` 15,
`internal/ingest/service.go` 13, `cmd/devtool/report_test.go` 11,
`internal/auth/oidc.go` 11, `cmd/devtool/examples_test.go` 10,
`internal/ops/gc.go` 10, `internal/tui/pipe_test.go` 9,
`cmd/testorama-srv/startup_test.go` 7, `internal/metrics/query.go` 7,
`internal/orgs/orgs_test.go` 7, `internal/ingest/growth_audit_test.go`
6, `internal/ops/usage.go` 6, `internal/db/backfill_messages.go` 5,
`internal/plugin/process.go` 5, `internal/auth/users_email_test.go` 5,
`internal/plugin/host_test.go` 5, `internal/db/orgs_stamp_test.go` 5
(HELD), `internal/db/upload_registry_index_test.go` 5,
`internal/auth/scope_monotonicity_property_test.go` 4,
`internal/netguard/netguard_test.go` 4, `internal/db/backfill_props_num.go`
4, `internal/db/defects_attach_cost_test.go` 4 (HELD),
`internal/db/readpaths_index_test.go` 4, `internal/ingest/requirements_test.go`
4, `internal/metrics/extract_test.go` 4, `internal/auth/spaces.go` 4,
`internal/ops/quota.go` 4, `internal/auth/pat_test.go` 3,
`internal/db/backfill.go` 3, `internal/ingest/ledger_test.go` 3,
`internal/ingest/profile_harness_test.go` 3 (HELD),
`internal/ops/usage_perf_test.go` 3 (HELD), `internal/reports/synthesize_result_test.go`
3, `internal/config/vars.go` 3, `internal/db/specimen_v2_evidence_test.go`
3, `internal/db/storage_v2_test.go` 3 (LIVE in Z7, not held), `internal/db/milestones.go`
3, `internal/metrics/extract.go` 3. Two each: `internal/auth/auth_pen_test.go`,
`internal/plugin/dispatch_test.go`, `internal/apiversion/apiversion_test.go`,
`internal/ingest/gates.go`, `internal/metrics/parse.go`,
`internal/tracker/plane_test.go`, `internal/auth/sessions.go`,
`internal/db/upgrade_00055_test.go`, `upgrade_00057_test.go`,
`upgrade_00059_test.go`, `internal/ingest/owner_shape_seed_test.go`,
`internal/ingest/service_test.go` (HELD), `internal/metrics/perf_test.go`,
`internal/obs/collector.go`, `internal/ops/ledger_owner_test.go`,
`internal/ops/usage_rollup_test.go` (HELD), `internal/auth/users.go`,
`internal/ingest/repair.go`, `internal/ingest/requirements.go`,
`internal/tracker/plane.go`. One each (40): `cmd/devtool/exec_test.go`,
`internal/config/manager_test.go`, `internal/offline/export.go`,
`internal/plugin/supervise_window_test.go`, `internal/tui/api_v2_test.go`,
`cmd/devtool/main.go`, `cmd/testo-client/thin_test.go`,
`cmd/testorama-srv/srv_test.go`, `internal/config/config.go`,
`internal/config/dir.go`, `internal/ingest/plugin_activation_test.go`,
`internal/links/links_store_test.go`, `internal/orgs/slug_test.go`,
`internal/plugin/dispatch.go`, `internal/plugin/events.go`,
`internal/plugin/host.go`, `internal/plugin/scratch.go`,
`internal/storage/fs_shard_test.go`, `internal/storage/storage_test.go`,
`internal/tracker/client_test.go`, `internal/tracker/def_test.go`,
`internal/db/specimen_message_evidence_test.go`,
`internal/db/upgrade_00058_test.go`, `internal/ingest/att_batch_test.go`,
`internal/ingest/att_explain_test.go`, `internal/ingest/chunk_cap_test.go`,
`internal/ingest/executor_props_test.go`, `internal/ingest/gates_test.go`,
`internal/ingest/labelkinds_test.go`, `internal/ingest/raw_dedupe_test.go`,
`internal/blobledger/blobledger.go`, `internal/case/reconcile.go`,
`internal/ingest/analytics_test.go`, `internal/ingest/casedesc.go`,
`internal/ingest/repair_test.go`, `internal/ingest/retry_parity_test.go`,
`internal/live/finisher.go`, `internal/live/manager.go`,
`internal/live/tail_cursor_test.go`, `internal/tracker/store.go`.
Keys: 44, the largest `internal/auth sqlclosecheck` 7, `errorlint` 31;
`internal/ops sqlclosecheck` 18; `internal/db rowserrcheck` 24,
`sqlclosecheck` 14. The HELD files (nine, 25 findings) are the residue
(task 6).

## 5. The order

THE WAVES: wave 1 Z1 with Z2 (the same package, product and test files,
two lanes in two worktrees), wave 2 Z3 with Z4, wave 3 Z5 with Z6, wave
4 Z7 alone. A zone holds one lane at a time, of any class; this class's
lane on a zone starts when L2's lane has LEFT that zone (the classes
visit a zone in the order L2, L3, L4, L5), so that no resource fix lands
on a line L2 deletes.

THE START, AGAINST THE WORK IN FLIGHT. The product-file findings of a
zone may start once this change's spec review is approved and L2 has
left the zone; no open lane holds a Go product file. A test file the
template fixture holds is NEVER touched while its lane is open: nine
files of this class (25 findings, 4.4 and 4.7) are the residue, paid by
task 6 once the holder lands; `internal/db/storage_v2_test.go` (2
rowserrcheck, 1 sqlclosecheck) is LIVE in Z7, not held: the fixture's
design 10 lists it NOT ROUTED (the internal-test exception), so no
fixture lane edits it (the sonnet review of record, 2026-11-30). The docs page is not touched.

THE BOX. No lint lane starts, not even an inner loop, while a reading
of the template fixture or any measurement holds the box. The race
battery's measurement of `RACE_P` (`fix-race-battery-shape`, design 2)
LANDED on 2026-11-30 at 5, its rule in the justfile, and holds the box
no longer; the same law applies to any measurement that comes. FIRST, the template fixture's readings
(`add-db-template-fixture`, designs 8 and 10: every reading wants a
quiet box, and a leaving reading holds both slots and admits no lane
beside it). The master names the moment wave 1 starts in task 1's note (the sonnet
review of record, 2026-11-30: the old "when the last reading is
recorded" could wait forever, the fixture's readings not begun).

THE SLOT. The lanes' inner loops (`just testf`, the scratch-route lint)
take no race slot but are load (THE BOX, above); a lane's gate takes one;
the master schedules at most two lint lanes, in the Go slot the template
fixture is not using.

## 6. The lane's route to the baseline (the lint gate's design 10, carried)

1. `cp scripts/lint-baseline.txt $TMPDIR/fix-lint-resources-baseline.txt`
   at the lane's start (the committed file as its base; never edited).
2. The fixes, in the lane's worktree, in the close form (3.1).
3. `LINT_BASELINE=$TMPDIR/fix-lint-resources-baseline.txt bash
   scripts/lint-baseline.sh write` on the lane's tree: lowers what the
   lane shrank or emptied, REFUSES a rise or a new key. A refusal here is
   ONE oracle of the close form (a bare `Close` written by mistake is a
   new G104: M-R5); it reads the key's NET, so in a package whose gosec
   key the lane lowers by its defers one bare `Close` written by habit
   raises nothing. The second oracle is the DIFF'S GREP: no ADDED line
   of the lane's diff is a bare `Close` statement, `git diff`'s added
   lines matched against
   `^[[:space:]]*[A-Za-z_.()[\],*]+\.Close\(\)[[:space:]]*(//.*)?$`,
   and against `\{[[:space:]]*[A-Za-z_.()]+\.Close\(\)[[:space:]]*\}` (the
   `t.Cleanup(func() { d.Close() })` form, fourteen sites in design
   3.1); the reviewer re-plants both forms (the sonnet review of
   record, 2026-11-30),
   zero hits, recorded; the reviewer re-plants both forms. The lane answers for
   a refusal, never lowers the copy by hand.
4. The gate: `LINT_BASELINE=$TMPDIR/fix-lint-resources-baseline.txt just check`.
5. THE EVIDENCE: the copy's diff against the committed file, every line a
   lowered count or a dropped key, plus ONE added header line: `write`
   writes `# Regenerated <day> at <sha>: <total> findings in <keys>
   keys.` under the `# Born` line the committed file carries and lacks
   itself (the committed file is the born one: eight header lines and
   193 keys); the note names it as the header, never a rise (its total
   is the lane's own count, below the born 2487). The task note quotes
   the diff with both
   numbers per key, and names the gosec keys lowered by the cross-class
   lines (the 196 G104 that left with their sqlclosecheck or
   errcheck neighbour; the G701, G306 and G301 on shared lines stay L5's) with their class, so L5's lanes read the lowered
   numbers.
6. THE MASTER LOWERS THE COMMITTED FILE at landing (the code by strict
   pathspec, then `write` on the committed tree, the diff read against
   the lane's evidence, the file landed as its own commit, then the
   committed-tree battery).

WHAT A LANE SEES ON THE COMMITTED FILE: red by LOWER WITHOUT LOWERING
from its first fix; the rule working, never a reason to edit the file.

## 7. The oracles (law L4: a gate is proven red under a named mutant)

- M-R1 THE ZONE READS ZERO: the lane's own JSON, grouped by (package
  directory, linter) and filtered to the zone's files, holds zero
  finding of `bodyclose`, `sqlclosecheck`, `rowserrcheck`, `errcheck`
  and `errorlint` in the zone's files (Z1 and Z2 by file; the package's
  keys read zero once both have landed); the copy's keys lowered;
  `write` refused nothing; every sqlclosecheck suppression of the zone
  listed with its line in the note.
- M-R2 THE ERROR PATH, RED FIRST: for every product `rows.Err` check,
  every handled product error and every restored assertion, a test that
  reaches the path is RED on the before tree (the partial result served,
  the error swallowed) and GREEN after; a scratch edit that removes the
  check turns it red again. Where the path is not reachable from a
  test, the stated reason stands in the note with the line.
- M-R3 THE WRAPPING: for an `errors.Is` conversion, a wrapped sentinel
  (one `%w` layer) matches after and did not before; for a `%w`
  conversion where a caller matches, the caller's `errors.Is` matches
  after and did not before; otherwise the stated reason (the grep of
  the sentinel's uses).
- M-R4 THE PRODUCT BODY IS CLOSED: `internal/commands/tus.go:359` and
  `:376`: a test that the upload's response body is closed on the
  success and the error path (the lane names its seam: a recording
  transport, or the package's leak check), red before, green after.
- M-R5 NO RISE, NO BARE `Close`: `write` on the copy refuses nothing,
  and the gosec keys of the zone's packages never ROSE on the copy. The
  refusal reads the key's net, so in a package whose gosec key the lane
  lowers by its defers one bare `Close` written by habit raises
  nothing; the second oracle is the DIFF'S GREP: no ADDED line of the
  lane's diff is a bare `Close` statement, `git diff`'s added lines
  matched against
  `^[[:space:]]*[A-Za-z_.()[\],*]+\.Close\(\)[[:space:]]*(//.*)?$` and
  `\{[[:space:]]*[A-Za-z_.()]+\.Close\(\)[[:space:]]*\}` (both forms),
  zero hits, recorded; the reviewer re-plants both forms. The lane reads the
  gosec keys' numbers before and after on the copy.
- M-R6 THE COMMITTED FILE IS UNCHANGED BY THE LANE: `git status` shows
  it untouched; the gate's verdict line names the copy.
- M-R7 THE GUARD: a scratch void directive in a tracked file of the
  lane's tree fails `scripts/lint-baseline.sh check` before the linter
  runs (the lint gate's M6 on this tree); every directive the lane
  wrote parses (`Report.Warnings` empty).
- M-R8 THE PACKAGE IS GREEN: `just testf '.' ./<package>` for each
  touched package (for `internal/server`, the touched families through
  `just testf`, and the server battery at the landing); the race leg's
  reds read as the sibling changes' BEFORE reds, never silently.

## 8. The review tiers (the advice's row L3)

- THE SPEC REVIEW: sonnet, the class's tier of record (the advice's row
  L3); the fallback reviewer took the brief while the Claude quota was
  out, and the pipeline law's opus is owed on the record for that
  review once the quota returns, 23:00 Europe/Zurich (the same tier
  named in the tasks' head and task 0: opus is the owed confirmation,
  sonnet the tier of record).
- THE CODE REVIEW, per wave: sonnet, fresh context, BY MUTATION: the
  reviewer re-plants M-R2 (removes one `rows.Err` check and one handled
  error: the tests go red) and M-R5 (writes a bare `Close` in a scratch
  copy: the diff's grep names its line, and `write` refuses where the
  package's gosec key was not lowered), and reads every stated reason
  against its line and every sqlclosecheck suppression against its loop. Fix-first verdicts get a fix round.
- A finding a lane reads as a product fault is routed and ruled by the
  owner (BLOCKED with the finding); no tier rules it alone.

## 9. Rulings

- R-LR-1 The close form, split by resource: a rows or a statement is
  deferred right after its error check, or where a defer is wrong closed
  explicitly with the finding suppressed inline with the loop as its
  reason (sqlclosecheck reports every other close of a rows); a body, a
  file or the DB takes `defer x.Close()` where deferral is right, `_ =
  x.Close()` with its reason where the error has no meaning, a checked
  `Close` with a test where it has; never a bare `Close`. The letter:
  `security`'s "Hardened static analysis", the R-L4 clause.
- R-LR-2 `bodyclose`: the body closed right after the request's error
  check, or after its read; a helper may read and close once for a
  suite.
- R-LR-3 `sqlclosecheck`: rows and statements deferred right after
  their error check; where a defer is wrong, the explicit close with its
  inline reason (3.1 (a)); a helper that returns rows documents who
  closes.
- R-LR-4 `rowserrcheck`: the check after the loop, a test where the
  path is reachable, a stated reason where it is not.
- R-LR-5 `errcheck`: handled, or discarded explicitly with the reason;
  a handled product path has a test or a reason.
- R-LR-6 `errorlint`: the three conversions, each with its test or its
  reason; a chain converted in one edit with one test.
- R-LR-7 The zones (the four changes' shared ruling).

## 10. Risks and trade-offs

- A "FIX" THAT CHANGES AN ERROR PATH'S MEANING (the advice's own
  warning): bounded by M-R2 and M-R3 (red first, green after) and by
  the stated reasons the reviewer reads line by line; a partial-answer
  path a caller relies on is routed, not converted.
- A BARE `Close` WRITTEN BY HABIT: bounded by M-R5 (the diff's grep
  names its line; the route refuses the rise where the package's gosec
  key was not lowered) and by the code review's mutant.
- A DISCARDED ROWS CLOSE WITHOUT ITS SUPPRESSION: sqlclosecheck keeps
  the finding (M-R1 reads it on the lane's JSON); the suppression is
  inline, with the loop as its reason, and listed with its line.
- A HELPER RESHAPE THAT MOVES A CLOSE PAST A RETURN: bounded by
  sqlclosecheck's own verdict on the lane's JSON and the package's
  tests; the reshape is taken only where the helper has one caller.
- A TEST THAT CANNOT REACH THE PATH: the stated reason is the honest
  alternative; a reason that says "untestable" without the line's fact
  is a review finding.
- THE Z1 AND Z2 KEYS ARE SHARED: by-file zero per wave, the key's zero
  at the archive.
- A ROLLBACK DISCARDED WHERE THE CALLER NEEDED IT: the two-phase read
  (the proposal's Open questions) before the discard.

## 11. Open questions

None blocking. The product-fault candidates are listed in the proposal
with their files and lines; each is BLOCKED with the finding when a lane
meets it, and routed.
