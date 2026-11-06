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

### Requirement: Evidence-based verification as a layered policy

The platform SHALL resolve one resolution policy per defect at
global > space (future) > project > per-defect override, merging
field-wise (`mode`, `n`, `withinDays`; absent fields inherit the next
plane; the built-in default is `occurrence` with `n` 3) and SHALL
state the source of every field on the effective read. Modes: `manual`
SHALL never auto-verify; `occurrence` SHALL verify a fixed defect
after N consecutive non-occurrences after `fixed_at` (explicitly
linked defects: N runs whose latest attempt of every linked case is
green; scope defects: N runs matching the scope with no
fingerprint/override match), where an occurrence resets the evidence
and a run exercising only part of the linked set or a flaky pass is
neutral; `quietWindow` SHALL keep the legacy rule (linked cases all
green after `fixed_at` / no scope-matching failure for the window).
The verify transition's triage row SHALL carry the policy snapshot
(mode, N, source). Fixing SHALL stay manual; the state machine and
written transitions are unchanged.

#### Scenario: N consecutive greens verify
- **WHEN** a defect with linked cases is fixed and the following three runs exercise every linked case with a green latest attempt
- **THEN** the sweep verifies it and the triage row names the rule (`occurrence policy N=3 (source: …)`) and the evidence

#### Scenario: A red run resets the streak
- **WHEN** a linked case fails in a run after `fixed_at`
- **THEN** the evidence count restarts (recurrence reopens the defect; a re-fixed defect needs N fresh greens)

#### Scenario: The bound surfaces, never flips
- **WHEN** the policy carries `withinDays` and the bound passes without N evidence runs
- **THEN** the defect stays fixed-unverified and exactly one `kind: "verify"` queue row surfaces for a human decision; confirming verifies, dismissing keeps waiting, and the row never re-mints on the same fix

#### Scenario: Per-field inheritance
- **WHEN** the global plane sets `quietWindow` and the project sets only `n`
- **THEN** the effective policy is quietWindow with the project's n, and the effective read names each field's plane

#### Scenario: Legacy window keeps working
- **WHEN** a deployment configured `verify_window_days` (triage.yaml or env)
- **THEN** boot maps it to the global quietWindow policy once (an admin-set row wins) and the legacy behavior is unchanged

### Requirement: Human re-open exempts a defect from auto-verify

The platform SHALL exempt a defect from automatic verification for its
lifetime when a human-in-origin actor (any actor other than the
system's own recurrence automation and plugins) re-opens it
(fixed/verified → known). The exemption SHALL survive the next fixed
transition and SHALL end at a verified or invalid transition; a
system-driven recurrence re-open SHALL never pin it. The exemption
SHALL be stated on the defect's effective-policy read.

#### Scenario: Automation never fights the human
- **WHEN** a human re-opens a verified defect and it is later fixed again with N green runs
- **THEN** the sweep leaves it fixed (exempt) until a human verifies or voids it

#### Scenario: The system reopen does not pin
- **WHEN** a recurring failure re-opens a fixed defect through the consumer
- **THEN** the defect is not exempt and a later fix can auto-verify

### Requirement: Resolution policy surfaces

The platform SHALL expose the effective policy with per-field
provenance per project (and per defect through the defect detail),
per-defect overrides via the defects API, the global policy via an
admin-validated surface (stored as the `triage.resolution` settings
row), and the project layer via the project settings KV
(`resolution_policy`, shape-validated). Policy writes SHALL refuse
unknown fields and out-of-bounds values naming the accepted shapes;
corrupt stored rows SHALL fall back to the next plane loudly (log),
never 500.

#### Scenario: The defect view names the source
- **WHEN** a defect detail is read
- **THEN** the payload carries the effective policy, the headline source, the raw override, and the exemption flag

#### Scenario: Junk refuses honestly
- **WHEN** a policy write carries an unknown field, an unknown mode, or n outside 1-50
- **THEN** the write refuses with a 400 naming the accepted vocabulary

