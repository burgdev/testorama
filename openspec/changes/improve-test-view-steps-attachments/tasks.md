# improve-test-view-steps-attachments tasks

Rulings live in `design.md`, pins (P) and mutants (M) in `proposal.md`. Each
cell is written first and is red, then the code, then it is green. After every
numbered section the tree is truthful: nothing is shown twice and nothing is
gone. Never commit. `dev lint` once, at the end.
This change starts after `improve-test-view-results-first` has landed.

THE ZONE (nothing else is touched; a need outside it goes back to
the master):

| | Files |
|---|---|
| `web/src/components/report/` | `ComposedResultDetail.vue`, `StepRows.vue`, `stepExpansion.ts`, `resultAttachments.ts` (new), `AttachmentChip.vue` |
| `web/src/views/` | `TestRunReportView.vue`, `BareAttachmentView.vue`, `ReportExternalView.vue` |
| `web/tests/` | `stepRowsDefaults.spec.ts` (new), `bareAttachment.spec.ts` (new), `composedResultDetail.spec.ts`, `attachmentParity.spec.ts`, `attachmentChipVerbs.spec.ts`, `attachmentReadCopy.spec.ts`, `attachmentBack.spec.ts` |
| `web/tests/journey/` | `test-view-results-first.e2e.ts`, `seed-journey.sh`, `attachments.e2e.ts`, `attachmentBack.e2e.ts`, `attachmentReadFailure.e2e.ts`, `containers.e2e.ts` |
| elsewhere | `docs-site/docs/guides/testruns.md` |

## 1. The before, first

- [x] 1.1 THE SEED: A's `journey-testview` fixture (a failed test with a fixture
      on each side, steps three deep, attachments in steps and of its own,
      parameters, two retries, a prior run; a passed test beside it; safe to run
      twice) gains a passed test with nested steps, two attachments of
      one content under two names, an image comparison, a malformed one, an
      HTML document with a script, a text log.
      (evidence: seed-journey.sh --testview; seed-after.log)
- [x] 1.2 THE JOURNEY FILE gains this change's cells (`design.md` section 10);
      the before shots at this change's base.
      (evidence: before-shots.log, after-shots.log; red-phone-names.log)

## 2. The steps (R7)

- [x] 2.1 The cells of P12 to P17, red.
      (evidence: red-steps.log)
- [x] 2.2 `stepExpansion.ts`: one content test, one default read by the row, the
      toggle and the subtree control; the stage closed when no root is open.
      (evidence: green-steps.log)
- [x] 2.3 `StepRows.vue`: attachments and the step's own error open a row,
      parameters alone stay inline, the counts of what did not pass, numbered
      attachments. The counters in the same step, so that count and numbers
      never disagree in a tree.
      (evidence: green-steps.log)

## 3. One place per attachment (R3)

- [x] 3.1 The cells of P19, red.
      (evidence: red-attachments.log)
- [x] 3.2 `resultAttachments.ts`: the one reading of the document (own, per
      step, in run order, with origin), used by the body, its counter and the
      tab.
      (evidence: green-attachments.log)

## 4. In place (R9)

- [x] 4.1 The cells of P20, red.
      (evidence: red-rung.log)
- [x] 4.2 The rung switches the tab when the detail arrives with it (a cold link,
      also when an open failed step mounts the same row), and later only when no
      mounted row claims it (a Forward after the step was closed).
      (evidence: green-rung.log)

## 5. The step link (R8)

- [x] 5.1 The cells of P18, red. Check first that a result's step ids are
      unique across its stages; if not, the first in run order wins, pinned.
      (evidence: red-link.log)
- [x] 5.2 Reading, opening, marking and dropping; the copy control.
      (evidence: green-link.log, green-p18-journey.log)

## 6. Kinds and failures (R10)

- [x] 6.1 The cells of P21 to P23, red (P21 may be green: it pins what is).
      (evidence: red-kinds.log, red-image-alt.log)
- [x] 6.2 The image comparison through the package's component; Retry; the
      reopening that asks again.
      (evidence: green-kinds.log, green-named-sides.log)

## 7. The bare page (R11)

- [x] 7.1 The cells of P24 against a live server, red.
      (evidence: red-bare.log, red-open-tab.log)
- [x] 7.2 The address, the text, the error state, the frame kept as it is;
      then, and only then, "Open in a new tab" on the row: no tree links to a
      broken page.
      (evidence: green-bare.log, green-open-tab.log)

## 8. The end

- [x] 8.1 The standing attachment and container journeys re-pinned.
      (evidence: journey-all.log: 691 passed, 1 flake (ab-tip.log, ab-base.log), no standing cell needed a re-pin)
- [x] 8.2 THE DOCS: steps, step links and attachments in the test run guide.
      (evidence: docs-site/docs/guides/testruns.md)
- [x] 8.3 The after shots, the pair with Allure, axe, the hit areas at 390.
      (evidence: journey-testview-final.log: 44 passed; parity.log)
- [x] 8.4 M16 to M33 each red, each restored byte for byte.
      (evidence: mutants.log, mutant-M23.log)
- [x] 8.5 The gates: the focused specs, the token lint, `glyphLaw`,
      `designSystemLaw`, `reportTypeFloor`, vocabulary, typos,
      `openspec validate --strict`, `dev lint` once.
      (evidence: specs-final.log, dev-lint.log, eslint.log, devtool-build.log, land-check; visual.log is red on the base too (keyviews-tip.log, keyviews-base.log))
- [x] 8.6 THE HANDOFF. **This change lands here.**
      (evidence: the handoff message)
