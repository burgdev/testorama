# Fix the lint debt's resource class: bodies closed, rows closed, rows.Err checked, errors handled, errors wrapped

## Why

THE OWNER'S DELEGATION, verbatim: "Keep finishing all open tasks, use
opus advisor if u have questions." The advice it bought
(`openspec/advice/2026-11-29-open-questions.md`, the LINT section) rules
this change as its L3, verbatim: "L3 `fix-lint-resources` (bodyclose,
sqlclosecheck, rowserrcheck, errcheck, errorlint): sonnet by mutation.
errcheck and errorlint change error paths, so each changed path needs a
test or a stated reason." And its (d): "Per-package budgets: the
baseline keys ARE the budgets. Each lane takes a zone of package
directories and drives its keys to zero. File-disjoint zones, two at a
time."

THE MEASURED DEBT, this class. The born reading
(`$HOME/.tmp-ci/flg-R4.json`: 2487 findings in 193 keys, identical to
the committed `scripts/lint-baseline.txt`, born 2026-11-29 at
`91c6928c`) holds 808 findings of this class in 75 keys, 32.5 percent of
the debt, the largest class after gosec: `bodyclose` 269, `sqlclosecheck`
153, `rowserrcheck` 116, `errcheck` 108, `errorlint` 162. Product code
carries 281, test code 527. By zone (design 2 has the table with every
file):

| Zone | Directories | Findings | Files | Product | Test | Keys |
| --- | --- | --- | --- | --- | --- | --- |
| Z1 | `internal/server` product files | 13 | 9 | 13 | 0 | 3 (shared with Z2) |
| Z2 | `internal/server` test files | 301 | 49 | 0 | 301 | 5 (3 shared with Z1) |
| Z3 | `cmd/testorama`, `internal/commands`, `internal/commands/full` | 26 | 13 | 13 | 13 | 7 |
| Z4 | `internal/query`, `internal/snapshot` | 51 | 21 | 38 | 13 | 7 |
| Z5 | `internal/triage`, `internal/importfmt` | 80 | 34 | 62 | 18 | 5 |
| Z6 | `examples/**`, `plugins/**` | 29 | 8 | 29 | 0 | 7 |
| Z7 | the rest | 308 | 99 | 126 | 182 | 44 |

WHAT THE CLASS MEANS. These five linters report a resource or an error
path a reader cannot fix without touching what the program does on a
failure: a response body never closed (`bodyclose`, 267 of 269 in test
helpers), a `sql.Rows` or statement not closed or not deferred
(`sqlclosecheck`, 121 in product code), a `rows.Err` never checked after
a loop (`rowserrcheck`, 28 product), an error value discarded (`errcheck`,
19 product: ten bare rollbacks and two deferred ones, two unchecked
writes, an unchecked
`fmt.Sscanf`, an unchecked process-group kill, two unchecked waits on a
test server, an unchecked internal query reporter), and an error
compared or wrapped the way that fails on a wrapped error (`errorlint`,
111 product; over all its 162 findings: 96 `%v` that should be `%w`, 30
type assertions that should be `errors.As`, 35 comparisons that should
be `errors.Is`, one type switch). THE CLASS IS THE LINTER'S NAME in the
baseline, and the lines are shared: 198 lines carry a finding of this
class and a gosec finding (G104 beside 106 sqlclosecheck and 90 errcheck
lines; G306, G301 or G701 beside the other two), so this
class's fixes lower gosec's keys too (design 6), and this class writes
no form gosec reports (RULING R-LR-1, the close form).

WHY SECOND. After L2 the dead code and the dead stores are gone, so no
resource fix lands on a line L2 deletes; the classes that follow (L4
context, L5 gosec) meet a tree where every `Close` on this class's lines is written in a
form G104 does not report: this class removes the gosec findings on its
198 shared lines (the 196 G104 leave with this class; the 2 G701, 8 G306
and 7 G301 on shared lines stay L5's: a `rows.Err` check clears no taint
finding) before L5's lanes start, and the
330 bare closes on no line of this class are L5's, under the same form
(design 1 and 6). The advice's (a) rules the file: "Only the
master regenerates the baseline, and only downward, at landing. Lanes
never edit it."

## What changes

1. THE CLASS'S FINDINGS ARE DRIVEN TO ZERO IN ITS ZONES, Z1 to Z7, each
   finding FIXED, or SUPPRESSED where lawful inline on the offending line
   in the parsed form `//nolint:<linter> // <reason>` naming the reason.
   No path-wide exclude is added; the `std-error-handling` preset (R-L4)
   stays as it is.
