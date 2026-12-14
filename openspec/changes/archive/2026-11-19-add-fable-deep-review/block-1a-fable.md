# Block 1a — Core journey (upload → testrun → report → triage): fable's judgment

VERDICT: NOT HAPPY (round 1) — open musts: B1A-01, B1A-02, B1A-03, B1A-04, B1A-05

Model: opus 5.5 (the fable-limit fallback). Advisor protocol. I judged
`block-1a-evidence.md`, viewed 16 captures from `.review/screens/`, and
spot-checked four places where I distrusted the digest:
`web/src/composables/useTheme.ts:20`, `scripts/screenshot-sweep.mjs:119-140`,
`TestRunReportView.vue:618,3144-3150` and the `TestRunTable.vue` header. I
changed no code.

Captures I viewed: testruns-light-desktop, testruns-dark-mobile,
filter-overlay-light-desktop, report-summary-light-desktop,
report-summary-dark-mobile, report-detail-dark-desktop,
report-detail-light-mobile, report-history-light-desktop,
report-retries-light-desktop, ag-report-dark-desktop, defects-dark-desktop,
defect-detail-light-desktop, login-dark-desktop.

## The journey against the owner's bar ("keep it simple, but give advanced features if needed")

- **Upload.** The CLI lane is simple and honest. `--project` is required, the
  exit codes are clear, and the lease degrades without failing an upload. The
  weak point is getting from the UI to the first upload: the empty testruns
  state says "Upload results…" but gives no command to run (B1A-14).
- **Testruns list.** This step works. The URL state is shareable, refinements
  replace history entries, live updates patch rows in place, and the triage
  column shows only exceptions. Two problems: every failing row carries the
  same "new 2" tag, so the column gives no signal and the word clashes with
  Transition's "new failed" (B1A-09). The counters cell also ends in a bare,
  unlabeled number (B1A-08).
- **Report.** This is the strongest surface. The overview-first layout matches
  awesome, the tree and detail split is clean, the back law is right, and
  empty tabs are disabled honestly. Clutter has crept in, though:
  - The left pane shows the status counts twice, about 150px apart (B1A-07).
  - The detail shows the test's history three times: the LAST 10 RUNS strip,
    the dots beside the status chip, and the History tab. The strip, which we
    added on top of awesome, is also the element that overflows and hides the
    current run (B1A-03).
- **Triage.** The single-registry model and the single DefectView are the right
  simplification. However, the numbers on the seeded flagship defect contradict
  the report (B1A-04). That honesty problem outranks every layout issue in this
  block. Rows also lose most of their titles to a repeated kind token (B1A-10).
- **Advanced features.** Grouping, saved filters, message search, transitions,
  merge/split and the pattern editor all sit behind one click (a menu, tab or
  disclosure) and do not clutter the default view. That meets the bar.

## The digest's five probes — judged

1. **Missing empty/error captures.** I upheld this as **must B1A-05**. The
   card names these states and the code-cited copy in §3 reads well. However,
   "never reads as empty" is exactly the kind of claim that needs a picture, so
   HAPPY waits on the captures. FABLE-DECIDED: judge §3's copy from the
   excerpts now (it passes on copy). Order a targeted sweep round with these
   states:
   - fresh-project testruns empty
   - filtered-empty testruns
   - report ResourceState 404
   - report-select-missing (dead `#res_`)
   - defects outage (server 500 on one feed)
   - registry empty

   Capture all six at desktop and mobile. Dark captures can wait for B1A-01's
   fix and then come along.
2. **Mobile detail-tab timeouts.** The digest's premise is wrong, and the
   problem is worse than it suggests. `report-detail-populated-light-mobile.png`
   does **not** show an open selection. It is pixel-for-pixel the
   overview/tree view, the same as `report-summary-*-mobile`. No sheet is open
   after 1.8 s. The history and retries runs then wait a further 10 s, and the
   tab still never appears. So the timeout is a symptom: a `#res_` deep link
   at 390 does not open the detail sheet. This is **must B1A-02**.
3. **The 29px desktop overflow.** I found the element responsible: the
   **LAST 10 RUNS strip**. Its caption reads "10 runs", but only 9 cells are
   visible in every selected-result capture. On RUN_FLAKY
   (`report-retries-light-desktop`), the "this run" cell is the one pushed off
   the right edge. This also explains why `report-summary` passes: it has no
   strip. The overflow is more than cosmetic, because the clipped cell is the
   one the strip exists to show. This is **must B1A-03**.
