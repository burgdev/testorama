## 1. The primitive's keyboard contract (`web/src/components/ui/TorPopover.vue`)

- [x] 1.1 K3 and K4 on the panel element (design 1): Tab from the last
      tabbable control, or from a panel holding none, closes the popover
      and lands on the first tabbable after the trigger (inside the
      trigger's layer, skipping inert and hidden elements; none: the
      trigger); Shift+Tab from the first control, or from the panel,
      closes and returns to the trigger.
- [x] 1.2 K5 on the trigger element: while a pinned `dialog` or `menu`
      popover is open and the trigger holds focus, Tab enters the panel;
      a `listbox` is exempt. The listener is attached to the trigger
      element while open, never through the trigger slot props (the
      merged-listener probe stays silent for a host's own `@keydown`).
- [x] 1.3 K6: a focus move from the panel or the trigger to an element
      that is not the trigger, not inside the panel and not inside a
      descendant layer's container closes the popover; focus to nothing
      does not. Read the move's target, never a timer. `RunSwitcher.vue`'s
      own `@focusout` relay (the one the engine did not own) retires.
- [x] 1.4 K7 holds by construction (the panel carries no `aria-modal`);
      add the assertion, and write K1 to K7 into the file's header
      comment.
- [x] 1.5 No `window` or `document` keydown listener (L15). The exit
      fade, the sibling rule, the route close, the viewport rule and the
      preview focus law are unchanged.

## 2. Law L38 and the six migrations

- [x] 2.1 The law (design 2): `scan.ts` gains L38 (a `<NPopover` or
      `<n-popover` tag in a `.vue` file under `web/src` outside
      `components/ui/`, one per tag); `laws.ts` adds it to `LawId` and `LAW_IDS` with its comment;
      `designSystemLaw.spec.ts`'s registry expects L1 to L25, L37, L38;
      the fixture pair (a raw popover under `components/dashboards/`
      flagged, one under `components/ui/` clean) joins
      `designSystemLaw.fixtures.spec.ts`.
- [x] 2.2 `DashboardTabs.vue`: the board's More moves onto `TorPopover`
      (`kind="dialog"`, label "More dashboards", `moreShow` kept); the
      trigger's visible "More N" and the testids are unchanged.
- [x] 2.3 `DashboardFilterBar.vue`: a variable's values (`dialog`,
      "Values for <variable>", the values load on open through
      `update:open` or a watch), the ad hoc filter ("Add a filter") and
      the time range ("Time range") move onto `TorPopover`.
- [x] 2.4 `WidgetPalette.vue`: the palette moves onto `TorPopover`
      (`dialog`, "Add a widget"; its list stays the inner listbox).
