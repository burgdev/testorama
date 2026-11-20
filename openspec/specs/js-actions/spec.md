# js-actions Specification

## Purpose
TBD - created by archiving change add-js-actions-ui. Update Purpose after archive.
## Requirements

### Requirement: Sandboxed JS Actions
Admin-authored JS SHALL attach to hooks with optional RSQL conditions, execute under hard
guards (timeout, size caps, no I/O), return effects, and be content-hashed into the
transform chain; every run is audited.

#### Scenario: Runaway script
- **WHEN** an action exceeds its timeout
- **THEN** the runtime interrupts it, the run is flagged, and repeated failures disable the
  action automatically
