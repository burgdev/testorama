# Tasks — fix-test-mechanics-batch-2

Per item, numbered by item (the dispatch's order). Every task ends with
its evidence recorded in the lane's log (the lane's own clone's log
dir); the code review reads the whole record. Section 0 is the spec
lane's own measure (done, its logs under `~/.tmp-ci/tmb2-spec-logs/`);
the implementer re-measures at its base before each item (a count
above the spec's RETURNS the extra sites, never swells the lane).

## 0. The measures on the tip `5eb7e29d` (the spec lane's; done)

- [x] 0.1 Item 1: the blame of every `waitForTimeout` under the three
      journeys against the law's landing `b3739be7`: 28 post-law sites
      (11, 15, 2); tree-wide 137 post-law in 26 files
      (`item1-waits-blame.txt`, `waits-blame.py`); the three journeys
      and the registry row-name journey green on a clean server, port
      8987, one worker: 69 passed (`journey/baseline-four-files.log`).
- [x] 0.2 Item 2: the four one-shot toast reads; the 0, 5 and 500 ms
      holds (`item2/m2b-held-back*.log`: 2, 2 and 4 failed of 20); the
      publication removed (`item2/m2a-removed.log`).
- [x] 0.3 Item 3: the checker's counts (`item3-void-awaits.txt`: 78
      in 25 files; `item3-not-thenable-awaits.txt`: 7 in 4 files).
- [x] 0.4 Item 4: the false green and the true red
      (`item4/m4a-media-moved.log`: 29 passed;
      `item4/m4b-token-swapped.log`: 1 failed, 28 passed).
- [x] 0.5 Item 5: the origin at the cell (`item5/probe-timeline.txt`);
      the teardown symptom not reproduced (`item5/alone-run*.log`,
      `canary-run*.log`, `sweep-*.log`); the class over the whole unit
      suite (`item5/family/leaks2.txt`, `family-run2.log`: 323 files,
      5,225 passed, 1 skipped; 29 cells in 8 files, 18 with a timer).
      The whole-suite run was unintended (a path error in the lane's
      own script): one run, used, named.
- [x] 0.6 Item 6: O1 and O2 green on the tip, red under their mutants
      (`item6/*.log`).
- [x] 0.7 Item 7: the growth sequences at 1x, the 400 px batch
      hold point: the tip red at 7.4 s, the growth inside the poll
      green (`item7/settle-1x.txt`, `item7/late.txt`).

## 1. The post-law fixed waits (three journeys, 28 sites)

