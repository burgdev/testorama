# Fix the link-mode default: embedded wins when results exist

## Why

The user imported an A2 report directory (not `--include-report`); all
94 results were ingested successfully. But the report view showed the
"external report" link card instead of the composed view — because the
A2 report's executor.json carried a `report.url` property, and the
DEFAULT behavior switches to link mode whenever that URL exists
(synthesize.go:452-455). The user: "It should not use or show an
external report. Maybe show the link somewhere."

## What Changes

1. **The default flips**: when the run has ingested results
   (total > 0), the mode defaults to EMBEDDED regardless of
   report.url. Link mode only applies when the run has NO results
   AND has a report.url (the --include-report-only path).
2. **The link stays visible**: when an executor report.url exists
   AND the mode is embedded, the composed view's header or overview
   shows a small "external report" link chip (not a card, not a
   takeover) — the user's ask: "maybe show the link somewhere."
3. **Explicit opt-in preserved**: `report.mode=link` (set via
   properties) still forces link mode even with results — for users
   who genuinely want to link out.

## Tasks

- [x] 1. The default flip in StatusOf (synthesize.go) + the link chip in the view
- [x] 2. Tests: executor-url + results → embedded; executor-url + no results → link; explicit mode=link → link
- [x] 3. Review, commit, archive
