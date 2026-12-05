# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed BEFORE
implementation; a fresh-context code review follows the implementation.
THE REVIEW TIERS. Code: OPUS, not sonnet, because
the change moves rows of the audit trail (security-adjacent; hard rule
2: "opus for specs, UI and security"; Claude's window reopened at
21:20). A re-check round on sonnet
(A6) unless it carries a logic change. A `security` delta: NONE — no
requirement of `openspec/specs/security/spec.md` speaks to when an
audit row is written (the proposal's Impact). Every task names its ZONE
(design 9) and its ORACLE. Implementers never commit; the master lands
by strict pathspec and re-checks the committed tree. Commands go
through the devtool; focused runs only; the whole-package runs and
`dev lint` once, at the end, in the quiet window the master names.
Evidence logs live under `$HOME/.tmp-ci/` with the prefix `psd-`.

## 0. The spec review

- [x] 0.1 THE SPEC REVIEW (opus, round 1:
      `_work/briefs/spec-review-pattern-save-deadlock.round1.md`): rules
      on the mechanism and its rejections (design 4, 8), the five entry
      points (design 2), the failure law (design 5), the pins P1 to P5
      and their mutants (design 6), the Postgres note (design 7) and the
      two ADDED requirements. ORACLE: the review record;
      `openspec validate fix-pattern-save-deadlock --strict` valid; the
      vocabulary gate (a grep for the forbidden word in the change: 0).

## 1. The move, with its pins (ONE implementation task; zones Z1, Z2)

- [x] 1.1 Z1: `applyCustomNarrowingTx` collects the released claims
      into `customEditApplied` (no I/O in the Tx); the helper beside it
      writes the rows; `SavePatternOverride`, `CreateCustomPattern`,
      `UpdateCustomPattern`, `acceptPluginRuleTx` and `MergeDefects`
      emit them after their commit, before their summary row. Z2: the
      pins P2 to P5 in one new test file, P3 with one leg per entry
      point. ORACLE: `dev build`; the pins green; EVERY MUTANT RED
      ONCE, in the lane's clone, reverted: M1 under P1 (the witness cut
      at 90 s with the stack named), M1 under P2 and under P5, M2 (five
      times, one entry point at a time) and M3 under P3, M4 under P4 —
      each red's log named in the report, the load on its first line.
- [x] 1.2 THE WITNESS, focused, green: `just dev test
      'TestDefectD0AbsorbAttach' './internal/server -timeout=90s'`
      — the time recorded beside the disposition's 8.1 s — and the
      other four d0 tests in one focused run under the recipe's default
      timeout. ORACLE: the two logs.

## 2. The docs (zone Z3)

- [x] 2.1 `docs-site/docs/developers/index.md`: one bullet under
      "Conventions worth knowing first" — the SQLite write pool is one
      connection; nothing in a Write Tx touches it again; audit rows
      follow the commit. ORACLE: `dev docs` strict build green.

## 3. The code review and the landing

- [x] 3.1 THE CODE REVIEW (OPUS tier): the audit trail's
      integrity — the rows' shape unchanged field by field (actor,
      action, target, before, after), their order before the summary
      row, every one of the five entry points emitting, the hook's
      signature unchanged, no I/O left in the Tx, the collected list
      bounded; the mutants re-run (A9); THE UNTOUCHED SET: `git diff`
      shows no change under `internal/server`, `internal/auth`,
      `internal/db`, `cmd`, `web` or the migrations. ORACLE: the
      verdict; fix-first gets a fix round to the same implementer (A7).
- [x] 3.2 THE MASTER LANDS by strict pathspec (Z1, Z2, Z3 and this
      change's directory), then re-checks the committed tree: the
      witness focused under 90 s, green; the d0 family; `dev lint` once,
      at the end; the heavy runs (the whole of `internal/triage` and of
      the server package) in the quiet window the master names.
      ORACLE: the logs; the ledger line (A12).

## LANDED (the master's note, 2026-12-05)

The spec: opus round 1 APPROVED-WITH-FOLDS (six folds verbatim; the
master's ruling: the design at 210 lines accepted: the reviewer's own
words over the brief's 200; A4's law 400). The fix: ac7ee99b (landed as
091851eb): applyCustomNarrowingTx collects the released claims; the
five entry points write their rows after the commit and before the
summary row; the shape unchanged; the witness TestDefectD0AbsorbAttach
hit its 90 s alarm before the fix (the stack in (*DB).conn under
InsertAudit under applyCustomNarrowingTx under SavePatternOverride) and
passes after. The code review: opus APPROVED-WITH-FOLDS
(`_work/briefs/code-review-pattern-save-deadlock.round1.md`: M1 to M5
red; the fix correct; the comparison with auditPluginRuleTx's
through-the-Tx road a consistent choice of law); its mutant M6 (the
release helper moved before the commit in UpdateCustomPattern) passed
every pin: fix round 1 (730dea49, landed as b9068016) widened P5's
scan to auditReleasedClaims, the reviewer's own patch tested both ways;
the lane's re-plant reds naming custom_patterns.go:1060:2; the merge
leg's comment folded. On the landed tree: the triage pins green
(ok 13.8 s), the witness green under its alarm (ok 9.6 s), build, vet,
`just lint` `0 issues.`, the vocabulary gate. FOUND BEHIND IT: the
pattern editor's save undid its own split (UpdateCustomPattern's
narrowing before its UPDATE): its own change, fix-pattern-update-order,
lands second from this tree. ROUTED: on Postgres a unique violation on
the 409 mapping aborts the transaction and the re-probe inside it
returns a raw 500 (in either order, in Create too): a ledger note. The
committed-tree check is the master's T1 tonight; archived after it.
