# improve-run-view tasks

Rulings (R) live in `design.md`, pins (P) and mutants (M) in `proposal.md`. Each
cell is written first and is red, then the code, then it is green. Never commit.
`dev lint` once, at the end.

THE ORDER OF LANDING. `TestRunReportView.vue` has one owner at a time. This lane
opens after `fix-false-facts` (it changes `RunOverviewView.vue`, the pager and
the compare page's default filter) and after `improve-test-view-results-first`
(it changes the selection writers, `testRunReport.spec.ts`, `report.e2e.ts`, the
journey seed and the runs guide). Start from the `main` that holds both.

THE NEIGHBOUR'S REQUIREMENT. `fix-false-facts` adds "The report's two panes state
one run" to `web-ui-reports`; it speaks of the overview's name and verdict, which
this change removes. Once it is on `main`, before task 2.1, the master carries it
whole under this change's MODIFIED requirements, with four changes and no other:

- the overview's facts: "(the name, the verdict, the start time, the duration,"
  becomes "(the start time, the duration,";
- Start and upload differ: "both panes read "started" with the Oct 21 time"
  becomes "both panes read "started" for Oct 21, the left head's date in its
  title";
- The switch to another run: "the overview's name, verdict, start time and totals
  are the passed run's, as in the left head" becomes "the overview's start time,
  duration and totals are the passed run's, as is the left head";
- A live run moves: "both panes change to "failed" without a reload, and the
  overview's totals count the result" becomes "without a reload the left head
  changes to "failed" and the overview's totals count the result".

THE PENDING WORDS. Section 3 waits for the word on the dot, section 4 for the
word on the card. A "no" drops its section and its requirements whole; the other
sections do not depend on them. A "yes" strikes its PENDING parenthesis from the
delta before the landing.

THE ZONE (nothing else is touched; a need outside it goes back to the master):

| | Files |
|---|---|
| `web/src/views/` | `TestRunReportView.vue` (the head, the menu, the Tests tab's top), `TestRunCompareView.vue` (the one sentence) |
| `web/src/components/report/` | `RunOverviewView.vue`, `RunAttention.vue` (new), `ResultsTreeSidebar.vue` (the head row's style alone) |
| `web/src/components/ui/` | `TorPaneHeader.vue` (the actions rule alone) |
| docs | `docs-site/docs/guides/compare.md`, `docs-site/docs/guides/testruns.md`, `web/styleguide/TorPaneHeader.md`, `DESIGN.md` (the recorded difference, one line) |
| `web/tests/` | `runAttention.spec.ts` (new), and the specs that name what moves: `testRunReport`, `runTotals`, `runViewAndMarkers`, `oneShell`, `reportBackgroundLoading`, `reportDetailSheet`, `reportDefectsSheet`, `reportAttachmentsSheet`, `reportDefectsUx`, `runOverviewTrend`, `runOverviewCompactTrend`, `intentTokenMigration`, `statusContrast`, `auditFixCluster1`, `reportV3ComparePage` (its pin on the printed guidance), `designLaw/migratedViews.ts` |
| `web/tests/journey/`, `web/tests/security/` | `run-view.e2e.ts` (new), `seed-journey.sh`, `report.e2e.ts`, `security.e2e.ts` |

NOT IN THE ZONE: `ReportDetailBody.vue`, `ComposedResultDetail.vue`, the filter
field, `CompareModeView.vue`, `CompareShell.vue`, any Go file.

## 1. The before

- [ ] 1.1 THE SEED: a failed run with an external report address and 12 tests, 7
      failed or broken, among them one without a message, one whose message
      starts with a blank line and carries colour codes and HTML, one that failed
      first and passed on retry, their upload order unlike their start order; an
      earlier finished run on the same branch; a run that is the first of its
      branch while other branches hold earlier runs. Safe to run twice.
- [ ] 1.2 `run-view.e2e.ts` with the cells and shots of design section 5, shots
      before assertions, the manifest with commit and sha256.
- [ ] 1.3 The before shots at the base; the cells red after them.

## 2. The head (R1 to R4)

- [ ] 2.1 P1, P2, P3, P4 and P13, red.
- [ ] 2.2 External report from the head to the menu, every width; the security
      regression reads the open menu's entry and stays non-vacuous.
- [ ] 2.3 The actions rule in `TorPaneHeader.vue`; its styleguide page says so
      and no longer names `.ov-title` as a kept site.
- [ ] 2.4 The overview's heading and meta line; the title, the pill and their
      styles go, and the pins that named them with them (`KEPT_FILES` keeps the
      file for its cards, with that reason).
- [ ] 2.5 The Overview verb's rule and its focus.

## 3. The dot (R5, PENDING)

- [ ] 3.1 P5, red, then the rule in the report's head.

## 4. The failures named (R6, R7, PENDING)

- [ ] 4.1 P6, P7, P8 and P9, red.
- [ ] 4.2 `RunAttention.vue`, first in the overview's grid from 1024 up.
- [ ] 4.3 P10, red, then the list at the top of the Tests tab below 1024.
- [ ] 4.4 The fetch-budget pins count the new read by name; they are not
      loosened.
- [ ] 4.5 `DESIGN.md`, the report's section: the recorded difference and its why.

## 5. The compare door (R8)

- [ ] 5.1 P11, red.
- [ ] 5.2 The menu's first entry; the compare page's sentence.
- [ ] 5.3 `compare.md`: the sentence about the tab. `testruns.md`: the menu's new
      entries, the card, and the sentence about the Overview button.

## 6. The chrome (R10)

- [ ] 6.1 P12, red.
- [ ] 6.2 The fact line, the hierarchy row. `mobileReportCompact.spec.ts` stays green
      unedited: the quick filters do not change.

## 7. The end

- [ ] 7.1 The standing journeys that press the Overview verb at 1440 press the
      back verb where the verb is gone.
- [ ] 7.2 The after shots, axe, the hit tests; every shot opened by the lane.
- [ ] 7.3 M1 to M21 each red, each restored byte for byte.
- [ ] 7.4 The gates: the focused specs, the token lint, `glyphLaw`,
      `designSystemLaw`, `reportTypeFloor`, the vocabulary, the typos, `dev docs`,
      `openspec validate improve-run-view --strict`, `dev lint` once.
- [ ] 7.5 THE HANDOFF, with the surfaces named and the evidence pair.
