# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit, review,
check, commit". This spec is reviewed by opus (two rounds at most, A5) BEFORE any
implementation; the code review (GLM: routine, three declarations on a twice-ruled
token plus pins; by mutation, A9) and the UI review (the pairs on a live testrun, at
the tier the master names, A10) run in parallel on one commit; a fix-first verdict
gets one fix round to the same implementer (A7); implementers never commit: the
master lands by strict pathspec, then the committed tree is re-checked. Commands go
through the devtool (`just dev ...`), never raw `npm` or `pnpm`; `dev lint` ONCE, at
the end. Symbols, not line numbers (A4); the test mechanics are the implementer's.

## 1. The before, on the tip

- [x] 1.1 Run the focused slice on the tip (`statusContrast.spec.ts`,
      `reportHeadSubRow.spec.ts`, `reportV3RunSwitcher.spec.ts`,
      `uploadingState.spec.ts`) and record the tails. ORACLE: green on the tip
      (no pin reads the live words yet); the logs under `$TMPDIR`.
- [x] 1.2 Write P1 and P2 (design 4) BEFORE any declaration changes; run them on
      the tip. ORACLE: P1 red BY MEASUREMENT on the three light pairs ("2.09:1",
      "2.10:1", "2.00:1"; the resolver walking `tokens.css` for the pulse token,
      design 4), the three dark pairs green (7.45, 6.76, 8.21); P2 (a) red on the
      three rules, (b) red on the three `color:` declarations. The tails go in the
      handoff.
- [x] 1.3 Shoot the BEFORE pairs on a live testrun (`live-run-44` on the lane's
      seeded server; both themes at 1440 and 390): the head's word, the report
      crumb's run switcher opened on the list (the live rows carry the word), the
      runs page in its card view (the `runs-view-cards` toggle). Read each word's
      computed `color` per theme. ORACLE: `rgb(39, 202, 133)` on all three in both
      themes; the screenshots under the lane's `$TMPDIR` folder.

## 2. The ruling: every live word reads the accent text pair (R1)

- [x] 2.1 `web/src/views/TestRunReportView.vue`, the `.rp-live` rule: `color:
      var(--color-intent-primary-text)`; every other declaration verbatim; the
      rule's comment states the ruling (the pulse colour never paints the word; the
      runs table's `.lifecycle.live` precedent; the measure on the head's raised
      surface). ORACLE: the diff is one declaration and comment lines; P1's head
      pair and P2 (a) green for this site.
