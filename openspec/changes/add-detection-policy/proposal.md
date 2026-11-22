# The detection policy: primary, fallback, suggest, per-detector settings

## Why

Slice 2 of the detector platform (openspec/changes/
add-detector-platform/ — the reviewed umbrella incl. the spec
review's fixes: the vocabulary law, the park rule, the chain
project > space > org > instance > boot > default, the
list-replaces-never-unions law, the x-identity knob annotation).
Its blocker landed: add-detector-interface (the registry, the
builtins migrated, the role law).

## The owner's rulings carried verbatim (spec content by law)

THE ACTIVE-SET RULING (mid-flight, 2026-11-21, verbatim): "All 4
should be available, but per default only top and bottom should be
active. If someone wants he can change that (as deploy config, or in
the global/space/project config. But we dont need all fours if not
needed usually." THE LAW: every registered type stays AVAILABLE (the
registry answers placement/role); the DEFAULT ACTIVE SET is [top,
bottom] — enabled[] DEFAULTS to it (empty means the default, never
"all"); case_top / case_bottom are OPT-IN entries of the same
enabled[] list on the policy planes (the chain's boot/deploy plane >
instance > org > space > project); the per-result facts, the seeding
and the heal-count expectation follow the ACTIVE set (the dynamic
count — the landed five-type floor becomes the active answer);
enabling a window seeds its history via the seed job WITHOUT touching
the active ones' stored facts. THE COHERENCE LAW (the over-split
guard): a primary selection is the strongest opt-in — the resolved
selector's own windows re-enter the active set (a knob flip can
never silently over-split by seeding policy), and an async primary
outside the enabled list reads as unavailable (no stored facts could
exist). The message identity is not one of the "4": it is the
suggest tier's always-on backbone and seeds outside the list.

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
   primary miss (the first hit records proposed_by), the declared
   builtin fallback while the primary is unavailable (the park
   rule's counterpart).
4. THE SEED-FACTS JOB: enabling a type or activating a generation
   triggers the bounded, resumable seeding (last 30d or 10k
   failures/project, whichever smaller; 500-chunk txs; below
   consumer priority; idempotent).

## Not in this slice

assertion-strict (3 — the owner gated its dispatch: "need feedback
first what people need"), the plugin protocol (4), JS (5 — owner
calls BLOCKED).

## The oracle

The round-trip test across every plane (incl. the legacy
spellings) + the seed-job bound test + a policy-flip equivalence
run (a project whose primary flips under the corpus: matching
changes, storage untouched — the landed flip test extended through
the new policy layer) + the active-set gates (the default floor,
the opt-in, the coherence law, the deploy plane).
