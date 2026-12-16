# web-ui-reports Specification (delta)

## MODIFIED Requirements

### Requirement: Embedded Allure viewer
The system SHALL serve a vendored, pinned Allure 3 Awesome shell at a per-test run route and
synthesize every data file it fetches from storage/DB, with no report build step anywhere.

THE EMBEDDED REPORT SHALL NOT OPEN A POPUP: no attachment's bytes leave the
instance's origin through an action of the embedded viewer. The shell's own
`window.open` returns null for a popup whose destination is empty or names
`trace.playwright.dev`; the viewer's links, its other popups and its
downloads are untouched. A viewer action that would open such a popup — the
Playwright trace opener, which on a click opens `trace.playwright.dev`
in a new window and hands it a trace attachment's blob — is refused, and
the viewer shows its own popup-blocked dialog. The app shell keeps its own
policy.

#### Scenario: Open embedded report
- **WHEN** a user opens the Report tab of a test run that has results
- **THEN** the vendored Awesome viewer renders inside the app with correct widgets, test
  cases, attachments, and synthesized history per the project's policy

#### Scenario: The trace action opens no popup
- **WHEN** a reader clicks the Playwright trace action of an attachment
  typed `application/vnd.allure.playwright-trace` in the Awesome mount
- **THEN** no popup opens, no request leaves the instance's origin, and the
  viewer shows its own popup-blocked dialog
