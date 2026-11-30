# Quarantine: the web red set, each red with its reason and its owner

## Why

`just test` promises a green Tier 1, and its web slice (`just
_web-vitest`, `vitest run` over `web/tests/**/*.spec.ts`) carries a
long-standing red set: 249 failed tests in 47 files in the whole-suite
run at `95338a07` (`~/.tmp-ci/ats-w-specs-evidence/suite-after.log`,
2026-11-28, the four specs of the test strategy's task 6.1 already
fixed), against 267 in the rig lane's quiet baseline before that fix
(`~/.tmp-ci/ats-j-rig-vitest-quiet.log`; the two differ by flakes the
lanes named). The run's own lines: `Test Files 47
failed | 219 passed (266)`, `Tests 249 failed | 3555 passed | 1 skipped
(3805)`, `Errors 22 errors`, `EXIT=1`, under a load of 4 to 30. The
test strategy could not take the set (no zone for it), so its tasks
2.3, 3.6 and 8.1 carry the clause "`just test` is green" as OWED on
its open question 13, and the archive notes keep the question open in
the owner's wording. WHICH THE RECORD REACHED: `EXIT=1`, on both
counts. Of the 22 errors, 12 fall out of listed tests (the latest test
the reporter names is a row of the list) and 10 originate in tests that
pass today and are in no table (`reportV3List.spec.ts` 3,
`defectsWorkflows.spec.ts` 5) or in a file outside the 47
(`defectsRoute.spec.ts` 2): the appendix's table C. A quarantine reaches
`Tests 0 failed`; it cannot reach the 10 (an annotation on a passing
test is not a quarantine), so exit 0, and with it the OWED clause, is
reached only once the sweep ends them.

The owner delegated the open questions to an opus advisor on
2026-11-29, verbatim: "Keep finishing all open tasks, use opus advisor
if u have questions." The advice's Q13 rules it: option (c) first, a
bulk quarantine as a change of its own so `just test` is honestly green
now, then option (a), a sweep that fixes by cause cluster. Its
reading of the log: the set clusters by CAUSE, not by file (49 tests
read "Cannot call trigger on an empty DOMWrapper", 11 read a stub's
`emitsOptions` on null, 9 printed blocks read "no active Pinia", 8
read `filter-input` missing under the one-shell resource state; by
file family attachment* 76, report* and testRunReport about 100,
dashboards about 22, defects about 16, the rest about 35). The checker
`scripts/check-quarantine.sh` already reads vitest's `it.fails` in
`web/tests/**/*.spec.ts` and refuses one without its marker, its reason
and its owner. This change is step 1. It is a web lane and runs beside
the Go lanes (`fix-race-battery-shape`, `fix-load-class-reds`).

The doctrine is the test strategy's RULING R3 (design 7.4) and law L7:
a red carries one of three dispositions in a committed place before its
suite is called green. A quarantine is the runner's expected-failure
form that RUNS the test and FAILS the run when it passes (`it.fails` in
vitest), with the QUARANTINE marker, a Reason and an Owner; a skip is
never a quarantine.

## What changes

1. EVERY RED OF THE ENUMERATED SET IS QUARANTINED, nothing else. Each
   test of the appendix's list that is red at HEAD receives `it.fails`
   in place of `it` (or `test.fails` where the file spells it `test`),
   with the marker comment directly above it: `QUARANTINE`, a `Reason:`
   line carrying the test's first error line at the quarantine (by
   cluster, the appendix's code beside each row), and an `Owner:` line
   naming `fix-web-red-set`. The test's body is not edited, with one
   named exception (task 3): the TEARDOWN lines of a listed test whose
   unhandled error survives its annotation (the 12 rows of table C that
   are in table B), the assertion untouched; a stale selector is the
   sweep's fix, not the quarantine's. Rows 236 to 238 are one `it.each`
   declaration (`testRunReport.spec.ts:536`): it is split into three
   `it.fails` declarations, each with its marker and its row number,
   the body's statements unchanged.
2. THE LIST IS PRINTED HERE, and it is the bound. The appendix carries
   the evidence run's enumerated list (249 tests, 47 files, each with
   its cluster), the per-file counts, and the lanes the sweep takes
   them in. The first task runs the slice at HEAD and amends the list
   to the tests red there (a test that passes at HEAD is not
   annotated: it lifted before the quarantine, and the appendix says
   so).
3. THE BOUNDS ARE REQUIREMENTS (the `test-strategy` delta): only the
   enumerated tests; no new entry under the owner `fix-web-red-set`;
   the count only falls (an unexpected pass lifts itself, already law);
   the owner change cannot archive while any remain; the slice's
   verdict after the quarantine is HONEST: `Tests` reads 0 failed;
   `Errors` reads 0, or every error is in table C with its disposition;
   exit 0 is reached only on `Errors` 0, and the OWED clause is
   discharged only on exit 0.
4. THE KNOWN COST IS RECORDED: `it.fails` also passes on a NEW failure
   mode. A quarantined test that starts failing for another reason
   still reads as an expected failure. That is why the bound is a
   dated, owned list: the Reason line carries the first error line, so
   the lane that lifts a test can tell the mode it fixed from a new
   one, and the sweep runs by cluster with a mutant per fix.
5. THE SWEEP IS THE NAMED NEXT CHANGE, `fix-web-red-set`, carried in
   the Follow-ups with the advice's lanes and rules, so no red is
   dropped and none is re-quarantined silently. Q16 (the audit-pills
   journey cell) is carried there too, as the advice rules it.

No product file changes. No checker change: `scripts/check-quarantine.sh`
already reads the form and runs in `just check` (`_ci`), in the web
gates (`_web-test`) and in the committed-tree battery. The `it.each`
split keeps that true: the checker's grep (`check-quarantine.sh:111`)
reads `it.fails(` and does not match `it.fails.each(`, so the three
tests are declared in the form it reads.

## Capabilities

### Modified capabilities

- `test-strategy`: one requirement is added, the bulk quarantine's
  bounds (a dated, owned list that only shrinks), under law L7.

## Impact

- Test files only: the enumerated spec files under `web/tests/` (47 at
  the evidence run; the HEAD run amends the count), and in each only
  the enumerated tests' declaration line and the marker comment above
  it (rows 236 to 238: one `it.each` split into three `it.fails`
  declarations, the statements unchanged), plus the teardown lines of
  the listed tests whose unhandled error survives its annotation (table
  C's 12), the assertion untouched. The shared helpers (`web/tests/setup*.ts`, `tests/helpers*`) are
  not touched: a setup fix clears dozens at once and is the sweep's.
- Docs: one paragraph in the L7 section of
  `docs-site/docs/developers/test-strategy.md`, written fourth among
  the changes that want the page (`fix-lint-gate`, then
  `fix-race-battery-shape`, then `fix-load-class-reds`'s L3 paragraph,
  then this one): one owner at a time, AGENTS.md rule 3.
- Gate cost: none added; the slice's duration is unchanged (each
  quarantined test still runs).
- The archived change's OWED clause ("`just test` is green", tasks
  2.3, 3.6, 8.1) is discharged ONLY on exit 0, and the evidence run's
  record says this quarantine alone does not reach it: 10 of the 22
  errors come from tests that pass today or from a file outside the 47
  (table C), which no annotation may touch. The master records in the
  ledger which the after run reached: exit 0 (discharged), or exit 1
  on `Errors` above zero with every error in table C under its
  disposition (the clause stays OWED, the 10 the sweep's by name).

## Follow-ups

### The next change: `fix-web-red-set` (the advice's Q13 step 2)

Clusters first, cause-first in each, each lane taking its files and
nothing else, the shared test helpers and `web/tests/setup*` owned by
lane A first and released after:

- LANE A: the attachment* and dashboards* files, 9 files and 81 tests
  at the evidence run (the appendix's lane column).
- LANE B: the report*, testRunReport* and defects* files, 16 files and
  99 tests.
- THE OTHER 22 FILES (69 tests, the appendix's lane C) are assigned in
  `fix-web-red-set`'s own spec by view zone, as the ledger's order
  item 6 rules ("each lane takes its view zone together with that
  zone's red specs"), so that no spec file has two owners; this
  appendix names every one of them so none is orphaned.
- EACH TEST meets one of three ends: FIXED with a mutant (the fix
  red under the mutant it names, the annotation deleted in the same
  commit), DELETED with a reason (a spec of a retired feature, the
  ruling cited), or RE-QUARANTINED as a PRODUCT red under its own
  ledger owner (the owner line re-pointed to the change that owns the
  product fault, the evidence carried).
- Sonnet review per cluster. The owner change archives only when no
  annotation under `fix-web-red-set` remains.
- WHAT WOULD CHANGE MY MIND (the advice's): if more than about 30
  percent turn out to be product reds rather than stale specs, the fix
  lanes are routed to product zones instead, and they collide with the
  UI lanes; the order with the UI lanes is then re-planned.

### The audit-pills cell (Q16, as the advice rules it)

The quarantined journey cell `audit-cells.e2e.ts:238` (the report
status pills at 390) expected RUNG 2 for the `audit-pills` fixture;
the product improved (`8b5dd946`) and the fixture no longer needs the
second rung (the ledger: "The audit-pills fixture no longer needs the
second rung"). NEITHER re-tuned nor retired: the cell's assertion
becomes the REAL law, at 390 the row does not overflow and the chosen
rung is the FIRST that fits (the landed rung fits, and the rung below
it overflows, or it is the ladder's first allowed rung); the unit pin
`statusCountsRung.spec.ts` stays for the ladder's logic. The
quarantine is lifted in the same edit. Mutant: force rung 0 (a scratch
edit pinning `data-rung` on the row) and the cell goes red. Folded into
`fix-web-red-set` lane A, or into the first UI lane that owns
`audit-cells.e2e.ts`. Sonnet review. What would change my mind: the
owner wants the specific rung-2 rendering pinned as a visual decision;
then the fixture is re-tuned with margin.

### To ledger (for the master to add to `openspec/FOLLOWUPS.md`)

- OPEN QUESTION 13 ANSWERED: the web red set's home is this change
  (the quarantine) and `fix-web-red-set` (the sweep); the archived
  tasks 2.3, 3.6 and 8.1 read their clause discharged at the set's
  level, with the landing sha.
- THE UNHANDLED ERRORS (22 at the evidence run, table C) that remain
  after the quarantine, each with its test and its disposition (task 3's
  record); none is dropped. The 10 that no listed test causes (a
  passing test, or a file outside the 47) are the sweep's by name, with
  their lines.
- THE QUIET-ONLY SKIP'S VISIBILITY (the advice's order item 9) is not
  this change's; a skip is not a quarantine, and the checker refuses a
  skip carrying the marker.

## The appendix: the enumerated list

THE EVIDENCE RUN: `~/.tmp-ci/ats-w-specs-evidence/suite-after.log`,
vitest 4.1.12, a clone at `95338a07` with the four specs of the test
strategy's task 6.1 fixed, `START 15:58:39 load=4.29 13.67 19.35`,
`EXIT=1 END 16:03:20 load=30.35 24.87 22.70`, 279.72 s. The list is
read from the log's own lines: each `FAIL tests/<file> > <describe> >
<test>` block, its first error line assigned to every test of its block
(the reporter prints one error for a run of tests that share it). The
list is DATED by that run; the first task re-dates it at HEAD.

THE CLUSTER CODES (the first error line, by cause): S1 `Cannot call
trigger on an empty DOMWrapper` (a stale selector); S2 another read on
an empty wrapper (`text`, `attributes`, `vm`, `setValue`, `element`,
`classes`); P no active Pinia (the mount's setup: `getActivePinia()`
with no store installed); M a stub the component cannot use (a mock
without the export it needs, `useRouter` or `buildUrl`, or `emitsOptions`
read on null); F `filter-input` not found under the one-shell resource
state (fix-one-shell's state answers where the spec expected the
control); A an assertion (`AssertionError: expected ...`); T a
`TypeError` (`reading 'query'`, `'find'`, `'trigger'`). The whole set:
A 112, S1 49, P 47, S2 15, M 11, F 8, T 7. The log PRINTS the Pinia
error nine times (one printed block serves a run of tests that share
it, which is the advice's figure); by test the cluster is 47.

THE LANES (the Follow-ups' `fix-web-red-set`): A the attachment* and
dashboards* files (boardWidgetView counted with the dashboards); B the
report*, testRunReport* and defects* files; C the rest, assigned by
view zone in the sweep's own spec.

THE RENDERING OF TITLES: a test's title is quoted as the log prints it,
`describe > test`, with the describe separator (an em-dash in the
source) rendered here as a comma by the copy law, and a literal tab in
one title rendered as a space; the file and the test's own title identify
each row.

### A. The per-file counts (47 files, 249 tests)

| File under `web/tests/` | Red | Lane | Clusters |
| --- | --- | --- | --- |
| `appLanding.spec.ts` | 6 | C | A 6 |
| `attachmentCompareViews.spec.ts` | 28 | A | P 28 |
| `attachmentHtmlRender.spec.ts` | 9 | A | M 9 |
| `attachmentPairing.spec.ts` | 18 | A | P 18 |
| `boardWidgetView.spec.ts` | 5 | A | A 5 |
| `caseCollab.spec.ts` | 1 | C | A 1 |
| `caseShellParity.spec.ts` | 3 | C | A 3 |
| `dashboardChartLabels.spec.ts` | 1 | A | A 1 |
| `dashboardShellRoutes.spec.ts` | 6 | A | A 5, S1 1 |
| `dashboardTabs.spec.ts` | 4 | A | A 4 |
| `dashboards.spec.ts` | 2 | A | A 1, S1 1 |
| `dashboardsUxOverhaul.spec.ts` | 8 | A | A 5, S1 2, S2 1 |
| `defectCompareGroups.spec.ts` | 2 | B | A 1, S1 1 |
| `defectsFloorsFx.spec.ts` | 2 | B | A 2 |
| `defectsRunsParity.spec.ts` | 1 | B | M 1 |
| `defectsRunsPolish.spec.ts` | 2 | B | A 1, M 1 |
| `defectsShellRedesign.spec.ts` | 1 | B | A 1 |
| `defectsSuggestionLifecycle.spec.ts` | 5 | B | T 5 |
| `defectsWorkflows.spec.ts` | 2 | B | A 2 |
| `detectionPolicyForm.spec.ts` | 1 | C | A 1 |
| `docsLinks.spec.ts` | 1 | C | A 1 |
| `echartsCore.spec.ts` | 1 | C | P 1 |
| `groupingSettings.spec.ts` | 12 | C | A 9, S1 3 |
| `intentTokenMigration.spec.ts` | 1 | C | A 1 |
| `listsScrollTables.spec.ts` | 4 | C | A 1, S2 1, T 2 |
| `liveTreeMerge.spec.ts` | 8 | C | A 2, S1 6 |
| `navRailRound3.spec.ts` | 2 | C | A 2 |
| `phantomSelection.spec.ts` | 2 | C | A 1, S1 1 |
| `primitives.spec.ts` | 1 | C | A 1 |
| `projectCreate.spec.ts` | 5 | C | A 1, S1 1, S2 3 |
| `refreshStates.spec.ts` | 10 | C | A 7, S1 1, S2 2 |
| `reportBackgroundLoading.spec.ts` | 6 | B | A 6 |
| `reportDefectsPicker.spec.ts` | 9 | B | A 1, S1 8 |
| `reportDefectsTabLink.spec.ts` | 5 | B | S1 5 |
| `reportDefectsUx.spec.ts` | 7 | B | A 1, S1 3, S2 3 |
| `reportDetailSheet.spec.ts` | 19 | B | A 15, S1 3, S2 1 |
| `reportFilterGroups.spec.ts` | 8 | B | F 8 |
| `reportRunSuggestions.spec.ts` | 5 | B | S1 5 |
| `reportV3List.spec.ts` | 11 | B | A 3, S1 7, S2 1 |
| `runTotals.spec.ts` | 1 | C | A 1 |
| `runViewAndMarkers.spec.ts` | 3 | C | A 3 |
| `scrollLaw.spec.ts` | 2 | C | A 2 |
| `shellNavOverhaul.spec.ts` | 1 | C | A 1 |
| `sidebarChrome.spec.ts` | 2 | C | A 1, S2 1 |
| `spaceMarkLetter.spec.ts` | 1 | C | A 1 |
| `testRunReport.spec.ts` | 14 | B | A 12, S1 1, S2 1 |
| `virtualProjectsSpaceBinding.spec.ts` | 1 | C | S2 1 |

THE HEAD READING (`197c6946`, `qwr-vitest-head.log`: `Tests 245 failed`, `Test Files 45 failed`): four rows green and never annotated (67, 105, 106, 221) and row 107 lifted at the landing; the quarantined set is 244 tests in 44 files, the table above less `caseCollab.spec.ts`, `defectsWorkflows.spec.ts` and `detectionPolicyForm.spec.ts`, and `reportV3List.spec.ts` at 10.

### B. The enumerated tests (249)

| # | File under `web/tests/` | describe > test | Cluster |
| --- | --- | --- | --- |
| 1 | `appLanding.spec.ts` | AppLanding, the opening route (§1.3) > step 1: the user pref default_project wins (validated against the known list) | A |
| 2 | `appLanding.spec.ts` | AppLanding, the opening route (§1.3) > step 1b: a STALE pref (deleted project / revoked grant) falls through, never a dead route | A |
| 3 | `appLanding.spec.ts` | AppLanding, the opening route (§1.3) > step 2: no pref → localStorage lastProject (validated) | A |
| 4 | `appLanding.spec.ts` | AppLanding, the opening route (§1.3) > step 3: no pref, no history → the first known project | A |
| 5 | `appLanding.spec.ts` | AppLanding, the opening route (§1.3) > step 4: an empty install lands on the projects overview | A |
| 6 | `appLanding.spec.ts` | AppLanding, the opening route (§1.3) > unreadable prefs fall through to the local steps (never a dead end) | A |
| 7 | `attachmentCompareViews.spec.ts` | diffTeaser, the pure first-hunk preview > reads one context line + the first hunk, counts the rest honestly | P |
| 8 | `attachmentCompareViews.spec.ts` | diffTeaser, the pure first-hunk preview > caps the changed lines and truncates huge lines; identical text previews nothing | P |
| 9 | `attachmentCompareViews.spec.ts` | TextCompare, Allure TestResultDiff anatomy on jsdiff > defaults to unified + lines with the exact toolbar | P |
| 10 | `attachmentCompareViews.spec.ts` | TextCompare, Allure TestResultDiff anatomy on jsdiff > tints removed and added chunks with their glyphs (lines default) | P |
| 11 | `attachmentCompareViews.spec.ts` | TextCompare, Allure TestResultDiff anatomy on jsdiff > chars granularity re-chunks inline | P |
| 12 | `attachmentCompareViews.spec.ts` | TextCompare, Allure TestResultDiff anatomy on jsdiff > side-by-side mode renders the Base plain column and the Current chunk column | P |
| 13 | `attachmentCompareViews.spec.ts` | TextCompare, Allure TestResultDiff anatomy on jsdiff > identical texts say the muted identical mark and tint nothing | P |
| 14 | `attachmentCompareViews.spec.ts` | OnionSkin, the one custom image mode > renders both screenshots stacked with a labeled blend slider | P |
| 15 | `attachmentCompareViews.spec.ts` | OnionSkin, the one custom image mode > the blend drives the cross-fade and emits for persistence | P |
| 16 | `attachmentCompareViews.spec.ts` | AttachmentPairView, collapsed by default, previews inline > every pair renders COLLAPSED: the fold is inert, the row is the disclosure | P |
| 17 | `attachmentCompareViews.spec.ts` | AttachmentPairView, collapsed by default, previews inline > an identical pair fetches NO bytes while collapsed and reads the quiet mark | P |
| 18 | `attachmentCompareViews.spec.ts` | AttachmentPairView, collapsed by default, previews inline > a different-textual pair previews the first diff hunk while collapsed | P |
| 19 | `attachmentCompareViews.spec.ts` | AttachmentPairView, collapsed by default, previews inline > an identical textual pair shows NO teaser (sameness is a mark, not a preview) | P |
| 20 | `attachmentCompareViews.spec.ts` | AttachmentPairView, collapsed by default, previews inline > a different-image pair previews a thumbnail pair with Open compare | P |
| 21 | `attachmentCompareViews.spec.ts` | AttachmentPairView, image pairs (the upstream island reused) > pairs by name, flags content-differs, and relabels the sides Base/Current | P |
| 22 | `attachmentCompareViews.spec.ts` | AttachmentPairView, image pairs (the upstream island reused) > pins side-by-side by default (upstream lacks initialMode) | P |
| 23 | `attachmentCompareViews.spec.ts` | AttachmentPairView, image pairs (the upstream island reused) > a persisted mode is the pin (the mode persists per kind) | P |
| 24 | `attachmentCompareViews.spec.ts` | AttachmentPairView, image pairs (the upstream island reused) > clicking an upstream tab persists the mode for the next pair | P |
| 25 | `attachmentCompareViews.spec.ts` | AttachmentPairView, image pairs (the upstream island reused) > the canvas diff feeds the diff mode; identical-under-tolerance says so | P |
| 26 | `attachmentCompareViews.spec.ts` | AttachmentPairView, image pairs (the upstream island reused) > when the diff image cannot be computed, the modes degrade honestly (no diff tab, note shown) | P |
| 27 | `attachmentCompareViews.spec.ts` | AttachmentPairView, image pairs (the upstream island reused) > the onion toggle swaps the island for the blend view (and back) | P |
| 28 | `attachmentCompareViews.spec.ts` | AttachmentPairView, text pairs render TextCompare alone (S5) > expanding mounts the unified diff view with both sides loaded | P |
| 29 | `attachmentCompareViews.spec.ts` | AttachmentPairView, text pairs render TextCompare alone (S5) > a side over the 512KB cap degrades to the download note (no silent truncation) | P |
| 30 | `attachmentCompareViews.spec.ts` | AttachmentPairView, other families and one-sided rows > a video pair renders both players side-by-side (after the expand) | P |
| 31 | `attachmentCompareViews.spec.ts` | AttachmentPairView, other families and one-sided rows > a base-only download-kind row shows the single side honestly | P |
| 32 | `attachmentCompareViews.spec.ts` | AttachmentPairView, other families and one-sided rows > a missed side says so, never a broken player | P |
| 33 | `attachmentCompareViews.spec.ts` | AttachmentCompare, differences first, identical grouped last > orders content-differs and one-sided rows before the collapsed identical group | P |
| 34 | `attachmentCompareViews.spec.ts` | AttachmentCompare, differences first, identical grouped last > renders the empty state | P |
| 35 | `attachmentHtmlRender.spec.ts` | the bug: served-as-text/plain html renders the PAGE, not the source > the object URL is re-typed to text/html when the serving policy downgraded it | M |
| 36 | `attachmentHtmlRender.spec.ts` | the bug: served-as-text/plain html renders the PAGE, not the source > an already-text/html blob passes through without a copy | M |
| 37 | `attachmentHtmlRender.spec.ts` | adversarial: scripts never execute, app storage stays unreachable > the default sandbox carries NO allow-* flags: no scripts, no same-origin, no navigation | M |
| 38 | `attachmentHtmlRender.spec.ts` | adversarial: scripts never execute, app storage stays unreachable > the per-project allow_html_scripts setting grants allow-scripts but NEVER allow-same-origin | M |
| 39 | `attachmentHtmlRender.spec.ts` | adversarial: scripts never execute, app storage stays unreachable > a script-carrying attachment rides the bytes untouched but stays inert (the sandbox is the gate, not sanitization) | M |
| 40 | `attachmentHtmlRender.spec.ts` | adversarial: scripts never execute, app storage stays unreachable > the fullscreen modal renders the SAME sandboxed iframe (no weaker second surface) | M |
| 41 | `attachmentHtmlRender.spec.ts` | honest degradation + the source toggle > oversized html stays download-only: no iframe, the too-large note (inline AND modal) | M |
| 42 | `attachmentHtmlRender.spec.ts` | honest degradation + the source toggle > a failed fetch renders the error state, never a blank frame | M |
| 43 | `attachmentHtmlRender.spec.ts` | honest degradation + the source toggle > the source view stays: the toggle swaps the rendered page for the code | M |
| 44 | `attachmentPairing.spec.ts` | pairAttachments, the pairing law > pairs by name across the sides and flags one-sided rows | P |
| 45 | `attachmentPairing.spec.ts` | pairAttachments, the pairing law > duplicate names pair by occurrence (in order), never last-wins | P |
| 46 | `attachmentPairing.spec.ts` | pairAttachments, the pairing law > unequal hashes read content-differs even when the name matches | P |
| 47 | `attachmentPairing.spec.ts` | pairAttachments, the pairing law > the occurrence key is unique per row (stable v-for key) | P |
| 48 | `attachmentPairing.spec.ts` | compareFamily, comparison by kind > image kinds (any image mime) compare as image | P |
| 49 | `attachmentPairing.spec.ts` | compareFamily, comparison by kind > the text family (text/csv/html/markdown/echarts/json) compares as text | P |
| 50 | `attachmentPairing.spec.ts` | compareFamily, comparison by kind > mismatched kinds honestly fall to other (never a forced diff) | P |
| 51 | `attachmentPairing.spec.ts` | compareFamily, comparison by kind > a missing side adopts the present side family (single-side preview) | P |
| 52 | `attachmentPairing.spec.ts` | compareFamily, comparison by kind > the chip classification mirrors the serving sets (png→image, undeclared names by extension) | P |
| 53 | `attachmentPairing.spec.ts` | compareModePrefs, the image mode persists per kind (S5 retired the text pair's own mode) > defaults to next-to-each-other (the spec default) | P |
| 54 | `attachmentPairing.spec.ts` | compareModePrefs, the image mode persists per kind (S5 retired the text pair's own mode) > round-trips without crosstalk | P |
| 55 | `attachmentPairing.spec.ts` | compareModePrefs, the image mode persists per kind (S5 retired the text pair's own mode) > garbage storage falls back to the default (never breaks the toolbar) | P |
| 56 | `attachmentPairing.spec.ts` | diffPixelBuffers, the pure pixel core > identical buffers change nothing and count zero | P |
| 57 | `attachmentPairing.spec.ts` | diffPixelBuffers, the pure pixel core > deltas within tolerance count as the same pixel | P |
| 58 | `attachmentPairing.spec.ts` | diffPixelBuffers, the pure pixel core > a moved pixel is highlighted and counted (the failed-status red) | P |
| 59 | `attachmentPairing.spec.ts` | diffPixelBuffers, the pure pixel core > shrinkage reads as a change: missing current pixels stay visible as a wash | P |
| 60 | `attachmentPairing.spec.ts` | diffPixelBuffers, the pure pixel core > a custom highlight color is honored | P |
| 61 | `attachmentPairing.spec.ts` | diffPixelBuffers, the pure pixel core > size mismatch is an error (the caller owns the union rectangle) | P |
| 62 | `boardWidgetView.spec.ts` | the route > resolves by name with meta.bare, and renders the widget SOLO (one request for ONE widget) | A |
| 63 | `boardWidgetView.spec.ts` | the route > not-found states: an unknown board, an unknown widget | A |
| 64 | `boardWidgetView.spec.ts` | the inherited URL filter grammar (§5.2) > ?v.*, ?filter, ?from/&to compose into the widget request (pinned AND quick AND ad-hoc) | A |
| 65 | `boardWidgetView.spec.ts` | the inherited refresh cadence (?refresh=) > re-fetches the widget on the timer (the URL token overrides the doc default; a change re-arms) | A |
| 66 | `boardWidgetView.spec.ts` | B1B-08 (fix-b1b-musts): the bare error states carry the design tokens > the not-found/loading states are token-styled AND centered in the embed viewport (no chrome) | A |
| 67 | `caseCollab.spec.ts` | the case detail header owns responsibility (task 2.2 after fix-case-view) > performs the one-click assign-me from the header | A (LIFTED AT HEAD `197c6946`: green in the HEAD run, never annotated; a toast read at an instant, the sweep's, L1) |
| 68 | `caseShellParity.spec.ts` | the split (the shared useSplitWidth model, the report's law) > the divider wears the bounds triad; ←/→ step ±32px, Home/End the bounds, keys persist | A |
| 69 | `caseShellParity.spec.ts` | the split (the shared useSplitWidth model, the report's law) > a pointer drag persists on RELEASE only; the stored pick survives a remount | A |
| 70 | `caseShellParity.spec.ts` | the split (the shared useSplitWidth model, the report's law) > double-click resets to the default AND FORGETS the stored pick (it follows the pane again) | A |
| 71 | `dashboardChartLabels.spec.ts` | the builders carry the context (§6.2/§6.4) > verdictTrendOption: the dark scheme drives the status palette | A |
| 72 | `dashboardShellRoutes.spec.ts` | the nested dashboards routes (§2.1) > '' (name 'dashboards') resolves the DEFAULT board and replace()s to it | A |
| 73 | `dashboardShellRoutes.spec.ts` | the nested dashboards routes (§2.1) > a FRESH landing ignores nothing: no session mirror → defaultId; with the session mirror → restored | A |
| 74 | `dashboardShellRoutes.spec.ts` | the nested dashboards routes (§2.1) > a project with NO boards: the landing STAYS and renders the template picker | A |
| 75 | `dashboardShellRoutes.spec.ts` | the nested dashboards routes (§2.1) > board-edit is a ROUTE: the same board under /edit mounts the builder (a PERSONAL board needs no gate) | A |
| 76 | `dashboardShellRoutes.spec.ts` | the nested dashboards routes (§2.1) > leaving board-edit with an UNSAVED draft raises the inline confirm bar and BLOCKS | A |
| 77 | `dashboardShellRoutes.spec.ts` | the nested dashboards routes (§2.1) > Keep editing stays; Save-and-leave saves the doc and follows the original target | S1 |
| 78 | `dashboardTabs.spec.ts` | Alt+Arrow reorder + drag order persist to the user tabs > Alt+ArrowRight swaps the focused tab with its neighbor and PUTs the order | A |
| 79 | `dashboardTabs.spec.ts` | Alt+Arrow reorder + drag order persist to the user tabs > Alt+Arrow on an OVERFLOWED (appended) tab moves the RIGHT board, the full-list index, never the visible one (review defect 4) | A |
| 80 | `dashboardTabs.spec.ts` | the More popover (§2.2) > a pin toggle on an UNPINNED board materializes the tabs WITH it | A |
| 81 | `dashboardTabs.spec.ts` | the tab context menu (§2.2) > Set as my default PUTs the dashboards user pref for this project | A |
| 82 | `dashboards.spec.ts` | DashboardsManage, the full list (the old DashboardsView, now the manage child) > EMPTY state lands on the template picker (never a blank page) | A |
| 83 | `dashboards.spec.ts` | DashboardsManage, the full list (the old DashboardsView, now the manage child) > create-from-template POSTs the template doc as a personal dashboard | S1 |
| 84 | `dashboardsUxOverhaul.spec.ts` | blocker 3: the leave bar saves ONCE > Save-and-leave issues exactly ONE PUT, one toast, and follows the original target | A |
| 85 | `dashboardsUxOverhaul.spec.ts` | major 8: the filter bar sits DIRECTLY under the tabs > the filter bar precedes the board title and the widget grid | A |
| 86 | `dashboardsUxOverhaul.spec.ts` | major 8: the empty board teaches instead of blanking > a widget-less board renders the EmptyState with the Edit verb; the verb opens edit mode | A |
| 87 | `dashboardsUxOverhaul.spec.ts` | major 8: the empty board teaches instead of blanking > a PROJECT board the caller cannot maintain offers the fork verb (Edit a copy) | S2 |
| 88 | `dashboardsUxOverhaul.spec.ts` | major 8: Esc exits the bare/TV board > Esc on a bare board returns to nav-on, filters riding along | A |
| 89 | `dashboardsUxOverhaul.spec.ts` | major 8: Esc exits the bare/TV board > Esc in TV mode exits both tv and nav | A |
| 90 | `dashboardsUxOverhaul.spec.ts` | major 8: the dirty-draft close guard and the leave bar focus > a dirty draft arms beforeunload; a clean draft does not | S1 |
| 91 | `dashboardsUxOverhaul.spec.ts` | major 8: the dirty-draft close guard and the leave bar focus > the leave bar takes focus on Keep editing, and Esc keeps editing (the safe action) | S1 |
| 92 | `defectCompareGroups.spec.ts` | the base selector (B3/S3: the endpoint stays authoritative, the trigger is the ONE anatomy) > lists the loaded matches, marks the resolved base, pushes ?base= | A |
| 93 | `defectCompareGroups.spec.ts` | the base selector (B3/S3: the endpoint stays authoritative, the trigger is the ONE anatomy) > the Oldest default entry clears ?base | S1 |
| 94 | `defectsFloorsFx.spec.ts` | FX-4 floors and caps, the defect view type laws > M6: the swept heads read the R12 head law (sm 600, sentence case, no tracking) | A |
| 95 | `defectsFloorsFx.spec.ts` | FX-4 floors and caps, the defect view type laws > m8: no em-dashes in visible copy (comment-stripped zone scan) | A |
| 96 | `defectsRunsParity.spec.ts` | the ONE runs surface: suggestion-vs-confirmed DOM parity > the retry law renders identically: the attempt list carries per-attempt match flags | M |
| 97 | `defectsRunsPolish.spec.ts` | the roving keyboard tree (item 8) > → expands a collapsed group and walks into its rows; → on a row opens its disclosure | M |
| 98 | `defectsRunsPolish.spec.ts` | the roving keyboard tree (item 8) > Enter OPENS: a group toggles its band, a row follows its result link | A |
| 99 | `defectsShellRedesign.spec.ts` | the split width on load (V3-A R3: the report px model, key tor.defects.listWidth) > clamps a saved out-of-bounds width on mount, exactly as a resize would | A |
| 100 | `defectsSuggestionLifecycle.spec.ts` | SuggestionOverview (the sticky dismiss ledger + the reopen) > shows the quiet counter and the until rule on a dismissed row | T |
| 101 | `defectsSuggestionLifecycle.spec.ts` | SuggestionOverview (the sticky dismiss ledger + the reopen) > states the indefinite rule and offers the reopen verb | T |
| 102 | `defectsSuggestionLifecycle.spec.ts` | SuggestionOverview (the sticky dismiss ledger + the reopen) > renders the split lineage and the fold redirect | T |
| 103 | `defectsSuggestionLifecycle.spec.ts` | SignatureTab claimed shapes (the fingerprint registry) > lists the claimed shapes with provenance (never the defect’s own) | T |
| 104 | `defectsSuggestionLifecycle.spec.ts` | SignatureTab claimed shapes (the fingerprint registry) > removes a claim through the two-step verb and reports the split | T |
| 105 | `defectsWorkflows.spec.ts` | the T2 strips (exact §1.3 copy, the V3 words) > #1 confirm-as-new: T2 over one occurrence, T0 at one | A (LIFTED AT HEAD `197c6946`: green in the HEAD run, never annotated; a toast read at an instant, the sweep's, L1) |
| 106 | `defectsWorkflows.spec.ts` | the T2 strips (exact §1.3 copy, the V3 words) > #2 merge: the old callout became the strip; the toast offers Broaden pattern | A (LIFTED AT HEAD `197c6946`: green in the HEAD run, never annotated; a toast read at an instant, the sweep's, L1) |
| 107 | `detectionPolicyForm.spec.ts` | the older spelling > read-only in product words until the dialog's confirm PUTs the server's recipe | A (LIFTED AT NO SHA: a load-dependent toast read, red in 1 of 5 readings and green in 3 after-state readings of identical code; ledgered to the sweep as a flake that must wait on a stable fact, L1) |
| 108 | `docsLinks.spec.ts` | docs link registry (redo-docs task 13) > one registry entry per guides page (the deep-link contract) | A |
| 109 | `echartsCore.spec.ts` | chart theme flip (echartsCore + useChartTheme) > useChartTheme registers the themes ON SETUP (not only on flip) | P |
| 110 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > default: exactly one tab, Suites, no phantom tabs (no Flat unless offered) | A |
| 111 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > offerFlat pins the Flat entry FIRST, always, even under the hide-all | A |
| 112 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > picking Flat switches mode: no tree refetch, group-by announces flat, the pref persists | S1 |
| 113 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > the remembered choice restores DURABLY from the user-pref plane (across sessions) | A |
| 114 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > the SESSION pick beats a stale durable pref (a failed PUT must not strand the old choice) | S1 |
| 115 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > a HIDDEN remembered tab falls back to the FIRST VISIBLE grouping, not the project default (default ≠ first tab) | A |
| 116 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > the setting’s order renders verbatim (behaviors before suites) | A |
| 117 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > the project’s default group_by picks the opening tab (when in the list) | A |
| 118 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > a default OUTSIDE the tab list never applies (no phantom tab renders) | A |
| 119 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > the session pick survives a remount and outranks the project default | S1 |
| 120 | `groupingSettings.spec.ts` | the sidebar tabs come from the tree API (one source) > a non-array groupings payload (old mock/endpoint drift) keeps the Suites floor | A |
| 121 | `groupingSettings.spec.ts` | custom label hierarchies ride the grouping dropdown (report-v3) > a custom:<id> grouping renders with its NAME + ICON and drives the tree with its token | A |
| 122 | `intentTokenMigration.spec.ts` | status hues never carry UI intent (explicit-allowlist gate) > every --color-status-* reader is explicitly ledgered (status-TRUE, pending, or zone-conflict) | A |
| 123 | `listsScrollTables.spec.ts` | TorToolbarMore (the compact ⋯, the shell More grammar) > opens on the trigger (aria-expanded + the menu), fires an item, returns focus, closes | S2 |
| 124 | `listsScrollTables.spec.ts` | TorToolbarMore (the compact ⋯, the shell More grammar) > Escape closes with focus returned; a pointerdown outside closes; toggles carry the check glyph; disabled items do not fire | T |
| 125 | `listsScrollTables.spec.ts` | the compact toolbar swap (TestRunsView, §2.4 + §2.5) > compact: Auto + refresh stay inline (§2.5 live law); Show hidden / Latest per group / CSV collapse behind the ⋯ | A |
| 126 | `listsScrollTables.spec.ts` | the compact toolbar swap (TestRunsView, §2.4 + §2.5) > compact: firing Show hidden from the ⋯ drives the same ?show=hidden navigation | T |
| 127 | `liveTreeMerge.spec.ts` | live tree merge: a seeder streams batches while the tree renders > across N waves: collapsed stays collapsed, open stays open, counts tick IN PLACE, mounts pinned, scroll preserved | A |
| 128 | `liveTreeMerge.spec.ts` | live tree merge: a seeder streams batches while the tree renders > the store owns expansion: a remount restores the open set for the same run+grouper | S1 |
| 129 | `liveTreeMerge.spec.ts` | live tree merge: a seeder streams batches while the tree renders > a collapsed group's cache rides the wave: re-expand is INSTANT and fresh (never stale) | S1 |
| 130 | `liveTreeMerge.spec.ts` | live tree merge: a seeder streams batches while the tree renders > an OPEN path under a COLLAPSED ancestor keeps its merged cache: re-expanding reveals it open and fresh | S1 |
| 131 | `liveTreeMerge.spec.ts` | live tree merge: a seeder streams batches while the tree renders > a purged group prunes cleanly: the row goes, and its subtree open state goes with it | S1 |
| 132 | `liveTreeMerge.spec.ts` | live tree merge: a seeder streams batches while the tree renders > a FAILED refresh wave keeps the loaded tree and the open set (no wipe on error) | S1 |
| 133 | `liveTreeMerge.spec.ts` | live tree merge: a seeder streams batches while the tree renders > a FILTER move keeps user-opened branches (levels merge under the new filter) | S1 |
| 134 | `liveTreeMerge.spec.ts` | the report view: SSE waves stream through the full chain > collapsed groups stay collapsed and rows never remount across SSE settles | A |
| 135 | `navRailRound3.spec.ts` | the selector trigger joins the one-line grid (the x30/cx42 defect) > source: the label AND the placeholder carry the whole 6px inset (16 − 2 wrap − 8 sidenav) | A |
| 136 | `navRailRound3.spec.ts` | the state-constant rows (the 4.5px climb + the tail’s 8px ride) > source: the mini info button grows its row back to the one row height (4px block margins) | A |
| 137 | `phantomSelection.spec.ts` | phantom selection (item 6) > selecting + expanding a group rings ONLY the group, never its sibling leaves | A |
| 138 | `phantomSelection.spec.ts` | phantom selection (item 6) > a leaf click rings exactly that leaf (id-precise), never its siblings | S1 |
| 139 | `primitives.spec.ts` | DashboardView (promoted projects overview) > item 1: CARDS by default, a card per project; the toggle swaps to the list table and persists (localStorage) | A |
| 140 | `projectCreate.spec.ts` | New project, the dialog flow > creates through the API and navigates into the fresh project | A |
| 141 | `projectCreate.spec.ts` | New project, the dialog flow > omits the description when blank (undefined, never an empty string) | S2 |
| 142 | `projectCreate.spec.ts` | New project, the dialog flow > keeps the dialog open with the honest collision error on 409 | S2 |
| 143 | `projectCreate.spec.ts` | New project, the dialog flow > a blank name never reaches the API (submit disabled) | S2 |
| 144 | `projectCreate.spec.ts` | New project, the dialog flow > Esc closes the dialog without creating | S1 |
| 145 | `refreshStates.spec.ts` | report: a failed refresh keeps the loaded report (B1) > a failed live settle keeps the report on screen with the stale note, never the boot error | A |
| 146 | `refreshStates.spec.ts` | report: a failed refresh keeps the loaded report (B1) > the stale note clears after a successful retry | A |
| 147 | `refreshStates.spec.ts` | report: a failed refresh keeps the loaded report (B1) > a boot failure shows the shared resource state WITH retry (C2, fix-one-shell); the retry recovers | A |
| 148 | `refreshStates.spec.ts` | report: a failed refresh keeps the loaded report (B1) > a missing run (404) renders the NOT-FOUND mode: no Retry, the way back instead (C2) | A |
| 149 | `refreshStates.spec.ts` | report: a failed refresh keeps the loaded report (B1) > a failed fetch for a DIFFERENT run never shows the old run: the boot error takes over | A |
| 150 | `refreshStates.spec.ts` | report: the old run never survives a run switch (B1/B2 ownership) > a run switch whose DETAIL lands but whose results fail drops the old run's flat set | A |
| 151 | `refreshStates.spec.ts` | fix-meta-tab: the fresh-run meta law on the live lane > results landing return the default to Tests, ONCE, through the live settle | S2 |
| 152 | `refreshStates.spec.ts` | fix-meta-tab: the fresh-run meta law on the live lane > a viewer who touched the strip keeps their tab when results land (the pick guard) | S2 |
| 153 | `refreshStates.spec.ts` | report: a failed results refresh never empties the tree (B2) > a failed results fetch keeps the flat set and the stale note names the results | A |
| 154 | `refreshStates.spec.ts` | report: a live settle never blanks the defects/attachments tabs (B3) > rows stay visible while the fan-out refetch hangs (the loading guard) | S1 |
| 155 | `reportBackgroundLoading.spec.ts` | finished runs: cheap-check first, cadence-gated (3.1, 3.4) > a polling tick does the LIGHT check only, no heavy refetch while the summary is unchanged | A |
| 156 | `reportBackgroundLoading.spec.ts` | finished runs: cheap-check first, cadence-gated (3.1, 3.4) > the 45s cadence: past the window, the interval ticks the next check | A |
| 157 | `reportBackgroundLoading.spec.ts` | finished runs: cheap-check first, cadence-gated (3.1, 3.4) > visibilitychange (tab re-focus) checks immediately, bypassing the cadence | A |
| 158 | `reportBackgroundLoading.spec.ts` | finished runs: cheap-check first, cadence-gated (3.1, 3.4) > a CHANGED summary escalates: the heavy true-up runs and the header follows | A |
| 159 | `reportBackgroundLoading.spec.ts` | finished runs: cheap-check first, cadence-gated (3.1, 3.4) > key-order drift in the counters NEVER reads as a change (review fix: stableJson) | A |
| 160 | `reportBackgroundLoading.spec.ts` | NO-FLICKER: unchanged data never rebuilds (3.2) > a LIVE settle with identical data keeps identities: no watcher re-fan-out, rows survive | A |
| 161 | `reportDefectsPicker.spec.ts` | the Defects tab AS THE MAIN VIEW (fix-defect-surfaces-2 C: the flat unified list + the full detail) > the feed landing PICKS the first row: the flat list names the run's defects, the full detail + the run-scoped tests ride RIGHT | S1 |
| 162 | `reportDefectsPicker.spec.ts` | the Defects tab AS THE MAIN VIEW (fix-defect-surfaces-2 C: the flat unified list + the full detail) > a test click in the run-scoped list opens the detail on the REPORT's detail plane while the flat list STAYS (the owner's refinement: same location the test details are) | S1 |
| 163 | `reportDefectsPicker.spec.ts` | the Defects tab AS THE MAIN VIEW (fix-defect-surfaces-2 C: the flat unified list + the full detail) > switching rows with a test OPEN never touches it (the membership law is GONE: picking a defect never closes an open test) | S1 |
| 164 | `reportDefectsPicker.spec.ts` | the Defects tab AS THE MAIN VIEW (fix-defect-surfaces-2 C: the flat unified list + the full detail) > the back law stays pinned: Back from a defect-tab test lands on the defect tab with its list intact | S1 |
| 165 | `reportDefectsPicker.spec.ts` | the Defects tab AS THE MAIN VIEW (fix-defect-surfaces-2 C: the flat unified list + the full detail) > the honest loading: the defects feed skeletons the LIST, the occurrence walk skeletons the run-scoped tests | S1 |
| 166 | `reportDefectsPicker.spec.ts` | the Defects tab AS THE MAIN VIEW (fix-defect-surfaces-2 C: the flat unified list + the full detail) > the DEBOUNCE FLUSH: opening the Defects tab fires the feed NOW, not at the trailing 250ms (the timing numbers named the pause) | S1 |
| 167 | `reportDefectsPicker.spec.ts` | the report's other surfaces: the same honest loading (the owner's report 2 sweep) > the tests tree and the flat set skeleton their first load (never a text-only pause) | A |
| 168 | `reportDefectsPicker.spec.ts` | the report's other surfaces: the same honest loading (the owner's report 2 sweep) > the Meta and Attachments tabs skeleton the envelope's first load | S1 |
| 169 | `reportDefectsPicker.spec.ts` | the report's other surfaces: the same honest loading (the owner's report 2 sweep) > the test detail's document fetch renders the detail's own shape (the owner's report 3) | S1 |
| 170 | `reportDefectsTabLink.spec.ts` | the report's Defects tab (fix-defect-surfaces-2 C: the FLAT LIST + the full detail) > a row click selects in-pane and the FULL DefectView mounts for the picked defect (every tab, the run-scoped tests above it) | S1 |
| 171 | `reportDefectsTabLink.spec.ts` | the report's Defects tab (fix-defect-surfaces-2 C: the FLAT LIST + the full detail) > the selected defect shows ALL its tests in THIS run in the RIGHT list; a test click opens the detail RIGHT (the #rid law, the list stays) | S1 |
| 172 | `reportDefectsTabLink.spec.ts` | the report's Defects tab (fix-defect-surfaces-2 C: the FLAT LIST + the full detail) > the queue rides the tab through the RUN-SCOPED feed only (?testrun=): no queue rows when this run pends none; no merge-candidate lane | S1 |
| 173 | `reportDefectsTabLink.spec.ts` | the report's Defects tab (fix-defect-surfaces-2 C: the FLAT LIST + the full detail) > the structured filter narrows WITHIN the run (the defects context, testrun-scoped) | S1 |
| 174 | `reportDefectsTabLink.spec.ts` | the report's Defects tab (fix-defect-surfaces-2 C: the FLAT LIST + the full detail) > the footer link keeps the registry reachable, scoped to this run ("This run in Defects →") | S1 |
| 175 | `reportDefectsUx.spec.ts` | task 6: the OR group matches the UNION (the owner: "clearly the first should show something as well since it is ORed") > name ~ a or name ~ b shows BOTH terms matches, never the intersection | S2 |
| 176 | `reportDefectsUx.spec.ts` | task 6: the OR group matches the UNION (the owner: "clearly the first should show something as well since it is ORed") > FIX ROUND 1, a MIXED chain (name \| status) sends NO wire: the fetch stays a superset of the union, the client narrows per chain | S2 |
| 177 | `reportDefectsUx.spec.ts` | task 6: the OR group matches the UNION (the owner: "clearly the first should show something as well since it is ORed") > a quick status token rides the wire in the tree filter, grouped only when a top-level OR exists | S1 |
| 178 | `reportDefectsUx.spec.ts` | task 5: the quick filters are REAL TOKENS (the owner: "add them as proper filter into the filter input") > the status row writes/removes status tokens in the bar; Failures writes the in= form | S1 |
| 179 | `reportDefectsUx.spec.ts` | task 5: the quick filters are REAL TOKENS (the owner: "add them as proper filter into the filter input") > Retry and Flaky write their own tokens and derive their on-state back from the model | S1 |
| 180 | `reportDefectsUx.spec.ts` | task 2: panes persist across tab switches (the owner: "it should stay as it is") > a Tests -> Meta -> Tests round trip never remounts the tree sidebar | S2 |
| 181 | `reportDefectsUx.spec.ts` | task 1: the level rail beside the hierarchy selector (the owner: "Open the different levels") > renders one button per named level plus the grouping button, and opens the tree TO the clicked level | A |
| 182 | `reportDetailSheet.spec.ts` | the compact posture: tree-only pane, the dead right pane replaced by the sheet > renders NO right pane and NO overview payload while the sheet is closed (the tree is the page) | A |
| 183 | `reportDetailSheet.spec.ts` | the compact posture: tree-only pane, the dead right pane replaced by the sheet > overhaul-test-detail: the fold is RETIRED, every tab body owns the full height below the strip at compact too | A |
| 184 | `reportDetailSheet.spec.ts` | the compact posture: tree-only pane, the dead right pane replaced by the sheet > B0-19: at compact the ⋮ menu carries the External report item (the headrow chip yields its room); Full size reduces away | S1 |
| 185 | `reportDetailSheet.spec.ts` | the compact posture: tree-only pane, the dead right pane replaced by the sheet > fix-report-tab-hash: the tab hash law holds at compact, #tab=meta deep-links, a tab click writes the hash, a tab hash NEVER opens the sheet | A |
| 186 | `reportDetailSheet.spec.ts` | the sheet laws (§4 gate 4) > opening PUSHES the URL hash and the sheet carries the payload + the rightbar affordances | A |
| 187 | `reportDetailSheet.spec.ts` | the sheet laws (§4 gate 4) > hardware Back closes the sheet and the LIST SCROLL POSITION SURVIVES (the pane never unmounts) | S2 |
| 188 | `reportDetailSheet.spec.ts` | the sheet laws (§4 gate 4) > Escape closes the sheet the same way (the URL law: dismissal clears the hash) | A |
| 189 | `reportDetailSheet.spec.ts` | the sheet laws (§4 gate 4) > focus returns to the OPENER (the tree row) when the sheet closes | A |
| 190 | `reportDetailSheet.spec.ts` | the sheet laws (§4 gate 4) > the sheet's Back button dismisses via the URL law (the in-app back, never a dead button) | A |
| 191 | `reportDetailSheet.spec.ts` | the deep-link law (B1A-02): a URL selecting one test opens it at EVERY tier > a compact deep link (#res_ in the URL at mount) opens the DETAIL SHEET with that test | A |
| 192 | `reportDetailSheet.spec.ts` | the deep-link law (B1A-02): a URL selecting one test opens it at EVERY tier > History and Retries are reachable from the sheet (the tabs mount in the drawer) | A |
| 193 | `reportDetailSheet.spec.ts` | the deep-link law (B1A-02): a URL selecting one test opens it at EVERY tier > a deep link to a result BEYOND the loaded page (the id== fetch path) still opens the sheet | A |
| 194 | `reportDetailSheet.spec.ts` | the deep-link law (B1A-02): a URL selecting one test opens it at EVERY tier > a deep link to a DEAD #rid shows the honest missing state in the sheet, never the bare overview | A |
| 195 | `reportDetailSheet.spec.ts` | the deep-link law (B1A-02): a URL selecting one test opens it at EVERY tier > clearing the hash while the id== fetch is in flight CLOSES the sheet (no stuck loading trap) | A |
| 196 | `reportDetailSheet.spec.ts` | the Overview sheet (§2.4: the Overview button opens the sheet too) > opens as VIEW state (no hash write) and closes without a history entry | S1 |
| 197 | `reportDetailSheet.spec.ts` | the Overview sheet (§2.4: the Overview button opens the sheet too) > a selection TAKES the sheet over (the hash is the truth; the overview flag folds away) | S1 |
| 198 | `reportDetailSheet.spec.ts` | the tier law (§2.1: compact ≤640 · narrow 641–1023 · wide ≥1024) > NARROW gets the same sheet (§2.4 the report row: tree-only pane + the same sheet) | A |
| 199 | `reportDetailSheet.spec.ts` | the tier law (§2.1: compact ≤640 · narrow 641–1023 · wide ≥1024) > WIDE keeps the pane: no sheet exists, the payload renders in .rp-right (desktop never regresses) | A |
| 200 | `reportDetailSheet.spec.ts` | the tier law (§2.1: compact ≤640 · narrow 641–1023 · wide ≥1024) > a live tier flip closes/opens the sheet with the viewport (resize desktop ↔ phone) | A |
| 201 | `reportFilterGroups.spec.ts` | the recursive matcher (nested OR) + the recursive search tokens > (name~=login,status==failed) narrows the flat view to the login case only | F |
| 202 | `reportFilterGroups.spec.ts` | the recursive wire (chainWirePart + resultsWire) > an all-expressible group rides the tree filter with its parens intact | F |
| 203 | `reportFilterGroups.spec.ts` | the recursive wire (chainWirePart + resultsWire) > THE MIXED-CHAIN LAW INSIDE BRACKETS: a client-dim inner chain empties the whole wire | F |
| 204 | `reportFilterGroups.spec.ts` | the agreement law survives brackets (statusSet + replaceChips at depth) > status chips inside a group drive the quick buttons, and a click rewrites them in place | F |
| 205 | `reportFilterGroups.spec.ts` | the grammar gate: parens in an ordinary name stay a search word (review fix) > foo(bar) maps to a name chip, never verbatim RSQL the server rejects | F |
| 206 | `reportFilterGroups.spec.ts` | the grammar gate: parens in an ordinary name stay a search word (review fix) > testFoo(), a Java-style name, is a word too | F |
| 207 | `reportFilterGroups.spec.ts` | the grammar gate: parens in an ordinary name stay a search word (review fix) > STRUCTURAL brackets still ride the wire verbatim (the authoring path) | F |
| 208 | `reportFilterGroups.spec.ts` | the grammar gate: parens in an ordinary name stay a search word (review fix) > an unbalanced paren is a word, not a broken wire filter | F |
| 209 | `reportRunSuggestions.spec.ts` | the run's Defects tab: the pending suggestions in the FLAT LIST (fix-defect-surfaces-2 C) > a failing run with ZERO confirmed defects lists its pending suggestions as queue rows with per-run counts | S1 |
| 210 | `reportRunSuggestions.spec.ts` | the run's Defects tab: the pending suggestions in the FLAT LIST (fix-defect-surfaces-2 C) > the Suggested chip scopes the flat list to the queue rows (the main view's grammar) | S1 |
| 211 | `reportRunSuggestions.spec.ts` | the run's Defects tab: the pending suggestions in the FLAT LIST (fix-defect-surfaces-2 C) > a queue row opens the suggestion detail in the report's right plane (the registry law: the row never carries the verb) | S1 |
| 212 | `reportRunSuggestions.spec.ts` | the run's Defects tab: the pending suggestions in the FLAT LIST (fix-defect-surfaces-2 C) > a TIERED suggestion never confirms without the strip: the detail states the consequence first | S1 |
| 213 | `reportRunSuggestions.spec.ts` | the run's Defects tab: the pending suggestions in the FLAT LIST (fix-defect-surfaces-2 C) > a run whose failures all triaged clean keeps the honest empty state | S1 |
| 214 | `reportV3List.spec.ts` | item 2, the run-summary tabs carry counts > the spec scenario: Defects (2) badge, Attachments (4) badge over the GLOBALS, Tests default | S2 |
| 215 | `reportV3List.spec.ts` | item 7, live ordering > a Sort-by change re-sorts the TREE in place (no parent close/open) | S1 |
| 216 | `reportV3List.spec.ts` | item 8, the flat view: per-case rows + the full-ID subtitle > retries collapse to the LAST attempt with the retry icon+count badge and the full-ID subtitle | S1 |
| 217 | `reportV3List.spec.ts` | item 8, the flat view: per-case rows + the full-ID subtitle > the FLAKY case pins: earlier attempts failed, last passed, the collapsed row IS the last attempt (review item 5) | S1 |
| 218 | `reportV3List.spec.ts` | item 8, the flat view: per-case rows + the full-ID subtitle > the Retry quick filter reads the CASE level: only retried cases survive | S1 |
| 219 | `reportV3List.spec.ts` | item 8, the flat view: per-case rows + the full-ID subtitle > the pager walks the COLLAPSED rows in flat mode (1/2, not 1/4) | S1 |
| 220 | `reportV3List.spec.ts` | item 7, settle safety (review round) > a hide DURING a pending settle drops the timer: no refetch against the hidden run | S1 |
| 221 | `reportV3List.spec.ts` | item 7, settle safety (review round) > an SSE BURST coalesces into ONE settle: one list refetch, one tree re-read | A (LIFTED AT HEAD `197c6946`: green in the HEAD run, never annotated; a call count after a fixed sleep, the sweep's, L1) |
| 222 | `reportV3List.spec.ts` | item 7, settle safety (review round) > selection survives a re-sort that MOVES the selected row (flat) | S1 |
| 223 | `reportV3List.spec.ts` | item 2, tab-data edges (review round) > a clean run (no failures) settles the tabs: NO defects/attachments fetch, honest notes, no badges | A |
| 224 | `reportV3List.spec.ts` | item 2, tab-data edges (review round) > a LATE defects response never clobbers the next run’s tabs (seq guard) | A |
| 225 | `runTotals.spec.ts` | TorCounterBar: one line of status chips > the row reads Total (neutral) then the outcomes worst-first, each chip with its glyph | A |
| 226 | `runViewAndMarkers.spec.ts` | the report default is the OVERVIEW (item 2.1) > no hash: the right pane renders the composed overview dashboard, not an empty state | A |
| 227 | `runViewAndMarkers.spec.ts` | the report default is the OVERVIEW (item 2.1) > a #<hash> selection replaces the overview; `(< back)` returns to it | A |
| 228 | `runViewAndMarkers.spec.ts` | the report default is the OVERVIEW (item 2.1) > the (Overview) button is the explicit destination (closes a selection too) | A |
| 229 | `scrollLaw.spec.ts` | per-pane scroll law, the document never scrolls > the full-size dialog scrolls inside its own body, never the page | A |
| 230 | `scrollLaw.spec.ts` | per-pane scroll law, DOM structure > the report renders the two-panel grid with its own scrolling columns | A |
| 231 | `shellNavOverhaul.spec.ts` | blocker #1, every Settings entry point carries the current project > no route project: the remembered (known) LAST project rides the href | A |
| 232 | `sidebarChrome.spec.ts` | the info item (lane G3: expanded shows the text, not a button) > one gesture never opens-then-closes (fix round): touch taps, mouse clicks, and Enter all pin | S2 |
| 233 | `sidebarChrome.spec.ts` | the info item (lane G3: expanded shows the text, not a button) > mini: tap toggles the popover, tap-away closes, Escape closes (no hover-only path) | A |
| 234 | `spaceMarkLetter.spec.ts` | the rail’s space selector carries the mark grammar > the space options carry iconUrl: an iconed space renders the img, an iconless one the letter | A |
| 235 | `testRunReport.spec.ts` | the Failures quick filter (overhaul-test-detail: the tab retired, the owner’s one-gesture equivalent) > the tags menu’s message lane keeps its LAZY census feed (no fetch until the menu opens, the zero-failed-fetches law) | A |
| 236 | `testRunReport.spec.ts` | the build chip (add-run-identity-labels fix round: build.url is INGESTED executor data) > javascript:alert(document.domain) (javascript: scheme) renders NO anchor, the inert span chip | A |
| 237 | `testRunReport.spec.ts` | the build chip (add-run-identity-labels fix round: build.url is INGESTED executor data) > data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg== (data: scheme) renders NO anchor, the inert span chip | A |
| 238 | `testRunReport.spec.ts` | the build chip (add-run-identity-labels fix round: build.url is INGESTED executor data) >  jav ascript:alert(1) (scheme hidden behind a stripped control char) renders NO anchor, the inert span chip | A |
| 239 | `testRunReport.spec.ts` | the left panel contract > 3-DOT MENU KEYBOARD + ARIA (P1-6): haspopup/expanded, menuitem roles, danger Hide, Escape closes | A |
| 240 | `testRunReport.spec.ts` | the left panel contract > the status row: ONE control with FILLED count badges + the inline Sort-by trigger (P1-9) | A |
| 241 | `testRunReport.spec.ts` | the left panel contract > the tags menu lists the run’s label vocabulary and adds a chip | A |
| 242 | `testRunReport.spec.ts` | the left panel contract > the suggestion menu’s message lane lists the failure census and adds a quoted chip | S2 |
| 243 | `testRunReport.spec.ts` | the left panel contract > the Transition dropdown derives kinds from case history and filters the flat list | S1 |
| 244 | `testRunReport.spec.ts` | hide, 3-dot menu, ALWAYS a confirmation, navigate to the overview > the menu holds Hide and NEVER delete; hiding confirms then lands on the run overview | A |
| 245 | `testRunReport.spec.ts` | beyond-Allure views > full-size opens a centered dialog with ONLY the details | A |
| 246 | `testRunReport.spec.ts` | the draggable split + pane fill (add-report-refinements items 3+4; separator unified add-report-ux-refinements item 1) > the divider is the SHARED separator (WAI-ARIA, live values); ←/→ resize ±32px and persist; double-click resets | A |
| 247 | `testRunReport.spec.ts` | the draggable split + pane fill (add-report-refinements items 3+4; separator unified add-report-ux-refinements item 1) > a pointer drag resizes the LEFT pane; persistence lands on release and survives a remount | A |
| 248 | `testRunReport.spec.ts` | the tag/label popup → the search bar (add-report-refinements item 11, view wiring) > a tag chip Filter composes tag:<value> into the search bar and narrows the flat list | A |
| 249 | `virtualProjectsSpaceBinding.spec.ts` | DashboardView: virtual projects carry the (view) marker + derived space > list rows: the subline carries the binding and the honest member count | S2 |

### C. The 22 unhandled errors (the evidence run's `Errors 22 errors`)

Read from the log's `Unhandled Errors` section
(`suite-after.log:7016` to `:7490`), in its order. The reporter names
the file and the latest test that might have caused the error (the test
running, or the last one before the throw); the first line is the
error's own first line, at the log line named. Titles are rendered as
table B renders them. IN TABLE B: the latest test is a row of the
list, so the error may fall out of a test this change quarantines, and
the change may end it at that test's teardown (design 3, bound 5). NOT
IN TABLE B: the latest test passes at the evidence run (it is in no
table), or its file is outside the 47; no annotation of this change
may touch it, and the row is the sweep's. Twelve are in table B, ten
are not: `reportV3List.spec.ts` 3 and `defectsWorkflows.spec.ts` 5
(passing tests), `defectsRoute.spec.ts` 2 (a file outside the 47).

| # | Log line | File under `web/tests/` | The latest test | First line | Table B |
| --- | --- | --- | --- | --- | --- |
| 1 | `:7022` | `testRunReport.spec.ts` | the tags menu’s message lane keeps its LAZY census feed (no fetch until the menu opens, the zero-failed-fetches law) | `TypeError: originalHandler is not a function` | row 235 |
| 2 | `:7040` | `reportV3List.spec.ts` | a Sort-by change re-sorts the TREE in place (no parent close/open) | `TypeError: Cannot read properties of undefined (reading 'id')` | row 215 |
| 3 | `:7064` | `reportV3List.spec.ts` | SSE batch.ingested for THIS run triggers the debounced true-up (flat refetch + tree re-read) | `TypeError: Cannot read properties of null (reading 'placeholder')` | not in B (a passing test) |
| 4 | `:7082` | `reportV3List.spec.ts` | the FLAKY case pins: earlier attempts failed, last passed, the collapsed row IS the last attempt (review item 5) | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | row 217 |
| 5 | `:7100` | `reportV3List.spec.ts` | a hide DURING a pending settle drops the timer: no refetch against the hidden run | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | row 220 |
| 6 | `:7118` | `reportV3List.spec.ts` | an SSE BURST coalesces into ONE settle: one list refetch, one tree re-read | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | row 221 |
| 7 | `:7136` | `reportV3List.spec.ts` | open branches AND the selection survive an SSE tree refresh | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | not in B (a passing test) |
| 8 | `:7154` | `reportV3List.spec.ts` | open branches AND the selection survive an SSE tree refresh | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | not in B (a passing test) |
| 9 | `:7172` | `testRunReport.spec.ts` | the tags menu lists the run’s label vocabulary and adds a chip | `TypeError: originalHandler is not a function` | row 241 |
| 10 | `:7190` | `reportV3List.spec.ts` | a LATE defects response never clobbers the next run’s tabs (seq guard) | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | row 224 |
| 11 | `:7208` | `testRunReport.spec.ts` | the suggestion menu’s message lane lists the failure census and adds a quoted chip | `TypeError: originalHandler is not a function` | row 242 |
| 12 | `:7226` | `caseCollab.spec.ts` | performs the one-click assign-me from the header | `Error: [vitest] No "ApiError" export is defined on the "@/api/client" mock` | row 67 |
| 13 | `:7260` | `defectsWorkflows.spec.ts` | an outage never reads as an empty registry: the four feeds failing surfaces the load error, not the empty state (ux-overhaul #6) | `TypeError: Cannot read properties of undefined (reading 'id')` | not in B (a passing test) |
| 14 | `:7284` | `defectsWorkflows.spec.ts` | detail keys: i arms the invalidate strip; Esc on the strip cancels ONLY the strip (fix 5) | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | not in B (a passing test) |
| 15 | `:7302` | `defectsRoute.spec.ts` | leaving the defects route sends the pending T1 action exactly once | `Error: [vitest] No "storedKey" export is defined on the "@/api/client" mock` | not in B (the file is outside the 47) |
| 16 | `:7336` | `defectsRoute.spec.ts` | leaving the defects route sends the pending T1 action exactly once | `Error: [vitest] No "storedKey" export is defined on the "@/api/client" mock` | not in B (the file is outside the 47) |
| 17 | `:7370` | `defectsWorkflows.spec.ts` | browser/OS modifier combos pass through untouched (fix 3) | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | not in B (a passing test) |
| 18 | `:7388` | `defectsWorkflows.spec.ts` | Enter on a focused control activates the control, never the cursor row (fix 4) | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | not in B (a passing test) |
| 19 | `:7406` | `defectsWorkflows.spec.ts` | Enter on a focused control activates the control, never the cursor row (fix 4) | `TypeError: Cannot read properties of null (reading 'emitsOptions')` | not in B (a passing test) |
| 20 | `:7424` | `defectsRunsPolish.spec.ts` | → expands a collapsed group and walks into its rows; → on a row opens its disclosure | `TypeError: Cannot read properties of undefined (reading 'query')` | row 97 |
| 21 | `:7448` | `defectsRunsParity.spec.ts` | the retry law renders identically: the attempt list carries per-attempt match flags | `TypeError: Cannot read properties of undefined (reading 'query')` | row 96 |
| 22 | `:7472` | `scrollLaw.spec.ts` | the report renders the two-panel grid with its own scrolling columns | `Error: Missing required param "spaceId"` | row 230 |

THE ENDS AT THE LANDING: ended at the eleven teardowns of `reportV3List.spec.ts` (`qwr-exp2`: the file reads no Errors line), rows 2 to 8 and 10; ended with no edit in their file, rows 13, 14, 17, 18, 19 (`defectsWorkflows.spec.ts`, green at HEAD); ledgered to the sweep, rows 1, 9, 11, 12, 15, 16, 20, 21, 22 (`fix-web-red-set` design 3), of which 15 and 16 ended at `c44d5092`.
