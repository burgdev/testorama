# improve-test-view-results-first tasks

Rulings live in `design.md`, pins (P) and mutants (M) in `proposal.md`. Each
cell is written first and is red, then the code, then it is green. After every
numbered section the tree is truthful: nothing is shown twice and nothing is
gone. Never commit. `dev lint` once, at the end.

THE ZONE (nothing else is touched; a need outside it goes back to
the master):

| | Files |
|---|---|
| `web/src/components/report/` | `ComposedResultDetail.vue`, `ReportDetailBody.vue`, `ResultMetadata.vue` (new), `MetadataSection.vue`, `DescriptionSection.vue`, `PaneTabStrip.vue`, `paneTabStrip.types.ts`, `compare/DualReport.vue` |
| `web/src/views/` | `TestRunReportView.vue`, `CaseDetailView.vue` |
| `web/tests/` | `resultMetadata.spec.ts` (new), `composedResultDetail.spec.ts`, `composedResultDetailTagsRow.spec.ts`, `fixCompareUnified.spec.ts`, `reportDetailSheet.spec.ts`, `backContract.spec.ts`, `badgesAndNav.spec.ts`, `caseDescription.spec.ts`, `caseCollab.spec.ts`, `testRunReport.spec.ts` |
| `web/tests/journey/` | `test-view-results-first.e2e.ts` (new), `seed-journey.sh`, `report.e2e.ts`, `report-tags-row.e2e.ts`, `history.e2e.ts`, `markdownEditorDragFill.e2e.ts`, `parity-capture.mjs` |
| elsewhere | `docs-site/docs/guides/testruns.md`, `docs-site/docs/guides/testcases.md`, `scripts/screenshot-sweep.mjs` |

# Part A: results first, metadata second

## 1. The before, first

- [x] 1.1 THE SEED: the `journey-testview` fixture: a failed test with a
      fixture on each side, steps three deep, attachments in steps and of its
      own, 5 tags, 14 visible labels and a hidden kind, parameters, 3 links, a
      description, a 120-character full name, two retries, a prior run; a
      passed test beside it; one without any metadata. Safe to run twice.
      Evidence: seed-journey.sh `--testview`; run twice in the kept world, journey-kept.log.
- [x] 1.2 THE JOURNEY FILE with part A's cells (`design.md` section 10), shots
      before assertions, the manifest with commit and sha256.
      Evidence: test-view-results-first.e2e.ts, 26 cells.
- [x] 1.3 THE BEFORE SHOTS at the change's base; the cells red after them.
      Evidence: journey-before.log: 23 shots at cd7ff0ad, then 26 cells red.

## 2. The strip (R12)

- [x] 2.1 The cells of P7 and P8, red.
      Evidence: p7p8-red.log.
- [x] 2.2 `PaneTabStrip.vue`: disabled tabs with their reason, ids per instance, the
      panel link, the open tab scrolled into view.
      Its two hosts keep their ids and test ids.
      Evidence: sec2-green-detail.log.
- [x] 2.3 The detail mounts it with today's tabs; the hand-made strip goes. In the
      comparison the tab is the detail's own (one prop from `DualReport.vue`).
      Evidence: sec2-green-detail.log.

## 3. The two tabs (R1, R2, R5, R6)

- [x] 3.1 The cells of P1 to P5 and P10, red.
      Evidence: p1p5-red.log (Defects enabled at zero was already true: M34 proves it); P10 red in journey-before.log.
- [x] 3.2 `ResultMetadata.vue` with the six parts. In ONE step it is mounted as
      the second tab and the same blocks leave Summary and the header, so no
      tree shows them twice or not at all.
      Evidence: p1p5-green.log.
- [x] 3.3 Summary becomes Results, key and name; the order error, stages,
      parameters.
      Evidence: p1p5-green.log, sec3-zone.log.
- [x] 3.4 The description: the document's own, else the test case's on the
      first visit; the mark, Retry, nothing on 404. `DescriptionSection.vue`
      loses its clamp and its show-more, keeps Fullscreen, and must measure a
      text that arrives late. The cold description link opens
      over Metadata, the cold trace link over Results.
      Evidence: p1p5-green.log; the cold description link in journey-after.log.

## 4. The tab belongs to its test (R1)

- [x] 4.1 The cell of P6, red.
      Evidence: p6-red.log.
- [x] 4.2 The report's selection writers drop `tab` when the test changes or is
      dismissed and keep the session flags; the history links keep it.
      Evidence: p6-green.log.

## 5. The strip of the last runs (R4)

- [x] 5.1 The cell of P9, red.
      Evidence: p9-red.log.
- [x] 5.2 The strip moves from `ReportDetailBody.vue` to the top of History. Its
      own landed requirements (fit, count, labels) stay green.
      Evidence: p9-green.log.

## 6. The test case page (R13)

- [x] 6.1 The cell of P11, red.
      Evidence: p11-red.log.
- [x] 6.2 The description card moves to the Metadata tab, second.
      Evidence: p11-green.log (its one red is the reportTypeFloor ledger, see 7.5); P11 in journey-after.log.

## 7. Part A's end

- [x] 7.1 THE STANDING JOURNEYS that name the old grammar are re-pinned: the
      popups on labels, the tags row, the strip in history, the description
      editor's drag cell (it opens `?tab=metadata`), the capture and sweep
      scripts.
      Evidence: journey-repinned.log, journey-all.log.
- [x] 7.2 THE DOCS: both guides name the tabs and what each holds.
      Evidence: gate-docs.log.
- [x] 7.3 THE AFTER SHOTS, the pair with Allure, axe on both tabs in both
      themes, the hit areas measured at 390.
      Evidence: _work/shots/improve-test-view-results-first/{before,after,parity}; journey-after.log, journey-kept.log (axe leaves out only what axe-base.log reads at the base).
- [x] 7.4 M1 to M15, M34 and M35 each red, each restored byte for byte.
      Evidence: mutants/M*.log: all 17 red and restored; M14 needed P10 to cancel the phone drawer's inherited word-break.
- [x] 7.5 The gates: the focused specs, the token lint, `glyphLaw`,
      `designSystemLaw`, `reportTypeFloor`, vocabulary, typos,
      `openspec validate --strict`, `dev lint` once.
      Evidence: gate-*.log; round2/1-typefloor.log (its ledger re-counted);
      round2/5-vitest-all.log (337 files green); round2/6-journeys-all.log with
      round2/6-four-alone.log (four timing cells red under load, green alone).
- [x] 7.6 THE HANDOFF. **Part A lands here.**
