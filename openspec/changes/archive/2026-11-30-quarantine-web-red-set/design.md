# Design: the web red set's quarantine

## 1. Context: the slice, the set, and the checker

THE SLICE. `just _web-vitest` is `cd web && pnpm run test`, vitest
4.1.12 over `web/tests/**/*.spec.ts` (`web/vitest.config.ts:13`, 266
files at the evidence run, 3,805 tests), with `tests/setup.ts` as its
setup file. It runs in Tier 1 (`just test`, its third leg), in Tier 2
(`_ci`) and, through the web gates, in Tier 3 and the committed-tree
battery. Its verdict is the exit code: a failed test, or an unhandled
error, makes it 1.

THE SET, by the evidence run (`~/.tmp-ci/ats-w-specs-evidence/suite-after.log`,
a clone at `95338a07`, 2026-11-28): 249 failed tests in 47 files, 22
unhandled errors, `EXIT=1`, under a load of 4 to 30 (so the run was
not quiet, and the set may hold a flake or an order dependency: the
quiet baseline before it read 267). The set is in the proposal's
appendix, test by test, with its cluster. It clusters by CAUSE (the
advice's F4): by test, A 112 (an assertion), S1 49 (`trigger` on an
empty DOMWrapper: a stale selector), P 47 (no active Pinia: the mount's
setup), S2 15 (another read on an empty wrapper), M 11 (a stub the
component cannot use), F 8 (`filter-input` under the one-shell
resource state), T 7 (a TypeError). By file family, by the globs:
attachment* 55, report* 70, testRunReport 14, defects* 15, dashboard*
and boardWidgetView 26, the rest 69 (the advice's families differ by
what they count as a family; the appendix's per-file table is the
record).

