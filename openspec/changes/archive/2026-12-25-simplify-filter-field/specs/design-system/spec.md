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
| Filter groups editor (`FilterGroupsEditor.vue`) | the group row's three icon verbs: Move up, Move down, Delete group |
| Attachment chip (`AttachmentChip.vue`), on the sheet and on the wide plane | its island verbs: the rendered or source switch, the syntax toggle, fullscreen, download |
| Milestones table (`MilestonesTable.vue`, `MilestoneRowMenu.vue`) | the expand verb and the row menu's trigger, at 1024 with touch on (the tablet's table) |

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
its add-a-condition action, and its save and expand actions where a
filter is present (openspec simplify-filter-field: the two are not
rendered without one, and the syntax help verb is a text control in the
picker's foot, 44 px tall by its own box). A surface's
journey sweep (the audit's S-C5 cell) SHALL read every interactive
element in reach by this requirement's measure, each given room first,
clear of the sticky bars: tall for all, wide too where it is icon-only;
a text control keeps its own width.
Under a fine pointer an icon-only square trigger's hit area SHALL stand
at least 24 by 24, its painted geometry unchanged (the house's first
fine-pointer hit rule: the filter groups editor's chip remove,
fix-filter-group-membership-persist).
THE TIERS OF THE THREE ROWS fix-narrow-tier-overflow ADDS ARE THEIR OWN
(the floor is the pointer's, never the width's): the filter groups
editor's row verbs and the attachment chip's island verbs are measured
at 390, 820 and 1024 with touch on (the chip's on both its mounts: the
sheet below 1024, the wide plane from 1024), and the milestones table's
two triggers at 1024 with touch on (the wide tier's table alone: its
row is not read by the 390 scenario, the narrow tier's rows keeping
their 24 by 24 triggers, returned). The attachment chip's floor stands
under `@media (pointer: coarse)` alone (on the tip it stood under the
width line `max-width: 640px`, and the chip's verbs hit 24 by 24 at 820
and 1024 with touch on); the editor's row verbs take the box floor, 44
by 44, never `.tor-hit` (three verbs 8 px apart: a later sibling's band
eats the inset); the milestones table's two triggers, the wide tier's
alone, take the house's band and a 44 wide box (the tablet's row is 54
tall: nothing paints outside the band, the row does not grow).

TOUCH HOVER STICK IS PREVENTED BY POINTER MEDIA (openspec
fix-product-follow-ups-batch-3, item 6, extending
`fix-phone-tier-report-and-picker-defects` item 6 on
`TestRunGroupedList`): on touch devices (`(hover: hover)` false), the
browser retains `:hover` on a tapped control until a tap elsewhere.
Hover-only paint rules on measured touch-stick sites (`StyleguideView`
`.sg-rail-btn:hover`, `base.css` `.tor-row-on.tor-row-on.tor-row-on:hover`,
and `TorGroupLevels` `.tgl-pick:hover`, `.tgl-x:hover`,
`.tgl-add:hover`, `.tgl-quick:hover`, joining `TestRunGroupedList`
`.ghead-toggle:hover` and `.gnarrow:hover`) SHALL be gated behind
`@media (hover: hover)`. Every base rule and every `:focus-visible`
rule SHALL remain outside `@media (hover: hover)` so desktop pointer
hover stays byte-identical, touch taps retain resting paint, and
keyboard focus indicators stay intact on every device.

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

- **WHEN** the Defects registry renders at 390 with touch on, once with
  a filter and once without, and the field picker is opened
- **THEN** with a filter the filter bar's three icon-only actions (add,
  save, expand) each measure a hit of at least 44px in both directions
  and a tap 1px inside the save action's left band opens the save form;
  without one the add action alone stands there and measures the same;
  the picker's syntax help verb measures at least 44px tall by its own
  box and a tap 1px inside its top edge opens the syntax help; and the
  sweep of every interactive element in reach finds none under the floor
  (the coarse rule dropped from `TorFilter.vue` reds the sweep naming
  the three)

#### Scenario: A fine pointer gives an icon-only square trigger a 24 by 24 hit area

- **WHEN** the pointer is fine and an icon-only square trigger narrower
  than 24 sits in a chip or a row (the first site: the filter groups
  editor's chip remove, `FilterGroupsEditor.vue`'s `.member-x`)
