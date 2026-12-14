# design-system Specification (delta)

## ADDED Requirements

### Requirement: The mobile panel widths follow the two grammars

Every panel that opens from a trigger on a phone SHALL follow one of two
width grammars (the width-law ruling of add-frontend-audit, recorded at
its opus fix round, and the landed rulings of fix-audit-cluster-1; both
lived in those changes' archived deltas alone until now, and are carried
into the main spec by this change):

- A panel WITHOUT a content-sized grammar (a form, a card: the class
  S-C4 measured) SHALL span at least 90vw at the <=640 tier; 92vw is the
  landed width.
- A CONTENT-SIZED panel (the crumb switcher family: the project
  switcher's and the dashboard switcher's menus) SHALL keep a 240px
  floor and a 90vw ceiling clamped through `max-width`, and its rows
  SHALL be 44px tall; the project switcher's menu, anchored at the
  trail's second crumb, SHALL tighten its ceiling to the anchor-safe
  `min(300px, calc(100vw - 90px))` at the <=640 tier because vueuc's
  select follower takes no horizontal shift (fix-audit-cluster-1's
  ruling 2: the project switcher's alone). The New-dashboard popover's start-from menu
  (`DashboardNewPopover.vue`, `.tor-ndstart-menu`) is of this grammar too
  (S-C4's own pin). For the project switcher's menu this grammar is the
  later ruling over ui-shell "Mobile parity for the switcher, the status
  numbers, the defect counts, and the scroll hide" and its
  `min(90vw, max-content)` (fix-mobile-parity-2's formula): the floor and
  the 90vw ceiling are add-frontend-audit's recorded ruling, the
  anchor-safe cap fix-audit-cluster-1's.

The panel of record SHALL be the panel's whole box: an engine panel
(`ui/TorPopover`) is its card, the host's content plus the card's own
padding and border. The two grammars agree and never collide: the
regression of the first is dropping under 90vw, the regression of the
second is dropping under its floor or overflowing its ceiling. A width
rule SHALL be read by what it computes at the tier: a `min()` of the
desktop width and the tier's width is the desktop width wherever the
tier's is the wider one.

#### Scenario: The new-dashboard popover spans the mobile panel law

- **WHEN** the New-dashboard popover opens at 390px with touch on
- **THEN** its card spans at least 90vw of the viewport (92vw landed),
  lies inside the viewport and widens no page, and at 1440 the same card
  keeps the 300px density (the form plus the card's padding and border)

#### Scenario: The crumb switcher's menu keeps its content-sized grammar

- **WHEN** the project switcher opens at 390px
- **THEN** its menu stands on its 240px floor with 44px rows, wider than
  its trigger and never past the viewport

#### Scenario: The engine migration keeps the law

- **WHEN** a panel moves onto another engine or primitive
- **THEN** its panel box keeps the width grammar it had, and the tier's
  rule is written as the tier's own rule: the inverted
  `min(300px, calc(92vw - 26px))` restored on the New-dashboard form, or
  the tier's media dropped so the tier's width applies at every width,
  reds the journey cell and the unit pin

## MODIFIED Requirements

### Requirement: The coarse-pointer floor reaches the named sites

Under `@media (pointer: coarse)` each control in this table SHALL have
a hit area of at least 44 px tall at a 390 viewport with touch on,
measured as where a tap lands: the points walked out from the control's
centre, 1 px at a time, while `document.elementFromPoint` resolves
inside the control (its `::before` band included), never as a
pseudo-element's computed size:

| Surface | Controls |
|---|---|
| Milestones (`MilestonesView.vue`) | Re-derive, Show archived, New milestone |
| Report head (`TestRunReportView.vue`) | Zen, Report menu, the milestone control, the back and Overview verbs |
| Run switcher (`RunSwitcher.vue`) | its trigger |
| Report and Cases status chips (`.rp-sbtn`) | every count chip |
| Report tree (`TreeNodeRow.vue`) | every row (the row's own box) |
| Board (`components/dashboards/**`) | More and Filter |
| Shell crumb (`App.vue`) | the root link at the compact tier |
| Traceback viewer (`TracebackView.vue`; the block's copy, download and fullscreen sit on the error-block title, `ResultErrorBlock.vue`) | copy, download, fullscreen, syntax, Wrap |

An icon-only trigger among them (no visible text) SHALL also stand
44 px wide; a text control SHALL keep its own width. The traceback
viewer's vendored buttons SHALL draw their own extension (the parity
components' button element, never a pseudo-element on the island's
wrapper). On fine pointers no visual geometry SHALL change: the desktop
baselines of these surfaces SHALL stay byte-identical, except each
Defects baseline that shows the badge chip on the active band (light
and dark), re-taken once with the chip's ground as its only difference.

The measure SHALL see what the computed reading cannot: an ancestor's
clip (`overflow: hidden`) or a later sibling's band over the extension
cuts the hit and leaves the computed style unchanged, and the measure
reads the shorter area. The coarse-floor cell SHALL prove its own measure
in the same run: one measured control clipped at runtime (its parent set
to `overflow: hidden` at the control's own height) reads below the floor,
and reads the floor again once restored. A control the measure finds
below the floor is a finding with its numbers, returned to the master;
the cell SHALL never be loosened to pass it.

THE ICON-ONLY RULE IS GENERAL (STYLEGUIDE "A11y floors";
fix-a11y-floors-and-popovers, design R8): on any surface, a trigger with
no visible text SHALL stand 44 px wide under `@media (pointer: coarse)`
with its height kept, whether or not it sits in the table above. The
first site outside the table is the filter bar (`filter/TorFilter.vue`):
its add-a-condition, save, expand and syntax-help actions. A surface's
journey sweep (the audit's S-C5 cell) SHALL read every interactive
element in reach by this requirement's measure, each given room first,
clear of the sticky bars: tall for all, wide too where it is icon-only;
a text control keeps its own width.

#### Scenario: The floor holds at 390 with touch

- **WHEN** each surface of the table renders at 390 with touch on
- **THEN** every listed control's hit area, walked out from its centre,
  spans at least 44 px tall (44 px wide where it is icon-only), a real
  tap 1 px inside the swept edge of one control per surface activates
  it, and the runtime-clipped control reads below the floor

#### Scenario: A row is its own target

- **WHEN** the report tree renders on a coarse pointer
- **THEN** every row's box is at least 44 px tall; on a fine pointer the
  rows keep today's height

#### Scenario: Desktop is untouched

- **WHEN** the same surfaces render at 1440 with a fine pointer
- **THEN** no control's box changes and the visual baselines pass
  byte-identical; the Defects baselines that show the badge chip on the
  active band are the named exception (re-taken once, their only
  difference the chip's ground)

#### Scenario: A clipped hit extension is seen as too small

- **WHEN** a control keeps a 44 px hit extension only as a pseudo-element
  that an ancestor clips (a title part with `overflow: hidden`), or the
  cell clips one measured control at runtime
- **THEN** the measure reads the smaller hit area and a tap at the edge of
  the 44 px square misses the control; the computed reading restored (the pseudo-element's computed size) reads 44 there and fails the cell's self-check

#### Scenario: The filter bar's actions at 390

- **WHEN** the Defects registry renders at 390 with touch on
- **THEN** the filter bar's four icon-only actions each measure a hit of
  at least 44px in both directions, a tap 1px inside the help action's
  left band opens the syntax help, and the sweep of every interactive
  element in reach finds none under the floor (the coarse rule dropped
  from `TorFilter.vue` reds the sweep naming the four)
