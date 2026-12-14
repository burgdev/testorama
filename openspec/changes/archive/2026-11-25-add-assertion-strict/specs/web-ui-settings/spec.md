# web-ui-settings Specification

## ADDED Requirements

### Requirement: The fifth window in the policy vocabulary

The fingerprint policy vocabulary SHALL accept `assertion_strict`
as a primary-role builtin window on every validation surface — the
enabled[] active set, the primary/match_type selectors, and the
same-layer coherence law — identically on the triage parse and the
settings KV write plane (the mirrored-vocabulary law: the two
planes move in one change).

#### Scenario: enabled[] carries the fifth window

- **WHEN** a policy layer spells enabled: ["top", "bottom",
  "assertion_strict"]
- **THEN** the write validates (the accepted-list error text names
  all five windows and the async families) and the resolver lands
  the entry in the active windows, seeding its facts per the
  active-set ruling

#### Scenario: The coherence law covers it

- **WHEN** a layer spells primary: "assertion_strict" beside an
  enabled[] list that omits it
- **THEN** the write is the honest 400 (the primary needs itself
  active — the same-layer coherence law's mirror on both planes);
  across layers the resolver extends storage so matching's needs
  never fall out of the active set

#### Scenario: suggest and fallback refuse it

- **WHEN** a layer spells assertion_strict in suggest[] or as the
  fallback
- **THEN** the write is refused — suggest entries are routing hints
  (message or async names only) and the fallback must be a
  hole-free stored fact family (the four windows)

#### Scenario: The legacy dialect spells it too

- **WHEN** a layer spells match_type: "assertion_strict"
- **THEN** it validates and parses into the detection structure's
  primary 1:1 (the dialect law unchanged — one layer, one spelling)
