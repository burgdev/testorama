# Tasks: fix-a11y-leftovers

The gates go through the devtool (`dev test <Focus> <pkg>` focused, `dev visual` for the
visual tier, `dev build`, `dev check` the lane gate, `dev lint` ONCE at the end; THE
BOX). Implementers never commit; the master lands by strict pathspec and re-checks the
committed tree. THE LANDING ORDER (design 5, D-Z): LAST, after
`unify-defects-runs-look`, `improve-dashboards-2` and
`fix-no-value-groups-floor-and-legend`; the lane rebases onto each landing before it
edits `dashboardCharts.ts` or `coarseFloor.vis.ts` (sections 3 and 4). Sections 1, 2, 5
and 6 may run at once.

## 1. A11L-N: the landmarks are named apart (N)

- [ ] 1.1 `web/src/components/defects/DefectHeader.vue`: the crumb row's `aria-label`
      reads "Defect location" (D-N); the comment above the row names the shell's
      "Breadcrumb" as the neighbour it is told apart from. Nothing else in the file
      moves.
- [ ] 1.2 The landmarks cell (P1) in `web/tests/visual/a11y.vis.ts`: the first open
      defect of `/api/v1/projects/demo/defects?limit=1&state=open`, its route at 1440 in
      the light theme; `nav.crumbs` and `nav.dhead-crumb` present with non-empty,
      distinct names; an axe scan of the WHOLE page under `landmark-unique` alone (not
      the gate's `scan`: the rule is moderate) reports zero violations; the known list
      gains no entry (the ratchet cell stays green). The file's doc comment gains the
      cell's line.
- [ ] 1.3 The mutants (A9), each red then restored: the crumb row's name back to
      "Breadcrumb" (the rule fires naming both navs); the attribute dropped (an empty
      name).

## 2. A11L-T: the toggles name the rows they show (T)

- [ ] 2.1 `web/src/components/runs/TestRunGroupedList.vue`: `rowDomId(key, id)` and
      `rowControls(node)` beside `leafOpen` (D-T); both tiers' `ghead-toggle` read
      `:aria-controls="rowControls(node)"`; the grid's `TorListRow` rows and the compact
      `RunListRow`s carry `:id="rowDomId(node.key, l.id)"`; the comment at the
      `aria-controls` note in the header doc tells the registry's form.
- [ ] 2.2 The pin P2 in `web/tests/testRunsGroupedLevels.spec.ts`: a new describe before
      the prefetch describe; the compact leg mounts with a `matchMedia` stub answering
      the compact query true.
- [ ] 2.3 The mutants (A9), each red then restored: `grows-${node.key}` back on both
      toggles (an unresolved id); an id listed whose row is not rendered; the attribute
      bound while the group is closed.

## 3. A11L-P: the percent tooltip speaks in shares (P)

- [ ] 3.1 `web/src/lib/dashboardCharts.ts`: `shareText(v)` above `plotTooltip` (D-P);
      `plotTooltip(unit, percent)` prints the share in place of the count line under
      `percent`; `renderPlot`'s tooltip line passes `percent` to `plotTooltip` and gives
      the default axis tooltip a `valueFormatter` under `percent` (none otherwise);
      `pieTooltip`'s share line calls `shareText` (behaviour unchanged).
- [ ] 3.2 The pin P3 in `web/tests/dashboardChartForms.spec.ts`, after the percent test:
      a leveled counts bar at 11 and 109 ("9.2%", "90.8%"); the verdict trend's
      `valueFormatter` ("16.7%", "50%"); the stacked bars form keeps its count line and
      carries no `valueFormatter`.
- [ ] 3.3 The mutants (A9), each red then restored: the `percent` argument dropped from
      the counts plot's tooltip ("9.167 test runs"); the trend's `valueFormatter`
      dropped.

## 4. A11L-F: the P16 cell measures where a tap lands (F; after the fix-forward lands)

- [ ] 4.1 `web/tests/visual/coarseFloor.vis.ts`, the P16 cell alone: `sweepOf(el)`
      (self-contained, through `evaluate`: the centre after `scrollIntoView`, four walks
      capped at 80 while `elementFromPoint` resolves inside, the walks returned); `floorOf`
      reads the swept `w`/`h`; `tapPoint` sits 1 px inside the swept edge (its
      "extends beyond the box" leg kept on the walks); the tree rows read the swept `h`;
      `hitOf` deleted; NVF's `hitBox` and `centreOf` untouched; the doc comment tells the
      measure (D-F).
- [ ] 4.2 The self-check in the same cell: the first Milestones control's parent clipped
      at runtime (`overflow: hidden` at the control's own height), the sweep read below
      44, the clip removed, the floor read again.
- [ ] 4.3 The first honest run, logged (D-F, the proposal's Deferred): every control the
      sweep finds below the floor is a finding with its numbers and its surface,
      returned to the master before any product edit; the cell is never loosened.
- [ ] 4.4 The mutant (A9), red then restored: `hitOf` restored in `floorOf`: the clip
      reads 44 and the self-check fails; the landed NVG cell stays green throughout.

## 5. A11L-D: the style guide line

- [ ] 5.1 `web/STYLEGUIDE.md`, "A11y floors": one bullet: landmarks of one role carry
      distinct names (the shell's trail, the defect detail's location); a flat list's
      group toggle carries `aria-controls` naming the rows it shows, absent while none
      render.

## 6. A11L-J: the nav journey reads the landed grammar (J; test mechanics only)

- [ ] 6.1 `web/tests/journey/nav.e2e.ts`, leg "nav badges G6" (lines 283 to 297): the
      name `/^Test runs (\d+): \1 new test runs?$/` (`navAriaLabel`: the shown form
      behind the label, then the words), the title `/^Test runs, \d+ new test runs?$/`
      (`navTitle`: the words only, the old name's regex), the chip beside the label
      scoped to the item with its text the shown count; after the visit the name and
      the title read "Test runs" and the chip is gone. The comment tells the landed
      grammar and its change (D-J).
- [ ] 6.2 The same file, leg "nav at 390px" (lines 355 to 374) and its title: the same
      name and title regexes on `a.bar-tab`; the mini DOT kept in `.bar-icon`
      (`[data-testid="nav-badge-dot"]` visible, no `nav-badge-chip` in the bar); the
      title reads "the mini DOT badge on its tab under the landed name and title".
- [ ] 6.3 The proof: `dev web journey` green for the nav journey on a fresh seed (the
      master's run on `cd52e10a`: 2 FAILED, 24 passed; after: 26 passed).
- [ ] 6.4 The mutants (A9), each red exactly its leg, then restored: `navAriaLabel`
      returning the words-only form (both legs' name red); `navTitle` returning the
      shown forms (both legs' title red); the `mini` prop dropped from `BottomBar.vue`'s
      `NavBadge` (leg (b): no dot, a chip in the bar).

## 7. Gates

- [ ] 7.1 `dev build`; `dev test` focused green (2.2, 3.2); `dev visual` green for the
      landmarks cell (1.2) and the coarse cells (4.1); `dev web journey` green for the
      nav journey (6.3); vue-tsc clean.
- [ ] 7.2 `openspec validate fix-a11y-leftovers --strict`;
      `bash scripts/check-vocabulary.sh`; `./devtool typos`.
- [ ] 7.3 `dev lint` ONCE, at the end (THE BOX).
