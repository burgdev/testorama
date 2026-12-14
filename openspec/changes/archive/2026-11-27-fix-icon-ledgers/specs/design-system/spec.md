# design-system Specification (delta)

## ADDED Requirements

### Requirement: The classification ledgers describe the shipped glyphs

The source-scan laws that record small-font uses (the 12px floor rulings) SHALL describe the glyphs as shipped: a caret that is a registry icon at the 12px rung SHALL be classified as an icon at that rung, never as a typed glyph, and each such law SHALL still fail on a typed glyph below the floor.

#### Scenario: A typed caret became an icon

- **WHEN** a typed caret has been replaced by the registry's chevron at
  the 12px rung
- **THEN** the zone's classification ledger and the caret's floor
  assertion name the icon, and the law is still red on a planted typed
  caret at 11px
