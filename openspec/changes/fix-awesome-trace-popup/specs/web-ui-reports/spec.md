# web-ui-reports Specification (delta)

## MODIFIED Requirements

### Requirement: Embedded Allure viewer
The system SHALL serve a vendored, pinned Allure 3 Awesome shell at a per-test run route and
synthesize every data file it fetches from storage/DB, with no report build step anywhere.

THE EMBEDDED REPORT SHALL NOT OPEN A POPUP, so no attachment leaves the
origin by the viewer's own hand: the Awesome mount's shell carries a
Content-Security-Policy `sandbox` directive without `allow-popups` (with
`allow-top-navigation-by-user-activation`, so the viewer's own in-app
navigation opens a result), and a viewer action that would open one — the
Playwright trace opener, which on a click opens `trace.playwright.dev` in
a new window and hands it a trace attachment's blob — is refused, the
viewer showing its own popup-blocked dialog. The app shell keeps its own
policy: its new-tab links are not the viewer's.

#### Scenario: Open embedded report
- **WHEN** a user opens the Report tab of a test run that has results
- **THEN** the vendored Awesome viewer renders inside the app with correct widgets, test
  cases, attachments, and synthesized history per the project's policy

#### Scenario: The trace action opens no popup
- **WHEN** a reader clicks the Playwright trace action of an attachment
  typed `application/vnd.allure.playwright-trace` in the Awesome mount
- **THEN** `window.open` returns null, zero requests leave the origin
  (counted as they are initiated, whatever their fate), and the viewer
  shows its own popup-blocked dialog
