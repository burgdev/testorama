# Design: fix-a11y-floors-and-popovers

> **FALLBACK draft** (the GLM fallback, 2026-12-07): the opus drafter's
> design, resumed and checked by symbol against the tree; opus
> re-confirms it at 10:00. Kept: R1 to R7, K1 to K7, law L38, the six
> sites, P1 to P16. Changed by the fallback: design 3 (the state's owner
> is `ResultsTreeSidebar.vue`), K6 (it reads the trigger too), R8 and R9
> (stated as rulings), the variable popover's kind, the host count.

## 0. The words, the findings, the rulings

THE OWNER'S WORDS (2026-12-06, verbatim): "Do a full ui review afterwards.
I still see many issues."

The findings are the review's (`_work/briefs/full-ui-review-2026-12-07.md`):
RPT-1, POP-1, A11Y-1, A11Y-2, SHELL-2 and the traceback viewer's half of
DEF-5. Their evidence (shots, axe runs, `hit.mjs`, the review's probe at
`$HOME/.tmp-ci/fur/hit.mjs`, outside the tree) is the review's Method;
the proposal's "Why" carries the root causes read on the tree.

The rulings this change carries as law:

- **R1, a popover sits right after its trigger in the Tab order.** Its
  panel renders in its own body-level layer container (M3a amended,
  kept); for Tab and Shift+Tab the primitive makes it behave as if it
  were the trigger's next sibling (design 1).
- **R2, focus leaving a popover closes it.** One open popover at a time
  holds for the keyboard too, not only for pointers (the outside
  pointerdown rule) and siblings (the replace rule).
- **R3, `aria-modal` only where modal.** A popover is non-modal: its
  panel never carries `aria-modal`. Every modal layer's dialog element
  carries `aria-modal="true"` (TorDialog and TorFullscreen on their own
  element; TorSheet on NDrawer's body, which Naive 2.45 sets); the pin
  holds all three.
- **R4, one popover engine (law L38).** No `<NPopover` in a `.vue` file
  outside `components/ui/`. The six raw sites move onto `TorPopover`, so
  the law lands with an empty known list and no waiver (AGENTS.md rule 9).
- **R5, the builder's items are named widget groups.** A `gridcell`
  without a `grid` and a `row` is a false structure; the items become
  `role="group"` with `aria-roledescription="widget"`, their name kept
  (the title, then the geometry), their selection carried by
  `aria-current="true"` (valid on a group; `aria-selected` is not).
- **R6, the report tree rows meet the 44 px coarse floor.** A deliberate
  delta from the vendored report's mobile row (about 30 px), recorded
  here per AGENTS.md rule 6: the touch floor is a law (STYLEGUIDE "A11y
  floors"; `base.css`: a row IS the target), parity is the default.
  Fine pointers keep today's density.
- **R7, the vendored buttons' hit area belongs to the button.** The
  traceback viewer's parity `IconButton`s keep their 24 px visual; the
  coarse extension is drawn by the button element itself, because a
  pseudo-element on the island's host wrapper would take the tap away
  from the button.
- **R8, an icon-only square trigger stands 44 wide on a coarse pointer.**
  STYLEGUIDE's A11y floors name four controls that widen (the toolbar's
  ⋯, the sheet's close, the grouping add trigger, Test runs' refresh).
  This change makes that the rule for every trigger with no visible text
  (the report head's Zen and Report menu, the crumb's root at the compact
  tier, the traceback viewer's four). A text control keeps its own width.
- **R9, the nav badge chip paints its own ground.** The status text
  tokens are Allure's dialect, never stepped for chrome; SHELL-2's gap,
  the mechanism and the measured pairs are design 6's.

## 1. The popover keyboard contract (`ui/TorPopover`)

The contract, for every popover in the app (behaviour; K1 and K2 hold
today and are pinned again through the migrated sites):

- **K1 Escape** closes the topmost layer and returns focus to the trigger,
  through the layer stack's one capture-phase listener (`layers.ts`
  `onEsc`). No local Escape handler (L15).
- **K2 Opening pinned** (click, Enter, Space, the slot's `pin`) moves focus
  into the panel.
- **K3 Tab out of the end.** Tab from the panel's last tabbable element
  (or from the panel itself when it holds none) closes the popover and
  moves focus to the first tabbable element after the trigger in
  document order: outside the trigger's own subtree, skipping inert and
  hidden elements, searched inside the trigger's own layer (or the app
  outside every layer). None found: focus returns to the trigger.
- **K4 Shift+Tab out of the start.** Shift+Tab from the panel's first
  tabbable element (or from the panel itself) closes the popover and
  returns focus to the trigger.
- **K5 Tab from the trigger.** While a popover of kind `dialog` or `menu`
  is pinned open and its trigger holds focus (a host that opened it by
  v-model, a refocused trigger), Tab moves focus to the panel's first
  tabbable element (the panel when none). Kind `listbox` is exempt: a
  picker's field keeps focus while its list is open, and Tab there is
  the field's. Shift+Tab from the trigger is never intercepted.
- **K6 Focus leaving.** When focus moves, from the panel or from the
  trigger, to a concrete element that is neither the trigger, nor inside
  the panel, nor inside a descendant layer's container (`layerOf`'s
  parent walk, the same walk `onDocPointerdown` uses), the popover
  closes and focus stays where it went. The trigger is read too because
  a listbox keeps focus on it: Tab away from there closes the list. Focus
  moving to nothing (a removed node, the window losing focus) does not
  close it.
