## 1. Structure

- [x] 1.1 Dispatch regroup: get/triage/set/admin groups + 12 top-level; hidden
      alias table for ALL prior spellings (incl. testo group); e2e suite moved
      to new forms + one alias-pinning test
- [x] 1.2 Two-level help: overview usageText (5 sections, one-liners); groupHelp
      for each group (full flags/examples); group -h + unknown-subcommand paths
- [x] 1.3 pflag migration across all FlagSets; short-form table (-p/--project,
      -a/--api-url, -r/--results, -f/--filter, -j/--json, …); usage shows
      'short, --long <arg>' form; -- and exit codes + --json unchanged
- [x] 1.4 set subcommands: chart (metrics prefs API), dims (allowlist),
      project (YAML writer via loader validation, --quota/--retention…),
      defect (--state); get defect --state filter parity
- [x] 1.5 docs/how-to/cli.md rewrite (new surface, group helps rendered,
      alias note); DEVELOPMENT.md note if flags table belongs there

## 2. Verify

- [ ] 2.1 Full e2e green (race, TMPDIR); styled-help TTY check; plain parity  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      byte-identical; alias matrix test
- [x] 2.2 Review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
