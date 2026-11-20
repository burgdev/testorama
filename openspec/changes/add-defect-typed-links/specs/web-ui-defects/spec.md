# web-ui-defects Specification

## ADDED Requirements

### Requirement: Defects carry typed links

A defect SHALL carry typed external links (org-managed types with
icons; issue, requirement, other seeded), each link optionally
carrying an open/closed state when its type has one, with manual
links closable and tracker-sourced links read-only in v1.

#### Scenario: Closing a manual issue link

- **WHEN** the owner closes a manually added issue link
- **THEN** the link stays visible in its dimmed closed state and the
  defect's resolution is unaffected
