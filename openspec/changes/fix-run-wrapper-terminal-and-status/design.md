# Design: fix-run-wrapper-terminal-and-status

## Context

`testo run -- <cmd>` wraps an opaque command and uploads its results dir
live. Two defects, one transcript (the owner, Dec 22): the command's
colour is gone, and `run`'s upload status garbles the command's output.
The owner's ruling sets the default: the footer on an interactive
terminal, nothing elsewhere. Nothing here moves a web pixel; the terminal
is the screen (`DESIGN.md` carries no line on terminal output; the
`allure-parity` skill names report surfaces, none of which this change
touches).

## Evidence

### The owner's transcript (verbatim, Dec 22)

```
 ./testo-client run --results-dir allure-results \
  --testrun-ref "local-$USER#$(date +%Y%m%d-%H%M)" --title "Elara900 debug on 10.0.3.93" -- \
  uv run run-tests -I 10.0.3.93 -R basic \
    --allure-results allure-results --no-allure-clean --no-allure-report
testo-client run — uv run run-tests -I 10.0.3.93 -R basic --allure-results allure-results --no-allure-clean --no-allure-report
watching /home/tbu/git/tests/avantgarde-system-integration-test2/allure-results → https://testo.fehs.dev (project avantgarde-system-integration-test, ref local-tbu#20261222-1620)
testo-client run: project project=avantgarde-system-integration-test source=flag or env
testo-client run: testrun testrunId=run_01MAF5DSNR5N8TYCYYE5Z3B8AM externalRef=local-tbu#20261222-1620 lifecycle=live
   Building avantgarde-integration-tests @ file:///home/tbu/git/tests/avantgarde-system-integration-test2
      Built avantgarde-integration-tests @ file:///home/tbu/git/tests/avantgarde-system-integration-test2
Uninstalled 1 package in 1ms
Installed 1 package in 3ms
/etc/ssh/ssh_config line 53: Unsupported option "gssapiauthentication"
↷ uploading 2/2 · batch 1/etc/ssh/ssh_config line 53: Unsupported option "gssapiauthentication"
============================= test session starts ==============================
platform linux -- Python 3.13.5, pytest-7.4.4, pluggy-1.7.0
platform: Elara900 / run-level: basic / build-up: complete / env: dev
rootdir: /home/tbu/git/tests/avantgarde-system-integration-test2
configfile: pyproject.toml
testpaths: tests
plugins: dependency-0.6.1, allure-pytest-2.16.2, xdist-3.8.0, playwright-0.5.2, hs-1.0.2, rerun-all-0.1.1, hs-integration-4.0.0, order-1.5.0, base-url-2.1.0, repeat-0.9.4, hs-integration-test-exporter-2.3.0, timeout-2.4.0, fehs-test-instances-0.1.1, platformdirs-4.14.4, anyio-4.16.0
timeout: 600.0s
timeout method: signal
timeout func_only: False
collected 1077 items / 296 deselected / 781 selected

tests/system/test_filesystem.py .                                        [  0%]
tests/system/test_system_tasks.py s                                      [  0%]
↷ uploading 17/20 · batch 2 · run total=1 verdict=passed                                       [  0%]
tests/HSAvantgardeAppHeadDetection/test_head_detection_eeprom.py sssssss [  1%]
sssssssssss                                                              [  2%]
↷ uploading 43/102 · batch 4 · run total=3 verdict=passed.ss [  3%]
↷ uploading 123/180 · batch 6 · run total=19 verdict=passed                                                                   [  3%]
tests/HSAvantgardeAppImagePipeline/test_image_pipeline_eeprom.py sssssss [  4%]
sssssssssssss                                                           [  6%]
tests/HSAvantgardeAppImagePipeline/test_image_pipeline_webservice.py .ss [  7%]
↷ uploading 425/425 · batch 20 · run total=54 verdict=passedsssssssss                                                   [  9%]
tests/HSAvantgardeAppImagePipeline/test_image_pipeline_zoom.py ssss      [ 10%]
tests/HSAvantgardeAppImagePipeline/test_image_pipeline_zoom_unstick.py s [ 10%]
ssssssssss                                                                [ 11%]
tests/HSAvantgardeAppInstrumentBase/test_instrumentbase_eeprom.py ssssss [ 12%]
ssssssssssssssssssssssssss                                                [ 15%]
tests/HSAvantgardeAppInstrumentBase/test_instrumentbase_elara_vs_conversion.py s [ 15%]
                                                                         [ 15%]
tests/HSAvantgardeAppInstrumentBase/test_instrumentbase_mcb_replacement.py s [ 15%]
s                                                                        [ 16%]
tests/HSAvantgardeAppInstrumentBase/test_instrumentbase_webservice.py .s [ 16%]
sss..ssssssssssssssssssssssssssss.ssssss                                 [ 21%]
tests/HSAvantgardeAppJoystick/test_joystick_eeprom.py ssssssssssssssssss [ 23%]
                                                                         [ 23%]
↷ uploading 658/897 · batch 25 · run total=101 verdict=passed     [ 24%]
tests/HSAvantgardeAppUserInterface/test_camera_calibrations.py sss       [ 25%]
tests/HSAvantgardeAppUserInterface/test_camera_recovery.py ss            [ 25%]
↷ uploading 1,035/1,041 · batch 41 · run total=150 verdict=passeds        [ 26%]
tests/HSAvantgardeAppUserInterface/test_eyesuite_x.py sss                [ 26%]
tests/HSAvantgardeAppUserInterface/test_use_case_configure_general_slit_lamp_settings.py s [ 26%]
↷ uploading 1,537/1,537 · batch 83 · run total=201 verdict=failedss       [ 35%]
tests/HSAvantgardeAppUserInterface/test_use_case_configure_user_profile.py s [ 35%]
ssssssssssssssssssssssssssssssssssssssssssssssssssssss                    [ 42%]
tests/HSAvantgardeAppUserInterface/test_use_case_display_calibration.py s [ 42%]
↷ uploading 1,587/1,632 · batch 84 · run total=205 verdict=failedsss                                                                    [ 42%]
tests/HSAvantgardeAppUserInterface/test_use_case_eifu.py sssssssssssssss [ 44%]
↷ uploading 1,637/1,764 · batch 85 · run total=217 verdict=failedsssss                                                [ 48%]
tests/HSAvantgardeAppUserInterface/test_use_case_emr.py ssssssssssssssss [ 50%]
↷ uploading 1,737/1,905 · batch 87 · run total=248 verdict=failedsssssssssss                                 [ 55%]
tests/HSAvantgardeAppUserInterface/test_use_case_examination.py ssssssss [ 56%]
sssssssssssssssssssssssss                                               [ 59%]
↷ uploading 1,837/2,135 · batch 89 · run total=254 verdict=failed.ss [ 60%]
sss                                                                      [ 60%]
tests/HSAvantgardeAppUserInterface/test_use_case_image_pattern.py ssssss [ 61%]
sssss                                                                   [ 62%]
tests/HSAvantgardeAppUserInterface/test_use_case_licensing.py ssssssssss [ 63%]
sssssssssssssssss                                                       [ 65%]
tests/HSAvantgardeAppUserInterface/test_use_case_password.py sssssss    [ 66%]
tests/HSAvantgardeAppUserInterface/test_use_case_user_statistics.py ssss [ 67%]
ssssssssssssssssssss                                                    [ 69%]
tests/HSAvantgardeAppUserInterface/test_use_case_wlan.py sssssss        [ 70%]
tests/HSAvantgardeAppUserInterface/test_use_case_workflow_gui_touch_screen.py s [ 70%]
sss                                                                      [ 71%]
tests/HSAvantgardeAppUserInterface/test_use_case_zoom_unstick.py sssssss [ 72%]
ss                                                                      [ 72%]
tests/avantgarde-communication-protocol-generator/test_research_api.py s [ 72%]
↷ uploading 1,887/2,135 · batch 90 · run total=266 verdict=failedsssssss                                                              [ 73%]
tests/avantgarde_calibration_applications/test_calibrations_webservices.py s [ 74%]
sssss                                                                   [ 74%]
tests/slit_illumination_application/test_slit_illumination_current_limit.py s [ 74%]
s                                                                        [ 75%]
tests/slit_illumination_application/test_slit_illumination_eeprom.py sss [ 75%]
ssssssssssssssss                                                          [ 77%]
tests/slit_illumination_application/test_slit_illumination_image_pattern.py s [ 77%]
sssssss                                                                  [ 78%]
tests/slit_illumination_application/test_slit_illumination_light_toxicity.py s [ 78%]
```

