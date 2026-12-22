# cli Specification (delta)

## ADDED Requirements

### Requirement: The wrapped command keeps its terminal
`testo run` SHALL wire each output stream of the wrapped command to the
wrapper's own same stream whenever that stream is a terminal (`cliTTY`
and a terminal ioctl answered, on the wrapper's stdout and on its
stderr: `/dev/null` is a character device but not a terminal): the
command's stdout and stderr are then the terminal itself, so the command
sees a terminal and keeps whatever its own policy draws on one (colour
included), and the wrapper holds no copy of those bytes. A stream that
is not a terminal (a pipe, a file, a CI runner) SHALL keep the wiring it
has today: a pipe through `newTailWriter`, teed byte for byte to the
wrapper's stream and keeping the last `runCaptureTail` bytes. The
wrapped command's stdin and environment SHALL be inherited untouched, as
before. A terminal stream SHALL never be replaced by a pipe.

#### Scenario: The command's stdout is a terminal on a terminal
- **WHEN** `testo run -- sh -c 'test -t 1 && test -t 2'` runs with the
  wrapper's stdout and stderr on a terminal
- **THEN** the wrapped command exits 0 and the wrapper exits 0; and when
  the same invocation's stdout and stderr are pipes, `test -t 1` fails,
  the wrapper propagates the command's exit code 1, and the command's
  bytes reach the pipe through the tail tee as before. And when the
  wrapper's stdout is redirected to `/dev/null` with the same command,
  `test -t 1` fails as under a pipe, the stream keeps the tail tee and
  the failed run's row carries the stdout tail (the wiring on `cliTTY`
  alone reds it). The pipe left in place on a terminal reds the first
  half (the mutant)

#### Scenario: The colour reaches the terminal byte-identical
- **WHEN** the wrapped command writes `\x1b[31m`, a word and `\x1b[0m`
  to its stdout on a terminal
- **THEN** those bytes reach the wrapper's stdout unchanged: the pane's
  byte stream carries them with no byte added, moved or removed by the
  wrapper. The pipe left in place on a terminal reds it (the command
  turns its colour off on a pipe)

#### Scenario: A mixed wiring
- **WHEN** the wrapper's stdout is a pipe and its stderr a terminal
- **THEN** the command's stdout goes through the tail tee and its stderr
  is the terminal itself, each stream by its own parent

#### Scenario: The failure capture under each wiring
- **WHEN** the wrapped command exits non-zero
- **THEN** the run carries the exit-code error global always, a stdout
  global only when the command's stdout was wired through the wrapper,
  and a stderr global only likewise (`captureRunFailure` over
  `tailWriter.tail`): a terminal on both streams leaves the failed run's
  row the error alone, a pipe or a file on both keeps both tails, a
  mixed wiring keeps the piped stream's tail (storage, "Globals
  surfaces")

### Requirement: The run status shares the terminal as a footer
`testo run` SHALL draw its upload status as a FIXED FOOTER ROW on the
terminal's last row while the wrapped command runs, at the default level
in text mode, when the wrapper's stderr is an interactive terminal, and
SHALL print NOTHING elsewhere: a pipe, a file and CI keep the start
lines, the one summary and the exit contract of today's line mode. An
interactive terminal is one where stderr is a terminal (`cliTTY`), the
process is not under CI (`cli.RunningUnderCI`), `TERM` is set and not
`dumb`, and the size is known with at least 10 rows and 20 columns. The
one-line carriage-return redraw SHALL NOT be used by `run`; it stays
with `watch` and `upload`, which own their row.
The footer SHALL be a scroll region of rows 1 to H-1 with the frame
addressed to row H between a saved and a restored cursor, written in
one write; the arm SHALL open with an index (IND) and close with a
cursor-up (CUU), so the command's output always opens on a blank row
inside the region, whatever row the cursor stood on when the wrapper
started (the bottom row of a full screen included); it SHALL change
only when a batch or a tus file lands (no clock, no animation;
identical frames skipped; at most one repaint per `uploadFrameEvery`);
it SHALL carry the waiting words `↷ waiting for results` from the
command's start until the first batch; it SHALL be fitted to the
terminal's width by the progress bar's own rule; it SHALL follow a
resize; and it SHALL be lifted (the region reset, the frame row erased)
at the finish and on every other exit path. The footer SHALL never
hide the cursor, alter the terminal's modes, enter the alternate
screen, or write to stdout.
Narration the run produces while the command runs (warnings, errors,
journal notices, the signal notice, discovery lines) SHALL NOT land in
the scrolling rows on a terminal: under the footer it takes the footer
row, under silence it is held; in both it prints as ordinary lines after
the command exits and before the summary. Off a terminal such lines
print immediately, as today. On a terminal the end lines SHALL open on
a fresh row.
`run` SHALL accept `--progress auto|on|off` (env `TESTORAMA_PROGRESS`,
parsed by `cli.ParseProgressMode`): `auto` is the law above; `off`
prints nothing while the command runs on any stream, keeping the start
lines, the summary and the exit contract; `on` draws the footer under
CI too and never on a non-terminal. `-q` draws no footer and drops the
start lines as before; `-v` and above keep the per-batch lines and
print every line at once, as today; `--format json` carries no footer.

