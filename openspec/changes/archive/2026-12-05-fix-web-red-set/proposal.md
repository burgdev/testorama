# Fix the web red set: the sweep, by cause and by zone

## Why

The owner delegated the test strategy's open questions on 2026-11-29,
verbatim: "Keep finishing all open tasks, use opus advisor if u have
questions." The opus advisor ruled the web red set (its Q13): a bulk
quarantine first, as a change of its own, then a sweep that fixes by
cause cluster. The quarantine landed `bb82dc29`
(`quarantine-web-red-set`): every red of its enumerated list carries
`it.fails` with the QUARANTINE marker, its first error line as the
Reason, and `Owner: fix-web-red-set`. Its bounds are law (the
`test-strategy` requirement it adds): only the enumerated tests carry
the owner; no new entry joins the list; the count only falls, since the
form lifts itself the day the test passes; and the owner change cannot
archive while one annotation under that owner remains. THIS CHANGE IS
THAT OWNER. It is the advice's step 2, whole, and it cannot archive
while one of the 244 remains.

WHAT THE SLICE READS TODAY (`~/.tmp-ci/mvg-qwr-gates/slice.log`, the
master's run on a pristine copy of `bb82dc29`, 2026-11-29, 284 s):
`Test Files 266 passed (266)`, `Tests 3560 passed | 244 expected fail |
1 skipped (3805)`, `Errors 9 errors`, `slice exit 1`. The owner's grep
over `web/tests` reads 244 annotations in 44 files at `eb03dff3` (the
ledger's entry says 45 files: the HEAD run's failed-file count, the
sidecar's 45 files, not the owner's; the grep says 44: the sidecar's
45 files less `detectionPolicyForm.spec.ts`, which row 107's lift
emptied; `caseCollab.spec.ts` and `defectsWorkflows.spec.ts` never
carried an annotation, their listed rows green at the HEAD run). The
checker reads 247 with the three journeys' own quarantines
(`attachments.e2e.ts:33`, `audit-cells.e2e.ts:238`,
`audit-cells.e2e.ts:476`). No test fails. The slice exits 1 on NINE
UNHANDLED ERRORS, each thrown inside its own test before any teardown
can run (`qwr-exp3` to `qwr-exp6`): three in `testRunReport.spec.ts`
(rows 235, 241, 242: naive-ui's merged listeners), one in
`caseCollab.spec.ts` (row 67: a mock without its export), two in
`defectsRoute.spec.ts` (a file outside the list: a mock without its
export), two in `defectsRunsPolish.spec.ts` and `defectsRunsParity.spec.ts`
(rows 97, 96: the overlay composable's route read in `TracebackView`'s
setup), one in `scrollLaw.spec.ts` (row 230: a `RouterLink` resolve in
a child's setup). So the test strategy's clause "`just test` is green
with the empty manifest" (its archived tasks 2.3, 3.6 and 8.1) STAYS
OWED until this change ends them: a quarantine reaches `Tests 0
failed`; only the sweep reaches `Errors 0`, and exit 0 only on that.

THE FLAKES NO QUARANTINE MAY HOLD. Of the appendix's five lifts, four
rows were green at the HEAD run and never annotated (67, 105, 106 and
221: absent from the sidecar), and row 107 was annotated and lifted at
the landing by the self-expiring law (it passed in three after-state
readings of identical code, `slice.log:243`, emptying
`detectionPolicyForm.spec.ts`). Five sites outside the list flake
under load (`defectsWorkflows.spec.ts` `:849`, `:892`;
`detectionPolicyForm.spec.ts` `:353`, `:371`; `defectsPattern.spec.ts`
`:545`). Each reads a toast at an instant, or a call count after a
fixed 1700 ms sleep. A test that passes in some readings and fails in
others is not fixed by its lift: it is converted to wait on a stable
fact (the journey battery's requirement of that name; the test
strategy's "No oracle waits on a transient state"), and the conversion
is proven by two mutants: the one that removes the fact's publication
and the one that proves the wait. This is the sweep's first cluster.

THE SET CLUSTERS BY CAUSE (the sidecar `~/.tmp-ci/qwr-sidecar.json`:
the 245 rows annotated at the HEAD run over 45 files, less row 107,
lifted at the landing): A 107 (an assertion), S1 49
(`trigger` on an empty DOMWrapper: a stale selector), P 47 (no active
Pinia: the mount's setup), S2 15 (another read on an empty wrapper), M
11 (a stub the component cannot use), F 8 (`filter-input` under the
one-shell resource state), T 7 (a TypeError: a route read in a setup
with no router, a stub's shape). The causes are shared, not 244
separate problems: one mount helper clears the P cluster, one mock
export clears each M file, and the stale selectors go by view. Of the
107 assertions, 26 are `exists()` reads on a selector that finds
nothing (a stale selector by another spelling), and 25 quarantined
bodies sleep on real timers before their read (the review's class B,
`rvq-toast-class.log`).

THE LANES ALIGN TO THE ANATOMY'S ZONES. `add-ui-page-anatomy` runs
beside this change, and its rule is that each UI lane carries its
zone's red specs so that no spec file has two owners (its design 6,
the zone map; its design 7: its lanes start after the quarantine
landed). So the sweep is cut two ways. A spec file that exercises a
zone's product files is that zone's lane's: the anatomy lane lifts its
rows as it migrates, or the sweep's own lane does when the zone's lane
has dropped out (lane E may). The cross-cutting causes (the shared
setup, the stable-fact helper, the flake sites, the errors outside the
list) and the files that exercise no zone's product files (the shell,
the `ui/` primitives' own spec, the docs registry) are the sweep's own
lanes, which land FIRST and release their files to the zone lanes. The
advice's "what would change my mind" is carried as a rule with a
count: if more than about 30 percent of the rows turn out to be product
reds rather than stale specs, the fix lanes are routed to product
zones and the order with the UI lanes is re-planned.

## What changes

1. THE SWEEP BY CAUSE, each row one of three ends. Every annotation
   under the owner is FIXED (the spec brought to the product's truth
   with the source line cited, or the product fixed in the zone that
   owns it; the annotation deleted in the same commit; the fix proven
   by a mutant red at the test's line), DELETED (only with the ruling
   that retired the assertion, cited), or RE-QUARANTINED as a PRODUCT
   red under the owner of the product fault (the Owner line
   re-pointed, the evidence carried; counted as lifted here and owed
   there). The sweep compares the error it fixed with the Reason line
   before it lifts: a different failure mode is a new finding, routed
   with its evidence. The clusters: P 47 by one mount shape (the
   sweep's own lane H); M 11 by the stubs' missing exports (the zone
   lanes E and B); F 8 by the fixture the one-shell state expects (E);
   T 7 by a route in the mount (B, A1); S1 49 and S2 15 by the
   selectors rewritten to the product's truth, by view (every zone
   lane); A 107 row by row, the flake sub-class first (H, then the
   zones).
2. THE STABLE-FACT HELPER, the house shape for vitest specs
   (`web/tests/helpers/stableFact.ts`, new): a spec waits for a fact
   the mounted component itself publishes (a toast in the store the
   mount installed, a mock's call count after the component's settle),
   never a fixed number of flushes nor a fixed sleep; a store the
   component reads is read back through the mount's own Pinia
   instance; a fact behind the component's own timer is reached with
   fake timers advanced by that timer's duration once. The helper's
   timeout states its margin and what it proves (the timing-bound
   law) and is never the oracle. The flake sites are converted to it:
   `caseCollab.spec.ts` `:485`, `defectsWorkflows.spec.ts` `:849`,
   `:892`, `detectionPolicyForm.spec.ts` `:353`, `:371`,
   `defectsPattern.spec.ts` `:545`, the three 1700 ms sleeps of
   `reportV3List.spec.ts` (`:460`, `:482`, `:529`) and the toast read
   in row 84's body. Each converted spec has its two mutants: the
   product's publication removed in a scratch copy turns it red naming
   the fact; the publication held back in a scratch copy, the spec
   passes, and the same copy with the wait removed fails naming the
   fact (the second mutant is the one that proves the wait).
3. THE NINE ERRORS BY CAUSE, each with its fix and its mutant (design
   3): the merged listener on the report's menu triggers (rows 235,
   241, 242: one click source on the trigger element, or the spec's
   mount; the product is suspected and the lane settles it by a
   reading); the two mocks without their export (`ApiError` for
   `CaseDescriptionCard.vue:79`, `storedKey` for the live
   subscription at `CasesView.vue:699`); the overlay composable's
   route read in a mount with no router (rows 97, 96); the space-scoped
   route the spec's URL lacks (row 230). The errors inside the zone
   files are ended by the zone lane that lifts the row (E four, B
   two); of the two files outside the list, lane X takes
   `defectsRoute.spec.ts` and lane H takes `caseCollab.spec.ts`.
   The oracle of the cluster is the slice's `Errors` line: 0.
4. THE FILES NO ANATOMY ZONE OWNS (the sweep's own lane U): the shell's
   and `ui/`'s own specs (`appLanding.spec.ts` 6, `navRailRound3.spec.ts`
   2, `shellNavOverhaul.spec.ts` 1, `sidebarChrome.spec.ts` 2,
   `spaceMarkLetter.spec.ts` 1, `runTotals.spec.ts` 1: the anatomy's P
   lane carries no red specs by its task), `docsLinks.spec.ts` (1: the
   docs registry), and Q16, the audit-pills journey cell
   (`audit-cells.e2e.ts:238`), whose assertion becomes the real law:
   at 390 the row does not overflow and the chosen rung is the FIRST
   that fits; the quarantine lifted; the mutant a forced rung 0.
5. THE RECONCILIATION AND THE CLOSEOUT. The Owner's count only falls:
   the owner's grep is read before and after every landing that touches
   the set, and a landing under which it rose is a review finding. The
   change archives when the grep reads zero over `web/tests`, the
   checker reads only the three journeys' quarantines (or fewer: the
   anatomy's P lifts `attachments.e2e.ts:33`, this change lifts
   `audit-cells.e2e.ts:238`, so 1 at the earliest and 3 at the latest),
   and the whole slice exits 0 with `Errors 0`, every re-quarantined
   row named in the record with its owner (an open lane, or a ledger
   entry; never a lane that has landed). On that day the OWED
   clause of the test strategy ("`just test` is green with the empty
   manifest") is discharged, recorded on its archived tasks 2.3 and 3.6
   (and 8.1, which carried it too) by a ledger line with the landing
   sha.
6. THE LANES ALIGNED TO THE ANATOMY'S ZONES (design 5 has the table
   with every file): P's zone 6 files, 13 tests (the sweep's lane U);
   A1 2 files, 5 tests; A1b none; B 6 files, 13 tests; A2 1 file, 3
   tests; C 9 files, 33 tests; D the two pair-view specs after H
   (none expected to remain); F none; E 16 files, 129 tests; H the 47
   P rows in three files (two of them D's by their product files, one
   no zone's); X `defectsRoute.spec.ts`; H `caseCollab.spec.ts`. The anatomy's lanes
   lift their zones' quarantines as they migrate, in the anatomy's
   order (P alone; A1 beside A1b beside B; A2 beside C; D beside F
   beside E); the sweep's own lanes land first, beside P, and release
   their files.

No product file is edited by the sweep's own lanes, save one outside
every zone (`web/src/docs-links.ts`, the registry `docsLinks.spec.ts`
reads, if its fix is a registry entry; the file sits in `zones.md`'s
`OUT` bucket, so the bucket is read first and the entry is recorded as
the named exception in the anatomy's `zones.md`, task 11) and the two
files of Q16's evidence if the fixture is re-tuned (never the
product). A zone lane that finds a product fault in its own zone fixes
it in the anatomy's own task for the zone, by THIS change's
requirement (Capabilities): a restoration of a behaviour an existing
spec pins, no delta; a fix that would change a stated requirement is a
product red under its owner change. No checker change: `scripts/check-quarantine.sh`
reads the forms and runs in `just check` (`_ci`), in the web gates
(`_web-test`) and in the committed-tree battery.

## Capabilities

### Modified capabilities

- `test-strategy`: the bulk quarantine's requirement (the quarantine
  change's, carried into the main spec at its archive) is MODIFIED
  whole with its closeout: the three ends, the order by cause and by
  zone, the archive condition (the owner's grep at zero and the slice
  at exit 0 with no unhandled error), the product-red share's trigger,
  and the discharge of the clause owed on the suite's green.
- `test-harness`: one requirement is ADDED, the stable-fact wait for
  vitest specs (the helper's contract and its mutant). The law itself
  is the test strategy's ("No oracle waits on a transient state"); the
  house SHAPE is new in vitest: a shared helper that reads the fact
  through the mount's own Pinia, with the two shapes (a poll, and fake
  timers past a debounce). At archive the main spec's Purpose line
  gains the vitest stable-fact wait (its five requirements are Go's
  today). No `web-ui-*` capability: product fixes in a zone are in
  scope by this change's requirement (design 4; design 9 expects 12 to
  21): each restores a behaviour an existing spec already pins, so it
  changes no requirement a `web-ui-*` spec states and needs no delta;
  the row's record is this change's and the zone lane's landing record
  names the edit. A fix that would change a stated requirement, or
  that no open lane can take, is a product red under its owner change,
  which owes its own spec.

## Open questions

None. The 30 percent trigger is not met at the spec's writing (the
clusters read at most about 18 percent product reds on that count,
design 9: 24 to 45 of 244); its
rule is a requirement, and the count is taken at every landing: every
row whose end found the product wrong (FIXED as a product fault in a
zone and RE-QUARANTINED together), running across the landings.

## Impact

- Test files: the 44 annotated spec files under `web/tests/`, each in
  the rows' bodies and annotation lines only; the six outside the list
  the sweep's own lanes touch (`caseCollab.spec.ts`,
  `defectsWorkflows.spec.ts`, `detectionPolicyForm.spec.ts`,
  `defectsPattern.spec.ts`, `defectsRoute.spec.ts`, and the journey
  `audit-cells.e2e.ts`); `web/tests/helpers/stableFact.ts` (new) and
  the mount helper H writes beside it; `web/tests/setup.ts` only if H
  rules the Pinia shape global (design 2 says why it should not).
