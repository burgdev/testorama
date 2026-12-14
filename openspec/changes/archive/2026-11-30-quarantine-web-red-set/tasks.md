# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows the
last implementation task (sonnet, by mutation, the review tier the
advice names); fix-first verdicts get a fix round. Implementers never
commit; the master lands by strict pathspec and re-checks the committed
tree. Commands go through `just`. Every task names its ZONE (design 6)
and its ORACLE. A BEFORE red is recorded, never asserted: its log lands
under `$TMPDIR` with this change's prefix (`qwr-`), never a bare `/tmp`
name. No product file is edited; the test bodies are not edited,
except the teardown lines of a listed test whose unhandled error
survives its annotation (design 3, bound 5) and the `it.each` split of
rows 236 to 238 (design 2); the checker is not edited. This is a web
lane: it runs beside the Go lanes
(`fix-race-battery-shape`, `fix-load-class-reds`), and its one shared
file, the strategy page, is written after `fix-load-class-reds` lands
its paragraph in it.

- [x] 0. THE OPUS SPEC REVIEW: the bulk quarantine's four bounds against
      RULING R3, law L7 and the advice's Q13 step 1; the enumerated
      list against the evidence log; the HEAD run's reconciliation
      rules (design 4); the unhandled errors' disposition; the
      Follow-ups' sweep and Q16 against the advice's Q13 step 2 and
      Q16; the owner's delegation carried verbatim in the proposal.
      Its verdict is folded into design.md. Review tier of the code
      review: sonnet. ORACLE: the review record; `npx --no-install
      openspec validate quarantine-web-red-set --strict` passes. (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota ran out at about 10:30, so the GLM fallback reviewer took the brief; FIX-FIRST, four items, the larger being the twenty-two unhandled errors, ten of them from passing tests, folded in one round; a fresh fallback re-review APPROVED every item folded with its meaning intact. THE OPUS CONFIRMATION IS OWED on the record once the quota returns, 23:00 Europe/Zurich, against the same briefs: _work/briefs/spec-review-gates-2.md and spec-rereview-gates-2.md.)

      (THE FALLBACK REVIEW OF RECORD, 2026-11-30, Claude's five-hour limit
      being spent until 04:00: every ruling CONFIRMED from the runner's
      own source (the self-expiry at chunk-artifact.js:3040; the
      teardowns by onTestFinished; the it.each split a form fix; the
      nine's hand-off complete; the delta ADDED only). FIX-FIRST on
      three items, folded by the master: the appendix amended as its
      own design required (rows 67, 105, 106 and 221 lifted at HEAD,
      never annotated; the HEAD reading under table A; one title rendered
      as a space); the file count 44, not 45, in the ledger and in task
      5's draft; the twenty-two errors' ends written under table C. The
      opus confirmation is OWED on the record at 04:00.)

      (THE OPUS REVIEW OF RECORD, 2026-11-30 09:00, after two quota
      outages and a stalled attempt: the fallback's approval and both its
      rounds CONFIRMED; the quarantine law CONFIRMED from the runner's
      source, the owner lines 244 to 185 through lanes U, H and X with no
      orphan marker; the each-split a fix to the form; the teardowns
      harness correctness masking no product defect, the one
      product-suspected error named in the sweep's design; the nine's
      hand-off complete; the delta's form CONFIRMED, the sweep's MODIFIED
      block quoting this requirement whole, lawful once this change
      archives first; the copy laws. FIX-FIRST on ONE item, folded by the
      master: the page's L7 precedent cited audit-cells.e2e.ts:476, a line
      lane U's Q16 lift moved to :506; and the optional sync taken, design
      7's precedent now 244 tests, 44 files, the reading at 197c6946,
      2026-11-29, as the page has it. THE CHANGE ARCHIVES on this verdict.)
- [x] 1. THE HEAD RUN, AND THE LIST DATED (zone W1, read-only in this
      task): a `git archive` clone of HEAD under `$TMPDIR`, the web
      dependencies installed offline, `just _web-vitest` over the
      WHOLE slice in one run, the log `$TMPDIR/qwr-vitest-head.log`
      with its load line, its `Test Files`, `Tests` and `Errors` lines
      and its exit code. The reconciliation by design 4: each of the
      appendix's 249 rows marked red at HEAD or lifted (with the sha
      where the lane can name it); a red at HEAD outside the list
      recorded with its first error line and given its own disposition
      by its cause (never this owner); a test red alone and green in
      the slice, or the reverse, recorded as an order dependency (law
      L1) and left to its disposition; a MOVED row (a listed test whose
      title or file changed since `95338a07`; none of the 47 files
      did) matched by its moving commit and its row amended with the
      sha, or recorded as moved-or-deleted with the sha it was lost
      at, never dropped. The appendix gains its HEAD
      column; the amended list is the bound every later task reads.
      ORACLE: the log's totals lines beside the evidence run's; the
      appendix's HEAD column summing to the red rows; every row of the
      amended list red in that one log.

