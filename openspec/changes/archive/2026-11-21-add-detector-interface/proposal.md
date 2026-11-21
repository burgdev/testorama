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
