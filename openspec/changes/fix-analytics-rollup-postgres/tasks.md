# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed (opus, round 1) BEFORE any
implementation; the code review after (GLM tier, by mutation — A9) runs
on one commit; no UI review owed (design 5: no `web/src` file in the
zone; A18's proof is the empty diff); a fix-first verdict gets one fix
round (A7); implementers never commit — the master lands by strict
pathspec, then the committed tree is re-checked. Commands through the
devtool (`./devtool` after `just dev-build`), never a raw `go test`;
Go tests only `./devtool test '<Focus>' './internal/db'` under
`scripts/compile-slot.sh` (`TMPDIR=$HOME/.tmp-ci`); the Postgres legs on
Docker (`postgres:17-alpine`, the tree's `startPG` pattern);
`dev lint` ONCE, at the end. Symbols, not line numbers (A4); the test
mechanics are the implementer's (design 4). Logs under
`$TMPDIR/analytics-pg-logs/`. Evidence the spec already holds:
`/home/tobias/.tmp-ci/analytics-pg-logs/` (the repro logs the design
cites; the spec lane's clone is the same tree the implementer starts
from).

## 1. The pins, written first and run RED on the tip

- [x] 1.1 The Postgres parity leg in `internal/db`'s analytics tests
      (the tree's `startPG` shape; `docker/Postgres unavailable` the only
      sanctioned skip vocabulary — a dialect dodge via `t.Skip` is
      forbidden): the no-promoted-key day slice — run it RED on the tip
      (the owner's 42601; the spec lane's `12-pg-repro-v.log` is the
      shape to reach).
      — DONE: `internal/db/analytics_pg_parity_test.go`
      (`TestRollupParityNoPromotedKey` + `TestRollupParityWithPromotedKey`,
      the tree's startPG pattern; replaces the spec lane's untracked
      repro file). RED on the tip:
      `~/.tmp-ci/analytics-pg-logs/impl/02-pin-red-tip-clean.log` — only
      the no-key leg reds, with the owner's exact
      `ERROR: non-integer constant in GROUP BY (SQLSTATE 42601)` on
      Postgres; the with-key leg green on the tip.
- [x] 1.2 The e2e step in `scripts/ci/e2e-pg-s3.sh` after the S8 reads:
      `$BIN admin job run analytics-rollup`, the no-`day slice failed`
      assertion, the day's-counts read-back from the script's own
      Postgres container. Written against the tip: the cell reds on the
      defect tree (job log line + empty `analytics_daily`).
      — DONE: the S8b block (after the S8 read sweep). Written against
      the tip and proven red there by the block's LOCAL DRY RUN
      (`~/.tmp-ci/analytics-pg-logs/impl/15-e2e-block-dryrun.log`):
      through the defect binary the job exits 0 with the `day slice
      failed` line and `analytics_daily` EMPTY (three cell-reds). The
      brief's waiver: the script's own full run is CI's on this box —
      `bash -n` + shellcheck stand in (`05-e2e-shellcheck.log`, rc 0,
      the new block adds no shellcheck findings).

## 2. The fix (design 3)

- [x] 2.1 `RollupProjectDay` (`internal/db/analytics.go`): the GROUP BY
      carries `promotedValue` only when `promotedKey != ""` (the owner's
      rule). The select list and the bind arguments are untouched; the
      portability comment gains the law (the GROUP BY names an
      expression, never a bare constant).
      — DONE: the `promotedGroupBy` term joins only under a key; the
      select list and the binds untouched (the args-order comment stays
      true); THE GROUP BY LAW comment sits beside the SUBSTR cap note.
      Green: `~/.tmp-ci/analytics-pg-logs/impl/11-pin-green-final.log`
      (re-run on the final tree, after the SQL string's whitespace was
      restored to the original bytes — semantics unchanged:
      `21-pin-green-final-tree.log`).

## 3. The focused cells, green

- [x] 3.1 `./devtool test '<the parity leg's Focus>' './internal/db'`:
      the no-key slice green on Postgres; the with-key slice green on
      Postgres; the rows identical to the SQLite legs' for the same
      world (design 4, P1).
      — DONE: `~/.tmp-ci/analytics-pg-logs/impl/11-pin-green-final.log`
      (focus `RollupParity`: both legs green, buckets AND counters
      row-identical across dialects; the with-key world holds run5 —
      same milestone, different value — so the value split is pinned
      per dialect).
- [x] 3.2 The existing SQLite rollup cells stay green (the suite's
      rollup tests, focused).
      — DONE: the whole `internal/db` package green on the final tree:
      `~/.tmp-ci/analytics-pg-logs/impl/17-pkg-green-final.log`
      (`ok 426.479s`, focus `.`, SQLite + every Postgres leg run on
      Docker; the earlier full pass with the pre-strengthening pin:
      `04-pkg-internal-db-green.log`).
- [x] 3.3 One local e2e run: build the binary, `E2E_BIN=… bash
      scripts/ci/e2e-pg-s3.sh` — the cell green end to end (design 4,
      P2).
      — COVERED BY THE BRIEF'S WAIVER: the script's own run is NOT owed
      on this box (CI runs it); owed instead were its shell syntax
      (`bash -n` + shellcheck: `05-e2e-shellcheck.log`, rc 0) and the
      new block's behaviour, proven by the local dry run against a
      disposable container with both binaries
      (`15-e2e-block-dryrun.log`: the fixed binary green end to end —
      job rc 0, no failure line, one day slice, cnt_runs=3, all in the
      '' bucket).

## 4. The mutants, for the reviewer (A9)

- [x] 4.1 M1: the literal restored in the GROUP BY — the Postgres no-key
      leg reds (42601), the SQLite legs green, the e2e cell reds on the
      `day slice failed` line and the empty read-back.
      — DONE: `~/.tmp-ci/analytics-pg-logs/impl/12-m1-red-final.log`
      (only `TestRollupParityNoPromotedKey` reds, Postgres 42601; the
      with-key leg and every SQLite leg green — dialect-honest; a leg
      without Docker skips only with the `docker/Postgres unavailable`
      vocabulary, which the CI guard reds). The e2e face: the M1 defect
      binary through the cell in `15-e2e-block-dryrun.log` (job rc 0,
      the `day slice failed` line, `analytics_daily` empty). Reverted
      byte-for-byte (cmp clean).
- [x] 4.2 M2: the bind order drift — the with-key leg reds on both
      dialects.
      — DONE: `~/.tmp-ci/analytics-pg-logs/impl/13-m2-red-final.log`
      (promotedArgs moved to the end: the SQLite skeleton reds — the
      drift binds the join's key wrong and the slice collapses — and
      Postgres reds at the bind encode, one run, both faces; the
      standing SQLite cells also red under it:
      `08-m2-bind-drift-sqlite-red.log`). Reverted byte-for-byte.
- [x] 4.3 M3: the conditional inverted — the with-key pins red on both.
      — DONE: `~/.tmp-ci/analytics-pg-logs/impl/14-m3-red-final.log`
      (the term joins only when NO key is set: Postgres 42803 on the
      with-key roll and 42601 on the no-key roll; SQLite's value
      dimension collapses — the (mst_a, api) row carries runs=2 where
      the world wants two value rows — one run, both faces). Reverted
      byte-for-byte.
- [x] 4.4 M4: the e2e read-back dropped — the cell passes on the defect
      tree (the swallowing): the read-back is the load-bearing half.
      — DONE: `~/.tmp-ci/analytics-pg-logs/impl/15-e2e-block-dryrun.log`
      (the defect binary's job exits 0 — the exit-code-only cell PASSES
      on the defect tree; the log-line grep and the read-back are what
      red — proven red in the same log's M1 phase).

## 5. The gates, at the end

- [x] 5.1 `openspec validate fix-analytics-rollup-postgres --strict`.
      — `Change 'fix-analytics-rollup-postgres' is valid`:
      `~/.tmp-ci/analytics-pg-logs/impl/16-openspec-validate.log` (rc 0).
- [x] 5.2 The rooted assembler `build-deltas.py --check --root`
      (0 lost words) — the spec lane's copy is under
      `/home/tobias/.tmp-ci/analytics-pg-logs/`.
      — rc 0, `check ok … total lost words: 0` (216 -> 475 words, the
      F1 fold's delta text mirrored in the assembler's inline copy):
      `~/.tmp-ci/analytics-pg-logs/impl/00-folds-deltas-check.log`.
- [x] 5.3 The vocabulary gate over every file the change wrote
      (`scripts/check-vocabulary.sh` + the same grep over the change's
      own untracked files).
      — `vocab: OK — 3312 files walked` plus the grep over every file
      the change wrote (0 everywhere):
      `~/.tmp-ci/analytics-pg-logs/impl/18-vocabulary.log`.
- [x] 5.4 `./devtool typos`.
      — `typos: OK — 2 at or under the recorded count 2`:
      `~/.tmp-ci/analytics-pg-logs/impl/19-typos.log` (rc 0).
- [x] 5.5 `dev lint`, ONCE, at the very end.
      — green: `lint-directives: green: 1327 Go file(s) walked`, golangci-lint
      `0 issues.`: `~/.tmp-ci/analytics-pg-logs/impl/20-lint.log` (rc 0).