#### Scenario: The footer on an interactive terminal (the default)
- **WHEN** `testo run` wraps a command on an interactive terminal at the
  default level and batches land during the run
- **THEN** the last row carries the status (the waiting words, then one
  frame per landed batch) and no other row carries any byte of testo

#### Scenario: No frame lands on a row the command wrote
- **WHEN** the pane's byte stream is read
- **THEN** every frame write after the arm is one write that opens with
  a cursor save and addresses row H before its text, (the arm itself
  opens with an index, then the cursor save, and closes with a
  cursor-up); and the stream carries no carriage-return frame (`\r`
  followed by the frame) from the wrapper;
  with the carriage-return renderer left in place for `run` the pin
  reds (the transcript's rows: a frame at column 0 followed by the
  command's characters and its percentage)

#### Scenario: The last row carries the status, the rows above the command's lines
- **WHEN** a stand-in command prints partial lines slowly while batches
  land, and the pane's byte stream is read into a screen model, in two
  stages: the cursor on the first row when the wrapper starts, and the
  cursor on the LAST row (a full screen above it: a used terminal)
- **THEN** the frame text stands on row H alone, every row above holds
  only the command's bytes in their order (a partial line continues
  after a frame lands), and the model meets no sequence it cannot
  interpret; a footer written outside the last row (the row addressing
  dropped, or off by one) reds it; the arm without its index and
  cursor-up reds the second stage (every command line lands on the
  footer row and nothing scrolls)

#### Scenario: Nothing off a terminal
- **WHEN** the wrapper's stderr is a pipe or a file, or the process runs
  under CI, and no flag is given
- **THEN** no per-batch line, frame or footer sequence prints while the
  command runs (a warning or an error still prints at once, as today),
  and the whole output equals the base commit's for the same command (a
  golden), the duration in the contract line aside

#### Scenario: Silence on a terminal
- **WHEN** `--progress off`, or `TESTORAMA_PROGRESS=off`, is given on an
  interactive terminal
- **THEN** between the command's start and end sentinels the pane
  carries only the command's bytes, and after the end sentinel come the
  held lines, the summary, the finish and exit lines and the contract; a
  held line printed while the command runs reds it (the mutant)

#### Scenario: Narration during the run
- **WHEN** a batch fails and is journaled, or a warning is emitted, while
  the command runs on a terminal
- **THEN** under the footer the line stands on row H until the next
  frame, and under silence it is absent from the scrolling rows; in
  both the line prints after the command's end sentinel and before the
  summary

#### Scenario: The end lines open on a fresh row
- **WHEN** the command's last byte is not a newline
- **THEN** the summary starts on the row below the command's last row;
  and when the last byte is a newline, one empty row separates them

#### Scenario: The footer falls back to nothing where it cannot be drawn
- **WHEN** `TERM` is `dumb` or unset, or the terminal has fewer than 10
  rows or 20 columns, or its size is unknown
- **THEN** no footer sequence is written and the run reads as silence on
  a terminal; and when `--progress on` is given under CI on a terminal
  the footer is drawn, and when it is given with stderr on a pipe
  nothing is drawn (never a scroll region in a file). The fallback check
  dropped (CI, or `dumb`) reds it

#### Scenario: The footer follows a resize
- **WHEN** the terminal is resized while the command runs
- **THEN** the region is set again for the new height and the frame
  lands on the new last row; a height read once reds it (the mutant)

#### Scenario: The terminal is restored after a signal
- **WHEN** the wrapper receives SIGINT or SIGTERM while the command runs
- **THEN** the signal reaches the command as before, and after the
  command exits the byte stream carries the region reset before the
  first end line, and the screen model ends with the full screen as its
  region and the cursor on the row after the last end line; the
  restoration on the happy path alone reds it (the mutant)

#### Scenario: The footer never touches stdout
- **WHEN** the footer is drawn
- **THEN** stdout carries only the command's bytes (and, under
  `--format json`, the event objects; that lane never draws it)

#### Scenario: The in-place redraw is retired for run and keeps watch and upload
- **WHEN** `watch` and `upload` run on a terminal
- **THEN** their bar renders as before (`cli.ProgressBar`), while the
  run lane's renderer no longer carries the carriage-return paint (the
  paint of `redrawGen` and the lift of `clearLocked` are gone from it)

#### Scenario: A command that drives the screen
- **WHEN** the wrapped command enters the alternate screen or addresses
  the cursor absolutely
- **THEN** the footer is outside its contract: the CLI page says so and
  names `--progress off`

## MODIFIED Requirements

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
  exit contract lines, no status footer is drawn and no status line prints
  while the wrapped command runs, and the wrapped command's exit code
  still propagates

#### Scenario: The ladder adds detail by class

- **WHEN** the level is raised to verbose / debug / trace
- **THEN** per-batch upload lines and journal detail / request-response
  summaries and retry decisions / wire payloads (truncated at 4 KB)
  render, in that order, on the narration stream

#### Scenario: The child's flags stay the child's

- **WHEN** `testorama run -- pytest -vvv` runs
- **THEN** pytest receives `-vvv` verbatim and testo's level is the
  default info
