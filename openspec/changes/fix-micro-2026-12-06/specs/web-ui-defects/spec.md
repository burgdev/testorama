## MODIFIED Requirements

### Requirement: The registry bulk MERGE verb

The defect registry's bulk bar SHALL offer one Merge verb for a multi-selection
of two or more defects in open or fixed states: the triager picks the survivor
(one of the selected), and each other selected defect merges into it through
the atomic merge flow (pattern broadened or its honest reason stated, source
voided, its occurrences pinned to the survivor, optional retire),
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

### Requirement: The pattern web surface (popover, editor, merge, split)
The defects view SHALL surface the defect-signature model on the existing
triage API, without modals: popovers and inline confirm strips only.

- **The signature popover** SHALL render, per defect AND per triage
  suggestion, the stored normalized signature lines (status, message
  lines, trace frames), the generated message/trace regex pair (from the
  defect payload, or generated client-side from the suggestion's stored
  lines), recent matching examples, and a plain-language token legend
  (`<n>` numbers, `<uuid>`, `<ts>`, `<hex>`, `<dur>` durations).
- **The pattern editor** SHALL offer the editable regex pair prefilled
  from the defect's current effective pattern (override when set, else
  generated); save SHALL PUT `/defects/{id}/pattern` with the consequence
  stated in an inline confirm (rows that fall out re-enter triage as
  fresh suggestions; open suggestions the pattern covers are absorbed;
  while overridden the computed fingerprint is unclaimed); clear SHALL
  DELETE the override with its consequence stated (computed matching
  returns, previously split occurrences are never silently re-merged).
- **Split preview**: while editing, the editor SHALL preview which recent
  occurrences would re-enter triage under the draft pattern, evaluated
  against each occurrence's real failure text (the per-result document
  endpoint), before any save.
- **Merge**: the message-tier suggestion's one-click merge SHALL be
  surfaced in the queue lane (the confirm endpoint: attach + case link,
  no fingerprint rewrite) with copy stating exactly that; a
  merge-two-defects action SHALL compose the override API (broaden the
  target's pattern to cover the source's shape, then void the source's
  pattern: its occurrences pin to the target outright, whatever the
  broadening's reason, and never re-enter matching; its abandoned
  fingerprint stays unclaimed per the no-resurrection rule, and its
  shape is claimed for the target in the fingerprint registry), with
  the composition stated in the confirm copy.
- **match_source visibility**: overridden defects SHALL carry a marker in
  the registry and the detail pane, with the popover explaining
  precedence: overrides match first, computed fingerprints after; the
  human edit is authoritative.

#### Scenario: The popover explains the fingerprint in the UI
- **WHEN** a maintainer opens the signature popover on a defect or a fingerprint suggestion
- **THEN** the stored signature lines, the generated regex pair, and recent examples render, and no modal is used

#### Scenario: The editor round-trips the override API
- **WHEN** a maintainer narrows the pattern and confirms the inline save strip
- **THEN** the client PUTs the override, states how many previewed rows will re-enter triage, and toasts the server's detached/absorbed counts
- **AND** clear DELETEs the override back to computed matching

#### Scenario: Merge two defects composes the override API
- **WHEN** a maintainer merges defect A into target B
- **THEN** B's pattern is broadened to cover A's shape first, then A's pattern is voided and A's occurrences pin to B outright, whatever the broadening's reason, and A's abandoned fingerprint stays unclaimed
- **AND** the queue's message-tier merge reuses the suggestion confirm endpoint and never rewrites the fingerprint

## ADDED Requirements

### Requirement: The suggestion lifecycle holds

Suggestions SHALL stay one live row per fingerprint (dismissed rows
bump silently instead of re-minting), carry editable state (title,
draft pattern, note, pin), ask on dismiss (this-run vs future-ignore),
and merges SHALL claim the merged shapes for the future through the
fingerprint registry so no stray suggestion can re-mint.

#### Scenario: Merge then rerun

- **WHEN** two defects merge and a later run fails with the source's
  shape
- **THEN** the failure attaches to the merged defect through the
  registry claim and no new suggestion appears

#### Scenario: The dismiss ask

- **WHEN** the reader dismisses a suggestion
- **THEN** the dialog offers this-run hide versus future-ignore (with
  an optional until-date), and the chosen row keeps its identity
