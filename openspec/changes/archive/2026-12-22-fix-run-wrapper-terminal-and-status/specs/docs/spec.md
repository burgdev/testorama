# docs Specification (delta)

## ADDED Requirements

### Requirement: The CLI page documents a wrapped command's terminal
`docs-site/docs/send-results/cli.md` SHALL carry a section on wrapping
a command that prints its own progress, and SHALL state: that the wrapped
command keeps the terminal it is given (its colour stays; a piped stream
stays a pipe and that stream's colour is the command's own call); that
the upload status is a fixed footer row on an interactive terminal and
that nothing prints elsewhere while the command runs; the `--progress`
flag and `TESTORAMA_PROGRESS`, and that on `run` `on` forces past the CI
check alone and never onto a pipe (unlike `watch` and `upload`, whose
`on` forces past the terminal checks); every environment where the
footer falls back to nothing; that `-q` drops the start lines and `-v`
interleaves its per-batch lines; that on a terminal the failed run's
capture is the exit-code error alone while pipes and CI keep the output
tails; that a command with a screen of its own runs with
`--progress off`; and the one-line reset for a terminal whose wrapper
was killed.
The generated CLI reference SHALL carry the flag from the binary's own
help (the drift gate of "Generated reference pages carry drift gates").

#### Scenario: A reader wraps a command that prints progress
- **WHEN** a reader opens the page to wrap pytest or another runner
  that prints its own progress
- **THEN** the section tells them the command keeps its colour, what
  draws where on a terminal, how to silence the status, what CI prints,
  and what a failed run's capture holds under each wiring

#### Scenario: The reference carries the flag
- **WHEN** `--progress` is registered on `run`
- **THEN** the CLI reference generated from the binary's help (`just
  docs cli`) carries it under `testo run`, and the drift gate stays
  green with the wrapper unedited
