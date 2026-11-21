# The detection policy: primary, fallback, suggest, per-detector settings

## Why

Slice 2 of the detector platform (openspec/changes/
add-detector-platform/ — the reviewed umbrella incl. the spec
review's fixes: the vocabulary law, the park rule, the chain
project > space > org > instance > boot > default, the
list-replaces-never-unions law, the x-identity knob annotation).
Its blocker landed: add-detector-interface (the registry, the
builtins migrated, the role law).

## What Changes (the umbrella's slice-2 contract)

1. THE POLICY SHAPE: detection_policy {primary, fallback, suggest[],
   enabled[], detectors{<id>: config}} on the fingerprint policy
   planes; the legacy spellings (match_type, plugin_types,
   case_scoped, signature_anchor) parse into it — mixed
   legacy+new keys in one layer 400; auto stays a valid primary;
   the inner-plane list REPLACES the outer (never unions); opt-in
   happens at project or space plane only.
2. THE SETTINGS SURFACE: the validation (per the detectors'
   ConfigSchema; the x-identity annotation drives generation
   bumps), the parser round-trip across every plane, the CRUD
   endpoints/fields on the settings planes carrying it.
3. THE BEHAVIOR WIRING: exactly one primary attach-eligible (the
   registry's role answering), the ordered suggest list on a
   primary miss (the first hit by list order records proposed_by),
   the declared builtin fallback while the primary is unavailable
   (the park rule's counterpart).
4. THE SEED-FACTS JOB: enabling a type or activating a generation
   triggers the bounded, resumable seeding (last 30d or 10k
   failures/project, whichever smaller; 500-chunk txs; below
   consumer priority; idempotent).

## Not in this slice

assertion-strict (3), the plugin protocol (4), JS (5).

## The oracle

The round-trip test across every plane (incl. the legacy
spellings) + the seed-job bound test + a policy-flip equivalence
run (a project whose primary flips under the corpus: matching
changes, storage untouched — the landed flip test extended through
the new policy layer).
