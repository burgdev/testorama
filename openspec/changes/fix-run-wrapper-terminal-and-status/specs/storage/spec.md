# storage Specification (delta)

## MODIFIED Requirements

### Requirement: Globals surfaces
The run detail envelope SHALL carry a `globals` key (the same counts +
previews section) whenever the run has artifacts, absent otherwise; the
TUI run detail SHALL expose the same section as a fold (the [a] plane:
cursor-walkable rows, full-body open via the attachment opener ladder,
esc closes the fold before the detail); `testo run` SHALL auto-capture
the wrapped command's exit code as a run-level error global on
failure, and its output tails as stdout/stderr globals wherever those
streams flow through the wrapper (a pipe, a file, CI); on an
interactive terminal, where the command's streams are the terminal
itself (cli, "The wrapped command keeps its terminal"), the capture
is the error global alone (best-effort — the finish must land even
when the capture lane is down).

#### Scenario: The fold
- **WHEN** a run with global errors is open in the TUI run detail and
  [a] is pressed
- **THEN** the globals fold renders (errors first, counts line, previews)
  and enter on a row opens its full body

#### Scenario: Failed command capture
- **WHEN** the command wrapped by `testo run` exits non-zero
- **THEN** the run carries a global error naming the exit code (signal
  context included) plus stdout/stderr tail globals when the command's
  output streams were wired through the wrapper; on an interactive
  terminal the error global alone

#### Scenario: The capture under a pipe is unchanged
- **WHEN** the wrapper's stdout and stderr are pipes or files (every
  CI runner) and the command exits non-zero
- **THEN** both tail globals hold the command's bytes exactly as before
  `fix-run-wrapper-terminal-and-status`: the narrowing is the terminal
  case alone