- [x] 2. THE ANNOTATIONS (zone W1: each enumerated spec file, only the
      enumerated tests' declaration line and the marker comment above
      it): `it.fails` (or `test.fails` where the file spells the call
      `test`) with the block of design 2: QUARANTINE, the appendix's
      row number, a `Reason:` line carrying the test's first error
      line at HEAD with its cluster code, `Owner: fix-web-red-set`, the
      Lift line. One annotation per test, never per describe; no skip,
      no todo, no fixme; the body unchanged; `web/tests/setup*.ts` and
      the shared helpers untouched. ROWS 236 TO 238: the one `it.each`
      at `testRunReport.spec.ts:536` is split into three `it.fails`
      declarations, each with its marker and its row number, the
      body's statements unchanged in each. ORACLE: `bash scripts/check-quarantine.sh`
      prints `OK` with the count equal to the amended list's rows plus
      the three journey quarantines already in the tree
      (`attachments.e2e.ts:33`, `audit-cells.e2e.ts:238`,
      `audit-cells.e2e.ts:476`; the checker prints 3 at HEAD); the
      per-file count of `Owner:` lines naming `fix-web-red-set`
      equals the appendix's per-file table (a grep per file, recorded;
      `testRunReport.spec.ts` reads 14); the
      vocabulary gate; the diff of each file touches only the
      enumerated tests' lines (a `git diff` stat per file against the
      list).

- [x] 3. THE SLICE'S VERDICT (zone W1): the after run, the whole slice
      at HEAD with the annotations, `just _web-vitest`, its log
      `$TMPDIR/qwr-vitest-after.log`. BEFORE red, recorded never
      asserted: the evidence run's own lines, `Tests 249 failed`,
      `Errors 22 errors`, `EXIT=1` (`suite-after.log:7491` to
      `:7493`), re-read at HEAD by task 1's run. AFTER, the honest
      verdict (design 3, bound 5): `Tests` reads 0 failed (every
      listed test an expected failure); `Errors` reads 0, or every
      error is a row of table C with its disposition; exit 0 only on
      `Errors` 0. THE EDITS: ONLY the teardown lines of LISTED tests,
      the 12 rows of table C whose latest test is a row of table B,
      where the error survives the annotation (the component's settle
      awaited, the wrapper unmounted before the assertion that fails),
      the assertion untouched, each edit against its row; the 10 rows
      whose latest test is not in table B (a passing test, or a file
      outside the 47) are NOT edited here: each is ledgered to the
      sweep with its test and its line (the ledger's "To ledger",
      bound 1 kept whole). ORACLE: the exit code; the `Tests` and
      `Errors` lines beside the before run's; the record of each of
      the 22 errors with its test, its line and its end (ended at its
      teardown, or ledgered); the Tier 1 run `just test` green on its
      web leg only where its exit is 0, the record saying which it
      reached.

- [x] 4. THE BOUNDS' ORACLES (law L4, zone W1, scratch copies only):
      (a) THE MISSING MARKER: an annotation without its `Owner:` line
      in a scratch copy fails the checker naming the file and line
      (recorded); (b) THE UNEXPECTED PASS: a quarantined test made to
      pass in a scratch copy (its assertion set to the value it
      actually reads) fails the run naming the test (recorded), and
      the copy is discarded; (c) A SKIP WITH THE MARKER: `it.skip`
      under a marker block in a scratch copy fails the checker
      (recorded); (d) THE COUNT: the owner's grep before and after the
      annotations, the after equal to the amended list. ORACLE: the
      four red runs recorded; the owner's grep is the count's oracle,
      the checker's count line in the after run information only (it
      counts every owner and may lawfully rise).

