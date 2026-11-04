# triage-defects Specification

## Purpose
TBD - created by archiving change add-triage-defects. Update Purpose after archive.
## Requirements
### Requirement: Fingerprint matching on ingest
Failures SHALL fingerprint-match existing defects (attach the occurrence, suppress
re-triage) or produce triage suggestions; matching is conservative by default.
The signature SHALL be `status + first M message lines + first N distinct surviving
trace frames` (M configurable via `fingerprint.message_lines`, default 1; N via
`trace_lines`, default 3). Matching SHALL run in order: per-defect pattern
overrides first (by regex, full confidence), computed fingerprints second
(message + trace normalized-identical, full confidence), then the message-only
tier (same normalized message lines, different surviving trace) which SHALL only
produce a `confidence: "medium"` suggestion linked to the candidate defect —
never an auto-attach. Failures with no surviving trace frames SHALL participate
via the message-only tier. An overridden defect SHALL NOT be matched by its
computed fingerprint: its abandoned shape is unclaimed and failures of it SHALL
produce fresh suggestions (the no-resurrection rule). On overlap between an
override and a computed fingerprint, the override SHALL win.

#### Scenario: Recurring failure
- **WHEN** the same failure signature arrives in a later test run
- **THEN** the result attaches to the existing defect and renders as a known failure

#### Scenario: Message-only match suggests a merge
- **WHEN** a failure shares the normalized message with an active computed defect but the surviving trace frames differ
- **THEN** a suggestion opens with `confidence: "medium"` and the candidate defect linked, carrying both contexts
- **AND** the occurrence is not attached until a human confirms (one-click merge: attach + case link, no fingerprint rewrite)

#### Scenario: Override splits an over-merged defect
- **WHEN** a human saves a narrowed pattern override on a defect
- **THEN** occurrences the pattern no longer matches are detached and re-enter the matching order as fresh suggestions
- **AND** future failures of the abandoned fingerprint shape produce suggestions instead of re-attaching

### Requirement: Mute with reason and expiry
Mutes SHALL carry reason + expiry (manual or defect-driven), be visible in the UI-facing
APIs, and lift automatically on expiry or defect resolution.

#### Scenario: Defect-driven mute lifts
- **WHEN** a defect transitions to fixed
- **THEN** mutes it drove are lifted and affected cases re-evaluate on the next run

### Requirement: Signature transparency and editable patterns
Defects and triage suggestions SHALL store the normalized signature lines
(status, message lines, ordered trace frames) alongside the hash, and the API
SHALL expose them plus the generated concrete regex pair (message regex; ordered
trace regex) round-tripped from the stored lines: `<n>` numbers, `<uuid>`,
`<ts>` epoch|ISO, `<hex>`, `<dur>` duration tokens each expand to a concrete
value pattern matching raw failure text. Each defect SHALL carry a recorded
`match_source` (`computed` | `override`); a pattern override SHALL replace (never
supplement) the computed fingerprint, be editable per defect via the triage API
(`PUT`/`DELETE /defects/{id}/pattern`), trigger a re-match of the defect's
occurrences on save (split = narrow, merge = broaden, absorb open suggestions it
covers), and be audited.

#### Scenario: The popover explains the fingerprint
- **WHEN** a defect created from a fingerprint suggestion is read
- **THEN** its payload carries the stored signature, the generated regex pair, and `matchSource`
- **AND** the generated regexes match fresh raw messages/traces of the same failure shape under noise

#### Scenario: Broadened override absorbs without duplicates
- **WHEN** a human broadens a defect's override to cover a shape with an open suggestion
- **THEN** the covered suggestion resolves confirmed and future failures of that shape attach via the override without opening duplicates

