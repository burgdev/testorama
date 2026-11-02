# triage-defects Specification

## Purpose
TBD - created by archiving change add-triage-defects. Update Purpose after archive.
## Requirements
### Requirement: Fingerprint matching on ingest
Failures SHALL fingerprint-match existing defects (attach the occurrence, suppress
re-triage) or produce triage suggestions; matching is conservative by default.

#### Scenario: Recurring failure
- **WHEN** the same failure signature arrives in a later test run
- **THEN** the result attaches to the existing defect and renders as a known failure

### Requirement: Mute with reason and expiry
Mutes SHALL carry reason + expiry (manual or defect-driven), be visible in the UI-facing
APIs, and lift automatically on expiry or defect resolution.

#### Scenario: Defect-driven mute lifts
- **WHEN** a defect transitions to fixed
- **THEN** mutes it drove are lifted and affected cases re-evaluate on the next run