- **K7 aria-modal** per R3.

Menus with a roving tabindex compose: the panel holds one tabbable item,
so Tab from it is K3 (the ARIA menu pattern: Tab leaves the menu). Nested
popovers compose: K3 in a child lands on the element after the child's
trigger, inside the parent's panel.

Constraints on the mechanism (the rest is the implementer's, A4):

- No `window` or `document` keydown listener (L15): the panel's handler
  rides the panel element; the trigger's rides the trigger element,
  attached while open, never through the trigger slot props. A host may
  bind its own `@keydown` on the trigger (`MilestoneRowMenu.vue` does,
  for ArrowUp and ArrowDown), and a slot-prop handler would merge with
  it and fire the merged-listener warning (`probeTrigger`).
- The focus-leave rule reads the move's target, never a timer.
- The hover-preview focus law stands: a preview takes and gives no
  focus, so K3 to K6 apply to a pinned popover only.
- The exit fade, the sibling rule, the route close and the viewport rule
  are unchanged.

## 2. Law L38 and the six migrations

**The law.** `scan.ts` gains `L38`: a `<NPopover` (or `<n-popover`) tag
in a `.vue` file under `web/src` outside `web/src/components/ui/` is a
violation, one per tag, named by file and line. It joins `LAW_IDS` (L1 to L25, L37, L38) in
the ratchet loop with empty known lists and no waiver; the registry test
in `designSystemLaw.spec.ts` names the new range.

**The sites** (all in `components/dashboards/**`, design 7's block
borrows), each moved onto `TorPopover` with its content, testids and
styles unchanged except where the panel's own surface now comes from
`.tor-pop`:

| Site | Symbol | Kind | Label |
|---|---|---|---|
| The board's More | `DashboardTabs.vue`, `moreShow` | dialog | "More dashboards" |
| A variable's values | `DashboardFilterBar.vue`, `openVar` | dialog (a checklist with hints) | "Values for <variable>" |
| The ad hoc filter | `DashboardFilterBar.vue`, `adhocOpen` | dialog | "Add a filter" |
| The time range | `DashboardFilterBar.vue`, `timeOpen` | dialog | "Time range" |
| The widget palette | `WidgetPalette.vue`, `open` | dialog (its list is the inner listbox) | "Add a widget" |
| New dashboard | `DashboardNewPopover.vue`, `show` | dialog | "New dashboard" |

Behaviour held through the move: the variable popover still loads its
values when it opens (through `update:open` or a watch of the open
state); the More trigger keeps its visible "More N" and its testids; the
compact tier's More sheet is not a popover and does not change.

**The nested Naive portals.** `DashboardNewPopover.vue` holds an
`NSelect` whose menu Naive teleports to the body. Inside a `TorPopover`
a pointerdown on that menu reads as outside (`onDocPointerdown`) and
would close the form mid-choice. The acceptance: choosing an option in a
nested Naive select leaves the popover open (P9); the mechanism
(rendering the menu inside the panel, or the outside rule learning the
nested portal) is the implementer's, inside the zone.

**What stays out (a non-goal, with the why).** `NDropdown` (five files)
is not in L38: Naive's dropdown carries its own menu keyboard (arrows,
Enter, Escape) and closes on outside clicks; with K6 a keyboard-opened
dropdown takes focus away from any open popover, which then closes. Its
place in the layer stack is a later-wave candidate.

