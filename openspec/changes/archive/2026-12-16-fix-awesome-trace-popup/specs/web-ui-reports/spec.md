# web-ui-reports Specification (delta)

## MODIFIED Requirements

### Requirement: Embedded Allure viewer
The system SHALL serve a vendored, pinned Allure 3 Awesome shell at a per-test run route and
synthesize every data file it fetches from storage/DB, with no report build step anywhere.

THE EMBEDDED REPORT SHALL NOT, BY AN ACTION OF ITS OWN, HAND AN
ATTACHMENT'S BYTES TO A PAGE OUTSIDE THE INSTANCE'S ORIGIN. To that end
every shell that boots the viewer — the served mount's and the offline
export's `index.html` alike — carries a guard on the shell's own
`window.open`, written before the viewer's bundle. An open whose
destination is empty or names the host `trace.playwright.dev` returns null.
Every other open, every link and every download of the viewer is untouched.
The Playwright trace opener, which on a click would open
`trace.playwright.dev` in a new window and hand it a trace attachment's
blob, is refused by it. The viewer then shows its own popup-blocked dialog.
The app shell keeps its own policy.

#### Scenario: Open embedded report
- **WHEN** a user opens the Report tab of a test run that has results
- **THEN** the vendored Awesome viewer renders inside the app with correct widgets, test
  cases, attachments, and synthesized history per the project's policy

#### Scenario: The trace action opens no popup
- **WHEN** a reader clicks the Playwright trace action of an attachment
  typed `application/vnd.allure.playwright-trace` in the Awesome mount
- **THEN** no popup opens, no request leaves the instance's origin, and the
  viewer shows its own popup-blocked dialog
