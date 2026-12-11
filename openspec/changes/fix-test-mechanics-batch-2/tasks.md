# Tasks — fix-test-mechanics-batch-2

Per item, numbered by item (the dispatch's order). Every task ends with
its evidence recorded in the lane's log (the lane's own clone's log
dir); the code review reads the whole record. Section 0 is the spec
lane's own measure (done, its logs under `~/.tmp-ci/tmb2-spec-logs/`);
the implementer re-measures at its base before each item (a count
above the spec's RETURNS the extra sites, never swells the lane).

EXECUTION ORDER AND PRECONDITION (design 1): Item 8 touches no
narrow-tier file and OPENS FIRST, ALONE on this spec's approval (Stage
A: section 8 + gates 9.2–9.4 on its two files). Items 1 to 7 open only
after `fix-narrow-tier-overflow` has closed (Stage B: sections 1–7 +
gates 9.1–9.4; its landing `376f0bda` re-pinned `attachmentBack.spec.ts`,
whose four void awaits this batch takes by the master's ruling).

## 0. The measures (the spec lane's; done: `5eb7e29d` at the first round, the landed tip `c63c1f01` at the fix round)

- [x] 0.1 Item 1: the blame of every `waitForTimeout` under the three
      journeys against the law's landing `b3739be7`: 28 post-law sites
      (11, 15, 2); tree-wide at the landed tip 116 other post-law sites
      in 24 files (`item1-waits-blame.txt`,
      `item1-waits-blame-at-c63c1f01.txt`, `waits-blame.py`); the three
      journeys and the registry row-name journey green on a clean
      server, port 8987, one worker: 69 passed
      (`journey/baseline-four-files.log`).
- [x] 0.2 Item 2: the four one-shot toast reads; the 0, 5 and 500 ms
      holds (`item2/m2b-held-back*.log`: 2, 2 and 4 failed of 20); the
      publication removed (`item2/m2a-removed.log`).
- [x] 0.3 Item 3: the checker's counts (`item3-void-awaits.txt`,
      `item3-not-thenable-awaits.txt`: at the landed tip 84 void-typed
      in 28 files and 7 more in 4 files; 19 of them in five
      narrow-tier files).
- [x] 0.4 Item 4: the false green and the true red
      (`item4/m4a-media-moved.log`: 29 passed;
      `item4/m4b-token-swapped.log`: 1 failed, 28 passed).
- [x] 0.5 Item 5: the origin at the cell (`item5/probe-timeline.txt`);
      the teardown symptom not reproduced (`item5/alone-run*.log`,
      `canary-run*.log`, `sweep-*.log`); the class over the whole unit
      suite (`item5/family/leaks2.txt`, `family-run2.log`: 323 files,
      5,225 passed, 1 skipped). THE PROBE READ IN `afterEach`, BEFORE
      `onTestFinished`: its raw 29 cells, 8 files, 18 timers counted
      `reportV3List.spec.ts`'s five cells (its fifteen mounts unmount
      there). RE-READ, the true class: 24 cells in 7 files, 13 timers;
      the six absorbed files 20 cells and 10 timers (`torFilter` 8 and
      5, `settingsImport` 6 and 1, `defectCompareGroups` 2 and 1,
      `torFilterPicker` 2 and 1, `overlayFocus` 1 and 1,
      `milestoneSources` 1 and 1); `milestones.spec.ts` 4 and 3
      (returned). The whole-suite run was unintended (a path error in
      the lane's own script): one run, used, named.
- [x] 0.6 Item 6: O1 and O2 green on the tip, red under their mutants
      (`item6/*.log`).
- [x] 0.7 Item 7: the growth sequences at 1x (`item7/settle-1x.txt`).
      The lane's own replay of the converted settle was A FALSE GREEN
      (`item7/late.txt`: its batch never fired on that road); the
      review's replay stands (`~/.tmp-ci/tmb2-review-glm54-logs/probe-item7.log`:
      the batch injected synchronously at the poll's first closed read;
      green in 1.9 s with the gap 320 read; never-closes red at 8.0 s).
