# Wave-4 findings (the opens + the filter lens; partial: the styleguide sheets + ~12 opens remain)

## High
- W4-1: THE DIALOG COLLAPSE AT ≥820 — AGAIN (filter-dialog, filter-help,
  tor-help, sg-dialog-form): the bodies clip to header+footer while 390
  renders full. Either a real TorDialog max-height bug at ≥820 or the
  capture fired mid-open-animation — CHECK THE TIMING FIRST (the cluster-3
  flex fix landed; is this the animation's 120ms window caught by the
  sweep?).
- W4-3: THE FUSED FILTER TOOLBAR (the owner's 2nd image confirmed): the +
  fused into the input's left edge as a boxed tile; the save/expand/help
  icons inside the same ring; the + is a filled slab while the right icons
  are low-contrast ghosts — the weights don't match. The same shape across
  open-registry-*, the toolbar-more, the report, the settings.
- W4-6: the run-switcher/attach popover CUT OFF at the left viewport at 390
  (the anchor never clamps — the wave-2b finding extended).
- W4-8: the result tab strip SMEARS at 390 (the labels overprint — the
  same class as W3-1).

## Medium
- W4-2: the filter-dialog composite's route/context mismatch (the cell
  says testcases but shows the dashboard editor + "Filter test runs").
- W4-4: the 390 CHECKBOX regression (~26px empty squares vs 13px at 820 —
  the native checkbox bypass at 390, W2-6 confirmed).
- W4-7: the double frame (the popover's border + the inner teal focus ring
  enclosing the whole field).
- W4-9: the defect-links error state in lowercase + "This failure 0".

## The harness items
- The dialog-collapse timing question (W4-1) — the sweep's capture window
  vs the open animation; if mid-animation, the sweep waits for the
  transition-end; if real, TorDialog's desktop branch still broken.
