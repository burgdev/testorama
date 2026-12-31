## ADDED Requirements

### Requirement: A journey file too long for one CI shard is dealt by cells

A journey file whose cells do not fit one CI shard SHALL run in parallel
mode (`test.describe.configure({ mode: 'parallel' })`), so that `--shard`
deals its cells in chunks. Every cell of such a file SHALL stand on what
the file's `beforeAll` seeds and on what the cell itself does, never on a
cell before it: a chunk runs on a server that the earlier chunks never
touched. The server still sees one cell at a time (one worker).
`touch-floors.e2e.ts` is such a file.

#### Scenario: The touch floors are dealt over several shards

- **WHEN** `playwright test --list --shard=i/8` runs over the journey gate
- **THEN** `touch-floors.e2e.ts`'s cells are listed by more than one shard,
  each cell by exactly one; with the file's parallel mode removed one shard
  lists all of them

#### Scenario: A chunk starts in the middle of the file

- **WHEN** a shard runs its chunk on its own fresh server
- **THEN** its cells pass with no earlier chunk run there
