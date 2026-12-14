## ADDED Requirements

### Requirement: The report tree's styles stay live

Every style rule the report tree ships SHALL render: an SFC's style
block ends at its first closing tag (a literal end tag inside a CSS
comment still closes it), so no rule SHALL sit past the block. The
children reveal animation (opacity + 2px rise, instant under
prefers-reduced-motion), the load-more row and its link-styled button,
the reduced-motion chevron, and the leaf markers (flaky in the amber
unstable family) SHALL live inside the scoped block of
`TreeNodeRow.vue` — verified by a source-scan spec plus DOM presence
of the consuming elements.

#### Scenario: The revived styles stay inside the block

- **WHEN** the tree row SFC is parsed
- **THEN** exactly one style block exists and nothing but whitespace
  follows its close
- **AND** the children reveal keyframes, the load-more rules, both
  reduced-motion rules, and the leaf-marker rules are inside it

#### Scenario: The features render

- **WHEN** an expanded branch with a capped level and a flaky leaf is
  rendered
- **THEN** the children container, the load-more row with its
  "showing N of M: load more" button, and the flaky leaf marker all
  exist in the DOM