THE CHECKER. `scripts/check-quarantine.sh` (124 lines) greps
`test.fail(` under `web/tests` (Playwright) and `it.fails(`/`test.fails(`
in every `*.spec.ts` under `web/tests` and `web/src` (vitest); it
fails on an annotation whose comment block directly above lacks the
word QUARANTINE, a `Reason:` line or an `Owner:` line; it fails on a
skip (`fixme`, `.skip(`, `skipIf`, `skip.each`, `todo`) that carries
the marker; it refuses a walk under 200 spec files; it prints the
count. It runs in `just check` (`_ci`'s last lines, `justfile:946`),
in the web gates (`_web-test`, `justfile:1499`) and in the
committed-tree battery (`_check-committed-full`, `justfile:1989`). It
already does everything this change needs; nothing in it changes. Its
vitest grep (`check-quarantine.sh:111`, `\b(it|test)\.fails[[:blank:]]*\(`)
reads `it.fails(` and does not match `it.fails.each(` (it finds `.each`
where it looks for blanks and the parenthesis), which is why the one
`it.each` of the list is split into three `it.fails` declarations
(section 2) rather than written `it.fails.each`: the checker needs
nothing either way.

## 2. The doctrine applied (RULING R3, law L7)

THE FORM. For each enumerated test, `it(` becomes `it.fails(` (or
`test(` becomes `test.fails(` where the file spells the call `test`),
and the marker comment goes directly above the declaration, one
contiguous `//` block, as the checker reads it:

    // QUARANTINE (openspec quarantine-web-red-set, appendix row N):
    // the form below RUNS the test and FAILS the run when it passes.
    // Reason: <the test's first error line at the quarantine>, cluster <code>
    // Owner: fix-web-red-set
    // Lift: delete this annotation the moment the test passes.
    it.fails('...',

The Reason line carries the test's FIRST ERROR LINE as the slice
prints it at HEAD (by cluster: the appendix's code names the cause
family, the line itself the test), shortened to one line. The Owner is
`fix-web-red-set`, the sweep (the Follow-ups' next change). The row
number ties the annotation to the appendix.

THE ONE `it.each` OF THE LIST (rows 236, 237 and 238) is one
declaration at `testRunReport.spec.ts:536`, three of table B's tests
from one call. `it.fails(` does not apply to it, and `it.fails.each(`
is not matched by the checker's grep (section 1), so the each is SPLIT
into three `it.fails` declarations: the three payloads named in the
each's titles, the body's statements repeated unchanged in each, one
marker block and one row number per declaration. The per-file oracle for
the file then reads 14, its table A count.

WHAT IS NOT DONE. The body is not edited, with ONE named exception: a
LISTED test's TEARDOWN lines, where an unhandled error of table C that
is attributable to it survives its annotation (the 12 rows of table C
that are in table B; section 3, bound 5), the assertion untouched, each
edit against its row. A stale selector, a missing
`setActivePinia`, a stub without its export, each is the sweep's fix
with its mutant, and a fix at quarantine time would be an unreviewed
sweep inside a quarantine. No test is deleted (a delete needs the
ruling that retired its assertion). No `it.skip`, no `it.todo`, no
`fixme`: a skip never runs and can never report the unexpected pass
(R3). No `describe`-level annotation: one annotation per test, so each
lifts alone. The shared helpers and `web/tests/setup*` are not touched
(a setup fix clears dozens and belongs to one owner: the sweep's lane
A, then released).

## 3. The bounds, and the oracle of each

1. ONLY THE ENUMERATED TESTS. The appendix's list is the bound. The
   oracle: after the annotations, the count of `Owner:` lines naming
   `fix-web-red-set` per file equals the appendix's per-file table (a
   grep per file, recorded in the task), and every annotated test's
   title is a row of the list.
2. NO NEW ENTRY UNDER THAT OWNER. A red found later that is not in the
   list gets its own disposition by its cause (law L7): a fix in the
   change that owns the cause, or a quarantine under THAT owner. The
   oracle: the per-file grep above, read again at every landing while
   the set stands (the master's record), and the review's reading of
   any new annotation's owner line.
3. THE COUNT ONLY FALLS. An unexpected pass lifts itself (already law:
   `it.fails` fails the run when the test passes, and the change that
   landed the fix deletes the annotation). The oracle: the OWNER'S GREP
   (the `Owner:` lines naming `fix-web-red-set` over `web/tests`) before
   and after each landing that touches the set; a landing under which
   it rose is a review finding. The checker's count line is INFORMATION
   only: it counts every owner (the three journey quarantines, product
   re-quarantines) and may lawfully rise.
4. THE OWNER CHANGE CANNOT ARCHIVE WHILE ANY REMAIN. `fix-web-red-set`
   archives when the owner's grep over `web/tests` reads zero; the
   sweep's record cites the grep. Re-quarantines under a PRODUCT owner
   (a product red) leave this owner's count, so they count as lifted
   here and as owed there.
5. THE SLICE'S VERDICT IS HONEST: `Tests` reads 0 failed; `Errors`
   reads 0, or every error is in table C with its disposition; exit 0
   is reached only on `Errors` 0, and the OWED clause ("`just test` is
   green") is discharged only on exit 0. THE 22 UNHANDLED ERRORS of the
   evidence run (`suite-after.log:7016` to `:7490`, table C of the
   appendix) split two ways by the log: 12 are attributable to a row of
   table B (the latest test the reporter names is a listed red:
   `OverviewTab.vue` reading `props.defect.id`, the popover's handler,
   `emitsOptions` on null, a mock without its export, `route.query` on
   undefined, a router param missing) and 10 originate in tests that
   pass today and are in no table (`reportV3List.spec.ts` 3,
   `defectsWorkflows.spec.ts` 5) or in a file outside the 47
   (`defectsRoute.spec.ts` 2, a mock without `storedKey`). The
   quarantine cannot reach the 10: `it.fails` does not suppress vitest's
   error count, and an annotation on a passing test is not a quarantine
   (the run would fail as an unexpected pass). So: for a row of the 12
   that survives its test's annotation, the lane ends the leak at the
   test's OWN TEARDOWN (the component's settle awaited, the wrapper
   unmounted before the assertion that fails), the assertion untouched,
   each edit against its row (zone W1 says so); a row of the 10 is NOT
   edited here (its test is not enumerated) and is LEDGERED to the sweep
   with its test and its line (bound 1 kept whole). The oracle: the
   after run's `Tests`, `Errors` and exit lines beside the before run's
   (`Tests 249 failed`, `Errors 22 errors`, `EXIT=1`).

THE KNOWN COST (recorded in the spec): `it.fails` also passes on a NEW
failure mode. A quarantined test that begins failing for another reason
(a regression behind a stale spec) still reads as expected. The bound
that answers it is the dated, owned list: the Reason line carries the
first error line, so the lane that lifts a test compares the mode it
fixed with the recorded one, and a different mode is a new finding,
routed with its evidence, never a silent lift.

## 4. The HEAD run: dating the list (the first task)

The evidence run is dated 2026-11-28 at `95338a07`; HEAD is later. The
list is the bound only once it is read at HEAD:

- THE RUN: a `git archive` clone of HEAD under `$TMPDIR` with
  `web/node_modules` installed offline (the store holds the packages:
  the evidence run's clone did the same), then `just _web-vitest`
  there, the whole slice in one run (the evidence's mode: the set is a
  suite-level reading, and a test red alone and green in the set is an
  order dependency, law L1, not a row of this set). The log lands as
  `$TMPDIR/qwr-vitest-head.log` with its load line.
- THE RECONCILIATION: a listed test red at HEAD is annotated; a listed
  test that PASSES at HEAD is not (nothing to quarantine: it lifted
  before the quarantine, by a landing since `95338a07`, and the
  appendix's row says so with the sha where the lane can name it); a
  test red at HEAD and NOT in the list is not quarantined under this
  owner (bound 2): it is recorded with its first error line and given
  its own disposition in the same record (a fix in the change that owns
  the cause, or a quarantine under that owner). The appendix is amended
  with a HEAD column (red, or lifted at `<sha>`) before task 2 starts,
  and the bound is the amended list.
- A MOVED ROW: a listed test whose title or file changed since
  `95338a07` (none of the 47 files changed since: `git diff --stat
  95338a07..HEAD -- web/tests` names none of them; the rule is owed
  all the same) is matched by the moving commit (`git log -S'<the
  title>'` over the file, or the commit that renamed it), and its row
  is amended with the new title or file and the sha; a row that matches
  no commit is recorded as moved-or-deleted with the sha it was lost
  at, never dropped silently.
- A test red at HEAD only in the file's own run and green in the slice,
  or the reverse, is recorded as such and left to law L1's disposition
  (an order dependency is a fix of the spec's hygiene, not a
  quarantine).

## 5. The sweep, named (the Follow-ups' `fix-web-red-set`)

The advice's step 2, carried whole in the proposal: clusters first,
cause-first in each; lane A (attachment* and dashboards*, 9 files, 81
tests), lane B (report*, testRunReport*, defects*, 16 files, 99
tests), the other 22 files (69 tests) assigned by view zone in the
sweep's own spec; the shared helpers and `web/tests/setup*` owned by
lane A first and released after; each test FIXED with a mutant, DELETED
with a reason, or RE-QUARANTINED as a PRODUCT red under its own ledger
owner; sonnet per cluster; the advice's "what would change my mind"
(more than about 30 percent product reds re-routes the lanes to
product zones). The cluster table tells the sweep where one fix clears
dozens: P 47 (one `setActivePinia` in the mount helper), M 11 (the
stubs' missing exports), S1 49 (stale selectors, by view), F 8 (the
one-shell state's testid).

Q16 is carried with it: the audit-pills cell's assertion becomes the
real law (at 390 the row does not overflow and the chosen rung is the
FIRST that fits), the quarantine lifted, the mutant a forced rung 0;
folded into lane A or the first UI lane that owns `audit-cells.e2e.ts`.

## 6. The zone map (one owner per file while this change is in flight)

- Zone W1: the enumerated spec files under `web/tests/` (47 at the
  evidence run; the HEAD run's list is the zone), and in each ONLY:
  the enumerated tests' declaration line and the marker comment above
  it; for rows 236 to 238 the one `it.each` declaration, split into
  three `it.fails` declarations (the body's statements repeated
  unchanged, one marker and row number each); and the TEARDOWN lines of
  a listed test whose unhandled error (table C, one of the 12) survives
  its annotation, the assertion untouched. Nothing else in a body; and,
once per file where a listed test takes that teardown, the vitest import
line (the one token `onTestFinished`): the import is the form's cost, not a
body edit (the code review's zone amendment).
- Zone D2: `docs-site/docs/developers/test-strategy.md`, one paragraph
  in the L7 section, written FOURTH among the changes in flight that
  want the page (`fix-lint-gate`, `fix-race-battery-shape`, then
  `fix-load-class-reds`'s L3 paragraph; a shared file has one owner at
  a time, AGENTS.md rule 3). This change's paragraph is in section 7
  below, verbatim, so the lane can write it the moment the file is
  free; tasks 1 to 4 do not wait on it.

READ-ONLY: every product file (`web/src/**`); the journeys
(`web/tests/journey/**`) and the visual, security and parity suites
(their quarantines are their own); `web/tests/setup*.ts` and the shared
helpers (the sweep's); `scripts/check-quarantine.sh` (it needs
nothing); the `justfile`; the archived change's files (the ledger is
the master's record, not a lane edit).

W1 AMENDMENT (the sonnet code review of record's N1, 2026-11-30): the
eleven `onTestFinished` teardowns cover ten annotated tests and one
unannotated, `reportV3List.spec.ts`'s "an SSE BURST coalesces into ONE
settle" (row 221, lifted at HEAD, never annotated): the reporter's
`qwr-exp7` attributes leaks to that test, its assertions are untouched,
and the teardown is hygiene.

## 7. The strategy page's paragraph (zone D2, verbatim)

Under L7 of the page (the quarantine's bounds):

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

## 8. Risks and trade-offs

- A FLAKE IN THE LIST: a test that passed at the evidence run and
  fails at HEAD, or the reverse, is settled by the HEAD run (section
  4), never guessed. The run is the whole slice, as the evidence was.
- THE DURATION: each quarantined test still runs (a timeout-ing test
  still times out), so the slice costs what it cost; the sweep's
  clusters are where the time comes back.
- THE UNHANDLED ERRORS: by the evidence run's record the quarantine
  alone leaves the slice's exit code at 1 on the 10 that no listed
  test causes (section 3, bound 5; table C), and the OWED clause stays
  undischarged until the sweep ends them; the task records each with
  its disposition, and a leak ended at a listed test's own teardown is
  not a weaker assertion (the assertion that failed still fails, for
  the recorded reason).
- THE COST OF `it.fails`: recorded in the spec, answered by the dated
  list and the Reason line.
- THE PAGE: two changes want one file; the sequencing in zone D2 keeps
  one owner at a time, and the paragraph is written here so nothing
  waits on memory.
