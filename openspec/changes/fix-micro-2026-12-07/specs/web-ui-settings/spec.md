# web-ui-settings

## ADDED Requirements

### Requirement: The tokens section says it needs sign-in

Under auth mode none the preferences' tokens section (`/preferences/tokens`)
SHALL render a one-line note saying that changing the appearance needs a
signed-in session, in the page's own voice, and SHALL NOT change the
section's controls.

#### Scenario: The tokens section under auth none

- **WHEN** an anonymous reader opens `/preferences/tokens` on a server whose auth mode is none
- **THEN** the section renders its controls with a one-line note that changing the appearance needs sign-in, and the note is absent under any other auth mode
