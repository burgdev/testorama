# Tasks: fix-a11y-leftovers

The gates go through the devtool (`dev test <Focus> <pkg>` focused, `dev visual` for the
visual tier, `dev build`, `dev check` the lane gate, `dev lint` ONCE at the end; THE
BOX). Implementers never commit; the master lands by strict pathspec and re-checks the
committed tree. THE LANDING ORDER (design 5, D-Z): LAST, after `unify-defects-runs-look` (landed
`7952ba49`) and `improve-dashboards-2` (`fix-no-value-groups-floor-and-legend` landed and is
archived: its hunks are the base); the tooltip pin `fix-horizontal-bars-tooltip` is folded in
as section 8 (the master's ruling; that change is dropped, its folder goes in the landing
commit); the lane rebases onto each landing before it edits
`dashboardCharts.ts` (section 3). Sections 1, 2, 3, 5, 6, 7 and 8 may run at once; section
4's cell lands only where it is green: the bundle's own tree, section 5 in; section 9 lands
with the spec (the master's).

## 1. A11L-N: the landmarks are named apart (N)

- [ ] 1.1 `web/src/components/defects/DefectHeader.vue`: the crumb row's `aria-label`
      reads "Defect location" (D-N); the comment above the row names the shell's
      "Breadcrumb" as the neighbour it is told apart from. Nothing else in the file
      moves.
- [ ] 1.2 The landmarks cell (P1) in `web/tests/visual/a11y.vis.ts`: the first open
      defect of `/api/v1/projects/demo/defects?limit=1&state=open`, its route at 1440 in
      the light theme; `nav.crumbs` and `nav.dhead-crumb` present with non-empty,
      distinct names; an axe scan of the WHOLE page under `landmark-unique` alone (not
      the gate's `scan`: it reads serious and critical over `#main`, and this rule is
      moderate) reports zero violations; the known list gains no entry (the ratchet cell
      stays green). The file's doc comment gains the cell's line.
- [ ] 1.3 The mutants (A9), each red then restored: the crumb row's name back to
      "Breadcrumb" (the rule fires naming both navs); the attribute dropped (an empty
      name).

## 2. A11L-T: the toggles name the rows they show (T)

- [ ] 2.1 `web/src/components/runs/TestRunGroupedList.vue`: `rowDomId(key, id)`
      (`grows-${encodeURIComponent(key)}-${id}`: the reserved key encodes to itself, any
      other key to one token) and `rowControls(node)` beside `leafOpen` (D-T); both
      tiers' `ghead-toggle` read `:aria-controls="rowControls(node)"`; the grid's
      `TorListRow` rows and the compact `RunListRow`s carry `:id="rowDomId(node.key,
      l.id)"`; the comment at the `aria-controls` note in the header doc tells the
      registry's form and the id-safe key.
- [ ] 2.2 The pin P2 in `web/tests/testRunsGroupedLevels.spec.ts`: a new describe before
      the prefetch describe; by `PLATFORM` with the `linux` head expanded, and by
      `PLATFORM` then `BRANCH` with a `release 1.0` leaf: `aria-controls` equals the
      rendered rows' ids and every whitespace token of it resolves through
      `document.getElementById` to a row carrying that run; closed heads, the not-yet-answered head, an answered-empty head and the open `linux` band head (by `PLATFORM` then `BRANCH`) carry none; the compact leg mounts with a `matchMedia` stub
      answering the compact query true.
- [ ] 2.3 The mutants (A9), each red then restored: `grows-${node.key}` back on both
      toggles (an unresolved id); the raw key back in `rowDomId` for the space-bearing
      leaf (two tokens, neither resolving); an id listed whose row is not rendered; the
      attribute bound while the group is closed, and as `""` while it is answered empty.

## 3. A11L-P: the percent tooltip speaks in shares (P); `grows-${node.key}` bound on band heads alone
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

## 4. A11L-F: the P16 cell measures where a tap lands (F; the cell lands after 5)

- [ ] 4.1 `web/tests/visual/coarseFloor.vis.ts`, the P16 cell alone: `sweepOf(el)`
      (self-contained, through `evaluate`: the centre after `scrollIntoView({ block:
      'center', inline: 'nearest' })`, four walks capped at 80 while `elementFromPoint`
      resolves inside, the walks returned); `floorOf` reads the swept `w`/`h`;
      `tapPoint` sits 1 px inside the swept edge (its "extends beyond the box" leg kept
      on the walks); the tree rows read the swept `h`; `hitOf` deleted; the NVG cell's
      `hitBox` and `centreOf` untouched; the doc comment tells the measure (D-F). The
      comment at the chips' edge tap reads, verbatim: "the chip's UPPER band: the sweep
      reads these chips short below (the compact Arrange cluster's band takes their
      lower one before item 5's room, a finding of the scratch probe, never a designed
      tap), so the edge tap is taken above, where the chip keeps its band".
- [ ] 4.2 The self-check in the same cell: the first Milestones control's parent clipped
      at runtime (`overflow: hidden` at the control's own height), `floorOf` reads it below
      44 (the cell's own measure: the P4 mutant reds only through it), a tap at the point
      1 px inside the would-be square's upper edge (the centre, 21 px up) leaves
      `aria-expanded` unchanged, the clip removed, the floor read again.
- [ ] 4.3 The cell's first run on the bundle's tree, logged (D-F, D-R; the scratch
      probe's numbers are the proposal's): every control the sweep still finds below the
      floor is a finding with its numbers and its surface, returned to the master before
      any further product edit; the cell is committed only where it is green, never
      loosened, never `fixme`.
- [ ] 4.4 The mutant (A9), red then restored: `hitOf` restored in `floorOf`: the clip
      reads 44 and the self-check fails; the landed NVG cell stays green throughout.

## 5. A11L-R: the compact report head gets its bands' room (R; before 4's cell lands)

- [ ] 5.1 `web/src/views/TestRunReportView.vue`, under `(pointer: coarse)`: the Arrange
      cluster (`.rp-arrange`) parts from the status row until its buttons' band starts
      at or below the chips' (the probe's numbers: 11 px more than today's 4 px gap);
      the title block (`.rp-titleblock`) hosts the milestone control's band in its top padding (the probe: 12 px) and its `max-height` grows by the same 12 (132px: border-box, the content keeps its room), the rule at the single class's weight so
      `.rp-scrolled .rp-titleblock`'s `padding-top: 0` still folds the block to zero.
      A comment names the measure (the sweep) and the
      probe's numbers. Nothing else in the file moves; a fine pointer is untouched.
- [ ] 5.2 The pin P6 in the P16 cell (the Report head rows): the five status chips and
      the milestone control swept at least 44 tall; the head's back and Overview verbs
      (`.tor-pane-header-verb`) join the table's Report head row and sweep 44 too (the
      room never moves a cut onto them).
- [ ] 5.3 The mutants (A9), each red then restored: `.rp-arrange`'s room removed (the
      chips read 33 and 42); the title block's top padding removed (the milestone
      control reads 34).