- [x] 2.5 `DashboardNewPopover.vue`: the form moves onto `TorPopover`
      (`trigger="manual"`, its own `@click="open"` stays); an option
      chosen in the nested `NSelect` leaves the popover open and applies
      (design 2's nested portals).
- [x] 2.6 The host audit (design 10): walk every `TorPopover` host (23
      files outside the styleguide's sections) for a focus move out of a
      panel that K6 would close against the host's intent; each case is
      fixed in the zone or named in the report. DONE in the fix round:
      the walk is report.md §5.5 — 28 host files today (the count's
      drift named), 4 styleguide sections beside them; zero cases
      against host intent; the two non-hosts named.
- [x] 2.7 The corpus reads zero for L38, with empty known lists and no
      waiver.

## 3. The report tree's selection clears with its detail (design 3)

- [x] 3.1 `ResultsTreeSidebar.vue`: the `selectedResultId` prop and its
      projection (a loaded leaf is selected through `select` without
      its emits; an empty, unresolved or unloaded id empties
      `selectedResultId`, `selectedPath` and `selectedAncestors`
      together; the plain `load()` clears and each level landing
      re-projects; unbound, the
      compare view keeps its click-only selection).
- [x] 3.2 `TestRunReportView.vue`: passes its selected result id to the
      sidebar (every writer of `selected` reaches the tree by
      construction).
- [x] 3.3 P11 beside `treeRoving.spec.ts`'s selection cases: after
      Close selection, the Overview verb, a hash with no result id and
      a prev/next away, no stale row is `aria-selected="true"` or wears
      the selected fill, no group row `.has-selected`; Forward and a
      prev/next onto a loaded leaf select that row; a later click
      selects.

## 4. The three critical axe failures (design 4)

- [x] 4.1 `MilestoneRowMenu.vue`: the trigger is named "Actions for
      <milestone name>" (P13).
- [x] 4.2 `ExportImportCard.vue`: the file input is named "Import
      <planeLabel> settings file" and carries `tabindex="-1"`; the
      Import… button stays the one path (P12).
- [x] 4.3 `DashboardGridEditor.vue`: the items are `role="group"` with
      `aria-roledescription="widget"`, the name holding the title and
      the geometry, `aria-current="true"` on the selected item alone; no
      `gridcell`, no `aria-selected` (P10). The existing builder specs
      that assert the old role move to the new contract and are named.

## 5. The coarse floor (design 5, with R6 to R8)

- [x] 5.1 `MilestonesView.vue`: Re-derive, Show archived and New
      milestone reach 44 tall on a coarse pointer.
- [x] 5.2 The report head (`TestRunReportView.vue`,
      `MilestoneCombobox.vue`): Zen and Report menu reach 44×44 (they
      are icon-only); the milestone trigger 44 tall.
- [x] 5.3 `RunSwitcher.vue`: its trigger reaches 44 tall.
- [x] 5.4 The status count chips: `TestRunReportView.vue`'s and
      `CasesView.vue`'s `.rp-sbtn` reach 44 tall (a clipping scroller
      grows under its own coarse rule).
- [x] 5.5 `TreeNodeRow.vue`: the row box itself is 44 tall on a coarse
      pointer, under the tree's own rule; fine pointers keep 30.
- [x] 5.6 The board's More and Filter triggers reach 44 tall
      (`DashboardTabs.vue`, `DashboardFilterBar.vue`).
- [x] 5.7 `App.vue`: the crumb's root link reaches 44×44 at the compact
      tier (icon-only there).
- [x] 5.8 `TracebackView.vue` (syntax, download, fullscreen, Wrap) and
      `ResultErrorBlock.vue` (the error-block title's copy, download,
      fullscreen): each reaches 44×44 and Wrap 44 tall, the extension
      drawn by the vendored button element itself (R7); the visual size
      is unchanged.

## 6. The nav badge's contrast (design 6, R9)

- [x] 6.1 `NavBadge.vue`: each lane chip paints an opaque ground (the
      canvas token) under its tinted lane pair; the status text tokens
      are not stepped; the comment names the measured pairs.
- [x] 6.2 `statusContrast.spec.ts`: the two light pins (4.47 and 4.33,
      retired) become the 4.5 floor; the gate reads `NavBadge.vue`'s
      chip rule for the opaque canvas ground, then measures both lanes'
      text over the tint-on-canvas pair, both themes (P14).
- [x] 6.3 Each Defects baseline that shows the chip on the active band
      (light and dark) is re-taken once and read by eye: the chip's
      ground is its only difference. Any other difference, on this or any touched surface,
      is a defect to fix, never a baseline to refresh. DONE in the fix
      round: re-taken ONCE by the recipe on the private port 8894,
      every other changed image restored; read by eye — the chip's
      ground (+ the divider's device-pixel width, F2) the only
      difference; readings in report.md §6.

## 7. The pins and the mutation proof (design 8)

- [x] 7.1 `tests/ui/TorPopover.spec.ts`: P1 to P5, each with its
      fixture (a trigger with its own `@keydown` for P5).
- [x] 7.2 P6: no popover panel carries `aria-modal`; TorDialog,
      TorFullscreen and TorSheet carry it.
- [x] 7.3 P7 with 2.1: the corpus reads zero and the registry names the
      range.
- [x] 7.4 The sites' focused specs: P8 and P9 (`dashboardTabs.spec.ts`,
      `dashboardFilterBar.spec.ts`), P10 (`dashboardKeyboardUndo.spec.ts`
      or beside it), P11 (3.3), P12 (`settingsImport.spec.ts`), P13
      (`milestones.spec.ts`).
- [x] 7.5 P15: the axe cells in `tests/visual/a11y.vis.ts` (Milestones
      light and dark, Settings General in the project and the global
      scope, the builder in edit mode, the side nav on Defects at 1440
      light, scoped to the side-nav element, never `#main`);
      `a11y-known.json` gains no entry.
- [x] 7.6 P16: one coarse-floor cell at 390 with touch and
      `pointer: coarse`: every control of design 5's table measures at
      least 44 tall (44 wide where icon-only) by `hit.mjs`'s rule (the
      probe lives at `$HOME/.tmp-ci/fur/hit.mjs`, outside the tree: the
      cell ports it), and a real tap on one extended area per surface
      activates it.
