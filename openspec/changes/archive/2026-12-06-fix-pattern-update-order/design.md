# Design: fix-pattern-update-order

## 1. The mechanism (by symbol)

`UpdateCustomPattern` (`internal/triage/custom_patterns.go`) runs in
one Write Tx, in this order:

1. Load the row, then the lifecycle hand-off or refusal.
2. Derive the new shape, then validation, dup probe, breadth guard and
   the 2x2.
3. A standalone's regex edit: `rehashPatternBornTx`.
4. **A regex edit of an active ref'd replace custom: the gate set
   (`setOverrideGateTx` on), then `applyCustomNarrowingTx`.**
5. **The `UPDATE custom_patterns` write, with its 409 mapping.**
6. Gate maintenance for both targets; a deactivation runs
   `releaseCustomTx`.
7. Commit. After fix-pattern-save-deadlock: `auditReleasedClaims`, then
   the `pattern.update` row.

`applyCustomNarrowingTx` queues the target's match-kind occurrences
that the NEW pair (its arguments) no longer matches. It deletes those
shapes' `defect_fingerprint_aliases` claims on the target (`released`),
deletes each occurrence (`detached`) and re-matches it through
`matchResultTx`.

Tier 0 reads the customs THROUGH THE TX (`customCandidatesTx` →
`loadCustomCandidatesTx`). At step 4 that is still the OLD row, and the
old pair matches the split-off failure. So tier 0 routes it back to the
target:

- `attachMatchTx` re-writes the match link and the claims come back;
- `bumpPatternMatchTx` bumps the pattern's `match_count`;
- the recount writes the old total.

The numbers come from the queue: `detached:1 released:2` with `occ=2`
and the claims back. After the swap, `probe-swap.log` shows
`occ(match)=1` and both claims `before=true after=false`.

## 2. The siblings (why only Update)

These saves already write the row before any re-match:

- `CreateCustomPattern` (its INSERT);
- `acceptPluginRuleTx` (`AcceptPluginRuleShaped`);
- `upsertDefectCustomTx` (the per-defect verb and `MergeDefects`'
  broaden);
- Update's own deactivation (UPDATE, then `releaseCustomTx`);
- `DeleteCustomPattern` (DELETE, then release).

The deadlock fixture's Create and Accept legs show claims "back" for a
different reason. D then holds TWO active replace customs, and the
untouched wildcard lawfully reclaims shape B.

## 3. The ruling

**THE ROW WRITE PRECEDES EVERY RE-MATCH IN THE SAVE'S TX.** Step 5,
with its unique-violation 409, moves between steps 3 and 4. The rest of
the function keeps its relative order. `now` and `targetID` are
computed before the write.

Why:

- It is the siblings' order.
- Every field the re-match reads becomes the edited one: pair, target,
  mode, auto_merge, active. That also covers a regex edit combined
  with a retarget or a supplement-to-replace flip, where the old row's
  target and mode used to route inside the narrowing.
- A dup race's 409 now fires before any narrowing write. The Tx rolls
  back either way.

Rejected:

- Feeding the new pair to the matcher as an override: a second source
  of truth.
- Excluding the edited pattern from tier 0: wrong for a retarget, and
  wrong when the new pair still routes another failure.

`rehashPatternBornTx` stays before the write. It re-matches nothing.

## 4. The audit consequence

After the fix, the summary's `detached` and `released` describe the
end state. Each `defect.fingerprint_claim.release` row names a claim
that is absent once the save commits, unless another active custom
lawfully reclaims it (section 2). No release row is written for a
claim the same save re-registered through its own stale row. The
pattern's `match_count` is not bumped for an occurrence the save split
off. The rows' shape and order are unchanged.

## 5. The pins (behaviour; the mechanics are the implementer's)

**U1 (unit, `internal/triage`).** D has two match-kind occurrences of
shapes A and B. Its ONLY active replace custom matches both
(`newPSDWorld(t, false)` is that world). The editor's save narrows the
trace to match A only. Afterwards:

- (a) D counts 1 occurrence, and B's result holds no match link to D;
- (b) B's pre-save claims on D are absent from the registry;
- (c) the save emitted at least one release row; every one names an
  absent claim, and their count equals the summary's `released`;
- (d) the pattern's `match_count` is unchanged.
- (e) observed and logged, not gated: section 7.

**I1 (server IT).** The editor's verb, `PATCH
/api/v1/projects/{p}/custom-patterns/{id}`, with the real audit writer,
in the same world built through the API (the d0 family's setup in
`it_defectview_d0_test.go` is the model). Asserted:

- the PATCH answers 200 within a bound;
- the defect reads 1 occurrence;
- the save wrote at least one `audit_log` release row, and each names a
  claim that the defect's claims list no longer carries.

**Mutants** (each run once in the lane's clone, then reverted):

- **M1, the old order restored.** U1 (a), (b) and (c) and I1 go red.
  (d) is expected red; if it stays green, the implementer reports it
  and does not drop it silently.
- **M2, the narrowing fed `old.MessageRe` and `old.TraceRe` in the new
  order.** U1 (a), (b) and (c) go red, which proves the pin reads the narrowing.
- **M3 (control), the write placed after the gate set but before the
  narrowing.** It stays GREEN: the gate reads no row pair. A red is
  reported.

The existing families stay green, focused:

- the custom-pattern tests in `custom_patterns_test.go` and
  `custom_patterns_fix_test.go`;
- the Update legs of `plugin_rules_test.go`;
- fix-pattern-save-deadlock's P3 Update leg and P5.

## 6. Zones

- **Z1**: `custom_patterns.go`, `UpdateCustomPattern` ONLY.
- **Z2**: a new test file in `internal/triage` (U1).
- **Z3**: a new IT file in `internal/server` (I1).
- This change's `tasks.md`.

Untouched: `applyCustomNarrowingTx`, the matcher, `plugin_rules.go`,
`overrides.go`, `defect_merge.go`, migrations, `web`, `cmd` and
docs-site.

## 7. Open for the spec reviewer; review tiers

Ruled by the spec review (round 1): lawful by code. On a miss,
matchResultTx always reaches mintFingerprintSuggestionTx with
splitFromDefect set, and the candidate is empty after the release. U1
records an observation (e), which does not gate: B's result holds an
open or dismissed fingerprint suggestion whose last_result_id is B's
and whose split_from_defect is D. If no such row exists, the
implementer reports the rows, and the master opens
fix-pattern-split-suggestion (the matcher's split path, outside this
zone).
Tiers: spec opus, two rounds (A5); code OPUS (the audit trail);
re-checks sonnet (A6); no UI review.
