# cli Specification

## Purpose

The testo command line: the verb-grouped surface, structured logging, git context capture, run autodiscovery, thin-client and streaming uploads, and the watch agent.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `cli-logging` — 4 requirements — structured logging, colored output, the verbosity grammar
- `thin-client` — 4 requirements — the thin client binary and chunked directory uploads
- `streaming-import` — 4 requirements — streaming batches and the testo upload lease handshake — secondary: the server half serves ingest
- `cli-git-capture` — 3 requirements — CI and git context capture without spawns
- `run-autodiscovery` — 3 requirements — project autodiscovery and results-dir latching
- `watch-cli` — 2 requirements — the live agent and the shared-volume watcher
- `cli-restructure` — 1 requirement — verb-grouped commands with two-level help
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

### Requirement: Thin client binary

The repo MUST ship a `testo-client` binary that registers only the
run/watch/upload/version/help commands with IDENTICAL flags, exit codes,
and `--` semantics to the fat binary, and MUST NOT compile in the
server, charm, mcp, or query/triage surfaces. Command implementations
MUST live in one importable package shared by both binaries (no
duplication); styled output MUST be a build-tag overlay so the thin
build contains no charm packages.

#### Scenario: CI uploads with the thin client

- **WHEN** `testo-client upload …` runs in CI
- **THEN** behavior and flags match `testorama upload` exactly and the
  binary contains none of the server/report/charm packages

#### Scenario: Fat binary unchanged

- **WHEN** `testorama --help` runs after the restructure
- **THEN** the command surface is identical to before

#### Scenario: Size budget

- **WHEN** the thin client is built with release flags
- **THEN** it is under 10 MB (target ~5 MB)

### Requirement: Chunked directory uploads

The CLI's `--results-dir` upload lane SHALL split large result sets
into bounded chunks uploaded as separate batches against the SAME
testrun: `--chunk-files` (default 5,000 files; env
TESTORAMA_CHUNK_FILES) and `--chunk-bytes` (default 20mb of
uncompressed file bytes; env TESTORAMA_CHUNK_BYTES), whichever bound
trips first; `--chunk-files 0` restores the classic single-batch lane.
Chunk composition keeps each result file in the same chunk as the
attachment files it references (the server's same-batch blob-plane
classification: one copy of the bytes, no registry mirror rows); an
attachment referenced by several results rides the first referencing
result's chunk. A result set that fits one chunk uploads exactly as
the classic lane did — one POST, zero wire change.

#### Scenario: A large directory uploads in bounded chunks

- **WHEN** a results directory exceeds a chunk bound and the upload
  runs with default flags
- **THEN** each chunk POSTs as its own batch, every chunk but the last
  carries `?live=1`, and the run finishes when the final chunk lands

#### Scenario: Result and attachment stay together

- **WHEN** a result JSON references attachment files present in the
  directory
- **THEN** they ride the same chunk; chunks partition the directory
  with no file posted twice

#### Scenario: A one-chunk directory is unchanged

- **WHEN** the result set fits within both bounds
- **THEN** the upload performs exactly one batch POST with the classic
  finish semantics

### Requirement: Chunked uploads resume after interruption

A re-run of a chunked upload against the same testrun ref SHALL resume:
the CLI probes the run's landed content hashes first and skips those
files — already-committed chunks are never re-POSTed (no new
upload_files shadow rows for landed work), and only the remaining
chunks transmit. A full resume (nothing left to send) still leaves the
ref's run existing and finished (the zero-batch explicit finish).
Servers without the probe endpoint degrade to the idempotent full
re-POST.

#### Scenario: Kill mid-upload, re-run

- **WHEN** an upload is interrupted after some chunks committed, and
  the same command runs again
- **THEN** the re-run skips the committed chunks' files, lands the
  remaining chunks, and the run finishes with one result set (no
  duplicated results, no shadow-row multiplier)

#### Scenario: Everything already landed

- **WHEN** a re-run finds every file's hash already landed
- **THEN** nothing is POSTed and the run resolves + finishes
  explicitly — the command exits 0

#### Scenario: The tus lane's small files chunk too

- **WHEN** big files route to tus and the remaining small files exceed
  a chunk bound
- **THEN** the small-file batches post as bounded chunks against the
  testrun-scoped lane (never auto-finishing; the tus lane's explicit
  finish owns the lifecycle)

