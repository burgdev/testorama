# fix-ci-red-shards-2

## Why

`main` is red at `c32ded2c` (ci run 53059007623, the first eight-shard run):
three journey cells, in shards 1, 6 and 8. Two of the three are defects a
reader can meet; one is a cell that counts under the wrong law.

## What changes

- The defect compare reads each side's documents under that side's run, also
  when the default base's row is on no page the view has read (R2).
- A History row's run title that wraps under a finger answers over its whole
  height (R3).
- The help cell counts one ask per open and one per Retry, and stages the
  order in which the browser asks twice at the open (R1). No product change.

## Impact

`CompareModeView`, `ComposedResultDetail` and three journey files. No route,
response field, permission, migration, screen or control is new. Two screens
move: a pair that read "no such route" draws, and a wrapped title under a
finger at 641 px and wider stands on lines 17 px apart.
