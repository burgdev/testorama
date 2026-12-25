# improve-test-view-results-first tasks

Rulings live in `design.md`, pins (P) and mutants (M) in `proposal.md`. Each
cell is written first and is red, then the code, then it is green. After every
numbered section the tree is truthful: nothing is shown twice and nothing is
gone. Never commit. `dev lint` once, at the end of each part.

THE ZONE, both parts (nothing else is touched; a need outside it goes back to
the master):

| | Part A | Part B |
|---|---|---|
| `web/src/components/report/` | `ComposedResultDetail.vue`, `ReportDetailBody.vue`, `ResultMetadata.vue` (new), `MetadataSection.vue`, `DescriptionSection.vue`, `PaneTabStrip.vue`, `paneTabStrip.types.ts` | `ComposedResultDetail.vue`, `StepRows.vue`, `stepExpansion.ts`, `resultAttachments.ts` (new), `AttachmentChip.vue` |
| `web/src/views/` | `TestRunReportView.vue`, `CaseDetailView.vue` | `TestRunReportView.vue`, `BareAttachmentView.vue`, `ReportExternalView.vue` |
| `web/tests/` | `resultMetadata.spec.ts` (new), `composedResultDetail.spec.ts`, `composedResultDetailTagsRow.spec.ts`, `fixCompareUnified.spec.ts`, `reportDetailSheet.spec.ts`, `backContract.spec.ts`, `badgesAndNav.spec.ts`, `caseDescription.spec.ts`, `caseCollab.spec.ts` | `stepRowsDefaults.spec.ts` (new), `bareAttachment.spec.ts` (new), `composedResultDetail.spec.ts`, `attachmentParity.spec.ts`, `attachmentChipVerbs.spec.ts`, `attachmentReadCopy.spec.ts`, `attachmentBack.spec.ts` |
| `web/tests/journey/` | `test-view-results-first.e2e.ts` (new), `seed-journey.sh`, `report.e2e.ts`, `report-tags-row.e2e.ts`, `history.e2e.ts`, `parity-capture.mjs` | `test-view-results-first.e2e.ts`, `seed-journey.sh`, `attachments.e2e.ts`, `attachmentBack.e2e.ts`, `attachmentReadFailure.e2e.ts`, `containers.e2e.ts` |
| elsewhere | `docs-site/docs/guides/testruns.md`, `docs-site/docs/guides/testcases.md`, `scripts/screenshot-sweep.mjs` | `docs-site/docs/guides/testruns.md` |

# Part A: results first, metadata second

## 1. The before, first

- [ ] 1.1 THE SEED: the `journey-testview` fixture: a failed test with a
      fixture on each side, steps three deep, attachments in steps and of its
      own, 5 tags, 14 visible labels and a hidden kind, parameters, 3 links, a
      description, a 120-character full name, two retries, a prior run; a
      passed test beside it; one without any metadata. Safe to run twice.
- [ ] 1.2 THE JOURNEY FILE with part A's cells (`design.md` section 10), shots
      before assertions, the manifest with commit and sha256.
- [ ] 1.3 THE BEFORE SHOTS at the change's base; the cells red after them.

## 2. The strip (R12)

- [ ] 2.1 The cells of P7 and P8, red.
- [ ] 2.2 `PaneTabStrip.vue`: disabled tabs, ids per instance, the panel link.
      Its two hosts keep their ids and test ids.
- [ ] 2.3 The detail mounts it with today's tabs; the hand-made strip goes.

## 3. The two tabs (R1, R2, R5, R6)

- [ ] 3.1 The cells of P1 to P5 and P10, red.
- [ ] 3.2 `ResultMetadata.vue` with the six parts. In ONE step it is mounted as
      the second tab and the same blocks leave Summary and the header, so no
      tree shows them twice or not at all.
- [ ] 3.3 Summary becomes Results, key and name; the order error, stages,
      parameters.
