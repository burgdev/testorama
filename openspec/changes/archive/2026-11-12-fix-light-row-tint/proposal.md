# Proposal: fix-light-row-tint

## Why

> "Light mode is not really better" (the owner's original badge-parity ask)

The badge review found: the selected tree row's 8% white overlay measures
1.009 contrast on light (bg #f6f8f8 → #f7f9f9) — effectively invisible.
Dark mode's 1.247 is fine. The owner approved all follow-ups.

## What changes

The light-theme `.trow.selected` background lifts to a visibly distinct
step (an elevated-surface token or a 4-6% status-hue tint) so the active
row reads on both themes. DESIGN.md tokens only; no new vocabulary.

## Delivered decision

The tree wears **awesome's own selected-row token**
`--color-row-bg-selected` (DESIGN.md's `--color-row-bg-*` family,
Allure values both themes — the same family `.trow:hover` already
consumes), plus its `--color-row-bg-selected-hover` sibling so hover
stays alive on a selected row. This was chosen over a bespoke 4-6%
status-hue tint (per-row verdict hues on a UI state — the web-brand 4.2
"selection is not a verdict" law) and over `--tor-row-selected` (its
dark value, raised+15% text-primary at 1.589, would move the tree off
the owner-approved subtle-fill dark anatomy; the package token keeps
dark at 1.298 ≈ today's 1.247).

Measured (WCAG, composite over the pane):

| `.trow.selected` | light | dark |
|---|---|---|
| old 8% white overlay | 1.009 (invisible; under hover's 1.090) | 1.19-1.25 |
| `--color-row-bg-selected` | **1.181** | **1.298** |

Both bands are translucent → the sweep harness walks past them (label
on the pane 15.7:1 light / 14.9:1 dark); the honest composite reads
13.3:1 / 11.5:1 — the contrast law stays green either way.

## Impact

One CSS block + a possible token. The sweep harness's contrast law stays
green (the selected state is not a status color — it is a surface
distinction).