## 3. The report tree's selection clears with its detail (RPT-1)

`ResultsTreeSidebar.vue` owns the tree's selection: its `select(node)`
writes `selectedResultId`, `selectedPath` and `selectedAncestors`;
`selectedTreeKey` derives from them and feeds the rows' `isSelected`
(their `aria-selected` and `.tor-row-on`) and the groups' `.has-selected`.
`TestRunReportView.vue`'s `clearSelection` clears the detail (`selected`)
and the hash; the run-change watcher and `resolveRid`'s missing branch
clear it by their own hand; the sidebar's plain `load()` resets the three
refs itself and exposes no selection verb (`defineExpose`: `refresh` and
the grouping seam), so no close path reaches the tree.

The behaviour: every path that leaves the report with no selected result
clears the tree's selection state with it: "Close selection" and every
path that funnels into `clearSelection` (the sheet's Back, Esc and
backdrop through `onSheetClose`, the Overview verb, the honest Back's
first level), and a route hash that resolves no result
(`onHashChange` with an empty result id: Back from a selection, a
hand-made link). After it no tree row carries `aria-selected="true"` or
the selected fill, no group row carries `.has-selected`, and the roving
tab stop falls back by its own rule (the last-focused row, else the
first root). Selecting again works as before.

The seam is one prop: the view passes its selected result id
(`selectedResultId`; unbound in the compare view, which keeps its
click-only selection). The sidebar projects it: an id naming a leaf in a
LOADED level is selected through `select` without its emits (the view
already holds it; a second write would push a duplicate history entry);
an empty id, an unresolved one, or one no loaded leaf carries clears the
three refs; its plain `load()` clears through the same seam, and every
level landing re-projects. Back, Forward, prev/next, a search hit, a
defect's test row, a run change and a missing id reach it by construction.

## 4. The three critical axe failures (A11Y-1)

- **Milestones**: `MilestoneRowMenu.vue`'s trigger (the ⋯ icon button)
  gets the name "Actions for <milestone name>", the dashboards' own
  pattern ("Actions for <board>"). Both row-menu instances the review
  saw (`#tor-pop-v-2-t`, `#tor-pop-v-4-t`) are this trigger.
- **Settings › General, the project and the global scope** (and the same
  card on Preferences › Connection & data): `ExportImportCard.vue`'s
  hidden file input gets the name "Import <planeLabel> settings file"
  and leaves the Tab order (`tabindex="-1"`): the visible "Import…"
  button stays its one keyboard and pointer path, so a keyboard user
  meets one stop, not two.
- **The builder**: `DashboardGridEditor.vue`'s items per R5. The
  keyboard (`onKeydown`: select, move, resize) and the geometry in the
  label are unchanged; the specs that assert the old role or
  `aria-selected` on an item move to the new contract and are named in
  the report.

## 5. The coarse floor (A11Y-2 and the viewer's half of DEF-5)

