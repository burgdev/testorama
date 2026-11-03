# CLI login: `testo login` — credential store + precedence

## Why

Sessions and PATs exist (user-management) but there's no interactive CLI
flow: users curl the me-tokens endpoint and hand-copy keys. `testo login`
completes the story — login once; every command (and `testo mcp`) uses it.
(User ask 2026-11.)

## What changes

- `testo login [--api-url URL]`: prompts for URL (prefilled/env), user,
  password; exchanges for a session token; stores it with the server URL in
  `~/.config/testorama/cli.json` (0600; the TUI state-file precedent).
  `testo logout` clears it; `testo whoami` shows the resolved identity +
  effective roles. Optional `--pat NAME` flow: after login, mint a PAT
  (long-lived — sessions are shorter-lived) and store THAT instead, with a
  note.
- Precedence across the whole CLI family (run/watch/upload/tui/mcp):
  flag > env > stored credential. Never the password on disk — only tokens.
- Auth=none servers: login refuses with the honest message (nothing to
  log into).

## Impact

- Zones: internal/commands/full (login/logout/whoami), the CLI precedence
  seam (client resolution), docs (cli.md + users.md cross-link). Small.
