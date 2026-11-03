# CLI restructure: verb-first groups + admin group, two-level help, pflag flags

## Why

The flat CLI surface grew past 20 commands. Day-to-day happens in the web UI/TUI,
so the CLI's job is predictable, script-greppable structure: verb-first groups
(get/set/triage), an admin group for operator commands, two-level help (overview
in main help, full detail per group via -h), and POSIX short/long flags
(absorbing the specced add-cli-flags pflag migration — same files, one change).

## What Changes

- **Groups (user decision: PLURAL test-nouns under `test`)**: `test runs [list]|<id>
  [--results|--failed-only|--open]`, `test cases [list]|<name> [--history]`,
  `test results <id>` (single-test detail + report deep-link), `defect [list]|<id>`
  (not a test-something), `triage [queue|confirm|dismiss|mute|unmute]`,
  `set chart|dims|project|defect` (settings surface), `admin migrate|doctor|
  reconcile|openapi|job`. Plurals read as resources and keep `testo run -- <cmd>`
  (singular, the wrapper verb) unambiguous against `testo test runs`. Top level
  (12): run · watch · upload · test · defect · triage · set · serve · config ·
  admin · version · help. `test report` is NOT a command — the report is a VIEW
  of a run (`test runs <id> --open`). Old flat forms stay as HIDDEN aliases.
- **Two-level help**: main help = overview (5 sections, one line per command);
  `<group> -h` = full detail (subcommands, flags, real examples). `testo admin -h`
  lists every admin op with its flags.
- **pflag migration** (from add-cli-flags): spf13/pflag everywhere — `--long`
  primary in usage, curated short forms (-p/--project, -a/--api-url, -u…, no
  collisions, documented table), `--name=value`, `--` preserved, exit codes and
  --json behavior unchanged.
- `set` subcommands: set chart <metric> --option-json / set dims --allow
  key:class / set project <id> --quota 10gb (writes the project YAML) /
  set defect <id> --state. Backed by existing APIs (metrics prefs live; project
  YAML writer new but thin).
- docs/how-to/cli.md rewritten to the new surface.

## Capabilities

### New Capabilities
- `cli-restructure`: verb-grouped CLI with two-level help and POSIX flags
