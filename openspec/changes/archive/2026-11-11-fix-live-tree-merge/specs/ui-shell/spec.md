# ui-shell Specification (delta)

## ADDED Requirements

### Requirement: Live uploads merge into the loaded tree

An SSE wake SHALL merge into the loaded test tree: existing nodes
update in place (keyed rows patch, never remount), the expanded and
collapsed set survives every refresh (store-owned, scoped to the run
and grouping, restoring on switch-back), new nodes inherit their
group's state, and removals prune only on complete levels (a truncated
fetch's absent tail is pagination, not removal). Boot and filter or
grouper changes reset the tree (no stale rows from a filtered view);
only live waves merge.

#### Scenario: A collapse survives an upload wave

- **WHEN** a live upload streams batches while a group is collapsed
- **THEN** the group stays collapsed, its counts tick in place, mounted
  row components are not recreated, and scroll position is preserved

#### Scenario: A filter move resets honestly

- **WHEN** the user changes a filter whose result set is truncated
- **THEN** the tree shows exactly the fetched rows (no filtered-out
  stragglers) while the expansion state survives for the refill