2. THE CLOSE FORM (RULING R-LR-1, design 3.1), split by resource. (a) A
   `sql.Rows` or a `sql.Stmt`: `defer x.Close()` right after the error
   check is the one form the gate accepts (sqlclosecheck reports every
   other `Close` of a rows or a statement, whatever becomes of the
   error, as "Close should use defer"); where a defer is wrong (a close
   inside a loop, a close before a return the function repeats) the
   close is explicit, `_ = rows.Close()`, and the finding is suppressed
   on that line in the parsed form with the loop as its reason, lawful
   under SG-1, counted among the change's suppressions and listed with
   its line in the evidence. (b) A response body, a file, the DB:
   `defer x.Close()` where deferral is right (a DeferStmt: gosec's
   G104, an expression-statement rule, does not report it, and errcheck's
   preset does not report `Close`), or `_ = x.Close()` at a point where
   the error has no meaning (a read-side close), with its reason, or a
   CHECKED `Close` where the error has meaning (a written file, a flushed
   encoder, a written body), with a test. A bare `x.Close()` is never
   written: it is G104's shape, and the route's `write` would refuse the
   rise.
3. THE ERROR PATHS (RULINGS R-LR-4 to R-LR-6, design 3.3 to 3.5): every
   `rows.Err` check, every handled error and every `errors.Is`,
   `errors.As` or `%w` conversion is a changed error path; each has a
   TEST (red on the before tree where the path is reachable: a context
   cancelled mid-iteration, a failing write, a sentinel wrapped one layer)
   or a STATED REASON in the task note (why the path cannot be reached
   from the test, or why no caller matches the sentinel).
4. THE LANE'S ROUTE TO THE BASELINE (the lint gate's design 10): the lane
   copies the committed file to
   `$TMPDIR/fix-lint-resources-baseline.txt`, lowers the copy with
   `write` on its working tree, reads its lint leg against the copy, and
   the copy's diff is its evidence; the committed file is never edited by
   a lane; the master lowers it at landing.
5. THE LETTER (design 8): `security`'s "Hardened static analysis" is
   modified in its R-L4 clause: the preset's known cost (an unchecked
   `Close` on a written resource is not reported) is paid by the code and
   by gosec's G104, which stays on: a `Close` on a written resource SHALL
   be checked, a `Close` on a resource that was only read SHALL be
   deferred or, where a defer is wrong, closed explicitly with the error
   discarded and the linter's finding suppressed inline with that
   reason, and a bare `Close` statement
   SHALL NOT be written. `ci-release` carries no delta.

THE ORDER (design 5): the classes walk L2, L3, L4, L5; within a class the
zones in the advice's order, two at a time, file-disjoint: wave 1 Z1 with
Z2, wave 2 Z3 with Z4, wave 3 Z5 with Z6, wave 4 Z7 alone. A zone holds
one lane at a time, of any class; this class's lane on a zone starts when
L2's lane has left it.

## Capabilities

### Modified capabilities

- `security`: "Hardened static analysis" is modified in its R-L4 clause
  (the `std-error-handling` preset's known cost is closed by the close
  form, split by resource: a written resource's `Close` is checked, a
  read resource's is deferred, or where a defer is wrong closed
  explicitly with its finding suppressed inline with its reason, a bare
  `Close` is never written), with one scenario. The delta's text stands on the
  letter `fix-lint-gate` leaves at its archive, carried whole.

### New capabilities

None.

`ci-release` carries no delta: neither of the lint gate's two
requirements changes its letter for this class (the debt list's
requirement already names this change as one of the four that empty it).
The validator under `--strict` refuses a change without a delta; the one
this change carries is the letter its class truly changes.

## Impact

The files, by zone, read from the JSON (the count is this class's
findings in the file; design 4 carries the per-linter split and the
single-finding files):

- Z1 (13 findings, 9 product files): `internal/server/routes_templates.go`
  3 (a `rows.Err` at `:630` and two unclosed rows sets), `server.go` 2
  (two `%v` that become `%w`), `routes_storage.go` 2 (sqlclosecheck),
  and one each in `routes_notify.go`, `routes_plugin.go`,
  `routes_tracker.go`, `spaceicon.go`, `versioning.go`, `tus.go` (a
  `rows.Err` at `:846`).
- Z2 (301 findings, 49 test files): `it_test.go` 54 and
  `it_orgs_url_test.go` 50 (unclosed bodies in the two suites' request
  helpers), `it_oidc_test.go` 31, `it_query_test.go` 16,
  `it_metrics_test.go` 12, `it_chunk_cap_test.go` 9,
  `it_compression_test.go` 9, `it_tus_test.go` 9, `spec_scenarios_test.go`
  8, and forty more files with one to six each (design 4.2).
- Z3 (26 findings, 13 files): `internal/commands/upload.go` 8 (errorlint),
  `upload_serverlane_test.go` 4, `internal/commands/tus.go` 2 (the two
  product `bodyclose` sites, `:359` and `:376`), `verbosity_test.go` 2,
  `cmd/testorama/autodiscovery_e2e_test.go` 2, and eight files with one
  each.
