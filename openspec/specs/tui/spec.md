# tui Specification

## Purpose

The terminal client: the TUI dashboard over the live API, and the offline mode that ingests a local allure-results dir in-process and renders the same views without a server.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `tui-dashboard` — 4 requirements — the terminal dashboard client and its platform laws
- `offline-report` — 2 requirements — testo tui offline mode — secondary: the result-document API serves the API plane
## Requirements
### Requirement: Terminal dashboard client
A TUI client SHALL render test runs, results, case history, and the triage queue from the
public API, stream live test run updates over SSE, and honor NO_COLOR and terminal
capabilities.

#### Scenario: Live test run in a terminal
- **WHEN** a user runs the dashboard and opens a live test run
- **THEN** results stream into the view as they arrive, with the shared status colors,
  and the view recovers cleanly after a reconnect

### Requirement: Uploading state word

The TUI SHALL render the uploading state word for a warm-leased live
run everywhere it renders a run's lifecycle word (runs table life
column, run detail chips): `uploading` (the live accent), not `live`.

#### Scenario: The TUI word for a leased run

- **WHEN** a live run carries a warm upload lease
- **THEN** the runs table life column and the detail chips read
  uploading with the pulsing dot grammar

### Requirement: The graphics probe cross-compiles for every release target
The TUI's terminal-graphics capability probe SHALL compile for all five
release targets (linux/darwin × amd64/arm64, windows/amd64) using
stdlib syscall code only (no new go.mod dependency): per-GOOS files
carry the OS-specific termios identifiers, shared probe logic stays in
the common file. Linux SHALL keep `TCGETS`/`TCSETS`; darwin SHALL use
the BSD pair `TIOCGETA`/`TIOCSETA` with the darwin `Termios` shape
(`uint64` flag fields, `Cc [20]`, `VMIN`/`VTIME` in bounds).

#### Scenario: A release tag builds every target
- **WHEN** the release workflow cross-builds linux/darwin amd64+arm64
  and windows amd64
- **THEN** every target compiles (and vets) — the darwin/windows
  termios identifiers resolve per-GOOS

#### Scenario: Linux behavior is unchanged
- **WHEN** the probe runs on linux
- **THEN** the raw-mode round-trip uses `TCGETS`/`TCSETS` exactly as
  before the split — same flags, same degradation paths

#### Scenario: Darwin probes with the BSD constants
- **WHEN** the probe runs on darwin
- **THEN** raw mode is entered via `TIOCGETA`/`TIOCSETA` with the
  equivalent flag flips, and a tty that refuses (ENOTTY) yields zero
  caps (browser fallback), same as linux

### Requirement: Windows degrades honestly, never breaks
On windows, where no termios ioctl pair exists, the probe SHALL report
graphics support as unsupported — `rawMode` returns failure without
touching the terminal — and `probeGraphics` returns zero caps so every
image renders through the browser fallback, exactly the degradation
path a refusing terminal already takes on unix. The stub SHALL be
explicit and honest (a named refusal), never a silent pretend-success.

#### Scenario: A windows TUI session
- **WHEN** the dashboard starts on windows
- **THEN** the graphics probe reports no sixel/kitty support, inline
  images degrade to the browser fallback, and nothing panics or emits
  garbage escape sequences

### Requirement: The result-document API

GET /api/v1/projects/{p}/testruns/{run}/results/{rid}/document SHALL
return the synthesized per-result document (the same shape the awesome
data serves) with an ETag from the snapshot; a sibling attachments
route serves the raw blobs. Both use the API plane's project-scope +
run-visibility checks. The old report-mount routes remain (the vendored
viewer consumes them).

#### Scenario: the TUI reads the API, not the awesome path
- **WHEN** the TUI opens a result detail
- **THEN** it fetches /api/v1/.../results/{rid}/document and .../attachments/{hash}; zero reads under /report/awesome/

#### Scenario: The OpenAPI schema names the release's identity keys
- **WHEN** the OpenAPI document's schema for the per-result document
  (`ResultDocument`) is read, and the dated docs snapshot beside it
- **THEN** the schema names `testCaseHash`, `parametersHash`, `retryHash`,
  `environmentHash` and `retriesStatusChange` with their types and their
  meaning — Testorama's own ids and hashes under the release's names,
  `testCaseHash` being the case id and not Allure's md5 — and states that an
  empty `testCase.allureId` is omitted
- **AND** the dated docs snapshot equals the canonical document

### Requirement: Offline mode

testo tui PATH SHALL ingest a local allure-results dir in-process
(scratch dir: SQLite + blobs under os.MkdirTemp), synthesize via the
same Synthesizer, and render the same views — no server, no network.
The scratch dir SHALL be removed on every exit path (defer, SIGINT/
SIGTERM) and stale dirs swept on boot. RSS target: 16k results
≤512 MB.

#### Scenario: run → browse, zero setup
- **WHEN** testo tui ./allure-results runs
- **THEN** results appear in the same views as the server mode; exiting (q or Ctrl-C) removes the scratch dir entirely

### Requirement: The terminal's pass rate is rounded down

A pass rate the terminal UI prints SHALL be rounded down to its one decimal,
never to the nearest, so that it reads 100 only when every test passed. It
SHALL read the same as the web's dashboard tile for the same run.

#### Scenario: One test short of 2,000
- **WHEN** a dashboard's "pass rate" tile holds a run that passed 1,999 of 2,000
  tests
- **THEN** the terminal reads "99.9%"; a run that passed every test reads
  "100.0%"; rounding to the nearest reds the cell

