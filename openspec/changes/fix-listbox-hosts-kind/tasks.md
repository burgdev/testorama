# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(GLM: routine, five attributes, two comment clauses and pins; by mutation,
A9) runs on one commit with the UI review the master rules (design 7: no
pixel moves, a did-it-render pair at the flash tier at most, A10); a
fix-first verdict gets one fix round to the same implementer (A7);
implementers never commit: the master lands by strict pathspec, then the
committed tree is re-checked. Commands go through the devtool (`just dev
...`), never raw `npm` or `pnpm`; the web unit slice runs by hand in the
lane-worker law's form; `dev lint` ONCE, at the end. Symbols, not line
numbers (A4); the test mechanics are the implementer's (design 5's ten
hazards). One ruling, two hosts (the milestone picker, the attach
picker), one sentence, seven zones (design 7). THE CUT: this change's two
MODIFIED blocks are the main spec's blocks at `3c235cf3` plus their
additions (diffed: pure additions, 0 lines changed or lost); the ADDED
block is new.

## 1. The before, on the tip (design 2 measured it; the implementer's
      cells re-read it in their own tier before the fix)

- [ ] 1.1 The attach picker's unit cell, written first and run on the tip
      (`defectsCustomPatterns.spec.ts`, design 5, pin 1's reads).
      ORACLE: RED: the panel reads `role="listbox"`, the trigger's
      `aria-haspopup` reads `listbox`, a Tab on the trigger is not
      intercepted.
- [ ] 1.2 The milestone picker's unit cell, written first and run on the
      tip (`milestoneCombobox.spec.ts`, pin 3's reads). ORACLE: RED: the
      panel `listbox`, the attribute `listbox`, no listbox under the
      panel, the `li`s bare, the Tab not intercepted.
- [ ] 1.3 The journey's two cells and the sibling scan, written first and
      run on the tip (pins 2 and 4). ORACLE: RED: the milestone panel
      reads `aria-required-children` critical on the panel and
      `aria-required-parent` critical on every option; the attach panel
      reads `aria-required-children` critical at open and with a
      candidate; both themes; `nested-interactive` and `color-contrast`
      reported in the record, not gated (design 6 (a), (b)); the cells'
      BEFORE shots taken in both themes (the pairs of 7.4).

## 2. Z1: the attach picker (`web/src/components/defects/ResultDefectLinks.vue`)

- [ ] 2.1 `kind="dialog"` on the component's `TorPopover`; the `label`,
      the candidates list's `role="listbox"`, its `aria-label`, the
      field's `aria-controls` and every option untouched; one clause of
      the header's "THE PICKER (U10)" paragraph names the kind's reason
      (the panel holds a field and notes: a dialog over one listbox).
      ORACLE: the diff is one attribute and comment lines; the cell of
      1.1 green.

## 3. Z2: the milestone picker (`web/src/components/milestones/MilestoneCombobox.vue`)

- [ ] 3.1 `kind="dialog"` on the component's `TorPopover`; the `label`
      stays "Milestone".
- [ ] 3.2 `role="listbox"` and `aria-label="Milestones"` on the options'
      `ul` (the `v-else` list), and `role="presentation"` on each of its
      `li`; the option buttons (their `role="option"`, `aria-selected`,
      testids, handlers) untouched; one clause of the header comment
      names the shape and its reason (an option is its row's own button;
      a list item takes no role of its own). ORACLE (3.1 and 3.2): the
      diff is three attributes and comment lines; the cell of 1.2 green.

## 4. Z3 and Z4: the unit cells

- [ ] 4.1 The attach picker's cell (pin 1) in a describe of its own, the
      popover body queried globally: the panel's role and name, the
      trigger's `aria-haspopup`; after the search answers, exactly ONE
      listbox under the panel, named, its id the field's
      `aria-controls`; focus put on the trigger while open, a Tab
      intercepted and landed on the combobox field. ORACLE: green on the
      fix.
- [ ] 4.2 The standing assertion on the attach trigger's
      `aria-haspopup` moved from `listbox` to `dialog`. ORACLE: green;
      no other assertion edited.
- [ ] 4.3 The milestone picker's cell (pin 3): the panel's role and
      name, the attribute, the ONE listbox (the options' `ul`, named
      "Milestones"), every option's nearest listbox that `ul`, every
      `li` under the panel `role="presentation"`, the trigger's Tab
      landed on the filter field. ORACLE: green on the fix.
- [ ] 4.4 The mutants (A9), each applied, run, restored, the checksum
      logged: the attach picker's kind back (4.1 red); the milestone
      picker's kind back, its `ul`'s role dropped, its `li`s'
      `presentation` dropped (each reds 4.3).
- [ ] 4.5 `web/tests/ui/TorPopover.spec.ts` green and UNEDITED (pin 5:
      P3 and P4, the engine's `listbox` arm).

## 5. Z5: the journey (`web/tests/journey/`)

- [ ] 5.1 The cells (pins 2 and 4), in a file of the implementer's
      choosing, never `ds-runs-narrow.e2e.ts` (design 5's hazard 6):
      phone contexts at 390 with touch, both themes by the H1 recipe;
      the milestone picker on a testrun's report head (the lazy list's
      first answer awaited: a count above zero); the attach picker on a
      failed result's detail, the Defects tab, at open and with a search
      that answers (the searched defect the cell's own creation: a
      stable fact); a sibling scan over `.tor-pop` at every impact
      level, gated on `aria-required-children`, `aria-required-parent`
      and `aria-allowed-role`, `nested-interactive` and
      `color-contrast` reported; the shape read in the record (the
      role, the name, the attribute, the listboxes under the panel, the
      Tab from the trigger's landing). ORACLE: green on the fix; the log
      names the rules that ran, their impacts and what was reported.
- [ ] 5.2 The mutants (A9): each kind back (the scans critical); the
      milestone list's role alone (`aria-required-children` on the list,
      `listitem` x3); each restored, the checksum logged.
- [ ] 5.3 The standing legs green and unedited: `coarseFloor.vis.ts`
      (the milestone trigger's floor), the styleguide route's scan (the
      TorPopover chapter mounts `menu` and the default). The battery is
      the master's quiet-window job.

## 6. Z6: the doc row (`web/styleguide/TorPopover.md`)

- [ ] 6.1 The `kind` row's Meaning carries the sentence exactly as
      design 3 writes it; no other line of the chapter moves.
      ORACLE: the diff is one table row; no em dash, no hex.

## 7. The lane's gates, reviews and landing

- [ ] 7.1 The unit slice by file, by hand (`cd web && pnpm run test <spec
      files> --maxWorkers=2`): `tests/defectsCustomPatterns.spec.ts`,
      `tests/milestoneCombobox.spec.ts`, `tests/ui/TorPopover.spec.ts`,
      `tests/milestones.spec.ts`, `tests/defectsFloorsFx.spec.ts`,
      `tests/reportHeadSubRow.spec.ts` green whole.
- [ ] 7.2 The two MODIFIED blocks re-verified byte-exact against the
      main spec as the landing finds it (cut at `3c235cf3`; re-cut only
      if another change lands on a block first).
- [ ] 7.3 `openspec validate fix-listbox-hosts-kind --strict` green;
      `dev build` and `dev check` (the lane gate) green;
      `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included; `./devtool typos` green.
- [ ] 7.4 The AFTER evidence: the cells of 5.1 shot in both themes at
      390 and at 1440 (the probe's recipe, design 2: the same reaches).
      ORACLE: axe's three rules zero over both panels; the attach panel
      `role="dialog"`, the milestone panel `role="dialog"` with ONE
      listbox under it in the record; a Tab from each trigger lands on
      the panel's field with the panel open.
- [ ] 7.5 The web gates at the landing, on the committed tree: `bash
      scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty.
      `dev lint`, once, at the very end.
- [ ] 7.6 The reviews at design 7's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [ ] 7.7 The ledger lines (A12): the sentence, the two hosts and the
      doc row closed by this change's commit; design 6's four findings
      (the attach option's focusable child, the dark highlighted rows'
      muted words, the open's focus landing, the kind with no host)
      before the master.
- [ ] 7.8 Archive the change.