- [ ] 3.4 The description: the document's own, else the test case's on the
      first visit; the mark, Retry, nothing on 404. `DescriptionSection.vue`
      must measure a text that arrives late. The cold description link opens
      over Metadata, the cold trace link over Results.

## 4. The tab belongs to its test (R1)

- [ ] 4.1 The cell of P6, red.
- [ ] 4.2 The report's selection writers drop `tab` when the test changes and
      keep the session flags.

## 5. The strip of the last runs (R4)

- [ ] 5.1 The cell of P9, red.
- [ ] 5.2 The strip moves from `ReportDetailBody.vue` to the top of History. Its
      own landed requirements (fit, count, labels) stay green.

## 6. The test case page (R13)

- [ ] 6.1 The cell of P11, red.
- [ ] 6.2 The description card moves to the Metadata tab, second.

## 7. Part A's end

- [ ] 7.1 THE STANDING JOURNEYS that name the old grammar are re-pinned: the
      popups on labels, the tags row, the strip in history, the capture and
      sweep scripts.
- [ ] 7.2 THE DOCS: both guides name the tabs and what each holds.
- [ ] 7.3 THE AFTER SHOTS, the pair with Allure, axe on both tabs in both
      themes, the hit areas measured at 390.
- [ ] 7.4 M1 to M15 each red, each restored byte for byte.
- [ ] 7.5 The gates: the focused specs, the token lint, `glyphLaw`,
      `designSystemLaw`, `reportTypeFloor`, vocabulary, typos,
      `openspec validate --strict`, `dev lint` once.
- [ ] 7.6 THE HANDOFF. **Part A lands here.**

# Part B: steps and attachments

## 8. The before of part B

- [ ] 8.1 The seed gains a passed test with nested steps, two attachments of
      one content under two names, an image comparison, a malformed one, an
      HTML document with a script, a text log.
- [ ] 8.2 Part B's cells; the before shots at part B's base.

## 9. The steps (R7)

- [ ] 9.1 The cells of P12 to P17, red.
- [ ] 9.2 `stepExpansion.ts`: one content test, one default read by the row, the
      toggle and the subtree control; the stage closed when no root is open.
- [ ] 9.3 `StepRows.vue`: attachments and the step's own error open a row,
      parameters alone stay inline, the counts of what did not pass, numbered
      attachments. The counters in the same step, so that count and numbers
      never disagree in a tree.

## 10. One place per attachment (R3)

- [ ] 10.1 The cells of P19, red.
- [ ] 10.2 `resultAttachments.ts`: the one reading of the document (own, per
      step, in run order, with origin), used by the body, its counter and the
      tab.

## 11. In place (R9)

- [ ] 11.1 The cells of P20, red.
- [ ] 11.2 The rung switches the tab only when no mounted row claims it.

## 12. The step link (R8)

- [ ] 12.1 The cells of P18, red. Check first that a result's step ids are
      unique across its stages; if not, the first in run order wins, pinned.
- [ ] 12.2 Reading, opening, marking and dropping; the copy control.

## 13. Kinds and failures (R10)

- [ ] 13.1 The cells of P21 to P23, red (P21 may be green: it pins what is).
- [ ] 13.2 The image comparison through the package's component; Retry; the
      reopening that asks again.

## 14. The bare page (R11)

- [ ] 14.1 The cells of P24 against a live server, red.
- [ ] 14.2 The address, the text, the error state, the frame kept as it is;
      then, and only then, "Open in a new tab" on the row: no tree links to a
      broken page.

## 15. Part B's end

- [ ] 15.1 The standing attachment and container journeys re-pinned.
- [ ] 15.2 THE DOCS: steps, step links and attachments in the test run guide.
- [ ] 15.3 The after shots, the pair with Allure, axe, the hit areas at 390.
- [ ] 15.4 M16 to M33 each red, each restored byte for byte.
- [ ] 15.5 The gates as in 7.5, `dev lint` once.
- [ ] 15.6 THE HANDOFF. **Part B lands here.**
