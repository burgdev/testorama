# cli Specification (delta)

## MODIFIED Requirements

### Requirement: Results-dir latching

Without `-d`, `run` MUST watch for a directory receiving fresh allure
files (`*-result.json`, `*-container.json`, `*-attachment.*`, mtime ≥
run start) at any depth under the discovery root, latch the best
candidate (most fresh files, ties to the shallowest), and upload from
it. Stale directories MUST NOT win. When the child exits with nothing
latched, the command MUST fail naming the stale candidates found.

#### Scenario: A directory that received only containers latches
- **WHEN** the adapter has written `*-container.json` files and no result
  file yet into a fresh directory below the discovery root
- **THEN** discovery latches that directory once the files settle, and the
  containers ride its first batch

#### Scenario: Hidden dot-dir latches

- **WHEN** the adapter writes `.allure-results/` two levels below cwd
- **THEN** discovery latches it once fresh files land and uploads them

#### Scenario: Stale workspace

- **WHEN** an old `allure-results/` exists and a new run writes to
  `out/allure-results/`
- **THEN** the fresh dir wins; the stale one is ignored
