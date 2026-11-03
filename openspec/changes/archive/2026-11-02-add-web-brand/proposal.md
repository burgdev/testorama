# Web brand v2: token set + component redesign per the Opus direction doc

## Why

User verdict: the UI is functional but 'loud and flat' — no own brand. The Claude
Opus design pass (direction document below) diagnosed: saturated chrome, flat
panes, inconsistent radii. Direction: drain saturation from chrome, add elevation
+ one radius scale, teal carries identity at interaction points.

## What Changes

- Brand token set v2 (the complete CSS in design.md): teal ramp 50-800 + spring
  400-600, teal-tinted neutral surfaces (never #000/#fff), 4-step elevation
  scale (canvas/primary/raised/overlay), 3-step border scale, ONE radius scale
  (control 6 / card 10 / pane 12 / popover 8 / pill-dots-only), 3-step shadows,
  motion tokens, light+dark values throughout.
- broken -> reddish salmon (decided): #a23b38/#e68a80 — lightness-distinct from
  failed, never hue-only. statusPalette.ts broken-only change.
- Component direction (design.md §2): dot+label status in tables (not solid
  pills), 3px segmented counter bars, underline tabs in the report pane, dark
  sidebar rail in both themes with tint-pill active nav, empty/loading states
  (skeleton + mono watermark), per-pane scroll law (body overflow hidden).
- Keep-list enforced (design.md §4): Allure-true pass/fail/skipped/unknown,
  IBM Plex + JetBrains Mono, 3-layer tokens, spring never a status hue, etc.

## Capabilities

### New Capabilities
- `web-brand`: brand token set v2 + component redesign per the direction doc