- [x] 7.7 Mutation proof in the report: each of design 8's mutants, run
      once on its focused file, reds its pin.
- [x] 7.8 `dev check`, then the lane's single `dev lint` at the end; (LANDED 2b5bb950, the committed-tree check: vue-tsc on both projects, 466 unit tests across the change's nineteen files and the law specs, the token lint, 14 visual cells on 2e98a427; the lane's `dev lint` 0; `dev check`'s whole-suite half in the quiet window.)
      the visual tier's cells run in the quiet window (A9).

## 8. Docs

- [x] 8.1 `web/styleguide/TorPopover.md`: a "The keyboard contract"
      section (K1 to K7, by name) above "Do / don't"; `laws.ts`'s
      comment carries L38.
- [x] 8.2 The master's fold (A8) in `web/STYLEGUIDE.md`, after the
      laws paragraph's last words "the global halo is a filled verb's
      ring).", appended verbatim: " L38 (fix-a11y-floors-and-popovers)
      sits in the same loop: a `<NPopover` tag in a `.vue` file outside
      `components/ui/` is a violation, one per tag (one popover engine,
      so `ui/TorPopover`'s keyboard contract reaches every popover); its
      known lists are empty, with no waiver."
- [x] 8.3 The master's fold (A8) in `web/STYLEGUIDE.md`, two lines: in
      "A11y floors", after "Test runs' refresh
      (unify-defects-runs-anatomy's fix round).", inserted verbatim: "
      Since fix-a11y-floors-and-popovers that is every icon-only square
      trigger's rule (no visible text: its hit area stands 44 wide as
      well as 44 tall); a text control keeps its own width." And in the
      layer stack paragraph, after "Back asks a dirty layer first,
      exactly like Forward.", appended verbatim: " Tab treats a pinned
      popover as the trigger's next sibling
      (fix-a11y-floors-and-popovers): Tab from the trigger enters the
      panel, Tab past the panel's last control continues after the
      trigger, Shift+Tab from its first control returns to the trigger,
      and focus leaving the popover closes it."
- [x] 8.4 The master's fold (A8) in `DESIGN.md`, the Components
      section's parenthetical after `designSystemLaw.spec.ts`: "(L1–L25,
      and L37, the filled primary's ring)" becomes "(L1–L25, L37, the
      filled primary's ring, and L38, the one popover engine)". The
      anchor wraps across `DESIGN.md`'s two lines: join it in the fold.

## 9. Landing (the master)

- [x] 9.1 The code review (sonnet) and the UI review (opus, with a (DONE: the fallback rounds on flash, the sonnet code review R2 and the opus UI review R2, one fix round for both, round 3 a fallback spot check: APPROVED-WITH-FOLDS; sonnet re-confirms round 3 at the 20:10 reset.)
      sonnet re-check) in parallel on one commit (A10); one fix round
      answers both.
- [x] 9.2 THE MASTER'S RULING (the ledger, 2026-12-07): the wave lands (HELD: C4, then C3 landed; C1 and C2 rebase.)
      C4, then C3, then C1, then C2. C3 owns its borrowed blocks (the
      five `components/dashboards/**` files, `views/CasesView.vue`'s
      `.rp-sbtn` rule) until it lands; C1 and C2 rebase onto its landing.
- [x] 9.3 The UI oracle's evidence (design 9): the four sites axe-clean (IN the report: the lane's shots and the reviewers' own builds.)
      at 1440, 820 and 390 in both themes; the keyboard flows of F2 and
      F8 before and after; the N1 flow; `hit.mjs` before and after at
      390 with touch; the badge on Defects; the six migrated popovers
      beside their before shots.
- [x] 9.4 The folds (8.2 to 8.4), named in the commit; the strict (DONE: the folds 8.2 to 8.4 and R3-F1 named in the landing commit; the strict pathspec of fifty paths from 4cab1ee8; the committed-tree re-check green.)
      pathspec landing; the committed-tree re-check.