## 6. A11L-D: the style guide line

- [ ] 6.1 `web/STYLEGUIDE.md`, "A11y floors": one bullet: landmarks of one role carry
      distinct names (the shell's trail, the defect detail's location); a flat list's
      group toggle carries `aria-controls` naming the rows it shows, absent while none
      render, each row id's key part id-safe (the reserved key verbatim, any other key
      percent-encoded).

## 7. A11L-J: the nav journey reads the landed grammar (J; test mechanics only)

- [ ] 7.1 `web/tests/journey/nav.e2e.ts`, leg "nav badges G6": the name
      `/^Test runs (\d+): \1 new test runs?$/` (`navAriaLabel`: the shown form behind
      the label, then the words), the title `/^Test runs, \d+ new test runs?$/`
      (`navTitle`: the words only, the old name's regex), the chip beside the label
      scoped to the item with its text the shown count; after the visit the name and
      the title read "Test runs" and the chip is gone. The comment tells the landed
      grammar and its change (D-J).
- [ ] 7.2 The same file, leg "nav at 390px" and its title: the same name and title
      regexes on `a.bar-tab`; the mini DOT kept in `.bar-icon`
      (`[data-testid="nav-badge-dot"]` visible, no `nav-badge-chip` in the bar); the
      title reads "the mini DOT badge on its tab under the landed name and title".
- [ ] 7.3 The proof: `dev web journey` green for the nav journey on a fresh seed (the
      master's run on `cd52e10a`: 2 FAILED, 24 passed; after: 26 passed).
- [ ] 7.4 The mutants (A9), each red exactly its leg, then restored: `navAriaLabel`
      returning the words-only form (both legs' name red); `navTitle` returning the
      shown forms (both legs' title red); the `mini` prop dropped from `BottomBar.vue`'s
      `NavBadge` (leg (b): no dot, a chip in the bar).

## 8. A11L-H: the horizontal bars tooltip is pinned to the vertical's (H; `fix-horizontal-bars-tooltip` folded in and dropped; NO product code: `web/src/lib/dashboardCharts.ts` is read, never edited)

- [ ] 8.1 The unit pin (P7's unit leg) in `web/tests/dashboardChartForms.spec.ts`, a new
      `describe` after P3's pins, "the horizontal bars tooltip is the vertical bars'": for
      `countsBarOption` (a flat answer and `LEVELED`), `verdictTrendOption`,
      `qualityStackOption`, `groupedTrendOption` and `groupedQualityOption`, the option
      built with `form: 'horizontal-bars'` and the one built with the literal `form: 'bars'`
      (never the family's default: lines, area and steps legitimately differ, and percent
      will after section 3) carry tooltips equal in `trigger`, `renderMode`, `confine` and
      `axisPointer`. Every leg's message names the form pair (horizontal-bars against
      bars): the first mutant leaves `tooltip` undefined, and a bare field read would
      throw without it (the delta's fourth scenario).
- [ ] 8.2 The formatter leg: both counts bar tooltips called with one params list (a
      category heading, segments with markers, one zero segment) print the same string (a
      fresh closure per build: equal output, never identity); the pies' horizontal-bars
      branches (`verdictPieOption`, `groupedPieOption`) carry the trend's axis tooltip
      shape (axis-triggered, the shadow pointer).
- [ ] 8.3 The visual cell (P7's visual leg, `web/tests/visual/dashboardsTooltip.vis.ts`,
      new): the scratch board through the API (one `counts-bar`, `source: 'runs'`,
      `groupBy: 'verdict'`, `window: { limit: 20 }`, the server template's own; `display:
      { form: 'horizontal-bars' }`), deleted by name first, in `finally` and in an
      `afterEach` (a timed-out test abandons its body: C2's `bc6bf6db` records seven
      boards a mutant run leaked into the shared journey DB); both themes through
      `prepareView`; the three guards: the card scrolled into the viewport, the canvas
      box whole inside it, `elementFromPoint` at the hover point resolving to the canvas;
      the mouse walked onto the row (a sweep of a few heights finds it) and a Node-side
      wait of at least half a second after the last move; the canvas ImageData at rest
      against the hover by an EXACT compare, any channel (the canvas is transparent at
      rest, so the band and the panel both count, and the light overlay `#fbfefe` sits 5
      to 6 a channel from the card's surface: a tolerant diff drops the very pixels the
      colour condition names), at least 1500 changed pixels with the overlay token's
      colour among them. The file's header names the false finding and its mechanism
      (design 1).
- [ ] 8.4 The proof, once, logged (A9): the cell green on the tree as it stands (the
      behaviour is landed), red under 8.5's first mutant with the three guards still green.
- [ ] 8.5 The mutants (A9), each red then restored: `renderPlot`'s tooltip line as
      `horizontal ? undefined : ...` (every field leg names the pair; the cell reds: no overlay-coloured pixel (the emphasis alone may change a few), the guards green); `plotTooltip` under a horizontal flag that drops
      the marker (the output leg, and the landed M1 pin with it: it asserts the horizontal
      counts bar's formatter with its marker, expected).

## 9. A11L-H's skill line: the lesson (lands with the spec, by NVF-S's precedent)

- [ ] 9.1 `.agents/skills/lane-ui-reviewer/SKILL.md`, "The method", one bullet after the
      hit-area bullet (NVF-S's line, landed with its spec at `b99f9a1a`), in the section's
      form: "Measure a hover where it lands: scroll the target into the viewport before
      its box is read, and let `elementFromPoint` prove the point is the target's before
      anything is measured (a box read off-screen hands the mouse to nothing, and a
      tooltip that never shows reads as a missing tooltip). Evidence: 2026-12-07, O-N1 on
      the fix-no-value-groups tree, a board's fifth card below a 900 px viewport." The
      lane does not edit the skill: the master lands the line with the spec, on the
      owner's yes recorded in the ledger before the landing (skills are the owner's).

## 10. Gates

- [ ] 10.1 `dev build`; `dev test` focused green (2.2, 3.2, 8.1, 8.2); `dev visual` green
      for the landmarks cell (1.2), the coarse cell (4.1, with 5 in: P4 and P6) and the
      hover cell (8.3); `dev web journey` green for the nav journey (7.3); vue-tsc clean.
- [ ] 10.2 `openspec validate fix-a11y-leftovers --strict`;
      `bash scripts/check-vocabulary.sh`; `./devtool typos`.
- [ ] 10.3 `dev lint` ONCE, at the end (THE BOX).
