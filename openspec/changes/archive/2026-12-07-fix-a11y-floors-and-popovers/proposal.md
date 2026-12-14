# Fix the a11y floors and the popover keyboard contract

> **FALLBACK draft** (the GLM fallback, 2026-12-07): the opus drafter's
> text, resumed in its clone after the five-hour limit and checked line
> by line against the tree. Opus re-confirms it at 10:00. What the
> fallback changed is listed at the end.

## Why

THE OWNER'S WORDS (2026-12-06, verbatim): "Do a full ui review afterwards.
I still see many issues."

The full UI review of 2026-12-07 (`_work/briefs/full-ui-review-2026-12-07.md`,
its Method and the first wave's C3 paragraph) found the keyboard and touch
floors broken app-wide:

- **POP-1**: the board's More popover ignores Escape (it stays open), its
  content is not in the Tab order (two Tabs from the trigger land on
  Filter), and opening a widget's ⋯ menu leaves it open, so two popovers
  stand at once (`flows/F2-more-after-esc.png`,
  `flows/F8-widget-menu-kbd.png`).
  Root cause, read on the tree: that More is a raw Naive `NPopover`
  (`DashboardTabs.vue`), outside the layer stack, so no Escape rule
  reaches it; five more raw `NPopover`s live in
  `components/dashboards/**`, and no law forbids them. `ui/TorPopover`
  itself has no Tab contract: its panel renders in its own body-level
  layer container (kept, M3a amended), so Tab never enters it from the
  trigger, Tab past its last control leaves for the end of the document,
  and focus moving away by keyboard leaves it open. Every popover in the
  app shares that gap.
- **RPT-1**: after "Close selection" the report tree row keeps
  `aria-selected="true"` and its selected fill (`flows/N1-after-close.png`).
  `TestRunReportView.vue`'s `clearSelection` clears the detail and the
  hash; the tree's selection state is `ResultsTreeSidebar.vue`'s own
  (written by its `select`, reset by its plain `load()`), and no close
  path tells it.
- **A11Y-1**, three critical axe failures: the Milestones row menu's trigger has
  no name (`#tor-pop-v-2-t`, `#tor-pop-v-4-t`: button-name, 6 of 6
  cells); Settings › General's import file input has no label
  (`input[type="file"]`: label, 12 cells: the project scope's six and the
  global scope's six); the builder's items are `gridcell` with no grid
  (aria-required-parent, `grid-item-*`: 4 cells, at 820 and 1440, the
  tiers where edit mode renders).
- **A11Y-2**: touch targets under the 44 px coarse floor outside Defects
  (Milestones' header actions, the report head, the report tree rows, the
  run switcher, the status count chips in the report and in Cases, the
  board's More and Filter, the shell crumb's root).
- **SHELL-2**: the nav badge chip (`.defect-open`, `.defect-suggested`)
  measures 4.45:1 and 4.32:1 on the active rail band at 1440 light by the
  contrast gate's own math (its pin reads 4.47 and 4.33, its comment
  4.34). The gate (`web/tests/statusContrast.spec.ts`) pins those two
  values under "the master flag"; this change is that ruling.
- **DEF-5, the traceback viewer's half**: its copy, download, fullscreen
  and syntax buttons are 24×24 and Wrap is 24 high on a coarse pointer.

## What Changes

1. **`ui/TorPopover` gains the Tab contract** (design 1): Tab treats a
   pinned popover as the trigger's next sibling. Tab from the trigger
   enters the panel; Tab past the panel's last control closes it and
   continues after the trigger; Shift+Tab from its first control closes
   it and returns to the trigger; focus leaving closes it. Escape (held
   today) is pinned again, and a popover never carries `aria-modal` (the
   modal engines do).
2. **A new design-system law, L38: one popover engine.** No `<NPopover`
   in a `.vue` file outside `components/ui/`. The six raw dashboards sites
   move onto `TorPopover` (the engine only; their content unchanged), so
   the law lands with an empty known list and no waiver.
3. **The report tree's selection clears with its detail, and follows
   it.** Every close path of the report (Close selection, Back, the
   sheet's Back, the Overview verb, a hash with no result id, a run
   change) clears the tree's selection state with the detail, and a
   selection arrived at from outside the tree (Forward, prev/next, a
   search hit, a defect's test row) selects its row when the tree holds
   it.
4. **The three critical axe failures are fixed at their sites**: a name on the
   Milestones row menu's trigger, a name and one Tab stop for the import
   file input, a true role for the builder's items.
5. **The 44 px coarse floor** at every A11Y-2 site and on the traceback
   viewer's own controls (through its wrapper of the parity components);
   an icon-only square trigger stands 44 wide as well (design R8). Visual
   geometry on fine pointers is unchanged.
6. **The nav badge chip's pair reaches 4.5:1 on every nav surface** in
   both themes, in its own lane's colours, without stepping the shared
   status text tokens (design R9). Its one visual delta is the chip on
   the active band (and the row's hover); each Defects baseline that
   shows it (light and dark) is re-taken once.
7. **Standing gates**: axe cells for Milestones, Settings General (the
   project and the global scope), the builder and the badge; one
   coarse-floor cell at 390 with touch.
8. **Docs**: `web/styleguide/TorPopover.md` (the keyboard contract), and
   the master's verbatim folds in `web/STYLEGUIDE.md` and `DESIGN.md`.

No breaking change. No API, schema or migration change.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

Each gains ADDED requirements; one existing requirement is MODIFIED
(the L37 law's registry clause, which names `LAW_IDS`); none is removed.

- `design-system`: the popover keyboard contract; law L38; the coarse
  floor at the named sites.
- `web-ui-reports`: the tree's selection clears with the detail; the
  traceback viewer's controls meet the floor.
- `web-ui-dashboards`: the board's popovers ride the one engine; the
  builder's items are named widget groups.
- `web-ui-settings`: the import file input is named and is not a Tab stop.
- `web-ui-shell`: the nav badge's lanes clear AA on every nav surface;
  the Milestones row menu's name; the coarse floor at the shell's sites;
  the standing axe cells.

## Impact

- Code (web only): `components/ui/TorPopover.vue`; the law in
  `tests/designLaw/{scan,laws}.ts`, `tests/designSystemLaw.spec.ts` and
  its fixtures spec;
  `components/dashboards/{DashboardTabs,DashboardFilterBar,WidgetPalette,DashboardNewPopover,DashboardGridEditor}.vue`
  (block borrows, design 7); `views/TestRunReportView.vue` and
  `components/report/{ResultsTreeSidebar,TreeNodeRow,RunSwitcher,TracebackView,ResultErrorBlock}.vue`;
  `views/MilestonesView.vue`, `components/milestones/{MilestoneRowMenu,MilestoneCombobox}.vue`;
  `components/settings/ExportImportCard.vue`;
  `components/nav/NavBadge.vue`; `App.vue` (the crumb's root link);
  `views/CasesView.vue` (its status chips' coarse rule; a block borrow).
- Tests: `tests/ui/TorPopover.spec.ts`, focused specs beside the sites'
  own (`treeRoving`, `dashboardTabs`, `dashboardKeyboardUndo`,
  `milestones`, `settingsImport`, `statusContrast`), the visual tier's
  `a11y.vis.ts` cells and one new coarse-floor cell.
- Docs: `web/styleguide/TorPopover.md`; `web/STYLEGUIDE.md` and
  `DESIGN.md` by the master's folds (tasks 8.2 to 8.4).
- Tiers: spec opus; code sonnet; UI opus with a sonnet re-check.

## Found outside the zone (the master's to rule)

- `openspec/specs/web-ui-shell/spec.md`, "Modal containment", still says
  a popover opened inside a modal layer "SHALL render inside that
  layer's container". The primitive and its chapter carry the amended
  M3a (its OWN container). A stale spec line for the daily micro (A13).
- The same `ExportImportCard` mounts on Preferences › Connection &
  data. The fix covers it by construction; it was not among the review's
  cells.

## What the fallback changed in the opus draft

For opus's re-confirmation; everything else stands as drafted.

1. Design 3: the tree's selection state is `ResultsTreeSidebar.vue`'s
   (`select`, `selectedTreeKey`, `rovingKey`); the opus text placed the
   three refs in `TestRunReportView.vue`.
2. K6 reads the trigger as well as the panel: a listbox keeps focus on
   its trigger, and Tab away from there must close it too.
3. Two rulings stated as rulings: R8 (an icon-only square trigger stands
   44 wide; the opus pins already required it) and R9 (the badge chip
   paints its own ground; the opus text asked for status tokens only,
   which cannot clear the light band).
4. The variable-values popover is a dialog (a checklist with hints), not
   "listbox or dialog by content".
5. Counts: 23 `TorPopover` host files outside the styleguide's sections
   (the opus text said 35); the axe cells name the project and the global
   scope; the builder's cells are four (it does not render at 390).
