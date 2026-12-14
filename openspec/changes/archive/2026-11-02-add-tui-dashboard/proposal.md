# TUI dashboard: testorama tui — live runs, drill-down, SSE

## Why

(post-1.0 exploration) Every test tool has a web UI; none has a beautiful terminal one.
A TUI dashboard — test run tables, drill-down into results and cases, live SSE updates,
triage queue — running as `testorama dash` against the same API the web UI uses.
Nobody in the space has this; it fits the terminal-first brand perfectly.

## What Changes

A TUI client (Bubble Tea + Lip Gloss + Bubbles, MIT): test run list with RSQL-driven
views, result drill-down (steps, attachments as refs), live mode over SSE, case
history/flaky views, triage queue with keyboard actions; same status palette and
tokens (Lip Gloss, NO_COLOR/TERM aware); optional later: serve the TUI over SSH
(charmbracelet/wish) so `ssh dash@<host>` opens the dashboard with zero install.

## Capabilities

### New Capabilities
- `tui-dashboard`: terminal dashboard client over the public API
