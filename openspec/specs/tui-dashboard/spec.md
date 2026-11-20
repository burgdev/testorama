# tui-dashboard Specification

## Purpose
TBD - created by archiving change add-tui-dashboard. Update Purpose after archive.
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