- [x] 0.8 Item 8: the gate's test reproduced through the devtool
      (`item8/devtool-test.log`: FAIL in 36.8 s; each stub 24 unknown
      reads of the triage queue); the tail, verbatim, against a
      stand-in per world (`item8/tail-worlds.txt`: stable 4.1 s green;
      waves 8.1 s green; moving 32.6 s red; the stub's own answer 33.3
      s red, the same message; the pair 33.3 s each).

## 8. The Tier-3 gate's red (OPENS FIRST, ALONE — Stage A)

- [ ] 8.1 The stub (`cmd/devtool/seed_scratch_test.go`): `seedStub`
      gains `GET .../triage/queue` answering a stub-controlled
      non-negative integer `page.total` (default fixed `0`, passing
      the three-reads-stable law in one round; design 3.8a); update
      `seedEndBound` for the ~5 s journey quiet time (law L3, no
      `margin<10x` on a quiet box). Go TEST file alone; no product
      file moves.
- [ ] 8.2 The tail (`web/tests/journey/seed-journey.sh`, design 3.8b):
      require a non-negative integer `page.total` (reject non-2xx, bad
      JSON, missing/`null`/non-int); red AT ONCE on the first
      unreadable read naming the route and what it read; keep the
      first batch's default margin on a moving total naming the totals
      read, paced for tests via a test-only env knob (`SCALE_SERIES`
      shape, default unchanged); update the tail comment to tell the
      two reds apart.
- [ ] 8.3 Prove: `dev test TestSeedScratch ./cmd/devtool` green — P8-a
      pair test green (3 queue reads/leg, today's 36.8 s red gone);
      P8-b moving total paced through the test-only knob reds within
      `seedFailedEndBound` naming the totals (never a 32 s spin); P8-c
      unreadable reply (`200 {"data":{}}` or non-2xx) reds at once (1
      read, within `seedFailedEndBound`) naming the route and bad
      reply, never `"never settled"`; plus the three mutants of design
      5, row 8.

## 1. The post-law fixed waits (three journeys, 28 sites; Stage B)

- [ ] 1.1 Re-measure at the base: the blame of the three files; record
      the count and the sites (28 at both tips).
- [ ] 1.2 Convert each site per its class (design 3.1: a scroll reached
      and held, 12; a hover's transition end, 7; an open state at rest,
      5; a tap's expansion at rest, 4): one auto-retrying fact wait per
      site, the first batch's shape; in mobileDefectsComments the
      `clear` boxes are read inside the scroll poll (guarded when the
      sheet has no scroller); no assertion message moves, no timeout
      widened.
- [ ] 1.3 Prove per class: the three files whole on a clean seed (33,
      26 and 2 passed at the tip); each hold point (a deferred wheel
      handler, a lengthened transition, a delayed list response, a
      held-back expansion): the OLD cell's red replayed on the tip's
      file, the converted cell green; the poll deleted, red under the
      same hold; the fact never published, red at the poll's message.
- [ ] 1.4 Record the three files' wall-clock before and after (it does
      not grow) and the boundary: the three files carry NO POST-LAW
      `waitForTimeout` (the two pre-law grandfathered sites of
      `mobileDefectsComments.e2e.ts` stand); the tree's other post-law
      sites stand (116 in 24 files at the landed tip), returned
      (design 8).

## 2. The pattern spec's transient toast reads (four cells)

- [ ] 2.1 Convert the four reads to `waitForFact` through
      `toastsOf(wrapper)` (design 3.2); the expectations unmoved.
- [ ] 2.2 Prove: the file's 20 cells green; the publication removed
      reds each cell naming its toast; held back 500 ms the tip's four
      red (replayed) and the converted four green; the wait deleted,
      red under the hold.

## 3. The void awaits (72 sites in 27 files; 19 returned)

- [ ] 3.1 Re-measure at the base with the checker (the spec lane's
      `void-awaits.cjs` shape: every `await` whose operand's type is
      `void`, then the not-thenable net); record the sites (91 in 32
      files at the landed tip). The nineteen sites of the narrow-tier
      batch's five files (`milestone-picker-keyboard-model` 10,
      `entityIdPrefixOnFill` 6, `detectors-id-column` 1,
      `report-attachments-sheet` 1, `filterGroupsEditor.spec.ts` 1)
      RETURN to that batch's fix round (design 8.2);
      `attachmentBack.spec.ts`'s four are this batch's (the master's
      ruling; the precondition above).