- Z4 (51 findings, 21 files): `internal/query/settings.go` 9,
  `service.go` 6, `collab.go` 5, `milestones.go` 4,
  `requirements_test.go` 3 (HELD), `internal/snapshot/import.go` 3, and
  fifteen files with one or two each (design 4.4).
- Z5 (80 findings, 34 files): `internal/triage/detector_config.go` 7
  (errorlint), `seed_job.go` 5, `verify.go` 5, `custom_patterns.go` 5,
  `jsdetector_service_test.go` 4, `consumer.go` 4,
  `suggestions_lifecycle_test.go` 4, `fingerprint_backfill.go` 4, and
  twenty-six more files with one to three each (design 4.5).
- Z6 (29 findings, 8 files): `plugins/examples/ci-feedback/config.go` 9
  (errorlint), `plugins/examples/defect-automation/config.go` 7,
  `examples/synthetic/audit/harness.go` 5, `explain.go` 4, and four
  files with one each.
- Z7 (308 findings, 99 files): `internal/auth/middleware_test.go` 17
  (bodies), `internal/auth/oidc_rs.go` 15 and `oidc.go` 11 (errorlint),
  `internal/ingest/service.go` 13, `cmd/devtool/report_test.go` 11,
  `cmd/devtool/examples_test.go` 10, `internal/ops/gc.go` 10,
  `internal/tui/pipe_test.go` 9, `cmd/testorama-srv/startup_test.go` 7,
  `internal/metrics/query.go` 7, `internal/orgs/orgs_test.go` 7, and
  eighty-eight more files with one to six each (design 4.7).

- No migration, no API change. An error path that becomes reachable (a
  `rows.Err` now checked, an error now returned instead of discarded)
  changes what the program does on a failure BY DESIGN, and each is
  named with its test or its reason; the findings that could read as a
  product fault are named (Open questions).
- Zones: disjoint from every other open change's files except the test
  files `add-db-template-fixture` holds (25 findings in nine files: the
  residue, tasks 6).
- The docs: no paragraph is owed (the strategy page's section already
  names this change).

## Open questions

None at spec time. THE LAW FOR A PRODUCT FAULT: a finding whose fix
would change what the program does on a path that MATTERS to a user is
not fixed by a sonnet lane alone; the lane stops at that finding, writes
it in its task note as BLOCKED with the finding, and the master routes
it; the key keeps that finding until the routed fix lands. The reading
names the candidates:

- A `rows.Err` check on a read whose partial result today is SERVED
  (a loop that returns what it collected before the error): after the
  check the read FAILS where it used to answer partially. Each product
  site (28) is read for this; a partial-answer path a user relies on is
  a product fault.
- The twelve `tx.Rollback` sites of the backfills and their kin, errcheck
  (`internal/db/backfill.go:160`, `:174`; `backfill_messages.go:149`,
  `:163`, `:177`, `:189`; `backfill_props_num.go:131`, `:144`, `:153`;
  `internal/ingest/service.go:3065`: ten bare calls on an error path;
  `internal/ops/gc.go:781` and `internal/snapshot/import.go:204`: two
  `defer`s): a rollback's error after a failed statement adds nothing
  to the error returned, so the discard is explicit with that reason; a
  rollback whose error the caller NEEDS (a two-phase commit's) is a
  product question.
- `killProcessGroup` (`internal/plugin/process.go:160`): the kill's
  error is unchecked on the plugin host's stop path; it is handled and
  tested, and if the handling shows a stop that silently leaks a
  process group today, that is a product fault routed with it.
- `s.internalQ(err)` (`internal/query/grouping_presets.go:226`): an
  internal-query reporter whose error is unchecked; the reporter's
  contract is read before it is changed.
- The `%v` to `%w` conversions where a caller compares the returned
  error with `==` today (the two findings on one chain): converting the
  wrap without the comparison changes which callers match. The lane
  converts both on one chain in one edit, with the test of design 3.5.

## Follow-ups to ledger

- THE HELD FILES: 28 of this class's findings sit in test files the
  template fixture's lanes hold (design 5); they are task 6's, paid when
  the holder lands.
- THE PRESET'S WIDTH (R-L4): after L5 pays G104's remaining sites the
  master may re-read whether `std-error-handling` still excludes
  anything the tree writes; narrowing it would be a MODIFIED "Hardened
  static analysis" with its count. Not this change's.
- THE TEST HELPERS' SHAPE: the two server suites' request helpers
  (`reqGet`, `reqDo` and their kin) close 232 bodies one line at a time
  in Z2; a helper that reads and closes in one place is the better
  shape, and Z2's lane may take it where the helper is the only
  borrower (its tests then need no edit); recorded in the task note,
  never a refactor beyond the close.
