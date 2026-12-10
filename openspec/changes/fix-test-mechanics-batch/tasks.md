# Tasks — fix-test-mechanics-batch

Per item, numbered by item (the dispatch's order). Every task ends
with its evidence recorded in the lane's log under
`~/.tmp-ci/tmb-spec-logs/` (or the lane's own clone's log dir); the
code review reads the whole record.

## 0. The red unit spec on the tip (the ledger entry)

- [ ] 0.1 Measure: run `web/tests/intentTokenMigration.spec.ts` on the
      lane's tip (vitest by hand, `--maxWorkers` passed); record 4
      passed, 1 failed, the offenders `TorMetaLine.vue:113/:114
      [.sg-pill]` (the spec lane's run: 10:23, this branch's base).
- [ ] 0.2 Add the STATUS_TRUE entry for
      `src/views/styleguide/sections/TorMetaLine.vue` `.sg-pill` with
      the reason citing its product twin (design 0's exact entry).
- [ ] 0.3 Prove: the file's 5 tests green (the red gone); mutant m1
      (the entry deleted) reds test 1 naming the two offenders;
      mutant m2 (the section's `.sg-pill` status hues removed, a
      product mutation on the review's own build) reds test 2's
      dead-entry check. No product file edited.

## 1. fix-character-window-pins (the sweep)

- [ ] 1.1 Enumerate: every unit spec under web/tests that reads a
      product source file's text and asserts a substring through a
      character window; classify each site (window pin / array or
      rendered-text slice / other) with the counts recorded (the
      ledger's 26 at its tip; the spec lane's greps: 30 files with a
      literal numeric `slice(0, N)`, 21 also reading source files).
- [ ] 1.2 For each window pin: measure its slack (the window's end
      minus the pinned content's end — the quick rail's method);
      record each number.
- [ ] 1.3 Re-cut each window pin that means a rule to the rule parse
      (the local cssRules reader; the pin naming selector, media
      prelude, declaration — the quick rail's cell shape). Where the
      window means something else, record the ruling (KEPT, with its
      reason).
- [ ] 1.4 Prove per re-cut: the before-red replayed (a comment grown
      between the anchor and the content reds the OLD pin; the re-cut
      stays green); the named mutant red (the rule's media moved /
      declaration deleted / selector renamed) at the cell's message.
- [ ] 1.5 Run every touched spec file whole (green); record the
      before/after counts.

## 2. fix-journey-fixed-waits

- [ ] 2.1 Measure: grep the two files' fixed waits on the tip (the
      row semantics' four; the tab trap's six mentions — the settle
      helper, its four calls, the direct 450); record the sites.
- [ ] 2.2 Convert each site to one auto-retrying fact wait (design
      2's mapping; no assertion message moves, no timeout widened);
      the `settle` helper retires or becomes a fact-waiting helper.
- [ ] 2.3 Prove: both journeys green (a clean seed, the recorded pid
      stopped); the mutant that removes each fact's publication reds
      the converted cell; the suite's wall-clock recorded (it does
      not grow).
- [ ] 2.4 Record the boundary: the grep of `waitForTimeout` under
      web/tests/journey on the tip (the grandfathered set, about 120
      mentions across 27 files) beside the diff (only the two files).

## 3. fix-ds-runs-narrow-two-line-flake

- [ ] 3.1 Measure: reproduce the flake (a freshly restarted scratch
      server, a private port, a clean seed, the two-line-rows cell
      FIRST); record the failing line and the row that caused it (the
      seeded live run with the empty title the prime suspect).
- [ ] 3.2 Fix: the cell waits for the rows' settled fact before the
      shape read (the row set stable, every seeded row's counts
      present); the untitled row handled by construction (guarded
      reads or a named exclusion rule — design 3).
- [ ] 3.3 Prove: the cell green on the trigger and in isolation, N
      times; the pins unmoved (the two-line pitch, the title minimum,
      the one-title-x); the mutants red (the wait deleted → the flake
      returns; the exclusion widened → the title-minimum pin reds).

## 4. The defectsPattern flake and the seed's settling

- [ ] 4.1 Measure: reproduce defectsPattern's flake under the family
      slice's conditions (repeat until red); record the failing cell
      and the transient (the spec lane's two isolated runs were green
      — the flake needs the load).
- [ ] 4.2 Fix: convert the flaky read to a stable-fact wait through
      the shared helper; prove the law's two mutants (the fact's
      publication removed reds the cell; the wait removed, the early
      read restored, reds it under the reproduction's conditions).
- [ ] 4.3 Fix: seed-journey.sh's tail waits on the settled triage
      queue (poll the total, stable across two reads; the bound's
      margin and proof stated in the comment — the timing-bound law).
- [ ] 4.4 Prove: the script's wait reds when its fact is held back
      (the mutant); a journey run after the seed walks the settled
      registry (10 suggestions, the count recorded).

## 5. The registry row-name settle poll under load

- [ ] 5.1 Fix: widen the fact (design 5): the settle polls the gap
      closed AND stable (two consecutive reads ≤ 2); the growth loop
      progress-guarded (it continues while the gap shrinks; a
      no-progress reading aborts with the gap and iteration count in
      the message). The clock stays at the config's 8 seconds.
- [ ] 5.2 Prove: the journey green in isolation (8 of 8, twice); the
      mutants red (the growth guard dropped → the grouped-by-status
      cell reds with a gap > 2; the stability read dropped → the flake
      returns under repetition).

## 6. The mobileDefectsComments gate

- [ ] 6.1 Fix: the gate confirms a suggestion when no open defect
      WITH OCCURRENCES exists (the open defects' occurrence counts
      read; design 6). The cell's assertion unchanged.
- [ ] 6.2 Prove: the cell green in isolation on a clean seed (the
      before-red, the ledger's measure); the mutant (the occurrences
      condition dropped) reds it in isolation again; the serial
      battery's green holds.

## 7. The entity id spec's one-word typing fix

- [ ] 7.1 Fix: `interface EidProps` becomes the type alias (one word
      of code); the `// pi-lens-ignore: 2322` comment removed.
- [ ] 7.2 Prove: the file's 19 cells green; `vue-tsc` green; the
      lens's live probe (source=lsp, path-scoped) emits no TS 2322 on
      the mount line (the finding retired by its cause).

## 8. audit-quick-strip-snap-parity (the audit)

- [ ] 8.1 Read and cite the two landed rulings (the report strip's
      NO SNAP by fix-mobile-report-regressions task 1 with its
      load-flip measurement; the registry rail's snap by D2) — the
      parity reading closes (lawful asymmetry, not drift).
- [ ] 8.2 Measure the registry rail's load-flip (a cold load at a
      touch tier, a private port, a clean seed): the rail's resting
      scrollLeft and the first chip's visibility; record the numbers.
- [ ] 8.3 Rule the branch: (A) not real → add the fact cell (a cold
      reload at a coarse tier, the rail rests at 0, the first chip
      visible) with its mutant (a cold-load scroll of the rail reds it;
      the snap into the base rule reds the file's four fine-tier pins,
      the cell green — the code review's measures);
      (B) real → the product fix RETURNS as a ledger line carrying
      the measurements; nothing lands.
- [ ] 8.4 Prove (branch A): the cell green; the cell's own mutant reds
      the cell; the forced flip (chips 0 wide, full at ~500 ms) leaves
      the rail at 0.

## 9. fix-named-card-group-scope — RETURNS

- [ ] 9.1 Record the return in the lane's handoff (the finding, the
      ledger's line, the reason: the fix is product code under
      web/src); nothing lands.

## 10. fix-query-deadline and fix-touch-hover-stick — RETURN

- [ ] 10.1 Record both returns in the lane's handoff (each finding,
       each ledger line, the reason: one Go, one web/src); nothing
       lands.

## 11. The batch's gates (the lane's own tree)

- [ ] 11.1 The no-pixel proof: `git diff <base>..<tip> -- web/src` is
       empty; the zones hold (no file outside web/tests and the
       change's own files).
- [ ] 11.2 The focused cells green (each touched spec file whole,
       each touched journey on a clean seed with the recorded pid
       stopped); the named mutants red at their cells.
- [ ] 11.3 `openspec validate fix-test-mechanics-batch --strict`
       green; the vocabulary gate green; `./devtool typos` at the
       recorded count 2; `dev lint` once, at the end.
- [ ] 11.4 The handoff report: per item, what landed with evidence
       (test tails, the mutants' reds, file:line for every claim);
       the files-touched list complete (the master's pathspec); the
       returns (9, 10, and 8-B if it rules) as ledger lines.