- [ ] 1.1 Re-measure at the base: the blame of the three files; record
      the count and the sites (28 at this spec's tip).
- [ ] 1.2 Convert each site per its class (design 3.1: a scroll reached
      and held, 12; a hover's transition end, 7; an open state at rest,
      5; a tap's expansion at rest, 4): one auto-retrying fact wait per
      site, the first batch's shape; no assertion message moves, no
      timeout widened.
- [ ] 1.3 Prove per class: the three files whole on a clean seed (33,
      26 and 2 passed at the tip); each hold point (a deferred wheel
      handler, a lengthened transition, a delayed list response, a
      held-back expansion): the OLD cell's red replayed on the tip's
      file, the converted cell green; the poll deleted, red under the
      same hold; the fact never published, red at the poll's message.
- [ ] 1.4 Record the three files' wall-clock before and after (it does
      not grow) and the boundary: the three files carry no
      `waitForTimeout`; the tree's other post-law sites stand (109 in
      23 files at this spec's tip), returned (design 8).

## 2. The pattern spec's transient toast reads (four cells)

- [ ] 2.1 Convert the four reads to `waitForFact` through
      `toastsOf(wrapper)` (design 3.2); the expectations unmoved.
- [ ] 2.2 Prove: the file's 20 cells green; the publication removed
      reds each cell naming its toast; held back 500 ms the tip's four
      red (replayed) and the converted four green; the wait deleted,
      red under the hold.

## 3. The void awaits (72 sites in 27 files; 13 returned)

- [ ] 3.1 Re-measure at the base with the checker (the spec lane's
      `void-awaits.cjs` shape: every `await` whose operand's type is
      `void`, then the not-thenable net); record the sites; the
      thirteen sites of `milestone-picker-keyboard-model.e2e.ts` and
      `entityIdPrefixOnFill.e2e.ts` are the narrow-tier batch's and
      RETURN.
- [ ] 3.2 Drop each absorbed `await`; the `forEach` over `setValue`
      callbacks in `defectsDetailV2.spec.ts` becomes a real wait;
      `ds-nav-zen.e2e.ts`'s `await appReady` becomes `appReady(page)`.
- [ ] 3.3 Prove: each touched file whole green (the counts before and
      after); the `forEach` cell under its hold point (one update held
      back: the tip reds at "2 defects", the new green; the wait
      deleted, red); the `ds-nav-zen` cell under its hold point, or the
      honest record that the preceding retrying expects carry the wait
      (design 5, 3b); the checker's count zero under the touched files.

## 4. The seven regex-over-text rows

- [ ] 4.1 Re-cut the seven rows through `styleRules`, `commaMembers`
      and `declarations` (design 3.4): one base rule, its comma
      members, its declaration; the titles and the S-C3 citations kept.
- [ ] 4.2 Prove: the file's 29 cells green, its count unchanged; the
      four mutants (the rule under a media prelude: the old row green,
      the new red "at the base"; the token swapped: both red; the text
      left in a comment: the old green, the new red; a compound
      qualifier on the selector: the old green, the new red).

## 5. The dialog exit-timer leaker by class (seven files, one helper)

- [ ] 5.1 Write the helper under `web/tests/helpers/`: a mount that
      records every wrapper, an afterEach that unmounts them and then
      asserts `openLayers()` empty, its message naming the cell.
- [ ] 5.2 Adopt it in `torFilter.spec.ts`, `torFilterPicker.spec.ts`,
      `settingsImport.spec.ts`, `reportV3List.spec.ts`,
      `defectCompareGroups.spec.ts`, `overlayFocus.spec.ts` and
      `milestoneSources.spec.ts`; each keeps its own body wipe.
- [ ] 5.3 Prove: the seven files whole green, their output clean (no
      double-unmount error); the stack probe re-run over the seven (the
      spec lane's shape): no cell ends with a layer unpopped or a timer
      armed (25 and 15 at the tip); the three mutants (an untracked
      wrapper with the ask confirmed at the cell's end reds at that
      cell; the unmount dropped reds an open tracked layer; the
      assertion dropped is silent again).

## 6. The popover batch's O1 and O2

- [ ] 6.1 Add O1 after P8 inside the P6/P7/P8 describe (the
      reviewer's cell text); add O2 after S3 in the landing describe
      (S1's body mounted open, the leave's end through `waitForFact`).
- [ ] 6.2 Prove: `ui/TorPopover.spec.ts` 66 green and
      `ui/torSheet.spec.ts` 7 green; the guard dropped from
      `reReadShift` reds O1 alone; from `watchShiftAgain` 66 green
      (recorded, design 8); the watcher's `immediate` dropped reds O2
      alone; the landing dropped reds S1, S2 and O2.

## 7. The registry settle's fixed growths

- [ ] 7.1 Convert `everyRowInView` (design 3.7): the growth inside the
      poll, the gap closed across two reads, the clock at the config's
      8 s, the message naming the gap and the growths.
- [ ] 7.2 Prove: the journey 8 of 8 on a clean seed; the 400 px batch
      after the first closed read: the tip's settle reds at the poll
      (replayed), the converted green; a world no growth closes reds
      at the poll naming the gap and the growths; the growth removed
      from the poll reds in every world.

## 8. The deltas and the gates (the lane's own tree)

- [ ] 8.1 The deltas: the lane's `build-deltas.py --check` at its base
      (the three MODIFIED blocks re-derived from the main specs' bytes;
      lost words 0).
- [ ] 8.2 The no-pixel proof: `git diff <base>..<tip> -- web/src` is
      empty; the zones hold (no file outside `web/tests` and the
      change's own files; no narrow-tier batch file).
- [ ] 8.3 `openspec validate fix-test-mechanics-batch-2 --strict`
      green; `bash scripts/check-vocabulary.sh` green; `./devtool
      typos` at the recorded count 2; `dev lint` once, at the end.
- [ ] 8.4 The handoff report: per item, what landed with evidence (test
      tails, the mutants' reds, file and symbol for every claim); the
      files-touched list complete (the master's pathspec); the seven
      returns (design 8) as ledger lines.
