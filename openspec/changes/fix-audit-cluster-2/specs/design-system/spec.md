# design-system Specification (delta)

## ADDED Requirements

### Requirement: The audit's second fix cluster — the ruled contrast family, the plot role, the improvements landed

The platform's web UI SHALL carry the landed fixes for the audit's
second cluster (openspec fix-audit-cluster-2, executing the
add-frontend-audit rulings' change-verdicts that need no owner
escalation): `--color-text-muted` SHALL be licensed only on the
four-step surface ramp (on any fill — control-bg*, accent-bg-subtle,
nav-item-bg-active*, status -bg-subtle — text steps to
`--color-text-secondary`, quietness from weight and size; gated as
L21); no `0 < opacity < 1` on text to make it quieter (quieter text
picks a lower token; gated as L22); the muted hexes SHALL be the ruled
steps (light `#596463`, dark `#a2afae` — clearing the embedded
viewer's tree-row pair to 4.88/5.23 on primary+control); dark
`--color-nav-item-text-active` SHALL read spring-400 (the segmented
active pair 4.35 → 5.14 dark, every nav-active composite ≥ 6.12; links
and focus rings keep spring-500); no `var(--token, #hex)` fallback
outside `styles/` (a fallback hex hides an unbound token; gated as
L23); the interactive defects plot SHALL render `role=group` with its
bars as named links (the sparkline keeps `role=img`, no focusable
descendants); the control fills SHALL be the luminance-matched neutral
text-primary mixes (8.3/12.1% light, 14/18.6% dark — the composites
hold 0.708/0.049 luminance, no contrast number moves); at the ≤640
tier every ECharts category axis SHALL keep its labels unrotated
(slot-capped truncation, sampling, first-and-last when nothing fits)
and the single-value KPI tile SHALL drop to its content height; the
inline "add a rule" forms SHALL render through ONE ui/ primitive
(`TorInlineForm`: the raised well, secondary-500 labels,
secondary-400 hints, one control fill) — the four duplicated
`.form/.f/.in/em` blocks are gone.

#### Scenario: Muted text never sits on a fill

- **WHEN** a rule paints a fill (control-bg*, accent-bg-subtle,
  nav-item-bg-active*, status -bg-subtle) and its own or a child's
  text reads `--color-text-muted`
- **THEN** the L21 gate fails (same-block, compound-descendant and
  template-child arms; disabled controls stay WCAG-exempt), and the
  audit's measured sites — the matrix durations, the settings badges,
  the compare base trigger, the group-by "nothing", the variables
  add-row label, the mode-card hints, the cases quiet toggle — all
  read secondary on their fills

#### Scenario: The vendored viewer's tree row clears AA through our seam

- **WHEN** the report-compare cell renders the vendored viewer
- **THEN** the injected brand.css's muted steps (R0-c) put the
  `item-info-time` pair at 4.88 light / 5.23 dark on the row fill
  (measured by the axe cell: the color-contrast finding is gone), the
  run-picker input carries its accessible name through input-props,
  and only the two upstream-BLOCKED layout-toggle button-name entries
  remain on the known list

#### Scenario: The unbound var() fallbacks die

- **WHEN** a component style writes `var(--color-status-failed, #hex)`
- **THEN** L23 fails the gate (outside `styles/`), and the nine
  re-bound sites (ConnectionDataSection, ProfilePasswordSection) read
  the intent-danger and status-text roles — the raw `#c0392b` that
  rendered 2.37:1 in dark is gone

#### Scenario: The interactive plot is a named group

- **WHEN** the defects overview renders the aggregate bars plot
- **THEN** the svg carries `role=group` + the description, the bars
  keep role=link/tabindex/aria-label (visible to assistive tech under
  the group), focus never lives on the svg, and the registry
  sparkline keeps `role=img` with no focusable descendant

#### Scenario: The compact chart axes never rotate

- **WHEN** a dashboard widget renders its category axis at the ≤640
  tier
- **THEN** labels stay flat whatever the display mode says, truncated
  to the measured slot with overlap-hiding sampling, first-and-last
  only when even one truncated label cannot fit half a slot — and the
  single-value KPI tile sizes to its content (the 150px pairing floor
  owns it)

#### Scenario: The audit's out-of-zone debt rides the ratchet's lists

- **WHEN** the L21/L22 scans find pre-existing violations in zones
  this change did not own
- **THEN** they sit on the owning slices' known lists (the
  shrink-only record pinned by the gate's closeout block), every
  in-zone site is fixed, and L23 lands with zero debt
