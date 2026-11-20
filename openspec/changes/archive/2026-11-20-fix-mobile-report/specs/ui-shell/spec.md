# ui-shell Specification

## ADDED Requirements

### Requirement: The report and defects surfaces serve mobile

The report view and the defects view SHALL serve the mobile reader:
tests win the viewport (headers collapse on scroll, the second header
row and the navbar step aside), quick filters touch-scroll with
icon-only collapse, rows densify (status letters, end-truncated
names), the tree indents tighter with aligned guides and status icons,
and the screenshot fullscreen opens on touch.

#### Scenario: The tests list on a phone

- **WHEN** the reader scrolls the tests list at 390px
- **THEN** the header info collapses, the quick filters scroll under
  the thumb, and each row stays small in height with a T/P/B/F/S
  status letter and an end-truncated name
