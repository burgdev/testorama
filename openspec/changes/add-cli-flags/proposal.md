> **MERGED into `add-cli-restructure`** (same dispatch surface, one change).

## Why

Go's stdlib flag package prints and documents single-dash flags (`-addr`) and
has no short forms. Linux users expect POSIX style: long `--api-url` plus
short `-a`, `--` terminator, `--flag=value` and `--flag value` alike.

## What Changes

Migrate cmd/testorama (all FlagSets incl. internal/cli helpers) from
stdlib flag to spf13/pflag (MIT, the cobra-ecosystem standard): POSIX long
forms as primary in usage text, curated short forms per command (-a/--api-url,
-p/--project, -u/--api-url? no collision matrix — define one table), combined
shorthands where sensible, `--` handling preserved (testo run depends on it).
Exit codes and --json behavior unchanged. Usage text rewritten to show short
and long forms. Old single-dash long forms keep working silently (pflag
accepts) — no compat break.

## Capabilities

### New Capabilities
- `cli-flags`: POSIX-style flags with short and long forms across the CLI
