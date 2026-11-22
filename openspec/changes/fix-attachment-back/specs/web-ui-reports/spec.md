# web-ui-reports Specification

## ADDED Requirements

### Requirement: The attachment preview is URL-backed

Opening an attachment preview SHALL push URL state so the browser
Back button closes the preview while staying on the report, and the
preview URL reopens the artifact.

#### Scenario: Back closes the preview

- **WHEN** a user opens an attachment on mobile and presses Back
- **THEN** the preview closes and the report remains at the same
  scroll position and selection
