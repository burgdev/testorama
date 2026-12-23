# Proposal: fix-run-wrapper-terminal-and-status

<change type="fix" scope="internal/commands/run.go, internal/commands/runstatus.go, internal/commands/runstatus_test.go, internal/cli/progressbar_unix.go, internal/cli/progressbar_other.go, internal/testutil/term/, cmd/testorama/testo_terminal_e2e_test.go, cmd/testorama/testdata/, scripts/run-terminal-pair.sh, scripts/run-terminal-standin.py, docs-site/docs/send-results/cli.md, docs-site/docs/reference/cli.md">THE OWNER's report of Dec 22 on `testo-client run` around a pytest command: "Color is gone." and the upload status garbles the command's output; the owner's ruling of the same day sets the default: "Footer only in an interactive terminal, otherwise no output ..". A wrapped command that talks to a terminal gets the terminal itself (its colour stays); `run`'s status is a FIXED FOOTER ROW on an interactive terminal and NOTHING elsewhere; the one-line `\r` redraw, which assumed the renderer owned the row, is retired for `run` (it stays for `watch` and `upload`, where the CLI does own the row). Deltas: `cli` (two ADDED requirements, one MODIFIED), `storage` (one MODIFIED: the failure capture's narrowing on a terminal), `docs` (one ADDED), `test-strategy` (one ADDED: a terminal pin reads a modelled screen).</change>

Changelog-ready title: **Keep the wrapped command's terminal and draw run's status as a footer row**

## The owner's requirements (verbatim; the source of truth)

THE OWNER's report (Dec 22, 16:20 CET), the ask carried verbatim, the
owner's line breaks kept (the owner: "A few issues:

Color is gone.
Due to the testo text the output is not good anymore. Could this be improved? Either no output text at all (only when everthing is done). Or without interupting the main output (e.g. as fixed footer or top left or so). Definitly needs the option for no output ..")

THE OWNER's ruling (Dec 22, 16:45 CET), verbatim (the owner: "Footer only in an interactive terminal, otherwise no output ..").

THE MASTER's reading, carried as this spec's default (the master's brief,
Dec 22): while a wrapped command runs, the DEFAULT is (a) the fixed footer
row when the wrapper's output IS an interactive terminal (the footer's own
checks still apply: it falls back to nothing where it cannot be drawn), and
(b) NOTHING otherwise (a pipe, a file, CI): the start lines, the one summary
and the exit contract remain as they are today in that mode (the standing
law for pipes and CI: no per-batch lines, one `uploaded N files in B
batches` summary). Silence off a terminal needs no flag: it IS the
off-terminal default. The option for silence ON a terminal stays owed (the
owner's earlier words: "Definitly needs the option for no output"): this
spec rules it (R3).

The transcript the owner sent is the acceptance: it is carried whole in
`design.md` (the "Evidence" section), with the two defect mechanisms read
line for line.

## Why

- THE COLOUR: `internal/commands/run.go` wires the wrapped command as
  `child.Stdin, child.Stdout, child.Stderr = os.Stdin, outTail, errTail`
  with `tailWriter` values (a tee to the parent's streams keeping the last
  `runCaptureTail` bytes for `captureRunFailure`). A child whose stdout is
  no `*os.File` gets a PIPE from `os/exec`: the wrapped command sees no
  terminal and turns its colour off. The code's comment ("the child's stdio
  stays byte-identical through the passthrough") is true of the bytes and
  false of the terminal.
- THE GARBLING: at the default level in text mode `run` installs
  `uploadStatus` (`internal/commands/runstatus.go`) on stderr: on a terminal
  it draws ONE in-place line (`\r` + frame + erase to the end of the row in
  `redrawGen`, `\r\x1b[2K` in `clearLocked`), throttled to one frame per
  `uploadFrameEvery`. Its law assumes the renderer owns the row. In `run`
  the wrapped command writes the same terminal, mid-line: a frame returns
  the cursor to column 0 of the COMMAND's row and the command's next
  characters continue after the frame. The transcript's rows
  (`↷ uploading 2/2 · batch 1/etc/ssh/ssh_config line 53: …`,
  `… verdict=passed.ss [  3%]`) are exactly that.
- Reproduced in this lane without building the product: a detached tmux
  pane (a real pty and a real VT model, 83 by 24) ran a stand-in of
  pytest's classic output and a stand-in of today's renderer on one
  terminal: every row the command wrote was replaced by a frame, its
  characters glued after the frames (`… verdict=faileds`). The same pane
  with the footer's sequences kept every command row intact with the
  frame alone on the last row (`design.md`, "Evidence").

## What Changes

- **The wrapped command keeps its terminal** (`internal/commands/run.go`):
  each output stream of the parent that is a terminal is handed to the
  child DIRECTLY (the child's `isatty` is true; its colour stays); each
  stream that is not a terminal (a pipe, a file, CI) keeps today's tail tee
  over a pipe, byte for byte. Never a pipe when the parent's stream IS a
  terminal (R1; the pseudo-terminal alternative is weighed and declined in
  `design.md`).
- **`run`'s status is a fixed footer row** (`runstatus.go`): on an
  interactive terminal the frame is addressed to the terminal's LAST row
  inside a scroll region of the rows above it, so the command's rows are
  never touched; the frame changes only when a batch lands (no animation);
  the terminal's height is tracked (a resize moves the footer); the region
  is lifted on every exit path (R4).
- **The one-line `\r` redraw is RETIRED for `run`**: the paint in
  `redrawGen` and the lift in `clearLocked` are gone from the run lane;
  `watch` and `upload` keep their bar (they own the row) (R10).
- **Nothing elsewhere**: off a terminal, or where the footer cannot be
  drawn, or with `--progress off`, nothing of testo lands while the command
  runs: the start lines, the one summary and the exit contract as today
  (R2, R5, R7). On a terminal the narration produced during the run
  (warnings, errors, journal notices, the signal notice) is held and printed
  after the command exits; under the footer it also takes the footer row.
- **A flag for silence on a terminal**: `run` accepts `--progress
  auto|on|off` (the grammar `watch` and `upload` already carry; env
  `TESTORAMA_PROGRESS`); `off` is the owner's "option for no output" (R3).
- **The failure capture narrows per stream** (`captureRunFailure`): the
  run's stdout and stderr tail globals exist where that stream flows
  through the wrapper (a pipe, a file, CI without a pty); a stream that is
  the terminal itself carries none, and a terminal on both leaves the
  failed run's row the exit-code error alone (R8; a MODIFIED delta on
  `storage`'s "Globals surfaces").
- **The docs**: `docs-site/docs/send-results/cli.md` gains the section on
  wrapping a command that prints its own progress (the terminal, the
  colour, the footer and its fallbacks, the flag, CI, the capture, the
  commands outside the footer's contract).
- **The harness** (R11): no pty harness exists in the tree (the brief
  believed one did: the grep hits were "pty" inside "empty"; the nearest
  shapes are `TestUploadStatusCliTTYGate`, which pins the char-device
  gate with pipes and `/dev/null`, and the e2e family in
  `cmd/testorama/testo_e2e_test.go`, the real binary against the real
  server over pipes). This change adds one: a test-only pty helper on
  `golang.org/x/sys/unix` with per-GOOS files, and a screen model that
  reads the pane's byte stream into rows and refuses any sequence it
  cannot model.
- Spec deltas: `cli` (ADDED "The wrapped command keeps its terminal", ADDED
  "The run status shares the terminal as a footer", MODIFIED "One verbosity
  grammar for every command"), `storage` (MODIFIED "Globals surfaces"),
  `docs` (ADDED "The CLI page documents a wrapped command's terminal"),
  `test-strategy` (ADDED "A terminal-rendering pin reads a modelled
  screen"). `tui` is the dashboard client's capability; nothing of this
  change is the dashboard's, so it carries no delta. The MODIFIED deltas
  are assembled from the root text by
  `/home/tobias/.tmp-ci/run-wrapper-logs/build-deltas.py` (`--check
  --root <clone>`: rc 0, zero lost words).

## The rulings this spec takes (numbered; each with its why; mine unless named)

1. **R1 The wiring: the terminal itself, per stream; a pipe stays a pipe.**
   The why: it is the literal standing law ("the child inherits this
   process's stdio and env untouched"; the docs: "The wrapped command is
   opaque and its environment is never touched"); it needs no dependency,
   no termios change, no signal plumbing and no restoration, so nothing
   new can leave a terminal broken; it gives Windows the console as if the
   command ran directly. The price is R8 (the capture on a terminal).
2. **R2 The default: the owner's ruling.** An interactive terminal is one
   where the wrapper's stderr is a terminal (`cliTTY`), the process is not
   under CI (`cli.RunningUnderCI`), `TERM` is set and not `dumb`, and the
   size is known with at least 10 rows and 20 columns. Below 10 rows the
   region would show fewer than nine of the command's rows: my number.
3. **R3 The flag: `--progress auto|on|off` on `run`, not `-q`.** One
   grammar for the CI family (`watch` and `upload` already take it, with
   `cli.ParseProgressMode` and env `TESTORAMA_PROGRESS`); `-q` also drops
   the start lines (the header, the watched directory and URL, the project
   and testrun lines), which the owner did not ask to lose. `on` forces
   past the CI check only, never onto a non-terminal: a scroll region in a
   file is not a degraded bar, and the owner's "otherwise no output" is
   unconditional.
4. **R4 The footer's shape.** The LAST row (the owner's first word; a
   status bar's convention; the top row is where a runner's banner lands
   and the eye starts): a scroll region of rows 1 to H-1, every frame
   addressed to row H between a cursor save and a cursor restore (setting
   the region homes the cursor in tmux, validated in this lane, and by the
   VT510 manual in the terminals that follow it; the save and restore make
   the write correct either way), no cursor hiding, no termios change, no
   alternate screen, the frame fitted to the width by the bar's own rule,
   the terminal's one saved-cursor slot the only other state it touches.
5. **R5 Narration during the run never lands in the command's rows on a
   terminal.** Under the footer a warning, error or notice takes the
   footer row (the latest replaces the frame until the next batch lands);
   under none it is held; in both it prints as an ordinary line after the
   command exits (the footer is not in the scrollback: the transcript is
   the durable record). Off a terminal lines print as they do today.
6. **R6 The end lines open on a fresh row.** Under R1 the wrapper does not
   see the command's bytes, so it cannot know whether the last one was a
   newline; a summary glued to a partial line is the defect's cousin; one
   empty separator row when the command ended with its own newline is the
   price.
7. **R7 Where the footer falls back to nothing**: a dumb or unset `TERM`,
   CI with a pty attached, a size that is unknown or under the floor,
   Windows (no size query, no `TERM`), `--progress off`, `-q`, `-v` and
   above (their per-batch lines print as today), `--format json`. A
   command that drives the screen itself (the alternate screen, absolute
   cursor addressing) is outside the footer's contract: the docs say so
   and name the switch. A wrapper killed with SIGKILL leaves the region
   set: the docs name the one-line reset.
8. **R8 The capture.** The `storage` law narrows by exactly the streams
   wired directly (a terminal on a stream drops that stream's tail
   global; a mixed wiring keeps the piped stream's); CI and pipes are
   unchanged. A pseudo-terminal is the only mechanism that keeps both
   the colour and the tails on a terminal; it is weighed in `design.md`
   and named as a change of its own.
9. **R9 `-v` unchanged.** A verbose reader asked for testo's narration;
   its per-batch lines print as today.
10. **R10 "Top left" declined; the `\r` redraw retired for `run` only.**
    `watch` and `upload` own their row (no child writes to it).
11. **R11 The harness is new** (above): test-only, on `x/sys/unix`
    (already a direct dependency: no go.mod line changes), one committed
    stand-in command shared by the tests and the evidence recipe.
12. **R12 The evidence pair** (A18: the terminal is the screen reached):
    ONE committed recipe, `scripts/run-terminal-pair.sh <before|after>
    <clone> <port>`, shoots both sides: the raw bytes of the session with
    the escape sequences shown, the screen as a real VT model renders it
    (mid-run and at the end), a manifest naming the commit and every
    file's sha256; plus a real-terminal screenshot pair where a terminal
    can be had.

## What stays out of this change (each with its why)

- A pseudo-terminal for the wrapped command (`design.md`, D1's weighed
  table): raw mode on the parent's terminal, Ctrl-C/Ctrl-Z forwarding,
  resize plumbing, restoration on every path, a dependency or a per-OS
  pty of our own, and Windows left on pipes. It is the price of the
  capture's tails on a terminal (R8); if the owner wants them there, it
  opens as its own change with this spec's harness in place.
- The footer on Windows: no size query and no `TERM` there today; a
  Windows Terminal footer is a change of its own (the client inherits the
  console and keeps its colour under R1 regardless).
- `-v`'s per-batch lines on a shared terminal (R9).

## The zone (the implementation's files)

`internal/commands/run.go`, `internal/commands/runstatus.go`,
`internal/commands/runstatus_test.go`, `internal/cli/progressbar_unix.go`
and `progressbar_other.go` (a size query beside `terminalWidth` returns
rows and columns; `terminalWidth` and its caller stay untouched),
`internal/testutil/term/` (new: the pty helper and the screen model),
`cmd/testorama/testo_terminal_e2e_test.go` (new) and its golden under
`cmd/testorama/testdata/`, `scripts/run-terminal-pair.sh` and
`scripts/run-terminal-standin.py` (new),
`docs-site/docs/send-results/cli.md`, `docs-site/docs/reference/cli.md`,
and this change's own directory. The CLI reference page
`docs-site/docs/reference/cli.md` is generated from the binary's help
(`just docs cli`); the change regenerates it (the drift gate of
`cmd/gendocs-cli`'s `docs_mdx_test.go` fails otherwise), never hand edits
it, and it is in the zone.

## Impact

- Spec deltas: `cli` (two ADDED, one MODIFIED), `storage` (one MODIFIED),
  `docs` (one ADDED), `test-strategy` (one ADDED).
- A pixel moves on the terminal: the UI review is owed (A18), its evidence
  the pair of R12.
- No web surface moves (`web/src` untouched).
- No dependency changes: product and tests stay on the module's current
  requirements.
- CI: the pipe mode's bytes are pinned identical to `main`'s (a golden
  taken at the base commit before the change); the e2e pty cells run on
  Linux and macOS and are absent by build tag on Windows, where the
  feature they pin is out of scope.
