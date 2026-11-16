# design-system Specification

## ADDED Requirements

### Requirement: The status contrast gate fails closed

The contrast gate SHALL resolve every measured color through a parser
that handles the hex (3/4/6/8-digit) and rgb()/rgba() shapes, composite
alpha values over their base before measuring, and treat every other
color shape (color-mix(), oklch(), named colors) as UNMEASURABLE —
pinned in an explicit allowlist with count assertions, never silently
counted as passing.

#### Scenario: A token drifts to a non-hex shape

- **WHEN** a status fill or ink binding resolves to a shape the parser
  cannot measure (e.g. oklch() or color-mix())
- **THEN** the gate fails loudly on its measured-count assertion — the
  value is reported as skipped, never measured as NaN, and the pair
  never counts as passing

#### Scenario: An alpha fill is measured

- **WHEN** a measured fill carries alpha (an 8-digit hex)
- **THEN** the gate composites it over the canvas color before
  measuring, so the alpha is never silently dropped

#### Scenario: Every pair is measured or consciously skipped

- **WHEN** the gate runs
- **THEN** the measured-pair count equals the full status × theme
  matrix and the skipped list equals the pinned allowlist — a change in
  either number fails the gate

### Requirement: Status capsule rules pair fill and ink in one rule

Every CSS rule that paints a `--color-status-<s>-bg` fill — in the
package css or the app's seam files — SHALL carry the SAME status's
`-on-bg` ink in the SAME declaration block, directly or through the
rule's own -fg custom property.

#### Scenario: A fill rule with no color declaration

- **WHEN** a rule paints a status fill but declares no text color
- **THEN** the gate flags it (the numeral would inherit whatever the
  parent sets)

#### Scenario: A fill and its ink split across two selectors

- **WHEN** the fill lives on one selector and the ink on another
- **THEN** the gate flags the fill rule — the pairing must be visible
  in one block

#### Scenario: A hard-coded white ink inside the rule

- **WHEN** a rule pairs a status fill with a hard-coded white color
- **THEN** the gate flags it (same-rule pairing fails by construction;
  the retired regex branch is no longer needed to catch it)

### Requirement: The button vocabulary law walks every file

The button-vocabulary law (primary/ghost/small) SHALL be enforced by a
file-walking gate over every Vue component: each `<button>` whose class
list uses the vocabulary either carries the tor-btn carrier or is
styled by a rule for that vocabulary class in the component's own
style sheet.

#### Scenario: A new surface writes an unstyled vocabulary button

- **WHEN** any component renders a `<button class="… primary|ghost|small …">`
  without tor-btn and without its own scoped rule for that class
- **THEN** the gate fails naming the file and the class list (this is
  the UnassignedRunsLane and PropertyTypeRegistry fault class)
