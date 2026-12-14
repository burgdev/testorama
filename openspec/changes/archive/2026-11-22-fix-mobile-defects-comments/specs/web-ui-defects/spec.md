# web-ui-defects Specification

## ADDED Requirements

### Requirement: Defects and comments render correctly at mobile width

The defects list, the case comment thread, and the comment
composer SHALL lay out without clipping, overflow without
affordance, or content hidden under fixed navigation at mobile
widths (390dp class), with replies nested under their parent.

#### Scenario: A reply on mobile

- **WHEN** a case comment thread with a reply renders at 390px
- **THEN** the reply nests indented under its parent at full
  width with its reply/collapse controls visible, and no card is
  clipped at the viewport edge
