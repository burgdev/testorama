## 1. Logging

- [ ] 1.1 Central slog setup in cmd (SetDefault): json|pretty handlers, level knob,
      TTY auto-detect, NO_COLOR/TERM=dumb; migrate all log.* call sites to slog with
      component fields
- [ ] 1.2 Serve/doctor/reconcile log lines audited for useful fields (no secrets)

## 2. CLI polish

- [ ] 2.1 Zero-dep ANSI helpers (isatty-gated): status colors per DESIGN.md, bold
      headings, dim meta — used across subcommands
- [ ] 2.2 Table rendering for doctor checks, reconcile drift report, key listing;
      `--json` variants; documented exit codes in help
- [ ] 2.3 Unify help text style (usage examples with real commands)

## 2b. Query commands (the `testo query` family — full API coverage from the CLI)

- [ ] 2b.1 `testo launches [--filter RSQL] [--json]` — list with counters + verdicts
- [ ] 2b.2 `testo launch <id> [--results] [--failed-only] [--json]` — detail + results
- [ ] 2b.3 `testo cases [--filter] [--flaky] [--muted] [--json]` — case list with stats
- [ ] 2b.4 `testo case <name> [--history] [--window 30] [--json]` — history + flaky%
- [ ] 2b.5 `testo defects [--state new|known|fixed|verified] [--category] [--json]` — triage queue
- [ ] 2b.6 `testo mute <case> --reason <text> [--until 7d]` / `testo unmute <case>`
- [ ] 2b.7 `testo triage [--queue] [--confirm <id>] [--dismiss <id>]` — suggestion actions
- [ ] 2b.8 `testo properties [--keys]` — discovered launch properties for filter building

## 3. Tests & commit

- [ ] 3.1 Integration: log format knob (json in pipe, pretty forced), NO_COLOR strips
      ANSI, doctor --json stable schema, exit codes (0/1/2) per scenario
- [ ] 3.2 Dual review, fix, commit