- **THEN** the component's own rule under `@media (pointer: fine)`
  centres a transparent `::before` inset of 24 by 24 on the control
  (`position: relative` on the control, `inset: calc(50% - 12px)` on
  its pseudo), the painted box unchanged; the F-unit cell of
  `web/tests/filterGroupsEditor.spec.ts` reads both rules and no
  `::before` of the remove outside a media query (the fine rule dropped
  reds it at "the remove hosts its inset"; the rule bare outside its
  media block reds it at that line or at "no ::before of the remove
  outside a media query")

#### Scenario: The filter groups editor's row verbs at the phone tier

- **WHEN** the Settings' Filters section holds groups of one, two, three and five members at 390 with touch on, in either theme
- **THEN** each row's three verbs hit at least 44 by 44 (walked from each centre), the three stand on ONE line on every row whatever the member count, right-aligned to the row's content edge, and a tap 1 px inside a verb's edge fires it; at 1440 with a mouse each verb hits 24 by 24 on the name's line and no pixel moves; on the tip the verbs hit 24 by 24 and a one-member row with a wide chip split them across two lines (Delete alone under)

#### Scenario: The attachment chip's island verbs on a tablet

- **WHEN** an attachment chip renders in the detail sheet at 820 with touch on, or on the wide plane at 1024 with touch on, in either theme
- **THEN** every island verb hits at least 44 by 44 and the chip's main verb at least 44 tall; at 1440 with a mouse the verbs stay 24 by 24 and the row 32 tall; with a mouse at 640 and below they stand 24 by 24 as well (the width line's floor is gone: on the tip 44 by 44 there); on the tip the verbs hit 24 by 24 at both tiers (the floor stood on the width line alone)

#### Scenario: The milestones table's triggers on a tablet

- **WHEN** the Milestones page renders its table at 1024 with touch on, in either theme
- **THEN** the expand verb and the row menu's trigger each hit at least 44 by 44 (the trigger read once the wrap scrolls its Actions column into view) while the row keeps the height it has with a mouse; below 1024 with touch on the two triggers keep their 24 by 24 boxes (the narrow tier's rows are returned: a TorListRow budget ruling); with the coarse rule dropped both hit 24 by 24; at 1440 with a mouse both boxes are 24 by 24 as before

#### Scenario: Tapped controls keep resting paint on touch while keeping hover on fine pointers

- **WHEN** a user taps `.sg-rail-btn` on `/_styleguide` or `.tgl-pick` / `.tgl-add` on a grouped list at 390 with touch on (`(hover: hover)` false) in either theme, and when a mouse hovers and leaves those same controls at 1440 (`(hover: hover)` true)
- **THEN** on touch after the tap, `.sg-rail-btn` paints its resting `.tor-row-on` background and secondary ink (not the stuck hover tint or primary ink: light `0.10` not `0.13`, dark `0.12` not `0.17`), and `.tgl-pick` / `.tgl-add` keep transparent resting backgrounds (not `--color-control-bg-hover`); on a mouse at 1440, hover paints the same wash and ink and leaving clears them; and `:focus-visible` remains outside `@media (hover: hover)` on every `TorGroupLevels` control; dropping `@media (hover: hover)` from any site restores the stuck touch paint and reds both its source pin and journey cell, while wrapping a base or `:focus-visible` rule inside `@media (hover: hover)` reds the source pin

## ADDED Requirements

### Requirement: TorErrorState takes its host's actions

`TorErrorState` SHALL offer an `actions` slot that stands in Retry's place. With
the slot filled it SHALL render the host's verbs and no Retry; without it the
state SHALL render as before, to the pixel. A host SHALL fill the slot only for
a failure that asking again cannot cure. The styleguide section and the chapter
SHALL show and document the slot.

#### Scenario: The host's verbs replace Retry
- **WHEN** a host fills `actions` with two verbs
- **THEN** the alert holds the two verbs and no Retry button; with the slot
  empty it holds Retry and nothing else

### Requirement: A field whose frame shows focus shows one ring

A text input inside a frame that takes the focus colour on its border SHALL
NOT draw the global focus outline as well. The exemption SHALL be one class in
`base.css` beside `.tor-ring-inset`, with its own forced-colours fallback, and
never a focus rule in a component. The filter bar's text input is its first
site.

#### Scenario: The focused filter field
- **WHEN** the filter's text input is focused by keyboard, in the light and in
  the dark theme, and under forced colours
- **THEN** the field's border reads the focus ring colour and the input's
  outline style reads none; under forced colours the input shows a system
  outline; with the class dropped from the input two rings paint
