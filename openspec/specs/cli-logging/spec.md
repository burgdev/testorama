# cli-logging Specification

## Purpose
TBD - created by archiving change add-cli-logging. Update Purpose after archive.
## Requirements
### Requirement: Structured logging with format control
The server SHALL log via slog in JSON by default with `TESTORAMA_LOG_FORMAT=json|pretty`
and `TESTORAMA_LOG_LEVEL` knobs; pretty mode renders colored human-readable lines and is
auto-selected on interactive terminals.

#### Scenario: Piping to a file
- **WHEN** stdout is not a TTY and no format is set
- **THEN** logs are newline-delimited JSON without ANSI codes

### Requirement: Colored CLI output
CLI commands SHALL colorize output on TTYs using the status palette, honor NO_COLOR and
non-TTY (plain output), and offer `--json` machine output on data commands
(doctor, reconcile, key listing).

#### Scenario: Doctor in a terminal
- **WHEN** `testorama doctor` runs on a TTY
- **THEN** checks render with pass/fail colors and a summary table
- **AND WHEN** the same command runs with `--json` or into a pipe
- **THEN** output is plain machine-readable JSON/table text without ANSI codes

