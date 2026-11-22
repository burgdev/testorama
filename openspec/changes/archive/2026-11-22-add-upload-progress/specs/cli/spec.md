# cli Specification

## ADDED Requirements

### Requirement: The upload progress bar renders on terminals only

The `watch` and `upload` commands SHALL render one redrawing progress
line when stdout is a terminal, no CI runner environment variable is
set, the output format is text, and the verbosity level is the default
(info). Pipes, redirects, CI, `--format json` and `-q` SHALL keep the
pre-bar line output byte-identical.

#### Scenario: Redirected output stays byte-identical

- **WHEN** `watch --once --format json` output is redirected to a file
- **THEN** the file's bytes are identical to the pre-bar command's

#### Scenario: CI never sees the bar

- **WHEN** a CI environment variable is set (CI, GITHUB_ACTIONS, …)
- **THEN** the bar does not render even when a pty is attached

### Requirement: --progress selects the mode

Both commands SHALL accept `--progress=auto|on|off` (default `auto`,
env `TESTORAMA_PROGRESS`): `auto` follows the terminal gate, `on`
forces the bar past the TTY/CI checks (never past `--format json` or
quiet), `off` never renders. Unknown values are usage errors.

### Requirement: The bar meters the upload phases

On a terminal the bar SHALL advance through the upload's phases on ONE
`\r`-redrawn line containing no newline (^J-safe, no scroll spam):
files discovered, bytes scanned, then upload progress as
`X/Y MiB · Z/N files · elapsed · rate`. Totals unknown (streaming
watch) degrade to a spinner with cumulative counters — no invented
denominators. Frames degrade segment-by-segment on narrow terminals
rather than wrapping. The bar is hand-rolled ANSI, stdlib-only, and
monochrome (no color profile to gate).

#### Scenario: Finish resolves the line

- **WHEN** the upload finishes
- **THEN** the bar resolves into a one-line summary (`uploaded N files
  (X) in T`) plus the run's report link, before the outcome line
