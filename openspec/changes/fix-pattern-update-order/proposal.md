# Fix the pattern editor's save: the edited row is written before the re-match reads it

## Why

THE OWNER'S WORDS (2026-12-05, verbatim): "Make sure we can finish
everything today".

THE DEFECT (a product bug, CONFIRMED by probe; it predates the
deadlock). Opus's code review of fix-pattern-save-deadlock
(`_work/briefs/code-review-pattern-save-deadlock.round1.md`, flag (a),
routed as R1; probe `$HOME/.tmp-ci/rv-psd.yWtg/probe-swap.log`) found
that the custom-pattern editor's save undoes its own split.
`UpdateCustomPattern` (`internal/triage/custom_patterns.go`) runs the
synchronous narrowing (`applyCustomNarrowingTx`) BEFORE its
`UPDATE custom_patterns SET message_re …`. The narrowing deletes the
split-off occurrence and that shape's registry claims, then re-matches
the occurrence through `matchResultTx`. The matcher's tier 0 loads the
customs through the same Tx (`customCandidatesTx` →
`loadCustomCandidatesTx`), and the Tx still holds the OLD pair. The old
pair still matches the split-off failure, so tier 0 attaches it back to
the target (`attachMatchTx` with the pattern's plan), registers its
claims again and bumps the pattern's `match_count`.

What the editor sees after a save that narrows a replace custom's
trace and should split off one of its two occurrences:

- the defect still counts 2 occurrences;
- the released claims are back in the registry;
- the summary row `pattern.update` reports `detached:1 released:2`.

So the save's own report, and (once fix-pattern-save-deadlock lands)
its `defect.fingerprint_claim.release` rows, describe a split that did
not happen. When the probe swaps the order (the UPDATE first), it
shows 1 occurrence and the claims stay released.

THE DEADLOCK HID THIS. Until fix-pattern-save-deadlock lands, any
editor save that releases a claim hangs inside the Tx, and its
rollback throws the wrong result away. Once that change lands
(tonight), the editor's save commits the undone split, and it also
commits audit rows for claims that came back.

THE SIBLINGS ARE LAWFUL (the diagnosis, by symbol). Every other
narrowing save writes its row first:

- `CreateCustomPattern` runs its `INSERT INTO custom_patterns` before
  the gate and the narrowing.
- `acceptPluginRuleTx` runs `AcceptPluginRuleShaped` first.
- `upsertDefectCustomTx` (the deprecated per-defect verb and the merge
  broaden through `MergeDefects`) runs its UPDATE or INSERT first.

The "claims back" those legs show in the deadlock fixture comes from a
SECOND active replace custom (the fixture's wildcard), which lawfully
reclaims the shape. Deactivation inside `UpdateCustomPattern` is also
lawful: its UPDATE precedes `releaseCustomTx`. Only the regex-change
narrowing of `UpdateCustomPattern` reads a stale row.

## What Changes

- `UpdateCustomPattern`: the `UPDATE custom_patterns` (with its
  unique-violation 409) moves ahead of the regex-change narrowing
  block (the gate set and `applyCustomNarrowingTx`). Then every
  re-match in the Tx reads the edited row: its pair, target, mode,
  auto_merge and active state. Nothing else in the function changes:
  the validation, the dup probe, the breadth guard, the standalone
  rehash, the gate maintenance after the write, the deactivation
  release and the post-commit audit order fixed by
  fix-pattern-save-deadlock all stay as they are.
- The consequence for the audit trail: a save's
  `defect.fingerprint_claim.release` rows and its summary's
  `released` / `detached` name only claims and occurrences that stay
  released and detached once the save commits.
- Pins: one unit pin in `internal/triage` (the undo reproduced and
  closed) and one server IT through the editor's verb
  (`PATCH /api/v1/projects/{p}/custom-patterns/{id}`) with the real
  audit writer.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-ui-defects`: one ADDED requirement. A pattern edit's
  synchronous re-match reads the edited pattern, so a split stays
  split, and the save reports and audits only what stays released.
  The existing "Pattern edits re-triage existing results" requirement
  already states the narrowing. This one states the order it depends
  on.

## Impact

- Code: `internal/triage/custom_patterns.go`, `UpdateCustomPattern`
  only. New tests: one triage pin file and one server IT file.
- Sequencing: this change lands AFTER fix-pattern-save-deadlock,
  because both edit `UpdateCustomPattern`. The implementer's clone
  starts from the tree with that change landed.
- No migration, no API shape change, no web change and no docs-site
  change. The user docs already describe the edit as narrowing; the
  code now does what they say.
- Security: no requirement of `openspec/specs/security/spec.md`
  changes, so there is no `security` delta. The audit trail becomes
  truthful but its shape is unchanged.