4. **The Defects tab drops the defect id.** This is an oversight, not a
   deliberate posture. A triager who saw one specific defect expects to land
   on it. **should B1A-06**. FABLE-DECIDED: link rows to the defect detail
   route (`…/defects/:defectId`). The registry link stays as the tab's footer,
   "All defects →".
5. **The two copy nits.**
   - (a) "N test runs matching" is upheld as **nice B1A-15**.
   - (b) The History capture shows a badge of 12 and 12 list rows, with "this
     testrun" as one of them. The two agree today. I downgraded this to
     **nice B1A-16**: add the one-line regression test that guards the server
     shape.

## Findings

| ID | Sev | Surface / file | Problem | Proposed fix | Owner-decision? |
|---|---|---|---|---|---|
| B1A-01 | must | `scripts/screenshot-sweep.mjs:119` vs `web/src/composables/useTheme.ts:20` | **Every "dark" capture is light.** The sweep seeds `localStorage.theme`, but the app reads `testorama.theme`, and it also overwrites `theme` with its own resolved value (`useTheme.ts:47`). I confirmed it visually on 5 "dark" files across 4 surfaces, at both viewports. So the sweep holds no dark evidence: 44 of its 88 captures are duplicate light captures. | Seed `testorama.theme` (keep `theme` too for the parity viewer). Add a post-load gate to the sweep: `document.documentElement.dataset.theme === theme`, or fail the entry. Re-sweep. **Cross-block:** any Block 0 or Block 2 judgment that cited a dark capture must be re-checked against the re-sweep. Hand this to both blocks. | n |
| B1A-02 | must | `TestRunReportView.vue:618` (sheetOpen), DetailSheet, the sweep's `report-detail` / `report-history` / `report-retries` at mobile | A `#res_` deep link at 390 opens no detail sheet. The capture shows the overview and tree, and the History and Retries tabs never mount within 11.8 s. On mobile, a shared result link (from Slack, CI or a defect) lands the reader on the wrong screen. | Reproduce it in the e2e suite first: go to `…/report/#res_…` at 390×844 and expect `detail-tab-summary` to be visible. The likely root cause is that `selected` is resolved from the hash only after the flat page or row fetch, and the hash→selection watcher may never re-fire for a pre-existing hash on a cold compact mount. Fix it so that a hash present at mount resolves (local hit, then `id==` fetch) and opens the sheet. Then re-capture the three entries. | n |
| B1A-03 | must | LastRunsStrip (over ComposedResultDetail), desktop 1440 | The strip is wider than the detail pane: 10 cells at about 84px each, against about 760px of pane. That causes the 1469px scrollWidth, and it clips the **current run's** cell when the current run is the newest (RUN_FLAKY). The labels are also useless: eight cells read "#1 · Nov 9,…". | Make the strip fit its container. Either set the cell count from the measured width (`min(10, floor(w/cellMin))`, always including "this run"), or make it scroll with fades and scroll "this run" into view on mount. Labels: compact date-time ("Nov 9 21:05"), with the run title in a tooltip. Add a gate: selected-result captures at 1440 must pass the scrollGate. FABLE-DECIDED: the strip stays (it navigates, and the header dots are the awesome-parity element), but only in a form that fits. | n |
| B1A-04 | must | Triage engine, shown in `defect-detail-*` and `defects-*` against `report-history-*` | **The defect numbers contradict the report.** The defect "Failed: firefox x bob: session cookie missing…" reads **Open, 2×, "Last 12 runs, 2 with this defect"**. Yet the report's History shows `test_login_matrix[firefox-bob]` failing with that identical message in all 12 runs. The registry also holds a same-titled suggestion marked **"merge candidate" at 10×**, and each run's summary reports "known 1". A triager reads "2 of 12" as "mostly fixed", which is false. Either new occurrences are not attached to the open defect (a matcher/fingerprint bug), or the demo seed builds an impossible state. | Find the root cause before fixing. Adversarial test: create a defect from an occurrence, ingest the identical failure in the next run, and assert it attaches to the defect, the defect count goes up, and no suggestion is created. If the seed is at fault, fix the seed: the demo is the review evidence and the first-run impression. Separately, define "known" so that it agrees with the defect's count. | n |
| B1A-05 | must | §3 states, the sweep | The card's first-run, empty and error states have no captures (probe 1). | Run the six-state sweep round described under probe 1 (desktop and mobile; dark after B1A-01). HAPPY is gated on viewing them. | n |
| B1A-06 | should | `TestRunReportView.vue:2568-2576` | The report's Defects-tab rows link to the registry and drop `d.id` (probe 4). | Link to `…/defects/:defectId` (push) and add a footer link "All defects →". FABLE-DECIDED (above). | n |
| B1A-07 | should | Report left pane, Summary tab plus the status-filter row (`report-summary-*`) | The same four counts render twice about 150px apart: "failed 2 broken 1 passed 12 skipped 1" in the Summary tab, then "Total 16 Failed 2 Broken 1 Passed 12 Skipped 1" as the filter row. A third copy appears on the tree's group bar. This fails the "keep it simple" bar on the flagship surface. | FABLE-DECIDED: the clickable status row stays, because it is the awesome-parity filter and works as both summary and control. Drop the Summary tab's counter row and keep the % figure, the bar and new/known. Run a parity screenshot pair against awesome as evidence. | n |
| B1A-08 | should | `TestRunTable.vue` Counters cell (row 1 of `testruns-*`), report left pane on RUN_FLAKY ("skipped 1  1") | A bare unlabeled number (orange "1") trails the counter chips, probably a retried or flaky count. This breaks the table's own law ("glyph + label, never hue-only"). | Render it as a glyph plus label ("↻ 1 retried"), with a tooltip, or drop it where the flaky tag already says the same thing. | n |
| B1A-09 | should | Triage column stability tag "new N" (`TestRunTable.vue:7-11`, `lib/runStability`) | Every failing row reads "new 2", including consecutive runs of the same suite that failed the same two tests. The tag is computed from run counters (failures not matched to a known defect), so it means "untriaged", not "new". The word clashes with Transition's "new failed" (a regression against the previous run), which a reader will assume it means. When a column says the same thing on every row, it carries no signal. | FABLE-DECIDED: rename the tag to "untriaged N" in the list and the report's summary, so "new" means only the transition. Optionally hide the tag when it equals the run's whole failed count and nothing is known. Add a tooltip that defines it. | y (record for review) |
| B1A-10 | should | `RegistryLane.vue` rows (`defects-*`) | At 1440 the token "fingerprint suggestion" (6 of 7 rows) and "merge candidate" truncate the titles to about 15 characters ("AssertionError: sear…"). The kind token wins the width the title needs, and two rows become indistinguishable ("AssertionError: che…" ×2). | Show the kind as a glyph (already present) plus a short token ("suggested"), or move it to line 2 as the doc's two-line row says. Give the title the width. | n |
| B1A-11 | should | DefectView header (`defect-detail-*`) | The header shows three renderings of occurrence history: 10 unlabeled hollow circles, "2×", and the "Last 12 runs, 2 with this defect" strip below. The circles (all hollow apart from the last) say nothing readable and disagree with the strip. | Keep one: the labelled strip in Overview. Drop the circle row, or label it and make it agree with the strip. | n |
| B1A-12 | should | TorFilter picker (`filter-overlay-*-desktop`) | The open picker overlaps its own bar: the "Filter test runs" placeholder and the `+` disappear under the panel, so the user loses the field they are typing into. | Anchor the panel below the bar (`top: 100%` with a gap), with the bar above it in z-order. Add a parity capture. | n |
| B1A-13 | should | Testruns at compact (`testruns-*-mobile`, `filter-overlay-*-mobile`, scrollWidth 910) | The digest says the secondary actions collapse behind "⋯ More" at compact (TestRunsView.vue:602-640). The capture shows them all inline across three rows, clipped at the right edge (Show hidden, the grouping divider), and the topbar crumbs clip to "Tes". The 910px overflow is real. **Cross-block → Block 0** (the compact toolbar and topbar law). | Make sure `toolbarMore` engages at compact; it is probably keyed on the content width, not the viewport. Collapse the topbar crumbs at compact per B0. Gate: scrollWidth ≤ 390. | n |
| B1A-14 | should | Testruns empty state (TestRunsView.vue:805-825) | First run: "Upload results for this project and testruns appear here." It tells you what to do, not how. The journey's hardest step (the first upload) has no on-ramp in the UI. | Add the exact command with a copy button, with the project slug filled in: `testo-client upload --project <slug> --testrun-ref <ref> --results-dir ./allure-results` (plus the server URL), and link the how-to page. FABLE-DECIDED: this is the simplicity bar's biggest win for a new user. | n |
| B1A-15 | nice | TestRunsView.vue:644-651 | "18 test runs matching" trails off without an object (probe 5a). | "18 test runs match the filter · Clear". | n |
| B1A-16 | nice | ComposedResultDetail.vue:262-266 | The historyCount assumption (probe 5b) holds in the capture (badge 12 = 12 rows), but nothing guards it. | Add one regression test: if the server's `history` includes the viewed run, the badge does not double-count it. | n |
| B1A-17 | should | ResultsTreeSidebar initial expansion (`ag-report-*`) | The run has 19 failures, but the landing tree shows three expanded all-green suites (about 30 green rows) with no failure visible. The "first-failure when the run has failures" law (TestRunReportView.vue:2952-2956) either did not fire or expands level 1 as well as the failure path. | Verify it on the avantgarde run. If confirmed, first-failure should expand only the path to the first failure and scroll it into view. | n |
| B1A-18 | nice | LoginView, auth=none (`login-*`) | The heading says "Sign in" on a server where signing in is impossible. The guidance appears twice (the paragraph, then a smaller line repeating "set auth.mode keys … and restart"). | Use the heading "Login is off on this server". Keep one sentence of guidance and the "Continue as anonymous" button. | n |
| B1A-19 | nice | Defects Overview, "Occurrences per run" (`defects-*`) | Two large red blocks with no axis, labels or run names. The chart cannot be read on its own. | Label the run on the x axis, show counts on hover and in an aria-label, and use the dataviz mark specs. Or replace it with a labelled sparkline. | n |
| B1A-20 | nice | Retries tab (`report-retries-*`) | A single bare row (icon, name, "1ms · 2h ago"). It lacks the attempt number and the failure's first line, which are what a reader needs to understand a flaky retry. | Show "Attempt 1 of 2 · failed · <message first line>" per row. Check against awesome's retries view (parity pair). | n |
| B1A-21 | nice | Report pane tabs at the default left width (`report-*-desktop`) | At 1440 with the default split, the fifth tab is clipped to "A" (Attachments). The fades exist, but the default view should not hide a tab. | Use icon plus count for the tabs at the default width, or raise the default left width so that all five fit at 1440. | n |
| B1A-22 | nice | Report header buttons | The lowercase "back" sits next to a capitalized "Overview". | Use "Back" (copy law). | n |

