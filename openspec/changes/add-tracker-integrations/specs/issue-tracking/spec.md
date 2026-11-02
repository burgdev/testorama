## ADDED Requirements

### Requirement: Defect triage workflow
Failures SHALL fingerprint-match existing defects (attach, stop re-triage) or create triage
suggestions; scope-based defects suggest links by label/RSQL-query match and never
silently mute.

#### Scenario: Recurring failure auto-attached
- **WHEN** the same failure signature arrives in a later test run
- **THEN** the result attaches to the existing defect and appears as a known failure

### Requirement: Tracker adapter sync
Adapters SHALL implement search/create/read/updateState with server-side tokens, marker
round-trip matching, webhook-first/poll-open-only sync, and state mapping into the defect
state machine (verified per spec 12 semantics).

#### Scenario: Issue closed in tracker
- **WHEN** a linked tracker issue closes and the state map says closed→fixed
- **THEN** the defect transitions to fixed and affected case mutes lift
