# Wave-5 findings (the styleguide: 17/27 sheets; 10 remain — TorEntityId,
# TorInlineForm, TorLiveDot, TorMetaLine, TorResourceState, TorSkeleton,
# TorSplitDivider, TorStatusCount(s), TorStatusLabel, TorStatusLetter)

## High
- W5-1: TorCopyButton's crossfade REST state shows BOTH the copy glyph and
  the green check (the check offset below-left) — every copy button, every
  cell. The resting state isn't hiding the check.
- W5-2: the empty-state's big check glyph nearly INVISIBLE in dark (L21).

## Medium (the primitive-level regressions)
- W5-3: the empty-state description clips at the column edges.
- W5-4: the styleguide's 390 posture — the nav takes ~55% width, ~100px
  content; the header pills wrap 2-3 lines. (The styleguide itself needs
  a mobile posture.)
- W5-5/6: the fullscreen button overlaps its state text; the counter-bar's
  flaky chip overlaps the broken chip's edge.
- W5-8: TorStatusChip "unstable" renders BARE BOLD TEXT while its siblings
  are filled capsules — three treatments in one row (a missing token).
- W5-9: the dialog buttons' labels wrap inside fixed-height slabs.
- W5-10: the native browser-blue slider/checkbox (not the brand accent) —
  the touch@390 flags' source.
- W5-11: the full-width STRETCHED grey bars (a flex-stretch leak) on the
  motion/counter-bar/live sections' buttons.
- W5-13: THE 44PX LEAK AT THE PRIMITIVE LEVEL (the wave-3 confirmation):
  the slab buttons 44px at 390 vs 20-24px at ≥820 — the ~2× jump forcing
  label wrapping. THE ROOT: the coarse-pointer floor's :is() group
  reaching fine-pointer widths? or the naive wrappers? The fix lane's
  task-5 owns it.
- W5-14: the load-more's loading-state "ghost" label renders as a filled
  slab — a ruling needed.
