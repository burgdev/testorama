# Tasks: fix-run-wrapper-terminal-and-status

The implementer's steps, in order (A7: one implementer; the master
lands). Every task names its pin; the mutants' red runs are recorded in
the lane's record (A4, A9). Code is cited by symbol.

## 1. The wiring (`internal/commands/run.go`)

- [x] 1.1 Wire the child's stdout and stderr per stream: the parent's
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunKeepsTheTerminal, TestE2ETestoRunTerminalFooter's colour pin); red at the base `/home/tobias/.tmp-ci/run-wrapper-impl-logs/red/e2e-at-base.log`; the mutants `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/pipe-left-in-place--cmd_testorama.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/wiring-on-clitty-alone--cmd_testorama.log`
  own stream when it is a terminal (`cliTTY` and a terminal ioctl
  answered: never `/dev/null`); `newTailWriter` over a pipe otherwise
  (today's path). `child.Stdin` and `child.Env` stay as they
  are. Replace the comment that calls the passthrough "byte-identical"
  with the per-stream law.
- [x] 1.2 Keep `captureRunFailure`'s shape: a stream wired directly holds
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunKeepsTheTerminal's /dev/null case, TestE2ETestoRunCaptureUnderEachWiring)
  no tail (`tailWriter.tail` is nil for it), so its global is omitted.
- [x] 1.3 The pty pin and the colour pin (cli, "The wrapped command keeps
  evidence: the three cells above; the reds: the base `/home/tobias/.tmp-ci/run-wrapper-impl-logs/red/e2e-at-base.log` ("test -t 1 && test -t 2 on a pty: exit 1, want 0"; "on a terminal on both streams the error alone is captured, got map[error:1 stderr:1 stdout:1]"), the mutants `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/pipe-left-in-place--cmd_testorama.log` (both pins), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/wiring-on-clitty-alone--cmd_testorama.log` (the /dev/null pin: "got map[error:1]")
  its terminal"): `testo run -- sh -c 'test -t 1 && test -t 2'` on a pty
  (4.1's opener, built first) exits 0; under pipes it propagates 1; with
  the wrapper's stdout on `/dev/null` `test -t 1` fails as under a pipe
  and the stream keeps the tail tee; a stand-in's `\x1b[31m` bytes reach
  the pane unchanged. RED RUN: the pipe left in place on a terminal
  (revert 1.1 for stdout) reds both, and the wiring on `cliTTY` alone
  reds the `/dev/null` pin.

## 2. The flag (`internal/commands/run.go`)

- [x] 2.1 Register `--progress` on `run` with the help text of `design.md`
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/docs-cli-regenerate.log` (the generated reference carries the flag under `testo run` with D2's words), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunTerminalFallbacks/file-on: the base answered exit 2 on the unknown flag, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/red/e2e-at-base.log`)
  D2 (its exact words), default `cli.ProgressAuto`, env
  `TESTORAMA_PROGRESS` through `FirstNonEmpty`, parsed by
  `cli.ParseProgressMode` (an unknown value is a usage error naming
  `run`).
- [x] 2.2 Resolve the status mode once by D2's ordered checks (off; not a
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/runstatus-inprocess-green.log` (TestUploadStatusResolve, D2's checks one by one), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunTerminalFallbacks: dumb, term-unset, short, narrow, unknown-size, ci, off, ci-on, file-on); the mutants `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/fallback-check-dropped-ci--*`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/fallback-check-dropped-dumb--*`
  terminal; CI unless `on`; `TERM`; the size) and hand `run`'s
  `progress` the outcome; `cli.ProgressGate` keeps `--format json`,
  `-q` and `-v` out as today.
- [x] 2.3 The thin flag-identity gate (`cmd/testo-client/thin_test.go`)
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/thin-flag-gate.log` (the whole cmd/testo-client package green)
  stays green: both binaries carry the flag by sharing the package.

## 3. The renderer (`internal/commands/runstatus.go`)

- [x] 3.1 The footer lane: arm (one write: IND, DECSC, DECSTBM 1..H-1,
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/runstatus-inprocess-green.log` (TestUploadStatusFooterArmRepaintLift, TestUploadStatusFooterThrottle), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunTerminalFooter, TestE2ETestoRunTerminalFooterFromBottomRow); the mutants `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/arm-without-ind-cuu--cmd_testorama.log` (the bottom-row stage: "the screen must read filler, start lines, command, footer"), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/carriage-return-renderer--*`
  CUP row H, EL 2, the waiting frame `↷ waiting for results`, DECRC,
  CUU) before `child.Start`; repaint on `batch` and `tus.done` through
  the existing throttle (`uploadFrameEvery`, identical frames skipped);
  the frame fitted to the width by `cli.ProgressBar`'s rule (`fitLocked`'s
  law copied with its comment into the run lane; the zone under
  `internal/cli` is the two size-query files alone, so no shared helper
  there).
- [x] 3.2 The lift (DECSC, DECSTBM reset, CUP the frame's row, EL 2,
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunTerminalRestoredWhenTheFinishFails, TestE2ETestoRunTerminalSignalRestoration); the mutant `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/restoration-happy-path-only--*` ("the lift must precede the error line (lift -1 …)")
  DECRC), idempotent: at `finish` before the summary, and deferred so
  every return path after the child's start lifts before any error line;
  the footer stays armed through the tail flush.
- [x] 3.3 The resize: `signal.Notify` on `SIGWINCH` while armed; re-read
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/runstatus-inprocess-green.log` (TestUploadStatusFooterResize), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunTerminalResize: the kernel's SIGWINCH through the controlling pty); the mutant `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/height-read-once--*`
  the size; lift with the old height, re-arm (3.1's write) with the new
  when D2 still says footer.
- [x] 3.4 The size: add a size query beside `terminalWidth`
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/term-model-green.log` (TestPtyOpenAndResize reads TIOCGWINSZ on the slave: 24x83, 0x0, 30x100); `terminalWidth`, `NewProgressBar` and its test untouched (the diff under internal/cli is the two size-query files alone)
  (`progressbar_unix.go` and its `_other.go` twin) that returns rows and
  columns (`terminalWidth`, its caller `NewProgressBar` and its test stay
  untouched: outside the zone); unknown on Windows by construction.
- [x] 3.5 Narration during the run on a terminal: a line that would print
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/runstatus-inprocess-green.log` (TestUploadStatusNarrationDuringTheRun), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunTerminalNarrationUnderFooter, TestE2ETestoRunTerminalSilenceByFlagAndEnv); the mutant `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/held-line-printed-mid-run--*` ("the pane while the command runs under silence carries \"testorama run:\"")
  while the child runs takes the footer row (the latest replaces the
  frame) under the footer, is held under silence, and is printed as an
  ordinary line after the lift in both; off a terminal `emit` prints at
  once, byte for byte as today.
- [x] 3.6 The end of the run: after the lift, one line feed, the held
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunTerminalFreshRow, TestE2ETestoRunTerminalFooter's end lines in order), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/pipe-golden-after.log` (the off-terminal end lines byte for byte)
  lines, then today's end lines in today's order and bytes (`finish`'s
  summary through `frame(true)` on a terminal, the `uploaded N files in
  B batches` line off a terminal, the `finish` and `exit` event lines,
  `ui.Contract`).
- [x] 3.7 Retire the carriage-return paint for `run`: `redrawGen`'s
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/runstatus-inprocess-green.log` (TestUploadStatusFooterArmRepaintLift's plain bytes carry no \r), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (assertFooterWrites: "a carriage-return frame survived" is the mutant's red: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/carriage-return-renderer--cmd_testorama.log`); the file header's three bullets rewritten
  `\r` paint and `clearLocked`'s `\r\x1b[2K` leave the run lane with the
  branch they served; `watch` and `upload` (`cli.ProgressBar`) are not
  touched. Rewrite the file header's three bullets to the new law.

## 4. The harness (`internal/testutil/term/`, new)

- [x] 4.1 The pty opener: per-GOOS files on `golang.org/x/sys/unix`
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/term-model-green.log` (TestPtyOpenAndResize, TestOpenNeverSkips: the refusal names its cause and pty.go carries no skip); the darwin arm cross-vetted `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/term-darwin-vet.log` (no macOS in this lane: unverified at runtime, named in the handoff)
  (Linux: `/dev/ptmx`, `TIOCSPTLCK`, `TIOCGPTN`; darwin: `/dev/ptmx`,
  `TIOCPTYGNAME`, `TIOCPTYGRANT`, `TIOCPTYUNLK`); no go.mod change; a
  failure to open is an error, never a skip.
- [x] 4.2 The screen model: rows, cursor, scroll region, saved cursor;
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/term-model-green.log` (TestScreenRefusesWhatItCannotRead names each refused sequence; TestScreenFooterProtocolRoundTrip, TestScreenLastColumnRule, TestScreenRegionScroll, TestScreenSplitSequence, TestScreenResize, TestScreenRecordsQueries); the model's own red under the mutant `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/model-row-addressing-removed--internal_testutil_term.log`
  printables with the last-column rule, CR, LF (scrolling the region on
  its last row), BS, SGR (recorded), CUP, CUB, CUF, CUU, EL, IND,
  DECSTBM (homing the cursor), DECSC/DECRC; any other sequence fails the
  test naming it.
- [x] 4.3 The stand-in command `scripts/run-terminal-standin.py`:
  evidence: `scripts/run-terminal-standin.py`; `/home/tobias/.tmp-ci/run-wrapper-impl-logs/golden-capture-base.log` (the golden captured through it) and the pair's shots (section 7)
  pytest's classic output, colour only when its stdout is a terminal, a
  start and an end sentinel line, a `*-result.json` every few lines.

## 5. The pins (`internal/commands/runstatus_test.go`; `cmd/testorama/testo_terminal_e2e_test.go`, new)

- [x] 5.1 The in-process footer pins over a buffer built with
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/runstatus-inprocess-green.log`; red at the base `/home/tobias/.tmp-ci/run-wrapper-impl-logs/red/runstatus-inprocess-at-base.log` (the base's renderer has no arm/resolve/lift: the pins do not compile against it)
  `isTTY: true` and a given height: the arm write's sequence and row,
  the repaint's, the lift's, the fitted frame at a narrow width, the
  waiting words before the first batch, the held lines' order.
- [x] 5.2 The e2e pty cells (the real binary, the real server, the pane
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (every terminal cell); red at the base `/home/tobias/.tmp-ci/run-wrapper-impl-logs/red/e2e-at-base.log` (every cell and subtest)
  83 by 24): the footer default; no carriage-return frame in the stream;
  the modelled screen (row H alone, the rows above the command's bytes)
  in both stages, the cursor on the first row and on the last row when
  the wrapper starts; silence by flag and by env; the narration line's
  places; the fresh row; every fallback of D2 (dumb, unset, short,
  unknown, CI with and without `on`, a pipe with `on`); the resize;
  SIGINT and SIGTERM restoration; stdout untouched.
- [x] 5.3 The pipe golden: before touching `run.go`, capture the
  evidence: captured at the base 89e45fd4 in the base clone with the product untouched: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/golden-capture-base.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/golden-capture-base.provenance`; green after the change `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/pipe-golden-after.log`
  wrapper's whole stderr and stdout for the stand-in under pipes with
  `--format text` and the e2e seed flags at the BASE commit into
  `cmd/testorama/testdata/run-pipe.golden` (the duration normalised);
  the cell asserts equality after the change.
- [x] 5.4 The capture pins (cli, "The failure capture under each
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (TestE2ETestoRunCaptureUnderEachWiring: the real server's /artifacts under pipes, on a pty, mixed); red at the base `/home/tobias/.tmp-ci/run-wrapper-impl-logs/red/e2e-at-base.log` ("got map[error:1 stderr:1 stdout:1]")
  wiring"; storage, "The capture under a pipe is unchanged"): the
  globals posted through the stub server under pipes (both tails) and on
  a pty (the error alone).
- [x] 5.5 The mutants, each planted, run red, restored byte for byte,
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/mutants/summary.txt` and the per-mutant logs beside it (each planted by a byte-recorded edit, RED, restored: sha256 before == after)
  recorded: the pipe left in place on a terminal (1.3); the
  carriage-return renderer left for `run`; the footer written outside
  the last row (the row addressing dropped, and off by one); the arm
  without its index and cursor-up (the bottom-row stage reds it); the
  restoration on the happy path alone; a held line printed mid-run; the
  height read once; the fallback check dropped (CI, then `dumb`); the
  model with the row addressing removed (test-strategy's own red run).

## 6. The docs (`docs-site/docs/send-results/cli.md`)

- [x] 6.1 The section on wrapping a command that prints its own
  evidence: `docs-site/docs/send-results/cli.md`, the section "Wrapping a command that prints its own progress", the `testo run` bullet and the first sentence of "Upload progress on a terminal"
  progress (docs, "The CLI page documents a wrapped command's terminal"):
  the terminal and the colour, the piped stream, the footer and every
  fallback (Windows included, R7), `--progress` and `TESTORAMA_PROGRESS`
  (`on`'s difference from `watch` and `upload` named), `-q` and `-v`, the
  capture under each wiring, the command with a screen of its own, the
  reset after a killed wrapper (`printf '\0337\033[r\0338'` as `design.md`'s
  Risks states it; `reset` for a clean screen). Amend the `testo run`
  bullet list and the "Upload progress on a terminal" section's first
  sentence so `run` is named beside `watch` and `upload`.
- [x] 6.2 The capture sentence under "Run-level globals" narrows to the
  evidence: the "Run-level globals" capture sentence in the same page
  terminal case.
- [x] 6.3 `just docs cli` regenerates the reference with the flag; the
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/docs-cli-regenerate.log` (the generator staged the reference with the flag), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/gendocs-cli-drift-gate.log` (the whole cmd/gendocs-cli package green); the committed wrapper `docs-site/docs/reference/cli.md` is unchanged on disk (the generated page is gitignored staging: the tree clean after)
  docs drift gate stays green.

## 7. The evidence pair (`scripts/run-terminal-pair.sh`, new; A18)

- [x] 7.1 The recipe of `design.md` D9: `before|after <clone> <port>`;
  evidence: `scripts/run-terminal-pair.sh`; `/home/tobias/.tmp-ci/run-wrapper-impl-logs/pair-before.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/pair-after.log`
  the log's first line the commit; the build under the compile slot; the
  scratch server by recorded pid, stopped on every path; the live
  client inside a detached tmux pane of 83 by 24 (a real pty of that
  size), its raw bytes teed by `tmux pipe-pane -O` and shown with every
  escape; `capture-pane` mid-run and at the end; the manifest with the
  sha256 of every file.
- [x] 7.2 Shoot both sides: before at the base on `main` (a clone), after
  evidence: the manifest `/home/tobias/.paseo/worktrees/1wyrlnju/hapless-chipmunk/_work/shots/fix-run-wrapper-terminal-and-status/{before,after}/manifest.txt` (untracked); the real-terminal pair in kitty 0.48.2 beside it (`<stage>-kitty/`: the pixel shots and kitty's own screen), made on this box (DISPLAY=:0)
  at the tip, each in the two stages of D9 (the cursor on the first row;
  on the last row, the pane filled first); name both logs and the
  manifest in the handoff; a real-terminal screenshot pair where a
  terminal can be had; look there for the pending-wrap edge (`design.md`,
  Risks) and name in the handoff what the shots show.

## 8. The gates (in the lane's box)

- [x] 8.1 `scripts/compile-slot.sh ./devtool test '<Focus>' './internal/commands'`
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/e2e-testo-run-final.log` (the e2e family focused: TestE2ETestoRun*, the env guard, the alias matrix, the help cells), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/zone-commands-whole.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/zone-cli-whole.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/zone-term-whole.log` (the zone's whole packages, once), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/dev-build-server.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/build-thin.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/windows-cross-build.log` (the `_other.go` path: syscall.SIGWINCH spelled by value, found by this cross-build), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/term-darwin-vet.log`
  and the e2e family under `./cmd/testorama` (focused, never the whole
  package); `dev build` for both binaries; a cross-build for windows
  (the `_other.go` path compiles).
- [x] 8.2 `dev lint` ONCE, at the end; `dev typos`; `bash
  evidence: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/dev-lint.log` (0 issues; the first run's eleven findings, all this lane's, fixed: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/dev-lint-round1.log`), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/dev-typos.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/check-vocabulary.log` and `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/check-vocabulary-untracked.log` (the gate walks tracked files alone), `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/openspec-validate.log`, `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/build-deltas-check.log` (rc 0, 81 replaced, 0 lost), the docs build once cold `/home/tobias/.tmp-ci/run-wrapper-impl-logs/green/docs-build-cold.log` (a private docs-site install: `/home/tobias/.tmp-ci/run-wrapper-impl-logs/docs-install-private.log`; the symlink never installed through), no file-and-line citation in the change
  scripts/check-vocabulary.sh`; the spec still validates
  (`openspec validate fix-run-wrapper-terminal-and-status --strict`).
- [x] 8.3 The handoff per the lane-worker skill: the files touched
  evidence: the handoff `/home/tobias/.tmp-ci/run-wrapper-impl-logs/HANDOFF.md`
  (complete), the red runs, the evidence pair, what the spec was silent
  on.
