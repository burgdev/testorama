# Tasks: fix-micro-2026-12-05-tools (the tooling half)

- [ ] 1. THE LIST (zones: `justfile`; `scripts/typos-count.mjs`,
      `scripts/web-workers.sh`; `cmd/devtool/`; `.agents/skills/
      lane-worker/SKILL.md` and the one clause in `lane-master`;
      `internal/server/it_ui_paths_golden_test.go`,
      `it_postgres_rebind_sweep_test.go` and its new
      `rebind_sweep_guards_test.go`; `internal/ingest/textdict.go` and
      its new `textdict_test.go`; `internal/triage/
      plugindetector_trigger_test.go`; this change's directory): items
      1 to 6 as design R1 to R6 say, each pin RED under its named
      mutant first, then GREEN; item 7 as text in the report (R7).
      Export `GOFLAGS=-p=4 GOMAXPROCS=4`; the touched families by name
      through `./devtool test` (`TestPlanWrappers`, `TestRegistryComplete`,
      the two new devtool tests, `TestQueriesRebindSweep`, the lexer's
      and the guards' tests, the ingest and triage pins); `dev typos`
      on the tree and on a scratch copy with one stray key; `just lint`
      ONCE at the end; the vocabulary gate; NO web suite. ORACLE: the
      report `_work/briefs/impl-fix-micro-2026-12-05-tools.report.md`.
- [ ] 2. THE SPEC REVIEW (opus), round 1; round 2 APPROVED or
      APPROVED-WITH-FOLDS (A5). ORACLE: the record.
- [ ] 3. THE CODE REVIEW (sonnet) by mutation on the lane's logged
      gates (A9). ORACLE: the record.
- [ ] 4. THE MASTER LANDS by pathspec; the committed tree re-checked;
      the ledger takes R7's note. ORACLE: the note.
