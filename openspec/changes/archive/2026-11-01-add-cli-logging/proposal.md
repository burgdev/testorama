# CLI logging: structured slog with pretty mode, colored TTY-aware CLI, --json output

## Why

Operability polish: the CLI prints plain fmt lines, logging is split between the log
package and slog with no central setup, and there are no format/level knobs. Self-hosters
live in this output daily: JSON logs for collectors, pretty colored logs for terminals,
colored structured CLI output for humans.

## What Changes

Central slog setup (JSON default; `TESTORAMA_LOG_FORMAT=json|pretty` — pretty is a
colored human format auto-selected on TTY; `TESTORAMA_LOG_LEVEL`), migration of all
log.* calls to slog with consistent fields (component, launch/case ids where present),
CLI polish: colored output on TTY (status palette from DESIGN.md), NO_COLOR and pipe
detection, table rendering for reconcile/doctor/key listings, `--json` machine output on
those commands, documented exit codes.

## Capabilities

### New Capabilities
- `cli-logging`: structured logging with pretty option, colored CLI output