### Requirement: The response cap scales with the batch the client posted
The shared API client's bounded-read guarantee (an explicit error on oversized responses, never silent truncation) SHALL
hold, but the cap SHALL be per-client configurable, and the CLI upload lanes SHALL size it
to the batch they just posted: a batch POST ack carries one per-file outcome per uploaded
file, so the cap for that call is the default plus a per-file budget. A committed batch must
never report upload failure because its own ack exceeded a fixed 4 MiB default — the false
failure that made CI go red on landed data and triggered full re-POSTs (the upload_files
shadow-row multiplier).

#### Scenario: A 56k-file batch ack reads through
- **WHEN** the CLI posts a 56,250-file batch and the server answers 200
  with ~56k per-file outcomes (~10 MiB)
- **THEN** the client reads the ack in full (cap sized to the batch),
  the upload exits 0, and the retry loop never re-POSTs the committed
  batch

#### Scenario: The bounded-read guarantee survives
- **WHEN** any response exceeds the client's configured cap
- **THEN** the read fails with the explicit cap error naming the limit
  — never silently truncated bytes

### Requirement: Preflight sizing (best-effort, transport-aware)
After classification and BEFORE fetching any body, the import MUST
report what the transport can know: zip archives (one HEAD for total
bytes — the bytes cap decided instantly; file count via a Range-fetched
central directory when the server supports ranges), Apache-style
listings (exact count and size sum), nginx-style bare listings (exact
count, sizes unknown), static reports (approximate count from the
report's own index, marked ~), tar.gz (total from HEAD; count only by
streaming). Estimates MUST be marked; the mid-stream caps always remain
as the backstop; refusal when over MUST carry the projected numbers —
unless the operator's explicit --max-* overrides accommodate them.

