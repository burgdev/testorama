# Design: fix the lint debt's mechanical class

Advice carried as content: the opus advisor's answer of 2026-11-29
(`openspec/advice/2026-11-29-open-questions.md`), its LINT sections (a),
(b) row L2, (c) and (d), written for the owner's delegation "Keep
finishing all open tasks, use opus advisor if u have questions."
(verbatim). This change is the advice's L2, the first of the four debt
changes the lint gate's design 10 (openspec fix-lint-gate) set the
contract for: the baseline keys ARE the budgets, the lanes copy the file
and lower the copy, the master lowers the committed file at landing.

## 1. Context: the reading this design is written from

THE SOURCE. `$HOME/.tmp-ci/flg-R4.json` is the born reading: the
linter's JSON (`Issues[]` with `FromLinter`, `Pos.Filename`, `Pos.Line`,
`Text`, `SourceLines`) on the tree the baseline was born from, 2487
findings in 193 keys, identical to `scripts/lint-baseline.txt` (born
2026-11-29 at `91c6928c`: a python script over the JSON groups the
issues by (package directory, linter) and finds the same 193 keys and
the same counts; zero differences). Every count in this design is read
from that JSON, never from a log's summary line. A lane re-reads the
lines on ITS OWN tree: `golangci-lint run ./... --output.json.path
$TMPDIR/flm-issues.json` (the lint gate's own run, without the
comparison) and the same grouping, filtered to the zone's files.

THE CLASS. Five linters, 319 findings, 53 keys:

| Linter | Findings | Product | Test | What it reports |
| --- | --- | --- | --- | --- |
| `unused` | 71 | 54 | 17 | a declaration nothing reaches (20 funcs, 24 methods, 10 types, 11 fields, 3 consts, 3 vars) |
| `ineffassign` | 60 | 4 | 56 | a value assigned and never used |
| `staticcheck` | 149 | 55 | 94 | SA 78 (62 dead stores SA4006), QF 45, S 21, ST 5 |
| `govet` | 2 | 0 | 2 | a deprecated `reflect.Ptr` constant, twice in one test file |
| `nolintlint` | 37 | 3 | 34 | a directive without a reason (3) or one that suppresses nothing (34) |

(The `unused` kinds, from the linter's texts: `func` 20 and methods 24
(14 of them `plainBackend`'s), `type` 10, `field` 11, `const` 3, `var`
3: 71.) This design was written
under a measurement: no linter, test or build ran for it; the counts are
the JSON's and the oracles are the lanes' to run.

## 2. The findings by zone (from the JSON)

| Zone | Directories | Findings | Files | Product | Test | `unused` | `ineffassign` | `staticcheck` | `govet` | `nolintlint` | Keys |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Z1 | `internal/server` product files | 11 | 9 | 11 | 0 | 5 | 1 | 5 | 0 | 0 | 3 |
| Z2 | `internal/server` test files | 122 | 31 | 0 | 122 | 7 | 52 | 61 | 2 | 0 | 4 |
| Z3 | `cmd/testorama`, `internal/commands`, `internal/commands/full` | 52 | 15 | 6 | 46 | 7 | 0 | 13 | 0 | 32 | 6 |
| Z4 | `internal/query`, `internal/snapshot` | 20 | 7 | 11 | 9 | 9 | 0 | 11 | 0 | 0 | 3 |
| Z5 | `internal/triage`, `internal/importfmt` | 34 | 22 | 26 | 8 | 10 | 4 | 20 | 0 | 0 | 6 |
| Z6 | `examples/**`, `plugins/**` | 3 | 3 | 2 | 1 | 1 | 0 | 2 | 0 | 0 | 3 |
| Z7 | the rest | 77 | 48 | 60 | 17 | 32 | 3 | 37 | 0 | 5 | 31 |
| All | | 319 | 135 | 116 | 203 | 71 | 60 | 149 | 2 | 37 | 53 |

THE KEYS OF Z1 AND Z2 ARE THE SAME PACKAGE'S: `internal/server unused`
(12), `internal/server ineffassign` (53), `internal/server staticcheck`
(66) and `internal/server govet` (2) count both zones' files, so a key
reads zero on the lane's copy only when BOTH zones have landed (design
6). The oracle that distinguishes them is by FILE: the zone's findings
(the JSON's issues whose `Pos.Filename` is one of the zone's files) read
zero on the lane's own JSON, and the package's keys read zero when the
second of the two lands.

## 3. The lawful fix per finding kind, and its test

### 3.1 `unused`: nothing is deleted before it is classified (RULING R-LM-1)

The advice's sentence, verbatim: "For `unused`, check that nothing is
reached through reflection or plugin glue." The check was done for this
design, and every lane redoes it for its findings. Four classes:

(a) REACHED UNDER A BUILD FLAVOR THE LINTER DOES NOT RUN WITH. The lint
runs `golangci-lint run ./...` under the default build tags on linux.
The `justfile` builds three other flavors: the thin client
(`_build-thin`, `-tags nostyle`, `justfile:152`), the server flavor
(`_build-srv`, `-tags "srv nostyle"`, `justfile:200`) and the
`scripttest` tag of the script engine's testdata. `internal/cli/ui.go`
carries `plainBackend` and its fourteen methods (lines 78 to 104: 15 of
the 71 `unused` findings, all of them product lines in Z7):
under the default tags `styled.go` (`//go:build !nostyle`) constructs
`lipglossBackend` and nothing constructs `plainBackend`; under `nostyle`
`styled_none.go` (`//go:build nostyle`) returns `plainBackend{}` from
`newStyleBackend`, and the thin client and the srv binary link it. THESE
ARE NOT DEAD. THE REMEDY IS THE MOVE (the master's ruling on the spec
review): the family, `ui.go:75` to `:104` with its comment, moves into
`styled_none.go`, the file behind the tag that constructs it; nothing
outside `internal/cli` names the type, and inside it only
`styled_none.go` does (grepped), so the move is a cut and a paste within
the package, the family's imports (`fmt`, `sync`) following it and
`ui.go` keeping both (the interface's own `spinnerLoop` signature and
the plain core use them). WITH THE MOVE one more comment is corrected,
outside the range (the re-review's item): `ui.go:41` to `:44`, the
`styleBackend` interface's doc, says the plain variants live in this
file so the default build keeps its plain path; after the move it reads
that the plain family lives in `styled_none.go` and answers the
`nostyle` build alone, the default build's plain path being
`lipglossBackend` with the profile forced to plain. Under the default tags the moved file is not
compiled, so `unused` never sees the type and the finding never arises;
under `nostyle` `newStyleBackend` constructs it. NO DIRECTIVE IS
WRITTEN. The comment moves CORRECTED: its sentence that the type "backs
the `nostyle` build AND every non-TTY run of the default build" is
false at HEAD (`styled.go:58` to `:64` builds `lipglossBackend` for
every writer, its color profile forced to plain when the gate says no),
and the moved comment names the `nostyle` build alone. THE ORACLE OF THE
REACH (M-M3, unchanged): in a scratch copy, delete `plainBackend` and
run `just build thin`: the build FAILS (`styled_none.go` names the
type), recorded; with the family moved, `just build`, `just build thin`
and `just build srv` build and `just testf '.' ./internal/cli` is
green. WHY THE MOVE AND NOT A DIRECTIVE: the linter has no setting that
sees both tag sets in one run (`run.build-tags` exists and swaps the
blind spot for the other tag set), and a path-wide exclude is forbidden
(SG-1); the move needs neither, and the letter's inline suppression
(the delta) stays the form for a symbol that cannot move. The tree's
other tag families (`srv`: `sqlite_none.go` against `sqlite_driver.go`;
`scripttest`; the platform tags `unix`, `linux`, `darwin`, `windows`,
`cgo`) carry no `unused` finding at the reading; a lane that meets one
stops and names it to the master, who rules the move where the symbol's
whole use is behind the tag, else the inline suppression.

(b) REACHED BY REFLECTION. The product code imports `reflect` in five
files, read for this design: `internal/config/schema.go:115`
(`reflect.TypeOf(fileRoot{})`, a walk of the config root's and its
section structs' `toml` TAGS: a section field is reached by its tag, so
no field of those structs is dead even where Go never reads it);
`internal/server/routes_plugin.go:474` and
`internal/triage/detector_config.go:503` (`reflect.DeepEqual`, no lookup
by name); `internal/script/instrument.go` (a reflect walk over goja's
own AST types) and `internal/script/engine.go:359` (a kind switch over
an exported value); `internal/script/bench/corpus.go` imports no `reflect`
(it loads the fixture corpus as JSON). None of the 71 findings is a
field of the config section structs (the eleven field findings are in
`internal/commands/full/setcmd.go:208`
`setProjectOpts.env`, `internal/importfmt/parallel.go:109`
`fetchResult.skip`, `internal/live/manager.go:129` and `:130`
`activityState.lifecycle` and `.seen`, `internal/ops/retention.go:226`
`ruleAction.matched`, `internal/tui/model.go:416` `.paneH`, and five
test structs: `internal/commands/upload_stream_test.go:40`, `:117` and
`:118`, `internal/query/dashboards_test.go:81`,
`internal/triage/fingerprint_hook_test.go:149`), and none is looked up
by name anywhere. A lane that finds
a struct tag on a field finding (a decoder fills it: a documented knob)
stops and routes it (the proposal's Open questions).

(c) REACHED THROUGH PLUGIN GLUE. Plugins are separate binaries: the
packages under `plugins/**` and `internal/plugin/testplugin` are `main`
packages the host starts with `exec.Command` (`internal/plugin/process.go:120`)
and speaks to over the stdio JSON-RPC wire (`plugins/wire/wire.go`,
`internal/plugin/protocol.go`); the method table is a map of method names
to handler funcs, which the linter sees as uses. There is no in-process
`plugin.Open`, no `go:linkname`, no cgo export comment anywhere in the
tree (grepped). A plugin's `unused` finding is dead inside its own
binary and falls under (d).

(d) DEAD UNDER EVERY FLAVOR: the other 56 findings (39 product, 17
    test). DELETED,
with the declaration's doc comment and anything only it used (the
linter's next run names the newly orphaned; the loop ends when the zone
reads zero). THE READING KEPT, per deletion, in the task note: what the
declaration was for (its comment) and the grep that shows no reference
in any tagged file. Two shapes a lane reads twice before deleting:
- A HELPER WHOSE COMMENT CLAIMS A TEST: `uiBaseCSPWith`
  (`internal/server/routes_ui.go:185`; its comment, line 175, says a
  test pins `uiBaseCSPWith("'self'", "'self'")`, and
  `routes_analytics.go:235` refers to it in a comment). No test names
  it at HEAD (otherwise `unused` would not report it: tests are in the
  analysis). The lane either restores the pin the comment promises (a
  test that the base CSP with two `'self'` sources equals the shipped
  header) or deletes the helper AND the two sentences; which one, it
  records; a parity claim about the shipped CSP with no other test is
  routed, not deleted.
- A FIELD: a field no code reads is a dead knob or a dead counter,
  deleted with its doc line; where the struct is a wire shape (a JSON
  body, a plugin manifest), the field's KEY may be read by the other
  side: the lane greps the web tree and the docs before deleting
  (`importBody`, `routes_settings.go:381`, is read by name only in a
  test's local variable, which is no use).

THE TEST OF A DELETION (M-M1): the package builds and its tests pass
(`just testf '.' ./<package>`; for `internal/server` the families that
name the deleted symbol's file, and the server battery at the master's
landing). No behaviour changes by construction: the linter says nothing
reaches the declaration; the oracle says the package agrees.

### 3.2 `ineffassign` and `staticcheck` SA4006: the dead store (RULING R-LM-3)

56 lines carry both an `ineffassign` and an `SA4006` finding (the same
store, reported by two linters: one edit clears both; one of them,
`internal/server/it_space_icons_test.go:177`, carries two `SA4006`
beside its `ineffassign`), 5 more carry `SA4006` alone (the two `log`
stores of `internal/plugin/dispatch.go:122` and `events.go:94`, and
three in the server tests: `it_serving_cache_test.go:273`, `:299`,
`it_space_icons_test.go:106`), and 4 carry `ineffassign` alone; the
totals 62 and 60 stand. THE FIX: the store whose
value no line reads is removed, or its value is USED where the reading
shows it was meant to be. THE READING, per site: the shape in the tests
(`it_settings_test.go:173`, `:185`, `:199`, `:258`: `st, body = reqGet(...)`
followed by a `body` read and no `st` read, then the next request
overwrites both) is a status the test never asserted. The lane asks
whether the test MEANT to assert it: where the next lines read `body`
and compare it (the request's success is proven by the body), the store
is dropped to `_, body = reqGet(...)`; where nothing proves the status
and the test's claim depends on it (a 200 expected before the body is
parsed), the assertion is RESTORED (`if st != 200 { t.Fatalf(...) }`)
and the test is STRONGER than before: recorded per site, and proven
where restored (M-M4: a scratch edit that makes the handler answer 500
turns the restored assertion red). The four product sites
(`internal/importfmt/listing.go`, `internal/triage/fingerprint_hook.go`,
`internal/ops/gc.go`, `internal/server/routes_snapshot.go:288` with
SA4006 on `name`) and the two `log` stores (`internal/plugin/dispatch.go:122`,
`events.go:94`) are read as product questions first: a value that was
meant to be returned, logged or written, and is not, is a product fault
(BLOCKED with the finding); a value truly overwritten is removed.

### 3.3 `staticcheck`: the quickfixes by hand, the reading kept; the SA findings read first (RULING R-LM-2)

RULING R-LM-2: the class is the LINTER, not the advice's shorthand. The
baseline key is `staticcheck`, and its 149 findings are SA 78, QF 45,
S 21 and ST 5; a lane that paid only "QF and style" would leave 78
findings and a key above zero. All are this class's. By code, from the
JSON:

| Code | n | Zone spread | The fix |
| --- | --- | --- | --- |
| SA4006 | 62 | Z2 56, Z7 4, Z1 1, Z5 1 | the dead store (3.2) |
| QF1001 | 20 | Z7 13, Z1 3, Z5 2, Z2 1, Z3 1 | De Morgan applied by hand: the condition rewritten, the reading kept |
| QF1012 | 11 | Z5 7, Z7 3, Z3 1 | `fmt.Fprintf(w, ...)` for `WriteString(fmt.Sprintf(...))`; the bytes written are identical (a test that captures the output agrees) |
| QF1002, QF1003 | 8 | Z5 2, Z7 2, Z2 2, Z4 2 | a tagged switch on the error or the kind; the branches unchanged |
| QF1008 | 3 | Z1 1, Z5 2 | the embedded field dropped from a selector |
| QF1009 | 2 | Z7 2 | `time.Time.Equal` (a test's two comparisons of times that may carry a monotonic reading: Equal is the truthier comparison; the test is re-run) |
| QF1011 | 1 | Z5 1 | the inferred type omitted |
| S1021 | 10 | Z3 10 (`cmd/testorama/mcp_e2e_test.go`) | the declaration merged with the assignment |
| S1016 | 3 | Z7 3 | a type conversion instead of a field-by-field literal (two struct types with identical fields: the conversion is legal only while they stay identical; the lane confirms) |
| S1011 | 3 | Z7 3 | `append(dst, src...)` for the loop |
| S1017 | 2 | Z5 1, Z7 1 | an unconditional `strings.TrimSuffix` or `TrimPrefix` |
| S1001, S1030, S1039 | 3 | Z7 3 | `copy`, `buf.Bytes()`, the `Sprintf` dropped |
| ST1013 | 3 | Z2 1, Z3 1, Z7 1 | `http.StatusUnauthorized`, `http.StatusBadGateway` for the literals 401 and 502 |
| ST1005 | 2 | Z5 2 (`internal/triage/detector_config.go:207`, one error string) | the error string lower-cased and its punctuation dropped: an ERROR TEXT changes; the lane greps the tests and the web tree for the old text and updates them with it (a test that matched the text is updated, never dropped) |
| SA1019 | 9 | Z4 8 (`internal/query/querycount_test.go`), Z5 1 | deprecations: the counting driver wrapper of the test implements the `Context` variants (`ExecerContext`, `QueryerContext`, `StmtExecContext`, `StmtQueryContext`, `ConnBeginTx`) beside the legacy ones, so database/sql keeps calling the wrapper whichever it prefers (a test that the counters move under both paths); `go/parser.ParseDir` (`internal/triage/jshash_boundary_test.go:41`) becomes the package walk the deprecation names |
| SA4004 | 1 | Z7 (`internal/config/cfgfile/file.go:631`) | the loop that ends at its first turn: a PRODUCT question (the proposal's Open questions); BLOCKED with the finding unless the comment shows the early end is the intent, then the loop is written as the single pass it is |
| SA4001 | 1 | Z4 (`internal/query/service.go:3226`) | `*&x` to `x` |
| SA4010, SA4017, SA4005 | 3 | Z2, Z5, Z6 (tests) | the append's result used or the append dropped; the ignored `Sprintf`'s value used or the call dropped; the ineffective field store removed |
| SA9003 | 1 | Z6 (`plugins/examples/email/render.go:36`) | the empty branch: deleted, or given the body its comment promises (read; a promised behaviour missing is a product fault) |
| SA9009 | 1 | Z7 (`internal/plugin/protocol.go:29`) | a PROSE line the linter reads as an ineffectual directive (`// go:generate renders ...`; the real directive stands at `:33`): the lane rewords the line so it does not start with `go:generate`, never closing the space (that would add a second directive running a command named `renders` and break `go generate`: the sonnet review of record, 2026-11-30); `go generate ./internal/plugin/` in a scratch copy runs once and its diff is empty (mechanical, recorded) or the stale artifacts regenerated and recorded as a change of the protocol reference |

THE READING KEPT: every quickfix applied by hand records the linter's
sentence in the task note with the line, so a reviewer reads what was
changed and why without re-deriving it. THE TEST: the package's tests
pass; where the quickfix touches an output (QF1012, ST1005, ST1013) a
test that captures or matches it agrees; where it touches a comparison
(QF1009), the test is re-run and its reading named.

### 3.4 `govet`: two lines, one file (RULING R-LM-4)

`internal/server/routes_mux_drift_test.go:46` and `:68`: "Constant
reflect.Ptr should be inlined": `reflect.Ptr` is the deprecated alias of
`reflect.Pointer`; the constant is written `reflect.Pointer`. The
drift test's assertion is unchanged.

### 3.5 `nolintlint`: the directives (RULING R-LM-5)

Thirty-one of the 37 are in `cmd/testorama`'s e2e files and are the lint
gate's own legacy (its design 6.1): the dashed and bare directives it
rewrote into the parsed form now PARSE, and they suppress nothing for
`noctx`, because R-L3 takes `noctx` out of `_test.go` files; nolintlint
reports each as "unused for linter noctx": 30 of `cmd/testorama`'s 31
name `noctx` alone, and one (`e2e_test.go:171`, `gosec,noctx` with the
long G204 reason) names `gosec` beside it. THE FIX for the 30: the
directive is DELETED (the line keeps its code; a request in a test
needs no context by the ruling). The multi-liner in `e2e_test.go` and
its sibling `cmd/gendocs-cli/main_test.go:65` (`gosec,noctx`, the
suite's own build) lose their `noctx` half and keep `gosec` with the
reason's G204 part. The count by file: `e2e_test.go` 9,
`autodiscovery_e2e_test.go` 5, `testo_e2e_test.go` 5, `mcp_e2e_test.go`
4, `upload_url_e2e_test.go` 3, `errors_e2e_test.go` 2, `tus_e2e_test.go`
2, `configfile_e2e_test.go` 1, `cmd/gendocs-cli/main_test.go` 1. THE
REST: `internal/ops/jobs_test.go:276` and `:278` (`//nolint:errcheck`, no
reason) and `internal/tui/wire.go:380` (`//nolint:revive`, no reason):
each directive either gets its reason (where the finding it suppresses
is lawful) or goes, and the finding it suppressed, if any, returns to
its class's lane (errcheck: L3's; revive: not enabled in this config,
so the directive suppresses nothing and goes); `internal/commands/discovery.go:77`
(`//nolint:gosec // fixed argv`, unused for gosec) and
`internal/tui/termios_unix.go:20` (`//nolint:gosec` with a reason that
carries an em-dash, unused for gosec): the directive goes, and the lane
reads the linter's JSON on its tree to see whether a gosec finding now
sits on that line or the one next to it (then the directive MOVES to the
reported line with its reason, in the parsed form, the dash replaced by
a colon). THE GUARD:
every directive this change writes, moves or keeps is in the parsed
form, and `scripts/lint-baseline.sh`'s guard (the lint gate's 6.3)
refuses a void one before the linter runs: the lane's gate run is that
oracle (M-M5, the lint gate's M6 re-run on a scratch void directive in
the lane's tree: red, recorded).

### 3.6 The form of every suppression

Inline, on the reported line, `//nolint:<linter> // <reason>`, the
reason naming the ruling (design 10) and the fact; the guard's regex
(`^[a-z0-9_]+(\s*,\s*[a-z0-9_]+)*$` for the linter list) is satisfied by
construction; no em-dash in a reason (the copy law); the reason is a
sentence a reviewer can check (the file and line of the reach, the name
of the flavor). A directive that would hide a finding of another class
is not written: `//nolint:unused` on a symbol another class's lane will
need is a question to the master, not a suppression.

## 4. The zones and their files (from the JSON)

THE ZONE RULINGS (RULING R-LM-6, shared by the four debt changes, each
carrying it in its own design): the advice's Z1 names the patterns
`routes_*`, `middleware_*`, `tus.go`; four other product files of the
package carry findings of the debt (`handlers.go`, `server.go`,
`spaceicon.go`, `versioning.go`), and a product file can belong to no
other zone, so Z1 is EVERY product file of `internal/server`. Z2 is
EVERY `_test.go` file of the package (the advice's `it_*_test.go` and
the seven others: `baseline_db_test.go`, `openapi_test.go`,
`postgres_test.go`, `routes_mux_drift_test.go`, `routes_plugin_gen_test.go`,
`spec_scenarios_test.go`, `tus_internal_test.go`). Z3 includes the
subpackage `internal/commands/full` (a directory under the named one;
its files share the commands' test helpers). Z6 is the top-level
`plugins/**` (the separately built plugin binaries) and `examples/**`;
`internal/plugin/**` (the host core and its test plugin) is Z7, the
rest. Every other package directory not named is Z7.

### 4.1 Z1, `internal/server` product files (11 findings, 9 files)

`routes_snapshot.go` 2 (SA4006 on `name` at `:288`, ineffassign),
`routes_reports.go` 2 (`quote` unused at `:297`, one staticcheck),
`handlers.go` 1, `routes_remoteimport.go` 1, `tus.go` 1,
`routes_oidc.go` 1 (`sameOrigin` unused at `:456`: the superseded
origin check, the proposal's Open questions), `routes_query.go` 1
(`writeListMeta` unused at `:134`), `routes_settings.go` 1 (`importBody`
unused at `:381`), `routes_ui.go` 1 (`uiBaseCSPWith` unused at `:185`).
Keys: `internal/server unused`, `ineffassign`, `staticcheck` (shared
with Z2).

### 4.2 Z2, `internal/server` test files (122 findings, 31 files)

`it_settings_test.go` 24, `it_milestones_api_test.go` 12,
`it_requirements_sources_test.go` 9, `it_space_icons_test.go` 8,
`it_templates_test.go` 8, `it_case_collab_test.go` 6,
`it_requirements_test.go` 6, `it_serving_cache_test.go` 6,
`it_query_test.go` 4, `it_reports_test.go` 4, `it_schedules_test.go` 3,
`routes_mux_drift_test.go` 2 (govet), `it_casedesc_test.go` 2,
`it_dashboards_test.go` 2, `it_gates_test.go` 2,
`it_grouping_presets_test.go` 2, `it_metrics_test.go` 2,
`it_report_settings_test.go` 2, `it_result_viewer_test.go` 2,
`it_snapshot_test.go` 2, `it_users_test.go` 2, `it_visibility_test.go`
2, `it_defectview_s0_test.go` 2 (`s0ConfirmDefect`, `s0ConfirmSuggResult`
unused), `it_defect_issues_test.go` 1, `it_live_test.go` 1,
`it_query_live_gaps_test.go` 1, `it_remoteimport_test.go` 1,
`it_results_tree_test.go` 1, `it_conservation_test.go` 1 (`attempt`
unused), `it_plugin_detectors_test.go` 1 (`bootDetPluginEnv` unused),
`it_tus_test.go` 1 (`strconvParse` unused). Keys: the three shared with
Z1 and `internal/server govet`.

### 4.3 Z3, `cmd/testorama`, `internal/commands`, `internal/commands/full` (52 findings, 15 files)

`cmd/testorama/mcp_e2e_test.go` 14, `e2e_test.go` 9,
`autodiscovery_e2e_test.go` 5, `testo_e2e_test.go` 5,
`upload_url_e2e_test.go` 5, `errors_e2e_test.go` 2, `tus_e2e_test.go`
2, `configfile_e2e_test.go` 1; `internal/commands/upload_stream_test.go`
3 (three unused fields: `noLeaseMux`, `estimates`, `progress`),
`discovery.go` 1, `tus.go` 1, `watch.go` 1 (`(*agent).finish` unused at
`:926`), `full/aliases.go` 1 (`newClient` unused), `full/mcp.go` 1
(`firstNonEmptyStr` unused), `full/setcmd.go` 1 (`env` field unused).
Keys: `cmd/testorama nolintlint` 31, `cmd/testorama staticcheck` 12,
`internal/commands nolintlint` 1, `staticcheck` 1, `unused` 4,
`internal/commands/full unused` 3.

### 4.4 Z4, `internal/query`, `internal/snapshot` (20 findings, 7 files)

`internal/query/querycount_test.go` 8 (SA1019; HELD by the template
fixture's lane 3 while that lane is open: the residue),
`internal/query/service.go` 7 (`pageInfo`, `pageLinks`, `envelope`,
`listEnvelope`, `boolInt` unused, two staticcheck), `compare.go` 1,
`dashboards_test.go` 1, `hiding.go` 1 (`hiddenRunFragment` unused),
`requirements.go` 1 (`reqLinkSourceVocab` unused),
`internal/snapshot/import.go` 1 (`globalSections` unused). Keys:
`internal/query unused` 8, `staticcheck` 11; `internal/snapshot unused` 1.

### 4.5 Z5, `internal/triage`, `internal/importfmt` (34 findings, 22 files)

`internal/triage/defect_issues.go` 7, `detector_config.go` 3 (two
ST1005 on one error string, one staticcheck), `internal/importfmt/pluginadapt_test.go`
3, `pluginadapt.go` 2, `ziprange_test.go` 2 (`zeroAt` unused and its
`ReadAt`); one each: `internal/importfmt/adversarial_test.go`,
`listing.go`, `ziprange.go`, `importfmt.go` (`reasonAttachmentGate`
unused), `location.go` (`maxOf` unused), `parallel.go` (`skip` field
unused); `internal/triage/fingerprint_hook.go`, `defects.go`,
`fingerprint.go`, `fpolicy_read.go`, `jshash_boundary_test.go` (SA1019),
`service.go`, `suggestions_runscope.go`, `breaker.go` (`breakerCooldown`
unused), `fingerprint_hook_test.go` (`release` field unused),
`suggestions_lifecycle.go` (`suggestionQuietCount` unused), `verify.go`
(`scopesByDefect` unused). Keys: `internal/importfmt ineffassign` 3,
`staticcheck` 5, `unused` 5; `internal/triage ineffassign` 1,
`staticcheck` 15, `unused` 5.

### 4.6 Z6, `examples/**`, `plugins/**` (3 findings, 3 files)

`plugins/examples/defect-automation/engine_test.go` 1 (SA4005),
`plugins/examples/defect-automation/config.go` 1 (`sortedProjectIDs`
unused: the ci-feedback plugin has its own, used), `plugins/examples/email/render.go`
1 (SA9003). Keys: `plugins/examples/defect-automation staticcheck` 1,
`unused` 1; `plugins/examples/email staticcheck` 1.

### 4.7 Z7, the rest (77 findings, 48 files)

`internal/cli/ui.go` 15 (the `plainBackend` family: moved, 3.1(a)),
`internal/plugin/hooks.go` 3, `internal/reports/shell.go` 3,
`internal/reports/synthesize.go` 3 (`suiteGroupChain`, `convertSteps`
unused), `internal/live/manager.go` 3 (`lifecycle`, `seen` fields and
`evt` type unused), `internal/db/orgs_stamp_test.go` 2 (HELD by the
template fixture's lane 3: the residue), `internal/ids/sequencer_pentest_test.go`
2, `internal/ops/jobs_test.go` 2 (nolintlint; HELD by the template
fixture's lane 3: the residue), `internal/auth/ratelimit_test.go`
2, `internal/tui/render.go` 2, `internal/config/cfgfile/file_test.go` 2
(`useConfigFile`, `fullFile` unused), `internal/tui/model.go` 2
(`paneH` unused, `applySearch` unused); one each: `cmd/devtool/delegates.go`
(`planCommon`), `cmd/devtool/exec.go` (`runNative`), `cmd/gendocs-cli/main_test.go`
(nolintlint), `internal/tui/termios_unix.go` (nolintlint),
`internal/tui/wire.go` (nolintlint), `internal/auth/oidc.go`,
`internal/auth/scope.go`, `internal/auth/middleware.go` (`hexVal` unused:
the tui has its own `hexVal`), `internal/cli/progressbar.go`,
`internal/cli/progressbar_test.go`, `internal/config/cfgfile/file.go`
(SA4004, a product question), `internal/config/settings.go`,
`internal/config/manager.go` (`bootCriticalKeys` unused),
`internal/ingest/service.go`, `internal/mcp/hosted_test.go`,
`internal/metrics/query.go`, `internal/model/ids_test.go`,
`internal/model/milestones.go`, `internal/model/model.go`,
`internal/model/proptypes.go`, `internal/notify/router_test.go`,
`internal/notify/validate.go`, `internal/offline/export_breakout_test.go`,
`internal/orgs/settings.go`, `internal/ops/gc.go`, `internal/ops/retention.go`
(`matched` unused), `internal/plugin/dispatch.go`, `internal/plugin/events.go`,
`internal/plugin/protocol.go` (SA9009), `internal/plugin/token.go`,
`internal/reports/conformance_attachments_test.go` (`contextsOf`
unused), `internal/tui/api.go`, `internal/tui/highlight.go`,
`internal/tui/keys.go` (`isBack` unused), `internal/tui/steps.go`
(`toggleAt` unused), `internal/tui/view.go`. Keys: 31, the largest
`internal/tui unused` 4, `staticcheck` 5; `internal/cli unused` 15.

## 5. The order

THE WAVES (the advice's (d), two zones at a time, file-disjoint, in its
order): wave 1 Z1 and Z2 (the same package, product and test files:
file-disjoint by construction, two lanes, each building and testing the
package in its own worktree); wave 2 Z3 and Z4; wave 3 Z5 and Z6; wave 4
Z7 alone. A zone holds one lane at a time, of any class; the classes
visit a zone in the order L2, L3, L4, L5, so this change's lane on a zone
is the first there, and its landing frees the zone for L3.

THE START, AGAINST THE WORK IN FLIGHT. The product-file findings of
every zone may start once this change's spec review is approved: no open
lane holds a Go product file (`fix-race-battery-shape` holds the
`justfile` and `scripts/test-heavy.txt`; `fix-load-class-reds` holds
three test files that carry no finding; the web changes hold web spec
files, not Go files; `add-db-template-fixture` holds `*_test.go` files
only). A test file the template fixture holds is NEVER touched while its
lane is open: three files of this class (12 findings: 4.4 and 4.7) are
the residue, paid by task 6 once the holder lands. The docs page is not
touched by this change.

THE BOX. The box is under two measurements, and no lint lane starts, not
even an inner loop, while either holds it. FIRST, the race battery's
measurement of `RACE_P` (`fix-race-battery-shape`, design 2, task 2: two
series of sweeps at the candidate parallelisms, each wanting a quiet box
with the load average read before and after), which LANDED on
2026-11-30 (`RACE_P` 5, its rule in the justfile) and holds the box no
longer; the same law applies to any measurement that comes. SECOND, the template fixture's readings
(`add-db-template-fixture`, designs 8 and 10: every reading wants a
quiet box, and a leaving reading holds both slots and admits no lane
beside it). The master names the moment wave 1 starts in task 1's note: no lane
starts while a reading of the fixture or any measurement holds the box
(the sonnet review of record, 2026-11-30: the old "when the last reading
is recorded" could wait forever, the fixture's readings not begun).

PRODUCT BEFORE TESTS. Within a zone that holds both (Z3 to Z7) the
product files are fixed before the test files, so a test file's reading
meets the product code it ships with (task 4 orders Z7 so: 60 product
findings and 17 test ones in one lane).

THE SLOT. The lanes' inner loops (`just testf`, the scratch-route lint)
take no race slot but are load (THE BOX, above); a lane's gate (`just
check`) takes one; the master schedules two lint lanes at most, in the
Go slot the template fixture is not using (the ledger's item 7).

## 6. The lane's route to the baseline (the lint gate's design 10, carried)

1. `cp scripts/lint-baseline.txt $TMPDIR/fix-lint-mechanical-baseline.txt`
   at the lane's start (the committed file as the lane's base is
   committed, never edited).
2. The fixes, in the lane's worktree.
3. `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline.txt bash
   scripts/lint-baseline.sh write` on the lane's tree: the copy's keys
   this class shrank are lowered, the emptied ones dropped; a RISE or a
   NEW KEY refuses the write and the lane answers for it (a finding it
   added, or a directive that stopped suppressing).
4. The gate: `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline.txt just check`
   reads the lint leg against the copy; its race leg's reds are the
   sibling changes' BEFORE reds, read so.
5. THE EVIDENCE: `diff scripts/lint-baseline.txt $TMPDIR/fix-lint-mechanical-baseline.txt`:
   every line a lowered count or a dropped key, plus ONE added header
   line: `write` writes `# Regenerated <day> at <sha>: <total> findings
   in <keys> keys.` under the `# Born` line the committed file carries
   and lacks itself (the committed file is the born one: eight header
   lines and 193 keys); the note names it as the header, never a rise
   (its total is the lane's own count, below the born 2487). The task
   note quotes the diff with both numbers per key. A line that rose is a
   rise the lane answers for; a line of another class lowered is a
   cross-class line (design 6
   below) and is quoted with its class named.
6. THE MASTER LOWERS THE COMMITTED FILE at landing: the code lands by
   strict pathspec, then `bash scripts/lint-baseline.sh write` on the
   committed tree (never a lane's copy), the file's diff read against
   the lane's evidence (the same keys, the same numbers, plus nothing
   but the header line's own day and sha), the file landed as its own
   commit, then the committed-tree battery.

WHAT A LANE SEES ON THE COMMITTED FILE: `just lint` against the
committed file is RED by LOWER WITHOUT LOWERING from the moment a fix is
in the lane's tree: that is the rule working (the lint gate's design
4.2), never a reason to edit the committed file.

THE CROSS-CLASS LINES. 7 of L5's gosec findings sit on this class's
lines (4 G204 beside a nolintlint directive the lane deletes, 2 G104 and
1 G107 beside one): deleting the directive does not by itself remove the
gosec finding (it was unused: nothing was suppressed); a line this
class's edit changes so that the gosec finding leaves lowers the gosec
key on the lane's copy too: the evidence quotes it with its class
named, and L5's lane reads the lowered number at its start. The
`ineffassign` and SA4006 pairs (56 lines) are one edit each, two keys.

## 7. The oracles (law L4: a gate is proven red under a named mutant)

- M-M1 THE DELETION: the package builds and its tests pass after every
  deletion (`just testf '.' ./<package>`; `internal/server`: the
  families of the touched files, and the server battery at the landing).
  BEFORE: the finding on its line (the JSON). A deletion that breaks a
  build or a test was not dead: restored, and the reach named.
- M-M2 THE ZONE READS ZERO: the lane's own JSON (`--output.json.path`),
  grouped by (package directory, linter) and filtered to the zone's
  files, holds zero finding of `unused`, `ineffassign`, `staticcheck`,
  `govet` and `nolintlint` in the zone's files (Z1 and Z2: by file; the
  package's keys read zero when both have landed). The copy's keys of
  the zone's packages read their lowered numbers, and `write` refused
  nothing.
- M-M3 THE REACH UNDER THE FLAVOR (the proof of the `plainBackend`
  move): a scratch copy with `plainBackend` deleted fails
  `just build thin` (the compile error naming `styled_none.go`),
  recorded; the lane's tree builds `just build`, `just build thin` and
  `just build srv` with the family moved, `just testf '.' ./internal/cli`
  is green, and the lane's own JSON holds no `unused` finding in
  `internal/cli` and the package no directive. The mutant is the
  deletion the advice warned about, red.
- M-M4 THE RESTORED ASSERTION (where a dead store was an unasserted
  status the test's claim depends on): a scratch edit that makes the
  handler answer the wrong status turns the restored assertion red,
  recorded; without the restoration the same edit leaves the test green
  (the BEFORE, recorded).
- M-M5 THE DIRECTIVE GUARD: a scratch void directive (the dashed form,
  inside backticks in the task note, never on a line of its own) planted
  in a tracked file of the lane's tree fails `scripts/lint-baseline.sh check`
  before the linter runs, naming file and line (the lint gate's M6 on
  this change's tree); removed, the guard passes; every directive the
  lane wrote parses (no "unknown linters" warning in the linter's
  output, `Report.Warnings` empty).
- M-M6 THE COMMITTED FILE IS UNCHANGED BY THE LANE: `git status` shows
  `scripts/lint-baseline.txt` untouched in the lane's tree, and the
  lane's gate read the copy (its verdict line names
  `$TMPDIR/fix-lint-mechanical-baseline.txt`).
- M-M7 THE OUTPUT-BEARING QUICKFIXES: for QF1012, ST1005 and ST1013 the
  test that captures or matches the output (existing or added) agrees
  before and after; the ST1005 error text's old spelling is grepped to
  zero in the tests and the web tree, or the matches are updated with
  it (a grep, zero misses).

## 8. The review tiers (the advice's row L2)

- THE SPEC REVIEW: sonnet, the class's tier of record (the advice's row
  L2); the fallback reviewer took the brief while the Claude quota was
  out, and the pipeline law's opus is owed on the record for that
  review once the quota returns, 23:00 Europe/Zurich (the same tier
  named in the tasks' head and task 0: opus is the owed confirmation,
  sonnet the tier of record).
- THE CODE REVIEW, per wave: sonnet, fresh context, by mutation over
  M-M1 to M-M7: the reviewer re-plants at least M-M3 (the deletion of
  `plainBackend`) and M-M5 (the void directive) and reads the evidence
  diff line by line against the zone's JSON. Fix-first verdicts get a
  fix round.
- A finding a lane reads as a product fault is routed to the master and
  ruled by the owner (BLOCKED with the finding); no tier rules it alone.

## 9. Rulings

- R-LM-1 `unused`: nothing is deleted before it is classified (build
  flavor, reflection, plugin glue, dead); a symbol reached under a build
  flavor the linter does not run with is MOVED into the file behind that
  tag where its whole use is there (the `plainBackend` family into
  `styled_none.go`, the master's ruling), so the finding never arises,
  else suppressed inline with the flavor and the reaching file named;
  proven by that flavor's build either way (M-M3). The letter:
  `ci-release`'s "The lint gate is honest" (the delta) carries the
  suppression's form.
- R-LM-2 The class is the linter: every `staticcheck` finding is this
  class's, SA included; the SA findings beyond the dead stores are read
  one by one before they are touched.
- R-LM-3 A dead store is removed, or its value is used where the reading
  shows it was meant to be; a test's unasserted status its claim depends
  on is restored and proven by a mutant.
- R-LM-4 `govet`'s two lines: the deprecated constant's modern name.
- R-LM-5 `nolintlint`: a directive that suppresses nothing goes; one
  without a reason gets it or goes; one whose finding moved follows the
  finding to its reported line, in the parsed form.
- R-LM-6 The zones: Z1 is every product file of `internal/server`, Z2
  every test file of it, Z3 includes `internal/commands/full`, Z6 is
  the top-level `plugins/**` and `examples/**`, `internal/plugin/**` is
  Z7.

## 10. Risks and trade-offs

- A DELETION THAT WAS REACHED: bounded by the classification (3.1) and
  by M-M1 and M-M3; the one family the reading found is named, and the
  flavors' builds are the oracle for the next one.
- A MOVE THAT BREAKS THE DEFAULT BUILD OR A FLAVOR: bounded by M-M3's
  three builds and the package's tests; the family's only namer is
  `styled_none.go` (grepped), and `ui.go` keeps the imports it still
  uses.
- A QUICKFIX THAT CHANGES BYTES: bounded by M-M7 for the output-bearing
  codes; the others are syntactic by the linter's own definition.
- A RESTORED ASSERTION THAT MAKES A TEST RED: the test was claiming
  something it never checked; the red is a finding (a product fault or a
  stale test), routed, never silenced by dropping the assertion again.
- A DIRECTIVE DELETED WHOSE FINDING MOVED: bounded by the lane's own
  JSON after the edit (3.5) and by `write`'s refusal of a rise.
- THE Z1 AND Z2 KEYS ARE SHARED: a key reads zero only when both land;
  the by-file oracle (M-M2) is the one a wave reads, the key's zero the
  one the archive reads.
- THE EM-DASH IN A REASON: the copy law and the guard together; a
  reason is a sentence, written with commas, colons and parentheses.

## 11. Open questions

None blocking. The product-fault candidates are listed in the proposal
with their files and lines; each is BLOCKED with the finding when a lane
meets it, and routed.