The law is STYLEGUIDE "A11y floors" with R8: under `(pointer: coarse)`
every interactive target's HIT area (its box together with its
`::before` inset, as `hit.mjs` measures) reaches 44 px tall, and an
icon-only square trigger 44 px wide. Visual geometry is unchanged (the
`.tor-hit` technique, a wrapper, or the row's own coarse rule); fine
pointers are untouched.

| Surface | Controls (the review's measure) |
|---|---|
| Milestones (`MilestonesView.vue`) | Re-derive, Show archived, New milestone (24 high) |
| Report head (`TestRunReportView.vue`) | Zen and Report menu (30×30); the milestone control in its Unassigned state (22 high) |
| Run switcher (`RunSwitcher.vue`) | its trigger (27 high) |
| Report status chips (`TestRunReportView.vue`) | the `.rp-sbtn` count chips (26 high) |
| Cases status chips (`CasesView.vue`) | the same chips (26 high) |
| Report tree (`TreeNodeRow.vue`) | the rows (30 high): the row box itself, R6 |
| Board (`components/dashboards/**`) | More and Filter (28 high) |
| Shell crumb (`App.vue`) | "All projects" at the compact tier (30×20) |
| Traceback viewer (`TracebackView.vue`; the block's copy, download and fullscreen sit on the error-block title, `ResultErrorBlock.vue`) | copy, download, fullscreen, syntax (24×24); Wrap (24 high); R7 |

Two facts the implementer meets. Only the report's status chips wear
`.tor-hit` today, and still measured short (a sideways scroller clips
the inset, or a pseudo of the control's own wins); the pin is the
measured hit area, never the class. `hit.mjs` reads computed styles and
cannot see a clip: the cell taps one extended area per surface.

Tree rows are rows, not buttons: stacked rows cannot borrow height from
their neighbours (a later sibling wins the overlap), so the row box
itself is 44 on a coarse pointer, under the tree's own coarse rule (never
the global floor's family list). The milestone control is
`MilestoneCombobox.vue`'s trigger as the report head mounts it.

## 6. The nav badge's contrast (SHELL-2, R9)

`NavBadge.vue`'s chip pairs (`.nav-badge-chip.defect-open`,
`.defect-suggested`) were measured against the canvas, but the chip sits
on the side nav's rows, and on the ACTIVE band (a 16% teal mix) the
light pair reads 4.45 and 4.32 by the gate's own math on this tree (its
retired pin: 4.47 and 4.33, its comment 4.34). The behaviour: each
chip's text reaches 4.5:1 against its composited fill on every surface
it sits on (the rail's rest, hover and active row, the bottom bar's tab
at the compact tier) in both themes, with the status-tone stadium
grammar kept, in its lane's tinted pair, the shared status text tokens
unstepped (R9). The gate reads the chip's rule for the opaque canvas
ground and holds the floor, no pin; the comment names the measured pairs.

## 7. The zones

| Zone | Owner during this change |
|---|---|
| `components/ui/TorPopover.vue`, `web/styleguide/TorPopover.md`, the law files (`tests/designLaw/{scan,laws}.ts`, `tests/designSystemLaw.spec.ts`, `tests/designSystemLaw.fixtures.spec.ts`), `tests/ui/TorPopover.spec.ts` | this change, by the design-system zone owner's law |
| `views/TestRunReportView.vue` (the selection clear, the head's controls, the status chips), `components/report/{ResultsTreeSidebar,TreeNodeRow,RunSwitcher,TracebackView,ResultErrorBlock}.vue` | this change |
| `views/MilestonesView.vue`, `components/milestones/{MilestoneRowMenu,MilestoneCombobox}.vue` | this change |
| `components/settings/ExportImportCard.vue` | this change |
| `components/nav/NavBadge.vue`, `components/nav/BottomBar.vue` (the badge mounts), `App.vue` (the crumb's root link and the badge mounts), `tests/statusContrast.spec.ts`, `tests/badgesAndNav.spec.ts` and `tests/bottomBar.spec.ts` (the badge pins) | this change (the fix round amended the row: the wave-5 badge mounts live in `BottomBar.vue` and `App.vue` too, and the name's pins ride the change) |
| `components/dashboards/{DashboardTabs,DashboardFilterBar,WidgetPalette,DashboardNewPopover,DashboardGridEditor}.vue` | C3's BLOCKS, borrowed from C2 (`improve-dashboards-2`) and OWNED by C3 until it lands: the six popover blocks (the engine swap), the item's role attributes, the More and Filter triggers' hit areas; nothing else |
| `views/CasesView.vue` | C3's BLOCK, borrowed from C1 (`unify-defects-runs-look`) and OWNED by C3 until it lands: the `.rp-sbtn` chips' coarse rule only |
| `tests/visual/a11y.vis.ts`, one new coarse-floor cell, the sites' focused specs | this change |
| `web/STYLEGUIDE.md`, `DESIGN.md` | the master's verbatim folds (tasks 8.2 to 8.4) |

One owner at a time (AGENTS.md rule 3). THE MASTER'S RULING (the ledger,
2026-12-07): the wave lands C4, then C3 (the primitive first, so the
dashboards' redesign builds on the lawful popover), then C1, then C2; C3
OWNS its borrowed blocks, and C1 and C2 rebase onto C3's landing.

## 8. The pins (what each pins, which mutant reds it)

Primitive (`tests/ui/TorPopover.spec.ts`):

- **P1, K3**: Tab from the last control closes and lands on the trigger's
  next tabbable. Mutant: drop the panel's Tab handling; focus lands
  past the app.
- **P2, K4**: Shift+Tab from the first control, and from the panel,
  closes and lands on the trigger. Mutant: drop the Shift branch.
- **P3, K5**: Tab from the trigger of an open menu enters the panel; a
  listbox's Tab is left alone. Mutants: drop the trigger listener; apply
  it to listbox too.
- **P4, K6**: focus moved from the panel to an outside button closes and
  stays there; focus moved from a listbox's trigger elsewhere closes;
  focus moved into a nested child popover's panel keeps both open; focus
  moved to nothing keeps it open. Mutants: drop the rule; skip the
  trigger or the descendant walk; close on a null target.
- **P5, the trigger's own keydown**: a host trigger with its own
  `@keydown` (the MilestoneRowMenu shape) keeps K5 working and the dev
  probe silent. Mutant: deliver the Tab handler through the slot props
  (the probe warns).
- **P6, K7**: no popover panel carries `aria-modal`; the dialog element
  of TorDialog, TorSheet and TorFullscreen carries `aria-modal="true"`.
  Mutants: add it to the popover; drop it from TorDialog.
- **P7, L38**: a fixture `<NPopover` under `components/dashboards/`
  is reported; the same under `components/ui/` is not; the corpus reads
  zero; the registry names L1 to L25, L37, L38. Mutants: widen the
  exemption to `components/`; restore one raw site.

Sites (focused specs):

- **P8, the board's More**: Escape closes it and focus returns to its
  trigger; Tab from its last control leaves for the next control after
  the trigger; focusing a widget's ⋯ trigger closes it. Mutant: revert
  the site to `NPopover` (L38 reds too).
- **P9, the migrated behaviours**: a variable's popover loads its values
  on open; an option chosen in New dashboard's nested select leaves the
  popover open and applies. Mutants: drop the open watch; drop the
  nested-portal handling.
- **P10, the builder's items**: each is a named group with the widget
  roledescription, its name holding the title and the geometry; the
  selected one alone carries `aria-current`; none is a gridcell or
  carries `aria-selected`. Mutant: restore `gridcell`.
- **P11, the tree clears and follows**: after "Close selection", the
  Overview verb, a hash with no result id and a prev/next away, no stale
  row is `aria-selected="true"` or wears the fill, no group row
  `.has-selected`; Forward and a prev/next onto a loaded leaf select that
  row; a later click selects. Mutants: drop the clear; drop the select.
- **P12, the file input**: named "Import <plane> settings file", not
  tabbable; the Import… button still opens the picker. Mutant: drop the
  name.
- **P13, the row menu**: the Milestones row menu trigger is named
  "Actions for <milestone>". Mutant: drop the name.
- **P14, the badge**: the gate reads the chip's rule for its opaque
  canvas ground, then measures both lanes' text over the tint-on-canvas
  pair, both themes, at or above 4.5; no pin. Mutant: today's chip reds.

Visual tier (the quiet window, A9):

- **P15, the axe cells** (`a11y.vis.ts`, zero serious or critical, known
  lists empty): Milestones (light and dark), Settings General in the
  project and the global scope, the builder in edit mode, and a side-nav
  cell (`.sidenav`, not `#main`) for the badge on Defects at 1440 light.
  Mutants: P10, P12, P13 or P14's revert reds its cell.
- **P16, the coarse-floor cell**: 390 with touch and `pointer: coarse`;
  every control of design 5's table measures a hit area of at least 44
  tall (44 wide too where R8 names it) by `hit.mjs`'s rule (box with its
  `::before`, ported into the cell), and a tap on the extended area of
  one control per surface activates it. Mutant: drop one site's
  extension (the cell names it); move a viewer button's extension to the
  island's wrapper (the tap misses).

Sixteen pins.

## 9. The UI oracle

The tiers: UI review opus, with a sonnet re-check (the brief). Evidence
(the testorama-design process, fresh storage, fresh timestamps):

- **Axe clean on the four sites**: Milestones, Settings General (the
  project and the global scope) and the builder in edit mode (at 1440
  and 820, the tiers where it renders; its 390 signpost too), both
  themes, zero serious or critical; the badge's cell clean on Defects at
  1440 light (the review's cells, re-run).
- **The keyboard flows**, recorded as before and after shots: the board's
  More (open by Enter, Tab through to Filter's neighbour, Escape returns
  to the trigger, a widget's ⋯ closes it: the review's F2 and F8); the
  Milestones row menu (Tab leaves it, Shift+Tab returns); one popover per
  family elsewhere (the entity card, a filter picker, the run switcher).
- **The report**: the N1 flow (select, close) with the row's fill gone.
- **The floor**: `hit.mjs` at 390 touch on every design 5 surface, before
  and after, plus the cell's real taps; the shots show the visual
  geometry unchanged at 390 and at 1440 (the tree rows the one ruled
  visual delta, R6); the desktop baselines stay byte-identical but for
  the Defects cells that show the badge chip on the active band (light
  and dark, re-taken once; the chip's ground, R9, their only difference).
- **The badge**: Defects at 1440 light and dark, the chips readable, the
  stadium and the lane glyph kept.
- **The migrated popovers**: each of the six open at 1440 in both themes
  beside its before shot; the surface is `.tor-pop`'s (any delta named).

## 10. Risks

- [K6 closes a popover a host meant to keep] A host that opens a dialog
  from a popover and expects the popover to stay → the dialog is the
  popover's descendant layer (focus into its container is not a leave);
  the migration audit walks every `TorPopover` host (23 files outside
  the styleguide's sections, 4 in them) for a focus move out of a panel.
- [The engine swap restyles a dashboards panel] The six panels were
  styled unscoped for Naive's portal → the before and after pairs in
  design 9; padding or surface deltas are named or reverted.
- [Nested Naive portals] → P9 and design 2.
- [A widened square trigger overlaps a neighbour] The width reaches into
  the row's gap only; where two icon triggers sit closer than 44, the
  later one wins the overlap and the cell's tap names it.
- [Zone collision with C1 and C2] → design 7's ruling: C3 owns its
  blocks; C1 and C2 rebase onto its landing.

## 11. Non-goals

`NDropdown` (design 2); the defect sheet's own controls (C1's half of
DEF-5); the vendored Allure viewer's unnamed buttons (the standing known
entries of `audit-report-compare-light`); any fine-pointer density
change; Cases' Close-selection path (not seen failing); the shell spec's
stale containment line (the daily micro, A13).
