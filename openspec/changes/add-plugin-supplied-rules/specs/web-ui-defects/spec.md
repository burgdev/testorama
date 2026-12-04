# web-ui-defects Specification (delta)

## MODIFIED Requirements

### Requirement: Fingerprint matching on ingest

Failures SHALL fingerprint-match existing defects (attach the occurrence, suppress
re-triage) or produce triage suggestions; matching is conservative by default.
The signature SHALL be `status + first M message lines + the anchored window of
N distinct surviving trace frames` (M configurable via `fingerprint.message_lines`,
default 1; N via `trace_lines`, default 3). The anchor SHALL be `top` (the first
N surviving frames, default for both statuses), `bottom` (the last N surviving
frames, the raise chain), or `auto` (broken -> bottom, failed -> top), resolved
per project through the fingerprint knob planes. The case stable key SHALL NOT
enter the fingerprint hash by default (the owner's ruling: "Do not use test
cases in the fingerprint"); the `case_scoped` knob restores the historical
case-keyed hash. The bottom-anchored window SHALL also be computed and stored as
the `rootCause` signature (informational, never the matching key unless the
anchor knob selects bottom). Two failures with the same raise chain but a
different first message line and different entry frames SHALL remain different
fingerprints under every anchor (no merge-by-message-normalization default; the
conquest-vs-orthanc ruling: "I agree with the two different paths it should be
two defects"). Matching SHALL run in order: tier-0 custom patterns first (by
regex, full confidence; within tier-0 the HUMAN-AUTHORED customs (`lifecycle`
`authored` or `accepted`) come first, priority then created_at among them, and
the plugin-authored `auto_merged` rules come after every human-authored rule
whatever the priorities, priority then created_at among themselves, so a human
rule that matches a failure preempts every plugin rule), per-defect
pattern overrides second (by regex, full confidence — subsumed into tier-0 by
the custom-patterns migration), computed fingerprints third (message + trace
normalized-identical under the effective anchor, full confidence), then the
message-only tier (same normalized message lines, different surviving trace)
which SHALL only produce a `confidence: "medium"` suggestion linked to the
candidate defect — never an auto-attach. A custom pattern with a referenced
target and `auto_merge` off SHALL likewise produce a suggestion on the target
(the confirm gate; for a SUPPLEMENT-mode custom the computed `match` link
STILL lands on the computed defect — the suggestion is the target's, and
confirming it writes the `custom`-kind link, never a match steal);
`auto_merge` on attaches directly. A STANDALONE custom with `auto_merge` off
(the shape only an auto-merged plugin rule holds; the human create and edit
verbs never write it) SHALL let the computed match land untouched and SHALL
mint a confirm-gate suggestion on the pattern-born defect for each distinct
failure shape it matches (the mint is keyed on the failure's computed
fingerprint, never on the rule), never an attach,
never a custom-kind link, never a suppression; a `proposed` plugin rule SHALL
not participate in matching at all. Failures with no
surviving trace frames SHALL participate via the message-only tier. An inactive
custom target or defect SHALL be skipped; a target merged away SHALL re-point
its custom to the survivor at merge time; a muted target still attaches. A
custom or override SHALL NOT be shadowed by the computed fingerprint it
replaces: its abandoned shape is unclaimed and failures of it SHALL produce
fresh suggestions (the no-resurrection rule). On overlap between a custom, an
override, and a computed fingerprint, the custom SHALL win (priority), then the
override, then the computed. Every `match`-kind write SHALL consult the
result's current holder: live paths (the ingest stamp, the consumer, the
confirm verbs, the generic backfill) SHALL keep an existing foreign primary —
a tier-0 routing records its visibility as a `custom`-kind evidence link
instead — and ONLY the re-triage pass and the custom-pattern backfill SHALL
move the primary (delete-then-attach, both sides recounted).

#### Scenario: Recurring failure

- **WHEN** the same failure signature arrives in a later testrun
- **THEN** the result attaches to the existing defect and renders as a known failure

#### Scenario: The same failure shape across cases is one defect by default

- **WHEN** two different cases fail with the same status, message lines and anchored trace frames
- **THEN** both results attach to the same defect (the stable key is not in the hash)
- **AND** a deployment that turns `case_scoped` on splits them again (the historical shape)

#### Scenario: The anchor moves the trace window, never the message

- **WHEN** a project selects the bottom anchor and eleven per-test failures share one raise chain with per-test entry frames
- **THEN** their fingerprints collapse onto the message line's namespaces (2 defects for the conquest-vs-orthanc shape)
- **AND** the first message lines still split different namespaces (bottom never normalizes the message away)

#### Scenario: Auto anchors by fail type

- **WHEN** a project selects the auto anchor and the same suite fails with broken (infra) and failed (assertion) variants of the same shape
- **THEN** the broken variants match on their bottom (raise-chain) window and the failed variants keep their top (failing-line) window

#### Scenario: Message-only match suggests a merge

- **WHEN** a failure shares the normalized message with an active computed defect but the surviving trace frames differ
- **THEN** a suggestion opens with `confidence: "medium"` and the candidate defect linked, carrying both contexts
- **AND** the occurrence is not attached until a human confirms (one-click merge: attach + case link, no fingerprint rewrite)

#### Scenario: Override splits an over-merged defect

- **WHEN** a human saves a narrowed pattern override on a defect
- **THEN** occurrences the pattern no longer matches are detached and re-enter the matching order as fresh suggestions
- **AND** future failures of the abandoned fingerprint shape produce suggestions instead of re-attaching

#### Scenario: A custom pattern outranks the computed signature

- **WHEN** an incoming result matches a tier-0 custom (replace mode) whose target differs from the defect its computed fingerprint would name
- **THEN** the result attaches to the custom's target and the computed match is suppressed

