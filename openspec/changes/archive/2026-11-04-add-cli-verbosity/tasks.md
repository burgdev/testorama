# Tasks — add-cli-verbosity

## 1. The grammar core

- [x] 1.1 `internal/cli/level.go`: the Level ladder (unset→info default,
      error < warn < info < verbose < debug < trace), name parsing
      (warning synonym; verbose/trace as first-class names), count
      mapping (0=info, 1=verbose, 2=debug, 3+=trace clamped)
- [x] 1.2 `internal/commands/verbosity.go`: the shared accumulator +
      RegisterVerbosityFlags (-q/--quiet, repeatable -v/--verbose with
      NoOptDefVal so pflag clusters (-vv, -qv) parse, --log-level with
      loud validation; defensive shorthand registration), precedence
      resolution (--log-level > -v count > -q > TESTORAMA_LOG_LEVEL >
      TESTORAMA_VERBOSE(count) > info; junk env degrades with a notice),
      ResetVerbosity for tests
- [x] 1.3 SplitVerbosityFlags for the mains: strips the global flags from
      the segment before the subcommand, preserves `--` and everything
      after (child argv verbatim), unknown flags pass through,
      --log-level without a value = usage error
- [x] 1.4 slog re-leveling: SetupLogging handlers read a shared
      LevelVar; flag Set hooks re-level live (serve -v), verbose/trace
      map onto slog info/debug

## 2. Stream discipline + level routing

- [x] 2.1 `internal/cli` UI: results writer vs narration writer split
      (NewNarrated; New keeps the single-writer legacy bytes for tests),
      Header/Meta = narration (stderr, hidden below info), Line/Table =
      results (stdout, always), Note(class) + Contract (always) added;
      Spinner animates on the narration writer, hidden at quiet, StopFail
      prints at every level
- [x] 2.2 progress (watch.go): json lane untouched on w; text lane moves
      to tw (stderr); event classes — batch/tus.done/heartbeat verbose,
      tus debug, queue warn (a journaled batch is a failure notice),
      warn/error always, finish/exit contract (every level); zero-value
      level reads as info; runstatus lane installs only at info (quiet
      hides it, -v+ replaces it with full lines)
- [x] 2.3 run.go: local --verbose bool REMOVED (the global -v is the
      flag — alias equivalence); pg/ui wired with level + stderr
      narration; exit-code line is a Contract line (any level, stderr);
      status lane over os.Stderr
- [x] 2.4 upload.go: RegisterVerbosityFlags; spinners narrated +
      StopFail on the error paths; outcome lines (testrun view, Imported
      as ref…) are Contract lines on stderr; per-batch lines verbose;
      tusLane \r line gated to -v+; watch.go tusLane same gate
- [x] 2.5 full package: testoCommon registers the grammar for the whole
      query/triage/set family (+ hidden legacy spellings) and builds the
      UI through commands.NewUI (Header/Meta → stderr, tables/results →
      stdout); every standalone command (admin job, config export,
      doctor, init, login/logout/whoami, mcp, openapi, reconcile, serve,
      tui, set project) registers the flags; set project --quota drops
      its -q shorthand (the grammar owns the letter)
- [x] 2.6 debug/trace lanes: DebugTransport over the shared apiclient
      (request/response summaries at -vv; payloads truncated 4 KB at
      -vvv, request peek only for seekable bodies); Retry logs its
      decisions at -vv; mains strip the global segment before dispatch;
      -v removed from the version spellings (grammar owns the letter)

## 3. Tests

- [x] 3.1 verbosity_test.go: count/name ladder tables; the full
      precedence matrix (flag combos + env); every flag spelling
      (-v/-vv/-vvv/-v=2/--verbose/--verbose=2/-qv/--quiet=false/
      --log-level[=]); junk values reject; SplitVerbosityFlags laws
      (strip, clusters, `--` verbatim, unknown passthrough, missing
      value); run --verbose == -v (level AND rendering); slog re-level
- [x] 3.2 progress level rendering table per level (exact line sets per
      class incl. contract lines at every level); json neutrality pin
      (error vs trace byte-identical modulo ts); text→tw / json→w
      stream pin
- [x] 3.3 cli ui_level_test.go: narration/results stream split; level
      gating incl. quiet + error floor; Contract at every level;
      legacy single-writer bytes unchanged; unset-zero → info
- [x] 3.4 Updated pins that moved with the stream split: upload
      outcome/completion lines assert on stderr (stdout stays data);
      e2e report deep-link + UP-ref completion read stderr; spinner
      failure paths StopFail

## 4. Docs + housekeeping

- [x] 4.1 docs/how-to/cli.md: "Verbosity and log levels" section
      (grammar, precedence, streams, quota -q compat note); short-flag
      table gains -q/-v (global); server knobs section documents
      verbose/trace names + serve -v; the run section points at the
      global -v
- [x] 4.2 CHANGELOG entry at release time (owner: orchestrator) — release-time task, tracked at the release gate, ledger catch-up
