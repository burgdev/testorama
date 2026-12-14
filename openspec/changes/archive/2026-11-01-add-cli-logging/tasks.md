## 1. Logging

- [x] 1.1 Central slog setup in cmd (SetDefault): json|pretty handlers, level knob,
      TTY auto-detect, NO_COLOR/TERM=dumb; migrate all log.* call sites to slog with
      component fields
- [x] 1.2 Serve/doctor/reconcile log lines audited for useful fields (no secrets)

## 2. CLI polish

- [x] 2.1 Zero-dep ANSI helpers (isatty-gated): status colors per DESIGN.md, bold
      headings, dim meta — used across subcommands
- [x] 2.2 Table rendering for doctor checks, reconcile drift report, key listing;
      `--json` variants; documented exit codes in help
- [x] 2.3 Unify help text style (usage examples with real commands)

## 2b. Query commands (the `testo query` family — full API coverage from the CLI)

- [x] 2b.1 `testo launches [--filter RSQL] [--json]` — list with counters + verdicts
- [x] 2b.2 `testo launch <id> [--results] [--failed-only] [--json]` — detail + results
- [x] 2b.3 `testo cases [--filter] [--flaky] [--muted] [--json]` — case list with stats
- [x] 2b.4 `testo case <name> [--history] [--window 30] [--json]` — history + flaky%
- [x] 2b.5 `testo defects [--state new|known|fixed|verified] [--category] [--json]` — triage queue
- [x] 2b.6 `testo mute <case> --reason <text> [--until 7d]` / `testo unmute <case>`
- [x] 2b.7 `testo triage [--queue] [--confirm <id>] [--dismiss <id>]` — suggestion actions
- [x] 2b.8 `testo properties [--keys]` — discovered launch properties for filter building

## 3. Tests & commit

- [x] 3.1 Integration: log format knob (json in pipe, pretty forced), NO_COLOR strips
      ANSI, doctor --json stable schema, exit codes (0/1/2) per scenario
- [x] 3.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->

## 2c. `testo run` — thin process wrapper (no env sourcing)

- [x] 2c.0 PRIMARY CI WORKFLOW (mirrors `allurectl watch -- <cmd>`, Allure
      TestOps' recommended mode): document `testo run` as the default CI entry in
      docs; publish/watch stay as alternates
- [x] 2c.1 `testo run [--launch-ref] [--title] [--results-dir] -- <command...>`: create
      launch → spawn embedded watcher (reuse watch internals: debounce, batch, heartbeat) →
      exec the opaque command (uv/poetry/npm — we never source venvs) → wait → finish with
      `exit_code` + duration recorded on the launch; Ctrl-C → graceful finish
- [x] 2c.2 `--live` passthrough: watcher uploads while the command runs (default on)
## 4. Follow-up round (user requests, fold into fix pass)

- [x] 4.1 serve default addr -> 127.0.0.1:0 (free port; TESTORAMA_ADDR still
      overrides; demo/CI targets unaffected as they set it explicitly) and log
      the FULL bound URL from listener.Addr() (e.g. 'serving on
      http://127.0.0.1:8081' — UI + API + docs hints on one boot line)
- [x] 4.2 update config.go default comment + configuration.md default column
- [x] 4.3 default auth mode keys -> none (safe with the loopback default bind;
      ValidateLoopbackBind refuses none on non-loopback) with an actionable
      guard error; auth=none on non-loopback becomes an EXPLICIT opt-in —
      auth.insecure_bind (TOML/YAML) / TESTORAMA_AUTH_INSECURE_BIND=1 /
      `serve --insecure` (CLI beats env/TOML), prominent WARN at boot when
      active, /metrics keeps its scrape token regardless; docs (configuration,
      configure-server, quickstart, self-host proxy pattern) + tests (guard
      unit, TOML/env plumbing, serve e2e: default boot, --insecure boot+WARN,
      refusal naming flag+env)
