# CLI

The `testorama` binary (its `testo` alias runs the same thing:
`alias testo=testorama` in your shell, or rename/symlink the binary in
CI; the [Quick start](../quick-start.md) shows the one-liner) wraps
test commands, reads the API for humans, and carries the ops surface.
The CI family is flat on purpose: `testo run` is the primary entry.

```console
$ testo run -a http://testorama:8080 -p acme -R "ci#42" -d allure-results -- uv run pytest
$ testo run -- npm test        # zero-config: project + results dir discovered
```

The full command and flag surface is generated into the
[CLI reference](../reference/cli.md); this page covers the ways you
send results through.

## Log in once

Interactive commands need no `--api-key` per call: `testo login`
prompts for server, login and password, exchanges the password for a
session token, and stores URL plus token (never the password) in
`~/.config/testorama/cli.json`. Every command then resolves its
connection as flag > env > `[cli]` settings > stored login, and a
stored token only travels to its own server. `testo whoami` shows who
you are and through which credential; `testo logout` revokes.
`testo login --pat NAME` stores a personal access token instead of a
30-day session. On auth-mode-none servers there is nothing to log
into; CI keeps using `TESTORAMA_API_KEY`.

## `testo run`

The Allure TestOps `allurectl watch` shape: create a test run, watch
the results directory with live uploads while the command runs,
finish the test run with the command's exit code and duration as run
properties (`ci.exit_code`, `ci.duration_ms`).

- The wrapped command is opaque (uv, npm, make, a script) and its
  environment is never touched. `testo run` **exits with the wrapped
  command's exit code**, so CI gates on the suite. Signals are
  forwarded; a second signal aborts the graceful wait.
- **Zero-config**: without `-p`, the project resolves from flags,
  env, `[cli] project` in `testorama.toml`, the git repo name, or the
  working directory. Without `-d`, the child starts immediately and
  `run` watches for a directory receiving fresh result files at any
  depth (stale directories never win). The output always names what
  was discovered and where it came from.
- A CI **retry reusing the same ref** appends to the existing run;
  the re-uploaded `environment.properties` supersedes attempt one's.
