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

- [ ] 1.1 The Postgres parity leg in `internal/db`'s analytics tests
      (the tree's `startPG` shape; `docker/Postgres unavailable` the only
      sanctioned skip vocabulary — a dialect dodge via `t.Skip` is
      forbidden): the no-promoted-key day slice — run it RED on the tip
      (the owner's 42601; the spec lane's `12-pg-repro-v.log` is the
      shape to reach).
- [ ] 1.2 The e2e step in `scripts/ci/e2e-pg-s3.sh` after the S8 reads:
      `$BIN admin job run analytics-rollup`, the no-`day slice failed`
      assertion, the day's-counts read-back from the script's own
      Postgres container. Written against the tip: the cell reds on the
      defect tree (job log line + empty `analytics_daily`).

## 2. The fix (design 3)

- [ ] 2.1 `RollupProjectDay` (`internal/db/analytics.go`): the GROUP BY
      carries `promotedValue` only when `promotedKey != ""` (the owner's
      rule). The select list and the bind arguments are untouched; the
      portability comment gains the law (the GROUP BY names an
      expression, never a bare constant).

## 3. The focused cells, green

- [ ] 3.1 `./devtool test '<the parity leg's Focus>' './internal/db'`:
      the no-key slice green on Postgres; the with-key slice green on
      Postgres; the rows identical to the SQLite legs' for the same
      world (design 4, P1).
- [ ] 3.2 The existing SQLite rollup cells stay green (the suite's
      rollup tests, focused).
- [ ] 3.3 One local e2e run: build the binary, `E2E_BIN=… bash
      scripts/ci/e2e-pg-s3.sh` — the cell green end to end (design 4,
      P2).

## 4. The mutants, for the reviewer (A9)

- [ ] 4.1 M1: the literal restored in the GROUP BY — the Postgres no-key
      leg reds (42601), the SQLite legs green, the e2e cell reds on the
      `day slice failed` line and the empty read-back.
- [ ] 4.2 M2: the bind order drift — the with-key leg reds on both
      dialects.
- [ ] 4.3 M3: the conditional inverted — the with-key pins red on both.
- [ ] 4.4 M4: the e2e read-back dropped — the cell passes on the defect
      tree (the swallowing): the read-back is the load-bearing half.

## 5. The gates, at the end

- [ ] 5.1 `openspec validate fix-analytics-rollup-postgres --strict`.
- [ ] 5.2 The rooted assembler `build-deltas.py --check --root`
      (0 lost words) — the spec lane's copy is under
      `/home/tobias/.tmp-ci/analytics-pg-logs/`.
- [ ] 5.3 The vocabulary gate over every file the change wrote
      (`scripts/check-vocabulary.sh` + the same grep over the change's
      own untracked files).
- [ ] 5.4 `./devtool typos`.
- [ ] 5.5 `dev lint`, ONCE, at the very end.