## Cross-block hand-offs

- **Block 0 and Block 2:** B1A-01. The dark evidence never existed, so any
  verdict that cited a `*-dark-*` capture needs re-viewing after the
  re-sweep.
- **Block 0:** B1A-13 (the compact toolbar "⋯ More" and the clipped topbar
  crumbs). B1A-02 is also the compact sheet law not holding for deep links.
- **Block 3 (triage engine):** B1A-04 if the root cause is the matcher and
  not the seed.

## What I need for round 2 (re-show only)

- After the re-sweep: the same captures with dark actually dark.
  Representative files are enough: report-detail, defects and testruns, both
  viewports.
- `report-detail-*-mobile` showing the sheet open, plus history and retries
  mobile (no timeouts).
- `report-detail/history/retries-*-desktop` passing the scrollGate, with the
  strip showing "this run".
- B1A-04: the root-cause note and the adversarial test, plus a re-captured
  `defect-detail` whose numbers agree with the report.
- The six empty/error captures (B1A-05).
- The ID diff for the shoulds: fixed, or answered with the reason.

VERDICT: NOT HAPPY (round 1) — open musts: B1A-01, B1A-02, B1A-03, B1A-04, B1A-05

## Round 2

Model: opus 5.5, acting as the standing advisor. This is a re-show only, and I
changed no code. Evidence used:

