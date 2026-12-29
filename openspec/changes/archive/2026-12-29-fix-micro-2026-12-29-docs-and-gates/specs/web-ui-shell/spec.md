## MODIFIED Requirements

### Requirement: The nav rail's expanded layout (owner round 2026-11-09)

The navigation rail SHALL stand its brand row and every nav row on one grid in
both states: each icon slot's inline-start edge `--tor-nav-slot-inset` (16 px)
from the rail's border, so opening or closing the rail moves no glyph. Every nav
row (main items, tail items) SHALL read icon first, then the label, then the
badge chip beside the label: the label left-aligned and cut with an ellipsis on
its right, never wrapped. Two later owner words supersede the grammar this
requirement first recorded: "Testorama should be left aligned in normal mode"
(2026-11-16, openspec fix-nav-selectors) for the brand row, and "Why is normal
left navbar text right oriented? Should be left." (2026-11-10, openspec
fix-owner-round-nav-html) for the rows. Icons SHALL render at the ladder's `l`
rung (20 px, `--tor-icon-l`) in both states and labels at the 16 px type token
(`--tor-text-md`). The mini rail (56 px) shows its icons alone on the same grid,
with dot badges and no chip.

#### Scenario: One grid in both states

- **WHEN** the rail renders expanded and then mini
- **THEN** each icon's inline-start edge stands 16 px from the rail's border in
  both, and each expanded nav row reads `[icon][label][badge chip]` with the
  label left-aligned

#### Scenario: Icon and text sizes in normal mode

- **WHEN** the rail renders expanded
- **THEN** nav icons render at 20 px and labels at `--tor-text-md` (16 px); in
  mini the icons stay 20 px and no label shows
