# Fix the Block 1b judgment findings

## Why

The Block 1b judgment (opus, the fable fallback; the Judgment section of
block-1b-evidence.md) returned NOT-HAPPY round 1. The P1 space-slug must
already landed (52dd202). This change carries the rest:

- **B1B-01 (must)**: the Milestones Re-derive and New milestone buttons
  render as plain browser-default buttons and show archived is a native
  checkbox — the classes "primary small" have no stylesheet definition
  anywhere. The same class is used in ReDerivePanel.vue, MilestonesTable.vue
  (row actions) and PropertyTypeRegistry.vue. It is the main action on a
  top-level tab.
- **B1B-02 (should)**: compare properties at 390 cut base/current values
  mid-chip with no hover to reveal them. FABLE-DECIDED: at compact, each
  changed property renders as two full-width rows labelled BASE and CURRENT
  (stacking breaks no Allure parity — the awesome report has no compare
  surface).
- **B1B-04 (should)**: the demo has 0 milestones, so the table has never
  been captured. Seed one open and one released milestone, then capture.
- **B1B-05..08 (nices, folded)**: hide the empty Milestones table header;
  hide zero-count compare filter chips at compact; the two settings
  space-scope empty states get an action and lose the "space-inheritance
  API" wording; the embedded widget's bare-paragraph errors get the design
  tokens.

## What Changes

The button-class law (one definition, used everywhere the class appears),
the compact compare stack, the demo seed + capture round, and the nices.

## Capabilities

### ui-shell

- Top-level actions render with the app's button system, not browser
  defaults; compare values stay fully readable at compact.
