## MODIFIED Requirements

### Requirement: The registry bulk MERGE verb

The defect registry's bulk bar SHALL offer one Merge verb for a multi-selection
of two or more defects in open or fixed states: the triager picks the survivor
(one of the selected), and each other selected defect merges into it through
the atomic merge flow (pattern broadened or its honest reason stated, source
voided, occurrences re-enter and attach to the survivor, optional retire),
landing every occurrence in the survivor. The verb SHALL state its consequence
before it fires (the strip copy names the survivor and that the non-survivors
stop matching). A selection of medium-confidence message-tier suggestions
(merge candidates with a linked defect) SHALL get the same Merge verb: each
row confirms as the one-click merge (attach + case link, no fingerprint
rewrite) behind a consequence strip. Plain fingerprint misses and verify rows
SHALL NOT offer Merge (nothing to merge into); a mixed defects-plus-suggestions
selection SHALL refuse honestly, as before.

#### Scenario: Many defects land in one survivor

- **WHEN** a triager selects three defects, picks the survivor and confirms the merge strip
- **THEN** the two non-survivors are voided and their occurrences attach to the survivor — a broadened survivor claims them through its fresh override, an already-covered survivor is PINNED them (recompute-collapsed twins share the survivor's fingerprint and matching alone would prefer the ordered-first twin), and a non-representable union (opposite wildcards, a patternless target) is PINNED them just the same: every merge lands every non-survivor's occurrences in the survivor, the honest reason stated, and nothing re-enters triage
- **AND** the copy states the consequence first, names the survivor, and contains no em-dash

#### Scenario: Message-tier suggestions merge in bulk

- **WHEN** a triager selects three medium-confidence suggestions and fires Merge
- **THEN** each attaches its occurrence and links its case to its own candidate defect
- **AND** no fingerprint is rewritten anywhere