- [x] 2.2 `web/src/components/report/RunSwitcher.vue`, the `.rs-live` rule: the
      same declaration and a one-line comment (the measure on the popover's overlay
      surface; the trigger's dot keeps the pulse). ORACLE: the diff is one
      declaration and comment lines; P1's switcher pair and P2 (a) green for this
      site; `reportV3RunSwitcher.spec.ts` green.
- [x] 2.3 `web/src/components/TestRunCard.vue`, the `.livetag` rule: the same
      declaration and a one-line comment (the measure on the card's primary
      surface; "live" and "uploading" share the rule; the dot keeps the pulse).
      ORACLE: the diff is one declaration and comment lines; P1's card pair and
      P2 (a) green for this site; `uploadingState.spec.ts` green (the copy
      unchanged).
- [x] 2.4 `dev build` (vue-tsc) green; `dev check` (the lane gate). (vue-tsc green; dev check BY HAND: its web legs by hand, its heavy legs the quiet window's: the lane never runs the installing recipes)
- [x] 2.5 The mutants of design 4, each applied, run, restored, the restore's
      checksum logged: M1 three times (the pulse token restored in ONE rule per
      run: that site's light pair and P2 red, the other sites green, the dark
      pairs green); M2 (a literal in one rule: P1 and P2 red); M3 (the head's
      surface token moved to a `color-mix`: P1 red as unmeasurable); M4 (a new
      rule painting a word with the pulse token anywhere under `web/src`: P2 (b)
      red). ORACLE: six reds, each named, the tree restored after each
      (`git diff --stat` reads the expected files only).

## 3. The visual cell (R3, P3)

- [x] 3.1 `web/tests/visual/keyViews.vis.ts`: `liveRunId` (the API list,
      `externalRef === 'live-run-44'`, a twin of `nightlyRunId`) and the
      `view('report-live', ...)` entry (the report of the live testrun,
      `testrun-report`, the `report` cell's `.rp-meta` mask plus `SHARED_MASKS`; the
      dot is already in the shared masks, `visualSharedMasks.spec.ts` pins it); the
      describe's title counts nine views. ORACLE: the suite reads 18 key-view cells
      (16 + 2); the cell's shot shows the sub row with "live now", the dot's box
      masked, the word in the frame.
- [x] 3.2 `dev visual update` on the fix's tree: the two baselines
      `report-live-{light,dark}-linux.png` born. ORACLE: the update's diff list
      names the two new files and NO changed one (the `runs` cell shows the table,
      whose live word already reads the token; the report cell's nightly is
      finished); the PNGs in the handoff's file list.
- [x] 3.3 M1 on the head against the new baselines: measured, and the cell does NOT
      see the swap. The light cell stays green (83 px, 0.0064 per cent of the frame,
      under the suite's 0.1 per cent; the fix's own seed noise is 44 px), the dark
      cell green (the same hex). ORACLE: the run under M1 reads 18 passed
      (`3-3-m1-head-keyviews.log`); the cell documents the look, the law is P1's
      measurement and P2's source law (design 4, corrected by the code review).
- [x] 3.4 The documented measure for the two sibling words (design 5): the
      computed-style read per theme beside the pairs of 1.3's cells, shot AFTER.
      ORACLE: light `rgb(3, 86, 92)` on the three words, dark `rgb(39, 202, 133)`;
      the dark pairs pixel-equal outside the dots' boxes; no head, card or row
      changes height.

## 4. The known list shrinks (R4)

- [x] 4.1 `web/tests/designLaw/a11y-known.json`: the `_reported-not-gated` entry
      "the runs table's live pill reads --tor-live-pulse green on the light canvas
      (~2:1) while a testrun is LIVE" deleted (its cause fixed by 2.3; the list's
      law: an entry dies when its reason does). ORACLE: the diff is the one entry;
      the a11y gate green (the `_reported-not-gated` list is read by no staleness
      check, and the gate's runs page shows the table view, whose live word is
      already on the token).

## 5. The lane's gates

- [x] 5.1 The focused slice (`statusContrast.spec.ts`, `reportHeadSubRow.spec.ts`,
      `reportV3RunSwitcher.spec.ts`, `uploadingState.spec.ts`,
      `tokensRootBlock.spec.ts`, `visualSharedMasks.spec.ts`) and the design law
      (`designSystemLaw.spec.ts`); `dev lint` ONCE, at the end. ORACLE: the logs
      under `$TMPDIR`; zero new law findings, the ratchet lists still empty.
- [x] 5.2 Copy laws: the comments carry no em dash and no hex (the token lint's
      lesson: a hex in a comment reads as a literal to the next reader); the UI copy
      is untouched; the vocabulary gate green (`bash scripts/check-vocabulary.sh`);
      sentence case. ORACLE: the greps in the report.

## 6. Reviews and landing (the master)

- [x] 6.1 Code review (GLM, by mutation) and the UI pairs on one commit; one fix (on the fallback while Claude was closed; sonnet and opus re-confirm at the 02:20 reset)
      round answers both; the verdict text filed under the change.
- [x] 6.2 Land by strict pathspec (`TestRunReportView.vue`, `RunSwitcher.vue`,
      `TestRunCard.vue`, `statusContrast.spec.ts`, `keyViews.vis.ts`, the two PNGs,
      `a11y-known.json`, this change's folder); the committed tree re-checked
      (`bash scripts/token-lint.sh`, the LAW specs by file, the key views and the
      a11y gate's runs page on the committed build); the CHANGELOG line, the
      FOLLOWUPS entry retired, the ledger line written.
- [x] 6.3 Route design 7 to the queue: the switcher's active row in dark (3.91:1,
      the R0-d class, a brand.css decision; the candidate measure rides the entry:
spring-400 reads 4.61:1 on that composite by the gate's math); the card-view baseline, the master's
      option.
