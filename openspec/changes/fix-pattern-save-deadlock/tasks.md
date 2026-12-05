# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed BEFORE
implementation; a fresh-context code review follows the implementation.
THE REVIEW TIERS. Spec: the FALLBACK profile today — a GLM lane's
FALLBACK VERDICT (Claude's window is closed until 21:20); opus confirms
the verdict later, before the landing. Code: OPUS, not sonnet, because
the change moves rows of the audit trail (security-adjacent; hard rule
2: "opus for specs, UI and security"); on the fallback profile now: the
GLM lane's FALLBACK VERDICT, opus confirms. A re-check round on sonnet
(A6) unless it carries a logic change. A `security` delta: NONE — no
requirement of `openspec/specs/security/spec.md` speaks to when an
audit row is written (the proposal's Impact). Every task names its ZONE
(design 9) and its ORACLE. Implementers never commit; the master lands
by strict pathspec and re-checks the committed tree. Commands go
through the devtool; focused runs only; the whole-package runs and
`dev lint` once, at the end, in the quiet window the master names.
Evidence logs live under `$HOME/.tmp-ci/` with the prefix `psd-`.

## 0. The spec review

- [ ] 0.1 THE SPEC REVIEW on the fallback profile (GLM; a FALLBACK
      VERDICT, opus to confirm before the landing): rules on the
      mechanism and its rejections (design 4, 8), the five entry points
      (design 2), the failure law (design 5), the pins P1 to P5 and
      their mutants (design 6), the Postgres note (design 7) and the two
      ADDED requirements. ORACLE: the review record; `openspec validate
      fix-pattern-save-deadlock --strict` valid; the vocabulary gate
      (a grep for the forbidden word in the change: 0).

## 1. The move, with its pins (ONE implementation task; zones Z1, Z2)

- [ ] 1.1 Z1: `applyCustomNarrowingTx` collects the released claims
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
- [ ] 1.2 THE WITNESS, focused, green: `just dev test
      'TestDefectD0AbsorbAttach' './internal/server -timeout=90s'`
      — the time recorded beside the disposition's 8.1 s — and the
      other four d0 tests in one focused run under the same alarm.
      ORACLE: the two logs.

## 2. The docs (zone Z3)

- [ ] 2.1 `docs-site/docs/developers/index.md`: one bullet under
      "Conventions worth knowing first" — the SQLite write pool is one
      connection; nothing in a Write Tx touches it again; audit rows
      follow the commit. ORACLE: `dev docs` strict build green.

## 3. The code review and the landing

- [ ] 3.1 THE CODE REVIEW (OPUS tier; on the fallback profile now: the
      GLM lane's FALLBACK VERDICT, opus confirms): the audit trail's
      integrity — the rows' shape unchanged field by field (actor,
      action, target, before, after), their order before the summary
      row, every one of the five entry points emitting, the hook's
      signature unchanged, no I/O left in the Tx, the collected list
      bounded; the mutants re-run (A9); THE UNTOUCHED SET: `git diff`
      shows no change under `internal/server`, `internal/auth`,
      `internal/db`, `cmd`, `web` or the migrations. ORACLE: the
      verdict; fix-first gets a fix round to the same implementer (A7).
- [ ] 3.2 THE MASTER LANDS by strict pathspec (Z1, Z2, Z3 and this
      change's directory), then re-checks the committed tree: the
      witness focused under 90 s, green; the d0 family; `dev lint` once,
      at the end; the heavy runs (the whole of `internal/triage` and of
      the server package) in the quiet window the master names.
      ORACLE: the logs; the ledger line (A12).