- Commits d91b400 and ebf2bac.
- `openspec/changes/archive/2026-11-15-fix-b1a-musts/` (tasks and
  `b1a-04-root-cause.md`).
- Spot-checks of `TestRunReportView.vue:501-666` (the hash, sseq and sheet
  law), `web/src/lib/lastRuns.ts`, `LastRunsStrip.vue:115-180` and
  `internal/triage/matcher_test.go:551-619`.
- `.review/screens/manifest.json`: 197 entries, 196 pass the scrollGate and 1
  has no gate field.
- A luminance pass over all 116 `*-dark-*` captures.
- These captures, viewed: report-detail-dark-mobile,
  report-retries-dark-desktop, defect-detail-dark-desktop,
  report-select-missing-dark-mobile, testruns-empty-light-desktop and
  testruns-populated-dark-mobile.

### The round-1 musts, closed or not

- **B1A-01: closed.** The sweep now seeds both keys. Every one of the 116 dark
  captures is genuinely dark: the brightest is board-widget-dark-desktop, with
  15% of pixels above L=200, and those are its chart fills, not a light page
  background. No surface in the manifest renders light under a dark theme.
  The six I viewed are dark from top to bottom.
- **B1A-02: closed.** In report-detail-dark-mobile the sheet is open on
  `test_login_matrix[firefox-bob]`, with Back, the 12/16 stepper and the
  History 12 and Matrix tabs. History and retries mobile pass with their
  tab clicks, and there are no timeouts. A dead `#rid` opens the sheet in
  its honest missing state ("The linked result does not exist in this
  testrun.") instead of falling back to the tree. The stuck-sheet trap is
  also closed. `onHashChange` bumps `sseq` and drops `selectLoading` when the
  hash clears. `onSheetClose` treats a loading sheet as closable. The
  `mySeq` guards stop a late `id==` response from reviving a dismissed
  selection. I found no new hole in this law.
- **B1A-03: closed.** The fit math is correct: n·76 + (n−1)·8 ≤ w, clamped
  to [1, limit]. `lastRunWindow` keeps the newest n, and if the viewed run
  is older it ends the window at that run, so "this run" always survives.
  The ResizeObserver is on the cells track, and cell width is fixed, so no
  resize feedback loop is possible. Every report surface at desktop
  measures exactly 1440. In report-retries-dark-desktop the strip shows
  9 cells, with "this run" at the right edge and visible. The labels are now
  date and time.
- **B1A-04: closed.** The root cause is named, with evidence, before the
  fix. It is a stale stored fingerprint left over from an engine-formula
  change, so the matcher was innocent. The adversarial pin is strong: 11
  byte-identical follow-ups, a count that climbs by exactly one each step, no
  suggestion at any step, the stored fingerprint equal to the live formula
  at every step, and 12 occurrence rows. defect-detail-dark-desktop now
  reads **12×, "Last 12 runs, 12 with this defect"**, which agrees with the
  report's History 12. The 10× "merge candidate" is gone. The run summary
  reads "untriaged 2 · known 1", which agrees with Failed 2 + Broken 1 and
  the one known defect.
- **B1A-05: closed.** There are eight states (two more than ordered: the
  empty report and the empty dashboard), each in both themes and at both
  viewports. All pass the scrollGate, and the copy reads honestly.

### The shoulds that were meant to fold in

| Round-1 ID | State |
|---|---|
| B1A-07 duplicate count row | **Delivered.** The Summary tab shows the 75% figure, the bar, and the flaky, untriaged and known chips. The clickable Total/Failed/… row is the only counter row. |
| B1A-06 Defects-tab link | **Delivered.** Rows link to the specific defect, the footer reads "All defects →" (`TestRunReportView.vue:2605`), and `reportDefectsTabLink.spec.ts` pins both. |
| B1A-09 "new" → "untriaged" | **Delivered** in the list and the report Summary (visible in both captures). |
| B1A-14 upload-command empty state | **Silently dropped.** testruns-empty-light-desktop still reads only "Upload results for this project and testruns appear here." Task 5's line "the copy stands as written (FABLE-DECIDED)" misreads round 1. That decision covered §3's *state copy*. B1A-14 was a separate should, carrying its own FABLE-DECIDED: "the simplicity bar's biggest win for a new user". See B1AR2-03. |
| B1A-13 compact toolbar | **Delivered via Block 0.** testruns-*-mobile is now 390, with the actions behind ⋯. |
| B1A-08, -10, -11, -12, -15…-22 | **Not tracked anywhere.** No openspec change cites these IDs. -10 is still visible: "fingerprint suggestion" truncates titles to "AssertionError: che…" in defect-detail-dark-desktop. -11 is half-resolved: the header circles are now all red, so they agree in kind with the strip, but there are 10 circles against 12 runs and they are still unlabelled. See B1AR2-04. |

### Round-2 findings

| ID | Sev | Surface / file | Problem | Proposed fix |
|---|---|---|---|---|
| B1AR2-01 | should | `LastRunsStrip.vue:152` → `lastRunCountLine(cells, limit)` | **The fix opened a new honesty hole.** The count line is computed over the *fitted window*, not over the history. When the pane fits fewer cells than the history holds, the strip claims the history is thin. report-retries-dark-desktop reads "LAST 9 RUNS · 9 runs so far" two lines above "History 12". report-detail-dark-mobile reads "LAST 4 RUNS · 4 runs so far" against History 12. "So far" means that is all there is, and that is false. | Pass the collapsed total, so the count line reads "9 of 12 runs · oldest to newest" when clipped, and keep "N runs so far" only when `allCells.length < limit`. Add a spec case: 12 history runs at a 4-cell fit must not produce "so far". FABLE-DECIDED: should, not must. Every cell shown is true, and the true count sits one line below, so a reader is misled about history depth but not about status. |
| B1AR2-02 | should | Strip labels at compact (`report-detail-*-mobile`) | At 390, three of the four labels truncate to an identical "Nov 9, 21:…". That is B1A-03's useless-label finding coming back at the compact tier. | At compact, use the time-only form ("21:04") when the day matches the neighbouring cell, or rely on the cells' tooltip and accessible name, and give the label the cell's full 76px without an ellipsis on the time. |
| B1AR2-03 | should | Testruns empty state (B1A-14) | Dropped, not answered (see the table above). Hard rule 7: deferred items come back BLOCKED with the reason. They are never silently dropped. | Either deliver it: the `testo-client upload --project <slug> …` command with a copy button, the server URL and the how-to link. Or record it as BLOCKED with the reason in the next lane's spec. |
| B1AR2-04 | should | Process: the round-1 should and nice IDs | 13 round-1 IDs (B1A-08, -10, -11, -12, -15 through -22) have no owner change. The B1A-fix lane had a narrow, must-only scope, which is correct, but the remainder then fell through. | One should-sweep change for Block 1a (in the pattern of Block 3's) that lists each ID as fixed, deferred or answered. Start with B1A-10, which hurts readability on the triage flagship. |
| B1AR2-05 | nice | Triage engine durability (B1A-04's cross-block hand-off) | The demo is repaired and the matcher is pinned. However, any deployment that upgrades across a fingerprint-formula change silently freezes defect counts until an admin runs `fingerprint-recompute` and then something replays occurrences. I found this hand-off cited only in `block-6-evidence.md`. | FABLE-DECIDED: not a Block 1a must, because the 1a surfaces are honest today. Block 3 or Block 6 should own a startup or migration check that compares the stored formula version with the live one and either recomputes or warns loudly in admin. |
| B1AR2-06 | nice | Compact filter bar (`testruns-populated-*-mobile`) | An empty band about 40px tall sits above the "Filter test runs" placeholder inside the bar. It looks like a reserved chip row that is rendered while empty. | Collapse the chip row when there are no chips. This belongs to Block 0's compact toolbar. |

FABLE-DECIDED: Block 1a closes. All five round-1 musts are closed and the
evidence for each is visible. The one new hole the fixes opened (B1AR2-01) is
a should-sized honesty slip, and none of the findings in this round blocks
the core journey. The shoulds (B1AR2-01 through -04) must land in a tracked
Block 1a should-sweep change rather than evaporate. B1AR2-03 in particular:
round 1 called the first-upload on-ramp the simplicity bar's biggest win,
and the fix lane passed over it without saying so.

VERDICT: HAPPY (round 2). Block 1a closes. No open musts. Carried shoulds: B1AR2-01, B1AR2-02, B1AR2-03, B1AR2-04
