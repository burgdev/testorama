#!/usr/bin/env python3
"""run-terminal-standin.py — the wrapped command's stand-in (openspec
fix-run-wrapper-terminal-and-status, design D8): pytest's CLASSIC output,
slowly, so a second writer (the wrapper's status) lands on its rows.

    run-terminal-standin.py RESULTS_DIR [options]

What it prints, on stdout (each file line opens its own row, as
pytest's does; the end sentinel opens the row after the last result
character):

    >>> stand-in start red
    tests/system/test_filesystem.py .sssssss                               [  1%]
    tests/system/test_system_tasks.py s.ssssss                             [  2%]
    ...
    >>> stand-in end

a line per file, result characters one by one, the percentage kept at the
right edge by a cursor jump forward and a jump back (CUB), as pytest's
classic renderer does. The start line carries one red word (SGR 31) and
every file name one green word (SGR 32) WHEN stdout is a terminal — a
pipe gets plain text, which is how the colour pin tells the wirings
apart. One `*-result.json` lands in RESULTS_DIR every --results-every
file lines so batches land while the command runs.

Options:
    --lines N            file lines to print (default 40)
    --delay S            seconds between result characters (default 0.08)
    --cols C             the terminal's width for the right-edge percentage
                         (default 83; --cols 0 guesses it from the tty)
    --results-every N    one result file every N file lines (default 3)
    --results-from N     no result file before file line N (default 1)
    --pause-after N      after file line N: touch --marker-dir/paused and
                         wait until --until exists (default: no pause)
    --marker-dir DIR     where the pause marker lands (default: os.TempDir())
    --until FILE         the file the pause waits for
    --no-final-newline   the end sentinel is the last byte: no line feed
    --exit N             the exit code (default 0)
    --stderr-text S      written to stderr at the start and again at the end
    --edge-probe         instead of the file lines: one row written TO the last
                         column (the terminal's wrap pending), a sleep of
                         --delay seconds during which a batch may land, then
                         WRAP and the end sentinel — the pending-wrap edge of
                         design.md's Risks (a repaint between the two clears
                         the wrap in xterm-class terminals; WRAP then lands
                         on the same row instead of the next)
    --ignore-signals     SIGINT and SIGTERM change nothing (the run goes on);
                         otherwise they end the command with 128+signal and
                         no end sentinel, as a killed command leaves none
"""
import os
import signal
import sys
import time
import uuid

FILES = [
    "tests/system/test_filesystem.py",
    "tests/system/test_system_tasks.py",
    "tests/HSAvantgardeAppHeadDetection/test_head_detection_eeprom.py",
    "tests/HSAvantgardeAppImagePipeline/test_image_pipeline_eeprom.py",
    "tests/HSAvantgardeAppImagePipeline/test_image_pipeline_webservice.py",
    "tests/HSAvantgardeAppInstrumentBase/test_instrumentbase_eeprom.py",
    "tests/HSAvantgardeAppJoystick/test_joystick_eeprom.py",
    "tests/avantgarde_calibration_applications/test_calibrations_webservices.py",
]
TOTAL = 781  # the owner's transcript: 781 selected


def arg(name, default):
    if name in sys.argv:
        return sys.argv[sys.argv.index(name) + 1]
    return default


def flag(name):
    return name in sys.argv


def out(s):
    sys.stdout.write(s)
    sys.stdout.flush()


def write_result(results_dir, n):
    now = int(time.time() * 1000)
    name = FILES[(n - 1) % len(FILES)]
    path = os.path.join(results_dir, "%s-result.json" % uuid.uuid4())
    body = ('{"uuid":"%s","name":"stand-in %d","fullName":"stand-in.%d",'
            '"status":"passed","stage":"finished","start":%d,"stop":%d,"labels":[{"name":"file","value":"%s"}]}'
            % (uuid.uuid4(), n, n, now, now + 10, name))
    tmp = path + ".tmp"
    with open(tmp, "w") as f:
        f.write(body)
    os.rename(tmp, path)


