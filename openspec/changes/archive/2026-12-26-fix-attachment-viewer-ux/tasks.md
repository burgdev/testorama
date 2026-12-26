# fix-attachment-viewer-ux tasks

Rulings live in `design.md`, pins (P) and mutants (M) in `proposal.md`. Each
cell is written first and is red, then the code, then it is green. Never commit.
`dev lint` once, at the end. STARTS AFTER `improve-test-view-steps-attachments`
has landed.

THE ZONE (a need outside it goes back to the master; the master added
`components/report/DescriptionSection.vue` for the pane beneath the full-size
view, its cell in `composedResultDetail.spec.ts`):

| | Files |
|---|---|
| `web/src/components/report/` | `ComposedResultDetail.vue` and `ReportDetailBody.vue` (the detail beneath the full-size view), `AttachmentChip.vue`, `AttachmentPreview.vue` (new: the one view), `formatJson.ts` (new) |
| `web/src/components/ui/` | `TorFullscreen.vue` |
| `web/src/` | `composables/useOverlayRoute.ts`, `lib/attachmentTypes.ts`, `styles/tokens.css` (the dimming token), `views/TestRunReportView.vue` (the full-size view stays), `views/styleguide/sections/TorFullscreen.vue` |
| `web/tests/` | `formatJson.spec.ts` (new), `attachmentPreview.spec.ts` (new), `attachmentParity.spec.ts`, `attachmentChipVerbs.spec.ts`, `attachmentBack.spec.ts`, `attachmentReadCopy.spec.ts`, `attachmentHtmlRender.spec.ts`, `attachmentEchartsSanitize.spec.ts`, `composedResultDetail.spec.ts`, `ui/torFullscreen.spec.ts` |
| `web/tests/journey/` | `test-view-results-first.e2e.ts`, `seed-journey.sh`, `parity-capture.mjs`, `attachments.e2e.ts`, `attachmentBack.e2e.ts`, `ds-runs-fullsize.e2e.ts`, `report-attachments-sheet.e2e.ts` (its count of the header's verbs gains Maximize from 1024 up) |
| docs | `docs-site/docs/guides/testruns.md`, `web/styleguide/TorFullscreen.md`, `web/styleguide/navigation.md` |

THE SIZE: 31 files outside `openspec/`, 17 of them tests. No split: section 5 is
the owner's first item and the only part that could stand alone, and its cells,
its journey file and its evidence are those of the dialog; two changes would
build the before and the after twice for one surface.

The selectors the security journey reads in the fullscreen (`att-modal`,
`echarts-error`, `.att-modal-code-wrap`) keep their names.

## 1. The before, first

- [x] 1.1 THE SEED: the new passed test of `design.md` section 7; safe to run
      twice; no standing count moves.
      Evidence: the `tv-export` fixture in `seed-journey.sh`; a second seed of one server skips the run by its ref.
- [x] 1.2 THE CELLS of `design.md` section 7, and the before shots.
      Evidence: the `@viewerPair` cells; 27-pair-before.log (38 shots), 26-pair-after.log (50 shots).

## 2. One view of a file (R3, R4)

- [x] 2.1 The cells of P8 to P11, P14 and P16, red.
      Evidence: red at base: 02-red-at-base.log.
- [x] 2.2 One view for the row and the dialog. No kind changes in this step but
      Markdown, which appears in the dialog.
      Evidence: 04-green-2.log, 25-vitest-final.log.
- [x] 2.3 TSV, XML, the empty file, the note on cut rows, the source's colours,
      the syntax switch by what the highlighter has, the download for a kind with no preview, the removed file, the one scroller.
      Evidence: 04-green-2.log, 25-vitest-final.log.

## 3. JSON (R5)

- [x] 3.1 The cells of P12 and P13, red.
      Evidence: 02-red-at-base.log (formatJson.spec fails: no module).
- [x] 3.2 `formatJson.ts`, then the switch.
      Evidence: 04-green-2.log.

## 4. The dialog (R2)

- [x] 4.1 The cells of P4 to P7 and P15, red.
      Evidence: 02-red-at-base.log.
- [x] 4.2 `TorFullscreen`'s windowed form, asked for by the attachment alone:
      the box, the dimming, the growth, the click outside, Maximize, the floor.
      Evidence: 04-green-2.log, 28-journeys-final.log.
- [x] 4.3 "Open in a new tab" in the header.
      Evidence: 28-journeys-final.log (P5).

## 5. Opening and closing (R1)

- [x] 5.1 The cells of P1 to P3; P2 red, P1 and P3 green on the base (part B's
      cures, pinned here in a browser).
      Evidence: 27-pair-before.log: viewer-return red (full-size, and the trailing slash on a deep link), step-first-click green on the base; 28-journeys-final.log.
- [x] 5.2 The close that goes back to the artifact beneath; the full-size view
      that stays; the detail beneath it that takes no part in `fs`.
      Evidence: 05-red-description.log, 13-red-slash.log, 14-green-slash.log, 28-journeys-final.log.

## 6. The end

- [x] 6.1 The standing journeys that open an attachment, re-read and re-pinned.
      Evidence: 18-journeys-standing.log (53 passed), 28-journeys-final.log (94 passed, 1 skipped); the sheet journey re-pinned for Maximize.
- [x] 6.2 THE DOCS: the guide's section on attachments; the two styleguide
      chapters (the windowed form, and who may ask for it).
      Evidence: the guide and the two styleguide chapters; the docs build is the `docs` workflow's, not run in the lane.
- [x] 6.3 The after shots, the pair with Allure, axe, the hit areas.
      Evidence: after shots and `parity/` under `_work/shots/fix-attachment-viewer-ux/`; axe asserted in the dialog and sheet cells; hit-areas.txt.
- [x] 6.4 M1 to M21 each red, each restored byte for byte.
      Evidence: mutants/M1..M21.log, each red and restored byte for byte.
- [x] 6.5 The gates: the focused specs, the token lint, `glyphLaw`,
      `designSystemLaw`, `reportTypeFloor`, vocabulary, typos,
      `openspec validate --strict`, `dev lint` once.
      Evidence: 21-vocabulary, 22-typos, 23-openspec, 24-land-check (GREEN), 09-token-lint, 06-vue-tsc, 08-eslint, 29-dev-lint.
- [x] 6.6 THE HANDOFF.
      Evidence: the lane's final message.
