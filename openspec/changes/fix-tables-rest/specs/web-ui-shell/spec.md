## MODIFIED Requirements

### Requirement: The Test runs list nests its groups by level

Under a grouping of two or three levels the Test runs list SHALL render one collapsible header per level (each deeper level indented one `--tor-space-4` step) with the reconciled counts and rate of the runs beneath it, and SHALL fetch a leaf group's rows with the composed filter of every ancestor level's predicate AND the active filter. Latest per group SHALL apply at the leaf level. The list's grouping control SHALL sit in its `TorFilterBar` quick slot, not in the page header's action row. The grouped list (`TestRunGroupedList`) SHALL be the one grouped surface of Test runs: the flat table (`TestRunTable`) SHALL declare no group row and take no `groups` or `groupKeys` prop, and `TestRunsView` SHALL pass none (openspec fix-tables-rest, item 4).

#### Scenario: A leaf under two levels

- **WHEN** the list groups by `verdict,env.os` and the viewer opens `failed › linux`
- **THEN** the rows fetched carry `verdict==failed` AND `env.os==linux` AND the active filter, and the header counts equal the rows' sums

#### Scenario: The control sits with the filters

- **WHEN** the Test runs list renders at 1440
- **THEN** the Group by control renders in the filter bar's quick row and the page header's action row carries no grouping control

#### Scenario: The flat table takes no groups

- **WHEN** `TestRunTable`'s declared props and imports, and `TestRunsView`'s bindings to it, are read
- **THEN** the table declares no `groups` or `groupKeys` prop and imports no `TestRunGroup`, and the view passes neither
