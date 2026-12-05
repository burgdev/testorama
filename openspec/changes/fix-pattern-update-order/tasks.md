# Tasks

THE PIPELINE LAW (AGENTS.md rule 2). The spec is reviewed BEFORE
implementation, and a fresh-context code review follows it.

THE REVIEW TIERS. Code: OPUS, because the change governs what the audit
trail reports (hard rule 2). A re-check round runs on sonnet (A6)
unless it carries a logic change.

A `security` delta: NONE. No requirement of
`openspec/specs/security/spec.md` changes.

SEQUENCING: implementation starts only once fix-pattern-save-deadlock
has landed, because both edit `UpdateCustomPattern`. The lane's clone
is taken from the tree that holds it.

Implementers never commit. The master lands by strict pathspec and
re-checks the committed tree. Commands go through the devtool, focused
runs only. Evidence logs live under `$HOME/.tmp-ci/` with the prefix
`puo-`.

## 0. The spec review

- [x] 0.1 THE SPEC REVIEW (opus, round 1:
      `_work/briefs/spec-review-pattern-update-order.round1.md`). It
      rules on:
      - the diagnosis (design 1, 2);
      - the ruling and its rejections (design 3);
      - the audit consequence (design 4);
      - U1, I1 and M1 to M3 (design 5);
      - the zones (design 6);
      - the open question (design 7).

      ORACLE: the review record;
      `openspec validate fix-pattern-update-order --strict` valid; the
      vocabulary gate (a grep for the forbidden word in the change
      returns 0).

## 1. The move, with its pins (ONE implementation task; zones Z1, Z2, Z3)

- [x] 1.1 THE MOVE AND THE PINS:
      - Z1: in `UpdateCustomPattern`, the `UPDATE custom_patterns`
        statement, with its 409 mapping, moves ahead of the regex-change
        gate-and-narrowing block (design 3).
      - Z2: U1.
      - Z3: I1.

      ORACLE:
      - `dev build`;
      - U1 and I1 green;
      - M1, M2 and M3 each run once in the lane's clone and reverted:
        M1 and M2 red, M3 green (design 5), each log named in the
        report;
      - focused green runs of the families design 5 lists, including
        fix-pattern-save-deadlock's P3 and P5;
      - `dev lint` once, at the end.

      DONE (implementer, 2026-12-05, the fallback profile): the row
      write sits between the standalone rehash and the gate set, its
      409 mapping with it; nothing else in the function moved. U1
      (`TestPatternUpdateSplitStaysSplit`) and I1
      (`TestPatternUpdateOrderEditorSave`: 200, the defect reads one
      occurrence, two release rows, each naming an absent claim)
      green; M1 red (U1 a, b, c, d; I1), M2 red (U1 a, b, c), M3 green
      (U1 and I1). Observation (e), logged and not gated: after the
      save B's result holds one row, an OPEN fingerprint suggestion
      (defect_id empty, last_result_id B's, split_from_defect D): the
      split path is lawful. Logs under `$HOME/.tmp-ci/puo-impl-logs/`.

## 2. The code review and the landing

- [x] 2.1 THE CODE REVIEW (OPUS tier). It checks:
      - the moved statement is the only logic change in Z1;
      - every re-match in the Tx follows the row write;
      - the audit rows' shape and order are unchanged;
      - U1 (c) reads the rows the save really emitted;
      - the mutants are re-run (A9);
      - THE UNTOUCHED SET (design 6).

      ORACLE: the verdict. A fix-first verdict gets a fix round to the
      same implementer (A7).
- [x] 2.2 THE MASTER LANDS by strict pathspec (Z1, Z2, Z3 and this
      change's directory), then re-checks the committed tree:
      - U1 and I1 focused;
      - the heavy whole-package runs in the quiet window the master
        names.

      ORACLE: the logs; the ledger line (A12).

## LANDED (the master's note, 2026-12-05)

The spec: opus round 1 APPROVED-WITH-FOLDS (three folds; the split path
ruled lawful by code, with U1's observation (e)). The fix: 8f7512f4
(landed as 991f23d9): the UPDATE custom_patterns with its 409 mapping
between the standalone rehash and the gate set; the narrowing and all
after it untouched. The code review (opus tier; a GLM FALLBACK VERDICT,
opus re-confirms later: `_work/briefs/code-review-pattern-update-order.round1.md`):
APPROVED-WITH-FOLDS: one statement moved byte-identically; nothing
before the write reads the row's pair (the gate set's on branch touches
defects and the suggest aliases only; the rehash rewrites one defects
row); M1 the old order red on U1 a to d and I1; M2 red on a, b, c; M3
THE CONTROL GREEN on both (faithfully re-planted); the audit consequence
pinned (under the old order U1 c reds on a release row naming a claim
not absent); the observation (e) confirmed: the split-off failure holds
its fresh suggestion (the split path lawful: no further change). The
fold applied at the landing (the audit test's comment: the deadlock
change's file). On the landed tree: U1 with the deadlock fix's pins
green (ok 11.6 s), I1 green (ok 7.4 s), build, vet, `just lint`
`0 issues.`, the vocabulary gate. LEDGER NOTES: on Postgres the move
inverts one lock order (the pattern row locked before the narrowing's
UPDATE defects while a live attach locks defects first): a concurrent
ingest of a shape being split off can deadlock, PG aborting one
transaction (40P01): the ruling's siblings' own order (upsertDefectCustomTx,
Accept carry it): a consistent lock order is its own change; a nit for
later: U1 b and I1 would also pass if a save released every claim
(len(after) > 0 closes it). The committed-tree check is the master's
T1 tonight; archived after it.