- **Identical re-uploads never multiply results**: a file whose exact
  bytes already landed in the same test run is skipped and reported as
  `deduped` in the batch response (`imported N, deduped M` on the
  outcome line), whatever its filename. That includes a file's OLD
  bytes re-uploaded after a replacement: the newer version stays
  current (a re-upload never rolls content back), and the old bytes
  report `deduped` because they already landed once. Changed content
  (a real retry re-ran the test) still lands and renders as a retry.
  Runs multiplied by older deployments collapse with
  `testorama admin repair upload-duplicates` (see
  [the upgrade guide](../self-hosting/upgrade.md#collapse-upload-multiplied-runs)).
- `--format json` prints one event object per line (`test run`,
  `batch`, `tus`, `finish`, `exit`) for CI logging.
- **The wrapped command keeps its terminal**: on an interactive
  terminal its stdout and stderr are the terminal itself (its colour
  stays), and `run`'s upload status is a fixed footer row on the last
  row that never touches the command's rows; `--progress auto|on|off`
  (env `TESTORAMA_PROGRESS`) silences it. See [Wrapping a command that
  prints its own progress](#wrapping-a-command-that-prints-its-own-progress).

`testo watch` is the same watching without wrapping a command
(fsnotify plus polling, settle windows, debounced batches,
heartbeats, an offline journal that survives outages; re-running it
drains the journal). `testo upload` ships a finished directory as one
streaming batch (`--report-url` adds an external report link).

### Slow storage

`--batch-files` (default `50`) is the **ceiling** of an adaptive live
batch size: `testo run` and `testo watch` start at 50 files, double
after two consecutive batches the server answered within two seconds,
and never exceed the ceiling — so at the default the size stays at
50; pass a larger `--batch-files` (for example `500`) to let it grow.
When the server answers `429 storage-slow` (the object storage is slow
or saturated) the agent does not re-send
the batch: the files return to the head of the queue, the size halves
(down to 10), the next flush waits the server's `Retry-After`, and the
run prints **one** line, `testorama run: the storage is slow; waiting
2s and sending smaller batches` — on a terminal with the upload footer
engaged the line takes the footer row while the wrapped command runs and
prints again once it exits, so it never lands in a row the command is
writing (`--format json` gains a `throttled` event carrying `retryAfter`
and the new `batchFiles`; in text mode that event prints at `-v`). Other retryable
answers (a `503 storage-busy`, a network error) re-send the same body
after a jittered backoff raised to the `Retry-After`. `--timeout`
(default 60 s) is unchanged: an accepted batch finishes on the server
even when its request is abandoned, and the re-send converges (every
file answers `noop`). At a low arrival rate the lever for bigger batches
is `--batch-wait` (default 2 s, the oldest pending file's max age) and
`--debounce` (default 500 ms), not the ceiling. See
[Slow storage](../self-hosting/database-storage.md#slow-storage).

The last flush, the one that empties the queues (`testo run`'s after the
wrapped command, the watcher's at shutdown, and `testo watch --once`),
posts nothing while such a wait stands, the offline journal's batches
included: it waits first, for at most 90 s (`--once` counts its waits
alone, not the time it spends uploading). A wait that would outlast that
ends the flush with one line, `testorama run: the storage is still slow;
12 files were not sent` (`testorama watch:` for a watch), and the files
stay in the results directory. `testo run` then finishes the test run and
exits with the command's code; the watcher's shutdown finishes as usual;
`testo watch --once` exits non-zero **without** finishing the test run, so
running it again sends the rest.

## Upload progress on a terminal

`watch` and `upload` render a progress bar when they talk to a
terminal, and `run` draws its status as a fixed footer row beside the
wrapped command's output (the next section): for `watch` and `upload`
the bar is files discovered, bytes scanned, then one redrawing line —
`↷ uploading 96.4/108.2 MiB · 1,178/1,234 files · 34s · 2.8 MiB/s` —
resolving into a summary and the run's report link at the finish.
Streams with unknown totals (live `watch`) degrade to a spinner with
cumulative counters instead of inventing denominators. The bar is
monochrome ANSI, no dependencies, and works in the thin client too.

Everything else keeps today's bytes: pipes, redirects and CI runners
never see the bar (the JSON event stream and the piped line output
are byte-identical with and without it — the examples recipes'
`--format json > run.jsonl` redirect relies on that). `--progress
auto|on|off` (default `auto`, env `TESTORAMA_PROGRESS`) overrides:
`on` forces the bar past the terminal checks — never past `--format
json` or `-q`; `off` disables it. CI runners that attach a pty are
detected by their environment (`CI`, `GITHUB_ACTIONS`, …) and stay
bar-free.

## Wrapping a command that prints its own progress

`testo run -- <command>` hands the wrapped command the terminal it was
given. On an interactive terminal the command's stdout and stderr are
the terminal itself, so the command sees a terminal and keeps whatever
its own policy draws on one — pytest's colour, uv's progress, a
runner's percentages. A stream you pipe or redirect (`| tee`, `>
build.log`, a CI runner without a pty) stays a pipe through `run`: the
command's bytes stream through unchanged, and whether that stream
carries colour is the command's own call (most tools turn it off on a
pipe, as they always did).

While the command runs, `run`'s upload status is a **fixed footer row**
on the terminal's last row. The command's rows are never touched: the
footer sits inside a scroll region of the rows above it, changes only
when a batch or a resumable upload lands (no animation), carries
`↷ waiting for results` until the first batch, shrinks to the
terminal's width, follows a resize, and is lifted when the run ends —
on every exit path, a forwarded signal included. Lines `run` would
print meanwhile (a warning, an offline-journal notice, the signal
notice) take the footer row until the next batch lands and print again
as ordinary lines once the command has exited, before the summary. The
summary, the finish and exit lines and the exit-contract line open on
a fresh row.

**Nothing prints elsewhere while the command runs.** A pipe, a file
and CI keep the line mode they always had: the start lines, one
`uploaded N files in B batches` summary and the exit contract — the
owner's ruling of Dec 22 ("Footer only in an interactive terminal,
otherwise no output"): no per-batch lines, no frames. On a terminal
the footer falls back to that same silence, with the end lines still
printed, wherever it cannot be drawn:

- `TERM` unset or `dumb`;
- a terminal with fewer than 10 rows or 20 columns, or a size that
  cannot be read (a pty nobody sized);
- CI with a pty attached (detected by the environment: `CI`,
  `GITHUB_ACTIONS`, `GITLAB_CI`, …) — `--progress on` draws the footer
  there;
- Windows (no size query and no `TERM` there today; the command keeps
  the console and its colour regardless);
- `--progress off`, `-q` or `-v` (below), or `--format json`.

`--progress auto|on|off` (default `auto`, env `TESTORAMA_PROGRESS`) is
the grammar `watch` and `upload` carry, with one difference on `run`:
`off` prints nothing while the command runs on any stream (the start
lines, the summary and the exit contract stay); `on` forces past the
CI check alone and **never onto a non-terminal** — a scroll region in
a file is not a degraded bar — whereas `watch` and `upload` take `on`
past their terminal checks. `-q` drops the start lines with the
footer (warnings, errors and the contract lines stay); `-v` and above
print testo's per-batch lines as the command runs, so they interleave
with its output — the footer is the default level's rendering.

Two more things change with the wiring:

- **The failure capture narrows on a terminal.** A non-zero exit
  always becomes the run's error global. The stdout and stderr tails
  become the run's globals only for a stream that flows through `run`
  (a pipe, a file, a CI runner without a pty) — byte for byte as
  before. On a terminal, where the streams are the terminal itself,
  `run` holds no copy: the failed run's capture is the exit-code error
  alone. Redirect a stream (`2> run.err`) to keep that stream's tail.
- **A command with a screen of its own runs with `--progress off`.**
  A tool that enters the alternate screen or addresses the cursor
  absolutely (a TUI, a watch mode) is outside the footer's contract.

If `run` itself is killed (`kill -9`, a crash) the footer's scroll
region stays set: the last row stays frozen until the next prompt
resets it. One line restores the terminal where the cursor stands:

```console
$ printf '\0337\033[r\0338'
```

(the cursor saved, the region reset, the cursor restored); `reset`
where a clean screen is wanted.

## Landing a new project in a space

A first push can mint its project, and a project belongs to a space.
The push decides it once, at mint (an existing project never moves):

- an explicit choice wins: `--space <slug-or-id>` on `run`, `watch`
  and `upload` (env `TESTORAMA_SPACE`), or the raw-API carriers: the
  `X-Space` header, `?space=` or the `space` form field on the batch
  upload, the `space` field on the create-testrun body. The reserved
  segment `general` is the explicit ungrouped choice.
- else, if the pushing identity (the logged-in user, or a personal
  token's owner) belongs to exactly one space, that space is the
  default.
- an identity with several spaces and no explicit choice gets a
  clear 400 naming them: a space needs to be defined when pushing
  test results; name one with `--space`.
- pushes with no identity to resolve (CI keys, auth-mode none) keep
  landing ungrouped; assign the project in the settings afterwards.

A wrong or foreign space segment is a 400 naming what was sent.

## Resumable large artifacts (tus)

Files above `--tus-threshold` (default 10 MB, `0` disables) leave the
batch upload and go through the tus resumable protocol: byte-level
resume across retries, restarts and kills, verified end-to-end by
sha256. A killed `testo` re-run continues at the server's offset;
confirmed bytes are never re-sent. Smaller files stay on the batch
POST, so the common case needs nothing new. Long transfers heartbeat
on the side so the server does not auto-finish a slow run mid-flight.

Upload the results directory as a whole: result JSONs land before big
artifacts, and attachment linkage resolves against declared
attachments of the run's results.

## Run-level globals

A suite that crashes before or after its tests loses its crash
context at the per-result level. Run globals fix that: global errors,
capped stdout/stderr, and global attachments live on the run and
surface in the web run page, the TUI and the API.

- `testo run` captures automatically: a non-zero exit becomes a
  global error, and each output tail becomes the run's stdout/stderr
  global when that stream flows through `run` (a pipe, a file, CI);
  on a terminal the streams are the terminal itself and the capture is
  the error alone ([the wiring](#wrapping-a-command-that-prints-its-own-progress)).
- `testo upload --global-error 'msg'` / `--global-stdout FILE` /
  `--global-stderr FILE` register them explicitly, no results dir
  needed (a crash-only mode).
- Any `*-globals.json` in an uploaded directory (the Allure 3
  convention) is parsed for errors and attachments.

## The thin client and the bash fallback

- **`testo-client`** (~8 MB vs ~67 MB; the fat binary embeds the
  report viewer and web UI and grows with them) carries exactly `run`,
  `watch` and `upload`, same flags and exit codes, built plain for CI
  logs. Both binaries ship in every release — a prerelease is a GitHub
  prerelease, marked pre-release and never `latest`. Each platform is its
  own archive, named `<binary>_<version>_<Os>_<arch>` with `<version>` the
  tag without its `v`:
  `testo-client_<version>_Linux_x86_64.tar.gz`,
  `testo-client_<version>_Linux_arm64.tar.gz`,
  `testo-client_<version>_Darwin_x86_64.tar.gz`,
  `testo-client_<version>_Darwin_arm64.tar.gz` and
  `testo-client_<version>_Windows_x86_64.zip`, beside the five
  `testorama_<version>_…` archives and `checksums.txt`. Download by tag
  (today `v0.1.0-alpha.5`):
  `https://github.com/burgdev/testorama/releases/download/v<version>/testo-client_<version>_Linux_x86_64.tar.gz`.
  The client also ships as the image
  `ghcr.io/burgdev/testorama-client:<tag>` — the binary inside is
  `testo-client`; [CI](ci.md) shows it as a job image.
- **`scripts/testo.sh`** is the no-binary escape hatch: bash plus
  curl-or-wget and zip, `upload` or `watch` mode, all config via
  environment variables. Safe to re-run (the server's idempotency is
  the safety). See [CI](ci.md) for recipes; it is batch-only, so use
  the real client for multi-GB artifacts.

## Reading results

`testo test runs`, `testo test cases`, `testo test results`,
`testo defect`, `testo triage` read the API with aligned tables or
verbatim JSON (`-j`); filters are the same RSQL grammar the web UI's
filter bar produces (see [Query language](../reference/query-language.md)).
Non-TTY output is plain and greppable; `NO_COLOR` is
byte-identical to a pipe, safe to assert in scripts.
