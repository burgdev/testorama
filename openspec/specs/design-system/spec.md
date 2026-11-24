# design-system Specification

## Purpose
TBD - created by archiving change fix-tordialog-mask. Update Purpose after archive.
## Requirements
### Requirement: TorDialog mask taps close closable dialogs

A TorDialog without `mask-closable=false` SHALL close on a genuine
mask tap; a dirty-guarded dialog SHALL interpose its inline ask; an
opted-out dialog SHALL stay open. The mask-click guard SHALL test
the event target against the mask node, never layer membership.

#### Scenario: The mask closes a closable dialog

- **WHEN** a closable TorDialog is open and the mask is clicked
- **THEN** the dialog closes through the layer stack's pop (focus
  returns to the opener)

