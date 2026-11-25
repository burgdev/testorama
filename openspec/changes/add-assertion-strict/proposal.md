# Detector slice 3: assertion-strict (the fifth fingerprint window)

## Why (the owner's ruling, 2026-11-24: "Yes")

The owner greenlit assertion-strict; the canonical design
(add-detector-platform's "THE JS RUNTIME: CURRENT DESIGN" §
Assertion-strict) carries the review-hardened shape.

## What changes

- THE BUILTIN `assertion_strict` (a bare word, the vocabulary law):
  extends ValidFingerprintType, the enabled[] validation + message
  (fpolicy.go:271), and the coherence check (:288).
- THE WINDOW: the assertion text joins the hash — its OWN domain tag
  (not v1/v2/m1), the Key built from LENGTH-PREFIXED or escaped
  parts (the subset-by-construction: every group a subset of exactly
  one top group because the prefix decodes uniquely, not just
  empirically).
- NO migration (fp_type is TEXT with no CHECK — verified).
- STRICTNESS as a refinement RELATION, never a linear rank
  (assertion-strict and case+window are incomparable).
- The UI warns: line numbers split groups when unrelated code above
  the assertion is edited.
- Opt-in via enabled[] (the default-active ruling: top+bottom only).
- ORACLE: the existing types byte-identical (the corpus equivalence)
  + the subset-by-construction proof + the refinement relation's
  tests.
