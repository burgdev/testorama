# Proposal: fix-live-tree-merge (the test view survives live uploads)

## Why (owner, verbatim)

> "The test view still always 'rebuilds' fully, which closes every
> collapsed test, this 'merge' should work much smoother during live
> uploads?"

## The problem

During a live upload (SSE wake -> report refetch), the test tree re-renders
from scratch: every collapsed group reopens (or every open group
recollapses) and the DOM rebuilds wholesale. The expansion state lives as
per-row reactive state (`TreeNodeRow.vue`'s `expanded: Set<string>`), so a
re-mount - triggered by array identity churn, component key changes, or a
parent-level re-create on each fetch - discards it.

## What changes

- **Stable identity:** the tree rows key on stable node ids (never array
  index); a refetch produces in-place updates for existing nodes (counts,
  statuses, durations) instead of new component instances.
- **Expansion survives refreshes:** the expanded/collapsed set lifts out
  of per-row ephemeral state into the tree's composable/store keyed by
  node id - a data refresh cannot reset it; NEW nodes inherit sensible
  defaults (collapse into their parent's current state).
- **Merge, not replace:** the refetch merges into the existing structure
  (new children append without reordering existing siblings; removals -
  hidden/purged - prune cleanly). If the server sends deltas over SSE,
  prefer consuming them over a full refetch per wake where the API already
  supports it; otherwise the client-side merge stands alone.
- **Evidence:** a live-upload simulation (a seeder streaming batches while
  the tree renders) proving: collapsed groups stay collapsed across N
  refresh waves, counts tick up in place, no wholesale DOM rebuild
  (component mount count pinned), scroll position preserved.

## Impact

The report tree's data flow and state model (web report components + the
tree composable); no API change required (a delta-consumption optimization
rides only if the live API already carries it). REGRESSION: a spec that
mounts the tree, collapses groups, fires N refresh waves, and asserts
expansion + scroll + mount-count survival.