Listing estimates MUST count through every listable page: a subtree
whose page will not list is skipped and named in the notes, the rest
of the tree is still counted, and a partial walk NEVER claims
exactness. Static-report estimates MUST account for attachments by
bounded sampling: a few index-listed case files are read (each capped
at a listing page's budget) and their attachment density extrapolated,
marked ~, with the sampling evidence in the notes — never a case-only
denominator that hides an order of magnitude of attachment files.

#### Scenario: Oversized source fails before download

- **WHEN** a source projects over the file-count cap
- **THEN** the import refuses with projected numbers and zero body
  bytes fetched

#### Scenario: One unlistable subtree does not freeze the count

- **WHEN** a listing tree's walk hits a subdirectory whose page is
  not a parseable listing
- **THEN** the estimate keeps counting every other page, marks the
  count approximate (~) and names the skipped subtree count in its
  notes

#### Scenario: Static report projects attachments

- **WHEN** a static-host report's index names cases whose bodies
  reference attachments
- **THEN** the estimate samples a bounded set of cases, extrapolates
  the attachment files into an ~-marked projection, and carries the
  sampling evidence in its notes

### Requirement: Streaming batches with bounded disk

The import MUST upload in batches (N files / M MiB), deleting each
spooled chunk after its batch commits; attachments over the tus
threshold MUST ride the tus lane. Each batch commit fires the normal
SSE events, so the run grows live in the UI; the run finishes when the
last batch commits.

#### Scenario: Multi-GB import stays bounded

- **WHEN** a 4 GiB source imports with 64 MiB batches
- **THEN** spool disk never exceeds one batch and the UI shows results
  arriving during the upload

### Requirement: Resumable imports

The import MUST keep a journal of fetched/uploaded files keyed by
source; re-running the same import skips completed files and refetches
only the remainder, and a fully-completed re-run no-ops (idempotent).

#### Scenario: Interrupt and resume

- **WHEN** an import is interrupted mid-way and re-run
- **THEN** only the not-yet-uploaded remainder is fetched and uploaded

### Requirement: `testo upload` speaks the lease handshake

Every upload lane SHALL begin the lease handshake (plain batch,
tus-routed, URL streaming — including the `--resume` path and the
static-report snapshot):
upload lease on the resolved run, ride the refresh on its batches
(`X-Testrun-Lease: 1`), keep the lease warm with a background refresh
during quiet phases (fetch, zip build, between batches), and close the
session with the explicit finish (`finish_reason: explicit`). A server
without the lease endpoint (older deployment) degrades to today's
implicit-finish semantics — the handshake is additive and never fails
an otherwise-successful upload.

#### Scenario: Multi-batch upload stays uploading then finishes

- **WHEN** `testo upload` streams a large source in many batches
- **THEN** the run reads `uploading` for the whole session (begin +
  per-batch refresh + background refresh through quiet phases) and
  finishes explicitly at the end

#### Scenario: Resume re-begins the lease

- **WHEN** `--resume` re-runs a partially-journaled upload
- **THEN** the lease re-begins on the resolved run (idempotent open)
  and the session finishes explicitly; a run the finisher already
  lapsed (409 on begin) degrades to a leaseless straggler upload —
  never a CLI failure

### Requirement: CI environment detection primary, zero spawns
The upload CLI SHALL capture git context from CI environment variables
first — GitHub (GITHUB_REF_NAME/GITHUB_REF_TYPE/GITHUB_SHA, with
GITHUB_HEAD_REF fallback on PR refs), GitLab (CI_COMMIT_BRANCH/
CI_COMMIT_TAG/CI_COMMIT_SHA, with CI_MERGE_REQUEST_SOURCE_BRANCH_NAME
fallback), Jenkins (GIT_BRANCH/TAG_NAME/GIT_COMMIT) — writing
`git.branch`, `git.tag` and `git.commit` as source=ci properties without
ever spawning a process. An env value disagreeing with the .git files
SHALL resolve env-first with the CI system treated as authoritative for
its own ref. The capture SHALL also write `git.merge_request` where the CI system
names one: `CI_MERGE_REQUEST_IID` on GitLab, and on GitHub Actions a
`GITHUB_REF` of the form `refs/pull/<number>/merge`; the value is the
digits alone, and a pipeline without one writes no such property.
`--no-git-props` opts out of it as of the other three, and URL-source
uploads capture it from the environment only.

#### Scenario: GitHub Actions needs no git binary
- **WHEN** testo upload runs with GITHUB_REF_TYPE=tag and
  GITHUB_REF_NAME=v1.2.3 on a runner without git installed
- **THEN** the run carries git.tag=v1.2.3, git.branch from the fallback
  resolution, and git.commit from GITHUB_SHA — zero subprocesses spawned

#### Scenario: The merge-request id rides the upload
- **WHEN** `testo upload` runs with `GITLAB_CI=1` and `CI_MERGE_REQUEST_IID=123`, or with `GITHUB_ACTIONS=true` and `GITHUB_REF=refs/pull/456/merge`
- **THEN** the run carries `git.merge_request=123` (or `456`) beside `git.branch` and `git.commit`; a branch pipeline with no such variable carries no `git.merge_request` property, and a value that is not digits alone writes none

### Requirement: Direct .git file reads fallback, no git runtime
When CI env vars are absent and a .git directory exists, the CLI SHALL
read it as pure file access — `.git/HEAD` for the branch (or the
detached sha), `.git/refs/tags/` plus a `.git/packed-refs` walk
(CRLF/NUL/truncated-tolerant, orphan `^` entries handled) to resolve
whether HEAD's sha carries a tag — with NO subprocess to the git binary
and no go-git dependency. Branch AND tag AND commit are all captured.
`--no-git-props` SHALL opt out entirely; URL-source uploads SHALL capture
env-only (no .git of the local checkout leaking into a remote import).

#### Scenario: The local checkout case
- **WHEN** testo runs from a plain checkout with .git/HEAD at
  `ref: refs/heads/release/1.2` and no CI env
- **THEN** git.branch=release/1.2 resolves by reading files alone, and a
  tag pointing at HEAD's sha resolves through refs/tags/ or packed-refs

### Requirement: --milestone/--version flags with templates
The CLI SHALL accept `--milestone`/`--version` flags and
TESTORAMA_MILESTONE/TESTORAMA_VERSION env vars (both expanding `{KEY}`
templates from the [cli] env_file), stamping `milestone=`/`version=`
properties that ride environment.props like env-file entries with
precedence flag > env var > env-file per key; the server consumes them
through the section-1 source rules (key `milestone`).

#### Scenario: The template expands from the env file
- **WHEN** TESTORAMA_MILESTONE is unset and the [cli] env_file defines
  `REL=1.4` with `--milestone {REL}` passed
- **THEN** the run carries property milestone=1.4 with source=ci

### Requirement: Project autodiscovery

`testo run`/`watch` MUST resolve the project as `-p` > `TESTORAMA_PROJECT`
> `[cli]` settings > git repo name (slugified) > cwd basename (with a
notice). `upload` MUST refuse the git/cwd fallbacks unless explicitly
opted in.

#### Scenario: Repo fallback works zero-config

- **WHEN** `testo run -a URL -- pytest` runs inside the repo `Foo_Bar`
- **THEN** the run uploads to project `foo-bar` (slugified) and the
  output names the discovered project

#### Scenario: Upload refuses the guess

- **WHEN** `upload` has no `-p` and no settings and would fall back to
  the repo name
- **THEN** it exits non-zero asking for `--project`

### Requirement: Results-dir latching

Without `-d`, `run` MUST watch for a directory receiving fresh allure
files (`*-result.json`, `*-container.json`, `*-attachment.*`, mtime ≥
run start) at any depth under the discovery root, latch the best
candidate (most fresh files, ties to the shallowest), and upload from
it. Stale directories MUST NOT win. When the child exits with nothing
latched, the command MUST fail naming the stale candidates found.

#### Scenario: A directory that received only containers latches
- **WHEN** the adapter has written `*-container.json` files and no result
  file yet into a fresh directory below the discovery root
- **THEN** discovery latches that directory once the files settle, and the
  containers ride its first batch

#### Scenario: Hidden dot-dir latches

- **WHEN** the adapter writes `.allure-results/` two levels below cwd
- **THEN** discovery latches it once fresh files land and uploads them

#### Scenario: Stale workspace

- **WHEN** an old `allure-results/` exists and a new run writes to
  `out/allure-results/`
- **THEN** the fresh dir wins; the stale one is ignored

### Requirement: Settings-sourced discovery root and env file

The `[cli]` settings section MUST support `discovery_root` (results dir
sought at any depth below it; default cwd) and `env_file` (KEY=VALUE
lines uploaded as testrun properties and usable as `{VAR}` refs in
ref/title). Flags MUST override settings.

#### Scenario: Configured root

- **WHEN** `discovery_root = "build"` and results land in
  `build/e2e/allure-results/`
- **THEN** discovery walks below `build/` and latches it

#### Scenario: Env-file properties

- **WHEN** `env_file` points at `VERSION=1.2.3` and the ref template is
  `ci-{VERSION}`
- **THEN** the testrun carries property `VERSION=1.2.3` and ref
  `ci-1.2.3`

### Requirement: Live agent
`testorama watch` SHALL watch a results directory and upload files as they appear
(debounced, batched, idempotent), heartbeat while watching, and explicitly finish the
test run at exit.

#### Scenario: Live run through agent
- **WHEN** a test run writes results while the agent watches
- **THEN** the test run updates live in testorama and finishes cleanly when the run ends

#### Scenario: The live batch size grows while the server answers fast
- **WHEN** `testo run` flushes batches against a server answering each
  within two seconds, files arrive faster than fifty at a time, and
  `--batch-files` is passed as 500
- **THEN** the batch sizes read 50, 50, 100, 100, 200, 200, 400, 400,
  500, 500, 500 (two consecutive fast answers double the size up to
  `--batch-files`, the ceiling, which equals the flag's value); growth
  without the two-fast rule reds the second batch (it reads 100)

#### Scenario: The default ceiling holds the live batch size at 50
- **WHEN** `testo run` or `testo watch` runs without `--batch-files`
- **THEN** the flag defaults to 50, the help names that default, the
  ceiling equals it and every batch reads 50 files; a default of 500
  reds the help and the batch sizes, and a ceiling that ignores the
  flag reds the sizes at the default and when a value is passed

#### Scenario: A slow answer resets the growth without shrinking
- **WHEN** a batch answers 2xx after three seconds
- **THEN** the consecutive-fast count resets and the size does not
  shrink

#### Scenario: A 429 halves the live batch size
- **WHEN** a batch answers 429 `storage-slow`
- **THEN** the size halves (50 to 25 to 12, the floor 10), the files
  return to the pending head, and the next flush waits the
  `Retry-After`

### Requirement: Shared-volume watcher
The server SHALL support watcher-mode directories mapped to (project, external_ref),
tolerating network-mount quirks via polling fallback and settle delays.

#### Scenario: NFS-mounted results
- **WHEN** results appear on an NFS-mounted watch dir
- **THEN** files ingest after settle without half-written parse failures (quarantine otherwise)

### Requirement: Verb-grouped CLI with two-level help
The CLI SHALL organize commands into verb groups (get/set/triage) and an admin
group with 12 top-level commands, keep prior flat spellings as hidden aliases,
provide overview help at the root and full per-group detail via -h, and accept
POSIX long flags with curated short forms on every command.

#### Scenario: Group detail help
- **WHEN** a user runs `testo admin -h`
- **THEN** every admin subcommand is listed with its flags and a real example,
  while the root help shows only a one-line overview of the admin group

#### Scenario: Old spellings still work
- **WHEN** a script runs `testo testruns --json` or `testorama migrate`
- **THEN** both execute exactly as before (hidden aliases), but --help no
  longer advertises them

#### Scenario: Short and long flags
- **WHEN** a user runs `testo get test run l04b9e78 -r` or `--results`
- **THEN** both parse identically, and the group help documents `-r, --results`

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

### Requirement: Upload retries honour Retry-After and spread with jitter

The CLI's shared upload retry SHALL keep its attempts and its cap, and
SHALL spread its waits with jitter (`backoff x (1 + U[0, 0.5])`); it is
one helper, used by `testo run`, `testo watch` and `testo upload`. An
answer carrying `Retry-After` SHALL raise the wait to at least that many
seconds (capped at 30s). A 429 `storage-slow` on the live agent's batch
SHALL NOT re-send the body: the files return to the head of the
pending queue, the live batch size halves (floor 10), the next flush
waits `max(Retry-After, 1s)`, and one stderr line per run says the
storage is slow (`testorama run: the storage is slow; waiting
<n>s and sending smaller batches`) — in text mode through the lane
that owns the terminal's row (the run wrapper's footer law,
fix-run-wrapper-terminal-and-status: under the engaged footer it takes
the footer row and prints again after the wrapped command exits, and
never lands in a row the command is writing); the `--format json` lane
gains one `throttled` event per 429 carrying `retryAfter` and the new
`batchFiles` (in text mode the event is verbose-class: the sentence is
the narration).

#### Scenario: The client waits the header and halves
- **WHEN** the live agent's batch post answers 429 `storage-slow` with
  `Retry-After: 2` twice, then 200
- **THEN** the bodies are not re-sent, the files return to the pending
  head, each next flush waits at least two seconds, the sizes read 50,
  25, then 12, the line prints exactly once, and the batch lands; the
  header ignored reds the waits, the line per 429 reds the count, no
  halving reds the sizes

#### Scenario: The line never lands in a row the command writes
- **WHEN** `testo run` wraps a command on an interactive terminal, the
  footer is engaged, and a batch answers 429 `storage-slow` while the
  command's cursor stands mid-row
- **THEN** the line takes the footer row, lands in no scrolling row
  while the command runs (the pane's bytes carry it only inside the
  footer's cursor save/restore writes), and prints again after the
  command's end, before the summary; a direct stderr write reds it (the
  line glues onto the command's partial row)

#### Scenario: A 503 re-sends with a jittered wait
- **WHEN** a batch post answers 503 `storage-busy` with
  `Retry-After: 1`
- **THEN** the same body is re-sent after `max(backoff x (1 + U), 1s)`,
  within the six attempts

### Requirement: The run retention pin verbs
The CLI SHALL expose the retention pin rung as two run-scoped verbs in the runs
family: `testorama test runs pin <run>` and `testorama test runs unpin <run>`.
Both SHALL post the run's pin and unpin routes through the shared API client,
taking the standing connection block (`--api-url`, `--project`, `--api-key`,
`--json`, `--timeout`, the verbosity grammar) and an optional `--reason <text>`
carried in the body (audited; the server caps it at 2000 characters, the one
enforcement point). The `<run>` argument SHALL accept the display form (the
`RUN-` prefix plus the last seven characters) or the full id: a display-form
token SHALL resolve through the project's resolve route (an unresolved token
fails naming the token; an ambiguous token fails naming the count and asking
for the full id; a hidden run never resolves — the full id is the road for
those), and a full id SHALL reach the route as given (the route's own 404
answers an unknown run). The verbs' TTY output SHALL be one line (the run in
the display form, the state after the action, the consequence in a dim
parenthetical), and `--json` SHALL answer the API's own document verbatim.
The verbs SHALL join the test group's help page with usage lines, one-liners
and real examples showing both argument forms, and the group's title SHALL
name the run lifecycle action beside its reads. The verbs exit 0 on success;
a usage problem exits 2; a refused action, an unknown run and a transport
failure exit 1 with the error on stderr.