- [ ] 3.2 Drop each absorbed `await`; the `forEach` over `setValue`
      callbacks in `defectsDetailV2.spec.ts` becomes a real wait;
      `ds-nav-zen.e2e.ts`'s `await appReady` becomes `appReady(page)`.
- [ ] 3.3 Prove: each touched file whole green (the counts before and
      after; all FOURTEEN touched journey files on a clean seed, one
      worker); the `forEach` cell under its hold point (one update held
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

## 5. The dialog exit-timer leaker by class (six files, one helper)

- [ ] 5.0 The base re-probe, BEFORE any adoption: the stack probe (the
      spec lane's shape: the stack's growth and the live exit timers
      per cell) with its read placed AFTER `onTestFinished` — the
      probe's own `onTestFinished`, registered in a `beforeEach`, so
      the stack order runs it after the cell's own cleanups; over the
      whole unit suite ONCE under the lane's cap, or the dialog-bearing
      family. Record the leaker cells, files and timers (24, 7 and 13
      at the landed tip); a NEW leaker file outside the six is adopted
      with the rest or RETURNED, named (A16).
- [ ] 5.1 Write the helper under `web/tests/helpers/`: a mount that
      records every wrapper; an afterEach that SKIPS a wrapper already
      unmounted, unmounts the rest, then asserts `openLayers()` empty
      naming the cell, and in a `finally` drains any layer still on the
      stack (design 3.5's two traps).
- [ ] 5.2 Adopt it in `torFilter.spec.ts`, `torFilterPicker.spec.ts`,
      `settingsImport.spec.ts`, `defectCompareGroups.spec.ts`,
      `overlayFocus.spec.ts` and `milestoneSources.spec.ts`; each keeps
      its own body wipe. `reportV3List.spec.ts` is NO leaker (it
      unmounts in `onTestFinished`) and is NOT adopted.
- [ ] 5.3 Prove: the six files whole green, their output clean (no
      `[Vue warn]: Cannot unmount an app that is not mounted`); the
      re-probe over the six: no cell ends with a layer unpopped or a
      timer armed (20 and 10 at the tip); the four mutants (an
      untracked wrapper with the ask confirmed at the cell's end reds
      at that cell ALONE and the cell after it stays green — the drain;
      the unmount dropped reds an open tracked layer; the assertion
      dropped is silent again; the skip dropped prints Vue's warning
      in a file that unmounts in its cells).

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
- [ ] 7.2 Prove, in the REVIEWER's REPLAY SHAPE (the 400 px batch
      injected SYNCHRONOUSLY inside the poll, at its first closed
      read; never the lane's first shape, whose batch never fired on
      the converted road): the journey 8 of 8 on a clean seed; under
      the batch the tip's settle reds at the poll (replayed) and the
      converted settle is green — its log MUST record the injected gap
      of about 320 READ by the poll and a growth count ABOVE the
      un-injected baseline (two growths against one; three against
      two), or the replay is void; a world no growth closes (the
      list's box pinned at 200 px) reds at the poll naming the gap and
      the growths; the growth removed from the poll reds in every
      world.

## 9. The deltas and the gates (Stage A: 9.2–9.4 on item 8's two files; Stage B: 9.1–9.4 whole)

- [ ] 9.1 The deltas: the lane's `build-deltas.py --check` at its base
      (the three MODIFIED blocks re-derived from the main specs' bytes;
      lost words 0).
- [ ] 9.2 The no-pixel proof: `git diff <base>..<tip> -- web/src` is
      empty and no non-test Go file moves; the zones hold (no file
      outside `web/tests`, the change's own files and item 8's one Go
      test file; no narrow-tier batch file).
- [ ] 9.3 `openspec validate fix-test-mechanics-batch-2 --strict`
      green; `bash scripts/check-vocabulary.sh` green; `./devtool
      typos` at the recorded count 2; `dev lint` once, at the end.
- [ ] 9.4 The handoff report: per item, what landed with evidence (test
      tails, the mutants' reds, file and symbol for every claim); the
      files-touched list complete (the master's pathspec); the eight
      returns (design 8) as ledger lines, each with its owner.
