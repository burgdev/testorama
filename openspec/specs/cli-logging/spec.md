# cli-logging Specification

## Purpose
TBD - created by archiving change add-cli-logging. Update Purpose after archive.
## Requirements

### Requirement: Structured logging with format control
The server SHALL log via slog in JSON by default with `TESTORAMA_LOG_FORMAT=json|pretty`
and `TESTORAMA_LOG_LEVEL` knobs; pretty mode renders colored human-readable lines and is
auto-selected on interactive terminals. The level knob SHALL accept the full ladder
(`error|warn|info|verbose|debug|trace`, verbose sharing slog's info rung and trace its
debug rung), and the verbosity flags SHALL re-level the shared handler at parse time
(`testorama serve -v` logs verbosely without restart).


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




### Requirement: One verbosity grammar for every command
The CLI SHALL accept the same verbosity flags on every command, both in
the global segment before the subcommand and in the command's own flag
set: `-q`/`--quiet`, a repeatable `-v`/`--verbose` (count), and
`--log-level <error|warn|info|verbose|debug|trace>`. Resolution SHALL
follow `--log-level > -v count > -q > TESTORAMA_LOG_LEVEL >
TESTORAMA_VERBOSE > info`; the env level SHALL be a name (junk degrades
to info with a notice) and the env verbose a count (truthy spellings
count as one). The run command's `--verbose` SHALL be this flag — no
per-command escape hatch — and everything after a `--` terminator SHALL
remain the wrapped command's argv (a child's own `-v` is never parsed as
ours).

#### Scenario: Quiet keeps the contract

- **WHEN** `testorama run -q -- <cmd>` runs in text mode
- **THEN** narration is silent except warnings, errors and the finish +
  exit contract lines, the TTY status line is hidden, and the wrapped
  command's exit code still propagates

#### Scenario: The ladder adds detail by class

- **WHEN** the level is raised to verbose / debug / trace
- **THEN** per-batch upload lines and journal detail / request-response
  summaries and retry decisions / wire payloads (truncated at 4 KB)
  render, in that order, on the narration stream

#### Scenario: The child's flags stay the child's

- **WHEN** `testorama run -- pytest -vvv` runs
- **THEN** pytest receives `-vvv` verbatim and testo's level is the
  default info


### Requirement: Results on stdout, telling on stderr
Log and narration lines SHALL go to stderr; results (tables, detail
lines) and `--json` documents SHALL stay on stdout. The `--format json`
event stream SHALL be byte-stable and never change with the verbosity
level. Query-family decoration (headers, meta lines) is narration;
their data tables are results.

#### Scenario: Pipes stay clean

- **WHEN** any text-mode command's stdout is piped
- **THEN** stdout carries only data and `--json` documents — every
  header, status line, progress event and warning is on stderr

#### Scenario: The machine lane is level-neutral

- **WHEN** the same json-format invocation runs at quiet and at trace
- **THEN** the emitted json event stream is identical (timestamps aside)