def edge_probe(cols, delay, every, results_dir, final_newline, stderr_text,
               want_exit):
    """The pending-wrap edge: a row written to the last column, a pause,
    then WRAP. A terminal whose wrap flag survived the pause puts WRAP
    on the next row; one whose flag a repaint cleared puts it on the
    same row, over the last column."""
    for i in range(3):
        write_result(results_dir, i + 1)
    out("\nedge " + "x" * (cols - 6))  # a row from column 1
    out("E")  # the last column: the wrap is pending
    if delay:
        time.sleep(delay)
    out("WRAP")
    out("\n>>> stand-in end\n" if final_newline else "\n>>> stand-in end")
    if stderr_text:
        sys.stderr.write(stderr_text + "\n")
        sys.stderr.flush()
    return want_exit


def main():
    if len(sys.argv) < 2:
        sys.stderr.write(__doc__)
        return 2
    results_dir = sys.argv[1]
    lines = int(arg("--lines", "40"))
    delay = float(arg("--delay", "0.08"))
    cols = int(arg("--cols", "83"))
    every = int(arg("--results-every", "3"))
    results_from = int(arg("--results-from", "1"))
    pause_after = int(arg("--pause-after", "0"))
    marker_dir = arg("--marker-dir", os.environ.get("TMPDIR") or "/tmp")
    until = arg("--until", "")
    final_newline = not flag("--no-final-newline")
    want_exit = int(arg("--exit", "0"))
    stderr_text = arg("--stderr-text", "")

    tty = sys.stdout.isatty()
    if cols <= 0:
        try:
            cols = os.getterminalsize(sys.stdout.fileno()).columns
        except Exception:
            cols = 80
    if flag("--ignore-signals"):
        signal.signal(signal.SIGINT, signal.SIG_IGN)
        signal.signal(signal.SIGTERM, signal.SIG_IGN)
    else:
        def die(signum, _frame):
            # A killed command: no end sentinel, 128+signal.
            sys.stdout.flush()
            sys.exit(128 + signum)
        signal.signal(signal.SIGINT, die)
        signal.signal(signal.SIGTERM, die)

    os.makedirs(results_dir, exist_ok=True)
    red = "\x1b[31mred\x1b[0m" if tty else "red"
    green_open, green_close = ("\x1b[32m", "\x1b[0m") if tty else ("", "")
    if stderr_text:
        sys.stderr.write(stderr_text + "\n")
        sys.stderr.flush()
    out(">>> stand-in start %s" % red)  # each file line opens its own row

    if flag("--edge-probe"):
        return edge_probe(cols, delay, every, results_dir, final_newline,
                          stderr_text, want_exit)

    n = 0  # result characters so far
    for i in range(1, lines + 1):
        name = FILES[(i - 1) % len(FILES)]
        out("\n%s%s%s " % (green_open, name, green_close))
        col = len(name) + 1
        for _ in range(8):
            out("." if n % 9 == 0 else "s")
            col += 1
            n += 1
            msg = "[%3d%%]" % (100 * n // TOTAL)
            # pytest keeps its percentage one column short of the edge
            # (the owner's transcript); so does the stand-in.
            spaces = cols - len(msg) - col - 1
            if spaces > 0:
                out(" " * spaces + msg)
                out("\x1b[%dD" % (spaces + len(msg)))
            if delay:
                time.sleep(delay)
        if every > 0 and i >= results_from and i % every == 0:
            write_result(results_dir, i)
        if pause_after and i == pause_after:
            with open(os.path.join(marker_dir, "paused"), "w") as f:
                f.write("paused after line %d\n" % i)
            while until and not os.path.exists(until):
                time.sleep(0.05)
    out("\n>>> stand-in end\n" if final_newline else "\n>>> stand-in end")
    if stderr_text:
        sys.stderr.write(stderr_text + "\n")
        sys.stderr.flush()
    return want_exit


if __name__ == "__main__":
    sys.exit(main())
