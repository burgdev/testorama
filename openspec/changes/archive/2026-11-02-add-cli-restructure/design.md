## Decisions

- Verb split: reads=get, state mutations=set, triage actions=triage (actions
  keep their domain verb — 'set mute' would be forced; 'set defect --state' is
  a true setting). CI family (run/watch/upload) stays flat — grouping would
  kill `testo run` brevity, the primary entry.
- Hidden aliases: previous flat commands (test runs, test run <id>, cases, case,
  defects, mute, unmute, triage <flags-only>, properties, migrate, doctor,
  reconcile, openapi, job, testo group) dispatch identically but vanish from
  help — scripts and the e2e suite keep working; tests migrate to new forms.
- Two-level help: usageText() becomes overview-only (5 sections x one-liners);
  each group gets groupHelp() with full flags/examples; `-h/--help` on group
  shows it; unknown group subcommand error prints the group help (exit 2).
- pflag: one FlagSet per command as today, stdlib flag swapped for pflag;
  shorts assigned per the table in tasks; no combined-shorthand magic beyond
  pflag defaults; plain/styled parity law unchanged (bold group headers, dim
  descriptions — no accent flood per user feedback).
- set project writes the config-dir YAML (same file the loader reads — the
  CLI is just a nicer editor, validation reuses the loader's).

## Non-Goals

Bubble Tea TUI (add-tui-dashboard); MCP server; renaming the binary.
