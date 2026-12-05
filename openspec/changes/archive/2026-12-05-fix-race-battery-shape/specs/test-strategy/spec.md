# test-strategy Specification (delta)

## MODIFIED Requirements

### Requirement: A focused run may widen its own timeout; a gate may not

`just testf`, the lane's focused run, SHALL accept a third,
positional parameter, the timeout, that reaches `go test` unchanged
and defaults to its previous value, and the gate recipes (`_test-tier2`,
`_test-full`) SHALL keep their fixed per-run timeout for the sweep,
with one named exception: a package named in the heavy-package manifest
(`scripts/test-heavy.txt`) runs alone under its manifest ceiling, a
dated debt with its owner change (ci-release, "The heavy-package
manifest"), and never under a wider sweep. `just testf` SHALL refuse
a `GOFLAGS` that carries a flag it sets itself (`-count`, `-run`,
`-timeout`), running nothing.

#### Scenario: A lane widens a focused run
- **WHEN** a lane runs `just testf '^TestX' ./internal/x 30m`
- **THEN** the printed command carries `-timeout 30m` and nothing else
  changes

#### Scenario: A gate is not widened
- **WHEN** `just check` runs
- **THEN** `_test-tier2` runs the sweep with its fixed `-timeout 20m`,
  each package named in the heavy-package manifest runs alone under
  its ceiling, and a timeout that fires in the sweep is a budget
  defect to disposition, never a wider gate

#### Scenario: A ceiling is raised, or a row is added
- **WHEN** a change raises a manifest ceiling or adds a row after the
  founding
- **THEN** the review returns a fix verdict, because the sweep's fixed
  ceiling is the law and the manifest names dated debts, not budgets

#### Scenario: A flag the recipe sets arrives in GOFLAGS
- **WHEN** `GOFLAGS` carries `-count`, `-run` or `-timeout`, a flag
  `just testf` sets itself (its own flag wins, so the setting is
  silently void)
- **THEN** the recipe refuses, naming the package argument as the route
  for a repeat count, and runs nothing; `just _fast` keeps honouring
  `GOFLAGS`