#### Scenario: A supplement-mode custom keeps both

- **WHEN** a supplement-mode custom with `auto_merge` on matches a result whose computed fingerprint names a DIFFERENT defect than the custom's target
- **THEN** the computed `match` link lands on the computed defect and a `custom`-kind link lands on the target; clearing the custom releases only the `custom` link

#### Scenario: A supplement-mode custom with auto_merge off gates its target

- **WHEN** a supplement-mode custom with `auto_merge` off matches a result whose computed fingerprint attaches to the computed defect
- **THEN** the computed `match` link lands AND an open suggestion names the custom's target (proposed by the custom, medium confidence)
- **AND** confirming that suggestion writes the target's `custom`-kind link — the computed defect keeps its `match` link (never a steal)

#### Scenario: Live matching never steals a primary

- **WHEN** a tier-0 custom routes a result another defect already holds the `match` link of (a replayed consumer event, the generic backfill)
- **THEN** the existing primary stays and the routing lands as a `custom`-kind evidence link — never a constraint error, never a retry-forever poison pill

#### Scenario: A plugin rule never preempts a human rule

- **WHEN** a human-authored custom at a low priority and an auto-merged plugin rule at a high priority both match one failure
- **THEN** the human rule answers it, and the plugin rule contributes no suggestion for that failure

#### Scenario: An auto-merged plugin rule keeps the computed match and suggests

- **WHEN** a failure matches an auto-merged plugin rule and its computed fingerprint names a computed defect
- **THEN** the computed `match` link lands on the computed defect, one open suggestion names the rule's pattern-born defect, and no link lands on the pattern-born defect

#### Scenario: A proposed plugin rule is not in the order at all

- **WHEN** a failure matches a `proposed` plugin rule and nothing else
- **THEN** the failure resolves exactly as it would without that rule: the computed ladder and its suggestion tiers decide

## ADDED Requirements

### Requirement: The custom-patterns surface carries plugin proposals and the opt-in

The custom-patterns API SHALL carry on every row the fields `lifecycle`
(`authored | proposed | accepted | auto_merged | revoked`), `proposedBy`,
`ruleKey`, `contentHash`, `acceptedBy`, `acceptedAt`, `revokedBy`,
`revokedAt` and `revokedKind`, SHALL add `POST /api/v1/projects/{project}/custom-patterns/{id}/accept`
(body the custom pattern input, every field optional, scope `defects:write`;
404 on an unknown or foreign id, 409 `pattern-not-a-proposal` on an
`authored` or `revoked` row, the create path's 400 and 409 refusals on the
final shape — a proposal whose own pair an active row holds answers the
pair dedup's 409, and the same accept with an edited pair is accepted)
and `POST /api/v1/projects/{project}/custom-patterns/{id}/revoke`
(scope `defects:write`; 400 `pattern-not-plugin-authored` on an `authored`
row; a second revoke a 200 no-op), and SHALL keep `DELETE` and the `PATCH`
of `authored` and `accepted` rows as before while a `PATCH` of a
`proposed` or `revoked` row answers 409 `pattern-not-a-proposal` and a
`PATCH` of an `auto_merged` row is an accept with the edits, the body's
`active` honoured (`active: false` adopts the rule switched off: it
attaches nothing). The opt-in
read and write SHALL be the routes the plugins spec names
(`custom-patterns/plugin-opt-ins`, read `defects:read`, write
`plugins:write` at the project plane). Every route SHALL enter the
OpenAPI table and its golden; no dated API version SHALL be cut (additive
fields and new routes). The web section SHALL list `proposed` and
`auto_merged` rows with their provenance (the plugin id, the key, the
author), SHALL offer Accept (the editor prefilled with the proposal; its
save is the accept) and Revoke on them and not Delete, SHALL show the
switch per plugin with its consequence in words ("N proposals waiting,
about to be merged": the count at the last read; the flip's answer carries
the true merged, superseded and skipped counts) and disabled with its
reason for a reader who cannot flip it,
SHALL show every id under the ULID display law (`CPT-` plus the last 7,
the full id in the title), and SHALL follow the `testorama-design` skill
and the `ui/` primitives and laws with screenshot evidence at 390, 820
and 1440 in both themes and the opus UI review.

#### Scenario: The list shows the lifecycle

- **WHEN** a project holds two authored rules, three proposals and one auto-merged rule
- **THEN** the list answers six rows, each with its `lifecycle`, the proposals reading `proposedBy` as the plugin id and `active` false, and the existing fields unchanged

#### Scenario: Accept runs the human law

- **WHEN** a developer accepts a proposal whose pair matches 40% of the project's failures without `confirmBreadth`
- **THEN** the answer is 409 `pattern-breadth-confirm` with the preview, the row stays `proposed`, and the same body with `confirmBreadth` true accepts it

#### Scenario: Revoke keeps the content away

- **WHEN** a developer revokes a proposal and the plugin proposes the same content at its next spawn
- **THEN** the row stays `revoked` with `revokedKind` human, and the next list shows it revoked

#### Scenario: A reader sees the switch, an admin flips it

- **WHEN** a viewer and a project admin open the section
- **THEN** both see the switch with its waiting count and the admin's identity on the row, the viewer's control is disabled with its reason, and the admin's flip answers 200 with the true counts of what it did (merged, superseded, skipped)

#### Scenario: A plugin id that was never loaded

- **WHEN** the opt-in PUT names a well-formed plugin id that is not loaded
- **THEN** the row is written and listed; a malformed id answers 400

#### Scenario: The section is verified

- **WHEN** the section's change is reviewed
- **THEN** screenshots at 390, 820 and 1440 in both themes show the proposals group, the badges, the verbs and the switch, the design-system law spec stays green with empty ratchet lists, and the opus UI review's record exists
