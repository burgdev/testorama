## ADDED Requirements

### Requirement: The touch floors run when a change can move them

The journey gate in CI SHALL run `touch-floors.e2e.ts` when the run's
commit differs, in `web/`, in `scripts/journey*`, in the `justfile` or in
`.github/workflows/ci.yaml`, from the newest of its ancestors whose `ci`
push run on `main` ended `success`; it SHALL skip that one file only when
it does not. A rename counts both its paths. Whenever the difference
cannot be established (no such run, no token, an API or diff error, an
empty diff) the file SHALL run. A manual run with `all_journeys` set SHALL
run it. A skip SHALL be said in the journey job's log:
`journeys: touch-floors skipped by the plan (no web change)`. Every other
file of the gate SHALL run on every run that runs the gate, and `just
journey` with `JOURNEY_TOUCH_FLOORS` unset SHALL run every one of them.

#### Scenario: A server-only push behind a green one
- **WHEN** a push to `main` changes Go, docs or specs alone and the run of
  the commit before it ended `success`
- **THEN** `plan` publishes `touch_floors=false`, no shard lists a cell of
  `touch-floors.e2e.ts`, every other file runs (`touch-floors-settings.e2e.ts`
  included) and each journey job's log says the skip

#### Scenario: A server-only push behind a cancelled web push
- **WHEN** a push changes `web/`, its run is cancelled by a server-only
  push, and the newest green run is older than both
- **THEN** `touch_floors` is `true`; with the base taken from the push's
  `before`, or with `false` answered when no green run is found, the pin
  reds

#### Scenario: The plan cannot tell
- **WHEN** the API refuses, names no green ancestor, or the token is absent
- **THEN** `touch_floors` is `true`

## MODIFIED Requirements

### Requirement: A journey file too long for one CI shard is dealt by cells

A journey file whose cells do not fit one CI shard SHALL run in parallel
mode (`test.describe.configure({ mode: 'parallel' })`), so that `--shard`
deals its cells in chunks. Every cell of such a file SHALL stand on what
the file's `beforeAll` seeds and on what the cell itself does, never on a
cell before it: a chunk runs on a server that the earlier chunks never
touched. The server still sees one cell at a time (one worker).
`touch-floors.e2e.ts` is such a file.

#### Scenario: The touch floors are dealt over several shards

- **WHEN** `playwright test --list --shard=i/16` runs over the journey gate
- **THEN** `touch-floors.e2e.ts`'s cells are listed by more than one shard,
  each cell by exactly one; with the file's parallel mode removed one shard
  lists all of them

#### Scenario: A chunk starts in the middle of the file

- **WHEN** a shard runs its chunk on its own fresh server
- **THEN** its cells pass with no earlier chunk run there