- Product files: by a zone lane, in the anatomy's own zone and task,
  by this change's requirement (never by this change's lanes in a
  zone); `web/src/docs-links.ts` by lane U if `docsLinks.spec.ts`'s
  fix is a registry entry (an `OUT` file of `zones.md`: the entry is
  the named exception in the anatomy's map); nothing else.
- Gates: none added. The slice's duration falls as the clusters lift
  (each quarantined test still runs while it is annotated). The
  committed-tree battery's web leg turns green on the day the closeout
  reads `Errors 0`.
- The dependency on the anatomy: the anatomy's wave 2 (A1, A1b, B)
  waits for the sweep's lanes H, X and U to land (they edit files the
  zone lanes own by the anatomy's globs: `caseCollab.spec.ts`,
  `defectsRoute.spec.ts`, `defectsWorkflows.spec.ts`,
  `defectsPattern.spec.ts` (B's by `defects*.spec.ts`, H's at `:545`),
  the P rows of the two pair-view specs). That wait is written in the
  anatomy's task 2 at task 0's folding (the one line of that change
  this fix round amends, so wave 2 may not open between P's landing
  and H, X and U's); a wave opened early is a review finding, never a
  merge.
- The OWED clause: discharged only on the closeout's exit 0, by the
  ledger line; until then it stays OWED on the nine errors and the 244.

## Follow-ups

- The ledger line (the closeout): the archived test strategy's tasks
  2.3, 3.6 and 8.1 read their clause discharged, with the landing sha,
  the three ends' counts, and the product reds re-quarantined by owner.
- The opus confirmations owed (the Claude weekly quota ran out at about
  10:30 on 2026-11-29 and resets at 23:00 Europe/Zurich): the spec
  review on the record against this brief; the sonnet code reviews of
  whatever the fallback approved meanwhile, per cluster.
- Every product red re-quarantined: its owner line names the change
  that owns the fault (an OPEN lane by name, the request routed to it
  under the anatomy's rule, the row lifted in its landing with its
  mutant; or an entry the ledger opens with the evidence, once that
  lane has landed; never a lane that has landed); the entry is the
  master's record.
- The 30 percent trigger, if a landing's running count reaches it (the
  count of every row whose end found the product wrong, FIXED as a
  product fault in a zone and RE-QUARANTINED together): at 40 the
  master is warned; at 73 the change is BLOCKED with the advice's words
  ("the fix lanes must be routed to product zones instead, and they
  will collide with the UI lanes. The order with the UI lanes is then
  re-planned.") until the re-plan lands, and the master re-plans.