#### Scenario: Pin then unpin, the state read back
- **WHEN** `test runs pin` runs against a server whose target run exists, and the run's detail is read after it
- **THEN** the verb prints one line naming the run in the display form with the pinned state and the exemption, the POST carries the route and the optional reason, the detail answers `pinned: true`, and `test runs unpin` on the same run restores `pinned: false` with the ladder's consequence named; a verb that never posts, or posts the wrong path, leaves the read-back false and reds the cell

#### Scenario: The display form resolves; the full id passes
- **WHEN** the argument is a display-form token, and again as a full id
- **THEN** the token resolves through the project's resolve route with exactly one match before the POST, the full id reaches the route unchanged, an unknown token fails naming the token, an ambiguous one fails naming the count, and a token whose only match is hidden answers unresolved

#### Scenario: Refusals and the exit codes
- **WHEN** the server answers 403 for a key without the run write scope, or 404 for an unknown run, and separately the positional argument is missing
- **THEN** both action paths exit 1 with the error on stderr, and the missing-argument path exits 2 as a usage error

#### Scenario: The group's help carries the verbs
- **WHEN** the test group's help page renders after the change
- **THEN** the page lists both verbs with their flags and a real example, the group's title names the run lifecycle action beside its reads, and the root overview keeps one line for the group

