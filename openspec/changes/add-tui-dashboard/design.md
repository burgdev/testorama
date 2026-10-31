## Context

Post-1.0: the API (query, live SSE, triage) is complete and versioned — the TUI is a
pure client, zero server changes expected (any gaps become API additions, not TUI hacks).

## Goals / Non-Goals

**Goals:** keyboard-first dashboard that a QA lead actually lives in; live launches in a
terminal; same visual language (status palette) as web and docs. **Non-Goals:** replacing
the web UI, TUI report rendering (embedded viewer stays web), mouse-first design.

## Decisions

- Bubble Tea (ELM-architecture) + Lip Gloss styling + Bubbles (table/list/viewport/spinner).
- Read-only v1 (views + navigation); triage actions (assign/mute) as a fast follow.
- Colors from the shared token palette; degrade gracefully (NO_COLOR, dumb terminals,
  narrow widths); tmux-friendly.
- Deps are pure Go (MIT); accept the binary size bump behind a build decision (separate
  `dash` subcommand keeps `serve` image unchanged if we split binaries later).
- SSH serving (wish) noted as the follow-up differentiator, not v1.