Read against the code: the four lines before `Building` are the start
lines (`ui.Header`, `ui.Meta`, the `project` and `testrun` events), all
printed before the child starts; uv's and ssh's lines are the command's
stderr; the `↷ uploading` rows are frames of `redrawGen` landing on the
row the command was writing, its characters and its right-edge percentage
continuing after them.

### The lane's reproduction (tmux next-3.6, a detached pane of 83 by 24)

`/home/tobias/.tmp-ci/run-wrapper-logs/repro/` (`repro.sh`, `fakepytest.py`,
`status.py`): a stand-in of pytest's classic output (a line per file,
result characters, the percentage kept at the right edge by a cursor
jump forward and back) and a stand-in status writer on one terminal.

- `r` (today's renderer, `\r` + frame + erase): every row the command
  wrote was REPLACED by a frame; its characters glued after the frames
  (`↷ uploading 100/2,135 · batch 2 · run total=6 verdict=faileds`).
- `footer` (this design's sequences): mid-run, row 24 carried the frame
  and rows 2 and 3 carried the command's lines whole with their
  percentages; in the product's order (the command ends, then the lift and
  the end lines) the four command rows stood intact, the summary and the
  contract followed, the region was the full screen again.
- The arm from the BOTTOM row (the round-1 review's finding, re-verified
  in this lane's harness: `repro/repro-arm.sh`, `repro/arm/`, the log
  `arm/arm-probe.log`): with the screen full and the cursor on row 24
  when the wrapper starts, the arm as first written (no index, no
  cursor-up) wrote every command line over the footer and scrolled
  nothing (row 24 ended as the command's fourth line; the first three
  were nowhere); the arm of D3 (IND, then DECSC, DECSTBM, CUP, EL 2, the
  frame, DECRC, CUU) kept the start lines whole on rows 15 to 18, the
  command's lines in order from row 19 and the frame alone on row 24,
  and from a mid-screen start it opened the command right after the
  start lines (no row wasted). The same probe showed IND keeping the
  column where a line feed under ONLCR resets it (the re-arm on
  SIGWINCH), and the reset of Risks keeping the cursor where the bare
  `\033[r` homes it.

## Goals / non-goals

- Goals: the command's colour stays on a terminal; testo's narration never
  lands in a row the command writes at the default level (`-v`'s per-batch
  lines are a non-goal, below); the footer on an interactive terminal,
  nothing elsewhere (the owner's ruling); silence on a terminal by a flag;
  the pipe and CI modes byte-identical to today; the JSON lane unchanged.
- Non-goals: a pseudo-terminal for the command (below); the footer on
  Windows; `-v`'s lines; `watch`'s and `upload`'s bar.

## Decisions

### D1 The wiring: the terminal itself, per stream (R1)

Each of the child's stdout and stderr is wired to the parent's SAME
stream when that stream is a terminal (`cliTTY(os.Stdout)`,
`cliTTY(os.Stderr)`); otherwise to `newTailWriter` over the parent's
stream through a pipe, exactly as today (`tailWriter.tail` then holds the
tail; an inherited stream holds none, so `captureRunFailure` posts no
global for it). Stdin is inherited as today. `cliTTY` is the package's
char-device law (it counts `/dev/null` as a terminal, pinned by
`TestUploadStatusCliTTYGate`), so it is NOT enough for the wiring: on
`cliTTY` alone a redirect to `/dev/null` (`> /dev/null`, `2> /dev/null`;
`NUL` on Windows, also a character device) would hand the child the null
device directly and drop the tail today's tee keeps for the failed run's
row, against this delta's own law that a file keeps today's wiring. The
wiring's terminal test is `cliTTY` AND a terminal (`TCGETS`/`TIOCGWINSZ`
answered: stdlib only, the shape of `terminalWidth`; `/dev/null` answers
neither); a false negative is impossible (every terminal answers).

Weighed:

| Option | Colour | Tails on a terminal | Cost |
|---|---|---|---|
| A a pseudo-terminal | kept | kept | raw mode on the parent's terminal, restored on every path; Ctrl-C and Ctrl-Z forwarded by the wrapper; the size forwarded on SIGWINCH; a dependency (`creack/pty`, in `go.sum` only) or a per-OS pty of our own; Windows stays on pipes; one saved-cursor slot and the alt-screen to arbitrate; one pty merges stdout and stderr (two ptys reorder the lines); ONLCR puts `\r\n` into the captured tails |
| B the terminal itself | kept | LOST on a terminal | the `storage` law narrows by the terminal case (D7) |
| C a pipe | gone | kept | today's defect |
| D colour forced by the environment | some tools | kept | not universal, rewrites the child's env against the standing law, colours pipes |

B is ruled: the literal standing law, no new terminal state to restore,
Windows included, and no dependency. A is the price of the tails on a
terminal and is a change of its own.

### D2 The default and its gate (R2, R3, R7)

Resolved once, in order, when `run` starts in text mode at the default
level (`cli.ProgressGate` keeps `--format json`, `-q` and `-v` out):

1. `--progress off` (or env `TESTORAMA_PROGRESS=off`): none.
2. stderr is not a terminal (`cliTTY`): none, in today's line mode.
3. under CI (`cli.RunningUnderCI`) unless `--progress on`: none.
4. `TERM` unset or `dumb`: none.
5. the size of stderr unknown, rows under 10 or columns under 20: none.
6. otherwise: the footer.

The flag's help on `run`, its exact words: `upload status while the
command runs: auto (a fixed footer row on an interactive terminal, not CI — pipes, files and CI print nothing while it runs), on (the footer even under CI), off (nothing while it runs; the start lines, the summary and the exit contract stay; env TESTORAMA_PROGRESS)`.

### D3 The footer's protocol (R4)

- ARM, before the child starts, in ONE write: index (IND, `ESC D`: at the
  bottom of a full screen it scrolls the start lines up one row,
  mid-screen it moves the cursor down one blank row, and it never touches
  the column, unlike a line feed under ONLCR), save cursor (DECSC), set
  the scroll region to rows 1 to H-1 (DECSTBM; it homes the cursor),
  address row H (CUP), erase it (EL 2), write the waiting frame, restore
  the cursor (DECRC), cursor up one row (CUU): the command's output opens
  on the blank row above the footer, INSIDE the region, whether the
  cursor stood mid-screen or on the bottom row when the wrapper started
  (a used terminal: the prompt at the bottom, the start lines just
  scrolled). Without the index and the cursor-up a command that starts on
  the bottom row writes every line over the footer and never scrolls (an
  index below the region at the screen's bottom neither scrolls nor
  moves): verified in this review in tmux next-3.6, 83 by 24, the arm as
  first written against the arm above
  (`/home/tobias/.tmp-ci/spec-review-run-wrapper-logs/probe-arm.sh`).
  The waiting frame, its exact words: `↷ waiting for results`.
- REPAINT when a batch or a tus file lands (never on a clock; identical
  frames skipped; at most one per `uploadFrameEvery`, today's throttle):
  save cursor, address row H, erase it, write `frame(false)`, restore.
  The frame is fitted to the width by the bar's rule (`fitLocked`):
  segments drop from the right, then an ellipsis; a wrapped footer row
  would break the last-row law.
- A line of narration during the run (D4) replaces the frame the same way.
- The footer stays armed through the tail flush; it is LIFTED at the
  finish (before the first end line), and on every other exit path by a
  deferred lift that runs before any error line: save cursor, reset the
  region (DECSTBM with no arguments), address the row the frame was last
  written to, erase it, restore the cursor. The lift is idempotent.
- SIGWINCH: the size is read again; the footer is lifted with the height
  it was armed with and armed again (the same write: IND, DECSC, DECSTBM
  1..H-1, CUP H, EL 2, frame, DECRC, CUU) with the new one when D2 still
  says footer; nothing else is cleared on a resize.
- Never: the cursor hidden, the termios touched, the alternate screen,
  a byte on stdout. The terminal state the footer owns is the scroll
  region and the one saved-cursor slot (left holding the command's last
  position: harmless to a program that saves its own).
- A stand-in run showed the protocol as designed in tmux's VT model
  (Evidence). Setting the region moves the cursor to the home position
  in tmux and, by the VT510 manual's DECSTBM entry, in the terminals that
  follow it; because terminals may differ here, every region write sits
  between DECSC and DECRC, which restores the command's cursor either way.

### D4 Narration during the run (R5)

On a terminal, between the child's start and its exit, testo writes
nothing into the scrolling rows: under the footer a `warn`, `queue`,
`error`, `notice`, `discovery` or `signal` line takes the footer row
(the latest one stays until the next frame); under none it is held. In
both, every such line prints as an ordinary line after the lift, before
the summary. Off a terminal the lines print immediately, as today.

### D5 The end of the run (R6)

After the child exits: the lift; then a line feed (the first end line
opens on a fresh row); then the held lines; then today's end lines in
today's order and bytes: the summary (`frame(true)` on a terminal; the
`uploaded N files in B batches` line off a terminal), the `finish` and
`exit` event lines, the contract line.

### D6 The `\r` redraw retired for `run` (R10)

`redrawGen`'s paint and `clearLocked`'s lift serve `run` alone (`pg.status`
is set by `run` only); they are removed with the TTY branch they belong
to. `frame`, the throttle, `route`'s consumption and the off-terminal
finish line stay. `watch` and `upload` render through `cli.ProgressBar`
and are untouched.

### D7 The capture on a terminal (R8)

`captureRunFailure` posts the error row always; a stdout or stderr row
only for a stream wired through the wrapper. The failed run's row on a
terminal loses its stdout and stderr globals and keeps the exit-code
error; a pipe, a file or CI keeps both.

### D8 The harness (R11)

- `internal/testutil/term`: a test-only pty opener (per-GOOS: Linux
  `/dev/ptmx` with `TIOCSPTLCK` and `TIOCGPTN`; darwin `/dev/ptmx` with
  `TIOCPTYGNAME`, `TIOCPTYGRANT`, `TIOCPTYUNLK`; the constants and the
  ioctl helpers are in `golang.org/x/sys/unix` today) and a screen model.
- The screen model keeps rows, the cursor, the scroll region and the
  saved cursor; it interprets printables with the last-column rule, CR,
  LF (scrolling the region on its last row), BS, SGR (recorded, not
  rendered), CUP, CUB, CUF, EL, IND, CUU, DECSTBM (homing the cursor)
  and DECSC/DECRC; any other sequence FAILS the test naming it.
- The stand-in command, `scripts/run-terminal-standin.py`: pytest's
  classic output, colour when its stdout is a terminal, a sentinel line
  at its start and its end, a `*-result.json` written every few lines so
  batches land during the run. One file serves the tests and D9.

### D9 The evidence pair (R12)

`scripts/run-terminal-pair.sh <before|after> <clone> <port>`: the log
opens with the commit; the thin client is built in the clone under the
compile slot; a scratch server serves (sqlite under the logs dir, auth
none, `setsid nohup … < /dev/null &`, the pid recorded, the wait ending
on `/healthz`); the client runs INSIDE a detached tmux pane of 83 by 24
(a real pty of that size, the lane's repro's shape), wrapping the
stand-in with the upload flags the e2e seeds use; `tmux pipe-pane -O`
tees the pane's raw bytes to a file, kept and rendered with every escape
shown; `capture-pane` shoots the screen mid-run and at the end, paced by
the live run (a byte replay into a pane cannot be paced for a mid-run
shot); each side is shot in two stages, the cursor on the first row (a
fresh pane) and on the last row (the pane filled first: a used terminal;
D3's arm from the bottom row); the server stops by its pid. The manifest
names the side, the commit, the files and each sha256. The before side is
a clone at the base on `main`; the after, the reviewed tip. A
real-terminal screenshot pair (mid-run and end) is shot by the reviewer
where a terminal can be had and named in the manifest.

## Risks

- A wrapper killed with SIGKILL leaves the region set (the last row
  frozen). Unavoidable for any scroll-region renderer; the docs name the
  reset: `printf '\0337\033[r\0338'` (the cursor saved, the region reset,
  the cursor restored: the next prompt opens where the reader stands; the
  bare `\033[r` also homes the cursor to the top row, DECSTBM's own
  effect, verified in this lane's tmux), and `reset` where a clean screen
  is wanted.
- The pending-wrap edge: a repaint landing between a command's
  last-column write and its wrap loses the wrap (DECRC clears the
  pending-wrap flag in xterm-class terminals): one column, rare (pytest
  keeps its percentage one column short of the edge in the owner's
  transcript); the pair looks for it (D9) and the handoff names what it
  saw.
- A command that drives the screen (the alternate screen, absolute
  addressing) fights the footer: outside the contract, the docs say so
  and name `--progress off`. Test runners in their run mode print
  sequentially.
- The saved-cursor slot is shared with the command: a command that uses
  DECSC/DECRC itself is the same out-of-contract class.
- Terminals differ on DECSTBM across a resize: the lift-then-arm of D3
  never clears a row it did not address.
- The one blank row before the summary (D5): accepted in R6.

## Compatibility

The pipe, file and CI modes keep today's bytes (a golden from the base
commit pins them); `--format json`, `-q`, `-v` and above are unchanged;
`watch` and `upload` are unchanged; the exit contract and the signal
contract are unchanged (stdin, the process group and the terminal's own
ISIG are inherited as today).

## The zone and the order of work

The zone is the proposal's list. Order: the wiring (D1) with its pty pins;
the flag (D2); the renderer (D3 to D6) with the screen model (D8); the
docs; the golden and the pipe pin; the recipe (D9); the gates; the pair.
