# Fingerprint types: the (type, hash) facts model

## Why (the owner, 2026-11-21, verbatim)

"Maybe we should make it even more flexible, with fingerprint and
type (or category or so) field (both together are unique), this would
make it easy to write custom plugins how to do the fingerprint. All
of them are stored per failing test. And then depending on the
settings used to created defects?"

The design conversation's rulings it embodies: hash not ULID (derived
identity groups; minted identity doesn't); all formulas stored (the
knob flip stops needing the backfill); the settings select the
matching type; the alternate anchor becomes a QUERY (related by raise
chain); plugin fingerprints via the existing platform; patterns stay
the editable set-membership layer above the point-lookup registry
(the per-batch cache carries the speed, not memoized claims).

## What Changes

1. THE FACTS TABLE: per failing result, N rows (fp_type, hash) —
   builtin types top + bottom always computed (case_scoped as a type
   variant); the result's raw signature stays the source of truth.
2. THE REGISTRY KEYED (project, fp_type, hash) -> defect: the
   fix-suggestion-lifecycle S5 registry generalizes to the typed key;
   the matching settings select the ACTIVE type(s) per project
   (the anchor knob becomes a type selector, not a formula switch);
   auto = a matching rule over stored types (broken->bottom,
   failed->top).
3. THE PLUGIN HOOK: the plugin platform gains a fingerprint method
   (result -> [(type, hash)]); plugin types register with the same
   uniqueness; the settings gate which plugin types compute.
4. RELATED BY ALTERNATE ANCHOR (the v2 note, cheap now): the defect
   detail queries the stored alternate-type hashes for
   same-raise-chain defects — a read-time surface.
5. THE BACKFILL RETIRES: all types always stored; a settings flip
   changes matching only, never storage.

## Sequencing

Founds on fix-suggestion-lifecycle (S5's registry gains the type
column); dispatched after it lands.
