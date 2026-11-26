# web-ui-settings Specification (delta)

## ADDED Requirements

### Requirement: The detection policy editor

The project settings SHALL carry a detection policy editor that edits
the `fingerprint_policy` value as a form: the enabled types as a
checklist (the built-in windows, the custom patterns, the JS detectors
the plane may name — a detector the plane may not name renders disabled
with its reason), the primary/fallback/suggest chain as selects with a
live plain-language sentence, and the inherited state shown honestly
with the effective values. The save SHALL go through the settings
endpoint and its save-time hook; a refusal SHALL surface inline naming
the entry. A freshly activated detector's result SHALL link into the
editor with its row focused.

#### Scenario: The loop closes in the browser

- **WHEN** a user activates a JS detector and follows the result's link
- **THEN** the policy editor opens with the detector's row focused, and
  ticking it and saving makes the next matching failure's fact store
  under the detector's key

#### Scenario: A plane refuses a tier it may not name

- **WHEN** the editor shows a JS detector of a tier the current plane
  may not list
- **THEN** the row renders disabled with the plane's reason, and the
  save never reaches the hook for it
