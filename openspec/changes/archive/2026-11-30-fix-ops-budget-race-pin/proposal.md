# Fix: the storage view's read-path budget is asserted under the race detector

## Why

The race battery's evidence leg (openspec fix-race-battery-shape, task 5,
the quiet run on the landed tree `44524608`, `$TMPDIR/frb-quiet.log`) read
the heavy rows alone for the first time: triage in 34.2 minutes under its
45, auth in 13.9 under its 25, ingest in 15.2 under its 25, and then
`internal/ops` RED at 762.9 s on one test,
`TestStorageViewReadPathBudget` (`usage_perf_test.go:175`, the pre-edit file): the storage
view's read path at 40,000 references took 4.36 s against a budget of 4 s.
Alone, on a quiet box (load 1.3), under `-race`. The master read the same
test once more before the fix, alone and quiet: 4.38 s under the detector,
and 77.8 ms in the non-race build (the zero-pinned gate at 67
microseconds). Fifty-six times: the detector's instrumentation on this
SQLite-heavy path is the whole difference, and the reading is far under
the clause's line of half the bar (2 s), so no product fix is owed. The
test's own comment calls the budget a catastrophe guard at about 1.7 s
cold and 0.5 s warm on a quiet box: stale, as its header is. The recipe stopped at the red row, so the query
row and the server battery were not read, and the held leg did not run.

This is a PRODUCT PERF BAR asserted in the wrong build, the class the opus
advisor ruled on for the search bar (openspec
advice/2026-11-29-open-questions.md, Q15: "assert the 100 ms product bar
only in the non-race build; under `//go:build race` the test records its
reading and never asserts"), landed for the search bar by
`fix-load-class-reds` (`a7cc5a14`, design 5). That change's clause
grandfathers "the race-build bars already in the tree (importfmt's perf
smoke, the srv startup budget, the soaks)": ledgered, not swept. This bar
is not on the clause's list: a bar older than the clause, asserted under
the race detector unwidened. It is the clause's class, paid here under
the clause's rule, and pulled forward for one reason: every lane's
gate runs this battery, and the pin reddens every `just check` until it
is given the ruled shape. The owner's standing order puts open tasks
before ledger bugfixes; this is the battery change's own evidence leg
that cannot complete, so it is finished first.

## What changes

1. A build pair in `internal/ops`'s tests, the search bar's precedent
   (`fts_race_test.go`, `fts_norace_test.go`): one constant,
   `storageViewBudgetAsserted`, false under `//go:build race`, true under
   `//go:build !race`.
2. `TestStorageViewReadPathBudget`: the 4 s guard asserts only in the
   build that measures the product. Under the detector the test logs the
   read path's reading with the build's name, then skips the guard with a
   skip that names the reading, the budget and the reason; it never
   passes on the bar silently. The zero-pinned pass's 100 ms gate (the
   EXISTS gate must not scan attachments) stays asserted in both builds:
   it is a shape assertion whose symptom is time, and it passed under the
   detector in the evidence leg.
3. The test's comments corrected: the 4 s guard is the non-race build's
   claim, "even on a contended box" names that build, and the stale header
   ("62ms here pins ~500ms at the owner shape", which the body's own 1.7 s
   cold contradicts) reads the truth the readings give: about 78 ms at
   40,000 references in the non-race build on a quiet box (the master's
   reading of 2026-11-29), 56 times that under the detector. The
   no-em-dash oracle applies to the added lines; the file's existing dashes
   stay as they are.

## Capabilities

### Modified capabilities

- `test-harness`: one requirement ADDED, its own name, beside the search
  bar's (which `fix-load-class-reds` adds; this change modifies no
  letter another change owns): the storage view's read-path budget asserts
  in the build that measures the product, records and skips under the
  detector, and never passes on the bar silently. The race-build clause
  and the grandfather list in `test-strategy` stand as
  `fix-load-class-reds` amends them: this change pays one ledgered bar
  under that clause.

## Impact

`internal/ops/usage_perf_test.go`, `internal/ops/usage_perf_race_test.go`
(new), `internal/ops/usage_perf_norace_test.go` (new). `usage_perf_test.go`
is in the template fixture's lane 3 zone (add-db-template-fixture, design
10, ZONE O: its `:101` and `:206`). That lane is spec'd, not running. This
change owns the file until it lands, then hands it to lane 3; the hunks
are disjoint (this change touches `:160` to `:197`), lane 3's citations
shift by the lines added here, and the master re-reads them at the
hand-off (recorded in the fixture's design 10).

## Follow-ups

The battery's evidence leg resumes: the query row, the server battery and
the held leg (fix-race-battery-shape task 5). The other grandfathered
race-build bars stay ledgered.