### Requirement: A drain consults the storage throttle before it posts

A drain SHALL NOT post a batch while a 429 `storage-slow` wait stands,
neither from the pending queue nor from the offline journal: it waits the
throttle out first. A 429 `storage-slow` answered to a journal batch
inside a drain SHALL stand as the same throttle: the body is not re-sent
by the retry loop, the entry stays journaled, and the drain waits the
`max(Retry-After, 1s)` before its next post of either queue. A drain is the flush that empties the agent's queues:
`testo run`'s flush after the wrapped command, the watcher's flush at
shutdown, and `testo watch --once`. A throttled round SHALL
NOT count as a round without progress: every file the round took and did
not send is sent by a later round of the same drain.

The waiting SHALL be bounded by the drain's own budget, 90 s: for the
flush after the command and at shutdown, the 90 s the drain already has;
for `--once`, 90 s of throttle waiting in total (time spent uploading is
not counted). When the standing wait would outlast what is left, the drain
SHALL end without posting and print one stderr line, `testorama <mode>:
the storage is still slow; <n> files were not sent`. `testo run` then
finishes the test run and exits with the command's code as today, and the
watcher's shutdown finishes as today; `--once` SHALL exit non-zero without
finishing the test run.

#### Scenario: No post while throttled, then the drain completes
- **WHEN** the server answers the first batch 429 `storage-slow` with
  `Retry-After: 2`, or a drain starts while such a wait already stands
  with files pending or journaled, and every later post is answered 200
