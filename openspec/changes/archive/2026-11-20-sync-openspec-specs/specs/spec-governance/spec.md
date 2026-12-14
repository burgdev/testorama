## ADDED Requirements

### Requirement: Main specs reflect the archive replay
The main spec tree (`openspec/specs/`) SHALL reflect every archived change's requirement deltas: each ADDED/MODIFIED requirement appears with its newest archived wording (vocabulary-swept per the repo law), each capability with deltas has a spec directory, and no requirement leaves a main spec unless an archived delta REMOVED it.

#### Scenario: An archived delta reaches the main spec
- **WHEN** a change is archived and its delta is later found missing from the main spec tree
- **THEN** a sync replay applies the newest archived wording for that requirement (vocabulary-swept) without removing any main-only requirement

#### Scenario: Main-ahead wording is preserved
- **WHEN** a main-spec requirement is newer than every archived delta for it (hand-edited or vocabulary-swept after archive)
- **THEN** the sync keeps the main-spec body and never regresses it to older archive wording

### Requirement: Strict validation over the spec tree
Every main spec SHALL pass `openspec validate --strict`: each requirement's first body line carries a SHALL or MUST keyword and each requirement has at least one non-empty `#### Scenario:` block; scenario or normative wording that no archived delta supplies is marked as a synthesis comment where it is added.

#### Scenario: The tree validates after a sync
- **WHEN**`openspec validate --all --strict` runs over the spec tree after a sync
- **THEN** every spec passes, and each synthesized repair carries a visible synthesis comment
