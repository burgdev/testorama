# Defect pattern web surface delta

## ADDED Requirements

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
  pattern so its occurrences re-link and its abandoned fingerprint stays
  unclaimed per the no-resurrection rule), with the composition stated
  in the confirm copy.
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
- **THEN** B's pattern is broadened to cover A's shape first, then A's pattern is voided so its occurrences re-match (attaching to B where the broadened pattern claims them) and A's abandoned fingerprint stays unclaimed
- **AND** the queue's message-tier merge reuses the suggestion confirm endpoint and never rewrites the fingerprint
