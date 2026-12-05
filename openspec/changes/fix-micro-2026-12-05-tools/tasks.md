# Tasks: fix-micro-2026-12-05-tools (the tooling half)

- [x] 1. THE LIST (zones: `justfile`; `scripts/typos-count.mjs`,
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
      DONE (2026-12-05, the lane; TEN COMMITS in the clone
      `$HOME/.tmp-ci/micro-tools-clone`, as the bot, base `3b75e1c5`:
      `cf2d0174` the spec; `11727fbf` items 3 to 6; `5db4219e` items 1
      and 2; `3b578cd1`, `32831e33`, `6fe5de5b` the driver's three
      fixes; `c4c352c4` the rename to `-tools`; `c764b74d` the lexer's
      pin and design at 119 lines; `b8085257`, `335513fa` the lint's
      findings paid). GATES, on the committed tree through `./devtool`:
      the devtool family `ok 4.486s` (7 tests by name); `TestTextDict`
      `ok 12.024s`; the server family `ok 20.179s` (the two guards, the
      lexer, the synthetic sources, the sweep, the UI-paths contract and
      its reverse smoke: 7 by name); the quiet-line pin `ok 1.411s`; the
      eleven mutants M1 to M11 each red on its own assertion
      (`$HOME/.tmp-ci/micro-tools-logs/mutants/`); `dev typos` on this
      tree reads 3 over 3948 files and FAILS by ONE line, the ledger's
      (`openspec/FOLLOWUPS.md:5099`, quoting a fixed misspelling: the
      master's fold, text in the report), the two others R-TD6's records;
      a scratch copy with one stray key reads 3453 and fails; `just
      lint` `0 issues.` (run three times: the first found seven findings
      in this lane's new files, the second two; the third is the
      record); the vocabulary gate OK (3063 files); `openspec validate
      --strict` valid; no web suite, by the brief. The harness of item 6
      is untouched (R6). Item 7's note is the report's section (7).
      FIX ROUND 1 (A7, the same lane; the opus review round 1: SPEC
      APPROVED-WITH-FOLDS, CODE FIX-FIRST on two): C1 the lexer's
      start-of-block and keyword-tail rows carry `/'/` instead of `/a/`,
      so each clause of the arm is what reads its row (M6b and M6c red
      their own row; M6 now reds eight); C2 the absent-binary pin gives
      the child node's directory as its whole PATH; S1 the fourth
      capped site is `_check-committed-full`'s web leg (the spec, design
      R2, the pin's message); S2 the broken dictionary reads 3,453 on
      2026-12-05 (the spec, the design, the proposal, the two headers);
      S3 design R3's M6 text; T1, T2, T3 the comment folds. The
      reviewer's eight mutants re-planted on this tree, each red, and
      the gates' lines: the report's FIX ROUND 1.
- [x] 2. THE SPEC REVIEW (opus), round 1; round 2 APPROVED or
      APPROVED-WITH-FOLDS (A5). ORACLE: the record.
- [x] 3. THE CODE REVIEW (sonnet) by mutation on the lane's logged
      gates (A9). ORACLE: the record.
- [x] 4. THE MASTER LANDS by pathspec; the committed tree re-checked;
      the ledger takes R7's note. ORACLE: the note.

## LANDED (the master's note, 2026-12-05)

The lane's twelve commits cherry-picked (a3a1f3dc the fix round); the
spec APPROVED-WITH-FOLDS by opus (S1 to S3 folded), the code FIX-FIRST
by opus (C1 the lexer's two arms, C2 the PATH false red) and
APPROVED-WITH-FOLDS by sonnet's re-check (its fold applied here: the
script's eleven cases). The master's folds: the ledger line without the
quoted misspelling, AGENTS.md's command list naming `dev typos`. On the
landed tree: `just dev typos` reads 2 at or under the dictionary's
recorded count; `just lint` `0 issues.`; the devtool's pins green;
validate strict valid. Archived (the daily micro, A13).
