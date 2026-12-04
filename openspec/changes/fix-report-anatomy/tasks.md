# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by opus (two
rounds at most, A5) BEFORE any implementation; the code review
(sonnet, by mutation) and the UI review (opus, on the pairs) run in
parallel on one commit (A10); fix-first verdicts get one fix round to
the same implementer (A7); implementers never commit: the master lands
by strict pathspec, then the committed tree is re-checked. Commands go
through the devtool (`just dev …`), never raw `go test`, `npm` or
`pnpm`. ORDER: this change lands AFTER `add-ui-page-anatomy` task 5
(which puts `TestRunReportView.vue` in `ANATOMY_EXEMPT`); task 1's
before cells are shot on that tree.

## 1. The before, on the tree with the exemption

- [ ] 1.1 Clone the tip after `add-ui-page-anatomy` task 5 has landed;
      build and serve it (the BEFORE) on an unused port with the
      journey seed lane E used (the sweep's runs, the empty run, the
      parity run `ci-nightly#1` with its manual milestone). Shoot the
      gate's cells (design 6: the sweep's 36 report cells plus lane
      E's 52), clock frozen, reduced motion, fonts settled; record per
      cell the boxes of the four masked regions, the head's height,
      the top of the pane tabs strip. ORACLE: the cells and the boxes
      log; the parity cells read 145 (1440), 125 (820), 140 (390).

## 2. The sub row: the resting word out, the id in

- [ ] 2.1 The lifecycle item of `.rp-sub` renders "live now" (with its
      dot) for a live run and "closed" for a closed run, and NOTHING
      for a finished run; "finished by <reason>" for a non-explicit
      finish and the hidden tag are unchanged (design 3, C1).
- [ ] 2.2 The run's id joins the sub row LAST through `TorEntityId`
      (`kind="run"`, the default text form; design 4); no host rule
      touches its `white-space`, `display` or width.
- [ ] 2.3 Pins (the mechanics are the implementer's): the four
      lifecycle cases of 2.1 (a timeout finish reads "finished by
      timeout" once); the hidden tag as before (a hidden run under
      `?show=hidden` reads "hidden", a purge-pending one
      "deleted: purge pending"); the fixture's id `run_`-shaped (a
      foreign id renders raw through the passthrough); the id's text
      is `RUN-` plus the last seven characters of the run id, its
      `title` the full id, the last child of the sub row. ORACLE: red
      first for each pin (the word restored; the hidden tag dropped;
      the id absent; the id's prefix dropped), then green.
- [ ] 2.4 The compact form's name yields (design 5, E1; the master's
      zone grant, design 9): in `MilestoneCombobox.vue`, under the
      `compact` class alone (the report's sub row passes it;
      `UnassignedRunsLane` does not), the control's root takes design
      5's MECHANISM (the line break computed on the floor, not the
      whole name) and the name truncates with an ellipsis down to the
      floor, the trigger's existing
      `title` keeping the full name; nothing else in the file moves.
      ORACLE: the band cell of 5.3 (the name ellipsized, the id on one
      line, the head equal); `UnassignedRunsLane`'s control pinned
      without the compact class.

## 3. The three equal swaps and the INTERIM rules

- [ ] 3.1 Re-apply lane E's sub-row patch
      (`_work/shots/e-dropped-out/patches/E-attempt-r1-subrow-NOT-LANDED.patch`)
      on the tip by hand, reading each hunk: the pane head on
      `TorPaneHeader` level 1 in its two rows, the filter bar on
      `TorFilterBar`, the pill and defect chips lowercase (the two
      `capitalize` lines in `RunOverviewView.vue` and
      `ResultDefectsTab.vue`) (design 7).
- [ ] 3.2 The six INTERIM host rules (a to f, design 7), each beside the
      hand rule it copies, each comment naming zone P as its removal
      owner; the fold's `frees` measures the primitive's title row and
      the host's tail. Add the six to the anatomy's closeout list for
      zone P.
- [ ] 3.3 The pins on the old head's classes in the report's specs
      updated to the primitive's (the zone slice red before, green
      after; each pin's intent kept, named in the report).

## 4. The exemption lifted

- [ ] 4.1 `web/tests/designLaw/migratedViews.ts`: the report's entry
      leaves `ANATOMY_EXEMPT` and joins `MIGRATED_VIEWS` (`rows: []`)
      in the same change (design 8). ORACLE: red first for L27 (a
      scratch copy keeping `.rp-title` at md/600) and L36 (a planted
      `text-transform: capitalize` in a scratch copy of the view),
      each restored and the restore's checksum logged; the anatomy
      block green with the report listed.

## 5. The pixel gate

- [ ] 5.1 Shoot the AFTER on the same seed and cells as 1.1. ORACLE:
      G1 to G4 (design 6) on every cell: the head's height equal to
      the before to the pixel; outside the four masks the comparator
      passes at `maxDiffPixelRatio` 0.001 and the pane tabs strip's
      top is unmoved; the id one line, its text the display form. The
      real id's box width at each width is logged and design 5's band
      boundaries recomputed from it. The triptychs (before, after,
      diff) and the comparator's logs ride with the report.
- [ ] 5.2 The mutants of design 10, each run on a scratch copy and
      each RED where the table says (the id wrapped; the head 20 px
      taller; the strip 4 px lower under an equal head; the compact
      rules reduced to the ellipsis alone; the word
      restored; the prefix dropped; "closed" or the hidden tag dropped;
      the report in both lists; the report moved back to
      `ANATOMY_EXEMPT`, red only at the committed-tree re-check), each
      restored.
- [ ] 5.3 The band and the exception cells at 1440, 820 and 390, both
      themes: a finished run with a manual milestone name of about 100
      px at 1440 and 130 at 390, a finish by timeout, a finish by
      implicit-batch. ORACLE: the band run's head equal before and
      after (G2), its name ellipsized with the full name in the title;
      no exception cell taller after than before except E1's named
      second line (+20 px), each such cell named.

## 6. The lane's gates

- [ ] 6.1 The report's vitest slice (`testRunReport*.spec.ts` and the
      zone's other report specs), the journeys (`ds-report-*.e2e.ts`),
      `dev check` (the lane gate), `dev lint` once at the end; the
      visual baselines `report-*` changed with their diffs read, then
      refreshed. ORACLE: the logs under `$TMPDIR` with the prefix
      `fra-`.
- [ ] 6.2 Copy laws: no em dash in the touched UI copy; the vocabulary
      gate green (testrun, testcase); the status word lowercase.

## 7. Reviews and landing (the master)

- [ ] 7.1 Code review (sonnet, by mutation) and UI review (opus, the
      pairs both themes at 1440, 820 and 390, the parity pair from
      `just parity-capture` unchanged) on one commit; one fix round
      answers both.
- [ ] 7.2 Land by strict pathspec after `add-ui-page-anatomy` task 5;
      the committed tree re-checked; E1's outcome and the INTERIM
      rules' removal owner recorded in the ledger.
