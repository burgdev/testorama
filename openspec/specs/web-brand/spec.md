# web-brand Specification

## Purpose
TBD - created by archiving change add-web-brand. Update Purpose after archive.
## Requirements
### Requirement: Brand token set v2 and component redesign

The web UI SHALL adopt the v2 brand tokens (teal ramp, elevation/border/radius/
shadow/motion scales, both themes) and the component direction from the design
direction document, honoring the keep-list. Status presentation (owner round
2026-11-11, fix-status-styles): badges and count clusters wear the AWESOME
filled-capsule grammar — saturated status fill, white numerals/labels, worst
status first — in BOTH themes; the quiet dot+label stays the table-density
presentation.

#### Scenario: Broken is reddish, failed stays red

- **WHEN** a broken and a failed result sit side by side in any view
- **THEN** both read as reddish-family but are distinguishable by lightness AND
  carry their label — never hue alone

#### Scenario: Counts are white-on-fill everywhere they render

- **WHEN** a status count renders in the report tree, the run summary strip,
  the runs list, or a dashboard surface
- **THEN** it is an opaque capsule in the status fill with white numerals
  (total stays neutral), in light AND dark mode
- **AND** the white-on-fill pair measures at least 4.5:1 on the composite
  (the nearest AA-passing step of Allure's own ramp when a raw awesome fill
  misses)

#### Scenario: Count clusters read worst-first

- **WHEN** several statuses share a cluster (tree bar, counter runs, summary)
- **THEN** the order is failed, broken, passed, skipped, unknown — failures
  never buried behind green

#### Scenario: The active tree row carries its status accent

- **WHEN** a tree row (leaf or group) is selected
- **THEN** it reads as a subtle lighter fill plus a thin accent line on the
  left edge colored by the row's own status (worst status for groups), with
  the row text unchanged

#### Scenario: Color is never the only signal

- **WHEN** any status surface renders (capsule, disc icon, verdict pill)
- **THEN** a label, glyph, or count rides along — fill plus white text is
  redundancy, never hue alone

