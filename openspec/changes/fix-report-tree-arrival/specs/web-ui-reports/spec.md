## MODIFIED Requirements

### Requirement: Tree initial expansion
The tree SHALL open level 1 on load, and when the run has a failed or
broken result it SHALL auto-open down to the first failure, whichever of
the run's reads answers first: the tree SHALL decide from the counts its own
levels carry, never from the run's detail.
User-opened branches SHALL survive filter changes.

#### Scenario: First failure
- **WHEN** a run with failures opens
- **THEN** the tree shows the failing path expanded down to the first
  failed/broken leaf, with nothing selected

#### Scenario: The run's detail answers last
- **WHEN** a run with failures opens and its detail answers after the tree's first level
- **THEN** the tree stands open down to the first failed or broken leaf at its first
  paint; deciding from the run's detail reds the cell (level 1 alone, for good)

#### Scenario: A run without failures
- **WHEN** a run without a failed or broken result opens
- **THEN** level 1 is open and nothing below it
