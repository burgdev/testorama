# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed BEFORE
implementation, and a fresh-context code review follows it. THE
REVIEW TIERS. Spec: OPUS round 1; round 2 is APPROVED or
APPROVED-WITH-FOLDS (A5), and a re-check round runs on sonnet unless
it carries a logic change (A6). Code: OPUS, not sonnet, because the
change moves rows of the audit trail (security-adjacent; hard rule 2:
"opus for specs, UI and security"). A `security` delta: NONE. No
requirement of `openspec/specs/security/spec.md` speaks to when an
audit row is written, and the security requirements are unchanged.
Every task names its ZONE (design 9) and its ORACLE. Implementers
never commit; the master lands by strict pathspec and re-checks the
committed tree. Commands go through the devtool. Runs are focused;
the whole-package runs and `dev lint` run once, at the end, in the
quiet window the master names. Evidence logs live under
`$HOME/.tmp-ci/` with the prefix `brd-`.

## 0. The spec review

- [x] 0.1 THE SPEC REVIEW (opus). It rules on: the paths by symbol
      (design 2: two Tx holders, one route); the ruling as applied,
      including the open question of the apply on the rollback path
      (design 3); the mechanism (design 4: observe inside, apply
      outside, the compare-and-set, the Tx-free probes); the failure
      law (design 5); the pins W and P2 to P5 with their mutants
      (design 6); the Postgres note (design 7); and the ADDED
      `plugins` requirement. ORACLE: the review record;
      `openspec validate fix-breaker-reset-deadlock --strict` valid;
      the vocabulary gate (a grep for the forbidden word in the
      change: 0).

## 1. The move, with its pins and its doc (ONE implementation task; zones Z1, Z2, Z3)

- [x] 1.1 Z1: `breakerState.resetSeen`; `breakerObserve` (observes
      and notes, no close, no audit); `breakerApplyResets` (the
      compare-and-set close, then the rows in sorted key order on the
      caller's context); `breakerBlocks` = observe then apply;
      `classifyAsyncSelection`'s arm (4) calls `breakerObserve` (its doc comment says the arm only observes and its caller owns the apply);
      `Consumer.processResult` and `resolveParkUnitTx` run the apply
      after their Tx has ended, on every return path. `breakerClose`
      and `resetPluginProducerRecords` are unchanged. Z2: W and P2 to
      P5 in `internal/triage/breaker_tx_audit_test.go`; W has two legs
      (the consumer and the sweep) and asserts the one-connection
      precondition. Z3: one sentence in the manual-reset paragraph of
      `docs-site/docs/guides/js-detectors.md`: the reset writes one
      `detector.breaker.reset` row (`path: manual`) when a probe first
      observes it. ORACLE: `dev build`; the pins green; THE WITNESS
      focused, `just dev test 'TestBreakerResetOutsideTheTx'
      './internal/triage -timeout=60s'`, with its green time recorded
      (the alarm stays at least ten times that, design 6); the
      existing breaker tests in one focused run
      (`TestBreakerTripResetAudit`, `TestBreakerOutcomeKinds`,
      `TestPluginReset`, `TestParkClassifier`), green and unchanged;
      `dev docs` strict build green. EVERY MUTANT RED ONCE, in the
      lane's clone, then reverted: M1 under W (cut by the alarm, with
      the stack named: `(*DB).conn` under `InsertAudit` under
      `breakerAudit`), under P2 and under P3; M2 (twice, one holder at
      a time) under W and P3; M3 under P4 (legs b and c); M4 under P5. Each red's log
      is named in the report, with the load on its first line.
      DONE (2026-12-05, the lane): the move, W and P2 to P5, the doc
      sentence; every mutant (M1 under W/P2/P3, M2 twice under W/P2/P3,
      M3 under P4 legs b and c, M4 under P5) red once and reverted; logs
      `$HOME/.tmp-ci/brd-impl-logs/`; the report
      `_work/briefs/impl-breaker-reset-deadlock.report.md`. W's green
      under -race: 6.6 to 6.7 s cold (the binary's one-time template
      migration, not W; its legs run 0.4 to 0.7 s warm); the 60 s alarm
      stands (the opus code review's ruling, 2026-12-05).

## 2. The code review and the landing

- [x] 2.1 THE CODE REVIEW (OPUS tier) checks the audit trail's
      integrity: the row's shape unchanged field by field (actor,
      action, target, before, after); one row per reset; no I/O left
      in arm (4); the apply on every return path of both holders and
      only after the connection is back in the pool; the Tx-free
      probes still closing at once; the plugin-enable reset untouched.
      The reviewer re-runs the mutants (A9). THE UNTOUCHED SET:
      `git diff` shows no change under `internal/server`,
      `internal/auth`, `internal/db`, `cmd`, `web` or the migrations,
      nor in `fix-pattern-save-deadlock`'s files. ORACLE: the verdict.
      A fix-first verdict gets a fix round from the same implementer
      (A7).
- [x] 2.2 THE MASTER LANDS by strict pathspec (Z1, Z2, Z3 and this
      change's directory), then re-checks the committed tree: the
      witness focused under its alarm, green; the existing breaker
      tests; `dev lint` once, at the end; the whole of
      `internal/triage` in the quiet window the master names. ORACLE:
      the logs; the ledger line (A12).

## LANDED (the master's note, 2026-12-05)

Task 0.1: the spec APPROVED-WITH-FOLDS by opus round 1 (five folds
applied verbatim, 6213d1ba; the timing on every path upheld; the P4
pin's three legs; no round 2). Task 1.1: 8f05fcbf (cherry-picked as
40c8d025): breakerObserve notes the reset in memory; both holders
apply it after their transaction on every return path; one reset one
row; the pins W, P2 to P5 with M1 to M4 red as designed (the lane's
and the reviewer's runs). Task 2.1: opus code review APPROVED-WITH-FOLDS
(`_work/briefs/code-review-breaker-reset-deadlock.round1.md`: M1's hang
under the alarm with the stack (*DB).conn under InsertAudit under
breakerAudit; M2 on each holder; M3 on legs (b) and (c); M4; both
holders' defers registered before the rollback defer; no other route
to the audit from any transaction in the package; the row's shape
identical; the failure law holds; the accepted window as designed; the
60 s alarm stands): two verbatim folds applied at the landing (this
note's green time; the docs sentence). Task 2.2: landed by strict
pathspec; on the landed tree the breaker pins and families green
(`ok 16.2 s`), build, vet, `just lint` `0 issues.`, the vocabulary gate.
The committed-tree check is the master's T1 tonight (the server
battery, with this fix and the sibling's). Archived after it.