- **THEN** no post arrives before the wait ended and every file is sent
  before the drain returns, for the run's flush and for `--once` alike;
  the wait before the round removed reds it with an early post, and a
  throttled round counted as no progress reds `--once` with files never
  sent

#### Scenario: A journal batch's 429 throttles the drain
- **WHEN** a drain replays a journaled batch and the server answers it
  429 `storage-slow` with `Retry-After: 2` four times, then 200
- **THEN** each post comes at least two seconds after the 429 before it
  and the batch lands; the journal's 429 left to the retry loop reds it
  with a post sooner than two seconds after the third 429

#### Scenario: A throttled round loses no big file
- **WHEN** a round of `--once` takes small files and a file above the tus
  threshold, and its batch answers 429 `storage-slow`
- **THEN** the big file returns to the pending queue with the small ones
  and is uploaded before the drain returns; a throttle that returns the
  batch's files alone reds it with the big file never sent

#### Scenario: A throttle past the budget is reported, not posted
- **WHEN** the standing wait is longer than the drain's remaining budget
- **THEN** the drain posts nothing, prints the line once with the number
  of files not sent, and returns without waiting the throttle out;
  `--once` exits non-zero and posts no finish, `testo run` posts its
  finish and keeps the command's exit code; a post at the budget's end
  reds it