- [x] 5. THE STRATEGY PAGE (zone D2, FOURTH in the page's order, design
      6: after `fix-lint-gate`, `fix-race-battery-shape` and
      `fix-load-class-reds` have landed their paragraphs in the same
      file): the L7 paragraph of design 7, verbatim, with the
      precedent's numbers as the HEAD run read them. ORACLE: the paragraph is in the page; the strict docs
      build is green (`just _docs-build`, or the gate's run); the
      vocabulary gate; no em-dash in the added lines; the file and
      script names the paragraph cites exist (a grep, zero misses).
 (OWED, not landed with the code: the page's order is lint
      (landed `91c6928c`), race battery, load-class, then this
      paragraph FOURTH; it lands when the page's turn comes. The text
      is design 7 VERBATIM with one change, the precedent: "244 tests,
      44 files, the reading at `197c6946`, 2026-11-29"; the short form
      the implementer drafted dropped bound 2's rule and is not used.)

      (DONE 2026-11-30: the paragraph is in the page under L7, design 7 verbatim, its precedent the landed set (244 tests, 44 files, the reading at 197c6946, 2026-11-29); the page's L7 precedent citation corrected from a blank line to the test.fail at :476.)

- [x] 6. THE CODE REVIEW AND THE LANDING. A fresh-context sonnet code
      review by mutation (task 4's four mutants replanted by the
      reviewer, at least two of them): the diff touches only the
      enumerated lines, the `it.each` split and the teardown edits of
      table C's 12; every Reason line carries a first error line
      and its cluster; no annotation under the owner outside the list;
      the three journey quarantines untouched; a fix round on a fix-first
      verdict. The master lands by strict pathspec; `just check`'s web
      slice (`_web-vitest`), the quarantine check and the vocabulary
      gate on the committed tree, read while the lint baseline is
      unborn through `LINT_BASELINE=$TMPDIR/qwr-baseline.txt`, the lint
      leg never a red of this change's; the ledger's record: open
      question 13 answered (the archived tasks 2.3, 3.6 and 8.1 read
      their clause discharged at the set's level only where the
      committed tree's slice exited 0, with the landing sha; otherwise
      the clause stays OWED on the errors of table C that are not in
      table B, the sweep's by name), the
      sweep `fix-web-red-set` opened as the named next change from the
      Follow-ups, and Q16 carried to it. ORACLE: the review's verdict;
      the committed tree's slice exit code, its `Tests` and `Errors`
      lines, and the owner's grep (the checker's count information
      only).
 (DONE 2026-11-29. THE CODE REVIEW on the fallback (the Claude
      weekly quota being out), by mutation in a clone: the count and
      the form hold on every point (the owner's grep 245, every
      annotation the five-line block above its declaration, every
      Reason line the test's own first error line, 0 assertion lines
      among the 259 removed); five mutants: an Owner line deleted, a
      skip under the marker, an assertion set to its value, a new
      failing assertion under an annotation (the stated cost, the run
      green), an annotation outside the list (the checker blind, bound
      1's per-file oracle red); FIX-FIRST on five items, folded by the
      master: row 107 LIFTED by the self-expiring law (it passed in
      three after-state readings; a toast read at an instant), the
      count lands at 244; the reds outside the list ledgered by cause
      (below); zone W1 amended for the vitest import line; the
      paragraph's form ruled (design 7 verbatim); the record's numbers
      corrected (58 Reason lines shortened, not 8; the second reading's
      Errors 10). THE MASTER'S OWN RUN on a pristine copy with the lift
      (`$TMPDIR/mvg-qwr-verify.log`): `Test Files 266 passed (266)`,
      `Tests 3560 passed | 244 expected fail | 1 skipped (3805)`,
      `Errors 9 errors`, exit 1: no test fails; the nine errors are
      the ledgered nine; the checker `OK, 247 expected-failure
      annotation(s)`; eslint 0 errors. LANDED `bb82dc29` through the
      index (lanes live), 46 paths audited, blobs compared. THE
      OWED CLAUSE of the test strategy ("`just test` is green with the
      empty manifest") STAYS OWED: the slice exits 1 on the nine
      errors until the sweep ends them. THE SONNET REVIEW IS OWED on
      the record.)

      (THE SONNET CODE REVIEW OF RECORD, 2026-11-30, by mutation in a
      clone at 53fc61c1 on the landed bb82dc29: APPROVED, no fix round.
      Every count and form holding at the landing (the per-file counts
      equal to table A less the four lifted rows and row 107; 241
      declarations, eleven teardowns and the each's header among the
      removals, zero assertion lines deleted; ten files un-quarantined
      across seven clusters, all 53 Reason lines matching the tests'
      own first error lines and all 53 still failing); the mutants: an
      Owner line deleted red naming the file, a skip under the marker
      red, the assertion set to its value red, a new failing assertion
      before the old one the known cost, a test outside the list
      annotated blind to the checker (the owner's per-file grep the
      manual oracle); the flake ruling and the teardown's minimal form
      CONFIRMED with the experiments named; the gates green. Two notes
      recorded: N1, the SSE BURST test at reportV3List.spec.ts:478
      (row 221, unannotated) carries an onTestFinished edit, a W1
      amendment now in design 6; N2, at HEAD the whole slice carries a
      seventh unhandled error the ledger never named, the scroll-tables
      spec's missing run parameter, absent when that spec runs alone at
      HEAD and at the filter move's parent: a cross-spec interaction the
      move surfaced, the sweep's by cause, ledgered with A1 and E.)
- [x] 7. THE NEXT CHANGE OPENED (the master's record, no file in this
      zone): `openspec/changes/fix-web-red-set/` starts from the
      proposal's Follow-ups: the lanes A and B with the appendix's per
      file lane column, the 22 lane C files assigned by view zone, the
      shared helpers owned by lane A first and released after, each
      test's three ends with a mutant per fix, the 30 percent trigger,
      and Q16 folded into lane A or the first UI lane that owns
      `audit-cells.e2e.ts`. ORACLE: the change's directory exists with
      its proposal citing this appendix; its tasks name the lanes and
      their files; `npx --no-install openspec validate fix-web-red-set
      --strict` passes once its spec is written.

      (DONE 2026-11-30: the oracle met as the fallback review of record read it: the directory openspec/changes/fix-web-red-set/ exists with its spec approved through a review of record and five re-reviews, the proposal cites this appendix, lanes U, H and X are named, validate passes; lane X landed at c44d5092.)
