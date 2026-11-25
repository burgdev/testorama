# The audit's third fix cluster: the sonnet loop's confirmed class (the P0 headline)

## Why (the owner's directive: "Run all screenshot by sonnet" + "Do all the followups")

The sonnet screenshot waves + the current-HEAD re-verification
(SONNET-FINDINGS-WAVE1-REVERIFIED.md — 2/13 fixed, 10 confirmed,
1 mixed) name the class the measurements alone never caught.

## The cluster (the confirmed findings, worst first)

- **THE P0 DIALOG COLLAPSE** (findings 1-2): TorDialog's desktop
  branch renders a ~24px body at 820/1440 (filter, filter-help,
  keyboard-help at 640×71-112; the hide-confirm's consequence
  clipped mid-glyph). Fine at 390. A layout bug in the dialog's
  desktop sizing — root-cause it (the body's flex/min-height
  interaction), not a band-aid.
- **THE EMPTY SHEETS** (finding 3): the bottom bar's and the
  dashboard's More sheets render a 0px body at 390 (the items EXIST
  in the DOM — 52 of them — but the container collapses). A
  rendering bug (the sheet body's height flex), not missing data.
- **THE SCRIM** (finding 4): the sheet dims in light (~20-35%) but
  is fully transparent in dark — the theme inconsistency.
- **THE POPOVER GHOST-ANCHORS** (findings 6-7): the cases-grouping
  menu ~140px left of its trigger with a ghost box between; the
  history key-picker −128px at 1440 (aligned at 820). Root-cause
  the anchor math (the teleport target vs the trigger's box).
- **THE FILTER-HELP 390 CLIPPING** (finding 8): the examples column
  hard-clips mid-token (never ellipsis/wrap).
- **THE BOARD CHART COLLAPSE** (finding 9): the tile-sized plot ~6px
  (the rotated labels eat 57-60% of the tile; the legend collides).
  NOTE the E1-E3 lane's compact-axis law landed — build on it; the
  tile case may need the label budget too.
- **THE BOARD-EDIT CHROME** (finding 10): the x labels clip at the
  tile edge at 820; the drag-handle title truncates to "P." while
  the icons stay full — the mixed overflow.
- **THE FN: 11PX FLOOR** (finding 11): cluster-2 re-inked the
  color; the SIZE still violates the 12px floor.
- **THE P2 SET** (finding 13): the rotated labels at 820; the
  board 390's double truncation.

## Not in this cluster

The 22 sweep trigger-check script-strictness deltas (wave-2
housekeeping — the sweep script's own change); the 6 new dark-theme
dropdown-meta axe violations (wave 2's findings merge here first).

## The oracle

Every finding's cell re-measured clean at both themes × the widths;
the standing suite pins the dialog-body and sheet-body floors; the
before/after composites.

## The review's ruling (folded at landing)

- **The dark scrim's scope**: the .55 step applies to EVERY TorSheet
  (the side detail sheets too), not only the bottom placements —
  consistent with the modality grammar (all sheets mount masked);
  recorded as the deliberate scope, superseding the spec's
  bottom-only wording.
- The reportV3List failures: the pre-existing mock class (12/13 fail
  at clean HEAD from the missing buildUrl mock; the lane's fix
  clears one) — ledgered, not this cluster's.
