# cli Specification

## ADDED Requirements

### Requirement: The devtool is the one typed dev entry

`just dev` and `just devtool` SHALL run the Go devtool
(cmd/devtool) which executes the repository's recipes with proper
parameters and structured output, with the examples command
(series/runs) implemented natively, and non-recipe output paths
(pipes, CI, --json) unchanged in behavior from the recipes today.

#### Scenario: Five nightly runs

- **WHEN** `just dev examples huge 2000 --series nightly --runs 5`
- **THEN** five uploads run against the demo with per-run report
  links and one summary, flags parse in POSIX long+short form via
  pflag (the existing dep), and the underlying recipe output is
  unchanged for direct `just examples` users
