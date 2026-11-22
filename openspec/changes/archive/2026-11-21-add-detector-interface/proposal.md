# The detector interface: the two builtins migrate

## Why

Slice 1 of the detector platform (openspec/changes/
add-detector-platform/ — the umbrella carries the full reviewed
design incl. the spec review's 13 fixes). Its blocker landed:
add-fingerprint-types (the facts table, the typed registry, the
plugin hook, the async-primary stamp law).

## What Changes (the umbrella's slice-1 contract)

1. THE INTERFACE: internal/triage's Detector (ID/Placement/Types/
   Needs/ConfigSchema/Detect) + the registry, per the umbrella —
   with the TYPE VOCABULARY LAW (bare builtins | plugin:<slug> |
   js:g|s|p.<slug>) replacing every IsPluginFingerprintType placement
   decision (the engine branches on Placement, never the producer).
2. THE TWO BUILTINS MIGRATE: TypedFingerprints becomes the
   'fingerprint' detector (the four types byte-identical — the
   legacy domain tag IS gen-0's tag per the domain-tag law;
   testdata/fingerprints.json + the family tables unchanged);
   MessageKey becomes the 'message' detector (SuggestOnly, medium).
3. THE EQUIVALENCE ORACLE (the gate): the synthetic generator
   corpus (a 6+ run series + a default run) before/after — the
   grouping of result ids into defects, the (result, defect,
   confidence, tier) suggestion tuples, and byte-identical
   result_fingerprints/defects.fingerprint hashes. Compare
   groupings, not ULIDs.
4. The park rule's registry groundwork (IsAsyncType) landing with
   the interface even though its full wiring is slice 2.

## Not in this slice

The policy settings (slice 2), assertion-strict (3), the plugin
protocol wire (4), the JS runtime (5 — owner calls BLOCKED).

## Design calls (the fix round's review — ruled and recorded)

The opus review's two open calls, ruled conservatively (the
umbrella's over-split-beats-over-merge law decides ties):

**(a) Override defects hold NO suggest-role claims.** The
pre-detector message tier answered COMPUTED defects only
(match_source='computed'); the registry read must keep that
population. Enforcement: the attach-path claim writer skips
suggest-role facts for override defects (claimResultTypesTx), a
pattern save on a computed defect RELEASES its suggest claims (the
pattern is the newer human statement about what this defect matches —
applyOverrideTx), and a merge into an override survivor releases the
source's suggest claims instead of moving them (moveAliasClaimsTx).
Primary-role (attach-eligible) claims are untouched by the ruling —
they are ownership assertions, and X7's flip protection needs them on
every defect. Clearing the pattern back to computed does not auto
re-claim (the next member gain does); recorded as accepted latency.

**(b) A suggest-role claim MAY be taken over by an inactive holder's
successor.** A routing hint held by a voided (invalid) defect would
blank the message tier — the pure over-split outcome — while the
takeover carries zero over-merge risk (the suggest role never
attaches; it only names a merge CANDIDATE). Enforcement: the claim
writer's suggest branch self-heals (DO UPDATE when the existing
holder is not in the matching-eligible states), and the migration's
seeding pass (BackfillFingerprints' message-claims pass) takes over
inactive-held claims on re-run. A claim held by an ACTIVE defect is
never taken over by another live write (first claimant wins — the
stable-candidate law); the takeover exists precisely so the matcher's
legacy message_key fallback becomes dead code once the seeding pass
has run, unblocking the planned column drop.
