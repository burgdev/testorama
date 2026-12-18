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

`testo watch` is the same watching without wrapping a command
(fsnotify plus polling, settle windows, debounced batches,
heartbeats, an offline journal that survives outages; re-running it
drains the journal). `testo upload` ships a finished directory as one
streaming batch (`--report-url` adds an external report link).

## Upload progress on a terminal

`watch` and `upload` render a progress bar when they talk to a
terminal: files discovered, bytes scanned, then one redrawing line —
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
  global error, the command's output tails become the run's
  stdout/stderr globals.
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
  (today `v0.1.0-alpha.3`):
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
