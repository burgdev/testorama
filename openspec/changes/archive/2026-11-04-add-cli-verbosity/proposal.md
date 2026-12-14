# CLI verbosity: global -q / -v[vv] + --log-level for every command

## Why

User ask 2026-11: `testo run` batch narration showed the need (the
run-output UX change scopes a `--verbose` to one command); verbosity
belongs to the WHOLE CLI surface, not per-command flags. One grammar:
`-q` for quiet, `-v`, `-vv`, `-vvv` for increasing detail, with
`--log-level` as the explicit form. CI and humans share it.

## What Changes

- **Global flags on the root command** (every subcommand inherits):
  `-q/--quiet` and `-v/--verbose` (repeatable: -v, -vv, -vvv), plus
  `--log-level <debug|info|warn|error>` as the explicit form.
  Precedence: `--log-level` > repeatable `-v` count > `-q` > env >
  default(info). Env: `TESTORAMA_LOG_LEVEL` (name) and
  `TESTORAMA_VERBOSE` (count) stay honored.
- **Level mapping**: `-q` → warn (warnings + errors only; the run
  command's finish + exit contract lines stay — they are the contract),
  default → info (today's output), `-v` → verbose (per-batch upload
  lines, journal replay detail), `-vv` → debug (request/response
  summaries, retry decisions, batch internals), `-vvv` → trace (wire
  payloads truncated at 4KB).
- **The run command's `--verbose`** (run-output UX change, in flight)
  becomes an alias for the global `-v` — one grammar, no per-command
  escape hatch.
- Output discipline unchanged: `--format json` stays machine-stable;
  log lines go to stderr so pipes stay clean (verify + fix any line
  that currently prints to stdout).
- The TUI status-line behavior (run-output UX) is orthogonal: TTY
  rendering follows the level (quiet hides the status line entirely).

## Impact

- Zones: internal/cli (root flags), the ui/logging package, every
  command's event rendering (mechanical: route lines through levels),
  docs (CLI reference), tests per mode. No server changes.
- Sequencing: lands AFTER the run-output UX lane (its zone:
  internal/commands + ui) to avoid two writers; this change subsumes
  its `--verbose` into the global grammar.
