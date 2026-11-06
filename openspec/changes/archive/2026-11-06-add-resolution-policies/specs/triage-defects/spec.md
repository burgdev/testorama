# triage-defects

## ADDED Requirements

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
